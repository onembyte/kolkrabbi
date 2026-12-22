package subagent

import (
	"reflect"
	"slices"
	"sync"
	"testing"
)

// The tasks of a run start together, so ids are asked for from several
// goroutines at once, and a start has to find the id its finish will use.
func TestTheBoardGivesEachTaskOneIDForTheTurn(t *testing.T) {
	t.Parallel()
	var b Board
	ids := make([][2]string, 16)
	var wg sync.WaitGroup
	for index := range ids {
		for ask := range 2 {
			wg.Go(func() { ids[index][ask] = b.TaskID("t_1", index, "") })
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
	if got := b.TaskID("t_1", 20, "k_saved"); got != "k_saved" {
		t.Errorf("a saved task was given %q, want the id it had", got)
	}

	// An index means nothing across turns. What is still running does.
	b.Count(1)
	b.Put(0, Status{State: Working})
	if got := b.TaskID("t_2", 0, ""); seen[got] {
		t.Errorf("a new turn reused %q", got)
	}
	if _, found := b.At(0); found {
		t.Error("the last turn's status is still on the board")
	}
	if got := b.Count(0); got != 1 {
		t.Errorf("a new turn left %d running, want 1", got)
	}
}

func TestTheBoardNeverCountsBelowZero(t *testing.T) {
	t.Parallel()
	var b Board
	for _, step := range []struct{ delta, want int }{{1, 1}, {1, 2}, {-1, 1}, {-1, 0}, {-1, 0}, {1, 1}} {
		if got := b.Count(step.delta); got != step.want {
			t.Errorf("count(%d) = %d, want %d", step.delta, got, step.want)
		}
	}
}

func TestWhatIsHeldAtAPauseIsTakenOnce(t *testing.T) {
	t.Parallel()
	var b Board
	b.HoldChild(PausedChild{Index: 1, Model: "m"})
	b.HoldTask(1)
	b.HoldTask(2)
	children, tasks := b.TakeHeld()
	if len(children) != 1 || children[0].Model != "m" || !slices.Equal(tasks, []int{1, 2}) {
		t.Errorf("took %+v and %v", children, tasks)
	}
	if children, tasks = b.TakeHeld(); children != nil || tasks != nil {
		t.Errorf("took them again: %+v and %v", children, tasks)
	}
}

// Every field is filled first, so one added to the board has to be added here,
// where it is seen to be cleared for /new.
func TestAResetBoardHoldsNothing(t *testing.T) {
	t.Parallel()
	b := Board{boardState: boardState{turn: "t_1", ids: map[int]string{0: "k"}, status: map[int]Status{0: {}},
		running: 1, heldChildren: []PausedChild{{Index: 0}}, heldTasks: []int{0}}}
	filled := reflect.ValueOf(b.boardState)
	for i := range filled.NumField() {
		if filled.Field(i).IsZero() {
			t.Errorf("%s is not filled by this test", filled.Type().Field(i).Name)
		}
	}
	b.Reset()
	if !reflect.ValueOf(b.boardState).IsZero() {
		t.Errorf("after a reset the board holds %+v", b.boardState)
	}
}
