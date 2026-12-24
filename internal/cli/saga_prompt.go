package cli

import (
	"context"
	"errors"
	"fmt"

	"github.com/onembyte/kolkrabbi/internal/continuity"
	"github.com/onembyte/kolkrabbi/internal/engine"
	"github.com/onembyte/kolkrabbi/internal/engine/saga"
)

// runInteractivePrompt is the shared ordinary-turn boundary for interactive
// surfaces. An inline marker changes the workflow posture, not the user's
// message: the cleaned goal is persisted in SAGA.md and one wake runs on the
// same agent/session. Unmarked prompts retain the ordinary turn path.
func (a *app) runInteractivePrompt(ctx context.Context, ag *engine.Agent, prompt string) error {
	if run := saga.GoingOn(ctx, ag, prompt); run != nil {
		return a.goOnWithSaga(ctx, ag, run)
	}
	goal, marked := inlineSagaPrompt(prompt)
	if !marked {
		return ag.RunTurn(ctx, prompt)
	}
	if goal == "" {
		fmt.Fprintln(a.stdout, "use /saga inside your request, for example: build an ecommerce web app /saga")
		return nil
	}
	return a.runInlineSaga(ctx, ag, goal)
}

func (a *app) runInlineSaga(ctx context.Context, ag *engine.Agent, text string) error {
	if ag == nil {
		return fmt.Errorf("saga: current agent is required")
	}
	if err := saga.InTheWay(ag); err != nil {
		return err
	}
	opening, err := a.openSaga(text)
	if err != nil {
		return err
	}
	if opening.notice != "" {
		fmt.Fprintln(a.stdout, opening.notice)
	}
	return a.wakeSaga(ctx, ag, opening)
}

// goOnWithSaga is a wake that goes on with a chapter where it stopped, and not anew: its
// model waited for a limit, or failed. The gates and the commit come after it, as always.
func (a *app) goOnWithSaga(ctx context.Context, ag *engine.Agent, run *continuity.Run) error {
	opening, err := savedSaga()
	if err != nil {
		ag.GiveBack(run)
		return err
	}
	if !saga.WaitsFor(opening.state, run.ID) {
		ag.DiscardPending()
		then := ""
		if opening.state != nil && !sagaFinished(opening.state) {
			then = ". Include /saga in your next request to go on with the saga"
		}
		fmt.Fprintln(a.stdout, "◆ the saved request was for an attempt that this saga no longer waits for, so it is dropped. Its work stays in your files"+then)
		return nil
	}
	opening.goOn = run.ID
	err = a.wakeSaga(ctx, ag, opening)
	if err != nil {
		ag.GiveBack(run)
	} else if left, _ := ag.Unfinished(); left != nil {
		ag.DiscardPending() // the saga has stopped before it, for its budget
	}
	return err
}

// wakeSaga runs one wake in the saga's posture.
func (a *app) wakeSaga(ctx context.Context, ag *engine.Agent, opening sagaOpening) (err error) {
	if err := ag.SetPosture(engine.PostureSaga); err != nil {
		return err
	}
	defer func() {
		if restoreErr := ag.SetPosture(engine.Posture("")); restoreErr != nil {
			if err == nil {
				err = restoreErr
			} else {
				err = errors.Join(err, restoreErr)
			}
		}
	}()
	if a.sagaWake != nil {
		return a.sagaWake(ctx, ag)
	}
	return a.runSagaLoop(ctx, ag, opening)
}
