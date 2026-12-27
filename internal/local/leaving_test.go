package local

import (
	"context"
	"errors"
	"io"
	"os"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// held is a starter that waits for its server, or for its setup, until the test lets it go or
// its context is over.
type held struct {
	*HostStarter
	process *startedProcess
	begun   chan struct{}
	let     chan struct{}
	starts  atomic.Int32
}

func hold(t *testing.T, setup bool) *held {
	t.Helper()
	h := &held{process: &startedProcess{pid: 4242}, begun: make(chan struct{}), let: make(chan struct{})}
	begun := sync.OnceFunc(func() { close(h.begun) })
	wait := func(ctx context.Context) error {
		begun()
		select {
		case <-h.let:
			return nil
		case <-ctx.Done():
			return ctx.Err()
		}
	}
	h.HostStarter = &HostStarter{
		Binary: "/opt/ollama", ReadyBudget: time.Hour,
		Port: func() (int, error) { return 43117, nil },
		Start: func(context.Context, string, []string, []string) (Process, error) {
			h.starts.Add(1)
			return h.process, nil
		},
		Ready: func(ctx context.Context, _ string) bool { return setup || wait(ctx) == nil },
	}
	if setup {
		h.Binary = ""
		h.Provision = func(ctx context.Context, _ io.Writer) (Host, error) {
			return Host{State: HostInstalled, Binary: "/opt/ollama"}, wait(ctx)
		}
	}
	return h
}

// privateDir is a folder that only its owner can enter, which is what a kept server's record needs.
func privateDir(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.Chmod(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	return dir
}

// noticed is a context that tells when somebody is about to wait for its end.
type noticed struct {
	context.Context
	waited func()
}

func (n noticed) Done() <-chan struct{} { n.waited(); return n.Context.Done() }

// soonOver fails when what does not end by itself.
func soonOver(t *testing.T, what string, do func()) {
	t.Helper()
	over := make(chan struct{})
	go func() { defer close(over); do() }()
	select {
	case <-over:
	case <-time.After(5 * time.Second):
		t.Fatalf("%s waits for the start", what)
	}
}

// Who leaves kolk does not wait for an Ollama that is starting, or for one that is being set up:
// nobody is going to use it. What was started is ended, and nobody starts another.
func TestClosingEndsAStart(t *testing.T) {
	t.Parallel()
	for name, tc := range map[string]struct {
		setup, persistent bool
		starts            int32
	}{
		"a start":                        {starts: 1},
		"a start of one that would stay": {persistent: true, starts: 1},
		"a setup":                        {setup: true},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			h := hold(t, tc.setup)
			if tc.persistent {
				h.Persistent, h.StateDir, h.Project = true, privateDir(t), "/project"
				h.DetachedStart = h.Start
			}
			first, second := make(chan error, 1), make(chan error, 1)
			go func() { _, err := h.Ensure(context.Background()); first <- err }()
			<-h.begun
			// Somebody waits behind it, before Close does, and must not have the next turn.
			waits := make(chan struct{})
			queued := noticed{context.Background(), sync.OnceFunc(func() { close(waits) })}
			go func() { _, err := h.Ensure(queued); second <- err }()
			select {
			case <-waits:
			case <-time.After(5 * time.Second):
				t.Error("the one behind it does not look at its context")
			}
			time.Sleep(20 * time.Millisecond)
			soonOver(t, "closing", func() {
				if err := h.Close(); err != nil {
					t.Errorf("closed: %v", err)
				}
			})
			soonOver(t, "the start", func() {
				if err := <-first; !errors.Is(err, context.Canceled) {
					t.Errorf("the start: %v", err)
				}
				if err := <-second; err == nil || !strings.Contains(err.Error(), "already stopped") {
					t.Errorf("the one behind it: %v", err)
				}
			})
			if _, err := h.Ensure(context.Background()); err == nil || !strings.Contains(err.Error(), "already stopped") {
				t.Errorf("a start after that: %v", err)
			}
			if got := h.starts.Load(); got != tc.starts || h.process.closed.Load() != (tc.starts > 0) {
				t.Errorf("%d started, ended: %v", got, h.process.closed.Load())
			}
			if host := h.Host(context.Background()); host.State == HostRunning {
				t.Errorf("it is said to run: %+v", host)
			}
			if err := h.Close(); err != nil {
				t.Errorf("closed twice: %v", err)
			}
		})
	}
}

// A turn that is interrupted while somebody else's start is under way is over, and so is every
// other question. The start goes on.
func TestWhoWaitsForAStartCanStop(t *testing.T) {
	t.Parallel()
	for _, setup := range []bool{false, true} {
		h := hold(t, setup)
		backend := NewLazyHostBackend(h.HostStarter)
		h.StateDir, h.Project = privateDir(t), "/project"
		first := make(chan error, 1)
		go func() { _, err := h.Ensure(context.Background()); first <- err }()
		<-h.begun
		// The warming of a model waits for the route, and a turn waits behind it.
		warm, cool := context.WithCancel(context.Background())
		warmed := make(chan struct{})
		go func() { defer close(warmed); backend.Warm(warm, "qwen") }()
		for name, ask := range map[string]func(context.Context) error{
			"a start":   func(ctx context.Context) error { _, err := h.Ensure(ctx); return err },
			"a sign-in": func(ctx context.Context) error { _, err := h.EnsureInstalled(ctx); return err },
			"a turn": func(ctx context.Context) error {
				_, _, err := backend.StreamChat(ctx, "qwen", nil, nil, nil)
				return err
			},
			"a stop":      h.StopKept,
			"its state":   func(ctx context.Context) error { h.Host(ctx); return ctx.Err() },
			"what stayed": func(ctx context.Context) error { h.RecordedRuntime(ctx); return ctx.Err() },
		} {
			ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
			soonOver(t, name, func() {
				if err := ask(ctx); !errors.Is(err, context.DeadlineExceeded) {
					t.Errorf("%s: %v", name, err)
				}
			})
			cancel()
		}
		cool()
		soonOver(t, "warming", func() { <-warmed })
		close(h.let)
		if err := <-first; err != nil || h.starts.Load() != 1 {
			t.Errorf("setup %v: the start itself: %v, %d started", setup, err, h.starts.Load())
		}
		if err := h.Close(); err != nil || !h.process.closed.Load() {
			t.Errorf("closed: %v, ended: %v", err, h.process.closed.Load())
		}
	}
}

// The screen goes away while a server is starting. Its notices move on at once, and what is said
// afterwards is said there.
func TestNoticesMoveDuringAStart(t *testing.T) {
	t.Parallel()
	h := hold(t, false)
	before, after := &strings.Builder{}, &strings.Builder{}
	h.Out = before
	first := make(chan error, 1)
	go func() { _, err := h.Ensure(context.Background()); first <- err }()
	<-h.begun
	soonOver(t, "its output", func() { h.SetOutput(after) })
	close(h.let)
	if err := <-first; err != nil {
		t.Fatal(err)
	}
	if before.Len() != 0 || !strings.Contains(after.String(), "started ollama serve (pid 4242)") {
		t.Errorf("before %q, after %q", before.String(), after.String())
	}
	_ = h.Close()
}

// Nobody has to wait for a server that runs, so its state is there for a caller whose time is up.
func TestTheStateIsThereWhenNobodyWaits(t *testing.T) {
	t.Parallel()
	h := hold(t, false)
	close(h.let)
	if _, err := h.Ensure(context.Background()); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	for range 50 {
		if host := h.Host(ctx); host.State != HostRunning {
			t.Fatalf("%+v", host)
		}
	}
	_ = h.Close()
}

// What is drawn again and again cannot wait for a start. It has what was last known, and what is
// true again once nobody has to be waited for.
func TestAGlanceDoesNotWait(t *testing.T) {
	t.Parallel()
	h := hold(t, false)
	glance := func(when string, want Host) {
		t.Helper()
		var got Host
		soonOver(t, "a glance", func() { got = h.Glance(context.Background()) })
		if got != want {
			t.Errorf("%s: %+v, want %+v", when, got, want)
		}
	}
	ended := make(chan error, 1)
	start := func() {
		go func() { _, err := h.Ensure(context.Background()); ended <- err }()
		<-h.begun
	}
	start()
	glance("before anybody has asked", Host{})
	close(h.let)
	if err := <-ended; err != nil {
		t.Fatal(err)
	}
	running := Host{State: HostRunning, Addr: "127.0.0.1:43117", Binary: "/opt/ollama", Managed: true}
	glance("when it runs", running)
	h.mu.Lock()
	glance("while somebody has the lock", running)
	h.mu.Unlock()
	if err := h.Close(); err != nil {
		t.Fatal(err)
	}
	glance("after it was closed", Host{})
}
