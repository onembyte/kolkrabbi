package subagent

import (
	"fmt"
	"sync"

	"github.com/onembyte/kolkrabbi/internal/xid"
)

// Board is what the engine remembers about a run's children: the id and the last
// status of each task, how many are working, and which are held at a pause. The
// per-task goroutines all write to it. The zero value is an empty board.
//
// It applies the status rules and announces nothing. A method returns what
// changed, and the engine tells the observer and the bus after the lock is
// released: a slow renderer must not be able to stall the run it is describing.
type Board struct {
	mu sync.Mutex
	boardState
}

// boardState is everything a new session clears, held as one value so that a
// field added here cannot be missed by reset.
type boardState struct {
	// ids pairs a task index with the id both of its lifecycle events carry,
	// and turn is the turn they belong to.
	turn   string
	ids    map[int]string
	status map[int]Status
	// running is how many subagents are working right now.
	running int
	// heldChildren and heldTasks wait for a pause to be durable before anything
	// says they are paused.
	heldChildren []PausedChild
	heldTasks    []int
}

// PausedChild is a child that stopped at the run's limit. It is announced as
// paused only once the pause it belongs to is durable.
type PausedChild struct {
	ChildTurn string
	Index     int
	Model     string
}

// Reset empties the board for a new session.
func (b *Board) Reset() {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.boardState = boardState{}
}

// Count adjusts how many are working and returns the result.
func (b *Board) Count(delta int) int {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.running = max(b.running+delta, 0)
	return b.running
}

// TaskID is the canonical id for one task of a turn: the saved one when the task
// is being continued, or a new one.
//
// Minted once per index and remembered, so the start and the finish of one task
// carry the same id. A reader that cannot pair the two events is a reader whose
// count never comes back down — which is the specific way this feature would
// fail while still looking like it worked.
//
// The memo is cleared when the turn changes, because a task index means nothing
// across turns and a stale entry would pair this turn's finish with the last
// turn's start.
//
// It is called from the per-task goroutines, so it takes the same lock the
// count does. Without it two tasks starting together read and write the memo at
// once, which the race detector catches and which a real run can turn into a
// concurrent map write -- a panic mid-turn, not a wrong number.
func (b *Board) TaskID(turn string, index int, saved string) string {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.turn != turn {
		b.turn = turn
		b.ids = nil
		b.status = nil
	}
	if id, minted := b.ids[index]; minted {
		return id
	}
	if b.ids == nil {
		b.ids = map[int]string{}
	}
	id := saved
	if id == "" {
		id = xid.New(xid.Task)
	}
	b.ids[index] = id
	return id
}

// At is what a task last said, and whether it has said anything this turn.
func (b *Board) At(index int) (Status, bool) {
	b.mu.Lock()
	defer b.mu.Unlock()
	status, found := b.status[index]
	return status, found
}

// Put sets what a task says, whatever it said before.
func (b *Board) Put(index int, status Status) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.putLocked(index, status)
}

func (b *Board) putLocked(index int, status Status) {
	if b.status == nil {
		b.status = map[int]Status{}
	}
	b.status[index] = status
}

// Advance moves a task to its next step. It reports false when there is nothing
// to say: no such task, the step it is already on, or a move the rules refuse.
func (b *Board) Advance(index int, state State, phase Phase, step string) (Status, bool) {
	b.mu.Lock()
	defer b.mu.Unlock()
	status, found := b.status[index]
	if !found {
		return Status{}, false
	}
	step = CompactStep(step)
	if status.State == state && status.Phase == phase && status.Step == step {
		return status, false
	}
	next, err := Advance(status, state, phase, step)
	if err != nil {
		return status, false
	}
	b.status[index] = next
	return next, true
}

// Finish ends a task, under the id given when it never said it started. It
// reports false for one that had already ended, which keeps how it ended and
// takes only the model that ran it.
func (b *Board) Finish(index int, id string, ok bool, model, effort string) (Status, bool) {
	b.mu.Lock()
	defer b.mu.Unlock()
	status, found := b.status[index]
	if !found {
		status, _ = Advance(
			Status{ID: id, Index: index + 1, Total: index + 1},
			Working, PhaseProvider, "starting provider",
		)
	}
	status.Model = model
	status.Effort = effort
	ended := status.State == Done || status.State == Failed || status.State == Blocked
	if !ended {
		state, step := Failed, "failed"
		if ok {
			state, step = Done, "completed"
		}
		status, _ = Advance(status, state, PhaseComplete, step)
	}
	b.putLocked(index, status)
	return status, !ended
}

// Reroute records that a task fell back to another model.
func (b *Board) Reroute(index int, model, effort string) (Status, bool) {
	b.mu.Lock()
	defer b.mu.Unlock()
	status, found := b.status[index]
	if !found {
		return Status{}, false
	}
	status.Model = model
	status.Effort = effort
	status, _ = Advance(status, Working, PhaseProvider,
		fmt.Sprintf("falling back to %s", model))
	b.status[index] = status
	return status, true
}

// HoldChild keeps a child that stopped at the limit until its pause is saved.
func (b *Board) HoldChild(child PausedChild) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.heldChildren = append(b.heldChildren, child)
}

// HoldTask keeps a task that never finished until the pause is saved.
func (b *Board) HoldTask(index int) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.heldTasks = append(b.heldTasks, index)
}

// TakeHeld hands over what is held at a pause, and holds it no longer.
func (b *Board) TakeHeld() ([]PausedChild, []int) {
	b.mu.Lock()
	defer b.mu.Unlock()
	children, tasks := b.heldChildren, b.heldTasks
	b.heldChildren, b.heldTasks = nil, nil
	return children, tasks
}
