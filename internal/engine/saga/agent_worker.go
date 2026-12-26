package saga

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"strings"

	"github.com/onembyte/kolkrabbi/internal/continuity"
	"github.com/onembyte/kolkrabbi/internal/engine"
)

// AgentWorker does a chapter's work by running one agent turn.
//
// It is the only place the saga loop meets a model. Keeping it this thin is
// what lets SagaRunner's budget and doom-loop guards be tested without a
// provider, and what would let a chapter later be worked by a subagent or a
// different model without touching the loop.
type AgentWorker struct {
	Agent *engine.Agent
	// Note is what the user said at this wake when it was not the goal; the
	// chapter is worked with it in view.
	Note string
}

// Work runs the chapter as a single turn and reports what it cost.
func (w AgentWorker) Work(ctx context.Context, chapter Chapter, goal string) (WorkResult, error) {
	if w.Agent == nil {
		return WorkResult{}, fmt.Errorf("saga: no agent to work chapter %d", chapter.Number)
	}

	// Measured as a difference rather than read from the session total. The
	// agent accumulates across the whole session, so charging a chapter the
	// running total would make every chapter look dearer than the last and
	// stop the saga early for money it had already counted.
	before := w.Agent.SessionCostUSD()
	if err := InTheWay(w.Agent); err != nil {
		return WorkResult{}, err
	}
	prompt, result := chapterPrompt(chapter, goal, w.Note), WorkResult{Summary: chapter.Title}
	run, refusal := w.Agent.Unfinished()
	if chapter.GoesOn && run != nil {
		prompt = run.Input
		if strings.HasPrefix(prompt, repairLead) {
			result = WorkResult{Repaired: true}
		}
	} else if refusal != nil {
		// What an attempt left has been taken back, or is the person's by now. The turn
		// below would go on with it, or be refused because of it.
		w.Agent.DiscardPending()
	}
	err := w.Agent.RunTurn(ctx, prompt)
	spent := w.Agent.SessionCostUSD() - before
	if spent < 0 {
		spent = 0
	}
	if err != nil {
		return WorkResult{CostUSD: spent}, err
	}
	result.CostUSD = spent
	return result, nil
}

// The first words of what a saga asks. A session keeps a request that is not done, and by
// these a saga knows its own, also in a session that was saved by 1.3.7.
const (
	chapterLead = "You are working one chapter of a longer effort."
	repairLead  = "The work you just did for this chapter did not pass its quality gates."
)

// ownTurn reports whether a saved request is a chapter's, in the agent's project.
func ownTurn(agent *engine.Agent, run *continuity.Run) bool {
	return run != nil && filepath.Clean(run.Root) == filepath.Clean(agent.Root) &&
		(strings.HasPrefix(run.Input, chapterLead) || strings.HasPrefix(run.Input, repairLead))
}

// GoingOn returns the saved request that a prompt goes on with, when it is a chapter's.
func GoingOn(ctx context.Context, agent *engine.Agent, prompt string) *continuity.Run {
	if agent == nil {
		return nil
	}
	if run := agent.Resuming(ctx, prompt); ownTurn(agent, run) {
		return run
	}
	return nil
}

// WaitsFor reports whether the chapter that is next is the one that a saved request is for.
// The saga may have gone on without it, in another session, or have taken its files back.
func WaitsFor(state *SagaState, request string) bool {
	if state == nil || terminalSagaStop(state) != StopNone {
		return false
	}
	i, is := nextChapter(state)
	return is && state.Chapters[i].Mark != nil && state.Chapters[i].Mark.Request == request
}

// InTheWay is why no chapter can begin in a session: it waits for a limit, or a request of
// the person's own is saved and not done. One of a chapter's is not in the way when nothing
// has to be waited for, because the next attempt begins anew.
func InTheWay(agent *engine.Agent) error {
	run, refusal := agent.Unfinished()
	var paused *engine.PausedError
	if refusal == nil || !errors.As(refusal, &paused) && ownTurn(agent, run) {
		return nil
	}
	return fmt.Errorf("saga: %w", refusal)
}

// chapterPrompt states the chapter and the goal it serves.
//
// Both, and only both: a chapter without its goal is an instruction out of
// context, and a goal without the chapter restates the whole project every
// turn and invites the model to do all of it at once.
func chapterPrompt(chapter Chapter, goal, note string) string {
	var b strings.Builder
	fmt.Fprintf(&b, chapterLead+"\n\nOverall goal: %s\n", goal)
	if note = strings.TrimSpace(note); note != "" {
		fmt.Fprintf(&b, "Note from the user for this wake: %s\n", note)
	}
	if chapter.Again {
		// The conversation can still have that attempt in it, but not what its last gates said.
		b.WriteString("An earlier attempt at this chapter did not succeed, and what it changed may be gone. Go by the files as they are now.\n")
		if why := shortened(chapter.Verification); why != "" {
			fmt.Fprintf(&b, "This is how it ended:\n%s\n", why)
		}
	}
	about := shortened(strings.Join(chapter.below, "\n"))
	if about != "" {
		about = "What SAGA.md says about it:\n" + about + "\n"
	}
	fmt.Fprintf(&b, `
This chapter (%d): %s
%s
Do only this chapter. Make the change, run whatever check proves it, and stop.
The chapter's quality gates run after you finish and will reject work that does
not build or pass its tests.`, chapter.Number, chapter.Title, about)
	return b.String()
}
