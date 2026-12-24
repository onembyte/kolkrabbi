package saga

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// noCommit has a repository begin anew, before its first commit.
const noCommit = "rm -rf .git tracked.txt user.txt; git init -q -b main; git config user.email test@example.invalid; git config user.name Test; "

// notBegun are the projects over which no chapter begins, with a word of the reason.
var notBegun = map[string]struct{ before, says string }{
	"a conflict": {
		"echo theirs > user.txt; git stash -q; echo mine > user.txt; git commit -qam mine; git stash pop || true",
		"conflicts that are not resolved, and a chapter could not be taken back over those. Resolve them first: user.txt"},
	"a conflict before the first commit": {
		noCommit + "a=$(echo a | git hash-object -w --stdin); echo own > user.txt; printf '100644 %s 1\\tuser.txt\\n100644 %s 2\\tuser.txt\\n' $a $a | git update-index --index-info",
		"Resolve them first: user.txt"},
	"a file that is closed": {
		"echo own > user.txt; chmod 000 user.txt",
		"could not be taken back: error: open(\"user.txt\"): Permission denied"},
	"a merge": {
		"git checkout -qb other; echo theirs > user.txt; git commit -qam theirs; git checkout -q main; git merge -q --no-commit --no-ff other",
		"a merge is under way"},
	"a rebase": {
		"git checkout -qb other; echo theirs > user.txt; git commit -qam theirs; git checkout -q main; echo mine > user.txt; git commit -qam mine; git rebase other || true",
		"a rebase is under way"},
	"a rebase that is resolved": {
		"git checkout -qb other; echo theirs > user.txt; git commit -qam theirs; git checkout -q main; echo mine > user.txt; git commit -qam mine; git rebase other || true; echo both > user.txt; git add user.txt",
		"a rebase is under way"},
	"a rebase of the old kind": {
		"git checkout -qb other; echo theirs > user.txt; git commit -qam theirs; git checkout -q main; echo mine > user.txt; git commit -qam mine; git rebase --apply other || true",
		"a rebase is under way"},
	"a cherry-pick in a rebase": {
		"git checkout -qb other; echo theirs > user.txt; git commit -qam theirs; git checkout -q main; echo mine > user.txt; git commit -qam mine; echo more > user.txt; git commit -qam more; GIT_SEQUENCE_EDITOR='sed -i.bak s/^pick/edit/' git rebase -i HEAD~1 || true; git cherry-pick other || true",
		"is under way"},
	"a patch": {
		"git checkout -qb other; echo theirs > user.txt; git commit -qam theirs; git format-patch -1 --stdout > .git/p; git checkout -q main; echo mine > user.txt; git commit -qam mine; git am .git/p || true",
		"git am is under way"},
	"a bisect": {
		"echo two > user.txt; git commit -qam two; echo three > user.txt; git commit -qam three; git bisect start HEAD HEAD~2",
		"a bisect is under way"},
	"nobody to commit": {
		"git config user.name ''; echo own > user.txt",
		"saga: a chapter could not be committed, because git cannot say by whom: empty ident name (for <test@example.invalid>) not allowed. Tell it with git config, user.name and user.email"},
	"an author, and nobody who commits": {
		"git config user.name ''; git config author.name A",
		"git cannot say by whom: empty ident name"},
	"somebody who commits, and no author": {
		"git config user.name ''; git config committer.name C",
		"git cannot say by whom: empty ident name"},
	"nobody before the first commit": {
		noCommit + "git config user.name ''; echo own > user.txt",
		"git cannot say by whom: empty ident name"},
}

// A chapter that could not be taken back, or not be committed, does not begin: nothing is
// asked of a model, nothing changes, and it is no strike.
func TestAChapterThatCouldNotBeTakenBackDoesNotBegin(t *testing.T) {
	t.Parallel()
	for name, c := range notBegun {
		for _, chapter := range []ChapterStatus{"", StatusPending, StatusFailed} {
			t.Run(name+", "+string(chapter), func(t *testing.T) {
				t.Parallel()
				if name == "a file that is closed" && os.Geteuid() == 0 {
					t.Skip("root reads every file")
				}
				dir := gitRepo(t)
				runs(t, dir, c.before)
				before := tree(t, dir)
				var said strings.Builder
				worker, planner := &writingWorker{name: "made.txt"}, &plannerSpy{titles: []string{"one"}}
				runner := realRunnerFor(dir, worker)
				runner.Planner, runner.Out = planner, &said
				state := &SagaState{Goal: "g", Status: SagaStatusInProgress, MaxStrikes: 3}
				if chapter != "" {
					state.Chapters = []Chapter{{Number: 1, Title: "one", Status: chapter}}
				}
				_, err := runner.RunWake(context.Background(), dir, state)
				if err == nil || !strings.Contains(err.Error(), c.says) || strings.Contains(err.Error(), "\n") {
					t.Errorf("a wake says %v", err)
				}
				if made := readFile(t, dir, "made.txt"); planner.calls != 0 || made != "<missing>" {
					t.Errorf("%d plans, and made.txt is %q", planner.calls, made)
				}
				if after := tree(t, dir); after != before {
					t.Errorf("there was\n%s\nand is\n%s", before, after)
				}
				if got := readFile(t, dir, sagaArtifactName); got != "<missing>" || said.String() != "" || state.Strikes != 0 {
					t.Errorf("%d strikes, it said %q, and the saga is %q", state.Strikes, said.String(), got)
				}
				if chapter != "" && state.Chapters[0].Status != chapter {
					t.Errorf("the chapter is %s", state.Chapters[0].Status)
				}
			})
		}
	}
}

// Without a mark nobody knows what is the person's. Up to 1.3.7 their edits went with a
// rollback, and into a commit.
func TestNothingIsDoneWithoutAMark(t *testing.T) {
	t.Parallel()
	dir := gitRepo(t)
	runs(t, dir, "echo own > user.txt; echo own > own.txt")
	before := tree(t, dir)
	checkpointer := NewCommandCheckpointer(context.Background(), realRunner{})
	if left, err := checkpointer.RollbackChapter(dir, nil); err == nil || !strings.Contains(err.Error(), "no mark") {
		t.Errorf("a rollback leaves %q, %v", left, err)
	}
	if commit, err := checkpointer.CommitChapter(dir, 1, "one", nil); err == nil || !strings.Contains(err.Error(), "no mark") {
		t.Errorf("a commit is %q, %v", commit, err)
	}
	if after := tree(t, dir); after != before {
		t.Errorf("there was\n%s\nand is\n%s", before, after)
	}
}

// beforeTheFirst is what a person can have in a project that has no commit yet.
var beforeTheFirst = map[string]string{
	"nothing":                  "true",
	"a new file":               "echo own > own.txt",
	"a staged file":            "echo own > user.txt; git add user.txt",
	"a file staged in part":    "echo one > user.txt; git add user.txt; echo two > user.txt",
	"a staged file, removed":   "echo own > own.txt; git add own.txt; rm own.txt",
	"an executable":            "echo own > user.txt; chmod 755 user.txt; git add user.txt",
	"a file to be added later": "echo own > own.txt; git add -N own.txt",
	"some of each":             "echo own > own.txt; echo one > user.txt; echo a > a.txt; git add user.txt a.txt; echo two > user.txt",
}

// A new project has no commit to go back to.
func TestAChapterCanBeTheFirstCommit(t *testing.T) {
	t.Parallel()
	for name, own := range beforeTheFirst {
		for did, chapter := range map[string]string{
			"files":               "echo by > made.txt; echo by > tracked.txt",
			"staged":              "echo by > made.txt; echo by > tracked.txt; git add -A",
			"committed elsewhere": "git symbolic-ref HEAD refs/heads/other$$; echo by > made.txt; echo by > tracked.txt; git add -A; git commit -qm its",
			"committed":           "echo by > made.txt; echo by > tracked.txt; git add -A; git commit -qm its",
		} {
			t.Run(name+", "+did, func(t *testing.T) {
				t.Parallel()
				dir := gitRepo(t)
				runs(t, dir, noCommit+own)
				before := tree(t, dir)
				checkpointer := NewCommandCheckpointer(context.Background(), realRunner{})
				taken, err := checkpointer.MarkChapter(dir)
				if err != nil {
					t.Fatal(err)
				}
				if after := tree(t, dir); after != before {
					t.Errorf("the mark changed\n%s\nto\n%s", before, after)
				}
				mark := saved(t, taken)
				writeFile(t, dir, sagaArtifactName, "the saga\n")
				runs(t, dir, chapter)
				if _, err := checkpointer.RollbackChapter(dir, mark); err != nil {
					t.Fatal(err)
				}
				if after := tree(t, dir); after != before {
					t.Errorf("there was\n%s\nand is\n%s", before, after)
				}

				runs(t, dir, chapter)
				if moved, err := checkpointer.HeadMoved(dir, mark); err != nil || moved != strings.HasPrefix(did, "committed") {
					t.Errorf("moved: %v, %v", moved, err)
				}
				if commit, err := checkpointer.CommitChapter(dir, 1, "one", mark); err != nil || commit == "" {
					t.Fatalf("the commit is %q, %v", commit, err)
				}
				first := "saga(chapter 1): one\n\nSAGA.md\nmade.txt\ntracked.txt\n"
				if strings.HasPrefix(did, "committed") && (name == "nothing" || name == "a staged file, removed") {
					first = "its\n\nSAGA.md\nmade.txt\ntracked.txt\n" // which has nothing of the person's
				}
				if got := gitOut(t, dir, "log", "--root", "--format=%s", "--name-only"); got != first {
					t.Errorf("the commits have %q", got)
				}
				if after := tree(t, dir, "made.txt", "tracked.txt"); after != before {
					t.Errorf("the person had\n%s\nand has\n%s", before, after)
				}
				if moved, err := checkpointer.HeadMoved(dir, mark); err != nil || !moved {
					t.Errorf("moved after the commit: %v, %v", moved, err)
				}
			})
		}
	}
}

// The whole of a wake, with the attempt before it stopped, in a project without a commit.
func TestASagaBeginsInANewProject(t *testing.T) {
	t.Parallel()
	for end := range attemptEnds {
		for person, want := range map[string]string{
			"true":                    "A  staged.txt\n?? own.txt",
			"echo mine >> staged.txt": "AM staged.txt\n?? own.txt",
			"git add own.txt":         "A  own.txt\nA  staged.txt",
			"git commit -qm mine -- staged.txt; echo mine > mine.txt": "?? first.txt\n?? mine.txt\n?? own.txt\n?? tracked.txt",
		} {
			t.Run(end+", "+person, func(t *testing.T) {
				t.Parallel()
				dir := gitRepo(t)
				runs(t, dir, noCommit+"echo own > own.txt; echo own > staged.txt; git add staged.txt")
				if end == "refused by a hook" && strings.Contains(person, "commit") {
					person = strings.Replace(person, "commit", "commit -n", 1)
				}
				twice(t, dir, end, func() { runs(t, dir, "echo by the first | tee tracked.txt > first.txt") }, func() { runs(t, dir, person) })
				if got := committed(t, dir); got != "second.txt" {
					t.Errorf("the commit has %s", got)
				}
				status := strings.Split(strings.TrimSpace(gitOut(t, dir, "status", "--porcelain")), "\n")
				status = slices.DeleteFunc(status, func(line string) bool { return strings.HasSuffix(line, sagaArtifactName) })
				// Its files stay when there is a commit since: that is how its work stands.
				if end == "refused by a hook" { // which has staged them
					want = strings.Replace(want, "?? first.txt\n?? mine.txt\n?? own.txt\n?? tracked.txt", "A  first.txt\nA  tracked.txt\n?? mine.txt\n?? own.txt", 1)
				}
				if got := strings.Join(status, "\n"); got != want {
					t.Errorf("git says\n%s\nnot\n%s", got, want)
				}
			})
		}
	}
}

// Whatever the project and the settings are like, a mark has the files as they are.
func TestAMarkHasTheFilesAsTheyAre(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct{ before, files, staged string }{
		"commits are signed":              {"git config commit.gpgSign true; git config gpg.program false; echo own > user.txt", "own", "committed"},
		"the index is split":              {"git config core.splitIndex true; git update-index --split-index; echo half > user.txt; git add user.txt; echo own > user.txt", "own", "half"},
		"the index is in use":             {"echo own > user.txt; : > .git/index.lock", "own", "committed"},
		"a file that looks the same":      {"git config core.trustctime false; echo one > user.txt; touch -t 202001010000 user.txt; git add user.txt; echo own > user.txt; touch -t 202001010000 user.txt .git/index", "own", "one"},
		"some files are not here":         {"mkdir a b; echo a > a/a.txt; echo b > b/b.txt; git add .; git commit -qm more; git sparse-checkout set a; echo own > user.txt", "own", "committed"},
		"a folder of git's own elsewhere": {"mv .git ../elsewhere-$$; echo gitdir: $(cd ..; pwd)/elsewhere-$$ > .git; echo own > user.txt", "own", "committed"},
		"files in a repository inside":    {"git init -q in; git -C in -c user.name=n -c user.email=e commit -qm in --allow-empty; git add in 2>/dev/null; git commit -qm more; git -C in -c user.name=n -c user.email=e commit -qm two --allow-empty; echo own > user.txt", "own", "committed"},
	} {
		dir := gitRepo(t)
		runs(t, dir, c.before)
		mark, err := NewCommandCheckpointer(context.Background(), realRunner{}).MarkChapter(dir)
		if err != nil || mark.Snapshot == "" {
			t.Errorf("%s: %+v, %v", name, mark, err)
			continue
		}
		if files, staged := gitOut(t, dir, "show", mark.Snapshot+":user.txt"), gitOut(t, dir, "show", mark.Snapshot+"^2:user.txt"); files != c.files+"\n" || staged != c.staged+"\n" {
			t.Errorf("%s: the files are %q and what is staged %q", name, files, staged)
		}
		if name == "files in a repository inside" { // git calls that changed when it is not
			if in, is := gitOut(t, dir, "rev-parse", mark.Snapshot+":in"), gitOut(t, filepath.Join(dir, "in"), "rev-parse", "HEAD"); in != is {
				t.Errorf("%s: it is at %s, not %s", name, in, is)
			}
		} else if differ := gitOut(t, dir, "diff", "--name-only", mark.Snapshot); differ != "" {
			t.Errorf("%s: it differs in %q", name, differ)
		}
		if by := gitOut(t, dir, "show", "-s", "--format=%an %cn", mark.Snapshot, mark.Snapshot+"^2"); by != "kolk kolk\nkolk kolk\n" {
			t.Errorf("%s: it is by %s", name, by)
		}
		for _, own := range []string{"kolk-chapter-index", "kolk-chapter-index-names"} {
			if left := gitOut(t, dir, "rev-parse", "--git-path", own); readFile(t, dir, strings.TrimSpace(left)) != "<missing>" {
				t.Errorf("%s: %s is left", name, own)
			}
		}
	}
	// Nothing to note down but the commit.
	dir := gitRepo(t)
	runs(t, dir, "touch -t 202001010000 user.txt; echo own > own.txt")
	mark, err := NewCommandCheckpointer(context.Background(), realRunner{}).MarkChapter(dir)
	if err != nil || mark.Snapshot != "" || mark.Head+"\n" != gitOut(t, dir, "rev-parse", "HEAD") || !slices.Equal(mark.Untracked, []string{"own.txt"}) {
		t.Errorf("the mark is %+v, %v", mark, err)
	}
}

// A conflict that the last attempt has made goes back with the rest of it.
func TestAConflictOfTheLastAttemptIsTakenBack(t *testing.T) {
	t.Parallel()
	for _, own := range []string{"true", "echo own > user.txt; git add user.txt"} {
		dir := gitRepo(t)
		runs(t, dir, own)
		want := tree(t, dir, "second.txt")
		_, again := twice(t, dir, "stopped", func() {
			runs(t, dir, "a=$(echo a | git hash-object -w --stdin); printf '0 %s 0\\ttracked.txt\\n100644 %s 1\\ttracked.txt\\n100644 %s 2\\ttracked.txt\\n' $a $a $a | git update-index --index-info; echo conflict > tracked.txt")
			if got := gitOut(t, dir, "status", "--porcelain", "tracked.txt"); !strings.HasPrefix(got, "UD") {
				t.Fatalf("there is no conflict: %q", got)
			}
		}, func() {})
		if got := tree(t, dir, "second.txt"); got != want || committed(t, dir) != "second.txt" {
			t.Errorf("%s: there was\n%s\nand is\n%s\nand it says %q", own, want, got, again)
		}
	}
}

// A file that was only announced, with git add -N, stays the person's between two attempts.
func TestAnAnnouncedFileBetweenAttempts(t *testing.T) {
	t.Parallel()
	for person, want := range map[string]string{
		"true":                              " A own.txt\n own\n",
		"rm own.txt":                        "\n <missing>",
		"git add own.txt":                   "A  own.txt\n own\n",
		"git add own.txt; echo x > own.txt": "AM own.txt\n x\n",
		"echo x > x.txt; git add x.txt":     " A own.txt\nA  x.txt\n own\n",
		"echo x > own.txt":                  " A own.txt\n x\n",
		"git reset -q own.txt":              "?? own.txt\n own\n",
		"git reset -q own.txt; echo x > x.txt; git add x.txt": "A  x.txt\n?? own.txt\n own\n",
	} {
		for _, first := range []string{"echo by > tracked.txt", "echo by > tracked.txt; echo by > own.txt"} {
			want := want
			if first != "echo by > tracked.txt" && person == "git add own.txt" {
				want = " A own.txt\n own\n" // what they staged was the attempt's, and as it left it
			}
			if first != "echo by > tracked.txt" && strings.HasPrefix(person, "git reset") {
				want = strings.Replace(strings.Replace(want, "?? own.txt\n", "", 1), " own\n", "", 1)
				want = " A own.txt\n" + want + " own\n" // the attempt had changed it, and it is as it was
			}
			t.Run(first+", then "+person, func(t *testing.T) {
				t.Parallel()
				dir := gitRepo(t)
				runs(t, dir, "echo own > own.txt; git add -N own.txt")
				_, again := twice(t, dir, "stopped", func() { runs(t, dir, first) }, func() { runs(t, dir, person) })
				lines := strings.Split(strings.TrimSuffix(gitOut(t, dir, "status", "--porcelain"), "\n"), "\n")
				lines = slices.DeleteFunc(lines, func(line string) bool { return strings.HasSuffix(line, sagaArtifactName) })
				if got := strings.Join(lines, "\n") + "\n " + readFile(t, dir, "own.txt"); got != want {
					t.Errorf("there is %q, not %q; it says %q", got, want, again)
				}
			})
		}
	}
}

// A repository that cannot be read is not one whose commit has moved.
func TestAnUnreadableHeadIsAnError(t *testing.T) {
	t.Parallel()
	dir := gitRepo(t)
	runs(t, dir, "rm -rf .git; echo gitdir: nowhere > .git")
	if _, err := NewCommandCheckpointer(context.Background(), realRunner{}).HeadMoved(dir, &ChapterMark{Head: "abc1234"}); err == nil {
		t.Error("it is not")
	}
}

// Git stash, which 1.3.7 made its marks with, has a file that was taken out of git and is
// still there among the files. Nobody has announced that one.
func TestARollbackToAMarkOfAnEarlierVersion(t *testing.T) {
	t.Parallel()
	dir := gitRepo(t)
	runs(t, dir, "git rm -q --cached user.txt")
	want := tree(t, dir)
	mark := &ChapterMark{Snapshot: strings.TrimSpace(gitOut(t, dir, "stash", "create")), Untracked: []string{"user.txt"}, Head: strings.TrimSpace(gitOut(t, dir, "rev-parse", "HEAD"))}
	runs(t, dir, "echo by > tracked.txt; echo by > made.txt")
	if left, err := NewCommandCheckpointer(context.Background(), realRunner{}).RollbackChapter(dir, mark); err != nil || len(left) > 0 {
		t.Errorf("a rollback leaves %q, %v", left, err)
	}
	if got := tree(t, dir); got != want {
		t.Errorf("there was\n%s\nand is\n%s", want, got)
	}
}

// Git add passes over some files of the person, and says nothing. What is not in the mark looks
// like the chapter's, and a rollback takes it back.
func TestAMarkHasWhatGitAddPassesOver(t *testing.T) {
	t.Parallel()
	const project = "mkdir out in; echo 1 > out/a.txt; echo 1 > out/b.txt; echo 1 > in/c.txt; git add .; git commit -qm more; "
	for name, before := range map[string]string{
		"an edit outside of the sparse checkout":  project + "git sparse-checkout set --cone in; mkdir -p out; echo own > out/a.txt",
		"the same, by patterns":                   project + "git sparse-checkout set --no-cone in; mkdir -p out; echo own > out/a.txt",
		"one that is deleted there":               project + "git sparse-checkout set --cone in; git update-index --no-skip-worktree out/a.txt",
		"a repository inside that is not watched": "git init -q in; " + inner + "commit -qm one --allow-empty; git add in 2>/dev/null; printf '[submodule \"in\"]\\n\\tpath = in\\n\\turl = ./in\\n\\tignore = all\\n' > .gitmodules; git add .gitmodules; git commit -qm more; " + inner + "commit -qm two --allow-empty",
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			dir := gitRepo(t)
			runs(t, dir, before)
			state := func() string {
				return gitOut(t, dir, "status", "--porcelain", "--ignore-submodules=none") + readFile(t, dir, "out/a.txt") + gitOut(t, dir, "ls-files", "--stage")
			}
			was := state()
			checkpointer := commandCheckpointer{ctx: context.Background(), runner: realRunner{}}
			mark, err := checkpointer.MarkChapter(dir)
			if err != nil {
				t.Fatal(err)
			}
			if changed, _, err := checkpointer.chapterPaths(dir, &mark); err != nil || len(changed) > 0 {
				t.Errorf("before the chapter it has changed %q, %v", changed, err)
			}
			runs(t, dir, "echo by > tracked.txt")
			if left, err := checkpointer.RollbackChapter(dir, &mark); err != nil || len(left) > 0 {
				t.Errorf("%q stay, %v", left, err)
			}
			if got := state(); got != was {
				t.Errorf("it was\n%s\nand is\n%s", was, got)
			}
		})
	}
}

// dated is a runner in whose environment the person has set a date.
type dated struct{ realRunner }

func (r dated) Answer(ctx context.Context, command, dir string) (CommandResult, error) {
	return r.realRunner.Answer(ctx, "export GIT_AUTHOR_DATE=nonsense; "+command, dir)
}

// stopped is a runner whose first command the person stops while it runs.
type stopped struct {
	realRunner
	stop context.CancelFunc
}

func (r stopped) Answer(context.Context, string, string) (CommandResult, error) {
	r.stop()
	return CommandResult{Failure: "signal: killed", ExitCode: -1}, nil
}

// What is wrong is in git's own words: it can be something else than a name.
func TestAMarkSaysWhatGitSaysOfTheAuthor(t *testing.T) {
	t.Parallel()
	_, err := NewCommandCheckpointer(context.Background(), dated{}).MarkChapter(gitRepo(t))
	if err == nil || !strings.Contains(err.Error(), "by whom: invalid date format: nonsense. ") {
		t.Errorf("it says %v", err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	if _, err := NewCommandCheckpointer(ctx, stopped{stop: cancel}).MarkChapter(gitRepo(t)); !errors.Is(err, context.Canceled) {
		t.Errorf("stopped, it says %v", err)
	}
}
