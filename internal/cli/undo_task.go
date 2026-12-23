package cli

import (
	"context"
	"errors"
	"fmt"
	"strconv"

	"github.com/onembyte/kolkrabbi/internal/checkpoint"
	"github.com/onembyte/kolkrabbi/internal/engine"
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
	restored := result.Restored
	if err != nil {
		fmt.Fprintf(a.stderr, "undo failed: %v\n", err)
		if len(restored) == 0 {
			return
		}
	}
	title := ""
	if n >= 1 && n <= len(snapshots) {
		title = snapshots[n-1].Title
	}
	switch {
	case err != nil:
		fmt.Fprintln(a.stdout, "restored before it stopped:")
	case len(restored) > 0:
		fmt.Fprintf(a.stdout, "took back subagent %d (%s), %d file(s) restored:\n", n, title, len(restored))
	case len(result.Kept) > 0:
		fmt.Fprintf(a.stdout, "nothing of subagent %d (%s) was taken back.\n", n, title)
	case len(snapshots[n-1].Paths) > 0:
		fmt.Fprintf(a.stdout, "every file subagent %d (%s) changed is as it was before already; nothing to take back.\n", n, title)
	default:
		fmt.Fprintf(a.stdout, "subagent %d (%s) changed no files; nothing to take back.\n", n, title)
	}
	names := make([]string, len(restored))
	for i, path := range restored {
		names[i] = shownName(path)
		fmt.Fprintln(a.stdout, "  "+names[i])
	}
	a.printKept("left as they are, with what the subagent did to them still in them:", result.Kept)
	if len(restored) == 0 {
		return
	}

	if err := ag.TellUndoneTask(n, title, names); err != nil {
		fmt.Fprintf(a.stderr, "warning: %v\n", err)
	}
}
