package saga

import (
	"context"
	"strings"
	"testing"
)

// sparse is a project of which only the folder in is checked out. Files elsewhere are in git
// all the same, and people and models write there.
const sparse = "mkdir out in; for f in a b c; do echo 1 > out/$f.txt; done; echo 1 > in/d.txt; git add .; git commit -qm more; git sparse-checkout set "

// Git add and git rm refuse files outside of what is checked out, or pass over them and say
// nothing.
func TestAChapterOutsideOfTheSparseCheckout(t *testing.T) {
	t.Parallel()
	for own, before := range map[string]string{
		"nothing":                   "--cone in",
		"nothing, by patterns":      "--no-cone in",
		"an edit inside":            "--cone in; echo own > user.txt",
		"an edit outside":           "--cone in; mkdir out; echo own > out/b.txt",
		"an edit outside, staged":   "--cone in; mkdir out; echo own > out/b.txt; git add --sparse out/b.txt",
		"a new one outside":         "--cone in; mkdir out; echo own > out/own.txt",
		"one outside, for later":    "--cone in; mkdir out; echo own > out/own.txt; git add --sparse -N out/own.txt",
		"a deleted one, all inside": "--cone in; rm user.txt",
	} {
		for did, chapter := range map[string]struct{ command, committed string }{
			"edits":            {"mkdir -p out; echo by > out/a.txt", "out/a.txt"},
			"makes":            {"mkdir -p out/sub; echo by > out/sub/made.txt", "out/sub/made.txt"},
			"deletes":          {"git rm -q --sparse out/c.txt", "out/c.txt"},
			"moves":            {"git mv --sparse out/c.txt in/c.txt", "in/c.txt out/c.txt"},
			"works inside":     {"echo by > in/d.txt", "in/d.txt"},
			"edits and stages": {"mkdir -p out; echo by > out/a.txt; git add --sparse out/a.txt", "out/a.txt"},
			"nothing to c.txt": {"git sparse-checkout add out; git rm -q --cached out/c.txt", ""}, // it is still there
			"writes, then not": {"mkdir -p out; echo by > out/a.txt; git update-index --no-skip-worktree out/a.txt; rm out/a.txt", "out/a.txt"},
		} {
			for _, end := range []string{"commit", "rollback"} {
				t.Run(own+", "+did+", "+end, func(t *testing.T) {
					t.Parallel()
					dir := gitRepo(t)
					runs(t, dir, sparse+before)
					// What the chapter did is left out: a file that is checked out by now can stay.
					state := func() string {
						return gitOut(t, dir, "status", "--porcelain", "-uall") + gitOut(t, dir, "ls-files", "--stage") + readFile(t, dir, "user.txt") + readFile(t, dir, "out/own.txt")
					}
					ours := func() (lines string) {
						for _, line := range strings.Split(gitOut(t, dir, "status", "--porcelain", "-uall"), "\n") {
							if strings.Contains(line, "user.txt") || strings.Contains(line, "out/b.txt") || strings.Contains(line, "own.txt") {
								lines += line + "\n"
							}
						}
						return lines + readFile(t, dir, "user.txt") + readFile(t, dir, "out/own.txt")
					}
					was, oursWas, edit := state(), ours(), readFile(t, dir, "out/b.txt")
					checkpointer := NewCommandCheckpointer(context.Background(), realRunner{})
					taken, err := checkpointer.MarkChapter(dir)
					if err != nil {
						t.Fatal(err)
					}
					mark := saved(t, taken)
					runs(t, dir, chapter.command)
					if end == "rollback" {
						if left, err := checkpointer.RollbackChapter(dir, mark); err != nil || len(left) > 0 {
							t.Errorf("%q stay, %v", left, err)
						}
						if got := state(); got != was {
							t.Errorf("it was\n%s\nand is\n%s", was, got)
						}
					} else {
						writeFile(t, dir, sagaArtifactName, "the saga\n")
						if _, err := checkpointer.CommitChapter(dir, 1, "one", mark); err != nil {
							t.Fatal(err)
						}
						got := strings.Fields(gitOut(t, dir, "show", "--format=", "--name-only", "--no-renames", "HEAD", "--", ".", ":!"+sagaArtifactName))
						if got := strings.Join(got, " "); got != chapter.committed {
							t.Errorf("the commit has %s, not %s", got, chapter.committed)
						}
						if got := ours(); got != oursWas {
							t.Errorf("the person had\n%s\nand has\n%s", oursWas, got)
						}
					}
					if got := readFile(t, dir, "out/b.txt"); edit != "<missing>" && got != edit {
						t.Errorf("out/b.txt was %q and is %q", edit, got)
					}
				})
			}
		}
	}
}

func TestOutsideOfTheSparseCheckoutBetweenAttempts(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct{ first, person, out, own string }{
		"the attempt's":           {"mkdir -p out; echo by > out/a.txt", "echo own > user.txt", "1\n", "own\n"},
		"both edit it":            {"mkdir -p out; echo by > out/a.txt", "echo own >> out/a.txt", "by\nown\n", "committed\n"},
		"the person's, outside":   {"echo by > in/d.txt", "mkdir -p out; echo own > out/a.txt", "own\n", "committed\n"},
		"the attempt's, deletion": {"git rm -q --sparse out/a.txt", "echo own > user.txt", "1\n", "own\n"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			dir := gitRepo(t)
			runs(t, dir, sparse+"--cone in")
			twice(t, dir, "stopped", func() { runs(t, dir, c.first) }, func() { runs(t, dir, c.person) })
			if got := committed(t, dir); got != "second.txt" {
				t.Errorf("the commit has %s", got)
			}
			if got := readFile(t, dir, "out/a.txt"); got != c.out {
				t.Errorf("out/a.txt is %q", got)
			}
			if got := readFile(t, dir, "user.txt"); got != c.own {
				t.Errorf("user.txt is %q", got)
			}
			if got := gitOut(t, dir, "ls-files", "out"); got != "out/a.txt\nout/b.txt\nout/c.txt\n" {
				t.Errorf("git has %q", got)
			}
		})
	}
}

// olderGit does not know --sparse, as git before 2.34, and does not have it in its help.
type olderGit struct{ realRunner }

const olderGitDoes = `git() { case " $* " in *" -h "*) echo "usage: git add"; return 129;; *" --sparse "*) echo "error: unknown option" >&2; return 129;; esac; command git "$@"; }; `

func (r olderGit) Run(ctx context.Context, command, dir string) (CommandResult, error) {
	return r.realRunner.Run(ctx, olderGitDoes+command, dir)
}

func (r olderGit) Answer(ctx context.Context, command, dir string) (CommandResult, error) {
	return r.realRunner.Answer(ctx, olderGitDoes+command, dir)
}

func TestAnOlderGitIsNotToldOfSparseCheckouts(t *testing.T) {
	t.Parallel()
	for _, before := range []string{"true", "echo own > user.txt", sparse + "--cone in", sparse + "--cone in; echo own > user.txt"} {
		dir := gitRepo(t)
		runs(t, dir, before)
		checkpointer := NewCommandCheckpointer(context.Background(), olderGit{})
		mark, err := checkpointer.MarkChapter(dir)
		if err != nil {
			t.Fatal(err)
		}
		runs(t, dir, "echo by > tracked.txt")
		writeFile(t, dir, sagaArtifactName, "the saga\n")
		if _, err := checkpointer.CommitChapter(dir, 1, "one", &mark); err != nil {
			t.Errorf("%s: %v", before, err)
		} else if got := committed(t, dir); got != "tracked.txt" {
			t.Errorf("%s: the commit has %s", before, got)
		}
	}
}
