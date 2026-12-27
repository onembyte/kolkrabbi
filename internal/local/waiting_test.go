package local

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"testing"
	"time"

	"github.com/onembyte/kolkrabbi/internal/provider"
)

// waitingRoute is a route whose server waits until the test lets it go, and that says so after grace.
func waitingRoute(t *testing.T, setup bool, grace time.Duration) (*held, *LazyHostBackend) {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/chat/completions" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/event-stream")
		_, _ = io.WriteString(w, "data: {\"choices\":[{\"delta\":{\"content\":\"hello\"}}]}\n\ndata: [DONE]\n\n")
	}))
	t.Cleanup(server.Close)
	at, err := url.Parse(server.URL)
	if err != nil {
		t.Fatal(err)
	}
	port, err := strconv.Atoi(at.Port())
	if err != nil {
		t.Fatal(err)
	}
	h := hold(t, setup)
	h.Port = func() (int, error) { return port, nil }
	backend := NewLazyHostBackend(h.HostStarter)
	backend.grace = grace
	return h, backend
}

// waiter is a message to the route, and what is said while it waits.
type waiter struct {
	said chan provider.ProgressEvent
	over chan error
	text string
}

func ask(ctx context.Context, backend *LazyHostBackend) *waiter {
	a := &waiter{said: make(chan provider.ProgressEvent, 10), over: make(chan error, 1)}
	go func() {
		msg, _, err := backend.StreamChatObserved(ctx, "qwen", nil, nil,
			func(string) { a.said <- provider.ProgressEvent{Kind: provider.ProgressMessage} },
			func(event provider.ProgressEvent) { a.said <- event })
		a.text = msg.Content
		a.over <- err
	}()
	return a
}

func (a *waiter) next(t *testing.T) provider.ProgressEvent {
	t.Helper()
	select {
	case event := <-a.said:
		return event
	case <-time.After(10 * time.Second):
		t.Fatal("nothing was said")
		return provider.ProgressEvent{}
	}
}

// A message that has to wait for Ollama says so, and says when that is over, before the answer.
func TestAMessageSaysThatItWaitsForOllama(t *testing.T) {
	t.Parallel()
	for name, tc := range map[string]struct {
		setup bool
		want  string
	}{
		"one that is starting":     {false, "waiting for Ollama to start"},
		"one that is being set up": {true, "waiting for Ollama"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			h, backend := waitingRoute(t, tc.setup, 20*time.Millisecond)
			defer func() { _ = backend.Close() }()
			a := ask(context.Background(), backend)
			if got := a.next(t); got != (provider.ProgressEvent{Kind: provider.ProgressWaiting, Detail: tc.want}) {
				t.Errorf("said %+v", got)
			}
			// The next message waits behind the first, and is told the same.
			b := ask(context.Background(), backend)
			if got := b.next(t); got.Kind != provider.ProgressWaiting || got.Detail != tc.want {
				t.Errorf("the one behind it: %+v", got)
			}
			close(h.let)
			for _, who := range []*waiter{a, b} {
				if got := who.next(t); got != (provider.ProgressEvent{Kind: provider.ProgressWaiting}) {
					t.Errorf("when it is over: %+v", got)
				}
				if got := who.next(t); got.Kind != provider.ProgressMessage {
					t.Errorf("then: %+v, want the answer", got)
				}
				if err := <-who.over; err != nil || who.text != "hello" || len(who.said) != 0 {
					t.Errorf("answered %q, %v, and %d more were said", who.text, err, len(who.said))
				}
			}
		})
	}
}

// An installed Ollama starts in less than half a second, and one that runs is there. Nobody has to
// be told of that.
func TestAMessageThatHardlyWaitsSaysNothing(t *testing.T) {
	t.Parallel()
	h, backend := waitingRoute(t, false, time.Hour)
	defer func() { _ = backend.Close() }()
	close(h.let)
	for range 2 {
		a := ask(context.Background(), backend)
		if err := <-a.over; err != nil || a.text != "hello" {
			t.Fatalf("answered %q, %v", a.text, err)
		}
		if got := a.next(t); got.Kind != provider.ProgressMessage || len(a.said) != 0 {
			t.Errorf("said %+v and %d more", got, len(a.said))
		}
	}
	if h.starts.Load() != 1 {
		t.Errorf("started %d", h.starts.Load())
	}
	if NewLazyHostBackend(h.HostStarter).grace != waitGrace || waitGrace < 500*time.Millisecond || waitGrace > 2*time.Second {
		t.Errorf("said after %v", NewLazyHostBackend(h.HostStarter).grace)
	}
}

// A message that is interrupted, or whose Ollama does not come, does not say that the wait is over
// and the model has it.
func TestAWaitThatEndsWithoutOllama(t *testing.T) {
	t.Parallel()
	for name, tc := range map[string]struct {
		end  func(h *held, cancel func())
		want func(error) bool
	}{
		"interrupted":     {func(_ *held, cancel func()) { cancel() }, func(err error) bool { return errors.Is(err, context.Canceled) }},
		"kolk is leaving": {func(h *held, _ func()) { _ = h.Close() }, func(err error) bool { return err != nil }},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			h, backend := waitingRoute(t, false, time.Millisecond)
			defer func() { _ = backend.Close() }()
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			a := ask(ctx, backend)
			a.next(t)
			tc.end(h, cancel)
			select {
			case err := <-a.over:
				if !tc.want(err) || len(a.said) != 0 {
					t.Errorf("ended with %v, and %d more were said", err, len(a.said))
				}
			case <-time.After(5 * time.Second):
				t.Fatal("it still waits")
			}
		})
	}
}

// Whoever does not listen has the answer all the same.
func TestAMessageThatNobodyWatches(t *testing.T) {
	t.Parallel()
	h, backend := waitingRoute(t, false, 0)
	defer func() { _ = backend.Close() }()
	close(h.let)
	msg, _, err := backend.StreamChatObserved(context.Background(), "qwen", nil, nil, nil, nil)
	if err != nil || msg.Content != "hello" {
		t.Errorf("answered %q, %v", msg.Content, err)
	}
}
