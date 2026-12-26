package engine

import (
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/onembyte/kolkrabbi/internal/enginetest"
	"github.com/onembyte/kolkrabbi/internal/provider"
	"github.com/onembyte/kolkrabbi/internal/shell"
)

// endingCheckpointer keeps what it knows when a turn ends, as a store does.
type endingCheckpointer struct {
	enginetest.FakeCheckpointer
	kept []int
}

func (c *endingCheckpointer) EndTurn(context.Context) { c.kept = slices.Clone(c.Seen) }

// A store that has no snapshot of a turn can only be told whether something else than its
// own copies may have changed a file.
func TestTheStoreIsToldWhenATurnHidesNothing(t *testing.T) {
	t.Parallel()
	started := []provider.ProgressEvent{{Kind: provider.ProgressToolStarted, Name: "Edit"}}
	project := t.TempDir()
	file := filepath.Join(project, "a.txt") // a relative name is read from where the test runs
	for name, c := range map[string]struct {
		does  enginetest.Step
		tells []provider.ProgressEvent // what a vendor's program reports, which answers then
		hook  bool
		extra bool
		saw   bool
	}{
		"a question":              {does: enginetest.Step{Text: "yes"}, saw: true},
		"an edit of kolk's":       {does: calls("write_file", map[string]string{"path": file, "content": "a"}), saw: true},
		"a look at a file":        {does: calls("list_dir", map[string]string{"path": project}), saw: true},
		"a command":               {does: calls("bash", map[string]string{"command": "true"})},
		"an edit with a hook":     {does: calls("write_file", map[string]string{"path": file, "content": "a"}), hook: true},
		"a look with a hook":      {does: calls("list_dir", map[string]string{"path": project}), hook: true, saw: true},
		"a tool of a server's":    {does: calls("github__create_issue", map[string]string{"title": "x"}), extra: true},
		"a vendor that only says": {tells: []provider.ProgressEvent{{Kind: provider.ProgressMessage}}, saw: true},
		"a vendor's own tool":     {tells: started},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			done := enginetest.Step{Text: "done"}
			srv := enginetest.New(c.does, done, done, done, done, done)
			defer srv.Close()
			store := &endingCheckpointer{}
			a := New(Options{Client: provider.NewCompatibleClient(srv.URL), Mode: ModeCode, Model: "m", Root: project, Ckpt: store,
				Permission: PermissionFullAuto, Out: io.Discard, Sess: enginetest.NewFakeSession("s", "m")})
			if c.hook {
				a.PostWrite = func(string, string) {}
			}
			if c.extra {
				a.ExtraTools = &fakeExtra{}
			}
			if c.tells != nil {
				a.SetSessionBackend(toolEventBackend{events: c.tells})
			}
			if err := a.RunTurn(context.Background(), "go on"); err != nil {
				t.Fatal(err)
			}
			if c.does.ToolCalls != nil && c.does.ToolCalls[0].Function.Name == "write_file" && (!there(file) || len(store.Recorded) != 1) {
				t.Errorf("the file was not written: %q", store.Recorded)
			}
			if got := slices.Contains(store.kept, 1); got != c.saw {
				t.Errorf("told %v, want %v", got, c.saw)
			}
			// What ran in one turn says nothing of the next.
			a.SetSessionBackend(toolEventBackend{})
			if err := a.RunTurn(context.Background(), "and now"); err != nil {
				t.Fatal(err)
			}
			if !slices.Contains(store.kept, 2) {
				t.Error("it is not told of the turn after it")
			}
		})
	}
}

// What a subagent did in a tree of its own is written to the person's files by git. They
// are recorded before that, but for a link, which has no text to keep.
func TestWhatASubagentLandsIsRecorded(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		does   enginetest.Step
		lands  string
		unseen bool
	}{
		{does: calls("write_file", map[string]string{"path": "sub/a.txt", "content": "by a subagent"}), lands: "sub/a.txt"},
		{does: calls("bash", map[string]string{"command": "ln -s sub/a.txt new"}), unseen: true},
	} {
		srv := enginetest.New(c.does, enginetest.Step{Text: "done"})
		defer srv.Close()
		a, _, _, _ := newTestAgentInternal(t, srv, ModeAgent)
		store := &enginetest.FakeCheckpointer{}
		a.Root, a.Ckpt = aProject(t), store
		a.Isolator = watched{shell.NewWorktreeIsolator(filepath.Join(t.TempDir(), "trees")), func(string, string) {
			a.ranUnseen.Store(false) // a command is noted when it runs
		}}
		if outcomes, err := a.runTasks(context.Background(), "one file", twoEdits()[:1]); err != nil || outcomes[0].Status != statusDone {
			t.Fatalf("%+v, %v", outcomes, err)
		}
		var want []string
		if c.lands != "" {
			want = []string{"subagent:" + filepath.Join(a.Root, filepath.FromSlash(c.lands))}
		}
		if !slices.Equal(store.Recorded, want) || a.ranUnseen.Load() != c.unseen {
			t.Errorf("recorded %q, noted %v; want %q, %v", store.Recorded, a.ranUnseen.Load(), want, c.unseen)
		}
	}
}

// A person's file is not written over when there can be no copy of it.
func TestASubagentsWorkDoesNotLandWithoutACopy(t *testing.T) {
	t.Parallel()
	srv := enginetest.New(calls("write_file", map[string]string{"path": "sub/a.txt", "content": "by a subagent"}), enginetest.Step{Text: "done"})
	defer srv.Close()
	a, _, _, _ := newTestAgentInternal(t, srv, ModeAgent)
	a.Root, a.Ckpt = aProject(t), &enginetest.FakeCheckpointer{RecordErr: errors.New("the disk is full")}
	a.Isolator = shell.NewWorktreeIsolator(filepath.Join(t.TempDir(), "trees"))
	outcomes, err := a.runTasks(context.Background(), "one file", twoEdits()[:1])
	if err != nil || outcomes[0].Status != statusFailed || !strings.Contains(outcomes[0].Reason, "the disk is full") {
		t.Errorf("%+v, %v", outcomes, err)
	}
	if text, err := os.ReadFile(filepath.Join(a.Root, "sub", "a.txt")); err != nil || string(text) != "a\n" {
		t.Errorf("the person has %q, %v", text, err)
	}
}

// The answer is for the turn that goes, and is asked for while that is still there.
func TestUndoAndRewindPassOnWhatNobodySaw(t *testing.T) {
	t.Parallel()
	for _, unseen := range []bool{true, false} {
		a := undoFixture(t, &fakeCheckpointer{unseen: unseen}, conversation()...)
		if result, err := a.Undo(context.Background(), false); err != nil || result.Unseen != unseen {
			t.Errorf("undo: %v, %v, want %v", result.Unseen, err, unseen)
		}
		if result, err := a.Rewind(context.Background(), false); err != nil || result.Unseen != unseen {
			t.Errorf("rewind: %v, %v, want %v", result.Unseen, err, unseen)
		}
	}
	// One that finishes another has the files of a turn that is gone already.
	a := undoFixture(t, &fakeCheckpointer{unseen: true, left: true}, conversation()...)
	if result, err := a.Undo(context.Background(), true); err != nil || result.Unseen {
		t.Errorf("finished: %v, %v", result.Unseen, err)
	}
}
