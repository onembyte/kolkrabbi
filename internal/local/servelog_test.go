package local

import (
	"strings"
	"sync"
	"testing"
)

// The serve panel's source of truth is the running tail of the server's own
// output. A started server writes unbounded text asynchronously; the panel
// renders a bounded snapshot of it. These tests fix that contract before the
// type exists.

func TestServeLogSplitsLinesAcrossWritesAndKeepsThePartialTail(t *testing.T) {
	t.Parallel()
	log := NewServeLog(10)
	if _, err := log.Write([]byte("loading model\nloading gguf")); err != nil {
		t.Fatalf("write: %v", err)
	}
	if got := strings.Join(log.Snapshot(), "|"); got != "loading model|loading gguf" {
		t.Fatalf("snapshot after partial = %q", got)
	}
	if _, err := log.Write([]byte(" file\n")); err != nil {
		t.Fatalf("write: %v", err)
	}
	if got := strings.Join(log.Snapshot(), "|"); got != "loading model|loading gguf file" {
		t.Fatalf("snapshot after completion = %q", got)
	}
}

func TestServeLogKeepsOnlyTheMostRecentLines(t *testing.T) {
	t.Parallel()
	log := NewServeLog(3)
	for index := 0; index < 6; index++ {
		if _, err := log.Write([]byte{byte('a' + index), '\n'}); err != nil {
			t.Fatalf("write: %v", err)
		}
	}
	if got := strings.Join(log.Snapshot(), ""); got != "def" {
		t.Fatalf("bounded snapshot = %q, want the last 3 lines", got)
	}
}

func TestServeLogSignalsEveryWriteWithoutBlockingTheServer(t *testing.T) {
	t.Parallel()
	log := NewServeLog(10)
	select {
	case <-log.Changed():
		t.Fatal("a fresh log signalled a change")
	default:
	}
	for write := 0; write < 3; write++ {
		if _, err := log.Write([]byte("line\n")); err != nil {
			t.Fatalf("write: %v", err)
		}
	}
	select {
	case <-log.Changed():
	default:
		t.Fatal("writes did not signal a change")
	}
	// Coalesced: one pending signal is enough for a watcher, and a full
	// channel must never make the server's own writer wait.
	done := make(chan struct{})
	go func() {
		defer close(done)
		for write := 0; write < 100; write++ {
			if _, err := log.Write([]byte("line\n")); err != nil {
				t.Errorf("write: %v", err)
			}
		}
	}()
	<-done
}

func TestServeLogSurvivesConcurrentWritesAndSnapshots(t *testing.T) {
	t.Parallel()
	log := NewServeLog(16)
	var group sync.WaitGroup
	for writer := 0; writer < 4; writer++ {
		group.Add(1)
		go func() {
			defer group.Done()
			for write := 0; write < 50; write++ {
				if _, err := log.Write([]byte("concurrent line\n")); err != nil {
					t.Errorf("write: %v", err)
					return
				}
			}
		}()
	}
	for reader := 0; reader < 2; reader++ {
		group.Add(1)
		go func() {
			defer group.Done()
			for read := 0; read < 50; read++ {
				for _, line := range log.Snapshot() {
					if line != "concurrent line" {
						t.Errorf("torn line %q", line)
						return
					}
				}
			}
		}()
	}
	group.Wait()
}
