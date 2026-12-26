package engine

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/onembyte/kolkrabbi/internal/enginetest"
	"github.com/onembyte/kolkrabbi/internal/provider"
)

// fakeCheckpointer stands in for the file half of an undo.
type fakeCheckpointer struct {
	restored []string
	parted   []string
	kept     map[string]string
	err      error
	calls    int
	all      bool // what the last rewind was asked
	left     bool // an undo before it left files
	undone   int  // how many of the calls were for the conversation's turn
	tasks    []int
	unseen   bool // the turn that is still there has no snapshot
}

// LastTurnTasks is about the turn that is still there: after the undo it is another.
func (f *fakeCheckpointer) LastTurnTasks() []int {
	if f.calls > 0 {
		return nil
	}
	return f.tasks
}

func (f *fakeCheckpointer) BeginTurn(context.Context)                         {}
func (f *fakeCheckpointer) ResumeTurn(context.Context)                        {}
func (f *fakeCheckpointer) EndTurn(context.Context)                           {}
func (f *fakeCheckpointer) Notice() string                                    { return "" }
func (f *fakeCheckpointer) Record(_ context.Context, tool, path string) error { return nil }

// Per-task snapshots are orchestration's business; undo takes back whole turns
// and never consults them.
func (f *fakeCheckpointer) BeginTask(context.Context, string) int { return -1 }
func (f *fakeCheckpointer) EndTask(context.Context, int)          {}
func (f *fakeCheckpointer) RewindLastTurn(_ context.Context, all bool) (restored, parted []string, kept map[string]string, err error) {
	f.calls++
	f.all = all
	return f.restored, f.parted, f.kept, f.err
}
func (f *fakeCheckpointer) NextRewind(context.Context, bool) (after int, found, unseen bool) {
	return 0, len(f.restored) > 0, f.unseen
}
func (f *fakeCheckpointer) SawAll()              {}
func (f *fakeCheckpointer) LastTurnUnseen() bool { return f.unseen && f.calls == 0 }
func (f *fakeCheckpointer) UndoLastTurn(ctx context.Context, all bool) (restored, parted []string, kept map[string]string, err error) {
	f.undone++
	return f.RewindLastTurn(ctx, all)
}
func (f *fakeCheckpointer) Unfinished() bool { return f.left }

func undoFixture(t *testing.T, ckpt Checkpointer, messages ...provider.Message) *Agent {
	t.Helper()
	sess := enginetest.NewFakeSession("s", "mock/model")
	for _, m := range messages {
		sess.AppendMessage(m)
	}
	return &Agent{Options: Options{Sess: sess, Ckpt: ckpt}}
}

func conversation() []provider.Message {
	return []provider.Message{
		{Role: "system", Content: "you are kolk"},
		{Role: "user", Content: "first question"},
		{Role: "assistant", Content: "first answer"},
		{Role: "user", Content: "second question"},
		{Role: "assistant", Content: "", ToolCalls: []provider.ToolCall{{ID: "t1"}}},
		{Role: "tool", ToolCallID: "t1", Content: "edited a.go"},
		{Role: "assistant", Content: "second answer"},
	}
}

func TestUndoTakesBackBothTheFilesAndTheConversation(t *testing.T) {
	t.Parallel()
	ckpt := &fakeCheckpointer{restored: []string{"a.go"}}
	agent := undoFixture(t, ckpt, conversation()...)

	result, err := agent.Undo(context.Background(), false)
	if err != nil {
		t.Fatalf("undo: %v", err)
	}

	if len(result.Files) != 1 || result.Files[0] != "a.go" {
		t.Fatalf("files = %v", result.Files)
	}
	// Restoring the tree while the model still believes it made those edits is
	// a divergence the user cannot see and the model cannot detect.
	left := agent.Sess.GetMessages()
	if len(left) != 3 {
		t.Fatalf("left %d messages, want the system prompt and the first exchange:\n%+v", len(left), left)
	}
	if left[len(left)-1].Content != "first answer" {
		t.Fatalf("trimmed to the wrong point: %+v", left)
	}
	if result.Messages != 4 {
		t.Fatalf("reported %d messages dropped, want 4", result.Messages)
	}
}

func TestAFailedFileRestoreLeavesTheConversationAlone(t *testing.T) {
	t.Parallel()
	ckpt := &fakeCheckpointer{err: errors.New("missing backup for a.go")}
	agent := undoFixture(t, ckpt, conversation()...)

	if _, err := agent.Undo(context.Background(), false); err == nil {
		t.Fatal("a failed restore reported success")
	}

	// A half-undo that rewinds history and leaves the edits is the same
	// divergence in the opposite direction.
	if got := len(agent.Sess.GetMessages()); got != 7 {
		t.Fatalf("conversation was trimmed anyway: %d messages left", got)
	}
}

func TestATurnThatChangedNoFilesIsStillATurn(t *testing.T) {
	t.Parallel()
	ckpt := &fakeCheckpointer{}
	agent := undoFixture(t, ckpt,
		provider.Message{Role: "system", Content: "s"},
		provider.Message{Role: "user", Content: "what is go"},
		provider.Message{Role: "assistant", Content: "a language"},
	)

	result, err := agent.Undo(context.Background(), false)
	if err != nil {
		t.Fatalf("undo: %v", err)
	}
	if len(result.Files) != 0 {
		t.Fatalf("files = %v", result.Files)
	}
	if got := len(agent.Sess.GetMessages()); got != 1 {
		t.Fatalf("left %d messages, want the system prompt", got)
	}
}

func TestUndoingWithNothingToUndoSaysSo(t *testing.T) {
	t.Parallel()
	agent := undoFixture(t, &fakeCheckpointer{}, provider.Message{Role: "system", Content: "s"})

	result, err := agent.Undo(context.Background(), false)
	if err != nil {
		t.Fatalf("undo: %v", err)
	}
	if result.Messages != 0 || len(result.Files) != 0 {
		t.Fatalf("result = %+v, want nothing undone", result)
	}
}

func TestUndoNeedsCheckpointing(t *testing.T) {
	t.Parallel()
	agent := undoFixture(t, nil, conversation()...)

	if _, err := agent.Undo(context.Background(), false); err == nil {
		t.Fatal("undo ran without a checkpoint store")
	}
	// Without the file half there is no undo, only a history edit that would
	// leave the tree ahead of the conversation.
	if got := len(agent.Sess.GetMessages()); got != 7 {
		t.Fatalf("conversation was trimmed anyway: %d", got)
	}
}

func TestUndoOnlyTakesBackOneTurn(t *testing.T) {
	t.Parallel()
	ckpt := &fakeCheckpointer{}
	agent := undoFixture(t, ckpt, conversation()...)

	if _, err := agent.Undo(context.Background(), false); err != nil {
		t.Fatal(err)
	}
	if _, err := agent.Undo(context.Background(), false); err != nil {
		t.Fatal(err)
	}

	// Repeated single undos are easier to reason about than a count nobody
	// can picture, and the store is asked once per undo either way.
	if ckpt.calls != 2 {
		t.Fatalf("checkpoint store called %d times", ckpt.calls)
	}
	if got := len(agent.Sess.GetMessages()); got != 1 {
		t.Fatalf("left %d messages, want the system prompt", got)
	}
}

// What the turn could not take back is said, and "all" reaches the store.
func TestUndoPassesOnWhatWasLeftAndWhetherAllWasAsked(t *testing.T) {
	t.Parallel()
	for _, all := range []bool{false, true} {
		ckpt := &fakeCheckpointer{restored: []string{"a.go"}, parted: []string{"c.go"}, kept: map[string]string{"b.go": "changed"}}
		agent := undoFixture(t, ckpt, conversation()...)
		result, err := agent.Undo(context.Background(), all)
		if err != nil || ckpt.all != all || ckpt.undone != 1 || result.Kept["b.go"] != "changed" || !slices.Equal(result.Parted, ckpt.parted) {
			t.Errorf("undo, all=%v: %+v, asked for all: %v, %v", all, result, ckpt.all, err)
		}
		result, err = agent.Rewind(context.Background(), all)
		if err != nil || ckpt.all != all || len(result.Files) != 1 || result.Kept["b.go"] != "changed" || !slices.Equal(result.Parted, ckpt.parted) || result.Messages != 0 || ckpt.undone != 1 {
			t.Errorf("rewind, all=%v: %+v, asked for all: %v, %v", all, result, ckpt.all, err)
		}
	}
}

// What an undo left is put back without taking one more turn out of the
// conversation. Without all, the undo is for the next turn.
func TestFinishingAnUndoLeavesTheConversation(t *testing.T) {
	t.Parallel()
	for all, messages := range map[bool]int{true: 7, false: 3} {
		ckpt := &fakeCheckpointer{restored: []string{"a.go"}, left: true}
		agent := undoFixture(t, ckpt, conversation()...)
		result, err := agent.Undo(context.Background(), all)
		if err != nil || result.Finished != all || len(result.Files) != 1 || result.Messages != 7-messages {
			t.Errorf("all=%v: %+v, %v", all, result, err)
		}
		if got := len(agent.Sess.GetMessages()); got != messages {
			t.Errorf("all=%v: %d messages are left, want %d", all, got, messages)
		}
	}
}
