package saga

import (
	"context"
	"fmt"
	"os"
	"strings"
	"testing"
)

// saysIt is a checkpointer that keeps what it says.
func saysIt(said *strings.Builder) commandCheckpointer {
	return commandCheckpointer{ctx: context.Background(), runner: realRunner{}, say: func(format string, args ...any) { fmt.Fprintf(said, format+"\n", args...) }}
}

const (
	hidden1 = "echo .env > .gitignore; git add .gitignore; git commit -qm rules; echo secret > .env"
	envGoes = "rm .gitignore; echo by > made.txt; git add -A; git commit -qm its"
)

// What was the person's is in none of the commits, also when it was only in one of them for a
// while. The chapter's work is committed again without it, and the old commits are named.
func TestAChaptersCommitsAreMadeAgainWithoutThePersonsFiles(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct{ before, chapter, log, status, says string }{
		"a key": {hidden1, envGoes, ".gitignore SAGA.md made.txt", "?? .env",
			"The chapter had committed changes of yours as well: .env. Its work is committed again, without them.\nThe chapter had made commits. They are not on main now, and git keeps them for some weeks: H its\n"},
		"a key, for a while": {hidden1, envGoes + "; git rm -q --cached .env; echo .env > .gitignore; git add .gitignore; git commit -qm more", "SAGA.md made.txt", "",
			"The chapter had committed changes of yours as well: .env. Its work is committed again, without them.\nThe chapter had made commits. They are not on main now, and git keeps them for some weeks: H more, H its\n"},
		"on a branch": {"echo own > own.txt", "git checkout -q -b other; echo by > made.txt; git add -A; git commit -qm its", "SAGA.md made.txt", "?? own.txt",
			"The chapter had committed changes of yours as well: own.txt. Its work is committed again, without them.\nThe chapter had made commits. They are not on other now, and git keeps them for some weeks: H its\nThe chapter has left you on other. You were on main.\n"},
		"on both": {"echo own > own.txt", "echo by > made.txt; git add -A; git commit -qm its; git branch other", "SAGA.md made.txt", "?? own.txt",
			"The chapter had committed changes of yours as well: own.txt. Its work is committed again, without them.\nThe chapter had made commits. They are not on main now, and still on other: H its\n"},
		"on no branch": {"git checkout -q --detach; echo own > own.txt", "echo by > made.txt; git add -A; git commit -qm its", "SAGA.md made.txt", "?? own.txt",
			"The chapter had committed changes of yours as well: own.txt. Its work is committed again, without them.\nThe chapter had made commits. They are not on your branch now, and git keeps them for some weeks: H its\n"},
		"nothing else": {"echo own > own.txt; echo own > user.txt; echo the saga > SAGA.md; git add SAGA.md; git commit -qm saga -- SAGA.md", "git add -A; git commit -qm its", "", " M user.txt\n?? own.txt",
			"The chapter had committed changes of yours as well: own.txt, user.txt. Its work is committed again, without them.\nThe chapter had made commits. They are not on main now, and git keeps them for some weeks: H its\n"},
		"nothing of theirs": {"echo own > own.txt; echo own > user.txt", "echo by > made.txt; git add made.txt; git commit -qm its", "SAGA.md made.txt", " M user.txt\n?? own.txt", ""},
		"a file of both":    {"echo own > user.txt", "echo by >> user.txt; git commit -qam its", "SAGA.md user.txt", "", ""},
		"SAGA.md from before": {"echo the saga > SAGA.md; echo own > own.txt", "echo by > made.txt; git add -A; git commit -qm its", "SAGA.md made.txt", "?? own.txt",
			"The chapter had committed changes of yours as well: own.txt. Its work is committed again, without them.\nThe chapter had made commits. They are not on main now, and git keeps them for some weeks: H its\n"},
		"a staged one of both":    {"echo own > own.txt; git add own.txt", "git reset -q; echo by >> own.txt", "SAGA.md own.txt", "", ""},
		"a committed one of both": {"echo own > own.txt; git add own.txt", "git add -A; git commit -qm its; git rm -q --cached own.txt; echo by >> own.txt", "SAGA.md own.txt", "", ""},
		"a folder for a staged one": {"echo '*.log' > .git/info/exclude; echo own > own.txt; git add own.txt", "git reset -q; rm own.txt; mkdir own.txt; echo by > own.txt/a.txt; echo by > own.txt/b.log", "SAGA.md own.txt/a.txt", "",
			"The chapter has taken out changes of yours that were in no commit: own.txt. git keeps a copy for some weeks. To have them again: git restore --source=H -- 'own.txt'\n"},
		"back to an older one": {"echo two > user.txt; git commit -qam two; echo own > user.txt", "git reset -q --soft HEAD~1; echo by > made.txt; git add made.txt", "SAGA.md made.txt", " M user.txt", "The chapter had taken commits off main. They are on it again: H two\n"},
		"its own merge": {"echo own > own.txt", "git checkout -q -b other; echo by > made.txt; git add -A; git commit -qm its; git checkout -q main; git merge -q --no-ff -m merged other", "SAGA.md made.txt", "?? own.txt",
			"The chapter had committed changes of yours as well: own.txt. Its work is committed again, without them.\nThe chapter had made commits. They are not on main now, and git keeps them for some weeks: H merged\n"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			dir := gitRepo(t)
			runs(t, dir, c.before)
			at := strings.TrimSpace(gitOut(t, dir, "rev-parse", "HEAD"))
			var said strings.Builder
			checkpointer := saysIt(&said)
			mark, err := checkpointer.MarkChapter(dir)
			if err != nil {
				t.Fatal(err)
			}
			writeFile(t, dir, sagaArtifactName, "the saga\n")
			runs(t, dir, c.chapter)
			hash, err := checkpointer.CommitChapter(dir, 1, "one", &mark)
			if err != nil || hash+"\n" != gitOut(t, dir, "rev-parse", "--short", "HEAD") {
				t.Fatalf("%q, %v", hash, err)
			}
			seen := map[string]bool{}
			for _, file := range strings.Fields(gitOut(t, dir, "log", "--format=", "--name-only", at+"..HEAD")) {
				seen[file] = true
			}
			for _, file := range strings.Fields(c.log) {
				if !seen[file] {
					t.Errorf("no commit has %s", file)
				}
				delete(seen, file)
			}
			if len(seen) > 0 {
				t.Errorf("the commits have %v as well", seen)
			}
			if got := statusOf(t, dir); got != c.status {
				t.Errorf("git says %q, not %q", got, c.status)
			}
			got := withoutHashes(said.String())
			if _, names, found := strings.Cut(got, "some weeks: "); found || strings.Contains(got, "still on") {
				if !found {
					_, names, _ = strings.Cut(got, "other: ")
				}
				for _, commit := range strings.Split(strings.TrimSpace(names), ", ") {
					hash, _, _ := strings.Cut(commit, " ")
					got = strings.Replace(got, hash, "H", 1)
				}
			}
			if got != c.says {
				t.Errorf("it says\n%s\nnot\n%s", got, c.says)
			}
		})
	}
}

// Commits that are elsewhere too, or that are older than the chapter, are not made again.
// The person reads what of theirs is in there.
func TestAChaptersCommitsThatStayAreNamed(t *testing.T) {
	t.Parallel()
	const old = "GIT_COMMITTER_DATE='2020-01-01T00:00:00Z' "
	for name, c := range map[string]struct{ before, chapter, why, subjects string }{
		"pushed": {"git init -q --bare .git/there; git remote add there .git/there", "echo by > made.txt; git add -A; git commit -qm its; git push -q there main 2>/dev/null",
			"because some of them are in another repository too", "saga(chapter 1): one\nits\nfirst\n"},
		"on a branch from before": {"git checkout -q -b dev; echo dev > dev.txt; git add dev.txt; " + old + "git commit -qm dev; git checkout -q main", "git checkout -q dev; echo by > made.txt; git add -A; git commit -qm its",
			"because there are older commits among them", "saga(chapter 1): one\nits\ndev\nfirst\n"},
		"with a merge of one": {"git checkout -q -b dev; echo dev > dev.txt; git add dev.txt; " + old + "git commit -qm dev; git checkout -q main", "git merge -q --no-ff -m merged dev; echo by > made.txt; git add -A; git commit -qm its",
			"because there are older commits among them", "saga(chapter 1): one\nits\nmerged\ndev\nfirst\n"},
		"on a branch that was behind": {"git branch behind; echo two > two.txt; git add two.txt; git commit -qm two", "git checkout -q behind; echo by > made.txt; git add -A; git commit -qm its",
			"because they are on another branch", "saga(chapter 1): one\nits\nfirst\n"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			dir := gitRepo(t)
			runs(t, dir, c.before+"; echo own > own.txt; echo more > notes.txt")
			var said strings.Builder
			checkpointer := saysIt(&said)
			mark, err := checkpointer.MarkChapter(dir)
			if err != nil {
				t.Fatal(err)
			}
			writeFile(t, dir, sagaArtifactName, "the saga\n")
			runs(t, dir, c.chapter)
			writeFile(t, dir, sagaArtifactName, "the saga goes on\n")
			if _, err := checkpointer.CommitChapter(dir, 1, "one", saved(t, mark)); err != nil {
				t.Fatal(err)
			}
			if got := gitOut(t, dir, "log", "--topo-order", "--format=%s"); got != c.subjects {
				t.Errorf("the commits are %q", got)
			}
			left := ""
			if strings.HasPrefix(c.chapter, "git checkout") {
				left = "The chapter has left you on " + strings.TrimSuffix(strings.Fields(c.chapter)[3], ";") + ". You were on main.\n"
			}
			if got := said.String(); got != "The chapter has committed changes of yours as well, and kolk leaves its commits as they are "+c.why+": notes.txt, own.txt\n"+left {
				t.Errorf("it says %q", got)
			}
			if got := statusOf(t, dir); got != "" {
				t.Errorf("git says %q", got)
			}
		})
	}
}

// What the person did while a chapter waited is theirs as well.
func TestAChapterThatWentOnCommitsNothingOfThePersons(t *testing.T) {
	t.Parallel()
	dir := gitRepo(t)
	runs(t, dir, "echo own > own.txt")
	said, err := pausedOnce(t, dir, "echo by > made.txt; git add -A; git commit -qm its", "echo mine > mine.txt; echo mine > user.txt", "echo by > second.txt; git add -A; git commit -qm more", "true", nil)
	if err != nil || !strings.Contains(said, "changes of yours as well: mine.txt, own.txt, user.txt.") {
		t.Errorf("it ends with %v, and says %q", err, said)
	}
	if got := committed(t, dir); got != "made.txt second.txt" || gitOut(t, dir, "rev-list", "--count", "HEAD") != "2\n" {
		t.Errorf("the commit has %s", got)
	}
	if got := statusOf(t, dir); got != " M user.txt\n?? mine.txt\n?? own.txt" {
		t.Errorf("git says %q", got)
	}
}

// A file that the person had only told git of is in a commit that has to stay, and stays in it.
func TestACommitThatStaysHasWhatWasAnnounced(t *testing.T) {
	t.Parallel()
	dir := gitRepo(t)
	runs(t, dir, "git init -q --bare .git/there; git remote add there .git/there; echo own > own.txt; git add -N own.txt")
	var said strings.Builder
	checkpointer := saysIt(&said)
	mark, err := checkpointer.MarkChapter(dir)
	if err != nil {
		t.Fatal(err)
	}
	writeFile(t, dir, sagaArtifactName, "the saga\n")
	runs(t, dir, "echo by > made.txt; git add -A; git commit -qm its; git push -q there main 2>/dev/null; echo by > second.txt")
	if _, err := checkpointer.CommitChapter(dir, 1, "one", &mark); err != nil || !strings.Contains(said.String(), "in another repository too: own.txt") {
		t.Errorf("it ends with %v, and says %q", err, said.String())
	}
	if got := committed(t, dir); got != "second.txt" || statusOf(t, dir) != "" {
		t.Errorf("the commit has %s, and git says %q", got, statusOf(t, dir))
	}
}

// When a hook refuses the commit, the chapter's own are where they were.
func TestAChaptersCommitsComeBackWhenTheNewOneIsRefused(t *testing.T) {
	t.Parallel()
	for _, before := range []string{"echo own > own.txt", noCommit + "echo own > own.txt"} {
		dir := gitRepo(t)
		runs(t, dir, before)
		state := &SagaState{Goal: "g", Status: SagaStatusInProgress, MaxStrikes: 5, Chapters: []Chapter{{Number: 1, Title: "one", Status: StatusPending}}}
		var out strings.Builder
		var at string
		runner := &SagaRunner{Runner: realRunner{}, Write: os.WriteFile, Out: &out, Detector: noGates{}, Worker: &worksAgain{do: []func() error{
			func() error {
				runs(t, dir, "echo by > made.txt; git add -A; git commit -qm its; printf '#!/bin/sh\\nexit 1\\n' > .git/hooks/pre-commit; chmod +x .git/hooks/pre-commit")
				at = whereIsHead(t, dir)
				return nil
			},
		}}}
		if err := runner.RunChapter(context.Background(), dir, state, 0); err == nil {
			t.Fatal("the chapter passed")
		}
		if got := whereIsHead(t, dir); got != at {
			t.Errorf("%s: it was at %s and is at %s", before, at, got)
		}
		if got := out.String(); strings.Contains(got, "committed again") || !strings.Contains(got, "in commits: ") {
			t.Errorf("%s: it says %q", before, got)
		}
	}
}

// When kolk is stopped while it commits a chapter again, the new commit is there, or the
// chapter's own are.
func TestACommitThatIsMadeAgainWhenKolkIsStopped(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct {
		command        string
		before, passes bool
	}{
		"after the commit":  {"git commit -m", false, true},
		"before the commit": {"git commit -m", true, false},
		"after the branch":  {"git update-ref", false, false},
		"before the branch": {"git update-ref", true, false},
	} {
		dir := gitRepo(t)
		runs(t, dir, "echo own > user.txt; echo own > own.txt")
		had, at := statusOf(t, dir), ""
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()
		state := &SagaState{Goal: "g", Status: SagaStatusInProgress, MaxStrikes: 5, Chapters: []Chapter{{Number: 1, Title: "one", Status: StatusPending}}}
		runner := &SagaRunner{Runner: stopsAfter{command: c.command, before: c.before, stop: cancel}, Write: os.WriteFile, Detector: noGates{}, Worker: &worksAgain{do: []func() error{
			func() error {
				runs(t, dir, "echo by > made.txt; git add -A; git commit -qm its")
				at = whereIsHead(t, dir)
				return nil
			},
		}}}
		if err := runner.RunChapter(ctx, dir, state, 0); (err == nil) != c.passes || state.Strikes != 0 {
			t.Errorf("%s: %v, and %d strikes", name, err, state.Strikes)
		}
		if !c.passes {
			if got := whereIsHead(t, dir); got != at {
				t.Errorf("%s: it was at %s and is at %s", name, at, got)
			}
			continue
		}
		if got := committed(t, dir); got != "made.txt" || statusOf(t, dir) != had {
			t.Errorf("%s: the commit has %s, and git says %q", name, got, statusOf(t, dir))
		}
	}
}
