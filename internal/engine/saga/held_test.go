package saga

import (
	"context"
	"encoding/binary"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

const cleansUp = "; git gc -q --prune=now"

// runsOnce has one chapter worked and checked by a gate, and returns what was said, with no
// names of git's objects in it. Then is called when the work is done.
func runsOnce(t *testing.T, dir, chapter, gate string, runner CommandRunner, strikes int, then func()) (said string, err error) {
	t.Helper()
	var out strings.Builder
	state := &SagaState{Goal: "g", Status: SagaStatusInProgress, MaxStrikes: strikes, Chapters: []Chapter{{Number: 1, Title: "one", Status: StatusPending}}}
	r := &SagaRunner{Runner: runner, Write: os.WriteFile, Out: &out, Detector: fixedDetector{{Name: "gate", Command: gate}}}
	r.Worker = &worksAgain{do: []func() error{func() error { runs(t, dir, chapter); then(); return nil }}}
	err = r.RunChapter(context.Background(), dir, state, 0)
	return regexp.MustCompile("[0-9a-f]{40}").ReplaceAllString(out.String(), "it"), err
}

// Git removes what nothing leads to, at once when it is told to. A chapter may do that, and
// is committed and taken back as if it had not.
func TestAChapterMayHaveGitCleanUp(t *testing.T) {
	t.Parallel()
	const chapter = "echo by 2>/dev/null > user.txt/by.txt || echo by > user.txt; echo by 2>/dev/null > own.txt/by.txt || echo by > own.txt; echo by > made.txt; echo by > tracked.txt; git add made.txt"
	for before, theirs := range theirs {
		for _, gate := range []string{"true", "false"} {
			t.Run(before+", "+gate, func(t *testing.T) {
				t.Parallel()
				var got [2]string
				for i, after := range []string{"", cleansUp} {
					dir := gitRepo(t)
					runs(t, dir, theirs)
					was := tree(t, dir)
					said, err := runsOnce(t, dir, chapter+after, gate, realRunner{}, 5, func() {})
					if (err == nil) != (gate == "true") {
						t.Fatalf("%q: %v", after, err)
					}
					if is := tree(t, dir); gate == "false" && is != was {
						t.Errorf("%q: there was\n%s\nand is\n%s", after, was, is)
					}
					got[i] = said + tree(t, dir) + committed(t, dir)
				}
				if got[0] != got[1] {
					t.Errorf("without it:\n%s\nand with it:\n%s", got[0], got[1])
				}
			})
		}
	}
}

// An attempt can wait for weeks, and git cleans up by itself in the meantime.
func TestGitMayCleanUpBetweenAttempts(t *testing.T) {
	t.Parallel()
	cleaned := func(name string) between {
		c, is := betweenAttempts[name]
		if !is {
			t.Fatalf("there is no %q", name)
		}
		c.person += cleansUp
		return c
	}
	for name := range betweenAttempts {
		t.Run("stopped, "+name, func(t *testing.T) { theNextAttempt(t, "stopped", cleaned(name), "") })
	}
	for end := range attemptEnds {
		t.Run(end+", stages what both have changed", func(t *testing.T) {
			theNextAttempt(t, end, cleaned("stages what both have changed"), "")
		})
	}
	for _, name := range []string{"nothing", "stages one half", "changes what it changed"} {
		for how, commits := range attemptCommits {
			t.Run("commits "+how+", "+name, func(t *testing.T) { theNextAttempt(t, "stopped", cleaned(name), commits) })
		}
		for _, gate := range []string{"true", "false"} {
			t.Run("goes on, "+gate+", "+name, func(t *testing.T) { goesOn(t, gate, name, cleaned(name), "") })
		}
	}
	for harm, does := range map[string]string{"gone": "rm own.txt", "changed": "echo by > own.txt"} {
		t.Run("not in git, "+harm, func(t *testing.T) {
			t.Parallel()
			dir := gitRepo(t)
			runs(t, dir, "echo own > own.txt; echo two > two.txt")
			twice(t, dir, "stopped", func() { runs(t, dir, does) }, func() { runs(t, dir, "echo mine > two.txt"+cleansUp) })
			if own, two := readFile(t, dir, "own.txt"), readFile(t, dir, "two.txt"); own != "own\n" || two != "mine\n" {
				t.Errorf("the person has %q and %q", own, two)
			}
		})
	}
}

// holding lists what the packs say that git is to keep.
func holding(t *testing.T, dir string) (who []string) {
	t.Helper()
	folder := strings.TrimSpace(gitOut(t, dir, "rev-parse", "--git-common-dir"))
	if !filepath.IsAbs(folder) {
		folder = filepath.Join(dir, folder)
	}
	entries, err := os.ReadDir(filepath.Join(folder, "objects", "pack"))
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range entries {
		if strings.HasSuffix(entry.Name(), ".keep") {
			text, err := os.ReadFile(filepath.Join(folder, "objects", "pack", entry.Name()))
			if err != nil {
				t.Fatal(err)
			}
			who = append(who, strings.TrimSpace(string(text)))
		}
	}
	slices.Sort(who)
	return who
}

// Git is told to keep these things for as long as the chapter can need them, and nobody
// else sees them: a push of everything has nothing that the person did not commit.
func TestOnlyTheChapterAtWorkIsHeld(t *testing.T) {
	t.Parallel()
	const its = "echo by > made.txt"
	held := []string{"kolk chapter ."}
	for name, c := range map[string]struct {
		before, does, gate string
		strikes            int
		during, after      []string
	}{
		"passes":           {"echo own > user.txt", its, "true", 5, held, nil},
		"fails":            {"echo own > user.txt", its, "false", 5, held, held},
		"fails for good":   {"echo own > user.txt", its, "false", 1, held, nil},
		"has a new file":   {"echo own > own.txt", its, "false", 5, held, held},
		"changes nothing":  {"echo own > user.txt", "true", "true", 5, held, nil},
		"over a clean one": {"true", its, "true", 5, nil, nil},
		"without a commit": {"git update-ref -d HEAD", its, "false", 5, held, held},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			dir := gitRepo(t)
			runs(t, dir, c.before)
			refs := gitOut(t, dir, "for-each-ref", "--format=%(refname)")
			_, _ = runsOnce(t, dir, c.does, c.gate, realRunner{}, c.strikes, func() {
				if got := holding(t, dir); !slices.Equal(got, c.during) {
					t.Errorf("while it works git keeps %q, not %q", got, c.during)
				}
				if got := gitOut(t, dir, "for-each-ref", "--format=%(refname)"); got != refs {
					t.Errorf("there are new names in the repository: %s", got)
				}
			})
			if got := holding(t, dir); !slices.Equal(got, c.after) {
				t.Errorf("in the end git keeps %q, not %q", got, c.after)
			}
			for _, line := range strings.Split(gitOut(t, dir, "fsck", "--no-dangling"), "\n") {
				if line != "" && !strings.HasPrefix(line, "notice: ") { // one is that there is no commit
					t.Errorf("git says %q", line)
				}
			}
		})
	}
}

// What the last commit has is not packed again: a project can be large.
func TestOnlyWhatIsDifferentIsPacked(t *testing.T) {
	t.Parallel()
	for name, before := range map[string]string{"an edit": "echo own > user.txt", "a new file": "echo own > own.txt", "nothing": "true"} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			dir := gitRepo(t)
			runs(t, dir, "mkdir many; for i in $(seq 60); do echo $i > many/$i.txt; done; git add .; git commit -qm many; "+before)
			_, _ = runsOnce(t, dir, "echo by > tracked.txt; git add tracked.txt", "false", realRunner{}, 5, func() {})
			packs, err := filepath.Glob(filepath.Join(dir, ".git", "objects", "pack", "*.pack"))
			if err != nil || len(packs) == 0 {
				t.Fatal(packs, err)
			}
			for _, pack := range packs {
				text, err := os.ReadFile(pack)
				if err != nil || len(text) < 12 {
					t.Fatal(len(text), err)
				}
				if n := binary.BigEndian.Uint32(text[8:]); n > 12 {
					t.Errorf("a pack has %d objects", n)
				}
			}
		})
	}
}

// The working trees of a repository share its packs. Each saga lets go of its own, and of
// those of a tree that is gone, because nobody else will.
func TestEachWorkingTreeHoldsItsOwn(t *testing.T) {
	t.Parallel()
	dir, other := gitRepo(t), filepath.Join(t.TempDir(), "other")
	runs(t, dir, "git worktree add -q -b other '"+other+"'; echo own > user.txt")
	runs(t, other, "echo own > tracked.txt")
	packs := filepath.Join(dir, ".git", "objects", "pack")
	for name, text := range map[string]string{"pack-1.keep": "fetch-pack 12 on host\n", "pack-2.keep": "", "pack-3.keep": "kolk chapter worktrees/gone\n"} {
		writeFile(t, packs, name, text)
	}
	fails := func(dir string) { _, _ = runsOnce(t, dir, "echo by > made.txt", "false", realRunner{}, 5, func() {}) }
	expect := func(when string, want ...string) {
		t.Helper()
		if got := holding(t, dir); !slices.Equal(got, want) {
			t.Errorf("%s git keeps %q, not %q", when, got, want)
		}
	}
	fails(dir)
	expect("after one", "", "fetch-pack 12 on host", "kolk chapter .")
	fails(other)
	expect("after both", "", "fetch-pack 12 on host", "kolk chapter .", "kolk chapter worktrees/other")
	_, _ = runsOnce(t, dir, "echo by > made.txt", "true", realRunner{}, 5, func() {})
	expect("when the first has passed", "", "fetch-pack 12 on host", "kolk chapter worktrees/other")
	runs(t, dir, "git worktree remove --force '"+other+"'")
	fails(dir)
	expect("when the other is gone", "", "fetch-pack 12 on host", "kolk chapter .")
}

type cannotPack struct {
	realRunner
	before func()
}

func (r cannotPack) Answer(ctx context.Context, command, dir string) (CommandResult, error) {
	if strings.Contains(command, "index-pack") {
		r.before()
		command = "echo 'fatal: the pack folder is not yours' >&2; exit 128"
	}
	return r.realRunner.Answer(ctx, command, dir)
}

// Without it a chapter is as safe as it ever was, so it goes on, and says what not to do.
func TestAChapterThatCannotBeHeldSaysSo(t *testing.T) {
	t.Parallel()
	dir := gitRepo(t)
	runs(t, dir, "echo own > user.txt")
	said, err := runsOnce(t, dir, "echo by > made.txt", "true", cannotPack{before: func() {}}, 5, func() {})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Count(said, "git gc") != 1 || !strings.Contains(said, "the pack folder is not yours") {
		t.Errorf("it says %q", said)
	}
	if got := committed(t, dir); got != "made.txt" {
		t.Errorf("the commit has %s", got)
	}

	// When the person stops it just then, there is nothing to say.
	ctx, stop := context.WithCancel(context.Background())
	var out strings.Builder
	r := &SagaRunner{Runner: cannotPack{before: stop}, Out: &out}
	r.hold(ctx, dir, 1, &ChapterMark{Snapshot: strings.TrimSpace(gitOut(t, dir, "rev-parse", "HEAD"))})
	if ctx.Err() == nil || out.String() != "" {
		t.Errorf("%v, and it says %q", ctx.Err(), out.String())
	}
}

// Anybody can have written a mark that is read from the saga's file.
func TestOnlyObjectsAreHeld(t *testing.T) {
	t.Parallel()
	dir := gitRepo(t)
	runs(t, dir, "echo own > user.txt")
	c := commandCheckpointer{ctx: context.Background(), runner: realRunner{}}
	mark, err := c.MarkChapter(dir)
	if err != nil {
		t.Fatal(err)
	}
	mark.After, mark.Staged, mark.Kept = "HEAD", "'; touch ran; '", "--all"
	if err := c.hold(dir, &mark); err != nil {
		t.Fatal(err)
	}
	if got := holding(t, dir); len(got) != 1 || readFile(t, dir, "ran") != "<missing>" {
		t.Errorf("git keeps %q", got)
	}
	mark.Snapshot, mark.Head = "", "'; touch ran; '"
	if err := c.hold(dir, &mark); err != nil || len(holding(t, dir)) != 0 || readFile(t, dir, "ran") != "<missing>" {
		t.Errorf("%v, and git keeps %q", err, holding(t, dir))
	}
}
