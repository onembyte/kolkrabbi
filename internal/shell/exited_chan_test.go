//go:build !windows

package shell

import (
	"context"
	"testing"
	"time"
)

// ExitedChan is the blocking counterpart of Exited: the channel it returns
// closes exactly once, when the process is reaped. The O10.1 conversion of
// the poll loops waits on it, so a test reacts the instant a child dies
// instead of sampling every few milliseconds, and the deadline stays on the
// failure path only.
//
// Serial: the lines subtest shortens closeGrace, a package-global; a
// parallel test touching the same grace would race on it.
func TestExitedChanClosesWhenTheProcessIsReaped(t *testing.T) {
	t.Run("managed", func(t *testing.T) {
		process, err := StartManagedProcess(context.Background(), "sh", []string{"-c", "sleep 30"}, nil, nil)
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = process.Close() }()
		select {
		case <-process.ExitedChan():
			t.Fatal("the channel closed while the child was still running")
		default:
		}
		if err := process.Close(); err != nil {
			t.Fatal(err)
		}
		select {
		case <-process.ExitedChan():
		case <-time.After(5 * time.Second):
			t.Fatal("the exited channel never closed")
		}
		if !process.Exited() {
			t.Fatal("Exited disagrees with its channel")
		}
	})
	t.Run("lines", func(t *testing.T) {
		// sleep 30 does not watch its stdin, so Close must walk its grace
		// before killing it. Shorten the grace as the bound tests do, so this
		// waits on the reap, not on five seconds of patience.
		previous := closeGrace
		closeGrace = 100 * time.Millisecond
		t.Cleanup(func() { closeGrace = previous })

		process, err := StartLinesProcess(context.Background(), "sh", []string{"-c", "sleep 30"})
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = process.Close() }()
		select {
		case <-process.ExitedChan():
			t.Fatal("the channel closed while the child was still running")
		default:
		}
		// A killed child's signal is the diagnosis Close reports; the subject
		// here is only that the channel closes on the reap.
		_ = process.Close()
		select {
		case <-process.ExitedChan():
		case <-time.After(5 * time.Second):
			t.Fatal("the exited channel never closed")
		}
		if !process.Exited() {
			t.Fatal("Exited disagrees with its channel")
		}
	})
}
