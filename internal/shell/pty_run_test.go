//go:build darwin || linux

package shell

import (
	"bytes"
	"context"
	"io"
	"strings"
	"testing"
	"time"
)

// The vendor CLIs kolk signs into are full-screen UIs that refuse to run on a
// pipe. Running them on a pty is what lets the login happen inside the session
// instead of in a window that, on a stock macOS, cannot even be opened.
func TestAChildRunInSessionGetsARealTerminal(t *testing.T) {
	t.Parallel()
	var out bytes.Buffer
	err := RunInSession(context.Background(), "sh", []string{"-c", "tty; stty size"},
		strings.NewReader(""), &out, 100, 30)
	if err != nil {
		t.Fatalf("RunInSession: %v", err)
	}
	if strings.Contains(out.String(), "not a tty") || !strings.Contains(out.String(), "/dev/") {
		t.Errorf("the child does not think it is on a terminal: %q", out.String())
	}
	if !strings.Contains(out.String(), "30 100") {
		t.Errorf("the child sees size %q, want 30 rows by 100 columns", out.String())
	}
}

func TestInSessionLoginBindsTheEndpointAndScrubsSecrets(t *testing.T) {
	t.Setenv("OLLAMA_HOST", "10.0.0.9:11434")
	t.Setenv("OPENAI_API_KEY", "sentinel-secret")
	ctx, err := WithOllamaLoginEndpoint(context.Background(), "127.0.0.1:43111")
	if err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	if err := RunInSession(ctx, "sh", []string{"-c", `printf 'host=%s key=%s\n' "$OLLAMA_HOST" "$OPENAI_API_KEY"`}, strings.NewReader(""), &out, 80, 24); err != nil {
		t.Fatal(err)
	}
	if got := strings.TrimSpace(out.String()); got != "host=127.0.0.1:43111 key=" {
		t.Fatalf("login environment: %q", got)
	}
}

// Keystrokes have to reach the child, or a login prompt can never be answered.
func TestKeystrokesReachTheChild(t *testing.T) {
	t.Parallel()
	var out bytes.Buffer
	err := RunInSession(context.Background(), "sh", []string{"-c", "read line; echo GOT:$line"},
		strings.NewReader("hello\n"), &out, 80, 24)
	if err != nil {
		t.Fatalf("RunInSession: %v", err)
	}
	if !strings.Contains(out.String(), "GOT:hello") {
		t.Errorf("the child never received the input: %q", out.String())
	}
}

// A child that fails must say so rather than reporting a login that did not
// happen.
func TestAFailingChildIsReported(t *testing.T) {
	t.Parallel()
	var out bytes.Buffer
	err := RunInSession(context.Background(), "sh", []string{"-c", "exit 3"},
		strings.NewReader(""), &out, 80, 24)
	if err == nil {
		t.Error("a child that exited 3 was reported as a success")
	}
}

// An executable that is not installed must be named, not swallowed.
func TestAMissingExecutableIsNamed(t *testing.T) {
	t.Parallel()
	var out bytes.Buffer
	err := RunInSession(context.Background(), "kolk-no-such-binary-anywhere", nil,
		strings.NewReader(""), &out, 80, 24)
	if err == nil {
		t.Fatal("a missing executable was reported as a success")
	}
}

// A cancelled turn must not leave the child running on a pty nobody is reading.
func TestACancelledContextEndsTheChild(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithCancel(context.Background())
	var out bytes.Buffer
	done := make(chan error, 1)
	go func() {
		done <- RunInSession(ctx, "sh", []string{"-c", "sleep 30"}, strings.NewReader(""), &out, 80, 24)
	}()
	time.Sleep(150 * time.Millisecond)
	cancel()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("the child outlived its cancelled context")
	}
}

// The call must return when the child exits, even though nothing is ever typed:
// the keyboard pump is parked in a read that does not unblock on child exit, so
// joining it would hang until the next keystroke.
func TestItReturnsWithoutWaitingForAKeystroke(t *testing.T) {
	t.Parallel()
	blocked, readerDone, done := make(chan struct{}), make(chan struct{}), make(chan struct{})
	var out bytes.Buffer
	go func() {
		defer close(done)
		_ = RunInSession(context.Background(), "sh", []string{"-c", "echo hi"},
			blockingReader{blocked, readerDone}, &out, 80, 24)
	}()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("RunInSession waited for input that was never going to arrive")
	}
	close(blocked)
	select {
	case <-readerDone:
	case <-time.After(5 * time.Second):
		t.Fatal("the keyboard pump outlived its released input reader")
	}
}

// blockingReader never returns, the way a terminal with nobody typing does not.
type blockingReader struct {
	release chan struct{}
	done    chan struct{}
}

func (r blockingReader) Read([]byte) (int, error) {
	<-r.release
	close(r.done)
	return 0, io.EOF
}

// A child can exit before the output pump gets scheduled. The bytes already
// written to the pty still belong to this login and must reach the caller
// before RunInSession returns.
func TestRunInSessionPreservesImmediateFinalOutput(t *testing.T) {
	t.Parallel()
	const want = "final-output"
	for i := 0; i < 20; i++ {
		var out bytes.Buffer
		err := RunInSession(context.Background(), "sh", []string{"-c", "printf 'final-output'"},
			strings.NewReader(""), &out, 80, 24)
		if err != nil {
			t.Fatalf("RunInSession: %v", err)
		}
		if got := out.String(); got != want {
			t.Fatalf("iteration %d output = %q, want %q", i, got, want)
		}
	}
}
