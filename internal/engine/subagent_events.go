package engine

import (
	"encoding/json"
	"slices"
	"strconv"

	"github.com/onembyte/kolkrabbi/internal/bus"
	"github.com/onembyte/kolkrabbi/internal/engine/subagent"
	"github.com/onembyte/kolkrabbi/protocol"
)

// The protocol has defined subagent.started and subagent.finished since A7, and
// until now nothing published either. That is why an orchestrated run could not
// say how wide it had gone: the information never left the engine.
//
// These are the publisher. They are deliberately the only thing this file does —
// a subagent's *work* is the orchestrator's business, what is remembered about it
// is the board's (package subagent), and its *visibility* is this one.

// RunningSubagents is how many subagents are working right now.
//
// The count remains available to compact or non-interactive surfaces; richer
// interactive surfaces consume the typed Subagents lifecycle instead.
func (a *Agent) RunningSubagents() int { return a.children.Count(0) }

// noteSubagents adjusts the count and tells whoever is watching.
//
// runOneTask runs in a goroutine per task, so this is written from several at
// once; the observer is called outside the lock, because a slow renderer must
// not be able to stall the run it is describing.
func (a *Agent) noteSubagents(delta int) {
	running := a.children.Count(delta)
	if a.Agents != nil {
		a.Agents(running)
	}
}

// subagentTaskID is the canonical id for one task in the current turn.
func (a *Agent) subagentTaskID(index int) string {
	return a.children.TaskID(a.lastTurnID, index, a.executionTask(index).ID)
}

func (a *Agent) newSubagentStatus(tasks []Task, index int, childTurn, model, effort string) subagent.Status {
	summary := tasks[index].Title
	if summary == "" {
		summary = "task " + strconv.Itoa(index+1)
	}
	return subagent.Status{
		ID:        a.subagentTaskID(index),
		ChildTurn: childTurn,
		Index:     index + 1,
		Total:     len(tasks),
		Model:     model,
		Effort:    effort,
		Summary:   summary,
		Sequence:  a.executionTask(index).Sequence,
	}
}

func (a *Agent) queueSubagentStatus(tasks []Task, index int, childTurn, model, effort string) subagent.Status {
	saved := a.executionTask(index)
	status, err := subagent.Advance(
		a.newSubagentStatus(tasks, index, childTurn, model, effort),
		subagent.Queued, subagent.PhaseSchedule, "queued",
	)
	if err != nil {
		return subagent.Status{}
	}
	if prior, settled := executionOutcome(saved); settled {
		status.State, status.Phase, status.Step = subagent.Done, subagent.PhaseComplete, "saved: "+prior.Status.String()
		switch prior.Status {
		case statusFailed, statusIncomplete:
			status.State = subagent.Failed
		case statusBlocked, statusOverBudget:
			status.State = subagent.Blocked
		}
	} else if saved.Sequence > 0 {
		status.State, status.Step = subagent.Waiting, "continuing saved task"
	}
	a.children.Put(index, status)
	return status
}

func (a *Agent) startSubagentStatus(tasks []Task, index int, childTurn, model, effort string) subagent.Status {
	status, found := a.children.At(index)
	if !found {
		status = a.newSubagentStatus(tasks, index, childTurn, model, effort)
	}
	status.ChildTurn = childTurn
	status.Model = model
	status.Effort = effort
	status, err := subagent.Advance(status, subagent.Working, subagent.PhaseSchedule, "started")
	if err != nil {
		return subagent.Status{}
	}
	a.children.Put(index, status)
	return status
}

func (a *Agent) updateSubagentStatus(index int, state subagent.State, phase subagent.Phase, step string) bool {
	status, changed := a.children.Advance(index, state, phase, step)
	if changed {
		a.notifySubagent(status)
	}
	return changed
}

func (a *Agent) updateSubagentStatusRoute(index int, model, effort string) {
	if status, found := a.children.Reroute(index, model, effort); found {
		a.notifySubagent(status)
	}
}

func (a *Agent) blockSubagentStatus(index int, reason string) {
	a.updateSubagentStatus(index, subagent.Blocked, subagent.PhaseComplete, reason)
}

func (a *Agent) notifySubagent(status subagent.Status) {
	a.executionMu.Lock()
	if a.execution != nil && status.Index > 0 && status.Index <= len(a.execution.Tasks) {
		task := &a.execution.Tasks[status.Index-1]
		task.ID, task.Sequence = status.ID, status.Sequence
	}
	a.executionMu.Unlock()
	if a.Subagents != nil {
		a.Subagents(status)
	}
	a.publishSubagentWork(status)
}

func (a *Agent) publishSubagentWork(status subagent.Status) {
	if a.Bus == nil || status.ID == "" || status.ChildTurn == "" || status.Sequence == 0 {
		return
	}
	data, err := json.Marshal(protocol.WorkUpdatedData{
		ID:        status.ID,
		ChildTurn: status.ChildTurn,
		Role:      protocol.WorkRoleSubagent,
		State:     protocol.WorkState(status.State),
		Phase:     protocol.WorkPhase(status.Phase),
		Step:      status.Step,
		Sequence:  status.Sequence,
		Index:     status.Index,
		Total:     status.Total,
		Model:     status.Model,
		Effort:    status.Effort,
	})
	if err != nil {
		return
	}
	_, _ = a.Bus.Publish(bus.Event{
		Turn: a.lastTurnID,
		Type: protocol.EventWorkUpdated,
		Data: data,
	})
}

// publishSubagentStarted announces one child turn.
func (a *Agent) publishSubagentStarted(tasks []Task, index int, childTurn, model, effort string) {
	if index < 0 || index >= len(tasks) {
		return
	}
	// Counted before the bus check: the count is a separate consumer, and a
	// session with no bus still has a person watching the composer.
	a.noteSubagents(1)
	status := a.startSubagentStatus(tasks, index, childTurn, model, effort)
	if a.Bus == nil {
		a.notifySubagent(status)
		return
	}
	data, err := json.Marshal(protocol.SubagentStartedData{
		ID:        status.ID,
		ChildTurn: childTurn,
		Task:      status.Summary,
		Mode:      a.Mode,
		Index:     index + 1, // the contract is one-based; the slice is not
		Total:     len(tasks),
		// Which rung is about to run this, and why. "Four subagents, three on
		// haiku" is a different fact from "four subagents", and it is the one
		// someone watching a wide run on a subscription wants.
		Level: string(tasks[index].Level),
		Model: status.Model,
	})
	if err != nil {
		return
	}
	_, _ = a.Bus.Publish(bus.Event{
		Turn: a.lastTurnID,
		Type: protocol.EventSubagentStarted,
		Data: data,
	})
	a.notifySubagent(status)
}

// publishSubagentFinished records how one child turn ended.
//
// Published on every path out of a task, including failure: an event that only
// fires on success leaves a counter stuck at a number that never comes down,
// which is worse than no counter at all.
func (a *Agent) publishSubagentFinished(childTurn string, index int, ok bool, model, effort string) {
	a.noteSubagents(-1)
	status, changed := a.children.Finish(index, a.subagentTaskID(index), ok, model, effort)
	if changed {
		a.notifySubagent(status)
	}
	if a.Bus == nil {
		return
	}
	data, err := json.Marshal(protocol.SubagentFinishedData{
		ID:        status.ID,
		ChildTurn: childTurn,
		Mode:      a.Mode,
		OK:        ok,
		// The rung that actually ran it, which is not always the one it
		// started on: a cheaper rung that would not spawn falls back.
		Model: model,
	})
	if err != nil {
		return
	}
	_, _ = a.Bus.Publish(bus.Event{
		Turn: a.lastTurnID,
		Type: protocol.EventSubagentFinished,
		Data: data,
	})
}

// holdSubagentPaused counts the child out at once, as every path out does,
// and says what is true now: it stopped at the limit and the pause is being
// saved. "Paused, waiting for allowance" is kept until the pause is.
func (a *Agent) holdSubagentPaused(childTurn string, index int, model string) {
	a.noteSubagents(-1)
	a.updateSubagentStatus(index, subagent.Waiting, subagent.PhaseSchedule, "stopped at the limit; saving the pause")
	a.children.HoldChild(subagent.PausedChild{ChildTurn: childTurn, Index: index, Model: model})
}

// holdPausedTask keeps an unresolved task's "waiting for allowance" until the
// pause is saved.
func (a *Agent) holdPausedTask(index int) { a.children.HoldTask(index) }

// announcePausedChildren settles what the tasks held at a pause say: paused
// and waiting for the allowance once the pause is durable; stopped at the
// limit with no pause saved otherwise, whether its write failed or the user
// cancelled first. Nothing claims a wait that no saved pause backs.
func (a *Agent) announcePausedChildren(durable bool) {
	children, tasks := a.children.TakeHeld()
	// A held child is usually a held task too; each says it once, in order.
	held := append([]int(nil), tasks...)
	for _, child := range children {
		if !slices.Contains(held, child.Index) {
			held = append(held, child.Index)
		}
	}
	for _, index := range held {
		if durable {
			a.updateSubagentStatus(index, subagent.Waiting, subagent.PhaseSchedule, "paused: waiting for allowance")
		} else {
			a.updateSubagentStatus(index, subagent.Failed, subagent.PhaseComplete, "stopped at the limit; no pause was saved")
		}
	}
	for _, child := range children {
		if a.Bus == nil {
			continue
		}
		data := protocol.SubagentFinishedData{ID: a.subagentTaskID(child.Index), ChildTurn: child.ChildTurn, Mode: a.Mode, Model: child.Model}
		if durable {
			data.Reason = "paused"
		}
		encoded, _ := json.Marshal(data)
		_, _ = a.Bus.Publish(bus.Event{Turn: a.lastTurnID, Type: protocol.EventSubagentFinished, Data: encoded})
	}
}
