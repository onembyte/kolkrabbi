package shell

import (
	"context"
	"crypto/sha1"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/onembyte/kolkrabbi/internal/exectest"
)

// filesOf is every file of a tree and what it holds.
func filesOf(t *testing.T, root string) map[string]string {
	t.Helper()
	files := map[string]string{}
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		switch {
		case err != nil:
			return err
		case d.Name() == ".git" && d.IsDir():
			return fs.SkipDir
		case !d.IsDir() && d.Name() != ".git":
			name, _ := filepath.Rel(root, path)
			files[name] = read(t, path)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return files
}

// A person's git settings are for the commits they make and the diffs they read. What a
// task did arrives the way the task left it, whatever they are: with diff.noprefix a
// change to sub/same.txt was made to the same.txt above it, and with a textconv the
// text that a person reads took the place of the file.
func TestGitSettingsOfThePersonDoNotChangeWhatLands(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct {
		settings   [][2]string
		attributes string
	}{
		"none":                  {},
		"signs commits":         {settings: [][2]string{{"commit.gpgSign", "true"}, {"gpg.program", "false"}}},
		"no prefix":             {settings: [][2]string{{"diff.noprefix", "true"}}},
		"other prefixes":        {settings: [][2]string{{"diff.mnemonicPrefix", "true"}}},
		"reads a converted one": {settings: [][2]string{{"diff.up.textconv", "wc -l <"}}, attributes: "*.txt diff=up\n*.bin diff=up\n"},
		"a diff of their own":   {settings: [][2]string{{"diff.external", "true"}, {"diff.up.command", "true"}}, attributes: "*.txt diff=up\n"},
		"no renames, no color":  {settings: [][2]string{{"diff.renames", "false"}, {"color.ui", "always"}, {"diff.suppressBlankEmpty", "true"}}},
		"is strict on newlines": {settings: [][2]string{{"core.safecrlf", "true"}}, attributes: "*.txt text eol=crlf\n"},
		"an order that is gone": {settings: [][2]string{{"diff.orderFile", "/nonexistent/order"}}},
		"an index in two parts": {settings: [][2]string{{"core.splitIndex", "true"}}},
		"mends whitespace":      {settings: [][2]string{{"apply.whitespace", "fix"}, {"apply.ignoreWhitespace", "change"}}},
	} {
		for _, committed := range []bool{true, false} {
			t.Run(name+map[bool]string{true: "", false: ", with changes"}[committed], func(t *testing.T) {
				t.Parallel()
				repo, git := testRepo(t)
				for _, file := range []string{"same.txt", "sub/same.txt", "sub/other.txt", "sub/moves.txt"} {
					write(t, filepath.Join(repo, file), "one\n\nthree\n")
				}
				git("add", "-A")
				git("commit", "-q", "-m", "two")
				for _, setting := range c.settings {
					git("config", setting[0], setting[1])
				}
				write(t, filepath.Join(repo, ".git", "info", "attributes"), c.attributes)
				if !committed {
					write(t, filepath.Join(repo, "sub", "mine.txt"), "mine  \n")
					write(t, filepath.Join(repo, "a.txt"), "changed\n")
				}
				before := filesOf(t, repo)

				o := ownTree{repo: repo, iso: NewWorktreeIsolator(filepath.Join(t.TempDir(), "trees"))}
				o.isolate(t)
				if got := filesOf(t, o.dir); !equalFiles(got, before) {
					t.Errorf("the task starts with %q, the person has %q", got, before)
				}
				o.does(t, `printf 'one\n\nthree\nfour  \n' > sub/same.txt; printf 'ONE\n\nthree\n' > sub/other.txt; printf 'a\0b' > sub/new.bin
					echo new > sub/new.txt; echo top > top.txt; mv sub/moves.txt sub/moved.txt`)
				want := filesOf(t, o.dir)
				if _, err := o.iso.Land(context.Background(), repo, o.dir, nil); err != nil {
					t.Fatal(err)
				}
				if got := filesOf(t, repo); !equalFiles(got, want) {
					t.Errorf("the task left %q\nthe person has %q", want, got)
				}
			})
		}
	}
}

func equalFiles(a, b map[string]string) bool {
	if len(a) != len(b) {
		return false
	}
	for name, text := range a {
		if other, is := b[name]; !is || other != text {
			return false
		}
	}
	return true
}

// With core.splitIndex git keeps most of an index in a file beside the repository, also
// for one that kolk makes and removes again: it was left there. And a sparse index cannot
// be split, so a task got no tree.
func TestATreeOfATaskLeavesNoPartOfAnIndex(t *testing.T) {
	t.Parallel()
	repo, git := testRepo(t)
	git("config", "core.splitIndex", "true")
	write(t, filepath.Join(repo, "a.txt"), "changed\n")
	o := ownTree{repo: repo, iso: NewWorktreeIsolator(filepath.Join(t.TempDir(), "trees"))}
	o.isolate(t)
	o.does(t, "echo new > new.txt")
	if _, err := o.iso.Land(context.Background(), repo, o.dir, nil); err != nil {
		t.Fatal(err)
	}
	if left, _ := filepath.Glob(filepath.Join(repo, ".git", "sharedindex.*")); len(left) > 0 {
		t.Errorf("left in the repository: %q", left)
	}
}

// A hook answers to what the person does. One that fails kept a task from its own tree,
// one that writes had its file arrive as the task's work, and one that asks something
// has nobody to answer.
func TestATreeOfATaskRunsNoHook(t *testing.T) {
	t.Parallel()
	repo, _ := testRepo(t)
	ran := filepath.Join(t.TempDir(), "ran")
	if err := os.MkdirAll(filepath.Join(repo, ".git", "hooks"), 0o750); err != nil {
		t.Fatal(err)
	}
	for _, hook := range []string{"post-checkout", "pre-commit", "prepare-commit-msg", "commit-msg", "post-commit", "post-index-change", "reference-transaction"} {
		exectest.Write(t, filepath.Join(repo, ".git", "hooks", hook), "#!/bin/sh\necho "+hook+" >> "+Quote(ran)+"\necho h > from-hook.txt\nexit 1\n")
	}
	write(t, filepath.Join(repo, "a.txt"), "changed\n")
	o := ownTree{repo: repo, iso: NewWorktreeIsolator(filepath.Join(t.TempDir(), "trees"))}
	o.isolate(t)
	write(t, filepath.Join(o.dir, "new.txt"), "new\n")
	if _, err := o.iso.Land(context.Background(), repo, o.dir, nil); err != nil {
		t.Fatal(err)
	}
	o.iso.Release(context.Background(), repo, o.dir)
	if got := read(t, ran); got != "<missing>" {
		t.Errorf("hooks that ran: %q", strings.Fields(got))
	}
	if got := read(t, filepath.Join(repo, "new.txt")) + read(t, filepath.Join(repo, "from-hook.txt")); got != "new\n<missing>" {
		t.Errorf("landed %q", got)
	}
	// They are the person's still, in the project and in a tree of it.
	cmd := exec.Command("git", "-C", repo, "-c", "user.name=t", "-c", "user.email=t@t", "commit", "--allow-empty", "-qm", "x")
	if err := cmd.Run(); err == nil {
		t.Error("the person's own commit ran no hook")
	}
}

// A file that the task moved and the person changed meanwhile moves with the change.
func TestAMoveTakesThePersonsChangeAlong(t *testing.T) {
	t.Parallel()
	repo, git := testRepo(t)
	git("config", "diff.renames", "false")
	o := ownTree{repo: repo, iso: NewWorktreeIsolator(filepath.Join(t.TempDir(), "trees"))}
	o.isolate(t)
	o.does(t, "mv a.txt b.txt")
	write(t, filepath.Join(repo, "a.txt"), "a\nand mine\n")
	if _, err := o.iso.Land(context.Background(), repo, o.dir, nil); err != nil {
		t.Fatal(err)
	}
	if got := read(t, filepath.Join(repo, "b.txt")); got != "a\nand mine\n" {
		t.Errorf("b.txt is %q", got)
	}
	if _, err := os.Stat(filepath.Join(repo, "a.txt")); err == nil {
		t.Error("a.txt is still there")
	}
}

// tidiesUp has git tidy up a repository whenever it may, and at once. It guesses how many
// objects there are from those in the folder 17, so textsIn17 has texts that it keeps there.
var tidiesUp = [][2]string{
	{"maintenance.auto", "true"}, {"gc.auto", "1"}, {"gc.autoDetach", "false"}, {"maintenance.autoDetach", "false"},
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

// The tree of a task begins with a commit of kolk's, in the person's repository. Git may tidy
// that up when they commit themselves.
func TestATreeDoesNotTidyUpTheRepository(t *testing.T) {
	t.Parallel()
	repo, git := testRepo(t)
	for i, text := range textsIn17(4) {
		write(t, filepath.Join(repo, fmt.Sprintf("%d.txt", i)), text)
	}
	git("add", "-A")
	for _, setting := range tidiesUp {
		git("config", setting[0], setting[1])
	}
	dir, err := NewWorktreeIsolator(t.TempDir()).Isolate(t.Context(), repo, "t_one")
	if err != nil {
		t.Fatal(err)
	}
	if made := tidied(t, filepath.Join(repo, ".git")); len(made) > 0 {
		t.Errorf("the tree is made, and so is %q", made)
	}
	if text := read(t, filepath.Join(dir, "0.txt")); text != textsIn17(1)[0] {
		t.Errorf("the task has %q", text)
	}
	if git("commit", "-q", "-m", "theirs"); len(tidied(t, filepath.Join(repo, ".git"))) == 0 {
		t.Error("their own commit does not tidy up, so this test cannot tell")
	}
}
