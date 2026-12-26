package shell

import (
	"context"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// In a sparse checkout a part of the files is not on disk. A file that a task wrote
// where one of those would be was left out without a word, and a new one beside them
// had git refuse all of the task's work.
func TestATaskInASparseCheckout(t *testing.T) {
	t.Parallel()
	for mode, set := range map[string][]string{
		"folders":         {"--cone", "sub"},
		"a sparse index":  {"--cone", "--sparse-index", "sub"},
		"patterns":        {"--no-cone", "/sub/", "/*.txt"},
		"not sparse":      nil,
		"no longer":       {"disable"},
		"a sparse folder": {"--cone", "sub", "far/deep"},
	} {
		for name, c := range map[string]struct {
			mine, does string
			lands      map[string]string
			commits    int
			// refused is what the refusal names: the work is kept in a patch then.
			refused string
			// shared is why the task gets no tree of its own.
			shared string
		}{
			"inside": {does: "echo new > sub/new.txt; echo more >> sub/s.txt; rm a.txt",
				lands: map[string]string{"sub/new.txt": "new\n", "sub/s.txt": "s\nmore\n", "a.txt": "<missing>"}},
			"nothing": {does: "true"},
			"a new file outside": {does: "mkdir -p far; echo new > far/new.txt; echo new > sub/new.txt",
				lands: map[string]string{"far/new.txt": "new\n", "sub/new.txt": "new\n"}},
			"a new folder outside": {does: "mkdir -p other/deep; echo new > other/deep/new.txt",
				lands: map[string]string{"other/deep/new.txt": "new\n"}},
			"a commit outside": {does: "mkdir -p far; echo new > far/new.txt; git add --sparse far/new.txt; git commit -qm x",
				lands: map[string]string{"far/new.txt": "new\n"}, commits: 1},
			"in the place of one that is not there": {does: "mkdir -p far; echo other > far/f.txt; echo new > sub/new.txt",
				lands: map[string]string{"far/f.txt": "other\n", "sub/new.txt": "new\n"}, refused: "far/f.txt"},
			"one outside that it deleted": {does: "git sparse-checkout add far || true; rm far/f.txt; echo new > sub/new.txt",
				lands: map[string]string{"far/f.txt": "<missing>", "sub/new.txt": "new\n"}, refused: "far/f.txt"},
			"a new file of the person outside": {mine: "mkdir -p far; echo mine > far/mine.txt", does: "echo more >> far/mine.txt",
				lands: map[string]string{"far/mine.txt": "mine\nmore\n"}},
			"a change of the person outside": {mine: "mkdir -p far; echo mine > far/f.txt", does: "echo more >> far/f.txt",
				shared: "far/f.txt"},
			"one that the person has anyway": {mine: "mkdir -p far; echo f > far/f.txt", does: "mkdir -p far; echo f > far/f.txt; echo more >> far/f.txt",
				lands: map[string]string{"far/f.txt": "f\nmore\n"}},
		} {
			t.Run(mode+"/"+name, func(t *testing.T) {
				t.Parallel()
				repo, git := testRepo(t)
				for file, text := range map[string]string{"sub/s.txt": "s\n", "far/f.txt": "f\n", "far/deep/g.txt": "g\n"} {
					write(t, filepath.Join(repo, file), text)
				}
				git("add", "-A")
				git("commit", "-q", "-m", "two")
				if mode == "no longer" {
					git("sparse-checkout", "set", "sub")
					git("sparse-checkout", "disable")
				} else if set != nil {
					git(append([]string{"sparse-checkout", "set"}, set...)...)
				}
				full := read(t, filepath.Join(repo, "far", "f.txt")) != "<missing>"
				o := ownTree{repo: repo, iso: NewWorktreeIsolator(filepath.Join(t.TempDir(), "trees"))}
				if c.mine != "" {
					o.dir = repo
					o.does(t, c.mine)
				}
				before := filesOf(t, repo)
				if c.shared != "" && !full {
					if _, err := o.iso.Isolate(context.Background(), repo, "t_one"); err == nil || !strings.Contains(err.Error(), c.shared) {
						t.Errorf("the task got a tree without the person's change: %v", err)
					}
					return
				}
				o.isolate(t)
				o.does(t, c.does)
				landed, err := o.iso.Land(context.Background(), repo, o.dir, nil)
				want := before
				switch {
				case c.shared != "":
					want["far/f.txt"] = "mine\nmore\n"
				case c.refused != "" && !full:
					c.lands = nil
					if err == nil || !strings.Contains(err.Error(), c.refused) {
						t.Errorf("it is not said that %s is not brought over: %v", c.refused, err)
					}
					if kept := read(t, filepath.Join(filepath.Dir(o.dir), "t_one.patch")); !strings.Contains(kept, "b/"+c.refused) || !strings.Contains(kept, "+new") {
						t.Errorf("kept: %q", kept)
					}
					err = nil
				}
				if err != nil {
					t.Fatal(err)
				}
				for file, text := range c.lands {
					want[file] = text
					if text == "<missing>" {
						delete(want, file)
					}
				}
				if got := filesOf(t, repo); !equalFiles(got, want) {
					t.Errorf("the person has %q\nand should have %q", got, want)
				}
				if landed.Commits != c.commits || landed.Tree != "" {
					t.Errorf("landed %+v", landed)
				}
			})
		}
	}
}

// Whoever has no sparse checkout pays one question for it.
func TestASparseCheckoutIsAskedForInTheTreeItself(t *testing.T) {
	t.Parallel()
	repo, git := testRepo(t)
	write(t, filepath.Join(repo, "sub", "s.txt"), "s\n")
	git("add", "-A")
	git("commit", "-q", "-m", "two")
	other := filepath.Join(t.TempDir(), "other")
	git("worktree", "add", "-q", "--detach", other)
	if out, err := exec.Command("git", "-C", other, "sparse-checkout", "set", "sub").CombinedOutput(); err != nil {
		t.Fatalf("%v: %s", err, out)
	}
	if ctx := context.Background(); isSparse(ctx, repo) || !isSparse(ctx, other) {
		t.Errorf("the project %v, the worktree %v", isSparse(ctx, repo), isSparse(ctx, other))
	}
	if out, err := exec.Command("git", "-C", other, "sparse-checkout", "disable").CombinedOutput(); err != nil {
		t.Fatalf("%v: %s", err, out)
	}
	if isSparse(context.Background(), other) {
		t.Error("it is not one any more")
	}
}
