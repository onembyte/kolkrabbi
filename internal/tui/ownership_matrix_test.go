package tui

import (
	"context"
	"io"
	"testing"
	"time"
)

// overlayOpener is one way to take the keyboard. open blocks until it is
// answered, refused or cancelled, and reports whether it was answered; showing
// says whether it has the keyboard now.
type overlayOpener struct {
	name    string
	open    func(ctx context.Context, r *Runtime) bool
	showing func(r *Runtime) bool
	answer  Key
}

func overlayOpeners() []overlayOpener {
	return []overlayOpener{
		{"question", func(ctx context.Context, r *Runtime) bool {
			_, ok := r.Ask(ctx, Question{Prompt: "Which?", Options: []string{"a", "b"}})
			return ok
		}, func(r *Runtime) bool { return r.controller.Question() != nil }, Key{Kind: KeyEnter}},
		{"model picker", func(ctx context.Context, r *Runtime) bool {
			_, ok := r.AskModel(ctx, []ModelPickEntry{{ID: "vendor/model"}})
			return ok
		}, func(r *Runtime) bool { return r.modelPick != nil }, Key{Kind: KeyEnter}},
		{"settings picker", func(ctx context.Context, r *Runtime) bool {
			_, ok := r.AskConfig(ctx, []SettingSpec{{Key: "effort"}})
			return ok
		}, func(r *Runtime) bool { return r.controller.ConfigPicker() != nil }, Key{Kind: KeyEnter}},
		{"approval", func(ctx context.Context, r *Runtime) bool {
			return r.Decide(ctx, Approval{Action: "run"}) == DecisionAllow
		}, func(r *Runtime) bool { return r.controller.Approval() != nil }, Key{Kind: KeyText, Text: "y"}},
		{"hidden input", func(ctx context.Context, r *Runtime) bool {
			_, ok := r.ReadSecret(ctx, "key: ")
			return ok
		}, func(r *Runtime) bool { return r.controller.Secret() != nil }, Key{Kind: KeyEnter}},
	}
}

func showing(r *Runtime, o overlayOpener) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	return o.showing(r)
}

func overlayRuntime() *Runtime {
	return NewRuntime(RuntimeOptions{Output: io.Discard, Status: Status{Mode: "code", Lifecycle: "ready"},
		Commands: []CommandSpec{{Name: "help", Summary: "show help"}}})
}

// The keyboard has one owner. Whatever has it, everything else that wants it is
// refused at once and leaves it alone. The rule was once a list copied into each
// opener, and twice the copies fell out of step.
func TestTheKeyboardHasOneOwner(t *testing.T) {
	openers := overlayOpeners()
	attach := overlayOpener{name: "attached program", open: func(ctx context.Context, r *Runtime) bool {
		return r.RunAttached(ctx, func(io.Reader, io.Writer, int, int) error { <-ctx.Done(); return nil }) == nil
	}, showing: func(r *Runtime) bool { return r.attached != nil }}
	palette := overlayOpener{name: "command menu", open: func(ctx context.Context, r *Runtime) bool {
		r.HandleKey(Key{Kind: KeyEnter})
		return true
	}, showing: func(r *Runtime) bool { return r.controllerHoldsPicker() }}

	for _, owner := range append(openers, attach, palette) {
		for _, other := range append(openers, attach) {
			t.Run(other.name+" while the "+owner.name+" is open", func(t *testing.T) {
				r := overlayRuntime()
				ctx, cancel := context.WithCancel(context.Background())
				defer cancel()
				owned := make(chan bool, 1)
				go func() { owned <- owner.open(ctx, r) }()
				waitFor(t, 2*time.Second, "the "+owner.name, func() bool { return showing(r, owner) })

				second, stop := context.WithCancel(context.Background())
				defer stop()
				refused := make(chan bool, 1)
				go func() { refused <- other.open(second, r) }()
				select {
				case accepted := <-refused:
					if accepted {
						t.Error("it was accepted")
					}
				case <-time.After(300 * time.Millisecond):
					t.Error("it took the keyboard instead of being refused")
				}
				if !showing(r, owner) {
					t.Errorf("the %s was closed by it", owner.name)
				}
				cancel()
				select {
				case <-owned:
				case <-time.After(2 * time.Second):
					t.Errorf("the %s did not end with its turn", owner.name)
				}
			})
		}
	}
}

// Answered, dismissed, or cancelled with its turn, an overlay gives everything
// back: the screen, the status line, the draft, and the keyboard for the next one.
func TestAnOverlayGivesTheKeyboardBack(t *testing.T) {
	for _, overlay := range overlayOpeners() {
		for _, how := range []string{"answered", "dismissed", "cancelled"} {
			t.Run(overlay.name+" "+how, func(t *testing.T) {
				r := overlayRuntime()
				r.HandleKey(Key{Kind: KeyText, Text: "my draft"})
				ctx, cancel := context.WithCancel(context.Background())
				defer cancel()
				done := make(chan bool, 1)
				go func() { done <- overlay.open(ctx, r) }()
				waitFor(t, 2*time.Second, "the overlay", func() bool { return showing(r, overlay) })
				switch how {
				case "answered":
					r.HandleKey(overlay.answer)
				case "dismissed":
					r.HandleKey(Key{Kind: KeyEscape})
				case "cancelled":
					cancel()
				}
				select {
				case ok := <-done:
					if ok != (how == "answered") {
						t.Errorf("it reported an answer: %t", ok)
					}
				case <-time.After(2 * time.Second):
					t.Fatal("it never returned")
				}
				r.mu.Lock()
				free, lifecycle, draft := !r.keyboardTakenLocked(), r.controller.status.Lifecycle, r.controller.editor.Draft()
				r.mu.Unlock()
				// Choosing a setting writes the command for it; nothing else
				// touches what was typed.
				want := "my draft"
				if how == "answered" && overlay.name == "settings picker" {
					want = "/config set effort "
				}
				if !free || lifecycle != "ready" || draft != want {
					t.Errorf("afterwards: keyboard free %t, status %q, draft %q, want %q", free, lifecycle, draft, want)
				}
			})
		}
	}
}

// The turn that opened an overlay may end after its overlay was answered and
// while the next one is up. It must leave that one alone.
func TestACancelledOverlayLeavesTheNextOneOpen(t *testing.T) {
	r := overlayRuntime()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	first := overlayOpeners()[0]
	done := make(chan bool, 1)
	go func() { done <- first.open(ctx, r) }()
	waitFor(t, 2*time.Second, "the first question", func() bool { return showing(r, first) })

	// The lock holds the first worker between its cancellation and its cleanup,
	// which is where the next question arrives.
	next := make(chan questionReply, 1)
	r.mu.Lock()
	cancel()
	r.question = next
	r.controller.RequestQuestion(Question{Prompt: "Next?", Options: []string{"c", "d"}})
	r.mu.Unlock()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("the cancelled worker never returned")
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if open := r.controller.Question(); r.question != next || open == nil || open.Prompt != "Next?" {
		t.Errorf("the next question was closed: %+v", open)
	}
}
