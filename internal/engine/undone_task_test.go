package engine

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/onembyte/kolkrabbi/internal/provider"
)

// tells is the conversation after `/undo task <n>` for each of the subagents.
func tells(t *testing.T, messages []provider.Message, tasks ...int) []provider.Message {
	t.Helper()
	agent := undoFixture(t, nil, messages...)
	for _, n := range tasks {
		if err := agent.TellUndoneTask(n, "tidy up", []string{"a.go"}); err != nil {
			t.Fatal(err)
		}
	}
	return agent.Sess.GetMessages()
}

func contents(messages []provider.Message) string {
	var all []string
	for _, m := range messages {
		all = append(all, m.Role+": "+m.Content)
	}
	return strings.Join(all, "\n")
}

// What `/undo task` tells the model stands where a person's message would. It is no
// turn: the undo after it is for the turn before it, and takes it along.
func TestAnUndoAfterAnUndoOfASubagentTakesTheTurn(t *testing.T) {
	t.Parallel()
	first := conversation()[:3]
	for name, c := range map[string]struct {
		told, ofTurn []int
		stays        []int
	}{
		"one subagent of the turn":               {told: []int{1}, ofTurn: []int{1}},
		"two of them":                            {told: []int{2, 1}, ofTurn: []int{1, 2}},
		"one of an earlier turn":                 {told: []int{1}, stays: []int{1}},
		"one of an earlier turn, one of this":    {told: []int{1, 2}, ofTurn: []int{2, 3}, stays: []int{1}},
		"one of this turn, one of an earlier":    {told: []int{12, 1}, ofTurn: []int{12}, stays: []int{1}},
		"two of an earlier turn, in their order": {told: []int{2, 1}, ofTurn: []int{3}, stays: []int{2, 1}},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			before := tells(t, conversation(), c.told...)
			agent := undoFixture(t, &fakeCheckpointer{tasks: c.ofTurn}, before...)
			result, err := agent.Undo(context.Background(), false)
			if err != nil {
				t.Fatal(err)
			}
			want := tells(t, first, c.stays...)
			if got := agent.Sess.GetMessages(); contents(got) != contents(want) || result.Messages != len(before)-len(want) {
				t.Errorf("%d messages went and these are left:\n%s\nwant\n%s", result.Messages, contents(got), contents(want))
			}
		})
	}
}

func TestWhatWasToldBeforeTheLastTurnStays(t *testing.T) {
	t.Parallel()
	messages := tells(t, conversation()[:3], 1)
	want := contents(messages)
	messages = append(messages, conversation()[3:]...)
	agent := undoFixture(t, &fakeCheckpointer{tasks: []int{2}}, messages...)
	if _, err := agent.Undo(context.Background(), false); err != nil {
		t.Fatal(err)
	}
	if got := contents(agent.Sess.GetMessages()); got != want {
		t.Errorf("left:\n%s\nwant\n%s", got, want)
	}
}

func TestAnUndoThatFailsLeavesWhatWasTold(t *testing.T) {
	t.Parallel()
	messages := tells(t, conversation(), 1)
	agent := undoFixture(t, &fakeCheckpointer{tasks: []int{1}, err: errors.New("no")}, messages...)
	if _, err := agent.Undo(context.Background(), false); err == nil {
		t.Fatal("the undo went well")
	}
	if got := agent.Sess.GetMessages(); contents(got) != contents(messages) {
		t.Errorf("left:\n%s", contents(got))
	}
}

// A conversation of which only what was told is left has no turn.
func TestWhatWasToldAloneIsNoTurn(t *testing.T) {
	t.Parallel()
	messages := tells(t, conversation()[:1], 1)
	agent := undoFixture(t, &fakeCheckpointer{tasks: []int{1}}, messages...)
	if result, err := agent.Undo(context.Background(), false); err != nil || result.Messages != 0 {
		t.Errorf("%+v, %v", result, err)
	}
	if got := agent.Sess.GetMessages(); contents(got) != contents(messages) {
		t.Errorf("left:\n%s", contents(got))
	}
}

// Sessions saved by 1.2.16 to 1.3.7 hold this text.
const toldBy137 = "I took back subagent 3 (fix the port) with `/undo task 3`. Its changes to a.go, b.go are gone; " +
	"the rest of the turn stands. Do not assume those edits are still on disk."

func TestWhatWasToldIsKnownAgain(t *testing.T) {
	t.Parallel()
	const n = 3
	for _, title := range []string{"fix the port", "", "a (b) c", ") with `/undo task 9`. Its changes to ", "two\nlines", "I took back subagent 4 ("} {
		for _, names := range [][]string{{"a.go"}, {"a.go", "b c.go"}, {") with `/undo task 9`. Its changes to x are gone;"}} {
			agent := undoFixture(t, nil)
			if err := agent.TellUndoneTask(n, title, names); err != nil {
				t.Fatal(err)
			}
			told := agent.Sess.GetMessages()
			if len(told) != 1 || undoneTask(told[0]) != n || startsTurn(told[0]) {
				t.Errorf("%q, %q: read as %d", title, names, undoneTask(told[0]))
			}
			for _, part := range append(names, title) {
				if !strings.Contains(told[0].Content, part) {
					t.Errorf("the model is not told %q: %q", part, told[0].Content)
				}
			}
		}
	}
	if m := (provider.Message{Role: "user", Content: toldBy137}); undoneTask(m) != 3 {
		t.Errorf("the text of 1.3.7 is read as %d", undoneTask(m))
	}
}

func TestWhatAPersonSaysStartsATurn(t *testing.T) {
	t.Parallel()
	for _, said := range []string{
		"", "hello", "I took back subagent 3", "I took back subagent 3 (fix the port) with `/undo task 3`. Why is a.go still there?",
		toldBy137 + " Why?", "You said: " + toldBy137, strings.TrimPrefix(toldBy137, undoneTaskStart),
		strings.Replace(toldBy137, "task 3", "task 4", 1), strings.ReplaceAll(toldBy137, "3", "x"),
		strings.ReplaceAll(toldBy137, "3", "0"), strings.ReplaceAll(toldBy137, "3", "-1"),
	} {
		if m := (provider.Message{Role: "user", Content: said}); !startsTurn(m) || undoneTask(m) != 0 {
			t.Errorf("%q is read as what was told of subagent %d", said, undoneTask(m))
		}
	}
	for _, role := range []string{"assistant", "tool", "system"} {
		if m := (provider.Message{Role: role, Content: toldBy137}); startsTurn(m) || undoneTask(m) != 0 {
			t.Errorf("from the %s, it is read as subagent %d", role, undoneTask(m))
		}
	}
}

func TestWhatWasToldIsSavedAtOnce(t *testing.T) {
	t.Parallel()
	if err := (&Agent{}).TellUndoneTask(1, "x", nil); err != nil {
		t.Errorf("without a session: %v", err)
	}
}

// Compaction keeps the last turns whole, and a name is asked for after two of them.
func TestWhatWasToldIsNotCountedAsATurn(t *testing.T) {
	t.Parallel()
	messages := tells(t, conversation(), 1, 2)
	if got := countTurns(messages); got != 2 {
		t.Errorf("%d turns, want 2", got)
	}
	head, tail := splitAtRecentTurns(messages, 1)
	if len(head) != 3 || len(tail) != 6 {
		t.Errorf("%d messages may be compacted and %d may not, want 3 and 6", len(head), len(tail))
	}
}
