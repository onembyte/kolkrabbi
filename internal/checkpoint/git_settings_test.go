package checkpoint

import (
	"context"
	"crypto/sha1"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/onembyte/kolkrabbi/internal/exectest"
)

// The settings that a person has for every repository are for their own commits. A
// snapshot is taken at each turn: signing it asked for a passphrase or failed, and a
// hook for every repository refused it or did its work on it. Not parallel: git finds
// these settings through the environment.
func TestASnapshotDoesNotFollowThePersonsGitSettings(t *testing.T) {
	gitOr(t, "git is required for the shadow store")
	folder := t.TempDir()
	ran := filepath.Join(folder, "ran")
	hooks := func(name, exit string) string {
		dir := filepath.Join(folder, name, "hooks")
		if err := os.MkdirAll(dir, 0o750); err != nil {
			t.Fatal(err)
		}
		for _, hook := range []string{"pre-commit", "prepare-commit-msg", "commit-msg", "post-commit", "post-index-change"} {
			exectest.Write(t, filepath.Join(dir, hook), "#!/bin/sh\necho "+hook+" >> '"+ran+"'\nexit "+exit+"\n")
		}
		return dir
	}
	for name, settings := range map[string]string{
		"none":                         "",
		"signs commits":                "[commit]\ngpgSign = true\n[gpg]\nprogram = false\n",
		"a hook that refuses":          "[core]\nhooksPath = " + hooks("refuses", "1") + "\n",
		"a hook that agrees":           "[core]\nhooksPath = " + hooks("agrees", "0") + "\n",
		"a hook in every new one":      "[init]\ntemplateDir = " + filepath.Dir(hooks("template", "1")) + "\n",
		"strict on newlines":           "[core]\nsafecrlf = true\n",
		"an order that is not there":   "[diff]\norderFile = " + filepath.Join(folder, "gone") + "\n",
		"no name for a branch":         "[init]\ndefaultBranch = bad..name\n",
		"an index in two parts":        "[core]\nsplitIndex = true\n",
		"no prefix, and color, always": "[diff]\nnoprefix = true\n[color]\nui = always\n",
	} {
		t.Run(name, func(t *testing.T) {
			t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
			project := newProject(t)
			write := func(file, text string) {
				t.Helper()
				if err := os.WriteFile(filepath.Join(project, file), []byte(text), 0o600); err != nil {
					t.Fatal(err)
				}
			}
			write(".gitattributes", "*.crlf text eol=crlf\n")
			write("a.crlf", "one\n")
			global := filepath.Join(t.TempDir(), "gitconfig")
			if err := os.WriteFile(global, []byte(settings), 0o600); err != nil {
				t.Fatal(err)
			}
			t.Setenv("GIT_CONFIG_GLOBAL", global)
			ctx := context.Background()
			store := t.TempDir()
			var last string
			// The second is a store that is there already.
			for turn, text := range []string{"two\n", "three\n"} {
				shadow, err := OpenShadow(ctx, store, project)
				if err != nil {
					t.Fatal(err)
				}
				write("kept.txt", text)
				if last, err = shadow.Snapshot(ctx, turn+1); err != nil {
					t.Fatal(err)
				}
				if got := gitOut(t, store, "--git-dir=.", "show", last+":kept.txt"); got != text {
					t.Errorf("the snapshot of turn %d holds %q", turn+1, got)
				}
			}
			if commit := gitOut(t, store, "--git-dir=.", "cat-file", "commit", last); strings.Contains(commit, "gpgsig") {
				t.Errorf("it is signed: %s", commit)
			}
			if did, err := os.ReadFile(ran); err == nil {
				t.Errorf("hooks that ran: %q", strings.Fields(string(did)))
				_ = os.Remove(ran)
			}
		})
	}
}

// tidiesUp has git tidy up a repository whenever it may, and at once. It guesses how many
// objects there are from those in the folder 17, so textsIn17 has texts that it keeps there.
var tidiesUp = [][2]string{
	{"gc.auto", "1"}, {"gc.autoDetach", "false"}, {"maintenance.autoDetach", "false"},
	{"maintenance.commit-graph.enabled", "true"}, {"maintenance.commit-graph.auto", "-1"},
}

// tidied is what git makes when it does.
func tidied(t *testing.T, gitDir string) (made []string) {
	t.Helper()
	for _, name := range []string{"pack/*.pack", "info/commit-graph*"} {
		names, err := filepath.Glob(filepath.Join(gitDir, "objects", filepath.FromSlash(name)))
		if err != nil {
			t.Fatal(err)
		}
		made = append(made, names...)
	}
	return made
}

func textsIn17(n int) (texts []string) {
	for i := 0; len(texts) < n; i++ {
		text := fmt.Sprintf("%d\n", i)
		if sha1.Sum(fmt.Appendf(nil, "blob %d\x00%s", len(text), text))[0] == 0x17 {
			texts = append(texts, text)
		}
	}
	return texts
}

// Git tidies up after a commit when there is much in a repository. It then goes on by itself,
// behind the session, and packs what the store looks for by its name. The person has not
// asked for that, and cannot see where it is.
func TestGitDoesNotTidyUpTheSnapshots(t *testing.T) {
	t.Parallel()
	gitOr(t, "git is required for the shadow store")
	for _, kept := range []bool{true, false} {
		project, dir := newProject(t), t.TempDir()
		gitOut(t, dir, "init", "--quiet", "--bare", ".")
		for _, setting := range tidiesUp {
			gitOut(t, dir, "config", setting[0], setting[1])
		}
		store, err := OpenShadow(t.Context(), dir, project)
		if err != nil {
			t.Fatal(err)
		}
		if !kept { // so that the test can tell
			for _, setting := range append([][2]string{{"maintenance.auto", "true"}}, tidiesUp...) {
				gitOut(t, dir, "config", "--replace-all", setting[0], setting[1])
			}
		}
		for i, text := range textsIn17(4) {
			put(t, project, fmt.Sprintf("%d.txt", i), text)
			if _, err := store.Snapshot(t.Context(), i); err != nil {
				t.Fatal(err)
			}
		}
		if made := tidied(t, dir); (len(made) == 0) != kept {
			t.Errorf("with kolk's settings %v: %q", kept, made)
		}
		// Before 2.29 git asks this after a commit, and not whether it may.
		if gitOut(t, dir, "gc", "--auto", "--quiet"); kept && len(tidied(t, dir)) > 0 {
			t.Errorf("an older git makes %q", tidied(t, dir))
		}
	}
}
