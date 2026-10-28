//go:build !windows

package shell

import (
	"context"
	"os"
	"os/exec"
	"testing"
	"time"
)

func TestSignalManagedProcessGroupStopsDetachedChild(t *testing.T) {
	t.Parallel()
	sleep, err := exec.LookPath("sleep")
	if err != nil {
		t.Skip("sleep unavailable")
	}
	child, err := StartDetachedProcess(context.Background(), sleep, []string{"30"}, os.Environ())
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = child.Close() }()
	if err := SignalManagedProcessGroup(context.Background(), child.Pid()); err != nil {
		t.Fatal(err)
	}
	select {
	case <-child.ExitedChan():
	case <-time.After(2 * time.Second):
		t.Fatal("signalled process did not exit")
	}
}
