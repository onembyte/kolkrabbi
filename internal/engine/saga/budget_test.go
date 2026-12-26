package saga_test

import (
	"testing"
	"time"

	"github.com/onembyte/kolkrabbi/internal/engine/saga"
)

func TestBudgetMaxChaptersStops(t *testing.T) {
	t.Parallel()
	budget := saga.SagaBudget{MaxChapters: 3}
	s := &saga.SagaState{
		Chapters: make([]saga.Chapter, 3),
		Criteria: []saga.AcceptanceCriterion{{Description: "x", Done: false}},
	}
	reason := budget.Check(s, 0, 0)
	if reason != saga.StopMaxChapters {
		t.Errorf("got %q, want %q", reason, saga.StopMaxChapters)
	}
}

func TestBudgetMaxChaptersContinues(t *testing.T) {
	t.Parallel()
	budget := saga.SagaBudget{MaxChapters: 5}
	s := &saga.SagaState{
		Chapters: make([]saga.Chapter, 2),
		Criteria: []saga.AcceptanceCriterion{{Description: "x", Done: false}},
	}
	reason := budget.Check(s, 0, 0)
	if reason != saga.StopNone {
		t.Errorf("got %q, want %q", reason, saga.StopNone)
	}
}

func TestBudgetDefaultMaxChapters(t *testing.T) {
	t.Parallel()
	budget := saga.SagaBudget{} // zero → DefaultMaxChapters = 15
	s := &saga.SagaState{
		Chapters: make([]saga.Chapter, 15),
		Criteria: []saga.AcceptanceCriterion{{Description: "x", Done: false}},
	}
	reason := budget.Check(s, 0, 0)
	if reason != saga.StopMaxChapters {
		t.Errorf("got %q, want %q", reason, saga.StopMaxChapters)
	}
}

// The limit counts the chapters that nobody works on any more.
func TestBudgetMaxChaptersCountsWhatWasWorked(t *testing.T) {
	t.Parallel()
	budget := saga.SagaBudget{MaxChapters: 2}
	for status, want := range map[saga.ChapterStatus]saga.StopReason{
		saga.StatusPending: saga.StopNone, saga.StatusPlanning: saga.StopNone, saga.StatusExecuting: saga.StopNone, saga.StatusFailed: saga.StopNone,
		saga.StatusDone: saga.StopMaxChapters, saga.StatusBlocked: saga.StopMaxChapters, saga.StatusAborted: saga.StopMaxChapters,
	} {
		s := &saga.SagaState{Chapters: []saga.Chapter{{Status: saga.StatusDone}, {Status: status}, {Status: saga.StatusPending}}}
		if got := budget.Check(s, 0, 0); got != want {
			t.Errorf("with one that is %s it is %q, not %q", status, got, want)
		}
	}
}

func TestBudgetCostLimitStops(t *testing.T) {
	t.Parallel()
	budget := saga.SagaBudget{CostLimit: 2.50}
	s := &saga.SagaState{
		CumulativeCost: 2.50,
		Criteria:       []saga.AcceptanceCriterion{{Description: "x", Done: false}},
	}
	reason := budget.Check(s, 0, 0)
	if reason != saga.StopCostLimit {
		t.Errorf("got %q, want %q", reason, saga.StopCostLimit)
	}
}

func TestBudgetCostLimitContinues(t *testing.T) {
	t.Parallel()
	budget := saga.SagaBudget{CostLimit: 5.00}
	s := &saga.SagaState{
		CumulativeCost: 4.99,
		Criteria:       []saga.AcceptanceCriterion{{Description: "x", Done: false}},
	}
	reason := budget.Check(s, 0, 0)
	if reason != saga.StopNone {
		t.Errorf("got %q, want %q", reason, saga.StopNone)
	}
}

func TestBudgetTimeoutStops(t *testing.T) {
	t.Parallel()
	budget := saga.SagaBudget{Timeout: 30 * time.Minute}
	s := &saga.SagaState{
		Criteria: []saga.AcceptanceCriterion{{Description: "x", Done: false}},
	}
	reason := budget.Check(s, 0, 30*time.Minute)
	if reason != saga.StopTimeout {
		t.Errorf("got %q, want %q", reason, saga.StopTimeout)
	}
}

func TestBudgetDefaultTimeout(t *testing.T) {
	t.Parallel()
	budget := saga.SagaBudget{} // zero → 1 hour
	s := &saga.SagaState{
		Criteria: []saga.AcceptanceCriterion{{Description: "x", Done: false}},
	}
	reason := budget.Check(s, 0, time.Hour)
	if reason != saga.StopTimeout {
		t.Errorf("got %q, want %q", reason, saga.StopTimeout)
	}
}

func TestBudgetDoomLoopStops(t *testing.T) {
	t.Parallel()
	budget := saga.SagaBudget{}
	s := &saga.SagaState{
		Criteria: []saga.AcceptanceCriterion{{Description: "x", Done: false}},
	}
	reason := budget.Check(s, 3, 0)
	if reason != saga.StopDoomLoop {
		t.Errorf("got %q, want %q", reason, saga.StopDoomLoop)
	}
}

func TestBudgetDoomLoopCustomThreshold(t *testing.T) {
	t.Parallel()
	budget := saga.SagaBudget{DoomThreshold: 5}
	s := &saga.SagaState{
		Criteria: []saga.AcceptanceCriterion{{Description: "x", Done: false}},
	}
	// 4 consecutive failures under threshold of 5 → continue
	reason := budget.Check(s, 4, 0)
	if reason != saga.StopNone {
		t.Errorf("got %q, want %q at 4 failures with threshold 5", reason, saga.StopNone)
	}
	// 5 → stop
	reason = budget.Check(s, 5, 0)
	if reason != saga.StopDoomLoop {
		t.Errorf("got %q, want %q at 5 failures with threshold 5", reason, saga.StopDoomLoop)
	}
}

func TestBudgetGoalCompleteStops(t *testing.T) {
	t.Parallel()
	budget := saga.SagaBudget{}
	s := &saga.SagaState{
		Criteria: []saga.AcceptanceCriterion{
			{Description: "test 1", Done: true},
			{Description: "test 2", Done: true},
		},
	}
	reason := budget.Check(s, 0, 0)
	if reason != saga.StopGoalComplete {
		t.Errorf("got %q, want %q", reason, saga.StopGoalComplete)
	}
}

func TestBudgetGoalCompleteBeatsChapterLimit(t *testing.T) {
	t.Parallel()
	// Goal complete should be reported even if other limits are also hit.
	budget := saga.SagaBudget{MaxChapters: 1}
	s := &saga.SagaState{
		Chapters: make([]saga.Chapter, 5),
		Criteria: []saga.AcceptanceCriterion{
			{Description: "test 1", Done: true},
		},
	}
	reason := budget.Check(s, 0, 0)
	if reason != saga.StopGoalComplete {
		t.Errorf("got %q, want %q (goal complete should take priority)", reason, saga.StopGoalComplete)
	}
}

func TestBudgetNoCriteriaNeverComplete(t *testing.T) {
	t.Parallel()
	budget := saga.SagaBudget{}
	s := &saga.SagaState{
		Criteria: nil, // no criteria → can never be "complete"
	}
	reason := budget.Check(s, 0, 0)
	if reason != saga.StopNone {
		t.Errorf("got %q, want %q with no criteria", reason, saga.StopNone)
	}
}
