package saga

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"
)

const openSagaFile = `# SAGA: build it

- **Goal**: build it
- **Status**: in-progress (Chapter 1 / 15)
- **Cumulative Cost**: $0.00 / $5.00 limit

- **Strikes**: 0 / 3

## Acceptance Criteria
- [ ] it runs

## Chapter Log

### Chapter 1: one
- **Status**: pending
of the first

to the end

### Chapter 2: two
- **Status**: pending

## Notes
ask Ana
`

// plans is a planner for one answer. It can take its time.
type plans struct {
	do    func()
	title string
}

func (p plans) Next(context.Context, string, []Chapter) (string, error) {
	p.do()
	return p.title, nil
}

// wakesOn runs one wake on what is in SAGA.md, and returns what it said and how the file is then.
func wakesOn(t *testing.T, dir string, runner *SagaRunner) (said, file string, reason StopReason, err error) {
	t.Helper()
	state, err := ParseSagaMarkdown(readFile(t, dir, sagaArtifactName))
	if err != nil {
		t.Fatal(err)
	}
	var out strings.Builder
	runner.Runner, runner.Out = realRunner{}, &out
	runner.Write = func(path string, data []byte, perm os.FileMode) error { // as atomicfile does it
		if err := os.WriteFile(path+".new", data, perm); err != nil {
			return err
		}
		return os.Rename(path+".new", path)
	}
	if runner.Detector == nil {
		runner.Detector = fixedDetector{{Name: "gate", Command: "true"}}
	}
	reason, err = runner.RunWake(context.Background(), dir, state)
	return out.String(), readFile(t, dir, sagaArtifactName), reason, err
}

// A chapter can be at work for an hour. What a person writes into SAGA.md in that time stays,
// whenever they write it and however the chapter ends.
func TestWhatIsWrittenWhileAChapterIsAtWorkStays(t *testing.T) {
	t.Parallel()
	const add = "echo and Bo >> SAGA.md; "
	for name, c := range map[string]struct {
		work, gate string
		repair     string
		fails      error
		commits    bool
	}{
		"it passes":            {work: add + "echo by > one.txt", gate: "true", commits: true},
		"it changes no file":   {work: add, gate: "true"},
		"its gates fail":       {work: add + "echo by > one.txt", gate: "false"},
		"the model fails":      {work: add + "echo by > one.txt", gate: "true", fails: errors.New("busy")},
		"kolk is stopped":      {work: add + "echo by > one.txt", gate: "true", fails: context.Canceled},
		"during the gates":     {work: "echo by > one.txt", gate: add + "true", commits: true},
		"while a gate fails":   {work: "echo by > one.txt", gate: add + "false"},
		"while it repairs":     {work: "echo by > one.txt", gate: "test -f two.txt", repair: add + "echo by > two.txt", commits: true},
		"it commits by itself": {work: add + "echo by > one.txt; git add -A; git commit -qm its", gate: "true", commits: true},
	} {
		for _, tracked := range []bool{true, false} {
			t.Run(fmt.Sprintf("%s, tracked %v", name, tracked), func(t *testing.T) {
				t.Parallel()
				dir := gitRepo(t)
				writeFile(t, dir, sagaArtifactName, openSagaFile)
				if tracked {
					runs(t, dir, "git add SAGA.md; git commit -qm saga")
				}
				runner := &SagaRunner{
					Worker:   &asks{do: func(int) error { runs(t, dir, c.work); return c.fails }},
					Detector: fixedDetector{{Name: "gate", Command: c.gate}},
				}
				if c.repair != "" {
					runner.Repairer = repairs(func() { runs(t, dir, c.repair) })
				}
				said, file, _, _ := wakesOn(t, dir, runner)
				if !strings.Contains(file, "\n## Notes\nask Ana\n\nand Bo\n") || strings.Count(file, "and Bo") != 1 {
					t.Errorf("it is gone:\n%s", file)
				}
				if strings.Contains(said, sagaArtifactName) {
					t.Errorf("kolk says %q", said)
				}
				if c.commits && !strings.Contains(gitOut(t, dir, "show", "HEAD:SAGA.md"), "and Bo") {
					t.Error("it is not in the chapter's commit")
				}
			})
		}
	}
}

type repairs func()

func (r repairs) Repair(context.Context, Chapter, string) error { r(); return nil }

// What they can write is a note in any place, a criterion and a chapter. The saga goes on with
// it at the next wake.
func TestEachEditIsTaken(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct{ from, to, want, not, gone string }{
		"a note changed":        {"ask Ana", "ask Bo", "\n## Notes\nask Bo\n", "ask Ana", "ask Ana"},
		"a line twice":          {"ask Ana\n", "ask Ana\nask Ana\n", "\n## Notes\nask Ana\nask Ana\n", "", ""},
		"below the chapter":     {"of the first\n", "of the first, and more\n", "\nof the first, and more\n\nto the end\n", "", "of the first"},
		"an empty line less":    {"of the first\n\nto the end\n", "of the first\nto the end\nof it\n", "\nof the first\nto the end\nof it\n", "", ""},
		"below the next":        {"### Chapter 2: two\n", "### Chapter 2: two\nwith a form\n", "### Chapter 2: two\n- **Status**: pending\nwith a form\n", "", ""},
		"a section":             {"ask Ana\n", "ask Ana\n\n## Links\nhere\n", "ask Ana\n\n## Links\nhere\n", "", ""},
		"a criterion":           {"- [ ] it runs\n", "- [ ] it runs\n- [ ] on a phone\n", "- [ ] it runs\n- [ ] on a phone\n", "", ""},
		"below a criterion":     {"- [ ] it runs\n", "- [ ] it runs\n  - in the dark\n", "- [ ] it runs\n  - in the dark\n", "", ""},
		"a chapter":             {"## Notes\n", "### Chapter 3: three\nwith a page\n\n## Notes\n", "### Chapter 3: three\n- **Status**: pending\nwith a page\n", "", ""},
		"one of the same name":  {"## Notes\n", "### Chapter 3: one\nagain\n\n## Notes\n", "### Chapter 3: one\n- **Status**: pending\nagain\n", "", ""},
		"a chapter of a number": {"## Notes\n", "### Chapter 1: three\n\n## Notes\n", "### Chapter 3: three\n- **Status**: pending\n", "### Chapter 1: three", ""},
		"one with another word": {"## Notes\n", "### Chapter 3: three\n- **Status**: later\nwith a page\n\n## Notes\n", "### Chapter 3: three\n- **Status**: later\nwith a page\n", "", ""},
		"another title":         {"### Chapter 2: two\n", "### Chapter 2: a form\n", "### Chapter 2: a form\n- **Status**: pending\n", ": two", "Chapter 2: two"},
		// An editor that was open before the chapter began has the file of that time.
		"in an old copy": {"", "ask Ana\nand Bo\n", "ask Ana\nand Bo\n", "", ""},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			dir := gitRepo(t)
			writeFile(t, dir, sagaArtifactName, openSagaFile)
			said, file, _, err := wakesOn(t, dir, &SagaRunner{Worker: &asks{do: func(int) error {
				now, from := readFile(t, dir, sagaArtifactName), c.from
				if from == "" {
					now, from = openSagaFile, "ask Ana\n"
				}
				if strings.Count(now, from) != 1 {
					t.Errorf("%q is not in:\n%s", from, now)
				}
				writeFile(t, dir, sagaArtifactName, strings.Replace(now, from, c.to, 1))
				writeFile(t, dir, "one.txt", "by\n")
				return nil
			}}})
			if err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(file, c.want) || c.not != "" && strings.Contains(file, c.not) {
				t.Errorf("%q is not in, or %q is:\n%s", c.want, c.not, file)
			}
			if strings.Count(file, "### Chapter 1: one\n- **Status**: completed") != 1 || strings.Count(file, "### Chapter 2") != 1 || strings.Count(file, "it runs") != 1 {
				t.Errorf("the rest is not as it was:\n%s", file)
			}
			if c.gone != "" && !strings.Contains(said, "were taken out while the saga was at work: "+c.gone+"\n") || c.gone == "" && strings.Contains(said, sagaArtifactName) {
				t.Errorf("kolk says %q", said)
			}
		})
	}
}

// A chapter can put an old SAGA.md back, or delete it. That is not an edit of a person's.
func TestAnOldFileIsNoEdit(t *testing.T) {
	t.Parallel()
	for name, work := range map[string]string{
		"checkout": "git checkout -q SAGA.md",
		"stash":    "git stash -q",
		"reset":    "git reset -q --hard",
		"an older": "git reset -q --hard HEAD~1",
		"deleted":  "rm SAGA.md",
		"empty":    ": > SAGA.md",
		"half":     "head -c 60 SAGA.md > .t; cat .t > SAGA.md",
		"no notes": "grep -v Bo SAGA.md > .t; cat .t > SAGA.md",
		"another":  "echo my progress > SAGA.md",
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			dir := gitRepo(t)
			writeFile(t, dir, sagaArtifactName, strings.Replace(openSagaFile, "ask Ana", "ask an older one", 1))
			runs(t, dir, "echo '.*' > .git/info/exclude; git add SAGA.md; git commit -qm older")
			writeFile(t, dir, sagaArtifactName, openSagaFile)
			runs(t, dir, "git add SAGA.md; git commit -qm saga")
			// This is in no commit yet, and Ana is not to be asked any more.
			writeFile(t, dir, sagaArtifactName, strings.NewReplacer("ask Ana", "ask Bo", "$5.00", "$7.00").Replace(openSagaFile))
			said, file, _, err := wakesOn(t, dir, &SagaRunner{Worker: &asks{do: func(int) error {
				runs(t, dir, work+"; echo by > one.txt")
				return nil
			}}})
			if err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(file, "\n## Notes\nask Bo\n") || strings.Contains(file, "Ana") || strings.Contains(file, "older") || !strings.Contains(file, "$7.00") {
				t.Errorf("it is\n%s", file)
			}
			if strings.Contains(said, sagaArtifactName) {
				t.Errorf("kolk says %q", said)
			}
		})
	}
}

// The goal, the limits and what is met are kolk's to go by. A chapter could give itself more
// money, so they stay while one is at work, and that is said. So are lines that are gone.
func TestWhatIsNotTakenIsSaid(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct{ from, to, says string }{
		"the cost":       {"$5.00 limit", "$50.00 limit", "the limits"},
		"the chapters":   {" / 15)", " / 99)", "the limits"},
		"the strikes":    {" / 3\n", " / 9\n", "the limits"},
		"the goal":       {"- **Goal**: build it", "- **Goal**: build a boat", "the goal (build a boat)"},
		"below the goal": {"- **Goal**: build it", "- **Goal**: build it\nand a boat", "the goal (and a boat)"},
		"it is over":     {"- **Status**: in-progress", "- **Status**: completed", "the status"},
		"it is met":      {"- [ ] it runs", "- [x] it runs", "the criteria that are met"},
		"one is gone":    {"- [ ] it runs", "- [ ] it flies", ""},
		"no status":      {"- **Status**: in-progress (Chapter 1 / 15)\n", "", ""},
		"no strikes":     {"- **Strikes**: 0 / 3\n", "", ""},
		"it is new":      {"- [ ] it runs", "- [ ] it runs\n- [x] all of it", "the criteria that are met"},
		"one is done":    {"## Notes\n", "### Chapter 3: three\n- **Status**: completed\n\n## Notes\n", "chapter 3 (three) as completed"},
		"one is left":    {"### Chapter 2: two\n- **Status**: pending\n", "### Chapter 2: two\n- **Status**: aborted\n", "chapter 2 (two) as aborted"},
		"one is later":   {"### Chapter 2: two\n- **Status**: pending\n", "### Chapter 2: two\n- **Status**: later\n", "chapter 2 (two) as later"},
		"a line gone":    {"of the first\n", "another\n", "of the first"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			dir := gitRepo(t)
			writeFile(t, dir, sagaArtifactName, openSagaFile)
			said, file, reason, err := wakesOn(t, dir, &SagaRunner{Worker: &asks{do: func(int) error {
				now := readFile(t, dir, sagaArtifactName)
				if strings.Count(now, c.from) != 1 {
					t.Errorf("%q is not in:\n%s", c.from, now)
				}
				now = strings.Replace(now, c.from, c.to, 1)
				if c.says == "the limits" {
					now = strings.Replace(now, "ask Ana\n", "", 1) // and nothing new
				}
				writeFile(t, dir, sagaArtifactName, now)
				writeFile(t, dir, "one.txt", "by\n")
				return nil
			}}})
			if err != nil || reason != StopWake {
				t.Fatalf("it ends with %s, %v", reason, err)
			}
			if (c.says != "") != (strings.Count(said, sagaArtifactName) == 1) || !strings.Contains(said, c.says) {
				t.Errorf("kolk says %q, and not %q", said, c.says)
			}
			state, err := ParseSagaMarkdown(file)
			if err != nil || state.Goal != "build it" || state.CostLimit != 5 || state.MaxChapters != 15 || state.MaxStrikes != 3 || len(state.Criteria) == 0 || state.Criteria[len(state.Criteria)-1].Done || !strings.Contains(file, "- [ ] it runs\n") || !strings.Contains(file, "ask Ana\n") || strings.Contains(file, ": three") {
				t.Errorf("it is\n%s", file)
			}
		})
	}
}

// kolk changes the status itself when a saga ends. The file has the old one then, and nobody
// has written that.
func TestTheEndOfASagaIsNoEdit(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct {
		chapters, status string
		reason           StopReason
	}{
		"it is complete": {"### Chapter 1: one\n- **Status**: completed\n", SagaStatusCompleted, StopGoalComplete},
		"it is blocked":  {"### Chapter 1: one\n- **Status**: pending\n", SagaStatusBlocked, StopDoomLoop},
	} {
		dir := gitRepo(t)
		writeFile(t, dir, sagaArtifactName, "# SAGA: build it\n\n- **Goal**: build it\n- **Status**: in-progress (Chapter 1 / 15)\n- **Strikes**: 2 / 3\n\n## Chapter Log\n\n"+c.chapters)
		worker := &asks{do: func(int) error { return errors.New("busy") }}
		said, file, reason, err := wakesOn(t, dir, &SagaRunner{Worker: worker, Planner: &plannerSpy{}, Budget: SagaBudget{DoomThreshold: 3}})
		if reason != c.reason || err != nil || !strings.Contains(file, "- **Status**: "+c.status+" (") {
			t.Errorf("%s: it ends with %q, %v, and is\n%s", name, reason, err, file)
		}
		if strings.Contains(said, sagaArtifactName) {
			t.Errorf("%s: kolk says %q", name, said)
		}
	}
}

// What they change while the next chapter is planned is in the file until kolk writes it, and
// is said once.
func TestAnEditIsSaidOnce(t *testing.T) {
	t.Parallel()
	for name, title := range map[string]string{"there is another": "planned", "there is none": ""} {
		dir := gitRepo(t)
		file := "# SAGA: build it\n\n- **Goal**: build it\n- **Status**: in-progress (Chapter 1 / 15)\n\n## Chapter Log\n\n### Chapter 1: one\n- **Status**: completed\n"
		writeFile(t, dir, sagaArtifactName, file)
		worker := &asks{do: func(int) error { return nil }}
		said, _, reason, err := wakesOn(t, dir, &SagaRunner{Worker: worker, Planner: plans{title: title, do: func() {
			writeFile(t, dir, sagaArtifactName, strings.Replace(file, "in-progress (Chapter 1 / 15)", "completed (Chapter 1 / 99)", 1))
		}}})
		if err != nil || strings.Count(said, "That does not count for the status and the limits") != 1 || strings.Count(said, sagaArtifactName) != 1 {
			t.Errorf("%s: it ends with %q, %v, and kolk says %q", name, reason, err, said)
		}
	}
}

// While the next chapter is planned, a person can add one. It comes first, and the saga is not
// complete without it.
func TestAChapterAddedWhileTheNextIsPlanned(t *testing.T) {
	t.Parallel()
	for name, title := range map[string]string{"there is another": "planned", "there is none": ""} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			dir := gitRepo(t)
			writeFile(t, dir, sagaArtifactName, "# SAGA: build it\n\n- **Goal**: build it\n\n## Chapter Log\n\n### Chapter 1: one\n- **Status**: completed\n")
			worker := &asks{do: func(int) error { writeFile(t, dir, "one.txt", "by\n"); return nil }}
			_, file, reason, err := wakesOn(t, dir, &SagaRunner{Worker: worker, Planner: plans{title: title, do: func() {
				runs(t, dir, "printf '\\n### Chapter 2: theirs\\nwith a form\\n' >> SAGA.md")
			}}})
			if err != nil || reason != StopWake || len(worker.prompts) != 1 || !strings.Contains(worker.prompts[0], "This chapter (2): theirs\nWhat SAGA.md says about it:\nwith a form\n") {
				t.Fatalf("it ends with %s, %v, and the model is asked %q", reason, err, worker.prompts)
			}
			if strings.Contains(file, "### Chapter 3: planned\n- **Status**: pending\n") != (title != "") {
				t.Errorf("it is\n%s", file)
			}
		})
	}
}

// It is no edit either when git has put it back while the next chapter is planned, or when
// kolk is being stopped. The file of the last commit is older than what the person has written.
func TestAnOldFileIsNoEditInTheEnd(t *testing.T) {
	t.Parallel()
	dir := gitRepo(t)
	before := strings.TrimSpace(gitOut(t, dir, "rev-parse", "HEAD"))
	writeFile(t, dir, sagaArtifactName, openSagaFile)
	runs(t, dir, "git add SAGA.md; git commit -qm saga")
	for name, chapter := range map[string]Chapter{
		"planning": {Number: 1, Title: "one", Status: StatusDone, Mark: &ChapterMark{Head: before}},
		"stopped":  {Number: 1, Title: "one", Status: StatusExecuting, Mark: &ChapterMark{Head: strings.TrimSpace(gitOut(t, dir, "rev-parse", "HEAD"))}},
	} {
		state, err := ParseSagaMarkdown(strings.Replace(openSagaFile, "ask Ana", "ask Bo", 1))
		if err != nil {
			t.Fatal(err)
		}
		state.Chapters[0], state.ActiveChapter = chapter, 1
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		(&SagaRunner{Runner: realRunner{}}).takeEdits(ctx, dir, state)
		if file := FormatSagaMarkdown(state); !strings.Contains(file, "ask Bo\n") {
			t.Errorf("%s: it is\n%s", name, file)
		}
	}
}

// What is no file is not read: a pipe has no end while nobody writes into it.
func TestWhatIsNoFileIsNotRead(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	runs(t, dir, "mkfifo SAGA.md")
	done := make(chan bool)
	go func() {
		(&SagaRunner{Runner: realRunner{}}).takeEdits(context.Background(), dir, &SagaState{Goal: "build it"})
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(10 * time.Second):
		t.Fatal("kolk waits for somebody to write into it")
	}
}
