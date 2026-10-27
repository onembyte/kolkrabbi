package cli

import (
	"context"
	"fmt"
	"strings"

	"github.com/onembyte/kolkrabbi/internal/engine"
	"github.com/onembyte/kolkrabbi/internal/local"
	"github.com/onembyte/kolkrabbi/internal/tui"
)

// The serve panel's session wiring (owner leaf, 2026-10-27). A TUI session
// whose model runs through the local server gets its `ollama serve` started
// automatically — at session open, not at the first turn's convenience — and
// the server's own output streams into the right-side panel, the way a
// browser's inspect pane shows what the page is doing while the page stays
// live.

// servePanelScreen is the panel surface a TUI session exposes. *tui.Runtime
// satisfies it; tests hand in a recording fake.
type servePanelScreen interface {
	ShowServePanel(open bool)
	ToggleServePanel() bool
	SetServeOutput(header string, lines []string)
	Write(p []byte) (int, error)
}

// The interactive screen must satisfy the seam the wiring is written against.
var _ servePanelScreen = (*tui.Runtime)(nil)

// servePanelEagerStart reports whether this session's model runs through the
// local server, so the server should be up before the first turn needs it. A
// Cloud selector counts too: the local server is the client that reaches
// Ollama Cloud, so the session still cannot work without it.
func servePanelEagerStart(ag *engine.Agent) bool {
	if ag == nil {
		return false
	}
	return strings.HasPrefix(ag.Model, local.HostPrefix)
}

// startServePanel wires the session's server to the panel: the starter's
// output is captured, a feed goroutine streams it to the screen, and a
// host-model session starts its server now. Nothing here blocks the session
// on the server: the starter's own readiness budget decides, off the turn
// path.
func (a *app) startServePanel(ctx context.Context, screen servePanelScreen, ag *engine.Agent) {
	if a.localRuntime == nil {
		return
	}
	log := local.NewServeLog(0)
	a.localRuntime.ServeOutput = log
	go servePanelFeed(ctx, screen, log, a.localRuntime)
	if !servePanelEagerStart(ag) {
		return
	}
	go func() {
		if _, err := a.localRuntime.Ensure(ctx); err != nil {
			return
		}
		host := a.localRuntime.Host(ctx)
		// The panel opens for a server this session started, whose output it
		// is showing. An adopted user server is left alone — its terminal
		// belongs to its owner — and stays a `/localia serve` away.
		if host.Managed && !host.KeptRunning && !a.localRuntime.Persistent {
			screen.ShowServePanel(true)
		}
		screen.SetServeOutput(servePanelHeader(ctx, a.localRuntime), log.Snapshot())
	}()
}

// servePanelFeed streams the server's log to the panel until the session
// ends, refreshing the state header on every change.
func servePanelFeed(ctx context.Context, screen servePanelScreen, log *local.ServeLog, starter *local.HostStarter) {
	for {
		select {
		case <-ctx.Done():
			return
		case <-log.Changed():
			screen.SetServeOutput(servePanelHeader(ctx, starter), log.Snapshot())
		}
	}
}

// servePanelHeader is the panel's one state line, read from the starter the
// same way /localia reads it. Nothing here starts or stops anything.
func servePanelHeader(ctx context.Context, starter *local.HostStarter) string {
	host := starter.Host(ctx)
	switch host.State {
	case local.HostRunning:
		if host.Managed {
			return "running on " + host.Addr
		}
		return "running on " + host.Addr + " · user's server, adopted"
	case local.HostInstalled:
		return "installed, not running"
	default:
		return "not installed"
	}
}

// tuiServePanelCommand consumes a bare `/localia serve` on the interactive
// screen: it toggles the side panel and, on open, starts the session's server
// if it is not up. The plain REPL keeps the /localia dispatch, which prints
// the same state as text.
func tuiServePanelCommand(ctx context.Context, screen servePanelScreen, a *app, prompt string) bool {
	if strings.TrimSpace(prompt) != "/localia serve" {
		return false
	}
	if a.localRuntime == nil {
		return false
	}
	if screen.ToggleServePanel() {
		fmt.Fprint(screen, "serve panel open — the session's ollama serve, live on the right; /localia serve closes it\n")
		go func() { _, _ = a.localRuntime.Ensure(ctx) }()
	} else {
		fmt.Fprint(screen, "serve panel closed\n")
	}
	return true
}

// serveStateLine is `/localia serve` away from the interactive screen: no
// panel to open, so it says where the server stands and how to get the panel.
func (a *app) serveStateLine(ctx context.Context) error {
	if a.localRuntime == nil {
		fmt.Fprintln(a.stdout, "no local runtime in this session")
		return nil
	}
	fmt.Fprintf(a.stdout, "ollama serve: %s\n", servePanelHeader(ctx, a.localRuntime))
	fmt.Fprintln(a.stdout, "in the interactive screen, /localia serve opens the live side panel")
	return nil
}
