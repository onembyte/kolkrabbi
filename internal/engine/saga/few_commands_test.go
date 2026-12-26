//go:build !windows

package saga

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/onembyte/kolkrabbi/internal/exectest"
)

// countsGit has every git that is started from now on write down what it is asked, and returns
// what reads that since the last time.
func countsGit(t *testing.T) func() []string {
	t.Helper()
	git, err := exec.LookPath("git")
	if err != nil {
		t.Skip("git is required")
	}
	folder := t.TempDir()
	asked := filepath.Join(folder, "asked")
	exectest.Write(t, filepath.Join(folder, "git"), "#!/bin/sh\necho \"$*\" >> '"+asked+"'\nexec '"+git+"' \"$@\"\n")
	t.Setenv("PATH", folder+string(os.PathListSeparator)+os.Getenv("PATH"))
	return func() []string {
		said, _ := os.ReadFile(asked)
		_ = os.Remove(asked)
		return strings.Split(strings.TrimSpace(string(said)), "\n")
	}
}

// A git takes some milliseconds to start, on a Mac eight. A chapter is a mark, a comparison and
// a commit or a rollback, so what is asked twice is time that somebody waits. These are the
// numbers of today and not a law: when one goes up, let it be for something.
func TestAChapterStartsFewGits(t *testing.T) {
	dir := gitRepo(t)
	runs(t, dir, "echo own > own.txt; echo mine > user.txt")
	asked := countsGit(t)
	c := NewCommandCheckpointer(t.Context(), realRunner{})
	few := func(what string, most int) {
		t.Helper()
		if git := asked(); len(git) > most {
			t.Errorf("%s starts git %d times, not %d:\n%s", what, len(git), most, strings.Join(git, "\n"))
		}
	}
	mark, err := c.MarkChapter(dir)
	if err != nil {
		t.Fatal(err)
	}
	few("a mark", 20)
	runs(t, dir, "echo by > made.txt; echo by > tracked.txt; echo by > own.txt")
	if changed, err := c.HasChanges(dir, &mark); err != nil || !changed {
		t.Fatal(changed, err)
	}
	few("a comparison", 4)
	if _, err := c.RollbackChapter(dir, &mark); err != nil {
		t.Fatal(err)
	}
	few("a rollback", 20)
	runs(t, dir, "echo by > made.txt; echo by > tracked.txt; echo by > own.txt; echo the saga > SAGA.md")
	asked()
	if _, err := c.CommitChapter(dir, 1, "one", &mark); err != nil {
		t.Fatal(err)
	}
	few("a commit", 32)
}

// Where the repository is comes from one answer of git, a line for each thing. The files that
// git does not have are put back all the same when the name of a folder has a line end in it,
// or what a file with settings gives a meaning to, and when the repository is somewhere else.
func TestTheRepositoryCanBeAnywhere(t *testing.T) {
	t.Parallel()
	const first = "git config user.name n; git config user.email n@e; echo one > tracked.txt; git add .; git commit -qm one"
	for name, c := range map[string]struct{ make, at string }{
		"a line end":        {"git init -q 'in\nto'; cd 'in\nto'; " + first, "in\nto"},
		"a backslash":       {`git init -q 'in\to "it" #;'; cd 'in\to "it" #;'; ` + first, `in\to "it" #;`},
		"a linked tree":     {"git init -q main; cd main; " + first + "; git worktree add -q -b other ../'other one'", "other one"},
		"kept elsewhere":    {"git init -q --separate-git-dir 'the git' project; cd project; " + first, "project"},
		"in the repository": {"git init -q .; " + first, "."},
		"longer hashes":     {"git init -q --object-format=sha256 .; " + first, "."},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			top := t.TempDir()
			runs(t, top, c.make)
			dir := filepath.Join(top, c.at)
			// What a kolk that was killed has left is in the way.
			runs(t, dir, `at=$(git rev-parse --absolute-git-dir)/kolk-chapter-files; mkdir "$at"; echo > "$at/index.lock"`)
			runs(t, dir, "git config core.autocrlf true; printf 'own\\n' > own.txt; echo two > two.txt")
			mark, err := NewCommandCheckpointer(t.Context(), realRunner{}).MarkChapter(dir)
			if err != nil {
				t.Fatal(err)
			}
			// Their objects have to be of the kind that this repository has.
			if len(mark.Kept) != len(mark.Head) {
				t.Errorf("the files are in %q, and the last commit is %q", mark.Kept, mark.Head)
			}
			runs(t, dir, "echo by > own.txt; rm two.txt")
			if left, err := NewCommandCheckpointer(t.Context(), realRunner{}).RollbackChapter(dir, &mark); err != nil || len(left) > 0 {
				t.Fatal(left, err)
			}
			if own, two := readFile(t, dir, "own.txt"), readFile(t, dir, "two.txt"); own != "own\n" || two != "two\n" {
				t.Errorf("the person has %q and %q", own, two)
			}
			if left, _ := filepath.Glob(strings.TrimSpace(gitOut(t, dir, "rev-parse", "--absolute-git-dir")) + "/kolk-*"); len(left) > 0 {
				t.Errorf("%q is left", left)
			}
			// Their settings hold there: how their disk keeps permissions is one.
			runs(t, dir, "git config core.fileMode false; chmod +x own.txt")
			if changed, err := NewCommandCheckpointer(t.Context(), realRunner{}).HasChanges(dir, &mark); err != nil || changed {
				t.Errorf("a program is a change: %v, %v", changed, err)
			}
		})
	}
}
