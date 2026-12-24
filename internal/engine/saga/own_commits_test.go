package saga

import (
	"context"
	"fmt"
	"os"
	"strings"
	"testing"
)

// itCommits are the ways in which a chapter can commit by itself. SAGA.md is there.
var itCommits = map[string]struct {
	does string
	says string // after "The chapter had ", without the hashes
}{
	"its files":        {"echo by > made.txt; echo by > tracked.txt; git add made.txt tracked.txt; git commit -qm its -- made.txt tracked.txt", "made commits. They are not on main now, and git keeps them for some weeks: its"},
	"two, and more":    {"echo by > made.txt; git add made.txt; git commit -qm its -- made.txt; echo by > tracked.txt; git commit -qm more -- tracked.txt; echo by > rest.txt; git add rest.txt; echo by >> made.txt", "made commits. They are not on main now, and git keeps them for some weeks: more, its"},
	"everything":       {"echo by > made.txt; echo by > tracked.txt; git add -A 2>/dev/null; git commit -qm its", "made commits. They are not on main now, and git keeps them for some weeks: its"},
	"the last one":     {"echo by > tracked.txt; git add tracked.txt; git commit -q --amend -m its", "made commits. They are not on main now, and git keeps them for some weeks: its"},
	"on a branch":      {"git checkout -q -b other; echo by > made.txt; git add made.txt; git commit -qm its -- made.txt", "switched to another branch. You are back on main.|The chapter had made commits. They are not on main now, and still on other: its"},
	"on both":          {"git checkout -q -b other; echo by > made.txt; git add made.txt; git commit -qm its -- made.txt; git branch -f main other", "switched to another branch. You are back on main.|The chapter had made commits. They are not on main now, and still on other: its"},
	"on no branch":     {"git checkout -q --detach; echo by > made.txt; git add made.txt; git commit -qm its -- made.txt", "switched to another branch. You are back on main.|The chapter had made commits. They are not on main now, and git keeps them for some weeks: its"},
	"on a renamed one": {"git branch -m other; echo by > made.txt; git add made.txt; git commit -qm its -- made.txt", "switched to another branch. You are back on main.|The chapter had made commits. They are not on main now, and still on other: its"},
	"a new beginning":  {"git checkout -q --orphan other; git reset -q; echo by > made.txt; git add made.txt; git commit -qm its", "switched to another branch. You are back on main.|The chapter had made commits. They are not on main now, and still on other: its"},
	"none, elsewhere":  {"git checkout -q -b other; echo by > made.txt", "switched to another branch. You are back on main."},
	"and pushed them":  {"git init -q --bare .git/there; git remote add there .git/there; echo by > made.txt; git add made.txt; git commit -qm its -- made.txt; git push -q there main 2>/dev/null", "made commits. They are not on main now, and still on there/main: its"},
}

func whereIsHead(t *testing.T, dir string) string {
	t.Helper()
	return gitOut(t, dir, "rev-parse", "--symbolic-full-name", "HEAD") + gitOut(t, dir, "rev-parse", "HEAD")
}

// What a chapter has committed is taken back with the rest of it. The person is on the same
// branch, which is where it was, with the same files and the same things staged.
func TestARollbackTakesBackCommits(t *testing.T) {
	t.Parallel()
	chapters := map[string]string{}
	for name, how := range itCommits {
		chapters[name] = how.does
	}
	eachOfTheirs(t, chapters, func(t *testing.T, dir, chapter string, _ GitCheckpointer) {
		var said []string
		checkpointer := commandCheckpointer{ctx: context.Background(), runner: realRunner{}, say: func(format string, args ...any) { said = append(said, fmt.Sprintf(format, args...)) }}
		want, at := tree(t, dir), whereIsHead(t, dir)
		writeFile(t, dir, sagaArtifactName, "the saga\n")
		mark, err := checkpointer.MarkChapter(dir)
		if err != nil {
			t.Fatal(err)
		}
		runs(t, dir, chapter)
		if left, err := checkpointer.RollbackChapter(dir, &mark); err != nil || len(left) > 0 {
			t.Fatalf("%q, %v", left, err)
		}
		if got := whereIsHead(t, dir); got != at {
			t.Errorf("the person was at %s and is at %s", at, got)
		}
		if got := tree(t, dir); got != want {
			t.Errorf("there was\n%s\nand is\n%s", want, got)
		}
		if got := readFile(t, dir, sagaArtifactName); got != "the saga\n" {
			t.Errorf("the saga's file is %q", got)
		}
		says := ""
		for _, how := range itCommits {
			if how.does == chapter {
				says = "The chapter had " + how.says
			}
		}
		got := said
		for i, line := range got {
			before, names, _ := strings.Cut(line, ": ")
			var commits []string
			for _, name := range strings.Split(names, ", ") {
				hash, subject, _ := strings.Cut(name, " ")
				if names != "" && gitOut(t, dir, "log", "-1", "--format=%s", hash) != subject+"\n" {
					t.Errorf("%q is no commit", name)
				}
				commits = append(commits, subject)
			}
			if names != "" {
				got[i] = before + ": " + strings.Join(commits, ", ")
			}
		}
		if strings.Join(got, "|") != says {
			t.Errorf("it says %q, not %q", strings.Join(got, "|"), says)
		}
	})
}

// A chapter that has committed all of its work has changes to check, and nothing to commit.
func TestAChapterThatCommittedItselfIsCommitted(t *testing.T) {
	t.Parallel()
	for name, how := range itCommits {
		for before, person := range map[string]string{"nothing": "true", "an edit": "echo own > user.txt", "a staged edit": "echo own > user.txt; git add user.txt", "ignored": "echo x.log > .git/info/exclude; echo own > x.log"} {
			t.Run(name+", "+before, func(t *testing.T) {
				t.Parallel()
				dir := gitRepo(t)
				runs(t, dir, person)
				writeFile(t, dir, sagaArtifactName, "the saga\n")
				runs(t, dir, "git add SAGA.md; git commit -qm saga -- SAGA.md")
				checkpointer := NewCommandCheckpointer(context.Background(), realRunner{})
				mark, err := checkpointer.MarkChapter(dir)
				if err != nil {
					t.Fatal(err)
				}
				if changed, err := checkpointer.HasChanges(dir, &mark); err != nil || changed {
					t.Errorf("there are changes before it began: %v, %v", changed, err)
				}
				runs(t, dir, how.does)
				if changed, err := checkpointer.HasChanges(dir, &mark); err != nil || !changed {
					t.Errorf("there are changes: %v, %v", changed, err)
				}
				commit, err := checkpointer.CommitChapter(dir, 1, "one", &mark)
				if err != nil {
					t.Fatal(err)
				}
				if got := gitOut(t, dir, "rev-parse", "--short", "HEAD"); got != commit+"\n" {
					t.Errorf("the commit is %s, and HEAD %s", commit, got)
				}
				subject := gitOut(t, dir, "log", "-1", "--format=%s")
				all := name != "two, and more" && name != "none, elsewhere" && name != "a new beginning"
				if before == "a staged edit" && name == "the last one" || strings.HasSuffix(before, " edit") && name == "everything" {
					all = false // it had something of the person's
				}
				if (subject != "saga(chapter 1): one\n") != all {
					t.Errorf("the last commit is %q", subject)
				}
				if got := gitOut(t, dir, "status", "--porcelain"); got != "" && got != " M user.txt\n" && got != "M  user.txt\n" {
					t.Errorf("there is %q", got)
				}
			})
		}
	}
}

// The checks of the project run on it like on any other.
func TestTheGatesRunOnWhatAChapterCommittedItself(t *testing.T) {
	t.Parallel()
	for _, before := range []string{"true", "echo own > user.txt"} {
		for _, gate := range []string{"true", "test ! -f made.txt"} {
			dir := gitRepo(t)
			runs(t, dir, before)
			at := whereIsHead(t, dir)
			state := &SagaState{Goal: "g", Status: SagaStatusInProgress, MaxStrikes: 5, Chapters: []Chapter{{Number: 1, Title: "one", Status: StatusPending}}}
			writeFile(t, dir, sagaArtifactName, FormatSagaMarkdown(state))
			var out strings.Builder
			runner := &SagaRunner{Runner: realRunner{}, Write: os.WriteFile, Out: &out, Detector: fixedDetector{{Name: "gate", Command: gate}}, Worker: &worksAgain{do: []func() error{
				func() error { runs(t, dir, "echo by > made.txt; git add -A; git commit -qm its"); return nil },
			}}}
			err := runner.RunChapter(context.Background(), dir, state, 0)
			chapter := state.Chapters[0]
			if gate == "true" {
				if err != nil || chapter.Status != StatusDone || chapter.Commit == "" || !strings.HasPrefix(gitOut(t, dir, "rev-parse", "HEAD"), chapter.Commit) {
					t.Errorf("%s: %v, and the chapter is %+v", before, err, chapter)
				}
				continue
			}
			if err == nil || chapter.Status != StatusFailed || state.Strikes != 1 || whereIsHead(t, dir) != at || readFile(t, dir, "made.txt") != "<missing>" {
				t.Errorf("%s: %v, and the chapter is %+v, at %s", before, err, chapter, whereIsHead(t, dir))
			}
			if !strings.Contains(out.String(), "They are not on main now") {
				t.Errorf("it says %q", out.String())
			}
		}
	}
}

// A person can be on no branch, or on one that has no commit yet.
func TestARollbackGoesBackToWhereThePersonWas(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct{ before, chapter, says string }{
		"on no branch":           {"git checkout -q --detach", "echo by > made.txt; git add -A; git commit -qm its", "They are not on your branch now, and git keeps them"},
		"on no branch, to one":   {"git checkout -q --detach", "git checkout -q -b other; echo by > made.txt; git add -A; git commit -qm its", "They are not on your branch now, and still on other"},
		"on a strange one":       {"git checkout -q -b \"it's;%d&\\$x\"", "echo by > made.txt; git add -A; git commit -qm \"100% 'its'\"", "They are not on it's;%d&$x now, and git keeps them for some weeks: "},
		"on it from another":     {"git checkout -q -b \"it's;%d&\\$x\"", "git checkout -q main; echo by > made.txt; git add -A; git commit -qm its", "You are back on it's;%d&$x.\nThe chapter had made commits. They are not on it's;%d&$x now, and still on main"},
		"on it, and then away":   {"true", "echo by > made.txt; git add -A; git commit -qm its; git checkout -q -b other HEAD~1", "You are back on main.\nThe chapter had made commits. They are not on main now, and git keeps them"},
		"with a merge":           {"echo own > user.txt", "git checkout -q -b other; echo by > made.txt; git add made.txt; git commit -qm its; git checkout -q main; git merge -q --no-ff -m merged other", "The chapter had made commits. They are not on main now, and git keeps them for some weeks: "},
		"nothing begun":          {"true", "git checkout -q --orphan other; echo by > made.txt; git add -A", "You are back on main.\n"},
		"no commit yet":          {noCommit + "echo own > own.txt", "echo by > made.txt; git add -A; git commit -qm its", "They are not on main now, and git keeps them"},
		"no commit yet, to one":  {noCommit + "echo own > own.txt", "git checkout -q -b other; echo by > made.txt; git add -A; git commit -qm its", "They are not on main now, and still on other"},
		"an older commit":        {"echo two > user.txt; git commit -qam two", "git reset -q --hard HEAD~1", ""},
		"an older one, and more": {"echo two > user.txt; git commit -qam two", "git reset -q --hard HEAD~1; echo by > made.txt; git add -A; git commit -qm its", "They are not on main now"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			dir := gitRepo(t)
			runs(t, dir, c.before)
			where := func() string {
				result, _ := realRunner{}.Run(context.Background(), "git symbolic-ref -q HEAD; git rev-parse -q --verify HEAD", dir)
				return result.Output
			}
			want, at := tree(t, dir), where()
			var said strings.Builder
			checkpointer := commandCheckpointer{ctx: context.Background(), runner: realRunner{}, say: func(format string, args ...any) { fmt.Fprintf(&said, format+"\n", args...) }}
			mark, err := checkpointer.MarkChapter(dir)
			if err != nil {
				t.Fatal(err)
			}
			writeFile(t, dir, sagaArtifactName, "the saga\n")
			runs(t, dir, c.chapter)
			if left, err := checkpointer.RollbackChapter(dir, saved(t, mark)); err != nil || len(left) > 0 {
				t.Fatalf("%q, %v", left, err)
			}
			if got := tree(t, dir); got != want || where() != at {
				t.Errorf("there was\n%s\n%s\nand is\n%s\n%s", at, want, where(), got)
			}
			if strings.Contains(said.String(), " its") && name == "with a merge" {
				t.Errorf("it names what is on the other branch: %q", said.String())
			}
			if !strings.Contains(said.String(), c.says) || (said.Len() == 0) != (c.says == "") {
				t.Errorf("it says %q", said.String())
			}
		})
	}
}

// A chapter that did nothing has made no commit, and the last one is not its own.
func TestNoCommitIsTakenForTheChapters(t *testing.T) {
	t.Parallel()
	for _, before := range []string{"true", "echo own > user.txt"} {
		dir := gitRepo(t)
		writeFile(t, dir, sagaArtifactName, "the saga\n")
		runs(t, dir, "git add SAGA.md; git commit -qm saga; "+before)
		checkpointer := NewCommandCheckpointer(context.Background(), realRunner{})
		mark, err := checkpointer.MarkChapter(dir)
		if err != nil {
			t.Fatal(err)
		}
		if commit, err := checkpointer.CommitChapter(dir, 1, "one", &mark); err == nil {
			t.Errorf("%s: the commit is %q", before, commit)
		}
	}
}

// What a chapter has committed and then undone itself is undone in its commit too.
func TestAChapterUndoesWhatItHasCommitted(t *testing.T) {
	t.Parallel()
	for _, before := range []string{"true", "echo own > user.txt", "echo own > own.txt", "echo own > user.txt; git add user.txt"} {
		dir := gitRepo(t)
		runs(t, dir, before)
		had := statusOf(t, dir)
		checkpointer := NewCommandCheckpointer(context.Background(), realRunner{})
		mark, err := checkpointer.MarkChapter(dir)
		if err != nil {
			t.Fatal(err)
		}
		writeFile(t, dir, sagaArtifactName, "the saga\n")
		runs(t, dir, "echo by > made.txt; echo by > tracked.txt; echo by > stays.txt; git add made.txt tracked.txt stays.txt; git commit -qm its -- made.txt tracked.txt stays.txt; rm made.txt; echo committed > tracked.txt")
		if _, err := checkpointer.CommitChapter(dir, 1, "one", saved(t, mark)); err != nil {
			t.Fatal(err)
		}
		if got := gitOut(t, dir, "ls-tree", "-r", "--name-only", "HEAD") + gitOut(t, dir, "show", "HEAD:tracked.txt"); got != "SAGA.md\nstays.txt\ntracked.txt\nuser.txt\ncommitted\n" {
			t.Errorf("%s: the commit has %q", before, got)
		}
		if got := statusOf(t, dir); got != had {
			t.Errorf("%s: git says %q, not %q", before, got, had)
		}
	}
}

// It does not have what the person had changed, also when the chapter has committed that file.
func TestWhatTheChapterPutBackIsNotCommitted(t *testing.T) {
	t.Parallel()
	dir := gitRepo(t)
	runs(t, dir, "echo own > user.txt")
	checkpointer := NewCommandCheckpointer(context.Background(), realRunner{})
	mark, err := checkpointer.MarkChapter(dir)
	if err != nil {
		t.Fatal(err)
	}
	writeFile(t, dir, sagaArtifactName, "the saga\n")
	runs(t, dir, "git checkout -q user.txt; echo by >> user.txt; git commit -qm its -- user.txt; echo own > user.txt")
	if _, err := checkpointer.CommitChapter(dir, 1, "one", saved(t, mark)); err != nil {
		t.Fatal(err)
	}
	if got := gitOut(t, dir, "show", "HEAD:user.txt") + readFile(t, dir, "user.txt") + statusOf(t, dir); got != "committed\nown\n M user.txt" {
		t.Errorf("it is %q", got)
	}
}

// stopsAfter ends the context when a command has done its work, or before it has begun.
type stopsAfter struct {
	realRunner
	command string
	before  bool
	stop    func()
}

func (r stopsAfter) Run(ctx context.Context, command, dir string) (CommandResult, error) {
	if err := ctx.Err(); err != nil {
		return CommandResult{}, err
	}
	if r.before && strings.Contains(command, r.command) {
		r.stop()
		return CommandResult{}, ctx.Err()
	}
	result, err := r.realRunner.Run(ctx, command, dir)
	if strings.Contains(command, r.command) {
		r.stop()
		return CommandResult{}, ctx.Err()
	}
	return result, err
}

func (r stopsAfter) Answer(ctx context.Context, command, dir string) (CommandResult, error) {
	if err := ctx.Err(); err != nil {
		return CommandResult{}, err
	}
	return r.realRunner.Answer(ctx, command, dir)
}

// When kolk is stopped while it commits a chapter, a commit that was made counts: the
// chapter has passed, and the next attempt is not to take it back.
func TestACommitThatWasMadeCounts(t *testing.T) {
	t.Parallel()
	for _, before := range []string{"true", "echo own > user.txt; echo own > own.txt"} {
		for command, passes := range map[string]bool{"git commit -m": true, " add ": false, "not git commit -m": false} {
			dir := gitRepo(t)
			runs(t, dir, before)
			had := statusOf(t, dir)
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			state := &SagaState{Goal: "g", Status: SagaStatusInProgress, MaxStrikes: 5, Chapters: []Chapter{{Number: 1, Title: "one", Status: StatusPending}}}
			runner := &SagaRunner{Runner: stopsAfter{command: strings.TrimPrefix(command, "not "), before: !passes, stop: cancel}, Write: os.WriteFile, Detector: noGates{}, Worker: &worksAgain{do: []func() error{
				func() error { runs(t, dir, "echo by > made.txt; git add -A"); return nil },
			}}}
			err := runner.RunChapter(ctx, dir, state, 0)
			chapter := state.Chapters[0]
			if (err == nil) != passes || (chapter.Status == StatusDone) != passes || (chapter.Commit != "") != passes || state.Strikes != 0 {
				t.Errorf("%s, %s: %v, and the chapter is %+v", before, command, err, chapter)
			}
			if !passes {
				continue
			}
			if got := committed(t, dir); got != "made.txt" || statusOf(t, dir) != had {
				t.Errorf("%s: the commit has %s, and git says %q", before, got, statusOf(t, dir))
			}
		}
	}
}
