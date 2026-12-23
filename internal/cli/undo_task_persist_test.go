package cli

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/onembyte/kolkrabbi/internal/checkpoint"
	"github.com/onembyte/kolkrabbi/internal/session"
)

// /undo task appends a message telling the model what was taken back. If that
// message lives only in memory, quitting before the next autosave leaves a
// transcript on disk that still believes the edits exist -- and the next resume
// acts on files that are not there. The reconciliation is persisted at once.
func TestUndoTaskPersistsTheReconciliationMessage(t *testing.T) {
	t.Parallel()
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git is required for the shadow store")
	}
	project := t.TempDir()
	for _, args := range [][]string{
		{"init", "--quiet", "--initial-branch=main"},
		{"config", "user.email", "test@example.invalid"},
		{"config", "user.name", "Test"},
	} {
		cmd := exec.Command("git", args...)
		cmd.Dir = project
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v: %s", args, err, out)
		}
	}
	if err := os.WriteFile(filepath.Join(project, "kept.txt"), []byte("one\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{{"add", "-A"}, {"commit", "--quiet", "-m", "first"}} {
		cmd := exec.Command("git", args...)
		cmd.Dir = project
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v: %s", args, err, out)
		}
	}

	ctx := context.Background()
	a, ag, out := replFixture(t, "")
	sessDir := t.TempDir()
	sess := session.New(sessDir, "mock/model")
	ag.Sess = sess
	store, err := checkpoint.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	store.UseShadow(ctx, project)
	if store.Strategy() != checkpoint.StrategyShadow {
		t.Skipf("shadow store unavailable: %s", store.Notice())
	}
	ag.Ckpt = store
	store.BeginTurn(ctx)
	handle := store.BeginTask(ctx, "task one")
	if err := os.WriteFile(filepath.Join(project, "made.txt"), []byte("by the task\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	store.EndTask(ctx, handle)
	store.EndTurn(ctx)

	a.undoTask(ctx, ag, "1")
	if !strings.Contains(out.String(), "took back subagent 1") {
		t.Fatalf("the undo did not happen:\n%s", out)
	}
	loaded, err := session.Load(sessDir, sess.SessionID())
	if err != nil {
		t.Fatalf("the session was not on disk after /undo task: %v", err)
	}
	msgs := loaded.GetMessages()
	if len(msgs) == 0 || !strings.Contains(msgs[len(msgs)-1].Content, "took back subagent 1") {
		t.Fatalf("the reconciliation message is not in the saved session: %+v", msgs)
	}
}

// The whole turn goes with the undo after `/undo task`, in the files and in the
// conversation, and what was told of an earlier turn's subagent stays.
func TestUndoAfterUndoTaskNamesOnlyWhatItPutBack(t *testing.T) {
	t.Parallel()
	for command, want := range map[string]string{
		"/undo":       "undid the last turn: 3 messages, 1 file(s) restored:\n  main.txt\n",
		"/undo all":   "undid the last turn: 3 messages, 1 file(s) restored:\n  main.txt\n",
		"/rewind":     "restored:\n  main.txt\n",
		"/rewind all": "restored:\n  main.txt\n",
	} {
		run, store, project, ag := repositoryAgent(t)
		ag.Sess.SetMessages(twoTurns())
		store.BeginTurn(context.Background())
		task := store.BeginTask(context.Background(), "one")
		put(t, project, "kept.txt", "by the task\n")
		store.EndTask(context.Background(), task)
		put(t, project, "main.txt", "by the turn\n")
		store.EndTurn(context.Background())
		if stdout, stderr, _ := run("/undo task 1"); !strings.Contains(stdout, "  kept.txt\n") || stderr != "" {
			t.Fatalf("/undo task 1 = %q, stderr %q", stdout, stderr)
		}
		if stdout, stderr, _ := run(command); !strings.HasPrefix(stdout, want) || strings.Contains(stdout, "kept.txt") || stderr != "" {
			t.Errorf("%s = %q, want %q; stderr %q", command, stdout, want, stderr)
		}
		onDisk(t, project, map[string]string{"kept.txt": "one\n", "main.txt": ""})
	}
}

func TestUndoAfterUndoTaskTakesTheWholeTurn(t *testing.T) {
	t.Parallel()
	run, store, project, ag := repositoryAgent(t)
	ctx := context.Background()
	ag.Sess.SetMessages(twoTurns())
	for _, name := range []string{"one", "two"} {
		store.BeginTurn(ctx)
		task := store.BeginTask(ctx, name)
		put(t, project, name+".txt", "by the task\n")
		store.EndTask(ctx, task)
		put(t, project, name+"-main.txt", "by the turn\n")
		store.EndTurn(ctx)
	}
	for _, step := range []struct{ line, want string }{
		{"/undo task 2", "took back subagent 2 (two), 1 file(s) restored:\n  two.txt\n"},
		{"/undo task 1", "took back subagent 1 (one), 1 file(s) restored:\n  one.txt\n"},
		{"/undo", "undid the last turn: 3 messages, 1 file(s) restored:\n  two-main.txt\n"},
	} {
		if stdout, stderr, _ := run(step.line); stdout != step.want || stderr != "" {
			t.Errorf("%s = %q, want %q; stderr %q", step.line, stdout, step.want, stderr)
		}
	}
	if said := lastSaid(ag); !strings.HasPrefix(said, "I took back subagent 1 (one)") {
		t.Errorf("the conversation ends with %q", said)
	}
	onDisk(t, project, map[string]string{"one.txt": "", "one-main.txt": "by the turn\n", "two.txt": "", "two-main.txt": ""})
	if stdout, _, _ := run("/undo"); stdout != "undid the last turn: 3 messages, 1 file(s) restored:\n  one-main.txt\n" || lastSaid(ag) != "" {
		t.Errorf("one more /undo = %q, and the conversation ends with %q", stdout, lastSaid(ag))
	}
}
