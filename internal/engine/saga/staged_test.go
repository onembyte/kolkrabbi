package saga

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// What the person can have in their project when a chapter begins.
var theirs = map[string]string{
	"nothing":                   "true",
	"an edit":                   "echo own > user.txt",
	"a staged edit":             "echo own > user.txt; git add user.txt",
	"an edit staged in part":    "echo one > user.txt; git add user.txt; echo two > user.txt",
	"a new file":                "echo own > own.txt",
	"a staged new file":         "echo own > own.txt; git add own.txt",
	"a new file staged in part": "echo one > own.txt; git add own.txt; echo two > own.txt",
	"a deleted file":            "rm user.txt",
	"a staged deletion":         "git rm -q user.txt",
	"a file taken out of git":   "git rm -q --cached user.txt",
	"a file to be added later":  "echo own > own.txt; git add -N own.txt",
	"an ignored one, for later": "echo '*.log' > .git/info/exclude; echo own > own.log; git add -N -f own.log",
	"a staged edit, taken back": "echo own > user.txt; git add user.txt; echo committed > user.txt",
	"an executable":             "chmod 755 user.txt",
	"a moved file":              "git mv user.txt own.txt",
	"a folder for a file":       "echo '*.log' > .git/info/exclude; rm user.txt; mkdir user.txt; echo own > user.txt/own.txt; echo own > user.txt/own.log",
	"only ignored ones in it":   "echo '*.log' > .git/info/exclude; rm user.txt; mkdir user.txt; echo own > user.txt/own.log",
	"a folder for a staged one": "echo own > own.txt; git add own.txt; rm own.txt; mkdir own.txt; echo own > own.txt/own.txt",
	"a repository":              "mkdir own; echo own > own/own.txt; git init -q own; git -C own -c user.name=n -c user.email=n@e commit -q --allow-empty -m one",
	"some of each":              "echo own > own.txt; git add own.txt; echo two > two.txt; echo one > user.txt; git add user.txt; echo two > user.txt",
}

// tree is what is staged, what is not, and what each file holds. The saga's own file, and
// the names in except, are left out.
func tree(t *testing.T, dir string, except ...string) string {
	t.Helper()
	except = append(except, sagaArtifactName)
	var b strings.Builder
	for _, line := range strings.Split(gitOut(t, dir, "status", "--porcelain", "--no-renames")+gitOut(t, dir, "ls-files", "--stage"), "\n") {
		if fields := strings.Fields(line); len(fields) > 0 && !slices.Contains(except, fields[len(fields)-1]) {
			b.WriteString(line + "\n")
		}
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range entries {
		if entry.Name() != ".git" && !slices.Contains(except, entry.Name()) {
			b.WriteString(entry.Name() + ": " + readFile(t, dir, entry.Name()))
			if entry.IsDir() {
				b.WriteString(readFile(t, dir, entry.Name()+"/own.txt") + readFile(t, dir, entry.Name()+"/own.log"))
			}
		}
	}
	return b.String()
}

func runs(t *testing.T, dir, command string) {
	t.Helper()
	if result, err := (realRunner{}).Run(context.Background(), command, dir); err != nil || result.Failure != "" {
		t.Fatalf("%s: %v %s %s", command, err, result.Failure, result.Said)
	}
}

func eachOfTheirs(t *testing.T, chapters map[string]string, run func(t *testing.T, dir, chapter string, checkpointer GitCheckpointer)) {
	for before, theirs := range theirs {
		for name, chapter := range chapters {
			t.Run(before+", "+name, func(t *testing.T) {
				t.Parallel()
				dir := gitRepo(t)
				runs(t, dir, theirs)
				run(t, dir, chapter, NewCommandCheckpointer(context.Background(), realRunner{}))
			})
		}
	}
}

// Whatever a chapter did to the files and to what is staged, all of it is as it was.
func TestARollbackPutsBackWhatWasStagedToo(t *testing.T) {
	t.Parallel()
	eachOfTheirs(t, map[string]string{
		"nothing":            "true",
		"files":              "echo by > tracked.txt; echo by > made.txt",
		"everything staged":  "echo by > tracked.txt; echo by > made.txt; git add -A",
		"nothing staged now": "echo by > tracked.txt; git reset -q",
		"the person's file":  "echo by >> user.txt; git add -A",
		"a file removed":     "git rm -q tracked.txt",
	}, func(t *testing.T, dir, chapter string, checkpointer GitCheckpointer) {
		untracked := strings.Contains(gitOut(t, dir, "status", "--porcelain"), "?? user.txt")
		if untracked && strings.Contains(chapter, ">> user.txt") {
			t.Skip("a mark does not have the text of a file that is not in git")
		}
		want := tree(t, dir)
		mark, err := checkpointer.MarkChapter(dir)
		if err != nil {
			t.Fatal(err)
		}
		writeFile(t, dir, sagaArtifactName, "the saga\n")
		runs(t, dir, chapter)
		if _, err := checkpointer.RollbackChapter(dir, saved(t, mark)); err != nil {
			t.Fatal(err)
		}
		if got := readFile(t, dir, sagaArtifactName); got != "the saga\n" {
			t.Errorf("the saga's file is %q", got)
		}
		if got := tree(t, dir); got != want {
			t.Errorf("there was\n%s\nand is\n%s", want, got)
		}
	})
}

// A commit has what the chapter did, and no more. What the person had staged stays
// staged, and what they had not stays that way.
func TestAChapterCommitLeavesWhatThePersonStaged(t *testing.T) {
	t.Parallel()
	eachOfTheirs(t, map[string]string{
		"files":             "echo by > tracked.txt; echo by > made.txt",
		"nothing staged":    "echo by > tracked.txt; echo by > made.txt; git reset -q",
		"its files staged":  "echo by > tracked.txt; echo by > made.txt; git add tracked.txt made.txt",
		"everything staged": "echo by > tracked.txt; echo by > made.txt; git add -A",
		"one that is gone":  "echo by > tracked.txt; echo by > made.txt; echo by > gone.txt; git add gone.txt; rm gone.txt",
		// A chapter can have made commits by itself, with what is the person's in them.
		"everything committed":       "echo by > tracked.txt; echo by > made.txt; git add -A 2>/dev/null; git commit -qm its",
		"what is staged committed":   "echo by > tracked.txt; echo by > made.txt; git add tracked.txt made.txt; git commit -qm its",
		"what is in git committed":   "echo by > made.txt; git add made.txt; echo by > tracked.txt; git commit -qam its",
		"committed, and then more":   "echo by > tracked.txt; git add -A 2>/dev/null; git commit -qm its; echo by > made.txt; git add made.txt",
		"committed on a branch":      "git checkout -q -b other; echo by > tracked.txt; echo by > made.txt; git add -A 2>/dev/null; git commit -qm its",
		"committed with the last":    "echo by > tracked.txt; echo by > made.txt; git add -A 2>/dev/null; git commit -q --amend -m its",
		"committed, and then unmade": "echo by > tracked.txt; echo by > made.txt; git add -A 2>/dev/null; git commit -qm its; git reset -q --soft HEAD~1; git commit -qm again",
	}, func(t *testing.T, dir, chapter string, checkpointer GitCheckpointer) {
		want, at := tree(t, dir, "tracked.txt", "made.txt"), strings.TrimSpace(gitOut(t, dir, "rev-parse", "HEAD"))
		mark, err := checkpointer.MarkChapter(dir)
		if err != nil {
			t.Fatal(err)
		}
		writeFile(t, dir, sagaArtifactName, "the saga\n")
		runs(t, dir, chapter)
		if changed, err := checkpointer.HasChanges(dir, &mark); err != nil || !changed {
			t.Errorf("the chapter has changes: %v, %v", changed, err)
		}
		if _, err := checkpointer.CommitChapter(dir, 1, "one", &mark); err != nil {
			t.Fatal(err)
		}
		if got := gitOut(t, dir, "diff", "--name-status", at, "HEAD"); got != "A\tSAGA.md\nA\tmade.txt\nM\ttracked.txt\n" {
			t.Errorf("the commits have %q", got)
		}
		if log := gitOut(t, dir, "log", "--format=", "--name-only", at+"..HEAD"); strings.Contains(log, "user.txt") && !strings.Contains(chapter, "--amend") || strings.Contains(log, "own") || strings.Contains(log, "two.txt") {
			t.Errorf("one of the commits has something of the person's: %q", log)
		}
		if status := gitOut(t, dir, "status", "--porcelain", "--", "tracked.txt", "made.txt", sagaArtifactName); status != "" {
			t.Errorf("of the chapter's files there is %q", status)
		}
		if got := tree(t, dir, "tracked.txt", "made.txt"); got != want {
			t.Errorf("the person had\n%s\nand has\n%s", want, got)
		}
		if extra, _ := filepath.Glob(filepath.Join(dir, ".git", "kolk*")); len(extra) != 0 {
			t.Errorf("%q is left in the repository", extra)
		}
	})
}

// A chapter that only staged what was there has done nothing.
func TestStagingThePersonsFilesIsNoChange(t *testing.T) {
	t.Parallel()
	dir := gitRepo(t)
	runs(t, dir, theirs["some of each"])
	checkpointer := NewCommandCheckpointer(context.Background(), realRunner{})
	mark, err := checkpointer.MarkChapter(dir)
	if err != nil {
		t.Fatal(err)
	}
	runs(t, dir, "git add -A")
	if changed, err := checkpointer.HasChanges(dir, &mark); err != nil || changed {
		t.Errorf("there are changes: %v, %v", changed, err)
	}
}

// A file that the chapter has git ignore and forget is still there, and gone from the commit.
func TestAChapterMayTakeAFileOutOfGit(t *testing.T) {
	t.Parallel()
	dir := gitRepo(t)
	runs(t, dir, theirs["an edit staged in part"])
	checkpointer := NewCommandCheckpointer(context.Background(), realRunner{})
	mark, err := checkpointer.MarkChapter(dir)
	if err != nil {
		t.Fatal(err)
	}
	writeFile(t, dir, sagaArtifactName, "the saga\n")
	runs(t, dir, "echo tracked.txt > .gitignore; git rm -q --cached tracked.txt")
	if _, err := checkpointer.CommitChapter(dir, 1, "one", &mark); err != nil {
		t.Fatal(err)
	}
	if got := gitOut(t, dir, "show", "--format=", "--name-status", "HEAD"); got != "A\t.gitignore\nA\tSAGA.md\nD\ttracked.txt\n" {
		t.Errorf("the commit has %q", got)
	}
	if got := readFile(t, dir, "tracked.txt"); got != "committed\n" {
		t.Errorf("the file is %q", got)
	}
	if status := gitOut(t, dir, "status", "--porcelain"); status != "MM user.txt\n" {
		t.Errorf("there is %q", status)
	}
}

func TestAChapterMayAddAnIgnoredFileAndDeleteAStagedOne(t *testing.T) {
	t.Parallel()
	dir := gitRepo(t)
	runs(t, dir, theirs["a staged new file"])
	checkpointer := NewCommandCheckpointer(context.Background(), realRunner{})
	mark, err := checkpointer.MarkChapter(dir)
	if err != nil {
		t.Fatal(err)
	}
	writeFile(t, dir, sagaArtifactName, "the saga\n")
	runs(t, dir, "echo '*.log' > .gitignore; echo by > kept.log; echo by > other.log; git add -f kept.log; rm own.txt")
	if _, err := checkpointer.CommitChapter(dir, 1, "one", &mark); err != nil {
		t.Fatal(err)
	}
	if got := gitOut(t, dir, "show", "--format=", "--name-status", "HEAD"); got != "A\t.gitignore\nA\tSAGA.md\nA\tkept.log\n" {
		t.Errorf("the commit has %q", got)
	}
	if status := gitOut(t, dir, "status", "--porcelain"); status != "" {
		t.Errorf("there is %q", status)
	}
}

// A folder in the place of a file is not a file. Its commit has what is in it, but for what
// git ignores.
func TestAChapterMayMakeAFolderOfAFile(t *testing.T) {
	t.Parallel()
	dir := gitRepo(t)
	runs(t, dir, "echo '*.log' > .git/info/exclude; echo own > user.txt")
	checkpointer := NewCommandCheckpointer(context.Background(), realRunner{})
	mark, err := checkpointer.MarkChapter(dir)
	if err != nil {
		t.Fatal(err)
	}
	writeFile(t, dir, sagaArtifactName, "the saga\n")
	runs(t, dir, "rm tracked.txt; mkdir tracked.txt; echo by > tracked.txt/x; echo by > tracked.txt/x.log")
	if _, err := checkpointer.CommitChapter(dir, 1, "one", &mark); err != nil {
		t.Fatal(err)
	}
	if got := gitOut(t, dir, "show", "--format=", "--name-status", "--no-renames", "HEAD"); got != "A\tSAGA.md\nD\ttracked.txt\nA\ttracked.txt/x\n" {
		t.Errorf("the commit has %q", got)
	}
	if status := gitOut(t, dir, "status", "--porcelain"); status != " M user.txt\n" {
		t.Errorf("git says %q", status)
	}
}

// An editor can hold the person's index for a moment. What is staged then must not take
// the chapter back.
func TestAChapterCommitCountsWhileTheIndexIsLocked(t *testing.T) {
	t.Parallel()
	dir := gitRepo(t)
	runs(t, dir, theirs["a staged edit"])
	writeFile(t, dir, ".git/hooks/pre-commit", "#!/bin/sh\ntouch .git/index.lock\n")
	runs(t, dir, "chmod +x .git/hooks/pre-commit")
	checkpointer := NewCommandCheckpointer(context.Background(), realRunner{})
	mark, err := checkpointer.MarkChapter(dir)
	if err != nil {
		t.Fatal(err)
	}
	writeFile(t, dir, sagaArtifactName, "the saga\n")
	writeFile(t, dir, "tracked.txt", "by\n")
	if _, err := checkpointer.CommitChapter(dir, 1, "one", &mark); err != nil {
		t.Fatal(err)
	}
	runs(t, dir, "rm .git/index.lock")
	if status := gitOut(t, dir, "status", "--porcelain"); status != "M  user.txt\n" {
		t.Errorf("there is %q", status)
	}
}

// A hook may change what is committed, as a formatter does.
func TestAHookMayChangeAChaptersCommit(t *testing.T) {
	t.Parallel()
	dir := gitRepo(t)
	runs(t, dir, theirs["a staged edit"])
	writeFile(t, dir, ".git/hooks/pre-commit", "#!/bin/sh\necho formatted >> tracked.txt\nmkdir -p sub && cd sub && git add ../tracked.txt\n")
	runs(t, dir, "chmod +x .git/hooks/pre-commit")
	checkpointer := NewCommandCheckpointer(context.Background(), realRunner{})
	mark, err := checkpointer.MarkChapter(dir)
	if err != nil {
		t.Fatal(err)
	}
	writeFile(t, dir, sagaArtifactName, "the saga\n")
	writeFile(t, dir, "tracked.txt", "by\n")
	if _, err := checkpointer.CommitChapter(dir, 1, "one", &mark); err != nil {
		t.Fatal(err)
	}
	if got := gitOut(t, dir, "show", "HEAD:tracked.txt"); got != "by\nformatted\n" {
		t.Errorf("the commit has %q", got)
	}
	if status := gitOut(t, dir, "status", "--porcelain"); status != "M  user.txt\n" {
		t.Errorf("there is %q", status)
	}
}

// A commit in the middle of a merge is that merge, whatever is in it. A rollback would
// take back what the person has resolved, and a wake costs money for nothing.
func TestASagaLeavesAMergeOfThePersonAlone(t *testing.T) {
	t.Parallel()
	for name, command := range map[string]string{
		"a merge":       "git merge -q --no-commit --no-ff other",
		"with conflict": "git checkout -q main; echo mine > user.txt; git commit -qam mine; git merge -q other || true",
		"a cherry-pick": "git checkout -q main; echo mine > user.txt; git commit -qam mine; git cherry-pick other || true",
		"a revert":      "echo mine > user.txt; git commit -qam mine; echo more > user.txt; git commit -qam more; git revert HEAD~1 || true",
	} {
		dir := gitRepo(t)
		runs(t, dir, "git checkout -q -b other; echo theirs > user.txt; git commit -qam theirs; git checkout -q main; "+command)
		checkpointer := NewCommandCheckpointer(context.Background(), realRunner{})
		mark := &ChapterMark{Head: strings.TrimSpace(gitOut(t, dir, "rev-parse", "HEAD")), Exact: true}
		head := gitOut(t, dir, "rev-parse", "HEAD")
		before := tree(t, dir)
		writeFile(t, dir, sagaArtifactName, "the saga\n")
		commit, err := checkpointer.CommitChapter(dir, 1, "one", mark)
		if err == nil || !strings.Contains(err.Error(), "under way") {
			t.Errorf("%s: a commit is %q, %v", name, commit, err)
		}
		if _, err := checkpointer.RollbackChapter(dir, mark); err == nil || !strings.Contains(err.Error(), "under way") {
			t.Errorf("%s: a rollback: %v", name, err)
		}
		planner := &plannerSpy{titles: []string{"one"}}
		runner := realRunnerFor(dir, &writingWorker{name: "made.txt"})
		runner.Planner = planner
		if _, err := runner.RunWake(context.Background(), dir, &SagaState{Goal: "g"}); err == nil || !strings.Contains(err.Error(), "under way") || planner.calls != 0 {
			t.Errorf("%s: a wake asked for %d plans: %v", name, planner.calls, err)
		}
		if gitOut(t, dir, "rev-parse", "HEAD") != head || tree(t, dir) != before {
			t.Errorf("%s: something changed", name)
		}
	}
}

// Git gives a file that it writes the line endings of the project's rules. One that the
// chapter did not change is not written.
func TestARollbackLeavesThePersonsLineEndings(t *testing.T) {
	t.Parallel()
	dir := gitRepo(t)
	runs(t, dir, "echo '* text=auto' > .gitattributes; git add .; git commit -qm rules")
	writeFile(t, dir, "user.txt", "own\r\n")
	checkpointer := NewCommandCheckpointer(context.Background(), realRunner{})
	mark, err := checkpointer.MarkChapter(dir)
	if err != nil {
		t.Fatal(err)
	}
	runs(t, dir, "echo by > tracked.txt")
	if _, err := checkpointer.RollbackChapter(dir, saved(t, mark)); err != nil {
		t.Fatal(err)
	}
	if got := readFile(t, dir, "user.txt") + readFile(t, dir, "tracked.txt"); got != "own\r\ncommitted\n" {
		t.Errorf("the files are %q", got)
	}
}
