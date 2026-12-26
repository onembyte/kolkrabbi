package saga

import (
	"context"
	"os"
	"strings"
	"testing"
)

const herSaga = `# SAGA: build the app

- **Goal**: build the app
- **Status**: in-progress (Chapter 1 / 15)
- **Cumulative Cost**: $0.50 / $5.00 limit

- **Strikes**: 1 / 3

Ana decides on the colors.
- ask her on Monday

  | a | table |
- **Owner**: Ana

## Plan

### Chapter 9: not of the saga

- **Status**: pending
# SAGA: another

## Acceptance Criteria
Only what we can test.

- [x] it runs
  - on Windows too

  as of 11
- [ ] it has a page

## Chapter Log

Newest last.

### Chapter 1: one
- **Status**: completed
- **Changes**: one
- **Verification**: quality gates passed
- **Commit**: ` + "`abc`" + `
- **Cost**: $0.50 · 2s

This one was hard:
    go run .

#### Details
none

### Chapter 2: a login form
- **Status**: pending
with email and password

## Notes

- **Goal**: ours

    code


the end

## Open Risks & Notes
Read this first.

- the form
  - its colors

  and more
- the page

## Links
https://example.com
`

// SAGA.md is a page that people can edit. What they write into it is theirs, and stays where
// it is.
func TestWhatAPersonWritesStays(t *testing.T) {
	t.Parallel()
	state, err := ParseSagaMarkdown(herSaga)
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.TrimRight(FormatSagaMarkdown(state), "\n") + "\n"; got != herSaga {
		t.Errorf("it is\n%s", got)
	}
	if state.Goal != "build the app" || state.Status != SagaStatusInProgress || state.Strikes != 1 || len(state.Chapters) != 2 || state.Chapters[0].Commit != "abc" || state.Chapters[1].Status != StatusPending {
		t.Errorf("the saga is %+v", state)
	}
	if len(state.Criteria) != 2 || !state.Criteria[0].Done || state.Criteria[1].Done {
		t.Errorf("the criteria are %+v", state.Criteria)
	}

	// The next chapter comes after the last one, and not into a section of theirs.
	state.Chapters = append(state.Chapters, Chapter{Number: 3, Title: "three", Status: StatusPending})
	file := FormatSagaMarkdown(state)
	if again, err := ParseSagaMarkdown(file); err != nil || len(again.Chapters) != 3 || again.Chapters[2].Status != StatusPending || FormatSagaMarkdown(again) != file {
		t.Errorf("with another chapter it is %+v, %v, in\n%s", again.Chapters, err, file)
	}
	for _, line := range strings.Split(herSaga, "\n") {
		if strings.Count(file, line+"\n") < strings.Count(herSaga, line+"\n") {
			t.Errorf("%q is gone from\n%s", line, file)
		}
	}
}

// Each line on its own, at each place where a person can write it.
func TestALineOfTheirsStaysWhereverItIs(t *testing.T) {
	t.Parallel()
	const plain = `# SAGA: build the app

- **Goal**: build the app
- **Started**: 2026-12-26 10:00:00
- **Status**: in-progress (Chapter 1 / 15)
- **Cumulative Cost**: $0.50 / $5.00 limit

- **Strikes**: 1 / 3

## Acceptance Criteria
- [ ] it runs

## Chapter Log

### Chapter 1: one
- **Status**: completed
- **Verification**: quality gates passed
- **Commit**: ` + "`abc`" + `
- **Cost**: $0.50 · 2s

### Chapter 2: two
- **Status**: pending

## Open Risks & Notes
- the form

`
	was, err := ParseSagaMarkdown(plain)
	if err != nil {
		t.Fatal(err)
	}
	if got := FormatSagaMarkdown(was); got != plain {
		t.Fatalf("without a line of theirs it is\n%s", got)
	}
	lines := strings.SplitAfter(plain, "\n")
	for at := range lines {
		for _, theirs := range []string{"a note\n", "\na note\n\n", "- a note\n", "- **Note**: yes\n", "\n## Of mine\n\na note\n\n\n- **Status**: pending\n\n", "### a note\n", "  a note\n"} {
			file := strings.Join(lines[:at], "") + theirs + strings.Join(lines[at:], "")
			state, err := ParseSagaMarkdown(file)
			if err != nil {
				t.Fatal(err)
			}
			got := FormatSagaMarkdown(state)
			// Between two lines of the saga's own, a section takes what follows into it, and
			// the goal takes the section.
			rest, _, _ := strings.Cut(strings.Join(lines[at:], ""), "#")
			between := strings.HasPrefix(theirs, "\n##") && strings.Contains(rest, "- ")
			if between && (!strings.Contains(got, "## Of mine\n") || !strings.Contains(got, "a note\n")) || !between && !strings.Contains(got, strings.TrimSpace(theirs)) {
				t.Errorf("%q before %q is gone:\n%s", theirs, lines[at], got)
			}
			if again, err := ParseSagaMarkdown(got); err != nil || FormatSagaMarkdown(again) != got {
				t.Errorf("%q before %q is not the same the next time", theirs, lines[at])
			}
			if !between && (len(state.Chapters) != 2 || state.Chapters[0].Status != StatusDone || state.Chapters[1].Status != StatusPending || state.Chapters[0].Verification != gatesPassed || state.CumulativeCost != 0.5 || state.Strikes != 1) {
				t.Errorf("with %q before %q the saga is %+v", theirs, lines[at], state)
			}
		}
	}
}

// Notes on both sides of a line of the saga's stay two, and a section can have nothing else.
func TestNotesStayApart(t *testing.T) {
	t.Parallel()
	const file = `# SAGA: build the app

- **Goal**: build the app
- **Status**: in-progress (Chapter 1 / 15)
- **Cumulative Cost**: $0.50 / $5.00 limit


two above

## Acceptance Criteria
none yet

## Chapter Log

newest last

### Chapter 1: one
- **Status**: completed
`
	state, err := ParseSagaMarkdown(file + "first\n- **Commit**: `abc`\nsecond\n")
	if err != nil {
		t.Fatal(err)
	}
	if got, want := FormatSagaMarkdown(state), file+"- **Commit**: `abc`\nfirst\n\nsecond\n\n"; got != want {
		t.Errorf("it is\n%s\nand not\n%s", got, want)
	}
	state.Chapters = nil
	if got := FormatSagaMarkdown(state); !strings.Contains(got, "## Chapter Log\n\nnewest last\n") {
		t.Errorf("without a chapter it is\n%s", got)
	}
}

// A person can add a chapter to a saga in progress. A title is enough, and what stands below it
// is for the model.
func TestAChapterThatAPersonAdds(t *testing.T) {
	t.Parallel()
	dir := gitRepo(t)
	writeFile(t, dir, sagaArtifactName, "# SAGA: build it\n\n## Chapter Log\n\n### Chapter 1: one\n- **Status**: completed\n\n### Chapter 2: a login form\nwith email and password\n\n- no other way in\n\n### Chapter 3: a page\n\n## Notes\nnothing for the model\n")
	worker := &asks{do: func(attempt int) error {
		writeFile(t, dir, "made.txt", strings.Repeat("by\n", attempt))
		return nil
	}}
	runner := &SagaRunner{Runner: realRunner{}, Write: os.WriteFile, Worker: worker, Detector: fixedDetector{{Name: "gate", Command: "true"}}}
	for wake := 1; wake <= 3; wake++ {
		state, err := ParseSagaMarkdown(readFile(t, dir, sagaArtifactName))
		if err != nil {
			t.Fatal(err)
		}
		if reason, err := runner.RunWake(context.Background(), dir, state); err != nil || (reason == StopNoWork) != (wake == 3) {
			t.Fatalf("wake %d ends with %s, %v", wake, reason, err)
		}
	}
	if len(worker.prompts) != 2 {
		t.Fatalf("the model is asked %q", worker.prompts)
	}
	const about = "What SAGA.md says about it:\nwith email and password\n\n- no other way in\n"
	if !strings.Contains(worker.prompts[0], "Overall goal: build it\n") || !strings.Contains(worker.prompts[0], "This chapter (2): a login form\n"+about) || !strings.Contains(worker.prompts[1], "This chapter (3): a page\n\nDo only") {
		t.Errorf("the model is asked\n%s\nand\n%s", worker.prompts[0], worker.prompts[1])
	}
	file := gitOut(t, dir, "show", "HEAD:SAGA.md")
	for _, theirs := range []string{"\nwith email and password\n\n- no other way in\n", "\n## Notes\nnothing for the model\n"} {
		if !strings.Contains(file, theirs) {
			t.Errorf("%q is not in the commit's\n%s", theirs, file)
		}
	}
}

// A person writes the status of a chapter in their own words. Those that kolk knows count in
// any case. With another it cannot tell whether the chapter is to be worked, so it asks before
// anything is paid for.
func TestAStatusInOtherWords(t *testing.T) {
	t.Parallel()
	for word, c := range map[string]struct {
		worked int
		file   string
	}{
		"pending": {1, "completed"}, "Pending": {1, "completed"}, "": {1, "completed"}, "FAILED": {1, "completed"},
		"done": {0, "completed"}, "Done": {0, "completed"}, "Completed": {0, "completed"}, "completed": {0, "completed"},
		"aborted": {0, "aborted"}, "Blocked": {0, "blocked"},
		// kolk was stopped in the middle of the gates.
		"verifying": {1, "completed"},
		"todo":      {-1, "todo"}, "later, with Ana": {-1, "later, with Ana"},
	} {
		dir := gitRepo(t)
		file := "# SAGA: build it\n\n## Chapter Log\n\n### Chapter 1: one\n- **Status**: completed\n\n### Chapter 2: two\n- **Status**: " + word + "\n"
		writeFile(t, dir, sagaArtifactName, file)
		worker := &asks{do: func(int) error { writeFile(t, dir, "one.txt", "by\n"); return nil }}
		planner := &plannerSpy{}
		_, now, reason, err := wakesOn(t, dir, &SagaRunner{Worker: worker, Planner: planner})
		if c.worked < 0 {
			if err == nil || !strings.Contains(err.Error(), `chapter 2 in SAGA.md has the status "`+word+`"`) || !strings.Contains(err.Error(), `"pending"`) || len(worker.prompts)+planner.calls != 0 {
				t.Errorf("%q: it ends with %s, %v, after %d and %d calls", word, reason, err, planner.calls, len(worker.prompts))
			}
			if now != file {
				t.Errorf("%q: the file is\n%s", word, now)
			}
			continue
		}
		if err != nil || len(worker.prompts) != c.worked || !strings.Contains(now, "### Chapter 2: two\n- **Status**: "+c.file+"\n") {
			t.Errorf("%q: it ends with %s, %v, after %d, and is\n%s", word, reason, err, len(worker.prompts), now)
		}
	}
}

// The status of the whole saga can be a person's word as well. It is how they end one.
func TestASagasStatusInOtherWords(t *testing.T) {
	t.Parallel()
	for word, want := range map[string]StopReason{
		"in-progress (Chapter 1 / 15)": StopWake, "In Progress": StopWake, "in_progress": StopWake, "": StopWake,
		"completed": StopGoalComplete, "Completed (Chapter 1 / 15)": StopGoalComplete, "done": StopGoalComplete, "Done (at last)": StopGoalComplete,
		"blocked": StopDoomLoop, "BLOCKED": StopDoomLoop,
		"paused": "", "given up (Chapter 1 / 15)": "",
	} {
		dir := gitRepo(t)
		file := "# SAGA: build it\n\n- **Goal**: build it\n- **Status**: " + word + "\n\n## Chapter Log\n\n### Chapter 1: one\n- **Status**: pending\n"
		writeFile(t, dir, sagaArtifactName, file)
		worker := &asks{do: func(int) error { return nil }}
		_, now, reason, err := wakesOn(t, dir, &SagaRunner{Worker: worker})
		if reason != want || (err == nil) != (want != "") || (len(worker.prompts) == 1) != (want == StopWake) {
			t.Errorf("%q: it ends with %q, %v, after %d", word, reason, err, len(worker.prompts))
		}
		if want != StopWake && now != file {
			t.Errorf("%q: the file is\n%s", word, now)
		}
		if name, _, _ := strings.Cut(word, " ("); want == "" && (err == nil || !strings.Contains(err.Error(), `SAGA.md has the status "`+name+`"`) || !strings.Contains(err.Error(), `"in-progress"`) || !strings.Contains(err.Error(), `"completed"`)) {
			t.Errorf("%q: it says %v", word, err)
		}
	}
}
