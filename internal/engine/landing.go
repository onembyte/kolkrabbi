package engine

import (
	"fmt"
	"strconv"
	"strings"
	"unicode"

	"github.com/onembyte/kolkrabbi/internal/shell"
)

// notBroughtOver says what a subagent did in its own tree that is not in the
// person's files the way it left it. It is for the person and for the models that
// read the subagent's result, and empty when there is nothing to say.
func notBroughtOver(l shell.Landing) string {
	var said []string
	switch {
	case l.Commits == 1:
		said = append(said, "its commit is not in your history: what it changed is in your files, not committed")
	case l.Commits > 1:
		said = append(said, fmt.Sprintf("its %d commits are not in your history: what they changed is in your files, not committed", l.Commits))
	}
	if len(l.Nested) > 0 {
		said = append(said, fmt.Sprintf("not brought over, because git takes it for another repository: %s (it is still in %s)", SomeNames(l.Nested), l.Tree))
	}
	if len(l.Closed) > 0 {
		said = append(said, fmt.Sprintf("not looked into, because kolk may not open it: %s (it is still in %s)", SomeNames(l.Closed), l.Tree))
	}
	if len(l.Ignored) > 0 {
		ignored := "not brought over, because git ignores: " + SomeNames(l.Ignored)
		if l.Tree != "" {
			ignored += " (still in " + l.Tree + ")"
		}
		said = append(said, ignored)
	}
	return strings.Join(said, "; ")
}

// SomeNames is a list of names that stays short. Files go first: a file such as .env is
// more often the work itself, a folder what a build left.
func SomeNames(names []string) string {
	var files, folders []string
	for _, name := range names {
		shown := name
		if strings.ContainsFunc(name, unicode.IsControl) {
			shown = strconv.Quote(name)
		}
		if strings.HasSuffix(name, "/") {
			folders = append(folders, shown)
		} else {
			files = append(files, shown)
		}
	}
	shown, more := append(files, folders...), ""
	if n := len(shown) - 5; n > 1 {
		shown, more = shown[:5], fmt.Sprintf(" and %d more", n)
	}
	return strings.Join(shown, ", ") + more
}
