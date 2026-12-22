package cli

import (
	"context"
	"errors"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/onembyte/kolkrabbi/internal/provider"
	"github.com/onembyte/kolkrabbi/internal/secret"
	"github.com/onembyte/kolkrabbi/internal/term"
)

// Fresh credential-free startup (the October checklist's next correctness
// leaf): a first interactive `kolk` with no key must open a setup session —
// not exit before the /key it tells the person to run. Inside that session
// /key, help and exit work with no provider call; after /key the same session
// is ready; a restart finds the stored key. Single-shot runs stay bounded and
// name a recovery path that actually exists.

// ptyScreen is a real pseudo-terminal: kolk's stdin, stdout and stderr are the
// slave, and the test drives the master exactly the way a person's terminal
// would — raw mode, hidden reads and all.
type ptyScreen struct {
	mu     sync.Mutex
	seen   strings.Builder
	pty    *term.PTY
	closed bool
}

func newPTYScreen(t *testing.T, width, height int) *ptyScreen {
	t.Helper()
	pty, err := term.OpenPTY(width, height)
	if err != nil {
		t.Fatalf("open pty: %v", err)
	}
	screen := &ptyScreen{pty: pty}
	go func() {
		buffer := make([]byte, 4096)
		for {
			n, err := pty.Master.Read(buffer)
			if n > 0 {
				screen.mu.Lock()
				screen.seen.Write(buffer[:n])
				screen.mu.Unlock()
			}
			if err != nil {
				return
			}
		}
	}()
	return screen
}

func (s *ptyScreen) Close() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.closed {
		s.closed = true
		_ = s.pty.Close()
	}
}

func (s *ptyScreen) String() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.seen.String()
}

func (s *ptyScreen) typeLine(line string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	_, err := s.pty.Master.Write([]byte(line))
	return err
}

// openRouterEndpointShape aims the fixture at the real endpoint shape, where a
// key is required — the run the fresh-start contract is about. setEnv
// outlives newTestApp, which keeps the environment a test already has.
// No turn is ever sent in these tests, and the fixture's cloud listers are nil,
// so nothing reaches the network.
func openRouterEndpointShape(t *testing.T) {
	t.Helper()
	setEnv(t, "OPENROUTER_BASE_URL", provider.DefaultBaseURL)
}

// freshSessionApp points a production-shaped app at a real pseudo-terminal
// over an isolated, keyless profile.
func freshSessionApp(t *testing.T, screen *ptyScreen) *app {
	t.Helper()
	openRouterEndpointShape(t)
	a, _, _ := newTestApp(t, "")
	// Everything the session says or renders is read back through the master.
	a.stdout, a.stderr = screen.pty.Slave, screen.pty.Slave
	a.terminalInput, a.terminalOutput = screen.pty.Slave, screen.pty.Slave
	// The real terminal behavior this leaf is about: raw mode, real sizing,
	// a terminal that can animate, and a stdin that is not a pipe.
	a.enterRaw = term.EnterRaw
	a.terminalSize = term.Size
	a.canAnimate = func() bool { return true }
	a.isStdinPiped = func() bool { return false }
	remaining := 74.5
	a.verifyOpenRouter = func(context.Context, secret.Secret) (provider.KeyStatus, error) {
		return provider.KeyStatus{RemainingUSD: &remaining}, nil
	}
	return a
}

func TestFreshInteractiveStartOpensASetupSessionOverPTY(t *testing.T) {
	screen := newPTYScreen(t, 100, 30)
	defer screen.Close()
	a := freshSessionApp(t, screen)

	done := make(chan error, 1)
	go func() { done <- a.runDefault(context.Background(), nil) }()

	// The session opens and says, in the transcript, what it is missing and
	// the way in — instead of exiting before /key ever exists. The probe
	// matches both banner shapes ("no OpenRouter API key yet" and the
	// vendor's "no <vendor> API key yet").
	waitUntil(t, "the not-ready session banner", func() bool {
		return strings.Contains(screen.String(), "API key yet")
	})
	if !strings.Contains(screen.String(), "/key") {
		t.Fatalf("the banner does not name /key:\n%s", screen.String())
	}

	// A plain turn before any key is a bounded refusal naming the way in —
	// never a provider call. The endpoint is the real one in this test shape,
	// so a turn that reached it would hang on the network instead of
	// answering with this text.
	if err := screen.typeLine("hello\r"); err != nil {
		t.Fatal(err)
	}
	waitUntil(t, "the bounded turn refusal", func() bool {
		return strings.Contains(screen.String(), "no provider is attached")
	})

	// Help works with no provider and no key. The probe is text only the help
	// output prints, so the welcome line cannot satisfy it.
	if err := screen.typeLine("/help\r"); err != nil {
		t.Fatal(err)
	}
	waitUntil(t, "help inside the setup session", func() bool {
		return strings.Contains(screen.String(), "read hidden, never from the line")
	})

	// /key opens its command picker first (the navigation surface every
	// command shares); choosing "add" reaches the hidden prompt over the real
	// raw terminal, and the same session becomes ready once the key is stored.
	if err := screen.typeLine("/key\r"); err != nil {
		t.Fatal(err)
	}
	waitUntil(t, "the /key command picker", func() bool {
		return strings.Contains(screen.String(), "enter a key in the hidden prompt")
	})
	if err := screen.typeLine("\r"); err != nil {
		t.Fatal(err)
	}
	waitUntil(t, "the hidden key prompt", func() bool {
		return strings.Contains(screen.String(), "Paste the API key")
	})
	if err := screen.typeLine(cliKeyCanary + "\r"); err != nil {
		t.Fatal(err)
	}
	waitUntil(t, "the stored-key report", func() bool {
		return strings.Contains(screen.String(), "saved to")
	})
	waitUntil(t, "the same-session ready note", func() bool {
		return strings.Contains(screen.String(), "session ready")
	})
	if strings.Contains(screen.String(), cliKeyCanary) {
		t.Fatalf("the raw key reached the terminal:\n%s", screen.String())
	}

	// /exit ends it.
	if err := screen.typeLine("/exit\r"); err != nil {
		t.Fatal(err)
	}
	select {
	case err := <-done:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(10 * time.Second):
		t.Fatalf("/exit did not end the session; screen:\n%s", screen.String())
	}

	// Restart persistence: a second run on the same profile finds the stored
	// key and opens a ready client for the real endpoint — resolving the
	// endpoint explicitly, because a fresh app has no session endpoint yet and
	// an empty one would answer with a keyless compatible client.
	restart, _, _ := newTestApp(t, "")
	client, err := providerClientForEndpoint(context.Background(), provider.DefaultBaseURL, mustCredentialsFile(t, restart), restart.env)
	if err != nil || client == nil {
		t.Fatalf("the stored key did not survive the restart: client=%v err=%v", client, err)
	}
	if got := client.Key().Reveal(); got != cliKeyCanary {
		t.Fatalf("the restart client carries %q, want the stored key", got)
	}
}

func mustCredentialsFile(t *testing.T, a *app) string {
	t.Helper()
	dirs, err := a.resolve()
	if err != nil {
		t.Fatal(err)
	}
	return dirs.CredentialsFile()
}

// A single-shot run has no session to run /key in, so it stays a bounded
// refusal whose recovery path is a command a person can actually execute:
// start kolk, then /key there.
func TestSingleShotWithoutAKeyStaysBoundedWithARealRecoveryPath(t *testing.T) {
	t.Parallel()
	for name, args := range map[string][]string{
		"prompt":      {"-p", "hello"},
		"stream-json": {"-p", "hello", "--output-format", "stream-json"},
	} {
		t.Run(name, func(t *testing.T) {
			openRouterEndpointShape(t)
			a, _, _ := newTestApp(t, "")
			err := a.runDefault(context.Background(), args)
			if err == nil {
				t.Fatal("a single-shot run without a key started a turn")
			}
			var guided *GuidedError
			if !errors.As(err, &guided) {
				t.Fatalf("the refusal is not a guided action: %T %v", err, err)
			}
			message := err.Error()
			if !strings.Contains(message, "Run kolk") || !strings.Contains(message, "/key") {
				t.Fatalf("the recovery path is not executable from here:\n%s", message)
			}
		})
	}
}

// The focused same-session contract: the not-ready agent exists, /key attaches
// a provider to it in place, and the banner state clears.
func TestKeyMakesTheOpenSessionReady(t *testing.T) {
	t.Parallel()
	openRouterEndpointShape(t)
	a, out, _ := newTestApp(t, "")
	// A person is typing, whatever this test process itself was given to read.
	a.isStdinPiped = func() bool { return false }
	// The real verifier would carry the canary to openrouter.ai; the stub keeps
	// /key offline while recording the same success shape.
	remaining := 74.5
	a.verifyOpenRouter = func(context.Context, secret.Secret) (provider.KeyStatus, error) {
		return provider.KeyStatus{RemainingUSD: &remaining}, nil
	}
	ag, err := a.newAgent(context.Background(), &options{})
	if err != nil {
		t.Fatalf("a first interactive session refused to open: %v", err)
	}
	if ag.SessionBackend() != nil {
		t.Fatal("the fresh session already had a provider")
	}
	if a.pendingCredential == "" {
		t.Fatal("the fresh session did not record why it is not ready")
	}
	// The session owns the terminal, the way the real TUI does, so /key takes
	// the masked hidden read rather than the plain stdin line.
	a.terminalOwned = func() bool { return true }
	a.readHidden = func(context.Context, string) (string, bool) { return cliKeyCanary, true }
	if err := a.runKey(context.Background(), ag, nil); err != nil {
		t.Fatal(err)
	}
	if ag.SessionBackend() == nil {
		t.Fatal("the session stayed not-ready after /key")
	}
	if a.pendingCredential != "" {
		t.Fatal("the not-ready note outlived the key that answered it")
	}
	if !strings.Contains(out.String(), "session ready") {
		t.Fatalf("the readiness note is missing:\n%s", out.String())
	}
}

// A session opened on a vendor's own address waits for that vendor's key, and is
// connected to that vendor when it arrives.
func TestAKeyConnectsTheSessionToTheAddressItOpenedOn(t *testing.T) {
	t.Parallel()
	setEnv(t, "OPENROUTER_BASE_URL", "https://generativelanguage.googleapis.com/v1beta/openai/")
	a, _, _ := newTestApp(t, "")
	a.isStdinPiped = func() bool { return false }
	ag, err := a.newAgent(context.Background(), &options{})
	if err != nil || ag.SessionBackend() != nil {
		t.Fatalf("the session did not open waiting for a key: %v, %v", ag, err)
	}
	setEnv(t, "GEMINI_API_KEY", "AIzaConnectsTheSessionThatIsOpen01234")
	a.reconnectAfterKey(context.Background(), ag)
	if client, ok := ag.SessionBackend().(*provider.Client); !ok || client.Origin != "google" {
		t.Errorf("the session is connected to %#v", ag.SessionBackend())
	}
}

// Esc at the hidden prompt cancels without storing: no key report, no
// readiness, and the session stays in setup so /key can run again.
func TestEscOnTheHiddenPromptKeepsTheSessionInSetup(t *testing.T) {
	screen := newPTYScreen(t, 100, 30)
	defer screen.Close()
	a := freshSessionApp(t, screen)

	done := make(chan error, 1)
	go func() { done <- a.runDefault(context.Background(), nil) }()
	waitUntil(t, "the not-ready session banner", func() bool {
		return strings.Contains(screen.String(), "API key yet")
	})

	// Reach the hidden prompt, then cancel it with Esc — a byte of its own
	// read, the way a terminal sends the key.
	if err := screen.typeLine("/key\r"); err != nil {
		t.Fatal(err)
	}
	waitUntil(t, "the /key command picker", func() bool {
		return strings.Contains(screen.String(), "enter a key in the hidden prompt")
	})
	if err := screen.typeLine("\r"); err != nil {
		t.Fatal(err)
	}
	waitUntil(t, "the hidden key prompt", func() bool {
		return strings.Contains(screen.String(), "Paste the API key")
	})
	if err := screen.typeLine("\x1b"); err != nil {
		t.Fatal(err)
	}
	waitUntil(t, "the cancellation note", func() bool {
		return strings.Contains(screen.String(), "no key entered")
	})
	if got := screen.String(); strings.Contains(got, "saved to") || strings.Contains(got, "session ready") {
		t.Fatalf("a cancelled entry stored or readied something:\n%s", got)
	}

	// The session is still the setup session: /key opens its picker again.
	if err := screen.typeLine("/key\r"); err != nil {
		t.Fatal(err)
	}
	waitUntil(t, "the /key picker after cancel", func() bool {
		return strings.Count(screen.String(), "enter a key in the hidden prompt") >= 2
	})
	// Dismiss the reopened picker, then leave: Esc closes it without running
	// anything, which is also the cancellation this test is about. The pause
	// matters: two writes back to back can arrive in one read, and "\x1b/"
	// decodes as Alt-slash instead of Esc followed by text.
	if err := screen.typeLine("\x1b"); err != nil {
		t.Fatal(err)
	}
	time.Sleep(250 * time.Millisecond)
	if err := screen.typeLine("/exit\r"); err != nil {
		t.Fatal(err)
	}
	select {
	case err := <-done:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(10 * time.Second):
		t.Fatalf("/exit did not end the session; screen:\n%s", screen.String())
	}
}

// A keyed vendor origin has its own banner and refusal, naming the vendor,
// its /key spelling and its own environment variable — and its environment
// override still wins without touching the store.
func TestKeyedVendorEndpointHasItsOwnBannerAndRefusal(t *testing.T) {
	t.Parallel()
	openRouterEndpointShape(t)
	isolateHome(t)
	a, _, _ := newTestApp(t, "")
	dirs, err := a.resolve()
	if err != nil {
		t.Fatal(err)
	}
	const googleBase = "https://generativelanguage.googleapis.com/v1beta/openai/"

	_, err = providerClientForEndpoint(context.Background(), googleBase, dirs.CredentialsFile(), a.env)
	if err == nil {
		t.Fatal("a keyed vendor endpoint opened without a key")
	}
	banner, missing := credentialMissingBanner(err)
	if !missing {
		t.Fatalf("the vendor refusal is not the missing-credential kind: %v", err)
	}
	for _, want := range []string{"google API key yet", "/key google", "GEMINI_API_KEY"} {
		if !strings.Contains(banner, want) {
			t.Fatalf("the vendor banner is missing %q:\n%s", want, banner)
		}
	}
	if !strings.Contains(err.Error(), "No session was started") || !strings.Contains(err.Error(), "/key google") {
		t.Fatalf("the vendor refusal does not name an executable recovery path:\n%s", err)
	}

	// The environment override reaches the vendor client without a store.
	setEnv(t, "GEMINI_API_KEY", "AIzaEscCancelsTheVendorBanner0123456")
	client, err := providerClientForEndpoint(context.Background(), googleBase, dirs.CredentialsFile(), a.env)
	if err != nil || client == nil {
		t.Fatalf("the vendor environment override did not open a client: %v", err)
	}
}
