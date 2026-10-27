package tui

import (
	"context"
	"reflect"
	"strings"
	"testing"
)

// The command palette (2026-10-27): Enter on a blank, idle composer opens a
// searchable palette of every slash command, built from the same registry the
// composer's completions use. It is draft-only — choosing a row puts the
// command in the composer and nothing more — so no row can act on its own,
// least of all a destructive one. The design came out of the navigation
// inventory (docs/navigation-inventory.md) with the Runtime ownership contract
// added after independent review of the first prototype.

func paletteController(commands ...string) *Controller {
	specs := make([]CommandSpec, 0, len(commands))
	for _, name := range commands {
		specs = append(specs, CommandSpec{Name: name, Summary: "command " + name})
	}
	c := NewController(Status{Lifecycle: "ready"}, defaultDraftSize)
	c.SetCommands(specs, 8)
	return c
}

func TestBlankEnterOpensCommandPaletteWithoutRunningAnAction(t *testing.T) {
	c := paletteController("mode", "update", "help")
	effect := c.HandleKey(Key{Kind: KeyEnter})
	pick := c.ModelPicker()
	if effect.Submit != "" || pick == nil || len(pick.Entries) != 3 {
		t.Fatalf("blank Enter: effect=%+v picker=%+v", effect, pick)
	}
	if pick.Entries[0].PickerTitle != "commands" {
		t.Fatalf("palette title = %q", pick.Entries[0].PickerTitle)
	}
	for _, row := range pick.Entries {
		if row.Command != "" || row.Draft != row.ID {
			t.Fatalf("a palette row is not draft-only: %+v", row)
		}
	}
	c.HandleKey(Key{Kind: KeyText, Text: "update"})
	effect = c.HandleKey(Key{Kind: KeyEnter})
	if effect.Submit != "" || effect.PickModel != "" || c.Snapshot().Draft != "/update" {
		t.Fatalf("palette executed or failed to draft: %+v draft=%q", effect, c.Snapshot().Draft)
	}
}

// Whitespace-only is as blank as empty: a draft nobody typed into should not
// behave differently from an empty one, and Enter must not submit it either.
func TestWhitespaceOnlyEnterOpensThePaletteToo(t *testing.T) {
	for _, blank := range []string{"", "  \t\n "} {
		c := paletteController("help", "update", "saga")
		c.HandleKey(Key{Kind: KeyText, Text: "previous exact message"})
		c.HandleKey(Key{Kind: KeyEnter})
		c.FinishTurn("ready")
		if blank != "" {
			c.HandleKey(Key{Kind: KeyText, Text: blank})
		}
		effect := c.HandleKey(Key{Kind: KeyEnter})
		if effect.Submit != "" || c.ModelPicker() == nil || c.Snapshot().Draft != "" {
			t.Fatalf("blank %q submitted or failed to open: %+v", blank, effect)
		}
		// The filter and the escape ladder: a filter that narrows to nothing
		// stays open, the first Esc clears the filter, the second closes the
		// palette, and the history neither recorded nor lost anything.
		c.HandleKey(Key{Kind: KeyText, Text: "not-a-match"})
		if effect := c.HandleKey(Key{Kind: KeyEnter}); effect.Submit != "" || effect.PickModel != "" || c.ModelPicker() == nil {
			t.Fatal("empty filter result dispatched")
		}
		c.HandleKey(Key{Kind: KeyEscape})
		if c.ModelPicker() == nil {
			t.Fatal("first Esc should clear the filter, not close the palette")
		}
		effect = c.HandleKey(Key{Kind: KeyEscape})
		if !effect.PickDismissed || effect.Submit != "" || c.ModelPicker() != nil || c.Snapshot().Status.Lifecycle != "ready" {
			t.Fatalf("cancel state %+v %+v", effect, c.Snapshot())
		}
		c.HandleKey(Key{Kind: KeyUp})
		if c.Snapshot().Draft != "previous exact message" {
			t.Fatal("palette or filter polluted history")
		}
	}
}

func TestBlankPaletteLeavesBusyAndTypedEnterAlone(t *testing.T) {
	c := paletteController("help")
	c.HandleKey(Key{Kind: KeyText, Text: "ordinary request"})
	effect := c.HandleKey(Key{Kind: KeyEnter})
	if effect.Submit != "ordinary request" {
		t.Fatalf("typed Enter = %+v", effect)
	}
	c.HandleKey(Key{Kind: KeyEnter})
	if c.ModelPicker() != nil {
		t.Fatal("busy blank Enter opened a palette")
	}
	c.HandleKey(Key{Kind: KeyText, Text: "next"})
	c.HandleKey(Key{Kind: KeyEnter})
	if !strings.Contains(c.Snapshot().Activity, "queued") {
		t.Fatalf("busy request did not queue: %+v", c.Snapshot())
	}
	// A busy blank Enter neither opens the palette nor disturbs a queue that
	// is already waiting.
	c.HandleKey(Key{Kind: KeyEnter})
	if c.ModelPicker() != nil || c.Queued() != "next" {
		t.Fatalf("busy blank Enter replaced the queue or opened a palette: queued=%q", c.Queued())
	}
}

// The saga marker is an inline protocol detail, not a person-facing command:
// it must not be offered, and nothing in the palette executes in one Enter.
func TestPaletteListsEveryCommandDraftOnlyAndHidesTheInlineMarker(t *testing.T) {
	names := strings.Fields("key mode effort model models plans plogin pmodels pmodels-refresh agents localia compact remember config update stats dash version rate permissions sandbox ask auto-approve full-auto new clear session changes diff plan saga devices undo rewind commit pr doctor theme mcp resume continue help exit quit")
	for _, wanted := range names {
		if wanted == "saga" {
			continue
		}
		c := paletteController(names...)
		c.HandleKey(Key{Kind: KeyEnter})
		pick := c.ModelPicker()
		if pick == nil || len(pick.Entries) != len(names)-1 {
			t.Fatalf("missing registry rows: %+v", pick)
		}
		found := false
		for index, row := range pick.Entries {
			if row.ID == "/saga" || row.Command != "" || row.Draft != row.ID {
				t.Fatalf("unsafe or non-canonical palette row: %+v", row)
			}
			if row.ID == "/"+wanted {
				c.modelIndex = index
				found = true
			}
		}
		if !found {
			t.Fatalf("missing command %s", wanted)
		}
		effect := c.HandleKey(Key{Kind: KeyEnter})
		if effect.Submit != "" || effect.PickModel != "" || !effect.PickDismissed || c.ModelPicker() != nil ||
			c.Snapshot().Draft != "/"+wanted || c.Snapshot().Status.Lifecycle != "ready" {
			t.Fatalf("%s automatically executed or failed to draft: %+v %+v", wanted, effect, c.Snapshot())
		}
	}
}

// A chosen draft needs its own Enter, and picking a row must not cost the
// composer its history: up reaches past the pending draft, down comes back to
// it, and the second Enter submits it like any typed line.
func TestPaletteChosenDraftNeedsItsOwnEnterAndKeepsHistory(t *testing.T) {
	c := paletteController("help", "update")
	c.HandleKey(Key{Kind: KeyText, Text: "earlier"})
	c.HandleKey(Key{Kind: KeyEnter})
	c.FinishTurn("ready")
	c.HandleKey(Key{Kind: KeyEnter})
	c.HandleKey(Key{Kind: KeyText, Text: "update"})
	effect := c.HandleKey(Key{Kind: KeyEnter})
	if effect.Submit != "" || effect.PickModel != "" || c.Snapshot().Draft != "/update" {
		t.Fatalf("selection did not stay as draft: %+v", effect)
	}
	c.HandleKey(Key{Kind: KeyUp})
	if c.Snapshot().Draft != "earlier" {
		t.Fatalf("up after a chosen draft = %q, history=%+v", c.Snapshot().Draft, c.editor.history)
	}
	c.HandleKey(Key{Kind: KeyDown})
	if c.Snapshot().Draft != "/update" {
		t.Fatal("history walk lost the pending palette draft")
	}
	if effect = c.HandleKey(Key{Kind: KeyEnter}); effect.Submit != "/update" {
		t.Fatalf("second Enter did not submit the draft: %+v", effect)
	}
}

// Every overlay keeps its own Enter. The palette opens only from the idle
// composer, so a surface that already owns the keys never sees it.
func TestPaletteNeverStealsEnterFromOpenOverlays(t *testing.T) {
	for _, overlay := range []string{"secret", "approval", "question", "model", "config", "agents"} {
		t.Run(overlay, func(t *testing.T) {
			c := paletteController("help", "update")
			switch overlay {
			case "secret":
				c.RequestSecret("hidden fixture")
			case "approval":
				c.RequestApproval(Approval{Action: "fixture approval"})
			case "question":
				c.RequestQuestion(Question{Options: []string{"yes", "no"}})
			case "model":
				c.RequestModelPicker([]ModelPickEntry{{ID: "fixture-model"}})
			case "config":
				c.RequestConfigPicker([]SettingSpec{{Key: "theme"}})
			case "agents":
				c.agentsView = true
				c.lastRun = []AgentStatus{{ID: "fixture", State: "done"}}
			}
			effect := c.HandleKey(Key{Kind: KeyEnter})
			if effect.Submit != "" {
				t.Fatalf("%s Enter submitted: %+v", overlay, effect)
			}
			if pick := c.ModelPicker(); pick != nil && len(pick.Entries) > 0 && pick.Entries[0].PickerTitle == "commands" {
				t.Fatalf("%s Enter opened the palette", overlay)
			}
		})
	}
}

// The palette is controller-owned: the runtime holds no reply channel for it,
// so nothing waits on its answer — but that is exactly why the runtime's
// idle-time machinery must know it is up. An automatic submission would tear
// the palette down and run a turn behind the user's keystrokes.
func TestAutomaticSubmissionStandsDownBehindThePalette(t *testing.T) {
	r := NewRuntime(RuntimeOptions{
		Commands: []CommandSpec{{Name: "help", Summary: "show help"}},
		Turn:     func(context.Context, string) error { return nil },
	})
	r.baseContext = context.Background()
	r.HandleKey(Key{Kind: KeyEnter})
	if r.controller.ModelPicker() == nil {
		t.Fatal("palette not open")
	}
	accepted := r.SubmitWhenIdle("automatic continuation fixture")
	r.turns.Wait()
	if accepted {
		t.Fatal("automatic submission started a turn behind the idle command palette")
	}
	if r.controller.ModelPicker() == nil {
		t.Fatal("the palette did not survive the refused submission")
	}
}

// A foreign ask arriving while the palette is up must wait its turn rather
// than replace it: the person is mid-choice, and the palette's draft-only rows
// resolve without any channel to answer anyway.
func TestForeignAskCannotReplaceTheCommandPalette(t *testing.T) {
	r := NewRuntime(RuntimeOptions{Commands: []CommandSpec{{Name: "help", Summary: "show help"}}})
	r.HandleKey(Key{Kind: KeyEnter})
	before := r.controller.ModelPicker()
	if before == nil {
		t.Fatal("palette not open")
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, ok := r.AskModel(ctx, []ModelPickEntry{{ID: "foreign", Command: "/mode chat"}}); ok {
		t.Fatal("a foreign ask was accepted over the command palette")
	}
	if !reflect.DeepEqual(before, r.controller.ModelPicker()) {
		t.Fatal("a foreign ask replaced or closed the command palette")
	}
}
