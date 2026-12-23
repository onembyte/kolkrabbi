package checkpoint

import (
	"context"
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
