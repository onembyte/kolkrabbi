package cli

import (
	"bytes"
	"context"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/onembyte/kolkrabbi/internal/engine"
	"github.com/onembyte/kolkrabbi/internal/local"
	"github.com/onembyte/kolkrabbi/internal/session"
)

// The serve panel's session wiring: the automatic `ollama serve` behind a
// host-model TUI session, its log streamed to the right-side panel, and the
// `/localia serve` toggle. Everything here runs against fakes: no test may
// start a real server on this machine.

type recordingServePanel struct {
	mu       sync.Mutex
	opened   []bool
	toggles  int
	headers  []string
	tails    [][]string
	written  bytes.Buffer
	discover atomic.Int32
	ports    atomic.Int32
}

func (r *recordingServePanel) ShowServePanel(open bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.opened = append(r.opened, open)
}

func (r *recordingServePanel) ToggleServePanel() bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.toggles++
	return r.toggles%2 == 1
}

func (r *recordingServePanel) SetServeOutput(header string, lines []string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.headers = append(r.headers, header)
	r.tails = append(r.tails, lines)
}

func (r *recordingServePanel) Write(p []byte) (int, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.written.Write(p)
}

func (r *recordingServePanel) shows() []bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	return append([]bool(nil), r.opened...)
}

func (r *recordingServePanel) lastUpdate() (string, []string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if len(r.headers) == 0 {
		return "", nil
	}
	return r.headers[len(r.headers)-1], r.tails[len(r.tails)-1]
}

// panelHostStarter is a starter that adopts an already-running server: its
// discovery is what the panel's state header reads, and Ensure never starts
// a real process.
func panelHostStarter(host local.Host) (*local.HostStarter, *recordingServePanel) {
	screen := &recordingServePanel{}
	starter := &local.HostStarter{Discover: func(context.Context) local.Host {
		screen.discover.Add(1)
		return host
	}}
	return starter, screen
}

func hostSession(t *testing.T) *engine.Agent {
	t.Helper()
	return engine.New(engine.Options{Model: "ollama/qwen2.5-coder:7b", Sess: session.New(t.TempDir(), "ollama/qwen2.5-coder:7b")})
}

func waitUntil(t *testing.T, what string, probe func() bool) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for !probe() {
		if time.Now().After(deadline) {
			t.Fatalf("timed out waiting for %s", what)
		}
		time.Sleep(5 * time.Millisecond)
	}
}

func TestServePanelFeedStreamsServerOutputWithItsStateHeader(t *testing.T) {
	t.Parallel()
	starter, screen := panelHostStarter(local.Host{State: local.HostRunning, Addr: "127.0.0.1:43111", Managed: true})
	log := local.NewServeLog(10)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go servePanelFeed(ctx, screen, log, starter)
	if _, err := log.Write([]byte("serving on 127.0.0.1:43111\n")); err != nil {
		t.Fatal(err)
	}
	waitUntil(t, "the panel update", func() bool {
		header, tail := screen.lastUpdate()
		return strings.Contains(header, "running on 127.0.0.1:43111") &&
			len(tail) == 1 && tail[0] == "serving on 127.0.0.1:43111"
	})
}

func TestStartServePanelStartsTheServerForAHostModelSessionAndOpensThePanel(t *testing.T) {
	a, _, _ := newTestApp(t, "")
	a.localRuntime = &local.HostStarter{
		Binary:  "/opt/ollama",
		Environ: []string{"HOME=/tmp"},
		Start: func(context.Context, string, []string, []string) (local.Process, error) {
			return fakeServeProcess{}, nil
		},
		Ready:       func(context.Context, string) bool { return true },
		Port:        func() (int, error) { return 43114, nil },
		ReadyBudget: time.Second,
		Discover:    func(context.Context) local.Host { return local.Host{State: local.HostInstalled, Binary: "/opt/ollama"} },
	}
	screen := &recordingServePanel{}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	a.startServePanel(ctx, screen, hostSession(t))
	if a.localRuntime.ServeOutput == nil {
		t.Fatal("the starter never received the panel's log")
	}
	waitUntil(t, "the panel to open on the session's own server", func() bool {
		for _, open := range screen.shows() {
			if open {
				return true
			}
		}
		return false
	})
	cancel()
}

func TestStartServePanelLeavesARemoteSessionAndAUserServerAlone(t *testing.T) {
	// The eager start is decided synchronously from the session's model, so a
	// remote session launches no starter goroutine at all: no port is ever
	// asked for.
	if servePanelEagerStart(engine.New(engine.Options{Model: "mock/model"})) {
		t.Fatal("a remote session was chosen for an eager local server")
	}
	if servePanelEagerStart(nil) {
		t.Fatal("a session without an agent was chosen for an eager local server")
	}
	if !servePanelEagerStart(hostSession(t)) {
		t.Fatal("a host-model session was not chosen for an eager local server")
	}
	remote, _, _ := newTestApp(t, "")
	remoteStarter, remoteScreen := panelHostStarter(local.Host{State: local.HostInstalled, Binary: "/opt/ollama"})
	remoteStarter.Port = func() (int, error) {
		remoteScreen.ports.Add(1)
		return 43113, nil
	}
	remote.localRuntime = remoteStarter
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	remote.startServePanel(ctx, remoteScreen, engine.New(engine.Options{Model: "mock/model"}))
	if remoteScreen.ports.Load() != 0 {
		t.Fatal("a remote session started a local server")
	}
	for _, open := range remoteScreen.shows() {
		if open {
			t.Fatal("the panel opened for a remote session")
		}
	}

	// A user's own running server is adopted — used, never opened as if its
	// output were kolk's to show. The eager start's completion is the state
	// update it publishes after its open-or-not decision.
	own, _, _ := newTestApp(t, "")
	ownStarter, ownScreen := panelHostStarter(local.Host{State: local.HostRunning, Addr: "127.0.0.1:11434"})
	own.localRuntime = ownStarter
	own.startServePanel(ctx, ownScreen, hostSession(t))
	waitUntil(t, "the eager start's state update", func() bool {
		header, _ := ownScreen.lastUpdate()
		return strings.Contains(header, "running on 127.0.0.1:11434")
	})
	for _, open := range ownScreen.shows() {
		if open {
			t.Fatal("the panel opened for a user's own server")
		}
	}
}

func TestTuiServePanelCommandTogglesAndStartsOnOpen(t *testing.T) {
	a, _, _ := newTestApp(t, "")
	starter, _ := panelHostStarter(local.Host{State: local.HostRunning, Addr: "127.0.0.1:11434"})
	adopted := &recordingServePanel{}
	starter.Discover = func(context.Context) local.Host {
		adopted.discover.Add(1)
		return local.Host{State: local.HostRunning, Addr: "127.0.0.1:11434"}
	}
	a.localRuntime = starter
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	for _, prompt := range []string{"/model", "  /localia serve extra  ", "/localia"} {
		if tuiServePanelCommand(ctx, adopted, a, prompt) {
			t.Fatalf("%q was consumed as a serve panel toggle", prompt)
		}
	}
	if !tuiServePanelCommand(ctx, adopted, a, "/localia serve") {
		t.Fatal("the toggle did not consume /localia serve")
	}
	if adopted.toggles != 1 {
		t.Fatalf("toggles = %d", adopted.toggles)
	}
	waitUntil(t, "the server to be ensured", func() bool { return adopted.discover.Load() >= 1 })
	if !tuiServePanelCommand(ctx, adopted, a, "/localia serve") {
		t.Fatal("the second toggle did not consume /localia serve")
	}
	if adopted.toggles != 2 {
		t.Fatalf("toggles = %d after closing", adopted.toggles)
	}
}

func TestLocaliaServePrintsTheServerState(t *testing.T) {
	t.Parallel()
	a, out, _ := newTestApp(t, "")
	starter, _ := panelHostStarter(local.Host{State: local.HostRunning, Addr: "127.0.0.1:11434"})
	a.localRuntime = starter
	if err := a.runLocalia(context.Background(), []string{"serve"}); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "running on 127.0.0.1:11434") {
		t.Fatalf("state output = %q", out.String())
	}
	if err := a.runLocalia(context.Background(), []string{"serve", "now"}); err == nil {
		t.Fatal("extra arguments were accepted")
	}
}

type fakeServeProcess struct{}

func (fakeServeProcess) Close() error { return nil }
func (fakeServeProcess) Pid() int     { return 4242 }
