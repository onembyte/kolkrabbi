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
	ToggleServePanel() (open, room bool)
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
	a.localRuntime.ServeOutput, a.serveLog = log, log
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
		showServer(ctx, screen, log, a.localRuntime)
	}()
}

// servePanelFeed streams the server's log to the panel until the session
// ends, refreshing the state header on every change. What a server says while it
// is starting is shown as it comes, and its state again once that is over.
func servePanelFeed(ctx context.Context, screen servePanelScreen, log *local.ServeLog, starter *local.HostStarter) {
	var addr string
	var over <-chan struct{}
	for {
		select {
		case <-ctx.Done():
			return
		case <-log.Changed():
		case <-over:
		}
		if addr, over = starter.Starting(); over != nil {
			screen.SetServeOutput("starting on "+addr, log.Snapshot())
			continue
		}
		showServer(ctx, screen, log, starter)
	}
}

// showServer puts the server's state and its last lines in the panel, and
// returns both. A server that is starting holds its state until it answers, so
// this waits for it: never call it where a person waits for the answer.
func showServer(ctx context.Context, screen servePanelScreen, log *local.ServeLog, starter *local.HostStarter) (header string, lines []string) {
	host := starter.Host(ctx)
	if log != nil {
		lines = log.Snapshot()
	}
	shown := lines
	// Only a server that this session started writes to the panel.
	if ours := host.Managed && !host.KeptRunning && !starter.Persistent; host.State == local.HostRunning && !ours {
		shown = []string{"what it prints does not come here"}
	}
	header = serverState(host)
	screen.SetServeOutput(header, shown)
	return header, lines
}

// servePanelHeader is the panel's one state line, read from the starter the
// same way /localia reads it. Nothing here starts or stops anything.
func servePanelHeader(ctx context.Context, starter *local.HostStarter) string {
	return serverState(starter.Host(ctx))
}

func serverState(host local.Host) string {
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
	open, room := screen.ToggleServePanel()
	switch {
	case !open:
		fmt.Fprint(screen, "serve panel closed\n")
		return true
	case room:
		fmt.Fprint(screen, "serve panel open — the session's ollama serve, live on the right; /localia serve closes it\n")
	default:
		fmt.Fprintf(screen, "the serve panel needs a terminal of %d columns and %d rows, and shows once there is room\n", tui.ServePanelMinWidth, tui.ServePanelMinHeight)
	}
	go a.openServePanel(ctx, screen, room)
	return true
}

// openServePanel starts the server for a panel that was opened, if one is
// installed, and says how that went. It installs none: a panel is not a yes to
// a download, and /localia setup is for that.
func (a *app) openServePanel(ctx context.Context, screen servePanelScreen, room bool) {
	_, err := a.localRuntime.EnsureInstalled(ctx)
	if ctx.Err() != nil {
		return
	}
	header, lines := showServer(ctx, screen, a.serveLog, a.localRuntime)
	switch {
	case err != nil && len(lines) == 0:
		screen.ShowServePanel(false)
		fmt.Fprintf(screen, "serve panel closed: %v\n", err)
	case err != nil:
		fmt.Fprintf(screen, "ollama serve: %v\n", err)
	case !room:
		fmt.Fprintf(screen, "ollama serve: %s\n", header)
	}
}

// serveStateLine is `/localia serve` away from the interactive screen: no
// panel to open, so it says where the server stands and how to get the panel.
func (a *app) serveStateLine(ctx context.Context) error {
	if a.localRuntime == nil {
		fmt.Fprintln(a.stdout, "no local runtime in this session")
		return nil
	}
	header := servePanelHeader(ctx, a.localRuntime)
	if err := ctx.Err(); err != nil {
		return err
	}
	fmt.Fprintf(a.stdout, "ollama serve: %s\n", header)
	fmt.Fprintln(a.stdout, "in the interactive screen, /localia serve opens the live side panel")
	return nil
}
