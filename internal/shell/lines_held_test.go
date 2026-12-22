//go:build !windows

package shell

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
)

// A vendor's program can leave something running that keeps its output open: a
// server its tool started, say. The vendor has answered and left, and the end
// of its output never comes. These tests hold what RunLines does then.

// heldBound is far past the drain and far short of the holder's own life, so a
// run that passes it was waiting for the holder.
const heldBound = 6 * time.Second

// holder is a process outside the child's group, where no signal of kolk's
// reaches it. It says "held" when it got there, then runs body.
func holder(t *testing.T, body string) string {
	t.Helper()
	if _, err := exec.LookPath("python3"); err != nil {
		t.Skip("python3 is the portable way to setsid a grandchild")
	}
	// "3<&0 <&3" gives it the child's own stdin; a background job in sh is
	// otherwise given /dev/null.
	return `python3 -c "
import os,sys,time
os.setsid()
print('held', os.getpid(), flush=True)
` + body + `" 3<&0 <&3 & `
}

// gone waits for a process to end, and stops it when the test is over.
func gone(t *testing.T, pid int) bool {
	t.Helper()
	t.Cleanup(func() { _ = syscall.Kill(pid, syscall.SIGKILL) })
	for deadline := time.Now().Add(3 * time.Second); time.Now().Before(deadline); time.Sleep(20 * time.Millisecond) {
		if syscall.Kill(pid, 0) != nil {
			return true
		}
	}
	return false
}

func pidIn(t *testing.T, line, before string) int {
	t.Helper()
	pid, err := strconv.Atoi(strings.TrimSpace(strings.TrimPrefix(line, before)))
	if err != nil {
		t.Fatal(err)
	}
	return pid
}

type heldRun struct {
	lines []string
	err   error
	took  time.Duration
}

// runHeld runs a shell script through RunLines and fails when it does not come
// back. onLine may be nil.
func runHeld(t *testing.T, ctx context.Context, script, stdin string, onLine func(string)) heldRun {
	t.Helper()
	done := make(chan heldRun, 1)
	start := time.Now()
	go func() {
		var got heldRun
		got.err = RunLines(ctx, "sh", []string{"-c", script}, strings.NewReader(stdin), func(line []byte) error {
			got.lines = append(got.lines, string(line))
			if onLine != nil {
				onLine(string(line))
			}
			return nil
		})
		got.took = time.Since(start)
		done <- got
	}()
	select {
	case got := <-done:
		return got
	case <-time.After(heldBound):
		t.Fatal("RunLines is still waiting for output that something else keeps open")
		return heldRun{}
	}
}

func TestAFinishedRunDoesNotWaitForWhatItLeftRunning(t *testing.T) {
	t.Parallel()
	script := "read go; " + holder(t, "time.sleep(20)") + "echo answer; exit 0"
	got := runHeld(t, context.Background(), script, "go\n", nil)
	if got.err != nil {
		t.Fatalf("a child that left with 0 did its work, whatever it left running: %v", got.err)
	}
	if !strings.Contains(strings.Join(got.lines, ","), "answer") {
		t.Fatalf("lines = %q, the answer is missing", got.lines)
	}
}

func TestAFailedRunSaysWhyThoughItsOutputIsHeldOpen(t *testing.T) {
	t.Parallel()
	script := holder(t, "time.sleep(20)") + "echo 'no such model' >&2; exit 3"
	got := runHeld(t, context.Background(), script, "", nil)
	if got.err == nil || !strings.Contains(got.err.Error(), "no such model") || !strings.Contains(got.err.Error(), "exit status 3") {
		t.Fatalf("error = %v, want what the child said and its exit status", got.err)
	}
}

func TestACancelledRunComesBackThoughItsOutputIsHeldOpen(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	script := holder(t, "time.sleep(20)") + "wait"
	got := runHeld(t, ctx, script, "", func(line string) {
		if strings.HasPrefix(line, "held ") {
			cancel()
		}
	})
	if got.err == nil {
		t.Fatal("a cancelled run was reported as finished")
	}
}

// What kolk is waiting for is the child's own output. Reading it slowly is not
// waiting, and must not cost any of it.
func TestASlowReaderLosesNothingOfAHeldRun(t *testing.T) {
	t.Parallel()
	script := holder(t, "time.sleep(20)") + "i=0; while [ $i -lt 48 ]; do echo line$i; i=$((i+1)); done"
	got := runHeld(t, context.Background(), script, "", func(string) { time.Sleep(25 * time.Millisecond) })
	if got.err != nil {
		t.Fatal(got.err)
	}
	all := strings.Join(got.lines, ",")
	for i := range 48 {
		if !strings.Contains(all+",", fmt.Sprintf("line%d,", i)) {
			t.Fatalf("lines = %q, line%d was dropped", got.lines, i)
		}
	}
}

// The last of the output may be written by a process the child started, a
// moment after the child itself has left.
func TestWhatArrivesJustAfterTheChildLeftIsRead(t *testing.T) {
	t.Parallel()
	got := runHeld(t, context.Background(), "(sleep 0.15; echo late) & exit 0", "", nil)
	if got.err != nil || strings.Join(got.lines, ",") != "late" {
		t.Fatalf("lines = %q, error = %v", got.lines, got.err)
	}
	got = runHeld(t, context.Background(), "(exec >&-; sleep 0.15; echo why >&2) & exit 3", "", nil)
	if got.err == nil || !strings.Contains(got.err.Error(), "why") {
		t.Fatalf("error = %v, want what was said last", got.err)
	}
}

// All of that is for output something keeps open. A run whose output ends with
// it is over at once. One of five, because a busy machine can be slow.
func TestAnOrdinaryRunIsNotMadeToWait(t *testing.T) {
	t.Parallel()
	for range 5 {
		if got := runHeld(t, context.Background(), "echo answer", "", nil); got.took < outputDrainTimeout/2 {
			return
		}
	}
	t.Fatalf("five runs that left nothing behind each took more than %s", outputDrainTimeout/2)
}

func TestThePromptIsReadToItsEnd(t *testing.T) {
	t.Parallel()
	got := runHeld(t, context.Background(), "cat; echo end", "one\ntwo\n", nil)
	if got.err != nil || strings.Join(got.lines, ",") != "one,two,end" {
		t.Fatalf("lines = %q, error = %v", got.lines, got.err)
	}
}

// A server left behind may go on writing. It is not the child's answer, and it
// must not keep the run open, slowly or fast.
func TestOutputThatIsNotTheChildsDoesNotKeepARunOpen(t *testing.T) {
	t.Parallel()
	for name, body := range map[string]string{
		"slowly": "\nfor _ in range(400):\n    print('tick', flush=True); time.sleep(0.05)",
		"fast":   "\nend=time.time()+20\nwhile time.time()<end: sys.stdout.write('tick\\n'*200)",
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			got := runHeld(t, context.Background(), holder(t, body)+"echo answer", "", nil)
			if got.err != nil {
				t.Fatal(got.err)
			}
		})
	}
}

// A prompt the child did not read to its end is more than the pipe holds, and
// what the child left running keeps that pipe open too.
func TestAnUnreadPromptDoesNotKeepARunOpen(t *testing.T) {
	t.Parallel()
	script := holder(t, "time.sleep(20)") + "echo answer; exit 0"
	got := runHeld(t, context.Background(), script, strings.Repeat("prompt ", 100_000), nil)
	if got.err != nil {
		t.Fatal(got.err)
	}
}

// A vendor answers an interrupt by ending its turn, which takes a moment, and
// its last words carry what the turn cost.
func TestACancelledRunIsGivenTimeToEndItsTurn(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	script := "trap 'sleep 1.2; echo result; exit 0' INT; echo ready; while :; do sleep 0.05; done"
	got := runHeld(t, ctx, script, "", func(line string) {
		if line == "ready" {
			cancel()
		}
	})
	if strings.Join(got.lines, ",") != "ready,result" {
		t.Fatalf("lines = %q: the child was cut off before it ended its turn", got.lines)
	}
}

// A cancelled run leaves nothing of its group behind, also what ignores the
// interrupt and holds none of kolk's pipes.
func TestACancelledRunLeavesNothingOfItsGroupRunning(t *testing.T) {
	t.Parallel()
	pidFile := filepath.Join(t.TempDir(), "pid")
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	// It says "ready" once it ignores the interrupt, and lets go of the output.
	script := fmt.Sprintf(`sh -c 'trap "" INT; echo $$ > %s; echo ready; exec sleep 30 >/dev/null 2>&1' & wait`, pidFile)
	runHeld(t, ctx, script, "", func(line string) {
		if line == "ready" {
			cancel()
		}
	})
	raw, err := os.ReadFile(pidFile)
	if err != nil {
		t.Fatal(err)
	}
	if pid := pidIn(t, string(raw), ""); !gone(t, pid) {
		t.Fatalf("process %d outlived the run that was cancelled", pid)
	}
}

// When a line cannot be used the run is over: the child is stopped, and what
// holds its output open does not hold the run.
func TestARunWhoseOutputIsRefusedStopsItsChild(t *testing.T) {
	t.Parallel()
	refused := errors.New("not a line I know")
	var child int
	var held bool
	done := make(chan error, 1)
	go func() {
		script := holder(t, "time.sleep(20)") + "echo child $$; exec sleep 30"
		done <- RunLines(context.Background(), "sh", []string{"-c", script}, nil, func(line []byte) error {
			// Not before both are there: the kill must find the holder outside.
			if strings.HasPrefix(string(line), "child ") {
				child = pidIn(t, string(line), "child ")
			} else {
				held = true
			}
			if held && child != 0 {
				return refused
			}
			return nil
		})
	}()
	select {
	case err := <-done:
		if !errors.Is(err, refused) {
			t.Fatalf("error = %v, want the refusal", err)
		}
	case <-time.After(heldBound):
		t.Fatal("RunLines is still waiting for a run it refused")
	}
	if !gone(t, child) {
		t.Fatalf("the child, process %d, is still running", child)
	}
}

// The run gives its end of the output up, so nothing of kolk's goes on reading
// it, and whoever writes to it learns that nobody does.
func TestARunLetsGoOfAnOutputThatIsHeldOpen(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	cmd := exec.CommandContext(ctx, "sh", "-c", holder(t, "time.sleep(20)")+"echo answer")
	child, err := startLinesChild(cmd, nil, &capture{limit: maxCapture})
	if err != nil {
		t.Fatal(err)
	}
	if err := child.deliver(func([]byte) error { return nil }); err != nil {
		t.Fatal(err)
	}
	if !child.held {
		t.Fatal("the output was given up and not noted as held open")
	}
	if _, err := child.finish(ctx); err != nil {
		t.Fatal(err)
	}
	ended := make(chan struct{})
	go func() {
		defer close(ended)
		for range child.lines {
		}
	}()
	select {
	case <-ended:
	case <-time.After(3 * time.Second):
		t.Fatal("the run is over and its output is still being read")
	}
}

// Without a cancel, what the child started on purpose is left alone.
func TestAFinishedRunLeavesItsBackgroundWorkRunning(t *testing.T) {
	t.Parallel()
	file := filepath.Join(t.TempDir(), "done")
	got := runHeld(t, context.Background(), fmt.Sprintf("(sleep 0.3; echo done > %s) >/dev/null 2>&1 &", file), "", nil)
	if got.err != nil {
		t.Fatal(got.err)
	}
	for deadline := time.Now().Add(5 * time.Second); time.Now().Before(deadline); time.Sleep(20 * time.Millisecond) {
		if raw, _ := os.ReadFile(file); string(raw) == "done\n" {
			return
		}
	}
	t.Fatal("the background work of a finished run was stopped")
}
