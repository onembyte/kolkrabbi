package local

import (
	"context"
	"errors"
	"testing"
	"time"
)

// asked returns what Starting does, and fails when that waits for the start.
func asked(t *testing.T, h *HostStarter) (addr string, over <-chan struct{}) {
	t.Helper()
	answered := make(chan struct{})
	go func() { addr, over = h.Starting(); close(answered) }()
	select {
	case <-answered:
		return addr, over
	case <-time.After(5 * time.Second):
		t.Fatal("it waits for the start")
		return "", nil
	}
}

// Whoever shows a server that is starting asks while the start is under way, and is not made to
// wait for it. Nobody is told of a start that is over, however it went.
func TestStarting(t *testing.T) {
	t.Parallel()
	refused := errors.New("refused")
	for name, tc := range map[string]struct {
		start  error
		answer bool
		cancel bool
	}{
		"it answers":     {answer: true},
		"it never does":  {},
		"it is refused":  {start: refused},
		"it is given up": {cancel: true},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			var h *HostStarter
			var during <-chan struct{}
			look := func() {
				t.Helper()
				addr, over := asked(t, h)
				if addr != "127.0.0.1:43116" || over == nil {
					t.Fatalf("while it starts: %q, %v", addr, over)
				}
				select {
				case <-over:
					t.Error("it is said to be over")
				default:
				}
				during = over
			}
			h = &HostStarter{
				Binary: "/opt/ollama", ReadyBudget: time.Nanosecond,
				Port: func() (int, error) { return 43116, nil },
				Start: func(context.Context, string, []string, []string) (Process, error) {
					look()
					return &startedProcess{}, tc.start
				},
				Ready: func(context.Context, string) bool {
					look()
					if tc.cancel {
						cancel()
					}
					return tc.answer
				},
			}
			none := func(when string) {
				t.Helper()
				if addr, over := asked(t, h); addr != "" || over != nil {
					t.Errorf("%s: %q, %v", when, addr, over)
				}
			}
			none("before")
			if _, err := h.Ensure(ctx); (err == nil) != tc.answer {
				t.Fatalf("the start: %v", err)
			}
			none("after")
			select {
			case <-during:
			default:
				t.Error("nobody is told that it is over")
			}
		})
	}
}
