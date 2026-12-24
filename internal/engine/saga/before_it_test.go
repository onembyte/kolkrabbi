package saga

import (
	"context"
	"os"
	"regexp"
	"strings"
	"testing"
)

// secondCommit puts one more on the branch, with a file of its own, and leaves what the
// person has changed and staged as it is.
const secondCommit = `echo two > last.txt; git add last.txt
tree=$(export GIT_INDEX_FILE=.git/two; git read-tree HEAD; git add last.txt; git write-tree)
git update-ref HEAD $(git commit-tree -p HEAD -m two $tree); `

// withoutHashes has an H for each commit that is named.
func withoutHashes(said string) string {
	return regexp.MustCompile(`([:,] |--source=)[0-9a-f]{7,} `).ReplaceAllString(said, "${1}H ")
}

// A chapter that went back to an older commit has not undone the ones after it: they are on
// the branch again, and its own is made on top of them.
func TestTheCommitsBeforeAChapterStayOnTheBranch(t *testing.T) {
	t.Parallel()
	eachOfTheirs(t, map[string]string{
		"back one, all staged": "git reset -q --soft HEAD~1; echo by > made.txt",
		"back one":             "git reset -q HEAD~1; echo by > made.txt",
		"back one, and staged": "git reset -q HEAD~1; echo by > made.txt; git add made.txt last.txt",
		"back, and forth":      "git reset -q --soft HEAD~1; echo by > made.txt; git reset -q --soft HEAD@{1}",
	}, func(t *testing.T, dir, chapter string, _ GitCheckpointer) {
		runs(t, dir, secondCommit)
		var said strings.Builder
		checkpointer := saysIt(&said)
		want, at := tree(t, dir, "made.txt"), strings.TrimSpace(gitOut(t, dir, "rev-parse", "HEAD"))
		mark, err := checkpointer.MarkChapter(dir)
		if err != nil {
			t.Fatal(err)
		}
		writeFile(t, dir, sagaArtifactName, "the saga\n")
		runs(t, dir, chapter)
		if _, err := checkpointer.CommitChapter(dir, 1, "one", &mark); err != nil {
			t.Fatal(err)
		}
		if got := gitOut(t, dir, "log", "--format=%s"); got != "saga(chapter 1): one\ntwo\nfirst\n" {
			t.Errorf("the commits are %q", got)
		}
		if got := gitOut(t, dir, "diff", "--name-status", at, "HEAD"); got != "A\tSAGA.md\nA\tmade.txt\n" {
			t.Errorf("the commit has %q", got)
		}
		if got := tree(t, dir, "made.txt"); got != want {
			t.Errorf("the person had\n%s\nand has\n%s", want, got)
		}
		says := "The chapter had taken commits off main. They are on it again: H two\n"
		if strings.Contains(chapter, "@{1}") {
			says = ""
		}
		if got := withoutHashes(said.String()); got != says {
			t.Errorf("it says %q", got)
		}
	})
}

// What a chapter leaves of the commits that were there is said, and so is the branch.
func TestWhereAChapterLeavesTheBranchIsSaid(t *testing.T) {
	t.Parallel()
	const (
		again    = "The chapter had taken commits off main. They are on it again: "
		replaced = "The chapter has replaced commits that were there before. They are not on main now, and git keeps them for some weeks: "
		one      = "saga(chapter 1): one\n"
	)
	for name, c := range map[string]struct{ before, chapter, log, files, says string }{
		"files too":                        {"true", "git reset -q --hard HEAD~1; echo by > made.txt", one + "two\nfirst\n", "SAGA.md made.txt tracked.txt user.txt", again + "H two\n"},
		"all of them":                      {"true", "git reset -q --hard HEAD~1; git commit -q --amend -m its; git reset -q --hard HEAD~0; echo by > made.txt", one + "its\n", "SAGA.md made.txt tracked.txt user.txt", replaced + "H two, H first\n"},
		"to the beginning":                 {"true", "git update-ref -d HEAD; echo by > made.txt", one + "two\nfirst\n", "SAGA.md last.txt made.txt tracked.txt user.txt", again + "H two, H first\n"},
		"two":                              {"echo x > x.txt; git add x.txt; git commit -qm three -- x.txt", "git reset -q --soft HEAD~2; echo by > made.txt", one + "three\ntwo\nfirst\n", "SAGA.md last.txt made.txt tracked.txt user.txt x.txt", again + "H three, H two\n"},
		"on no branch":                     {"git checkout -q --detach", "git reset -q HEAD~1; echo by > made.txt", one + "two\nfirst\n", "SAGA.md last.txt made.txt tracked.txt user.txt", strings.Replace(again, "main", "your branch", 1) + "H two\n"},
		"an ignored one in it":             {"echo '*.log' > .git/info/exclude; echo x > x.log; git add -f x.log; git commit -qm three -- x.log", "git reset -q HEAD~1; echo by > made.txt", one + "three\ntwo\nfirst\n", "SAGA.md last.txt made.txt tracked.txt user.txt x.log", again + "H three\n"},
		"an amend":                         {"true", "echo by > made.txt; git add made.txt; git commit -q --amend -m its -- made.txt", one + "its\nfirst\n", "SAGA.md last.txt made.txt tracked.txt user.txt", replaced + "H two\n"},
		"one for two":                      {"echo x > x.txt; git add x.txt; git commit -qm three -- x.txt", "git reset -q --soft HEAD~2; git commit -qm its -- last.txt x.txt; echo by > made.txt", one + "its\nfirst\n", "SAGA.md last.txt made.txt tracked.txt user.txt x.txt", replaced + "H three, H two\n"},
		"pushed before":                    {"git init -q --bare .git/there; git remote add there .git/there; git push -q there main 2>/dev/null", "echo by > made.txt; git add made.txt; git commit -q --amend -m its -- made.txt", one + "its\nfirst\n", "SAGA.md last.txt made.txt tracked.txt user.txt", strings.Replace(replaced, "git keeps them for some weeks", "still on there/main", 1) + "H two\n"},
		"a new branch":                     {"true", "git checkout -q -b other; echo by > made.txt", one + "two\nfirst\n", "SAGA.md last.txt made.txt tracked.txt user.txt", "The chapter has left you on other. You were on main.\n"},
		"an older one":                     {"git branch other HEAD~1", "git checkout -q other; echo by > made.txt", one + "first\n", "SAGA.md made.txt tracked.txt user.txt", "The chapter has left you on other. You were on main.\n"},
		"an older one, and theirs is gone": {"git branch other HEAD~1", "git checkout -q other; git branch -q -D main; echo by > made.txt", one + "first\n", "SAGA.md made.txt tracked.txt user.txt", "The chapter has left you on other. You were on main.\n" + strings.Replace(replaced, "main", "other", 1) + "H two\n"},
		"no branch":                        {"true", "git checkout -q --detach; echo by > made.txt", one + "two\nfirst\n", "SAGA.md last.txt made.txt tracked.txt user.txt", "The chapter has left you on no branch. You were on main.\n"},
		"from no branch":                   {"git checkout -q --detach", "git checkout -q -b other; echo by > made.txt", one + "two\nfirst\n", "SAGA.md last.txt made.txt tracked.txt user.txt", "The chapter has left you on other. You were on no branch.\n"},
		"a new name":                       {"true", "git branch -m other; git commit -q --amend -m its; echo by > made.txt", one + "its\nfirst\n", "SAGA.md last.txt made.txt tracked.txt user.txt", "The chapter has left you on other. You were on main.\n" + strings.Replace(replaced, "main", "other", 1) + "H two\n"},
		"its own commit":                   {"true", "echo by > made.txt; git add made.txt; git commit -qm its -- made.txt", one + "its\ntwo\nfirst\n", "SAGA.md last.txt made.txt tracked.txt user.txt", ""},
	} {
		for own, status := range map[string]string{"true": "", "echo own > own.txt": "?? own.txt"} {
			t.Run(name+", "+own, func(t *testing.T) {
				t.Parallel()
				dir := gitRepo(t)
				runs(t, dir, secondCommit+c.before+"; "+own)
				var said strings.Builder
				checkpointer := saysIt(&said)
				mark, err := checkpointer.MarkChapter(dir)
				if err != nil {
					t.Fatal(err)
				}
				writeFile(t, dir, sagaArtifactName, "the saga\n")
				runs(t, dir, c.chapter)
				if _, err := checkpointer.CommitChapter(dir, 1, "one", saved(t, mark)); err != nil {
					t.Fatal(err)
				}
				if got := gitOut(t, dir, "log", "--format=%s"); got != c.log {
					t.Errorf("the commits are %q", got)
				}
				if got := strings.Join(strings.Fields(gitOut(t, dir, "ls-tree", "-r", "--name-only", "HEAD")), " "); got != c.files {
					t.Errorf("the last one has %s", got)
				}
				if got := statusOf(t, dir); got != status {
					t.Errorf("git says %q", got)
				}
				if got := withoutHashes(said.String()); got != c.says {
					t.Errorf("it says\n%s\nnot\n%s", got, c.says)
				}
			})
		}
	}
}

// The commits are on the branch again also when the chapter's own is refused.
func TestTheCommitsAreBackWhenAHookRefuses(t *testing.T) {
	t.Parallel()
	for _, own := range []string{"true", "echo own > own.txt"} {
		dir := gitRepo(t)
		runs(t, dir, secondCommit+own)
		at := whereIsHead(t, dir)
		state := &SagaState{Goal: "g", Status: SagaStatusInProgress, MaxStrikes: 5, Chapters: []Chapter{{Number: 1, Title: "one", Status: StatusPending}}}
		var out strings.Builder
		runner := &SagaRunner{Runner: realRunner{}, Write: os.WriteFile, Out: &out, Detector: noGates{}, Worker: &worksAgain{do: []func() error{
			func() error {
				runs(t, dir, "git reset -q HEAD~1; echo by > made.txt; printf '#!/bin/sh\\nexit 1\\n' > .git/hooks/pre-commit; chmod +x .git/hooks/pre-commit")
				return nil
			},
			func() error {
				runs(t, dir, "rm .git/hooks/pre-commit; echo by > second.txt")
				return nil
			},
		}}}
		if err := runner.RunChapter(context.Background(), dir, state, 0); err == nil {
			t.Fatal("the chapter passed")
		}
		if got := whereIsHead(t, dir); got != at {
			t.Errorf("%s: it was at %s and is at %s", own, at, got)
		}
		if err := runner.RunChapter(context.Background(), dir, state, 0); err != nil {
			t.Fatalf("%v, and it says %q", err, out.String())
		}
		if got := committed(t, dir); got != "second.txt" || gitOut(t, dir, "rev-list", "--count", "HEAD") != "3\n" {
			t.Errorf("%s: the commit has %s", own, got)
		}
	}
}
