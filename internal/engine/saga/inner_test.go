package saga

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// inner is git in a repository inside the project, which git has as a link to a commit.
const inner = "git -C in -c user.name=n -c user.email=n@e "

// Git calls such a link changed whenever it is at another commit than the one that is
// staged, whatever it is compared with. Where the person has moved it is theirs.
func TestARepositoryInsideTheProject(t *testing.T) {
	t.Parallel()
	for own, before := range map[string]string{
		"as it was":        "true",
		"moved":            inner + "commit -qm two --allow-empty",
		"moved and staged": inner + "commit -qm two --allow-empty; git add in",
		"with a new file":  "echo own > in/own.txt",
		"not to be seen":   "git config diff.ignoreSubmodules all",
	} {
		for did, chapter := range map[string]struct {
			command string
			moves   bool
		}{
			"nothing to it":     {"true", false},
			"a file in it":      {"echo by > in/by.txt", false},
			"moves it":          {inner + "commit -qm by --allow-empty", true},
			"moves it, stages":  {inner + "commit -qm by --allow-empty; git add in", true},
			"takes it out":      {"rm -rf in", true},
			"stages everything": {"git add -A", false},
		} {
			for _, end := range []string{"commit", "rollback"} {
				t.Run(own+", "+did+", "+end, func(t *testing.T) {
					t.Parallel()
					dir := gitRepo(t)
					runs(t, dir, "git init -q in; echo kept > in/kept.txt; git -C in add .; "+inner+"commit -qm one; git add in 2>/dev/null; git commit -qm more; echo own > user.txt; "+before)
					status := func() string { return gitOut(t, dir, "status", "--porcelain", "in") }
					at := func() string {
						if _, err := os.Stat(filepath.Join(dir, "in")); err != nil {
							return "nowhere"
						}
						if readFile(t, dir, "in/kept.txt") == "<missing>" {
							return "an empty folder"
						}
						return strings.TrimSpace(gitOut(t, filepath.Join(dir, "in"), "rev-parse", "HEAD"))
					}
					was, index := status(), gitOut(t, dir, "ls-files", "--stage")
					checkpointer := NewCommandCheckpointer(context.Background(), realRunner{})
					taken, err := checkpointer.MarkChapter(dir)
					if err != nil {
						t.Fatal(err)
					}
					mark := saved(t, taken)
					writeFile(t, dir, sagaArtifactName, "the saga\n")
					runs(t, dir, "echo by > tracked.txt; "+chapter.command)
					is := at()

					if end == "commit" {
						if _, err := checkpointer.CommitChapter(dir, 1, "one", mark); err != nil {
							t.Fatal(err)
						}
						// Git would hide it here too.
						runs(t, dir, "git config --unset diff.ignoreSubmodules || true")
						want := "tracked.txt"
						if chapter.moves {
							want = "in tracked.txt"
						}
						if got := committed(t, dir); got != want {
							t.Errorf("the commit has %s, not %s", got, want)
						}
						if got := status(); !chapter.moves && did == "nothing to it" && got != was {
							t.Errorf("git says %q, and said %q", got, was)
						}
						return
					}
					left, err := checkpointer.RollbackChapter(dir, mark)
					if err != nil {
						t.Fatal(err)
					}
					var want []string
					if chapter.moves {
						want = []string{"in/"}
					}
					if !slices.Equal(left, want) {
						t.Errorf("%q stay, not %q", left, want)
					}
					if got := at(); got != is {
						t.Errorf("it is at %s, and was at %s", got, is)
					}
					if got := gitOut(t, dir, "ls-files", "--stage"); got != index {
						t.Errorf("there was staged\n%s\nand is\n%s", index, got)
					}
					if got := readFile(t, dir, "tracked.txt"); got != "committed\n" {
						t.Errorf("tracked.txt is %q", got)
					}
				})
			}
		}
	}
}

// What the person did with it before the first attempt, or between two, is not the
// attempt's. They are told only of what somebody has moved since.
func TestARepositoryInsideBetweenAttempts(t *testing.T) {
	t.Parallel()
	for _, before := range []string{"true", inner + "commit -qm two --allow-empty", "echo own > in/own.txt"} {
		for person, named := range map[string]bool{"true": false, "echo x > in/x.txt": false, inner + "commit -qm three --allow-empty": true} {
			t.Run(before+", then "+person, func(t *testing.T) {
				t.Parallel()
				dir := gitRepo(t)
				runs(t, dir, "git init -q in; "+inner+"commit -qm one --allow-empty; git add in 2>/dev/null; git commit -qm more; echo own > user.txt; "+before)
				_, again := twice(t, dir, "stopped", func() { runs(t, dir, "echo by > tracked.txt") }, func() { runs(t, dir, person) })
				if got := committed(t, dir); got != "second.txt" {
					t.Errorf("the commit has %s", got)
				}
				if strings.Contains(again, "changed it since: in\n") != named {
					t.Errorf("it says %q", again)
				}
			})
		}
	}
}

// The person reads which one, and why.
func TestAChapterThatMovedARepositoryInsideSaysSo(t *testing.T) {
	t.Parallel()
	dir := lockedRepo(t, "theirs")
	runs(t, dir, "git init -q in; "+inner+"commit -qm one --allow-empty; git add in 2>/dev/null; git commit -qm more")
	runner := realRunnerFor(dir, &writingWorker{name: "made.txt"})
	runner.Detector = fixedDetector{{Name: "gate", Command: inner + "commit -qm by --allow-empty; echo by > theirs/a.txt; chmod 555 theirs; false"}}
	state := &SagaState{Goal: "g", Status: SagaStatusInProgress, MaxStrikes: 3, Chapters: []Chapter{{Number: 1, Title: "one", Status: StatusPending}}}
	_, err := runner.RunWake(context.Background(), dir, state)
	want := "; still as the chapter left it, because kolk may not change it or the folder it is in: theirs/a.txt; still as the chapter left it, because it is a repository of its own: in/"
	if err == nil || !strings.HasSuffix(err.Error(), want) {
		t.Errorf("it says %v", err)
	}
}

// inHook runs what a hook of git runs: with the repository named in the environment.
type inHook struct{ realRunner }

func (r inHook) Answer(ctx context.Context, command, dir string) (CommandResult, error) {
	return r.realRunner.Answer(ctx, "export GIT_DIR="+filepath.Join(dir, ".git")+"; "+command, dir)
}

// There git answers for the project, unless it is told which repository is meant.
func TestARepositoryInsideFromAHook(t *testing.T) {
	t.Parallel()
	dir := gitRepo(t)
	runs(t, dir, "git init -q in; "+inner+"commit -qm one --allow-empty; git add in 2>/dev/null; git commit -qm more; "+inner+"commit -qm two --allow-empty")
	checkpointer := NewCommandCheckpointer(context.Background(), inHook{})
	mark, err := checkpointer.MarkChapter(dir)
	if err != nil {
		t.Fatal(err)
	}
	writeFile(t, dir, sagaArtifactName, "the saga\n")
	runs(t, dir, "echo by > tracked.txt")
	if _, err := checkpointer.CommitChapter(dir, 1, "one", &mark); err != nil {
		t.Fatal(err)
	}
	if got := committed(t, dir); got != "tracked.txt" {
		t.Errorf("the commit has %s", got)
	}
}
