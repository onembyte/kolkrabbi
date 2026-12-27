//go:build !windows

package local

import (
	"context"
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/onembyte/kolkrabbi/internal/exectest"
)

// startOf starts a program in place of Ollama that is not going to answer, and returns what the
// person is told, with OLLAMA in the place of its path.
func startOf(t *testing.T, script string, change func(*HostStarter)) string {
	t.Helper()
	return startIn(t, t.TempDir(), script, change)
}

func startIn(t *testing.T, dir, script string, change func(*HostStarter)) string {
	t.Helper()
	bin := filepath.Join(dir, "ollama")
	exectest.Write(t, bin, "#!/bin/sh\n"+script+"\n")
	starter := &HostStarter{
		Binary: bin, Environ: []string{"PATH=/usr/bin:/bin", "HOME=" + t.TempDir()},
		Port:        func() (int, error) { return 43115, nil },
		Ready:       func(context.Context, string) bool { return false },
		ReadyBudget: time.Minute,
	}
	if change != nil {
		change(starter)
	}
	ctx, stop := context.WithCancel(context.Background())
	t.Cleanup(func() { stop(); _ = starter.Close() })
	said := make(chan string, 1)
	go func() {
		addr, err := starter.Ensure(ctx)
		if err == nil {
			said <- "started on " + addr
			return
		}
		said <- strings.ReplaceAll(err.Error(), bin, "OLLAMA")
	}()
	select {
	case text := <-said:
		return text
	case <-time.After(20 * time.Second):
		t.Fatal("it still waits for a server that has ended")
		return ""
	}
}

// A server that ends before it answers is not waited for, and the person is told why it ended: a
// full disk is theirs to see to, and "never answered" says nothing about it.
func TestAServerThatEndsAtOnceIsNotWaitedFor(t *testing.T) {
	t.Parallel()
	for name, tc := range map[string]struct{ script, says string }{
		"with a reason":                 {`echo "Generating new private key."; echo "Error: no space left on device" >&2; exit 1`, "OLLAMA ended before it answered (exit status 1): Error: no space left on device"},
		"with more after it":            {`echo "panic: runtime error: index out of range"; echo; echo "goroutine 1 [running]:"; exit 2`, "OLLAMA ended before it answered (exit status 2): panic: runtime error: index out of range"},
		"with something else to say":    {`echo "Library not loaded"; echo; exit 6`, "OLLAMA ended before it answered (exit status 6): Library not loaded"},
		"without a word":                {`exit 3`, "OLLAMA ended before it answered (exit status 3); run `OLLAMA serve` to see why"},
		"as if all were well":           {`exit 0`, "OLLAMA ended before it answered (exit status 0); run `OLLAMA serve` to see why"},
		"because it was killed":         {`kill -9 $$`, "OLLAMA ended before it answered (signal: killed); run `OLLAMA serve` to see why"},
		"with codes for a terminal":     {`printf 'Error: \033]0;title\007\033[31mred\tand more\n'; exit 1`, "OLLAMA ended before it answered (exit status 1): Error: ]0;title[31mred and more"},
		"with a line that does not end": {`printf 'Error: '; head -c 5000 /dev/zero | tr '\0' x; exit 1`, "OLLAMA ended before it answered (exit status 1): Error: " + strings.Repeat("x", 293) + "…"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			if got := startOf(t, tc.script, nil); got != tc.says {
				t.Errorf("said %q\nwant %q", got, tc.says)
			}
			// The panel does not take the reason away from the message.
			log := NewServeLog(0)
			if got := startOf(t, tc.script, func(h *HostStarter) { h.ServeOutput = log }); got != tc.says {
				t.Errorf("with a panel, said %q\nwant %q", got, tc.says)
			}
			prints := strings.Contains(tc.script, "echo") || strings.Contains(tc.script, "printf")
			if heard := len(log.Snapshot()) > 0; heard != prints {
				t.Errorf("the panel has %q", log.Snapshot())
			}
		})
	}
}

// A server that stays after the session has no pipe to it, so only how it ended is known.
func TestAServerThatStaysAndEndsAtOnceIsNotWaitedFor(t *testing.T) {
	t.Parallel()
	state := t.TempDir()
	if err := os.Chmod(state, 0o700); err != nil {
		t.Fatal(err)
	}
	got := startOf(t, `echo "Error: no space left on device" >&2; exit 1`, func(h *HostStarter) {
		h.Persistent, h.StateDir, h.Project = true, state, "/project"
	})
	if want := "OLLAMA ended before it answered (exit status 1); run `OLLAMA serve` to see why"; got != want {
		t.Errorf("said %q\nwant %q", got, want)
	}
}

// One that is there and never answers has the whole time, and is then stopped. An error that it
// has printed is part of what the person is told; the rest of its log is not.
func TestAServerThatNeverAnswersIsToldWithItsError(t *testing.T) {
	t.Parallel()
	const never = "OLLAMA started but never answered on 127.0.0.1:43115; check that Ollama can run on this machine"
	for name, tc := range map[string]struct{ prints, says string }{
		"an error":  {"Error: no GPU of this kind", never + "; it said: Error: no GPU of this kind"},
		"only logs": {"level=INFO listening", never},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			log := NewServeLog(0)
			got := startOf(t, `echo "`+tc.prints+`"; exec sleep 300`, func(h *HostStarter) {
				h.ServeOutput, h.ReadyBudget = log, time.Millisecond
				h.Ready = func(context.Context, string) bool {
					soon(func() bool { return len(log.Snapshot()) > 0 })
					return false
				}
			})
			if got != tc.says {
				t.Errorf("said %q\nwant %q", got, tc.says)
			}
		})
	}
}

// Whoever stops waiting is not told that something is wrong with the server.
func TestACancelledStartSaysNothingOfTheServer(t *testing.T) {
	t.Parallel()
	bin := filepath.Join(t.TempDir(), "ollama")
	exectest.Write(t, bin, "#!/bin/sh\nexec sleep 300\n")
	ctx, cancel := context.WithCancel(context.Background())
	starter := &HostStarter{
		Binary: bin, Environ: []string{"PATH=/usr/bin:/bin"}, Out: io.Discard, ReadyBudget: time.Minute,
		Ready: func(context.Context, string) bool { cancel(); return false },
	}
	if _, err := starter.Ensure(ctx); !errors.Is(err, context.Canceled) {
		t.Errorf("said %v", err)
	}
}

// What the person is told to run can be run: kolk's own copy of Ollama is in a folder that can
// have a space in its name.
func TestTheCommandThatSaysWhyCanBeRun(t *testing.T) {
	t.Parallel()
	dir := filepath.Join(t.TempDir(), "it's my disk")
	if err := os.Mkdir(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	said := startIn(t, dir, `[ -z "$SPEAKS" ] || echo "asked to $1"; exit 3`, nil)
	_, command, _ := strings.Cut(said, "run `")
	command, _, _ = strings.Cut(command, "` to see why")
	command = strings.ReplaceAll(command, "OLLAMA", filepath.Join(dir, "ollama"))
	run := exec.Command("sh", "-c", command)
	run.Env = []string{"PATH=/usr/bin:/bin", "SPEAKS=1"}
	if out, _ := run.CombinedOutput(); string(out) != "asked to serve\n" {
		t.Errorf("%q printed %q", said, out)
	}
}

// What a server says comes in pieces of any size, and a line of it can be without an end.
func TestLastWords(t *testing.T) {
	t.Parallel()
	for name, tc := range map[string]struct{ prints, reason, last string }{
		"nothing":                 {},
		"only empty lines":        {prints: "\n \n\n"},
		"the first error counts":  {"start\nError: one\nError: two\n", "Error: one", "Error: two"},
		"no error":                {"start\nstop\n\n", "", "stop"},
		"an error in the middle":  {"level=INFO msg=\"Error: no\"\n", "", "level=INFO msg=\"Error: no\""},
		"a fault in Go's runtime": {"fatal error: out of memory\ngoroutine 1", "fatal error: out of memory", "goroutine 1"},
		"no end of line":          {"start\nError: disk", "Error: disk", "Error: disk"},
		"letters of many bytes":   {"Error: " + strings.Repeat("語", 400), "Error: " + strings.Repeat("語", 293) + "…", "Error: " + strings.Repeat("語", 293) + "…"},
	} {
		for _, size := range []int{1, 3, 1 << 20} {
			words := &lastWords{}
			for rest := tc.prints; rest != ""; {
				n := min(size, len(rest))
				if wrote, err := words.Write([]byte(rest[:n])); wrote != n || err != nil {
					t.Fatalf("%s: wrote %d, %v", name, wrote, err)
				}
				rest = rest[n:]
			}
			if reason, last := words.said(); reason != tc.reason || last != tc.last {
				t.Errorf("%s, %d at a time: %q and %q\nwant %q and %q", name, size, reason, last, tc.reason, tc.last)
			}
		}
	}
	// It hears all that a server says for as long as that runs, and keeps little of it.
	words := &lastWords{}
	for range 1000 {
		_, _ = words.Write(make([]byte, 1<<10))
	}
	if kept := cap(words.line) + cap(words.reason) + cap(words.spoke); kept > 16*maxWords {
		t.Errorf("%d bytes are kept", kept)
	}
}
