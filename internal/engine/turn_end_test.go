package engine

import (
	"bytes"
	"context"
	"errors"
	"io"
	"slices"
	"sync"
	"testing"

	"github.com/onembyte/kolkrabbi/internal/enginetest"
	"github.com/onembyte/kolkrabbi/internal/provider"
)

// What changes after a turn has ended is the person's, and /undo leaves it. That
// holds only when every turn says where it ends, however it ends, and says it
// before the person is asked something or can go back to work.

// turnLog is what happened, in order, around one agent's turns.
type turnLog struct {
	mu   sync.Mutex
	seen []string
}

func (l *turnLog) add(what string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.seen = append(l.seen, what)
}

func (l *turnLog) take() []string {
	l.mu.Lock()
	defer l.mu.Unlock()
	seen := l.seen
	l.seen = nil
	return seen
}

type loggedCheckpointer struct {
	enginetest.FakeCheckpointer
	log *turnLog
}

func (c *loggedCheckpointer) BeginTurn(context.Context)  { c.log.add("begin") }
func (c *loggedCheckpointer) ResumeTurn(context.Context) { c.log.add("resume") }
func (c *loggedCheckpointer) EndTurn(ctx context.Context) {
	what := "end"
	if ctx.Err() != nil {
		what = "end, too late to look"
	}
	if _, bounded := ctx.Deadline(); !bounded {
		what = "end, however long it takes"
	}
	c.log.add(what)
}

// loggedBackend answers each request with the next of its steps.
type loggedBackend struct {
	log   *turnLog
	steps []func() error
}

func (b *loggedBackend) StreamChat(context.Context, string, []provider.Message, []provider.Tool, func(string)) (provider.Message, provider.Meta, error) {
	b.log.add("model")
	var step func() error
	if len(b.steps) > 0 {
		step, b.steps = b.steps[0], b.steps[1:]
	}
	if step != nil {
		if err := step(); err != nil {
			return provider.Message{}, provider.Meta{}, err
		}
	}
	return provider.Message{Role: "assistant", Content: "done"}, provider.Meta{Model: "m", Billing: provider.BillingSubscription}, nil
}

func TestATurnSaysWhereItEnds(t *testing.T) {
	t.Parallel()
	for name, tc := range map[string]struct {
		step func(cancel func()) error
		mode string
	}{
		"answered":              {mode: ModeCode},
		"answered by an agent":  {mode: ModeAgent},
		"answered in a chat":    {mode: ModeChat},
		"failed":                {mode: ModeCode, step: func(func()) error { return errors.New("the vendor went away") }},
		"cancelled by a person": {mode: ModeCode, step: func(cancel func()) error { cancel(); return context.Canceled }},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			log := &turnLog{}
			backend := &loggedBackend{log: log}
			if tc.step != nil {
				backend.steps = []func() error{func() error { return tc.step(cancel) }}
			}
			a := New(Options{Mode: tc.mode, Model: "m", PinnedModel: true, Permission: PermissionFullAuto, Out: io.Discard,
				Sess: enginetest.NewFakeSession("s_test", "m"), Ckpt: &loggedCheckpointer{log: log}})
			a.SetSessionBackend(backend)
			err := a.RunTurn(ctx, "go")
			if (err != nil) != (tc.step != nil) {
				t.Fatalf("RunTurn: %v", err)
			}
			seen := log.take()
			if len(seen) < 3 || seen[0] != "begin" || !slices.Contains(seen, "model") || !slices.Contains(seen, "end") ||
				slices.Contains(seen, "resume") || slices.Contains(seen, "end, too late to look") || slices.Contains(seen, "end, however long it takes") {
				t.Fatalf("seen %q, want a beginning, the model and an end that can still look at the files", seen)
			}
			if last := slices.Index(seen, "end"); slices.Contains(seen[last:], "model") {
				t.Errorf("seen %q: the turn went on after its end", seen)
			}
		})
	}
}

// Naming a session is a request to a model, made when the answer is on the screen
// and the person is reading it, or working on.
func TestATurnEndsBeforeTheSessionIsNamed(t *testing.T) {
	t.Parallel()
	log := &turnLog{}
	backend := &loggedBackend{log: log}
	a := New(Options{Mode: ModeChat, Model: "m", PinnedModel: true, Permission: PermissionFullAuto, Out: io.Discard,
		Sess: enginetest.NewFakeSession("s_test", "m"), Ckpt: &loggedCheckpointer{log: log}})
	a.SetSessionBackend(backend)
	for range turnsBeforeTitling {
		log.take()
		if err := a.RunTurn(context.Background(), "go"); err != nil {
			t.Fatal(err)
		}
	}
	seen := log.take()
	if len(seen) < 4 || !slices.Equal(seen[:4], []string{"begin", "model", "end", "model"}) {
		t.Errorf("seen %q, want the end before the request for a name", seen)
	}
}

// A question about which model to go on with can stay open for an hour, and what
// comes after it is the same turn.
func TestATurnEndsBeforeItAsksWhereToGoOn(t *testing.T) {
	t.Parallel()
	log := &turnLog{}
	var out bytes.Buffer
	next := &answeringBackend{}
	a := limitedAgent(t, &out, "on", "ask", loggedChooser{log, "gemini-2.5-pro (API key, metered)"}, next)
	a.Ckpt = &loggedCheckpointer{log: log}
	if err := a.RunTurn(context.Background(), "finish"); err != nil {
		t.Fatal(err)
	}
	seen := log.take()
	if len(seen) < 5 || !slices.Equal(seen[:5], []string{"begin", "end", "asked", "resume", "end"}) {
		t.Errorf("seen %q, want the turn to stop for the question and go on after it", seen)
	}
	if len(next.prompts) != 1 {
		t.Errorf("the next model was asked %d times", len(next.prompts))
	}
}

type loggedChooser struct {
	log    *turnLog
	answer string
}

func (c loggedChooser) Choose(context.Context, Choice) (string, bool) {
	c.log.add("asked")
	return c.answer, true
}

// A turn that waited for a limit goes on as the turn it was: what it takes back
// begins where it first began.
func TestAPausedTurnGoesOnAsTheSameTurn(t *testing.T) {
	t.Parallel()
	log := &turnLog{}
	var out bytes.Buffer
	a := limitedAgent(t, &out, "off", "auto", nil, &answeringBackend{})
	store := &loggedCheckpointer{log: log}
	a.Ckpt = store
	var paused *PausedError
	if err := a.RunTurn(context.Background(), "finish"); !errors.As(err, &paused) {
		t.Fatalf("RunTurn: %v, want a pause", err)
	}
	if seen := log.take(); len(seen) < 2 || seen[0] != "begin" || seen[1] != "end" {
		t.Errorf("up to the pause: %q", seen)
	}
	pending, ok := a.Resume()
	if !ok {
		t.Fatal("nothing to resume")
	}
	a.SetSessionBackend(&loggedBackend{log: log})
	if err := a.RunTurn(context.Background(), pending); err != nil {
		t.Fatal(err)
	}
	if seen := log.take(); len(seen) < 3 || !slices.Equal(seen[:3], []string{"resume", "model", "end"}) {
		t.Errorf("after the pause: %q", seen)
	}
	// What ran before the pause can have been in another process, so only the first part
	// is known to have hidden nothing.
	if len(store.Seen) != 1 {
		t.Errorf("the store is told %d times that the turn hides nothing", len(store.Seen))
	}
}
