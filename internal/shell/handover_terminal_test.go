//go:build darwin || linux

package shell

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/onembyte/kolkrabbi/internal/term"
)

// TestStandInForASession is no test. It is what others run on a terminal of its own: a
// session that hands it to a program that signs in, and that Ctrl-C stops.
func TestStandInForASession(t *testing.T) {
	script := os.Getenv("KOLK_SIGNS_IN_WITH")
	if script == "" {
		t.Skip("a program that other tests run")
	}
	settings := func() string {
		stty := exec.Command("stty", "-g")
		stty.Stdin = os.Stdin
		out, err := stty.Output()
		if err != nil {
			t.Fatal(err)
		}
		return string(out)
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	before := settings()
	err := Handover(ctx, "sh", []string{"-c", script}, "")
	if after := settings(); after != before {
		fmt.Println("THE TERMINAL IS NOT AS IT WAS")
	}
	fmt.Println("the session goes on:", err)
}

// signsIn runs such a session in dir, presses Ctrl-C once the program has begun if it is to,
// and returns what the terminal showed.
func signsIn(t *testing.T, dir, script string, interrupt bool) string {
	t.Helper()
	pty, err := term.OpenPTY(100, 30)
	if err != nil {
		t.Skipf("no terminal here: %v", err)
	}
	defer func() { _ = pty.Close() }()
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	session := commandOnPTY(ctx, os.Args[0], []string{"-test.run=^TestStandInForASession$"}, pty.Slave)
	session.Dir = dir
	session.Env = append(os.Environ(), "KOLK_SIGNS_IN_WITH="+script)
	if err := session.Start(); err != nil {
		t.Fatal(err)
	}
	// The slave stays open here: closed, a Mac forgets how the terminal was set.
	var shown bytes.Buffer
	read := make(chan struct{})
	master := pty.Master
	go func() {
		defer close(read)
		_, _ = io.Copy(&shown, master)
	}()
	if interrupt {
		waitFor(t, filepath.Join(dir, "begun"))
		if _, err := master.Write([]byte{3}); err != nil {
			t.Error(err)
		}
	}
	if err := session.Wait(); err != nil {
		t.Errorf("the session: %v", err)
	}
	_ = pty.Slave.Close()
	pty.Slave = nil
	select {
	case <-read:
	case <-time.After(5 * time.Second):
		_ = master.Close()
		<-read
	}
	return shown.String()
}

// Ctrl-C reaches the program that signs in as well as kolk, so it is on its way out already.
// Killed at once it leaves its lock, and the terminal as it had set it.
func TestAStoppedSignInCleansUp(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	shown := signsIn(t, dir, `stty -echo; touch lock; trap 'sleep 0.2; rm lock; stty echo; echo it is over; exit 130' INT; `+serves, true)
	if _, err := os.Stat(filepath.Join(dir, "lock")); err == nil {
		t.Error("it had no time to clean up")
	}
	if !strings.Contains(shown, "it is over") || !strings.Contains(shown, "the session goes on: sh login") || strings.Contains(shown, "NOT AS IT WAS") {
		t.Errorf("shown: %q", shown)
	}
}

// One that does not leave is killed, and cannot put the terminal back.
func TestASignInThatStaysIsKilled(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	shown := signsIn(t, dir, `stty -echo; trap "" INT; echo $$ > pid; `+serves, true)
	if pid := readPID(t, filepath.Join(dir, "pid")); pid <= 0 || syscall.Kill(pid, 0) == nil && !gone(t, pid) {
		t.Errorf("%d is still running", pid)
	}
	if !strings.Contains(shown, "the session goes on: sh login") || strings.Contains(shown, "NOT AS IT WAS") {
		t.Errorf("shown: %q", shown)
	}
}

// A program that crashes leaves the terminal as it had set it. In raw mode the line that is
// typed next never ends, so the session could not be used any more.
func TestASignInThatCrashedLeavesTheTerminalAsItWas(t *testing.T) {
	t.Parallel()
	for name, script := range map[string]string{
		"a crash":          "stty raw -echo; kill -KILL $$",
		"an error":         "stty raw -echo; exit 3",
		"it says all well": "stty -echo",
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			if shown := signsIn(t, t.TempDir(), script, false); !strings.Contains(shown, "the session goes on:") || strings.Contains(shown, "NOT AS IT WAS") {
				t.Errorf("shown: %q", shown)
			}
		})
	}
}

// The same for the program that signs in inside of a session, on a terminal that kolk made.
func TestAStoppedSignInOnATerminalOfItsOwnCleansUp(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go func() {
		waitFor(t, filepath.Join(dir, "begun"))
		cancel()
	}()
	var out bytes.Buffer
	err := RunInSession(ctx, "sh", []string{"-c", `cd '` + dir + `'; touch lock; trap 'sleep 0.2; rm lock; exit 1' TERM; ` + serves}, strings.NewReader(""), &out, 80, 24)
	if err == nil {
		t.Error("it was not stopped")
	}
	if _, err := os.Stat(filepath.Join(dir, "lock")); err == nil {
		t.Error("it had no time to clean up")
	}
}
