package cli

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/onembyte/kolkrabbi/internal/checkpoint"
	"github.com/onembyte/kolkrabbi/internal/engine"
	"github.com/onembyte/kolkrabbi/internal/provider"
)

// undoTask takes back one writing subagent's file changes.
//
// It deliberately does not trim the conversation the way `/undo` does. A turn
// that ran five subagents is one turn: taking back its history to undo the
// second would take the other four with it. But files and history still have to
// stay in step — the divergence `/undo` exists to prevent — so the model is
// told, in the transcript, exactly what went back.
func (a *app) undoTask(ctx context.Context, ag *engine.Agent, arg string) {
	store, ok := ag.Ckpt.(*checkpoint.Store)
	if !ok || ag.Ckpt == nil {
		fmt.Fprintln(a.stdout, "checkpointing is not enabled, so there is no subagent to take back.")
		return
	}

	snapshots := store.TaskSnapshots()
	if arg == "" {
		if len(snapshots) == 0 {
			fmt.Fprintln(a.stdout, "no subagent in this session has a snapshot to take back.")
			return
		}
		fmt.Fprintln(a.stdout, "subagents that can be taken back on their own:")
		for i, snapshot := range snapshots {
			spent := ""
			if snapshot.Consumed {
				spent = " — already taken back"
			}
			fmt.Fprintf(a.stdout, "  %d. %s (%d file(s))%s\n", i+1, snapshot.Title, len(snapshot.Paths), spent)
		}
		fmt.Fprintln(a.stdout, "`/undo task <n>` takes one back and leaves the rest of the turn alone.")
		return
	}

	n, err := strconv.Atoi(arg)
	if err != nil {
		fmt.Fprintf(a.stderr, "`/undo task <n>` takes a subagent number, not %q.\n", arg)
		return
	}

	result, err := store.RewindTask(ctx, n)
	var unknown *checkpoint.UnknownEnd
	if errors.As(err, &unknown) {
		fmt.Fprintf(a.stderr, "kolk does not know when the turn of subagent %d ended, so it cannot tell what the subagent changed from what you changed. Nothing was touched.\n", n)
		fmt.Fprintln(a.stderr, "changed by the subagent:")
		a.printInQuestion(unknown.Files)
		fmt.Fprintln(a.stderr, "`/undo all` puts back everything since the last turn began, your own changes included.")
		return
	}
	if err != nil {
		fmt.Fprintf(a.stderr, "undo failed: %v\n", err)
		return
	}
	restored := result.Restored
	title := ""
	if n >= 1 && n <= len(snapshots) {
		title = snapshots[n-1].Title
	}
	if len(restored) == 0 && len(result.Kept) == 0 {
		fmt.Fprintf(a.stdout, "subagent %d (%s) changed no files; nothing to take back.\n", n, title)
		return
	}
	if len(result.Kept) > 0 {
		fmt.Fprintf(a.stdout, "kept %d file(s) that changed again later, by another subagent or after the turn — taking them back would erase that too:\n", len(result.Kept))
		for _, path := range result.Kept {
			fmt.Fprintln(a.stdout, "  "+shownName(path))
		}
	}
	if len(restored) == 0 {
		return
	}
	fmt.Fprintf(a.stdout, "took back subagent %d (%s), %d file(s) restored:\n", n, title, len(restored))
	names := make([]string, len(restored))
	for i, path := range restored {
		names[i] = shownName(path)
		fmt.Fprintln(a.stdout, "  "+names[i])
	}

	// Without this the model goes on believing edits that are no longer on
	// disk are still there, and reasons from them next turn.
	if ag.Sess != nil {
		ag.Sess.AppendMessage(provider.Message{
			Role: "user",
			Content: fmt.Sprintf("I took back subagent %d (%s) with `/undo task %d`. Its changes to %s are gone; "+
				"the rest of the turn stands. Do not assume those edits are still on disk.",
				n, title, n, strings.Join(names, ", ")),
		})
		// Persisted now, not at the next autosave: a transcript on disk that
		// still believes the edits exist is what a resume would act on (V34.2b).
		if err := ag.Sess.Save(); err != nil {
			fmt.Fprintf(a.stderr, "warning: the undo note was not saved with the session: %v\n", err)
		}
	}
}
