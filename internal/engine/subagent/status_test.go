package subagent

import (
	"strings"
	"testing"
)

func TestSubagentStatusTransitionsAreObservedAndMonotonic(t *testing.T) {
	t.Parallel()
	status := Status{
		ID: "k_01ARYZ6S41TSV4RRFFQ69G5FAV", Index: 1, Total: 2,
		Model: "gpt-5.6-luna", Effort: "low", Summary: "inspect the runtime",
	}
	var err error
	status, err = Advance(status, Queued, PhaseSchedule, "  queued\nfor a worker  ")
	if err != nil {
		t.Fatalf("queue transition: %v", err)
	}
	if status.Sequence != 1 || status.Step != "queued for a worker" {
		t.Fatalf("queued status = %+v, want sequence 1 and folded step", status)
	}
	status, err = Advance(status, Waiting, PhaseSchedule, "waiting for task 1")
	if err != nil {
		t.Fatalf("wait transition: %v", err)
	}
	status, err = Advance(status, Working, PhaseProvider, "asking the model")
	if err != nil {
		t.Fatalf("work transition: %v", err)
	}
	status, err = Advance(status, Working, PhaseTool, "running tests")
	if err != nil {
		t.Fatalf("step transition: %v", err)
	}
	status, err = Advance(status, Done, PhaseComplete, "completed")
	if err != nil {
		t.Fatalf("done transition: %v", err)
	}
	if status.Sequence != 5 || status.State != Done || status.Phase != PhaseComplete {
		t.Fatalf("terminal status = %+v, want ordered sequence 5", status)
	}
}

func TestSubagentStatusRejectsBackwardAndPostTerminalTransitions(t *testing.T) {
	t.Parallel()
	working := Status{State: Working, Phase: PhaseProvider, Sequence: 7, Step: "working"}
	if got, err := Advance(working, Queued, PhaseSchedule, "queue again"); err == nil || got != working {
		t.Fatalf("working -> queued = %+v, %v; want unchanged rejection", got, err)
	}
	paused, err := Advance(working, Waiting, PhaseSchedule, "waiting for allowance")
	if err != nil || paused.Sequence != 8 {
		t.Fatalf("working -> waiting = %+v, %v", paused, err)
	}
	resumed, err := Advance(paused, Working, PhaseProvider, "continuing")
	if err != nil || resumed.Sequence != 9 {
		t.Fatalf("waiting -> working = %+v, %v", resumed, err)
	}
	done := Status{State: Done, Phase: PhaseComplete, Sequence: 8, Step: "done"}
	if got, err := Advance(done, Working, PhaseTool, "restart"); err == nil || got != done {
		t.Fatalf("done -> working = %+v, %v; want unchanged rejection", got, err)
	}
}

func TestSubagentStatusRejectsUnknownVocabularyAndEmptySteps(t *testing.T) {
	t.Parallel()
	for name, test := range map[string]struct {
		state State
		phase Phase
		step  string
	}{
		"state": {state: State("mystery"), phase: PhaseSchedule, step: "queued"},
		"phase": {state: Queued, phase: Phase("mystery"), step: "queued"},
		"step":  {state: Queued, phase: PhaseSchedule, step: " \n\t "},
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := Advance(Status{}, test.state, test.phase, test.step); err == nil {
				t.Fatalf("accepted state=%q phase=%q step=%q", test.state, test.phase, test.step)
			}
		})
	}
}

func TestSubagentStepIsBoundedBeforeItReachesASurface(t *testing.T) {
	t.Parallel()
	unsafe := "\x1b[31mworking\x1b[0m\n" + strings.Repeat("x", MaxStepRunes+40)
	status, err := Advance(Status{}, Queued, PhaseSchedule, unsafe)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(status.Step, "\x1b") || strings.ContainsAny(status.Step, "\r\n\t") {
		t.Fatalf("step retained terminal controls: %q", status.Step)
	}
	if len([]rune(status.Step)) > MaxStepRunes {
		t.Fatalf("step has %d runes, want at most %d", len([]rune(status.Step)), MaxStepRunes)
	}
}
