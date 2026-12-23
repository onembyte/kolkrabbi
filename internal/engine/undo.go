package engine

import (
	"context"
	"fmt"

	"github.com/onembyte/kolkrabbi/internal/provider"
)

// UndoResult is what one undo took back, in both halves.
type UndoResult struct {
	// Files restored to their state before the turn.
	Files []string
	// Parted are the files that changed again after the turn. What the turn did is
	// out of them, and the later change is still there.
	Parted []string
	// Kept are the files the turn changed that were left as they are, and why:
	// they hold work that is not the turn's and could not be told from it.
	Kept map[string]string
	// Messages removed from the conversation.
	Messages int
	// Finished is set when this put back what the undo before it had left, which
	// had taken the turn out of the conversation already.
	Finished bool
}

// Undo takes back the last turn: the files it changed and the conversation
// that produced them.
//
// Rewind restores files alone, and that leaves the model's history describing
// edits that are no longer on disk — a divergence the user cannot see and the
// model cannot detect, which the next turn then reasons from. Undo is the
// version that keeps the two in step.
//
// The order is deliberate. Files first, and if they cannot be restored the
// conversation is left exactly as it was: a half-undo that rewinds history
// while leaving the edits in place is the same divergence in the other
// direction, and the one that silently loses work.
//
// What changed after the turn is not part of it and stays, unless all is asked.
func (a *Agent) Undo(ctx context.Context, all bool) (UndoResult, error) {
	if a.Ckpt == nil {
		return UndoResult{}, fmt.Errorf("checkpointing is not enabled, so there is no file half to undo")
	}
	finished := all && a.Ckpt.Unfinished()
	restored, parted, kept, err := a.Ckpt.UndoLastTurn(ctx, all)
	result := UndoResult{Files: restored, Parted: parted, Kept: kept, Finished: finished}
	if err != nil || finished {
		return result, err
	}
	result.Messages = a.trimLastTurn()
	return result, nil
}

// trimLastTurn removes the most recent user message and everything after it,
// returning how many messages went.
//
// A turn starts at what the person said. Everything after it — the assistant's
// replies, its tool calls and their results — exists because of that message,
// so taking the turn back means taking all of it.
func (a *Agent) trimLastTurn() int {
	if a.Sess == nil {
		return 0
	}
	messages := a.Sess.GetMessages()
	start := -1
	for i := len(messages) - 1; i >= 0; i-- {
		if messages[i].Role == "user" {
			start = i
			break
		}
	}
	if start < 0 {
		return 0
	}
	kept := make([]provider.Message, start)
	copy(kept, messages[:start])
	a.Sess.SetMessages(kept)
	a.saveFor(saveUndo)
	return len(messages) - start
}
