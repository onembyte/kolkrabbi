package engine

import (
	"fmt"
	"sync"

	"github.com/onembyte/kolkrabbi/internal/xid"
)

// subagentBoard is what the engine remembers about a run's children: the id and
// the last status of each task, how many are working, and which are held at a
// pause. The per-task goroutines all write to it.
//
// It applies the status rules and announces nothing. A method returns what
// changed, and the Agent tells the observer and the bus after the lock is
// released: a slow renderer must not be able to stall the run it is describing.
type subagentBoard struct {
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
	status map[int]SubagentStatus
	// running is how many subagents are working right now.
	running int
	// heldChildren and heldTasks wait for a pause to be durable before anything
	// says they are paused (announcePausedChildren).
	heldChildren []pausedChild
	heldTasks    []int
}

// pausedChild is a child that stopped at the run's limit. It is announced as
// paused only once the pause it belongs to is durable.
type pausedChild struct {
	childTurn string
	index     int
	model     string
}

func (b *subagentBoard) reset() {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.boardState = boardState{}
}

// count adjusts how many are working and returns the result.
func (b *subagentBoard) count(delta int) int {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.running = max(b.running+delta, 0)
	return b.running
}

// taskID is the canonical id for one task of a turn: the saved one when the task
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
func (b *subagentBoard) taskID(turn string, index int, saved string) string {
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

func (b *subagentBoard) at(index int) (SubagentStatus, bool) {
	b.mu.Lock()
	defer b.mu.Unlock()
	status, found := b.status[index]
	return status, found
}

func (b *subagentBoard) put(index int, status SubagentStatus) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.putLocked(index, status)
}

func (b *subagentBoard) putLocked(index int, status SubagentStatus) {
	if b.status == nil {
		b.status = map[int]SubagentStatus{}
	}
	b.status[index] = status
}

// advance moves a task to its next step. It reports false when there is nothing
// to say: no such task, the step it is already on, or a move the rules refuse.
func (b *subagentBoard) advance(index int, state SubagentState, phase SubagentPhase, step string) (SubagentStatus, bool) {
	b.mu.Lock()
	defer b.mu.Unlock()
	status, found := b.status[index]
	if !found {
		return SubagentStatus{}, false
	}
	step = compactSubagentStep(step)
	if status.State == state && status.Phase == phase && status.Step == step {
		return status, false
	}
	next, err := advanceSubagentStatus(status, state, phase, step)
	if err != nil {
		return status, false
	}
	b.status[index] = next
	return next, true
}

// finish ends a task, under the id given when it never said it started. It
// reports false for one that had already ended, which keeps how it ended and
// takes only the model that ran it.
func (b *subagentBoard) finish(index int, id string, ok bool, model, effort string) (SubagentStatus, bool) {
	b.mu.Lock()
	defer b.mu.Unlock()
	status, found := b.status[index]
	if !found {
		status, _ = advanceSubagentStatus(
			SubagentStatus{ID: id, Index: index + 1, Total: index + 1},
			SubagentWorking, SubagentPhaseProvider, "starting provider",
		)
	}
	status.Model = model
	status.Effort = effort
	ended := status.State == SubagentDone || status.State == SubagentFailed || status.State == SubagentBlocked
	if !ended {
		state, step := SubagentFailed, "failed"
		if ok {
			state, step = SubagentDone, "completed"
		}
		status, _ = advanceSubagentStatus(status, state, SubagentPhaseComplete, step)
	}
	b.putLocked(index, status)
	return status, !ended
}

// reroute records that a task fell back to another model.
func (b *subagentBoard) reroute(index int, model, effort string) (SubagentStatus, bool) {
	b.mu.Lock()
	defer b.mu.Unlock()
	status, found := b.status[index]
	if !found {
		return SubagentStatus{}, false
	}
	status.Model = model
	status.Effort = effort
	status, _ = advanceSubagentStatus(status, SubagentWorking, SubagentPhaseProvider,
		fmt.Sprintf("falling back to %s", model))
	b.status[index] = status
	return status, true
}

func (b *subagentBoard) holdChild(child pausedChild) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.heldChildren = append(b.heldChildren, child)
}

func (b *subagentBoard) holdTask(index int) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.heldTasks = append(b.heldTasks, index)
}

// takeHeld hands over what is held at a pause, and holds it no longer.
func (b *subagentBoard) takeHeld() ([]pausedChild, []int) {
	b.mu.Lock()
	defer b.mu.Unlock()
	children, tasks := b.heldChildren, b.heldTasks
	b.heldChildren, b.heldTasks = nil, nil
	return children, tasks
}
