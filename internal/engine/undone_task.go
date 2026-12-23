package engine

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/onembyte/kolkrabbi/internal/provider"
)

// What the model is told after `/undo task <n>`: the number, the title, the number
// and the files go between these. Saved sessions hold it, so a change of the words
// has to go on reading the old ones.
const (
	undoneTaskStart = "I took back subagent "
	undoneTaskHow   = ") with `/undo task "
	undoneTaskFiles = "`. Its changes to "
	undoneTaskEnd   = " are gone; the rest of the turn stands. Do not assume those edits are still on disk."
)

// TellUndoneTask tells the model, in the conversation, that what subagent n did to
// these files is gone. Without it the model goes on from edits that are no longer
// on disk. It is saved at once: a resume acts on what the disk says was said.
func (a *Agent) TellUndoneTask(n int, title string, files []string) error {
	if a.Sess == nil {
		return nil
	}
	number := strconv.Itoa(n)
	a.Sess.AppendMessage(provider.Message{
		Role: "user",
		Content: undoneTaskStart + number + " (" + title + undoneTaskHow + number + undoneTaskFiles +
			strings.Join(files, ", ") + undoneTaskEnd,
	})
	if err := a.Sess.Save(); err != nil {
		return fmt.Errorf("the undo note was not saved with the session: %w", err)
	}
	return nil
}

// undoneTask is the number of the subagent that a message of TellUndoneTask is
// about, and 0 for every other message.
func undoneTask(m provider.Message) int {
	rest, told := strings.CutPrefix(m.Content, undoneTaskStart)
	number, rest, _ := strings.Cut(rest, " (")
	n, err := strconv.Atoi(number)
	if m.Role != "user" || !told || err != nil || n < 1 ||
		!strings.Contains(rest, undoneTaskHow+number+undoneTaskFiles) || !strings.HasSuffix(rest, undoneTaskEnd) {
		return 0
	}
	return n
}

// startsTurn reports whether a message is something the person asked. What kolk
// tells the model in their name is part of the turn before it.
func startsTurn(m provider.Message) bool {
	return m.Role == "user" && undoneTask(m) == 0
}
