//go:build darwin || linux

package cli

import (
	"context"
	"errors"
	"fmt"
	"io"
	"strings"
	"sync"
	"testing"

	"github.com/onembyte/kolkrabbi/internal/provider"
	"github.com/onembyte/kolkrabbi/internal/shell"
	"github.com/onembyte/kolkrabbi/internal/term"
	"github.com/onembyte/kolkrabbi/internal/tui"
)

// The whole point, end to end: a provider login runs inside the session, on a
// terminal of its own, and the session comes back.
//
// This is the exact pair tuiRepl wires into a.loginInSession. It runs a
// harmless child rather than a real vendor CLI — nothing here touches a
// credential — but it exercises the seam that made the login possible at all.
func TestALoginRunsInsideTheSessionOnItsOwnTerminal(t *testing.T) {
	t.Parallel()
	input, keys := io.Pipe()
	defer keys.Close()
	// The session is still running when its screen is read below.
	var screen lockedScreen
	runtime := tui.NewRuntime(tui.RuntimeOptions{Input: input, Output: &screen,
		Status: tui.Status{Mode: "code", Lifecycle: "ready"}})

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go func() { _ = runtime.Run(ctx) }()

	inSession := func(ctx context.Context, executable string, args []string) error {
		return runtime.RunAttached(ctx, func(in io.Reader, out io.Writer, width, height int) error {
			return shell.RunInSession(ctx, executable, args, in, out, width, height)
		})
	}
	if err := inSession(ctx, "sh", []string{"-c", "tty; stty size"}); err != nil {
		t.Fatalf("the in-session login failed: %v", err)
	}

	got := screen.String()
	// A vendor CLI like `claude auth login` is a full-screen UI that refuses to
	// run without a terminal. If this is not true, the login cannot work.
	//
	// Asserted by what `tty` says rather than by the device's name: a pty slave
	// is /dev/ttysNNN on darwin and /dev/pts/N on linux, and an earlier version
	// of this test looked for "/dev/tty" — which passed on the machine it was
	// written on and failed on CI for a reason that had nothing to do with the
	// code.
	if strings.Contains(got, "not a tty") || !strings.Contains(got, "/dev/") {
		t.Errorf("the child was not given a terminal:\n%s", got)
	}
	// And the session has to still be there afterwards.
	if !strings.Contains(got, "kolkrabbi") {
		t.Errorf("the session did not come back after the login:\n%s", got)
	}
}

// lockedScreen is a terminal that can be read while a session paints on it.
type lockedScreen struct {
	mu   sync.Mutex
	text strings.Builder
}

func (s *lockedScreen) Write(p []byte) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.text.Write(p)
}

func (s *lockedScreen) String() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.text.String()
}

// kolk asks for a terminal of its own first: the session stays, and nothing has to come back.
func TestALoginInTheSessionIsRecorded(t *testing.T) {
	t.Parallel()
	dirs := isolateHome(t)
	a, out, _ := newTestApp(t, "")
	a.dirs = dirs

	sessionUsed := false
	a.terminalOwned = func() bool { return true }
	a.loginInSession = func(_ context.Context, executable string, args []string) error {
		sessionUsed = true
		if executable != "claude" || strings.Join(args, " ") != "auth login" {
			t.Errorf("ran %q %v, want the claude login subcommand", executable, args)
		}
		return nil
	}

	if err := a.runPlanLogin(context.Background(), []string{"anthropic", "Claude", "Max"}); err != nil {
		t.Fatalf("runPlanLogin: %v", err)
	}
	if !sessionUsed {
		t.Error("the login did not run inside the session")
	}
	manifest, err := provider.LoadConnectors(dirs.ConnectorsFile())
	if err != nil {
		t.Fatal(err)
	}
	if len(manifest.Connectors) == 0 {
		t.Errorf("no connector was recorded; output was %q", out.String())
	}
}

// Some machines have no terminal to give: Windows, a container without /dev/pts, or a Mac on
// which all are taken. A plain session needs none, so that is what the person is told.
func TestALoginSaysWhatToDoWhereNoTerminalCanBeMade(t *testing.T) {
	t.Parallel()
	for name, tc := range map[string]struct {
		err  error
		says string
	}{
		"no terminal":       {fmt.Errorf("%w: open /dev/ptmx: no such file", term.ErrNoPTY), "plan login error: no terminal could be made for the login: open /dev/ptmx: no such file; sign in from a plain session instead: start kolk with TERM=dumb set, then /plogin anthropic Claude Max\n"},
		"any other failure": {errors.New("claude login exited unsuccessfully: exit status 1"), "plan login error: claude login exited unsuccessfully: exit status 1\n"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			a, ag, _ := replFixture(t, "")
			a.dirs = isolateConnectorState(t)
			a.loginInSession = func(context.Context, string, []string) error { return tc.err }
			a.handover = func(context.Context, string, []string, string) error {
				t.Error("it got the keyboard while the session reads it")
				return nil
			}
			_, said, ended := answersOf(t, a, ag)("/plogin anthropic Claude Max")
			if said != tc.says || ended {
				t.Errorf("said %q, ended: %v", said, ended)
			}
			if manifest, err := provider.LoadConnectors(a.dirs.ConnectorsFile()); err != nil || len(manifest.Connectors) != 0 {
				t.Errorf("recorded though nobody signed in: %+v, %v", manifest.Connectors, err)
			}
		})
	}
}
