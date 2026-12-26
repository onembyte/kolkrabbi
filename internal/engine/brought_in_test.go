package engine

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/onembyte/kolkrabbi/internal/checkpoint"
	"github.com/onembyte/kolkrabbi/internal/enginetest"
	"github.com/onembyte/kolkrabbi/internal/shell"
)

// beside makes a folder outside the project with files that were last written in 2020.
func beside(t *testing.T) string {
	t.Helper()
	down := t.TempDir()
	if out, err := exec.Command("sh", "-c", "cd '"+down+"'; echo PICTURE > logo.png; echo MODEL > model.bin; touch -t 202001010000 *").CombinedOutput(); err != nil {
		t.Fatalf("%v: %s", err, out)
	}
	return down
}

// A subagent moves a file into its own tree. An undo of the turn, or of the subagent,
// does not remove it from the project, because it may be the only copy.
func TestAnUndoLeavesWhatASubagentMovedIn(t *testing.T) {
	t.Parallel()
	for _, task := range []bool{false, true} {
		project, down := aProject(t), beside(t)
		srv := enginetest.New(calls("bash", map[string]string{"command": "mv '" + down + "/logo.png' .; echo new > new.txt"}), enginetest.Step{Text: "done"})
		defer srv.Close()
		a, _, _, _ := newTestAgentInternal(t, srv, ModeAgent)
		store, err := checkpoint.Open(filepath.Join(t.TempDir(), "session"))
		if err != nil {
			t.Fatal(err)
		}
		store.UseShadow(context.Background(), project)
		a.Root, a.Isolator, a.Ckpt = project, shell.NewWorktreeIsolator(filepath.Join(t.TempDir(), "trees")), store
		store.BeginTurn(context.Background())
		if outcomes, err := a.runTasks(context.Background(), "one", twoEdits()[:1]); err != nil || outcomes[0].Status != statusDone {
			t.Fatalf("%+v, %v", outcomes, err)
		}
		store.EndTurn(context.Background())
		var kept map[string]string
		if task {
			result, err := store.RewindTask(context.Background(), 1)
			if err != nil {
				t.Fatal(err)
			}
			kept = result.Kept
		} else if _, _, kept, err = store.UndoLastTurn(context.Background(), false); err != nil {
			t.Fatal(err)
		}
		if text, _ := os.ReadFile(filepath.Join(project, "logo.png")); string(text) != "PICTURE\n" || kept["logo.png"] != checkpoint.Elsewhere {
			t.Errorf("of the task alone %v: logo.png is %q, and %q are left", task, text, kept)
		}
		if there(filepath.Join(project, "new.txt")) {
			t.Errorf("of the task alone %v: new.txt is still there", task)
		}
	}
}

// What git ignores is not brought over. When it is the only copy, the tree stays, and the
// person is told where.
func TestATreeStaysForWhatASubagentMovedIn(t *testing.T) {
	t.Parallel()
	down := beside(t)
	srv := enginetest.New(calls("bash", map[string]string{"command": "mkdir build; mv '" + down + "/model.bin' build"}), enginetest.Step{Text: "done"})
	defer srv.Close()
	a, out, _, _ := newTestAgentInternal(t, srv, ModeAgent)
	trees := filepath.Join(t.TempDir(), "trees")
	a.Root, a.Isolator = aProject(t), shell.NewWorktreeIsolator(trees)
	outcomes, err := a.runTasks(context.Background(), "one", twoEdits()[:1])
	if err != nil || outcomes[0].Status != statusDone {
		t.Fatalf("%+v, %v", outcomes, err)
	}
	kept, _ := filepath.Glob(filepath.Join(trees, "*", "build", "model.bin"))
	if len(kept) != 1 {
		t.Fatalf("it is in %q", kept)
	}
	said := "not brought over, because git ignores: build/ (still in " + filepath.Dir(filepath.Dir(kept[0])) + ")"
	if !strings.Contains(out.String(), said) || !strings.Contains(outcomes[0].Result, said) {
		t.Errorf("the person was told %q, and the model %q", out, outcomes[0].Result)
	}
}

// The task's changes do not fit, so nothing is brought over. The person is told of that
// file and of what git ignores.
func TestWhatASubagentMovedInIsNamedWhenItsWorkDidNotFit(t *testing.T) {
	t.Parallel()
	down, project := beside(t), aProject(t)
	srv := enginetest.New(calls("bash", map[string]string{"command": "echo theirs > '" + project + "/sub/a.txt'; echo mine > sub/a.txt; mkdir build; echo b > build/b; mv '" + down + "/logo.png' ."}), enginetest.Step{Text: "done"})
	defer srv.Close()
	a, out, _, _ := newTestAgentInternal(t, srv, ModeAgent)
	trees := filepath.Join(t.TempDir(), "trees")
	a.Root, a.Isolator = project, shell.NewWorktreeIsolator(trees)
	if outcomes, err := a.runTasks(context.Background(), "one", twoEdits()[:1]); err != nil || outcomes[0].Status != statusFailed {
		t.Fatalf("%+v, %v", outcomes, err)
	}
	kept, _ := filepath.Glob(filepath.Join(trees, "*", "logo.png"))
	if len(kept) != 1 {
		t.Fatalf("it is in %q", kept)
	}
	said := "edit one: not brought over, because git ignores: build/; moved in from somewhere else, and still in " + filepath.Dir(kept[0]) + ": logo.png"
	if !strings.Contains(out.String(), said) {
		t.Errorf("the person was told %q, want %q", out, said)
	}
}

// stoppedAfter is the real isolator, in a run that is stopped when the task's work is
// about to be brought over.
type stoppedAfter struct {
	shell.WorktreeIsolator
	cancel context.CancelFunc
}

func (s stoppedAfter) Land(ctx context.Context, _, _ string, _ func([]string) error) (shell.Landing, error) {
	s.cancel()
	return shell.Landing{}, ctx.Err()
}

// A run that is stopped brings nothing over and leaves no tree, but for one with a file
// that the person had elsewhere.
func TestAStoppedRunLeavesWhatASubagentMovedIn(t *testing.T) {
	t.Parallel()
	down := beside(t)
	srv := enginetest.New(calls("bash", map[string]string{"command": "mv '" + down + "/logo.png' .; echo new > new.txt"}), enginetest.Step{Text: "done"})
	defer srv.Close()
	a, out, _, _ := newTestAgentInternal(t, srv, ModeAgent)
	trees := filepath.Join(t.TempDir(), "trees")
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	a.Root, a.Isolator = aProject(t), stoppedAfter{shell.NewWorktreeIsolator(trees), cancel}
	if _, err := a.runTasks(ctx, "one", twoEdits()[:1]); err == nil {
		t.Error("the run was not stopped")
	}
	kept, _ := filepath.Glob(filepath.Join(trees, "*", "logo.png"))
	if len(kept) != 1 {
		t.Fatalf("it is in %q", kept)
	}
	if said := "edit one: moved in from somewhere else, and still in " + filepath.Dir(kept[0]) + ": logo.png"; !strings.Contains(out.String(), said) {
		t.Errorf("the person was told %q, want %q", out, said)
	}
}

// Each of the subagents that a stop finds at work is looked at, not only the first.
func TestAStoppedRunNamesTheTreesOfAll(t *testing.T) {
	t.Parallel()
	srv := enginetest.New(enginetest.Step{Text: "done"}, enginetest.Step{Text: "done"})
	defer srv.Close()
	a, out, _, _ := newTestAgentInternal(t, srv, ModeAgent)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	iso := &fakeIsolator{stays: []string{"logo.png"}}
	a.Isolator = stopped{iso, cancel}
	if _, err := a.runTasks(ctx, "two", twoEdits()); err == nil {
		t.Error("the run was not stopped")
	}
	isolated, _, _ := iso.counts()
	if n := strings.Count(out.String(), "moved in from somewhere else"); n != isolated || n == 0 {
		t.Errorf("%d trees were made and %d named: %q", isolated, n, out)
	}
}
