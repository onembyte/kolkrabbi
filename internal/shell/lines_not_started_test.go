//go:build !windows

package shell

import (
	"context"
	"errors"
	"path/filepath"
	"testing"
	"time"

	"github.com/onembyte/kolkrabbi/internal/exectest"
)

// "Never started" is the one proof that a prompt never reached a vendor, so
// it is given exactly when nothing ran: an executable that is missing, or one
// the system refuses to start. A process that ran and failed may have acted
// on what it was given, and must never be reported as unstarted.
func TestRunLinesSaysWhenAProcessNeverRan(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	unrunnable := filepath.Join(dir, "unrunnable")
	// Executable, but not a program: no interpreter line, no binary format.
	exectest.Write(t, unrunnable, "not a program\n")
	failing := filepath.Join(dir, "failing")
	exectest.Write(t, failing, "#!/bin/sh\nexit 3\n")
	for _, tc := range []struct {
		name, executable string
		neverRan         bool
	}{
		{"missing", filepath.Join(dir, "absent"), true},
		{"unrunnable", unrunnable, true},
		{"ran and failed", failing, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			err := RunLinesWithOptions(context.Background(), tc.executable, nil, nil, func([]byte) error { return nil }, ProcessOptions{})
			if err == nil {
				t.Fatal("no error")
			}
			var notStarted *NotStartedError
			if errors.As(err, &notStarted) != tc.neverRan {
				t.Fatalf("error %q: never started = %v, want %v", err, !tc.neverRan, tc.neverRan)
			}
		})
	}
}

// A read that fails (here, a line past the bound) kills the child, and that
// kill is reported as one: the vendor's turn was cut off, not ended, so its
// conversation must not be continued as if it were whole.
func TestAChildKilledOnAFailedReadIsAHardExit(t *testing.T) {
	t.Parallel()
	process, err := StartLinesProcess(context.Background(), "sh", []string{"-c", "head -c 17000000 /dev/zero | tr '\\0' x; sleep 30"})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = process.Close() }()
	// The line is 17 MB, which takes a busy machine some time. When it is this that ends the
	// wait nobody has killed the child, and what follows says nothing.
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	if _, err := process.Next(ctx); err == nil || ctx.Err() != nil {
		t.Fatalf("a line past the bound was accepted, or it did not come: %v", err)
	}
	select {
	case <-process.ExitedChan():
	case <-time.After(25 * time.Second): // less than it sleeps
		t.Fatal("the killed child never exited")
	}
	if !process.HardExit() {
		t.Fatal("the kill was not reported as a hard exit")
	}
}
