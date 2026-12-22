package engine

import (
	"maps"
	"reflect"
	"slices"
	"sync"
	"testing"

	"github.com/onembyte/kolkrabbi/internal/continuity"
)

// childStatuses is a copy of what the board says about each task.
func childStatuses(a *Agent) map[int]SubagentStatus {
	a.children.mu.Lock()
	defer a.children.mu.Unlock()
	return maps.Clone(a.children.status)
}

// A continued run shows its finished tasks as they ended, and only the
// unfinished ones as still to do.
func TestASavedTaskIsQueuedAsItWasLeft(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		saved continuity.Task
		state SubagentState
		phase SubagentPhase
		step  string
	}{
		{continuity.Task{}, SubagentQueued, SubagentPhaseSchedule, "queued"},
		{continuity.Task{Sequence: 4}, SubagentWaiting, SubagentPhaseSchedule, "continuing saved task"},
		{continuity.Task{Status: statusDone.String()}, SubagentDone, SubagentPhaseComplete, "saved: " + statusDone.String()},
		{continuity.Task{Status: statusFailed.String()}, SubagentFailed, SubagentPhaseComplete, "saved: " + statusFailed.String()},
		{continuity.Task{Status: statusIncomplete.String()}, SubagentFailed, SubagentPhaseComplete, "saved: " + statusIncomplete.String()},
		{continuity.Task{Status: statusBlocked.String()}, SubagentBlocked, SubagentPhaseComplete, "saved: " + statusBlocked.String()},
		{continuity.Task{Status: statusOverBudget.String()}, SubagentBlocked, SubagentPhaseComplete, "saved: " + statusOverBudget.String()},
	} {
		t.Run(tc.step, func(t *testing.T) {
			t.Parallel()
			tc.saved.ID = "k_saved"
			a := &Agent{execution: &continuity.Run{Tasks: []continuity.Task{tc.saved}}, lastTurnID: "t_1"}
			got := a.queueSubagentStatus([]Task{{}}, 0, "t_child", "m", EffortLow)
			want := SubagentStatus{ID: "k_saved", ChildTurn: "t_child", Index: 1, Total: 1, Model: "m", Effort: EffortLow, Summary: "task 1",
				State: tc.state, Phase: tc.phase, Step: tc.step, Sequence: tc.saved.Sequence + 1}
			if got != want {
				t.Errorf("queued as\n %+v, want\n %+v", got, want)
			}
		})
	}
}

// Every path out of a task publishes a finish, so one can arrive for a task
// that never said it started.
func TestAFinishWithoutAStartStillSaysHowItEnded(t *testing.T) {
	t.Parallel()
	for ok, want := range map[bool]SubagentState{true: SubagentDone, false: SubagentFailed} {
		var seen []SubagentStatus
		a := &Agent{lastTurnID: "t_1", Options: Options{Subagents: func(s SubagentStatus) { seen = append(seen, s) }}}
		a.publishSubagentFinished("t_child", 2, ok, "m", EffortHigh)
		if len(seen) != 1 || seen[0].State != want || seen[0].Index != 3 || seen[0].Model != "m" || seen[0].ID == "" {
			t.Errorf("finish(%v) said %+v, want one %s for task 3", ok, seen, want)
		}
		if a.RunningSubagents() != 0 {
			t.Errorf("%d running after a finish without a start", a.RunningSubagents())
		}
	}
}

// A provider repeats itself; a reader is told only what changed.
func TestARepeatedStepIsSaidOnce(t *testing.T) {
	t.Parallel()
	var seen []string
	a := &Agent{lastTurnID: "t_1", Options: Options{Subagents: func(s SubagentStatus) { seen = append(seen, s.Step) }}}
	a.publishSubagentStarted([]Task{{Title: "one"}}, 0, "t_child", "m", EffortLow)
	for _, step := range []string{"reading", "reading", "  reading\n", "writing", "reading"} {
		a.updateSubagentStatus(0, SubagentWorking, SubagentPhaseTool, step)
	}
	if want := []string{"started", "reading", "writing", "reading"}; !slices.Equal(seen, want) {
		t.Errorf("observers were told %q, want %q", seen, want)
	}
}

func TestATaskThatEndedDoesNotChange(t *testing.T) {
	t.Parallel()
	var seen []SubagentStatus
	a := &Agent{lastTurnID: "t_1", Options: Options{Subagents: func(s SubagentStatus) { seen = append(seen, s) }}}
	a.publishSubagentStarted([]Task{{Title: "one"}}, 0, "t_child", "m", EffortLow)
	a.blockSubagentStatus(0, "not from working")
	a.publishSubagentFinished("t_child", 0, true, "m", EffortLow)
	a.publishSubagentFinished("t_child", 0, false, "m", EffortLow)
	if a.updateSubagentStatus(0, SubagentWorking, SubagentPhaseTool, "one more") || a.updateSubagentStatus(7, SubagentWorking, SubagentPhaseTool, "nobody") {
		t.Error("an ended task, or one that does not exist, took an update")
	}
	if len(seen) != 2 || seen[1].State != SubagentDone || seen[1].Sequence != 2 {
		t.Errorf("observers saw %+v, want the start and one finish", seen)
	}
}

// The tasks of a run start together, so ids are asked for from several
// goroutines at once, and a start has to find the id its finish will use.
func TestTheBoardGivesEachTaskOneIDForTheTurn(t *testing.T) {
	t.Parallel()
	var b subagentBoard
	ids := make([][2]string, 16)
	var wg sync.WaitGroup
	for index := range ids {
		for ask := range 2 {
			wg.Go(func() { ids[index][ask] = b.taskID("t_1", index, "") })
		}
	}
	wg.Wait()
	seen := map[string]bool{}
	for index, pair := range ids {
		if pair[0] == "" || pair[0] != pair[1] || seen[pair[0]] {
			t.Errorf("task %d was given %q and %q", index, pair[0], pair[1])
		}
		seen[pair[0]] = true
	}
	if got := b.taskID("t_1", 20, "k_saved"); got != "k_saved" {
		t.Errorf("a saved task was given %q, want the id it had", got)
	}

	// An index means nothing across turns. What is still running does.
	b.count(1)
	b.put(0, SubagentStatus{State: SubagentWorking})
	if got := b.taskID("t_2", 0, ""); seen[got] {
		t.Errorf("a new turn reused %q", got)
	}
	if _, found := b.at(0); found {
		t.Error("the last turn's status is still on the board")
	}
	if got := b.count(0); got != 1 {
		t.Errorf("a new turn left %d running, want 1", got)
	}
}

func TestTheBoardNeverCountsBelowZero(t *testing.T) {
	t.Parallel()
	var b subagentBoard
	for _, step := range []struct{ delta, want int }{{1, 1}, {1, 2}, {-1, 1}, {-1, 0}, {-1, 0}, {1, 1}} {
		if got := b.count(step.delta); got != step.want {
			t.Errorf("count(%d) = %d, want %d", step.delta, got, step.want)
		}
	}
}

func TestWhatIsHeldAtAPauseIsTakenOnce(t *testing.T) {
	t.Parallel()
	var b subagentBoard
	b.holdChild(pausedChild{index: 1, model: "m"})
	b.holdTask(1)
	b.holdTask(2)
	children, tasks := b.takeHeld()
	if len(children) != 1 || children[0].model != "m" || !slices.Equal(tasks, []int{1, 2}) {
		t.Errorf("took %+v and %v", children, tasks)
	}
	if children, tasks = b.takeHeld(); children != nil || tasks != nil {
		t.Errorf("took them again: %+v and %v", children, tasks)
	}
}

// Every field is filled first, so one added to the board has to be added here,
// where it is seen to be cleared for /new.
func TestAResetBoardHoldsNothing(t *testing.T) {
	t.Parallel()
	b := subagentBoard{boardState: boardState{turn: "t_1", ids: map[int]string{0: "k"}, status: map[int]SubagentStatus{0: {}},
		running: 1, heldChildren: []pausedChild{{index: 0}}, heldTasks: []int{0}}}
	filled := reflect.ValueOf(b.boardState)
	for i := range filled.NumField() {
		if filled.Field(i).IsZero() {
			t.Errorf("%s is not filled by this test", filled.Type().Field(i).Name)
		}
	}
	b.reset()
	if !reflect.ValueOf(b.boardState).IsZero() {
		t.Errorf("after a reset the board holds %+v", b.boardState)
	}
}
