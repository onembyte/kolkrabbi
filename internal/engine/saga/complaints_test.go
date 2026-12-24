package saga

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// complainingRepo is a repository in which git has something to say with every answer.
func complainingRepo(t *testing.T) string {
	t.Helper()
	dir := gitRepo(t)
	runGit(t, dir, "config", "core.fsyncObjectFiles", "true")
	return dir
}

func runGit(t *testing.T, dir string, args ...string) {
	t.Helper()
	result, err := realRunner{}.Run(context.Background(), "git "+quoteAll(args), dir)
	if err != nil || result.Failure != "" {
		t.Fatalf("git %v: %v %s", args, err, result.Failure)
	}
}

func TestAMarkHoldsWhatGitAnsweredAndNotItsComplaints(t *testing.T) {
	t.Parallel()
	dir := complainingRepo(t)
	checkpointer := NewCommandCheckpointer(context.Background(), realRunner{})
	mark, err := checkpointer.MarkChapter(dir)
	if err != nil {
		t.Fatal(err)
	}
	if mark.Snapshot != "" || len(mark.Untracked) != 0 || !isHex(mark.Head) {
		t.Errorf("the mark of a clean tree is %+v", mark)
	}
	if changed, err := checkpointer.HasChanges(dir, &mark); err != nil || changed {
		t.Errorf("a clean tree has changes: %v, %v", changed, err)
	}
	if changed, err := checkpointer.HasChanges(dir, nil); err != nil || changed {
		t.Errorf("a clean tree without a mark has changes: %v, %v", changed, err)
	}
}

func TestAChapterIsCommittedAndTakenBackWithAGitThatComplains(t *testing.T) {
	t.Parallel()
	for _, before := range []string{"committed\n", "the person's own\n"} {
		dir := complainingRepo(t)
		writeFile(t, dir, "user.txt", before)
		checkpointer := NewCommandCheckpointer(context.Background(), realRunner{})
		mark, err := checkpointer.MarkChapter(dir)
		if err != nil {
			t.Fatal(err)
		}
		writeFile(t, dir, "tracked.txt", "by the chapter\n")
		writeFile(t, dir, "made.txt", "by the chapter\n")
		if _, err := checkpointer.RollbackChapter(dir, &mark); err != nil {
			t.Fatalf("rollback: %v", err)
		}
		for name, want := range map[string]string{"tracked.txt": "committed\n", "made.txt": "<missing>", "user.txt": before} {
			if got := readFile(t, dir, name); got != want {
				t.Errorf("after the rollback %s is %q, want %q", name, got, want)
			}
		}

		writeFile(t, dir, "tracked.txt", "by the chapter\n")
		writeFile(t, dir, sagaArtifactName, "the saga\n") // it is there before a commit
		commit, err := checkpointer.CommitChapter(dir, 1, "one", &mark)
		if err != nil {
			t.Fatalf("commit: %v", err)
		}
		if !isHex(commit) {
			t.Errorf("the chapter's commit is %q", commit)
		}
		if got := readFile(t, dir, "user.txt"); got != before {
			t.Errorf("user.txt is %q, want %q", got, before)
		}
	}
}

// A rollback removes the files that are in one of git's lists and not in the other. A
// list that is cut somewhere makes files of the person look like the chapter's.
func TestARollbackReadsAListOfAnyLength(t *testing.T) {
	t.Parallel()
	const files = 6000
	name := func(i int) string { return fmt.Sprintf("%05d-%s", i, strings.Repeat("n", 200)) }
	for _, added := range []bool{false, true} { // whether the person has git keep them
		dir := gitRepo(t)
		for i := range files {
			writeFile(t, dir, name(i), "")
		}
		if added {
			runGit(t, dir, "add", "-A")
			runGit(t, dir, "commit", "--quiet", "-m", "many")
		}
		checkpointer := NewCommandCheckpointer(context.Background(), realRunner{})
		mark, err := checkpointer.MarkChapter(dir)
		if err != nil {
			t.Fatal(err)
		}
		// The chapter takes some from the front, so the list goes on where it was cut.
		for i := range 10 {
			if err := os.Remove(filepath.Join(dir, name(i))); err != nil {
				t.Fatal(err)
			}
		}
		writeFile(t, dir, "00000-by-the-chapter", "")
		runGit(t, dir, "add", "00000-by-the-chapter")
		writeFile(t, dir, "zzzzz-by-the-chapter", "")
		if _, err := checkpointer.RollbackChapter(dir, &mark); err != nil {
			t.Errorf("added %v: rollback: %.300v", added, err)
		}
		want := files - 10
		if added {
			want = files // the commit has them
		}
		entries, err := os.ReadDir(dir)
		if err != nil {
			t.Fatal(err)
		}
		if got := len(entries) - 3; got != want { // .git, tracked.txt, user.txt
			t.Errorf("added %v: %d of the person's files are left, want %d", added, got, want)
		}
	}
}
