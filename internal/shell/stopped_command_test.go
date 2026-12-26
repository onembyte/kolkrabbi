//go:build !windows

package shell

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
	"testing"
	"time"
)

// waitFor waits until a file is there: the command has come that far then.
func waitFor(t *testing.T, path string) {
	t.Helper()
	for end := time.Now().Add(20 * time.Second); time.Now().Before(end); time.Sleep(5 * time.Millisecond) {
		if _, err := os.Stat(path); err == nil {
			return
		}
	}
	t.Errorf("%s never came", path)
}

// stops runs a command in dir and stops it as soon as the file is there.
func stops(t *testing.T, dir, command, file string) Result {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go func() {
		waitFor(t, filepath.Join(dir, file))
		cancel()
	}()
	result, err := New().Run(ctx, Cmd{Command: command, Dir: dir})
	if err == nil || result.ExitCode != 130 {
		t.Errorf("it was not stopped: %+v, %v", result, err)
	}
	return result
}

// A program that is killed cannot clean up. Git leaves its lock then, and no other git
// works in that repository until somebody removes it.
func TestAStoppedGitLeavesNoLock(t *testing.T) {
	t.Parallel()
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git is required")
	}
	dir := t.TempDir()
	git := func(command string) {
		t.Helper()
		if result, err := New().Run(context.Background(), Cmd{Command: command, Dir: dir}); err != nil || !result.OK() {
			t.Fatalf("%s: %v %+v", command, err, result)
		}
	}
	git("git init --quiet . && echo '*.big filter=slow' > .git/info/attributes && echo b > a.big && echo n > notes.txt")
	// Git has the lock for as long as the filter takes.
	stops(t, dir, "git -c filter.slow.clean='touch begun; sleep 30; cat' add a.big", "begun")
	git("git add notes.txt")
}

// The commands for a subagent's tree work in the person's repository.
func TestAStoppedGitOfKolksOwnLeavesNoLock(t *testing.T) {
	t.Parallel()
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git is required")
	}
	dir := t.TempDir()
	if result, err := New().Run(context.Background(), Cmd{Dir: dir, Command: "git init --quiet . && echo '*.big filter=slow' > .git/info/attributes && " +
		"git config filter.slow.clean 'touch begun; sleep 30; cat' && echo b > a.big && echo n > notes.txt"}); err != nil || !result.OK() {
		t.Fatalf("%v %+v", err, result)
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go func() {
		waitFor(t, filepath.Join(dir, "begun"))
		cancel()
	}()
	if _, err := git(ctx, dir, nil, nil, "add", "a.big"); err == nil {
		t.Error("it was not stopped")
	}
	if _, err := git(context.Background(), dir, nil, nil, "add", "notes.txt"); err != nil {
		t.Error(err)
	}
}

func TestAStoppedCommandCleansUp(t *testing.T) {
	t.Parallel()
	const waits = "touch begun; while :; do sleep 0.02; done"
	for name, command := range map[string]string{
		"by itself":                 "touch lock; trap 'rm lock; exit 1' TERM; " + waits,
		"in its own time":           "touch lock; trap 'sleep 0.2; rm lock; exit 1' TERM; " + waits,
		"after the shell":           `touch lock; sh -c 'trap "sleep 0.2; rm lock; exit 1" TERM; ` + waits + `' & wait`,
		"and says that all is well": "touch lock; trap 'rm lock; exit 0' TERM; " + waits,
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			dir := t.TempDir()
			stops(t, dir, command, "begun")
			if _, err := os.Stat(filepath.Join(dir, "lock")); err == nil {
				t.Error("it had no time to clean up")
			}
		})
	}

	t.Run("when its time is over", func(t *testing.T) {
		t.Parallel()
		dir := t.TempDir()
		result, err := New().Run(context.Background(), Cmd{Dir: dir, Timeout: time.Second, Command: "touch lock; trap 'rm lock; exit 0' TERM; " + waits})
		if err != nil || !result.TimedOut || result.OK() {
			t.Errorf("it did not run out of time: %+v, %v", result, err)
		}
		if _, err := os.Stat(filepath.Join(dir, "lock")); err == nil {
			t.Error("it had no time to clean up")
		}
	})
}

// Asking is not enough for some, and nobody waits for them long.
func TestAStoppedCommandThatStaysIsKilled(t *testing.T) {
	t.Parallel()
	for name, command := range map[string]string{
		"the command itself":       `trap "" TERM; echo $$ > pid; touch begun; while :; do sleep 0.02; done`,
		"what it left running":     `sh -c 'trap "" TERM; echo $$ > pid; touch begun; while :; do sleep 0.02; done' & wait`,
		"one that cleans for ever": `trap 'while :; do sleep 0.02; done' TERM; echo $$ > pid; touch begun; while :; do sleep 0.02; done`,
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			dir := t.TempDir()
			stops(t, dir, command, "begun")
			pid := readPID(t, filepath.Join(dir, "pid"))
			if pid <= 0 {
				t.Fatal("it did not say who it is")
			}
			for end := time.Now().Add(5 * time.Second); alive(pid); time.Sleep(10 * time.Millisecond) {
				if time.Now().After(end) {
					_ = syscall.Kill(pid, syscall.SIGKILL)
					t.Fatal("it is still running")
				}
			}
		})
	}
}
