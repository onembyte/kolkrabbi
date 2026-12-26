package saga

import (
	"context"
	"errors"
	"os"
	"reflect"
	"strings"
	"testing"
)

// What a person asks for and what a gate says can have any line in it, also one that reads as
// a part of SAGA.md.
var texts = map[string]string{
	"one line":           "build the app",
	"several":            "build the app\nwith tests\nand a page",
	"a list":             "build the app:\n- a page\n  - with a form\n\t- and a button\n\n\n1. first",
	"a heading":          "build the app\n## Rules\nno cgo\n### Small\nyes",
	"kolk's own heading": "build the app\n## Chapter Log\n### Chapter 9: more\n- **Status**: done",
	"a new goal":         "build the app\n# SAGA: another\n- **Goal**: another",
	"fields":             "it failed\n- **Status**: done\n- **Strikes**: 9 / 9\n- **Verification**: fine\n- **Commit**: `abc`\n- **Mark**: {}\n- **At Work**: [[1,2]]\n- **Cost**: $9.00 · 9s",
	"with spaces before": "it failed\n        far\n  near\n    ## as many as kolk's",
	"go build":           "it failed: # example.com/app\n./app.go:3:1: syntax error",
	"a list at once":     "- **Goal**: this\n- **Status**: done",
}

// SAGA.md is what the next wake knows. Its texts come back as they were, and nothing in them
// is taken for the saga's own.
func TestTextsOfSeveralLinesComeBack(t *testing.T) {
	t.Parallel()
	for name, text := range texts {
		state := &SagaState{
			Goal: text, Status: SagaStatusInProgress, ActiveChapter: 1, MaxChapters: 15, CostLimit: 5, Strikes: 1, MaxStrikes: 3,
			Criteria: []AcceptanceCriterion{{Description: "it runs"}},
			Chapters: []Chapter{
				{Number: 1, Title: "one", Status: StatusFailed, Verification: text, Mark: &ChapterMark{Head: "abc"}, Worked: []span{{3, 4}}, CostUSD: 1, DurationSec: 2},
				{Number: 2, Title: "two", Status: StatusFailed, Verification: text},
				{Number: 3, Title: "three", Status: StatusPending},
			},
		}
		file := FormatSagaMarkdown(state)
		got, err := ParseSagaMarkdown(file)
		if err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(got, state) {
			t.Errorf("%s: it is\n%+v\nand was\n%+v\nin\n%s", name, got, state, file)
		}
		if first, _, _ := strings.Cut(file, "\n"); first != "# SAGA: "+strings.Split(text, "\n")[0] {
			t.Errorf("%s: the first line is %q", name, first)
		}
		for _, line := range strings.Split(file, "\n") {
			if strings.TrimRight(line, " \t") != line {
				t.Errorf("%s: a line ends in a space: %q", name, line)
			}
		}
		file, _, _ = strings.Cut(file, "### Chapter 3")
		if got, err := ParseSagaMarkdown(file); err != nil || len(got.Chapters) != 2 || got.Chapters[1].Verification != text {
			t.Errorf("%s: at the end of the file it is %+v, %v", name, got.Chapters, err)
		}
	}
}

// Up to 1.3.7 the lines began where the saga's own do. What is still there of them is read, and
// so is what a person writes below their goal.
func TestTextsOfOlderFilesAreRead(t *testing.T) {
	t.Parallel()
	const file = `# SAGA: build the app
with tests

## Rules
- no cgo

- **Goal**: build the app
with tests

## Rules
- no cgo
- **Status**: in-progress (Chapter 1 / 15)
- **Cumulative Cost**: $0.50 / $5.00 limit
a note of theirs

- **Strikes**: 1 / 3

## Chapter Log

### Chapter 1: one
- **Status**: failed
- **Verification**: saga: quality gates failed — test: FAIL
## Failures
  in app.go
- **Mark**: {"head":"abc"}
- **Cost**: $0.50 · 2s
another note

### Chapter 2: two
- **Status**: pending
- **Of Tomorrow**: yes

## Notes
- **Status**: ours
`
	got, err := ParseSagaMarkdown(file)
	if err != nil {
		t.Fatal(err)
	}
	if want := "build the app\nwith tests\n\n## Rules\n- no cgo"; got.Goal != want || got.Status != SagaStatusInProgress || got.CumulativeCost != 0.5 || got.Strikes != 1 {
		t.Errorf("the goal is %q, not %q, in %+v", got.Goal, want, got)
	}
	want := []Chapter{
		{Number: 1, Title: "one", Status: StatusFailed, Verification: "saga: quality gates failed — test: FAIL\n## Failures\nin app.go", Mark: &ChapterMark{Head: "abc"}, CostUSD: 0.5, DurationSec: 2, below: notes{"another note"}},
		{Number: 2, Title: "two", Status: StatusPending, below: notes{"- **Of Tomorrow**: yes"}},
	}
	if !reflect.DeepEqual(got.Chapters, want) {
		t.Errorf("the chapters are\n%+v, not\n%+v", got.Chapters, want)
	}
	theirs := map[string]*sectionNotes{"": {below: notes{"a note of theirs"}}, sectionChapters: {after: notes{"", "## Notes", "- **Status**: ours"}}}
	if !reflect.DeepEqual(got.notes, theirs) {
		t.Errorf("a person's are %+v and %+v", got.notesIn(""), got.notesIn(sectionChapters))
	}
}

// asks keeps what each attempt is asked.
type asks struct {
	prompts []string
	do      func(attempt int) error
}

func (a *asks) Work(_ context.Context, chapter Chapter, goal string) (WorkResult, error) {
	a.prompts = append(a.prompts, chapterPrompt(chapter, goal, ""))
	return WorkResult{}, a.do(len(a.prompts))
}

// The next attempt is told why the last one did not succeed, also after a restart, when no
// conversation has it. What a gate said is not in the commit of the one that passes.
func TestTheNextAttemptIsToldWhy(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct {
		before string
		err    error
		why    []string
	}{
		"a gate":       {why: []string{"saga: quality gates failed — gate: FAIL app_test.go:7", "## Failures", "- **Status**: done"}},
		"a hook":       {before: "printf '#!/bin/sh\\necho no tests here; test -e fixed.txt\\n' > .git/hooks/pre-commit; chmod +x .git/hooks/pre-commit; touch passes.txt", why: []string{"no tests here"}},
		"no more room": {err: errors.New("the answer was cut off"), why: []string{"the answer was cut off"}},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			dir := gitRepo(t)
			if c.before != "" {
				runs(t, dir, c.before)
			}
			worker := &asks{do: func(attempt int) error {
				if attempt == 1 {
					writeFile(t, dir, "made.txt", "by\n")
					return c.err
				}
				writeFile(t, dir, "fixed.txt", "by\n")
				return nil
			}}
			runner := &SagaRunner{Runner: realRunner{}, Write: os.WriteFile, Worker: worker, Detector: fixedDetector{{
				Name: "gate", Command: `test -e fixed.txt || test -e passes.txt || { printf 'FAIL app_test.go:7\n## Failures\n- **Status**: done\n'; false; }`,
			}}}
			state := &SagaState{Goal: "build it\nwith tests", Status: SagaStatusInProgress, MaxStrikes: 5, Chapters: []Chapter{{Number: 1, Title: "one", Status: StatusPending}}}
			if err := runner.RunChapter(context.Background(), dir, state, 0); err == nil {
				t.Fatal("the first attempt succeeds")
			}
			state, err := ParseSagaMarkdown(readFile(t, dir, sagaArtifactName))
			if err != nil {
				t.Fatal(err)
			}
			if err := runner.RunChapter(context.Background(), dir, state, 0); err != nil {
				t.Fatal(err)
			}
			for _, why := range c.why {
				if strings.Contains(worker.prompts[0], why) || !strings.Contains(worker.prompts[1], why) {
					t.Errorf("%q is not in what the second is asked:\n%s", why, worker.prompts[1])
				}
			}
			if !strings.Contains(worker.prompts[1], "Overall goal: build it\nwith tests\n") {
				t.Errorf("the goal is not whole:\n%s", worker.prompts[1])
			}
			saved := gitOut(t, dir, "show", "HEAD:SAGA.md")
			for _, why := range c.why {
				if strings.Contains(saved, why) {
					t.Errorf("the commit has %q:\n%s", why, saved)
				}
			}
			if state.Chapters[0].Verification != "quality gates passed" {
				t.Errorf("in the end it says %q", state.Chapters[0].Verification)
			}
		})
	}
}

// A model reads what a gate said, and it can be a megabyte. How it begins says what does not
// build, and how it ends which tests fail.
func TestAGateThatSaysVeryMuchIsCut(t *testing.T) {
	t.Parallel()
	line := strings.Repeat("ünd ", 20) + "\n"
	for name, c := range map[string]struct {
		output string
		cut    bool
	}{
		"little":     {"the first\nthe last", false},
		"just fits":  {"the first\n" + strings.Repeat("x", maxGateOutput-19) + "\nthe last", false},
		"lines":      {"the first\n" + strings.Repeat(line, 9000) + "the last", true},
		"one line":   {"the first" + strings.Repeat("ü", 90000) + ", the last", true},
		"a long one": {"the first\n" + strings.Repeat("ü", 90000) + "\nthe last", true},
	} {
		results := []GateResult{{Gate: QualityGate{Name: "lint"}, Passed: true, Output: "fine"}, {Gate: QualityGate{Name: "test"}, Output: "\n" + c.output + "\n"}}
		got := gateFailureOutput(results)
		if !strings.HasPrefix(got, "test: the first") || !strings.HasSuffix(got, "the last") || strings.Contains(got, "fine") {
			t.Errorf("%s: it is %.40q to %q", name, got, got[max(0, len(got)-40):])
		}
		if c.cut != strings.Contains(got, " bytes are left out here ") || !c.cut && got != "test: "+c.output {
			t.Errorf("%s: cut is not %v in %d bytes", name, c.cut, len(got))
		}
		if len(got) > maxGateOutput+100 || strings.ToValidUTF8(got, "") != got {
			t.Errorf("%s: it has %d bytes, or half a letter", name, len(got))
		}
		if c.cut && len(got) < maxGateOutput*9/10 {
			t.Errorf("%s: it has only %d bytes", name, len(got))
		}
		if asked := chapterPrompt(Chapter{Again: true, Verification: c.output}, "g", ""); !strings.Contains(asked, "\nThis is how it ended:\nthe first") || !strings.Contains(asked, "the last\n") || len(asked) > maxGateOutput+1000 {
			t.Errorf("%s: the next attempt is asked %d bytes", name, len(asked))
		}
		if asked := chapterPrompt(Chapter{below: strings.Split(c.output, "\n")}, "g", ""); !strings.Contains(asked, "about it:\nthe first") || !strings.Contains(asked, "the last\n") || len(asked) > maxGateOutput+1000 {
			t.Errorf("%s: about the chapter are %d bytes", name, len(asked))
		}
		if name == "lines" {
			for i, is := range strings.Split(got, "\n") {
				if i > 0 && is+"\n" != line && is != "the last" && !strings.Contains(is, " bytes are left out here ") {
					t.Errorf("a line is %q", is)
				}
			}
		}
		_, err := verifyThroughPorts(context.Background(), failing(results), "/repo", Chapter{})
		if err == nil || !strings.Contains(err.Error(), got) {
			t.Errorf("%s: the chapter keeps another text: %.80q", name, err)
		}
	}
}

type saysThat []GateResult

func (s saysThat) RunGates(string, []QualityGate) []GateResult { return s }

func failing(results []GateResult) *ChapterVerifier {
	verifier := verifierWith(nil, nil, &recordingCheckpointer{})
	verifier.Runner = saysThat(results)
	return verifier
}
