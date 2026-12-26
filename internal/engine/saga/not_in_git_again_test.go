package saga

import (
	"maps"
	"strings"
	"testing"
)

// someOfTheirs are enough of moreOfTheirs for a chapter that has two attempts.
var someOfTheirs = []string{"in folders", "a link", "a program", "other line endings", "odd names", "in a read-only folder"}

func eachHarmBefore(t *testing.T, run func(t *testing.T, dir, harm string)) {
	for _, state := range someOfTheirs {
		for name, chapter := range harm {
			t.Run(state+", "+name, func(t *testing.T) {
				t.Parallel()
				dir := gitRepo(t)
				t.Cleanup(func() { runs(t, dir, "chmod -R u+w .") })
				runs(t, dir, moreOfTheirs[state])
				run(t, dir, chapter+"; echo by > made.txt")
			})
		}
	}
}

// An attempt that ended without a commit has harmed them, and the next one finds them as they
// were.
func TestTheNextAttemptFindsWhatGitDoesNotHave(t *testing.T) {
	t.Parallel()
	eachHarmBefore(t, func(t *testing.T, dir, chapter string) {
		before := filesIn(t, dir)
		_, again := twice(t, dir, "failed", func() { runs(t, dir, chapter) }, func() {})
		after := filesIn(t, dir)
		if after["second.txt"] == "" || readFile(t, dir, "made.txt") != "<missing>" {
			t.Errorf("the next attempt left %q", after)
		}
		delete(after, "second.txt")
		if !maps.Equal(after, before) || strings.Contains(again, "because you may have changed it") {
			t.Errorf("the person had %q, and has %q; it says %q", before, after, again)
		}
	})
}

// One that goes on and fails is taken back with all that it did before it waited. When it
// passes, that is named, and what brings the files back has their first text.
func TestAChapterThatGoesOnKnowsWhatGitDoesNotHave(t *testing.T) {
	t.Parallel()
	eachHarmBefore(t, func(t *testing.T, dir, chapter string) {
		before := filesIn(t, dir)
		_, err := pausedOnce(t, dir, chapter, "true", "echo by > second.txt", "false", nil)
		if after := filesIn(t, dir); err == nil || !maps.Equal(after, before) {
			t.Errorf("the person had %q, and has %q; it ends with %v", before, after, err)
		}
	})
	// It has done nothing else.
	for _, chapter := range []string{"echo by > own.txt", "rm own.txt"} {
		dir := gitRepo(t)
		runs(t, dir, "echo own > own.txt")
		if _, err := pausedOnce(t, dir, chapter, "true", "true", "false", nil); err == nil {
			t.Errorf("%s: it passed", chapter)
		}
		if got := readFile(t, dir, "own.txt"); got != "own\n" {
			t.Errorf("%s: the person has %q", chapter, got)
		}
	}
	for first, second := range map[string]string{
		"echo by > own.txt": "true", "true": "echo by > own.txt", "echo one > own.txt": "echo two > own.txt", "echo by >> own.txt": "rm own.txt", "rm own.txt": "true",
		"rm own.txt; true": "echo by > own.txt", "echo by > own.txt; git add -A": "true", "echo by > own.txt; git add -A; git commit -qm its": "true",
	} {
		dir := gitRepo(t)
		runs(t, dir, "echo own > own.txt; echo own > user.txt")
		said, err := pausedOnce(t, dir, first+"; echo by > first.txt", "true", second+"; echo by > second.txt", "true", nil)
		if err != nil {
			t.Fatal(err)
		}
		if got := committed(t, dir); got != "first.txt second.txt" {
			t.Errorf("%s, and %s: the commit has %q", first, second, got)
		}
		found := false
		for _, way := range wayBack.FindAllStringSubmatch(said, -1) {
			if way[2] == "own.txt" {
				found = true
				runs(t, dir, way[4]+way[5])
			}
		}
		if got := readFile(t, dir, "own.txt"); !found || got != "own\n" {
			t.Errorf("%s, and %s: the person has %q again, and it says %q", first, second, got, said)
		}
	}
}

// Mostly the only file that git does not have is the saga's own. It is there before a chapter
// begins, and there is no copy of it to compare with.
func TestTheSagasOwnFileIsNoneOfThem(t *testing.T) {
	t.Parallel()
	dir := gitRepo(t)
	runs(t, dir, "echo the saga > SAGA.md")
	_, again := twice(t, dir, "failed", func() { runs(t, dir, "echo by | tee made.txt > user.txt") }, func() {})
	if !strings.Contains(again, "what the last attempt did was taken back") {
		t.Errorf("it says %q", again)
	}
	if made, user := readFile(t, dir, "made.txt"), readFile(t, dir, "user.txt"); made != "<missing>" || user != "committed\n" {
		t.Errorf("the next attempt left %q and %q", made, user)
	}
	dir = gitRepo(t)
	runs(t, dir, "echo the saga > SAGA.md")
	if _, err := pausedOnce(t, dir, "echo by | tee made.txt > user.txt", "true", "true", "false", nil); err == nil {
		t.Error("it passed")
	}
	if made, user := readFile(t, dir, "made.txt"), readFile(t, dir, "user.txt"); made != "<missing>" || user != "committed\n" {
		t.Errorf("the one that went on left %q and %q", made, user)
	}
}

// What the person did in between with such a file is theirs. It stays, and is named when the
// attempt had harmed the same file.
func TestWhatThePersonDidSinceWithWhatGitDoesNotHave(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct {
		before, attempt, person string
		files                   map[string]string
		kept, status            string
	}{
		"edits what it changed":         {"echo own > own.txt", "echo by > own.txt", "echo mine > own.txt", map[string]string{"own.txt": "mine\n"}, "own.txt", "?? own.txt"},
		"puts back what it deleted":     {"echo own > own.txt", "rm own.txt", "echo mine > own.txt", map[string]string{"own.txt": "mine\n"}, "own.txt", "?? own.txt"},
		"puts it back as it was":        {"echo own > own.txt", "rm own.txt", "echo own > own.txt", map[string]string{"own.txt": "own\n"}, "", "?? own.txt"},
		"deletes what it changed":       {"echo own > own.txt", "echo by > own.txt", "rm own.txt", map[string]string{"own.txt": "<missing>"}, "own.txt", ""},
		"deletes another":               {"echo own > own.txt; echo own > two.txt", "echo by > own.txt", "rm two.txt", map[string]string{"two.txt": "<missing>"}, "", "?? own.txt"},
		"edits another":                 {"echo own > own.txt; echo own > two.txt", "rm own.txt", "echo mine > two.txt", map[string]string{"two.txt": "mine\n"}, "", "?? own.txt\n?? two.txt"},
		"a file for its folder":         {"mkdir own; echo own > own/own.txt", "rm -rf own", "echo mine > own", map[string]string{"own": "mine\n"}, "own/own.txt", "?? own"},
		"a folder for it":               {"echo own > own.txt", "rm own.txt", "mkdir own.txt; echo mine > own.txt/mine.txt", map[string]string{"own.txt/mine.txt": "mine\n"}, "own.txt", "?? own.txt/mine.txt"},
		"an empty folder for it":        {"echo own > own.txt", "rm own.txt", "mkdir own.txt", nil, "", "?? own.txt"},
		"has git keep the other text":   {"echo own > own.txt", "echo by > own.txt", "git add own.txt", nil, "", "AM own.txt"},
		"a new one of the same kind":    {"echo own > own.txt", "rm own.txt", "echo mine > new.txt", map[string]string{"new.txt": "mine\n"}, "", "?? new.txt\n?? own.txt"},
		"nothing, and it was too large": {"dd if=/dev/zero of=own.txt bs=1048576 count=0 seek=11 2>/dev/null", "echo by >> own.txt; echo by > made.txt", "true", nil, "", "?? own.txt"},
	} {
		if c.files == nil {
			c.files = map[string]string{}
		}
		if _, set := c.files["own.txt"]; !set && c.kept == "" && !strings.Contains(name, "too large") {
			c.files["own.txt"] = "own\n"
		}
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			dir := gitRepo(t)
			runs(t, dir, c.before)
			_, again := twice(t, dir, "failed", func() { runs(t, dir, c.attempt) }, func() { runs(t, dir, c.person) })
			for file, want := range c.files {
				if got := readFile(t, dir, file); got != want {
					t.Errorf("%s has %q, not %q", file, got, want)
				}
			}
			_, kept, _ := strings.Cut(again, "because you may have changed it since: ")
			if kept, _, _ = strings.Cut(kept, "\n"); kept != c.kept {
				t.Errorf("it keeps %q, and says %q", kept, again)
			}
			if got := statusOf(t, dir); got != c.status {
				t.Errorf("git says %q", got)
			}
		})
		t.Run(name+", goes on", func(t *testing.T) {
			t.Parallel()
			c := c
			if name == "has git keep the other text" {
				c.files, c.kept, c.status = map[string]string{"own.txt": "by\n"}, "own.txt", "A  own.txt" // it is in the new mark
			}
			dir := gitRepo(t)
			runs(t, dir, c.before)
			said, err := pausedOnce(t, dir, c.attempt, c.person, "echo by > second.txt", "false", nil)
			if err == nil {
				t.Fatal("it passed")
			}
			for file, want := range c.files {
				if got := readFile(t, dir, file); got != want {
					t.Errorf("%s has %q, not %q", file, got, want)
				}
			}
			_, kept, _ := strings.Cut(said, "so they count as yours: ")
			if kept, _, _ = strings.Cut(kept, "\n"); kept != c.kept {
				t.Errorf("it keeps %q, and says %q", kept, said)
			}
			if got := statusOf(t, dir); got != c.status {
				t.Errorf("git says %q", got)
			}
		})
	}
}

// An attempt that ends says at once what it did to such files. After that they may be the
// person's to have again by hand: when no other attempt comes, and when kolk cannot tell who
// did it.
func TestWhatAnAttemptDidToSuchFilesIsSaidWhenItEnds(t *testing.T) {
	t.Parallel()
	const since = "Files of yours that are not in git are not as they were when the chapter began"
	for name, c := range map[string]struct {
		more, person string
		forget       bool // as when it was killed
		again        string
	}{
		"it goes back":         {"true", "true", false, "The chapter had changed files of yours that are not in git, and they are as they were again|two.txt"},
		"killed":               {"true", "true", true, since + "|own.txt, two.txt"},
		"killed, and back":     {"true", "echo own > own.txt; echo two > two.txt", true, ""},
		"their own edit":       {"true", "echo own > own.txt; echo two > two.txt; echo mine > three.txt; git commit -q --allow-empty -m mine", false, ""},
		"committed":            {"true", "git add two.txt; git commit -qm mine", false, since + "|own.txt, two.txt"},
		"committed, with more": {"echo by > user.txt", "git add user.txt; git commit -qm mine", false, since + "|own.txt, two.txt"},
	} {
		dir := gitRepo(t)
		runs(t, dir, "echo own > own.txt; echo two > two.txt; echo three > three.txt")
		once, again := twiceFrom(t, dir, "failed", func() { runs(t, dir, "rm own.txt; echo by > two.txt; "+c.more) }, func() *SagaState {
			state, err := ParseSagaMarkdown(readFile(t, dir, sagaArtifactName))
			if err != nil {
				t.Fatal(err)
			}
			if mark := state.Chapters[0].Mark; c.forget {
				state.Chapters[0].Status = StatusExecuting
				mark.After, mark.Staged, mark.Ended, mark.KeptAfter = "", "", "", ""
			}
			runs(t, dir, c.person)
			return state
		})
		for _, want := range []string{"what it did so far is still in your files", deleted + ": own.txt. ", "The chapter has changed files of yours that are not in git: two.txt. "} {
			if !strings.Contains(once, want) {
				t.Errorf("%s: it ends with %q", name, once)
			}
		}
		got := ""
		if found := wayBack.FindStringSubmatch(again); found != nil {
			got = found[1] + "|" + found[2]
		}
		if got != c.again {
			t.Errorf("%s: then it says %q", name, again)
		}
	}
}

// Of what has no copy it says once that it is gone, when the attempt ends. Later it can be the
// person who took it away.
func TestAFileWithoutACopyIsNamedOnce(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct {
		attempt, person string
		named           bool
	}{
		"the attempt": {"rm large", "true", true},
		"the person":  {"echo by > made.txt", "rm large", false},
	} {
		dir := gitRepo(t)
		runs(t, dir, "echo own > own.txt; dd if=/dev/zero of=large bs=1048576 count=0 seek=11 2>/dev/null")
		once, again := twice(t, dir, "failed", func() { runs(t, dir, c.attempt) }, func() { runs(t, dir, c.person) })
		if strings.Contains(once, "large") != c.named || strings.Contains(again, "large") {
			t.Errorf("%s: it says %q, and then %q", name, once, again)
		}
	}
}
