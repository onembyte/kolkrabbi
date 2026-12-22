package cli

import (
	"bufio"
	"context"
	"io"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/onembyte/kolkrabbi/internal/continuity"
	"github.com/onembyte/kolkrabbi/internal/engine"
)

// Words a command does not know are a request it did not understand. Ignoring
// them did something else instead: `/undo tsk 2` took back the whole turn, and
// `/full-auto off` turned full-auto on.
func TestACommandDoesNothingWithWordsItDoesNotKnow(t *testing.T) {
	t.Parallel()
	lines := []string{
		"/undo tasks", "/undo task2", "/undo tsk 2", "/undo all of it", "/undo 2", "/undo last file",
		"/compact status", "/compact undo it", "/plan fix the login", "/plan of",
		"/full-auto off", "/rewind edited.txt", "/rewind all edited.txt", "/new fix the login",
	}
	// Every command that takes nothing, those added later included. /help is for
	// someone who does not know the commands yet, so it answers whatever they add.
	for _, command := range slashCommandTable {
		if command.args == "" && command.name != "help" {
			lines = append(lines, "/"+command.name+" something else")
		}
	}
	for _, line := range lines {
		t.Run(line, func(t *testing.T) {
			t.Parallel()
			a, ag, _ := replFixture(t, "")
			ag.Permission = engine.PermissionAsk
			edited, created := changedFiles(t, ag)
			session := ag.Sess.SessionID()

			stdout, stderr, ended := answersOf(t, a, ag)(line)

			name, words, _ := strings.Cut(strings.TrimPrefix(line, "/"), " ")
			usage := map[string]string{"undo": " [task <n> | all]", "rewind": " [all]", "compact": " [undo]", "plan": " [off]"}[name]
			want := "/" + name + " does not take \"" + words + "\", so nothing was done. usage: /" + name + usage + "\n"
			if stdout != want || stderr != "" {
				t.Errorf("stdout %q, want %q\nstderr %q", stdout, want, stderr)
			}
			if got, _ := os.ReadFile(edited); string(got) != "after\n" {
				t.Errorf("the edited file holds %q", got)
			}
			if _, err := os.Stat(created); err != nil {
				t.Errorf("the created file: %v", err)
			}
			if got := len(ag.Sess.GetMessages()); got != 2 {
				t.Errorf("the conversation has %d messages, want the 2 it had", got)
			}
			if ended || ag.Sess.SessionID() != session || ag.Permission != engine.PermissionAsk || a.inPlanMode() {
				t.Errorf("ended %v, session changed %v, permission %s, plan mode %v", ended, ag.Sess.SessionID() != session, ag.Permission, a.inPlanMode())
			}
		})
	}
}

// What did work before still does.
func TestTheWordsACommandKnowsStillWork(t *testing.T) {
	t.Parallel()
	for line, want := range map[string]string{
		"/help undo":    "/undo",
		"/undo task":    "no subagent in this session has a snapshot to take back.\n",
		"/undo  task  ": "no subagent in this session has a snapshot to take back.\n",
		"/undo All":     "2 file(s) restored:\n",
		"/rewind  all ": "restored:\n",
		"/compact undo": "no compaction to undo in this session\n",
		"/plan on":      "plan mode: reading only.",
		"/plan OFF":     "not in plan mode.\n",
		"/plan done":    "not in plan mode.\n",
	} {
		t.Run(line, func(t *testing.T) {
			t.Parallel()
			a, ag, _ := replFixture(t, "")
			changedFiles(t, ag)
			if stdout, stderr, _ := answersOf(t, a, ag)(line); !strings.Contains(stdout, want) || stderr != "" {
				t.Errorf("stdout %q, want %q in it\nstderr %q", stdout, want, stderr)
			}
		})
	}
	a, ag, _ := replFixture(t, "")
	changedFiles(t, ag)
	if _, stderr, _ := answersOf(t, a, ag)("/undo task one two"); stderr != "`/undo task <n>` takes a subagent number, not \"one two\".\n" {
		t.Errorf("/undo task one two: stderr %q, want it to ask for a number", stderr)
	}
}

// secondRead says whether the watcher was still there when the prompt came back
// for more, which is after it has answered the first lines.
type secondRead struct {
	entered, canceled <-chan struct{}
	lines             string
	reads             int
	stopped           bool
}

func (r *secondRead) Read(p []byte) (int, error) {
	if r.reads++; r.reads == 1 {
		<-r.entered
		return copy(p, r.lines), nil
	}
	select {
	case <-r.canceled:
		r.stopped = true
	default:
	}
	return 0, io.EOF
}

// The prompt stops the wait for a paused turn before it runs /exit or /new. One
// that is refused leaves the session as it was, so the wait goes on too.
func TestARefusedExitOrNewLeavesThePausedTurnWaiting(t *testing.T) {
	t.Parallel()
	for line, stops := range map[string]bool{"/exit now": false, "/quit now": false, "/new thing": false, "/clear all": false, "/new": true} {
		t.Run(line, func(t *testing.T) {
			t.Parallel()
			a, ag, _ := replFixture(t, "")
			defer ag.Close()
			entered, canceled := make(chan struct{}), make(chan struct{})
			ag.Sess.SetPaused(&continuity.Pause{Kind: "endpoint_capacity", Since: time.Now(), ResetAt: time.Now().Add(time.Hour), PendingTurn: "waiting task"})
			ag.ResumeWait = func(ctx context.Context, _ time.Duration) error {
				close(entered)
				<-ctx.Done()
				close(canceled)
				return ctx.Err()
			}
			reader := &secondRead{entered: entered, canceled: canceled, lines: line + "\n"}
			a.in = bufio.NewReader(reader)
			if err := a.repl(context.Background(), ag); err != nil {
				t.Fatal(err)
			}
			if reader.reads != 2 || reader.stopped != stops {
				t.Errorf("read %d times, the wait stopped: %v, want %v", reader.reads, reader.stopped, stops)
			}
		})
	}
}
