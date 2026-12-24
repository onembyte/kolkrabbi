package saga

import (
	"context"
	"os"
	"strings"
	"testing"
)

// ruleGoes is how a chapter can have git see what it ignored when the chapter began.
var ruleGoes = map[string]string{
	"the rules removed":            "rm -f .gitignore",
	"the rules removed and staged": "rm -f .gitignore; git add -A",
	"one rule less":                "echo '*.log' > .gitignore",
	"one rule less, and staged":    "echo '*.log' > .gitignore; git add -A",
	"added by force":               "git add -f .env conf",
	"the person's rules removed":   "rm -f .git/info/exclude .gitignore; git add -A",
}

// What git ignored when a chapter began is the person's: their keys, and what they have
// built. A chapter that has git see it does not commit it, and does not take it back. A file
// that the chapter has made in between is the chapter's, also where git ignored such files.
func TestWhatGitIgnoredIsThePersons(t *testing.T) {
	t.Parallel()
	for how, goes := range ruleGoes {
		for own, before := range map[string]string{"nothing else": "true", "an edit": "echo own > user.txt", "a new file": "echo own > own.txt"} {
			t.Run(how+", "+own, func(t *testing.T) {
				t.Parallel()
				dir := gitRepo(t)
				runs(t, dir, "printf '.env\\nconf/\\n' > .gitignore; echo mine.key > .git/info/exclude; git add .; git commit -qm two; mkdir conf; echo SECRET | tee .env mine.key > conf/a.key; "+before)
				want := tree(t, dir)
				checkpointer := NewCommandCheckpointer(context.Background(), realRunner{})
				mark, err := checkpointer.MarkChapter(dir)
				if err != nil {
					t.Fatal(err)
				}
				keys := func(when string) {
					t.Helper()
					for _, file := range []string{".env", "conf/a.key", "mine.key"} {
						if got := readFile(t, dir, file); got != "SECRET\n" {
							t.Errorf("%s: %s is %q", when, file, got)
						}
					}
					if got := gitOut(t, dir, "ls-files", ".env", "conf/a.key", "mine.key", "own.txt"); got != "" {
						t.Errorf("%s: staged is %q", when, got)
					}
				}

				runs(t, dir, goes)
				if left, err := checkpointer.RollbackChapter(dir, &mark); err != nil || len(left) > 0 {
					t.Fatalf("%q, %v", left, err)
				}
				keys("taken back")
				if got := tree(t, dir); got != want && !strings.Contains(how, "the person's") {
					t.Errorf("there was\n%s\nand is\n%s", want, got)
				}
				if changed, err := checkpointer.HasChanges(dir, &mark); err != nil || changed {
					t.Errorf("there are changes: %v, %v", changed, err)
				}

				writeFile(t, dir, sagaArtifactName, "the saga\n")
				runs(t, dir, "echo by > made.txt; echo by > conf/b.key; "+goes)
				if _, err := checkpointer.CommitChapter(dir, 1, "one", &mark); err != nil {
					t.Fatal(err)
				}
				keys("committed")
				has := "SAGA.md conf/b.key made.txt"
				if !strings.Contains(how, "force") {
					has = ".gitignore " + has
				}
				if got := strings.Join(strings.Fields(gitOut(t, dir, "show", "--format=", "--name-only", "HEAD")), " "); got != has {
					t.Errorf("the commit has %s, not %s", got, has)
				}
			})
		}
	}
}

// The same when the chapter was stopped, and another kolk begins it anew.
func TestWhatGitIgnoredIsThePersonsAfterAStop(t *testing.T) {
	t.Parallel()
	for how, goes := range ruleGoes {
		t.Run(how, func(t *testing.T) {
			t.Parallel()
			dir := gitRepo(t)
			runs(t, dir, "printf '.env\\nconf/\\n' > .gitignore; echo mine.key > .git/info/exclude; git add .; git commit -qm two; mkdir conf; echo SECRET | tee .env mine.key > conf/a.key")
			_, again := twice(t, dir, "stopped", func() { runs(t, dir, "echo by > first.txt; "+goes) }, func() { runs(t, dir, "echo mine > own.key") })
			for file, want := range map[string]string{".env": "SECRET\n", "conf/a.key": "SECRET\n", "mine.key": "SECRET\n", "own.key": "mine\n", "first.txt": "<missing>", ".gitignore": ".env\nconf/\n"} {
				if got := readFile(t, dir, file); got != want {
					t.Errorf("%s is %q, not %q", file, got, want)
				}
			}
			if got := committed(t, dir); got != "second.txt" {
				t.Errorf("the commit has %s, and it says %q", got, again)
			}
		})
	}
}

// And when it waited, and another kolk goes on with it.
func TestWhatGitIgnoredIsThePersonsWhenAChapterGoesOn(t *testing.T) {
	t.Parallel()
	for how, goes := range ruleGoes {
		for _, gate := range []string{"true", "false"} {
			t.Run(how+", "+gate, func(t *testing.T) {
				t.Parallel()
				dir := gitRepo(t)
				runs(t, dir, "printf '.env\nconf/\n' > .gitignore; echo mine.key > .git/info/exclude; git add .; git commit -qm two; mkdir conf; echo SECRET | tee .env mine.key > conf/a.key")
				said, err := pausedOnce(t, dir, "echo by > first.txt; "+goes, "echo mine > own.key", "echo by > second.txt; "+goes, gate, nil)
				if (err == nil) != (gate == "true") || !strings.Contains(said, "goes on") || strings.Contains(said, "yours") {
					t.Fatalf("it ends with %v, and says %q", err, said)
				}
				for file, want := range map[string]string{".env": "SECRET\n", "conf/a.key": "SECRET\n", "mine.key": "SECRET\n", "own.key": "mine\n"} {
					if got := readFile(t, dir, file); got != want {
						t.Errorf("%s is %q, not %q", file, got, want)
					}
				}
				if got := gitOut(t, dir, "ls-files", ".env", "conf", "mine.key", "own.key"); got != "" {
					t.Errorf("staged is %q", got)
				}
				if gate == "false" {
					if got := readFile(t, dir, "first.txt") + readFile(t, dir, "second.txt") + readFile(t, dir, ".gitignore"); got != "<missing><missing>.env\nconf/\n" {
						t.Errorf("there is %q", got)
					}
					return
				}
				has := ".gitignore first.txt second.txt"
				if strings.Contains(how, "force") {
					has = "first.txt second.txt"
				}
				if got := committed(t, dir); got != has {
					t.Errorf("the commit has %s, not %s", got, has)
				}
			})
		}
	}
}

// A chapter may have meant to commit such a file, so it is named.
func TestAChapterSaysWhatItLeftOutOfItsCommit(t *testing.T) {
	t.Parallel()
	for goes, says := range map[string]string{
		"rm .gitignore":             ".env, conf/a.key",
		"rm .gitignore; git add -A": ".env, conf/a.key",
		"git add -f .env":           ".env",
		"echo '# ' >> .gitignore":   "",
	} {
		dir := gitRepo(t)
		runs(t, dir, "printf '.env\nconf/\n' > .gitignore; git add .; git commit -qm two; mkdir conf; echo SECRET | tee .env > conf/a.key; echo own > own.txt")
		state := &SagaState{Goal: "g", Status: SagaStatusInProgress, MaxStrikes: 5, Chapters: []Chapter{{Number: 1, Title: "one", Status: StatusPending}}}
		var out strings.Builder
		runner := &SagaRunner{Runner: realRunner{}, Write: os.WriteFile, Out: &out, Detector: noGates{}, Worker: &worksAgain{do: []func() error{
			func() error { runs(t, dir, "echo by > made.txt; "+goes); return nil },
		}}}
		if err := runner.RunChapter(context.Background(), dir, state, 0); err != nil {
			t.Fatal(err)
		}
		want := "chapter 1: one\n"
		if says != "" {
			want += "Not in the commit, because git ignored it when the chapter began: " + says + "\n"
		}
		if out.String() != want {
			t.Errorf("%s: it says %q", goes, out.String())
		}
	}
}

// A file of the person's that the chapter had staged is theirs only as long as it is there.
func TestAFileThatThePersonRemovedMayBeMadeAnew(t *testing.T) {
	t.Parallel()
	for _, gate := range []string{"true", "false"} {
		dir := gitRepo(t)
		runs(t, dir, "echo own > own.txt; echo own > two.txt")
		if _, err := pausedOnce(t, dir, "echo by > first.txt; git add -A", "rm own.txt", "echo by > own.txt", gate, nil); (err == nil) != (gate == "true") {
			t.Fatalf("it ends with %v", err)
		}
		has, left := "first.txt own.txt", "by\n"
		if gate == "false" {
			has, left = "tracked.txt user.txt", "<missing>"
		}
		if got := committed(t, dir); got != has {
			t.Errorf("%s: the commit has %s", gate, got)
		}
		if got := readFile(t, dir, "own.txt"); got != left || statusOf(t, dir) != "?? two.txt" {
			t.Errorf("%s: own.txt is %q, and git says %q", gate, got, statusOf(t, dir))
		}
	}
}
