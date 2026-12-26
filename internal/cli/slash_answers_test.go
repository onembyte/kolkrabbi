package cli

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/onembyte/kolkrabbi/internal/checkpoint"
	"github.com/onembyte/kolkrabbi/internal/engine"
	"github.com/onembyte/kolkrabbi/internal/provider"
)

// What a slash command says is its interface. TestEverySessionCommandIsReachable
// proves each one answers; these hold what the answers are, and which stream
// they are on.

// answersOf runs commands on one session, returning what each wrote to stdout
// and stderr and whether it ended the session.
func answersOf(t *testing.T, a *app, ag *engine.Agent) func(line string) (stdout, stderr string, ended bool) {
	t.Helper()
	var out, errOut bytes.Buffer
	a.stdout, a.stderr = &out, &errOut
	return func(line string) (string, string, bool) {
		out.Reset()
		errOut.Reset()
		ended := a.slash(context.Background(), ag, line)
		return out.String(), errOut.String(), ended
	}
}

func TestSlashCommandsAnswerInAQuietSession(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct{ line, stdout, stderr string }{
		{line: "/", stdout: "unknown command, /help for a list\n"},
		{line: "/Mode", stdout: "unknown command, /help for a list\n"},
		{line: "/mode", stdout: "mode: code (chat|code|agent)\n"},
		{line: "/mode bogus", stdout: "unknown mode \"bogus\" (chat|code|agent)\n"},
		{line: "/effort bogus", stdout: "invalid effort \"bogus\": expected low (1), medium (2), high (3), max (4), or ultra (5)\n"},
		{line: "/rate", stdout: "usage: /rate <1-5>\n"},
		{line: "/rate 9", stdout: "rating must be 1-5\n"},
		{line: "/rate 3", stdout: "nothing to rate yet\n"},
		{line: "/resume", stdout: "nothing is paused\n"},
		{line: "/resume discard", stdout: "nothing is waiting to be abandoned\n"},
		{line: "/resume junk", stdout: "usage: /resume [discard]\n"},
		{line: "/changes", stdout: "checkpointing is not enabled.\n"},
		{line: "/diff", stdout: "checkpointing is not enabled, so there is nothing to compare against.\n"},
		{line: "/undo", stderr: "undo failed: checkpointing is not enabled, so there is no file half to undo\n"},
		{line: "/undo task", stdout: "checkpointing is not enabled, so there is no subagent to take back.\n"},
		{line: "/rewind", stderr: "rewind failed: checkpointing is not enabled\n"},
		{line: "/compact", stdout: "nothing to compact yet; the recent turns are kept as they are\n"},
		{line: "/compact undo", stdout: "no compaction to undo in this session\n"},
		{line: "/agents", stdout: "the agent record lives on the session screen; run this inside a session\n"},
		{line: "/devices bogus", stderr: "devices: unknown devices command \"bogus\"\n"},
		{line: "/plans login zzz zzz", stderr: "plans error: no exact provider CLI plan \"zzz\" for zzz\n"},
		{line: "/plogin zzz zzz", stderr: "plan login error: no exact provider CLI plan \"zzz\" for zzz\n"},
		{line: "/remember", stderr: "remember error: usage: /remember [--project] <what to remember>\n"},
		{line: "/localia bogus", stderr: "localia error: " + usageLine("localia") + "\n"},
		{line: "/key a b c", stderr: "key error: " + usageLine("key") + "\n"},
		{line: "/config bogus", stderr: "config error: " + usageLine("config") + "\n"},
		{line: "/update x", stdout: "/update does not take \"x\", so nothing was done. usage: /update\n"},
		{line: "/update", stderr: "update failed: updater is not configured\n"},
		{line: "/saga", stdout: "use /saga inside your request, for example: build an ecommerce web app /saga\n"},
	} {
		t.Run(tc.line, func(t *testing.T) {
			t.Parallel()
			a, ag, _ := replFixture(t, "")
			stdout, stderr, ended := answersOf(t, a, ag)(tc.line)
			if stdout != tc.stdout || stderr != tc.stderr {
				t.Errorf("stdout %q, want %q\nstderr %q, want %q", stdout, tc.stdout, stderr, tc.stderr)
			}
			if ended {
				t.Error("it ended the session")
			}
		})
	}
}

// The row that describes a command is the row that runs it, so neither can be
// added without the other.
func TestEverySlashCommandCarriesWhatRunsIt(t *testing.T) {
	t.Parallel()
	seen := map[string]bool{}
	for _, command := range slashCommandTable {
		if command.run == nil {
			t.Errorf("/%s is listed with nothing to run", command.name)
		}
		if seen[command.name] {
			t.Errorf("/%s is listed twice, and only the first is reached", command.name)
		}
		seen[command.name] = true
	}
	for alias, name := range slashAliases {
		if !seen[name] || seen[alias] {
			t.Errorf("/%s stands for /%s, which must be listed while the alias is not", alias, name)
		}
	}
}

// changedFiles puts one turn on the session that edited one file and created
// another, and returns their paths.
func changedFiles(t *testing.T, ag *engine.Agent) (edited, created string) {
	t.Helper()
	dir := t.TempDir()
	edited, created = filepath.Join(dir, "edited.txt"), filepath.Join(dir, "created.txt")
	write := func(path, text string) {
		if err := os.WriteFile(path, []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	store, err := checkpoint.Open(filepath.Join(t.TempDir(), "ckpt"))
	if err != nil {
		t.Fatal(err)
	}
	store.BeginTurn(context.Background())
	write(edited, "before\n")
	for tool, path := range map[string]string{"edit_file": edited, "write_file": created} {
		if err := store.Record(context.Background(), tool, path); err != nil {
			t.Fatal(err)
		}
	}
	write(edited, "after\n")
	write(created, "made\n")
	store.SawAll()
	store.EndTurn(context.Background())
	ag.Ckpt = store
	ag.Sess.SetMessages([]provider.Message{{Role: "user", Content: "change them"}, {Role: "assistant", Content: "done"}})
	return edited, created
}

func TestUndoTakesBackFilesAndConversationAndSaysSo(t *testing.T) {
	t.Parallel()
	a, ag, _ := replFixture(t, "")
	edited, created := changedFiles(t, ag)
	run := answersOf(t, a, ag)

	stdout, _, _ := run("/changes")
	for _, want := range []string{"edited   " + edited + " (edit_file)\n", "created  " + created + " (write_file)\n"} {
		if !strings.Contains(stdout, want) {
			t.Errorf("/changes = %q, without %q", stdout, want)
		}
	}
	// The copies are kolk's own edits and nothing else, so nothing is said of others.
	if strings.Count(stdout, "\n") != 2 {
		t.Errorf("/changes = %q, want the two files alone", stdout)
	}
	stdout, stderr, _ := run("/undo")
	if !strings.HasPrefix(stdout, "undid the last turn: 2 messages, 2 file(s) restored:\n") ||
		!strings.Contains(stdout, "  "+edited+"\n") || !strings.Contains(stdout, "  "+created+"\n") || stderr != "" {
		t.Errorf("/undo = %q, stderr %q", stdout, stderr)
	}
	if got, _ := os.ReadFile(edited); string(got) != "before\n" {
		t.Errorf("the edited file holds %q after /undo", got)
	}
	if _, err := os.Stat(created); !os.IsNotExist(err) {
		t.Errorf("the created file is still there after /undo: %v", err)
	}
	if got := len(ag.Sess.GetMessages()); got != 0 {
		t.Errorf("%d messages are left after /undo", got)
	}
	if stdout, _, _ := run("/undo"); stdout != "nothing to undo.\n" {
		t.Errorf("a second /undo = %q", stdout)
	}
	if stdout, _, _ := run("/changes"); stdout != "no file changes recorded this session.\n" {
		t.Errorf("/changes after /undo = %q", stdout)
	}
}

func TestRewindTakesBackFilesOnlyAndSaysSo(t *testing.T) {
	t.Parallel()
	a, ag, _ := replFixture(t, "")
	edited, _ := changedFiles(t, ag)
	run := answersOf(t, a, ag)

	stdout, _, _ := run("/rewind")
	if !strings.HasPrefix(stdout, "restored:\n") || !strings.Contains(stdout, "  "+edited+"\n") ||
		!strings.Contains(stdout, "files only — the conversation still describes these edits. /undo takes the turn out of it too.") {
		t.Errorf("/rewind = %q", stdout)
	}
	if got, _ := os.ReadFile(edited); string(got) != "before\n" {
		t.Errorf("the edited file holds %q after /rewind", got)
	}
	if got := len(ag.Sess.GetMessages()); got != 2 {
		t.Errorf("%d messages are left after /rewind, want both", got)
	}
	if stdout, _, _ := run("/rewind"); stdout != "nothing to rewind.\n" {
		t.Errorf("a second /rewind = %q", stdout)
	}
	if stdout, _, _ := run("/undo"); stdout != "undid the last turn: 2 messages, no file changes.\n" {
		t.Errorf("/undo after /rewind = %q", stdout)
	}
}

// A sign-in needs the terminal and an update needs the process, so the command
// that arms one ends the session. No other command does it on their behalf.
func TestOnlyTheCommandThatArmedAHandoverEndsTheSession(t *testing.T) {
	t.Parallel()
	for name, tc := range map[string]struct {
		arm         func(*app)
		ends, stays []string
	}{
		"a sign-in": {
			arm:   func(a *app) { a.pendingLogin = &provider.Plan{Name: "Claude Max"} },
			ends:  []string{"/plans zzz", "/plogin zzz"},
			stays: []string{"/stats", "/version", "/update"},
		},
		"a restart": {
			arm:   func(a *app) { a.restartInto = "9.9.9" },
			ends:  []string{"/update"},
			stays: []string{"/update x", "/plans zzz", "/stats"},
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			a, ag, _ := replFixture(t, "")
			tc.arm(a)
			run := answersOf(t, a, ag)
			for _, line := range tc.ends {
				if _, _, ended := run(line); !ended {
					t.Errorf("%s left the session running", line)
				}
			}
			for _, line := range tc.stays {
				if _, _, ended := run(line); ended {
					t.Errorf("%s ended the session", line)
				}
			}
		})
	}
}
