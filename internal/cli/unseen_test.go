package cli

import (
	"context"
	"strings"
	"testing"

	"github.com/onembyte/kolkrabbi/internal/checkpoint"
	"github.com/onembyte/kolkrabbi/internal/provider"
)

// Outside a repository there are no snapshots. What kolk did itself is known there, and
// what a command did is not, so nobody is told that it did nothing.
func TestTheAnswersForATurnWithoutASnapshot(t *testing.T) {
	t.Parallel()
	const (
		those = "\033[2mnote: kolk has no snapshot of that turn. Files that a command or another program changed then are as they were left, if there are any.\033[0m\n"
		some  = "\033[2mnote: kolk has no snapshot of some turns. Files that a command or another program changed then are as they were left, if there are any.\033[0m\n"
		more  = "\033[2mnote: kolk has no snapshot of some turns. Files that a command or another program changed then are not in this, if there are any.\033[0m\n"
		only  = "\033[2mnote: files only — the conversation still describes these edits"
	)
	type turn struct {
		edits string
		saw   bool
	}
	for name, c := range map[string]struct {
		turns []turn
		line  string
		want  []string // in this order, with nothing before the first and after the last
	}{
		"a command, undo":             {[]turn{{"", false}}, "/undo", []string{"undid the last turn: 2 messages, no files restored.\n", those}},
		"a command, undo all":         {[]turn{{"", false}}, "/undo all", []string{"undid the last turn: 2 messages, no files restored.\n", those}},
		"a command, rewind":           {[]turn{{"", false}}, "/rewind", []string{"nothing to rewind.\n", some}},
		"a command, changes":          {[]turn{{"", false}}, "/changes", []string{"no file changes recorded this session.\n", more}},
		"a command, diff":             {[]turn{{"", false}}, "/diff", []string{"no file changes recorded this session.\n", more}},
		"a command and an edit, undo": {[]turn{{"a.txt", false}}, "/undo", []string{"undid the last turn: 2 messages, 1 file(s) restored:\n", "a.txt\n", those}},
		"a command and an edit":       {[]turn{{"a.txt", false}}, "/rewind", []string{"restored:\n", "a.txt\n", only, those}},
		"a command after an edit":     {[]turn{{"a.txt", true}, {"", false}}, "/rewind", []string{"restored:\n", "a.txt\n", only, some}},
		"a command after one, diff":   {[]turn{{"a.txt", true}, {"", false}}, "/diff b.txt", []string{"b.txt was not changed by this session.\n", more}},
		"a command before, undo":      {[]turn{{"", false}, {"a.txt", true}}, "/undo", []string{"undid the last turn: 2 messages, 1 file(s) restored:\n", "a.txt\n"}},
		"a command before a question": {[]turn{{"", false}, {"", true}}, "/undo", []string{"undid the last turn: 2 messages, no file changes.\n"}},
		"a question, undo":            {[]turn{{"", true}}, "/undo", []string{"undid the last turn: 2 messages, no file changes.\n"}},
		"a question, rewind":          {[]turn{{"", true}}, "/rewind", []string{"nothing to rewind.\n"}},
		"a question, changes":         {[]turn{{"", true}}, "/changes", []string{"no file changes recorded this session.\n"}},
		"an edit, undo":               {[]turn{{"a.txt", true}}, "/undo", []string{"undid the last turn: 2 messages, 1 file(s) restored:\n", "a.txt\n"}},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			a, ag, _ := replFixture(t, "")
			project := t.TempDir()
			store, err := checkpoint.Open(t.TempDir())
			if err != nil {
				t.Fatal(err)
			}
			ag.Ckpt = store
			var said []provider.Message
			for _, turn := range c.turns {
				said = append(said, provider.Message{Role: "user", Content: "go on"}, provider.Message{Role: "assistant", Content: "done"})
				store.BeginTurn(context.Background())
				if turn.edits != "" {
					kolkEdits(t, store, project, turn.edits, "by kolk\n")
				}
				if turn.saw {
					store.SawAll()
				}
				store.EndTurn(context.Background())
			}
			ag.Sess.SetMessages(said)
			stdout, stderr, _ := answersOf(t, a, ag)(c.line)
			rest, whole := stdout, strings.HasPrefix(stdout, c.want[0]) && strings.HasSuffix(stdout, c.want[len(c.want)-1])
			for _, part := range c.want {
				_, after, found := strings.Cut(rest, part)
				rest, whole = after, whole && found
			}
			if !whole || strings.Count(stdout, "no snapshot") != strings.Count(strings.Join(c.want, ""), "no snapshot") || stderr != "" {
				t.Errorf("%s = %q\nwant %q\nstderr %q", c.line, stdout, c.want, stderr)
			}
		})
	}
}
