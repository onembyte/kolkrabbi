//go:build !windows

package shell

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// The same for the child that stays: a vendor's session, an MCP server, a model
// runner. It is over when it leaves, and it is given the time it was promised.

func startHeld(t *testing.T, ctx context.Context, script string) *LinesProcess {
	t.Helper()
	process, err := StartLinesProcess(ctx, "sh", []string{"-c", script})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = process.Close() })
	return process
}

// lineWith reads until a line starts with prefix.
func lineWith(t *testing.T, process *LinesProcess, prefix string) string {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), heldBound)
	defer cancel()
	for {
		line, err := process.Next(ctx)
		if err != nil {
			t.Fatalf("waiting for %q: %v", prefix, err)
		}
		if strings.HasPrefix(string(line), prefix) {
			return string(line)
		}
	}
}

// An interrupted vendor ends its turn, which takes a moment. One that was
// killed instead left a turn its next session would go on with.
func TestAnInterruptedProcessIsGivenTimeToEnd(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	process := startHeld(t, ctx, "trap 'sleep 1.2; exit 0' INT; echo ready; while :; do sleep 0.05; done")
	lineWith(t, process, "ready")
	cancel()
	select {
	case <-process.ExitedChan():
	case <-time.After(heldBound):
		t.Fatal("the process never ended")
	}
	if process.HardExit() {
		t.Fatal("the process was killed while it was ending as asked")
	}
}

// The cancel may come while a line waits for a reader who is gone. That is no
// reason to be less patient, and the end that is reported is the cancel.
func TestAnInterruptedProcessNobodyReadsIsGivenTimeToEnd(t *testing.T) {
	t.Parallel()
	for name, test := range map[string]struct {
		onInterrupt string
		hard        bool
	}{
		"ends its turn": {"sleep 1.2; exit 0", false},
		"dies of it":    {"trap - INT; kill -INT $$", true},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			process := startHeld(t, ctx, "trap '"+test.onInterrupt+"' INT; echo ready; echo unread; while :; do sleep 0.05; done")
			lineWith(t, process, "ready")
			time.Sleep(100 * time.Millisecond) // for the second line to be waiting
			cancel()
			select {
			case <-process.ExitedChan():
			case <-time.After(heldBound):
				t.Fatal("the process never ended")
			}
			if process.HardExit() != test.hard {
				t.Fatalf("hard exit = %v, want %v", process.HardExit(), test.hard)
			}
			if err := process.Close(); !errors.Is(err, context.Canceled) {
				t.Fatalf("error = %v, want the cancel", err)
			}
		})
	}
}

// A process that is gone says so, whatever still holds its output open.
func TestAProcessThatLeftIsOverThoughItsOutputIsHeldOpen(t *testing.T) {
	t.Parallel()
	process := startHeld(t, context.Background(), holder(t, "time.sleep(20)")+"echo 'out of memory' >&2; exit 3")
	ctx, cancel := context.WithTimeout(context.Background(), heldBound)
	defer cancel()
	for {
		_, err := process.Next(ctx)
		if err == nil {
			continue
		}
		if !strings.Contains(err.Error(), "out of memory") || !strings.Contains(err.Error(), "exit status 3") {
			t.Fatalf("error = %v, want why it ended", err)
		}
		return
	}
}

// Closing waits for the process and what it started, not for a stranger.
func TestCloseDoesNotWaitForAStranger(t *testing.T) {
	t.Parallel()
	process := startHeld(t, context.Background(), holder(t, "time.sleep(20)")+"exec cat")
	lineWith(t, process, "held ")
	start := time.Now()
	if err := process.Close(); err != nil {
		t.Fatalf("Close = %v; a close kolk asked for is not a failure", err)
	}
	if took := time.Since(start); took > closeGrace/2 {
		t.Fatalf("Close took %s for a process that left at once", took)
	}
}

// A wrapper may leave before the server it started has saved its work. The
// server is still given the grace, and is stopped when that is over.
func TestCloseGivesWhatTheProcessStartedItsGrace(t *testing.T) {
	t.Parallel()
	for name, holds := range map[string]string{"both": "", "its output": "2>/dev/null", "its stderr": ">/dev/null"} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			file := filepath.Join(t.TempDir(), "saved")
			process := startHeld(t, context.Background(), fmt.Sprintf("(sleep 1.2; echo saved > %s) %s & echo ready; exec cat", file, holds))
			lineWith(t, process, "ready")
			if err := process.Close(); err != nil {
				t.Fatal(err)
			}
			if raw, _ := os.ReadFile(file); string(raw) != "saved\n" {
				t.Fatal("what the process started was stopped before it had saved its work")
			}
		})
	}
}

// Serial: closeGrace is a package-global this test shortens.
func TestCloseStopsWhatTheProcessLeftBehind(t *testing.T) {
	previous := closeGrace
	closeGrace = 2 * outputDrainTimeout // the process has left, and this has not
	t.Cleanup(func() { closeGrace = previous })
	process := startHeld(t, context.Background(), "sleep 30 & echo $!; exec cat")
	pid := pidIn(t, lineWith(t, process, ""), "")
	if err := process.Close(); err != nil {
		t.Fatal(err)
	}
	if !gone(t, pid) {
		t.Fatalf("process %d outlived the process that was closed", pid)
	}
}

// A command that starts a server and leaves has done what it was run for. The
// close that follows is not about that server.
func TestCloseLeavesTheServerOfAFinishedCommandRunning(t *testing.T) {
	t.Parallel()
	file := filepath.Join(t.TempDir(), "served")
	process := startHeld(t, context.Background(), fmt.Sprintf("(sleep 1.2; echo served > %s) & echo started", file))
	ctx, cancel := context.WithTimeout(context.Background(), heldBound)
	defer cancel()
	for {
		if _, err := process.Next(ctx); errors.Is(err, io.EOF) {
			break
		} else if err != nil {
			t.Fatal(err)
		}
	}
	start := time.Now()
	if err := process.Close(); err != nil {
		t.Fatal(err)
	}
	if took := time.Since(start); took > 500*time.Millisecond {
		t.Fatalf("Close took %s for a command that had finished", took)
	}
	for deadline := time.Now().Add(5 * time.Second); time.Now().Before(deadline); time.Sleep(20 * time.Millisecond) {
		if raw, _ := os.ReadFile(file); string(raw) == "served\n" {
			return
		}
	}
	t.Fatal("the server the command started was stopped")
}

// Nobody has to be reading when the process leaves: what it said is kept until
// it is asked for.
func TestWhatAProcessSaidLastIsKeptForASlowReader(t *testing.T) {
	t.Parallel()
	process := startHeld(t, context.Background(), holder(t, "time.sleep(20)")+"i=0; while [ $i -lt 48 ]; do echo line$i; i=$((i+1)); done")
	ctx, cancel := context.WithTimeout(context.Background(), heldBound)
	defer cancel()
	var all strings.Builder
	for {
		time.Sleep(25 * time.Millisecond)
		line, err := process.Next(ctx)
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			t.Fatal(err)
		}
		all.WriteString(string(line) + ",")
	}
	for i := range 48 {
		if !strings.Contains(all.String(), fmt.Sprintf("line%d,", i)) {
			t.Fatalf("lines = %q, line%d was dropped", all.String(), i)
		}
	}
}

// A line cannot reach a process that is gone, also in the moment kolk still
// waits for its last output.
func TestNothingIsHandedToAProcessThatLeft(t *testing.T) {
	t.Parallel()
	process := startHeld(t, context.Background(), holder(t, "time.sleep(20)")+"exit 0")
	select {
	case <-process.child.left:
	case <-time.After(heldBound):
		t.Fatal("the process never left")
	}
	for attempt := range 50 {
		if process.Queue([]byte("hello")) {
			t.Fatalf("attempt %d: a line was reported handed to a process that had left", attempt+1)
		}
	}
}
