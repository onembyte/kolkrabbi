package cli

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"unicode"

	"github.com/onembyte/kolkrabbi/internal/checkpoint"
	"github.com/onembyte/kolkrabbi/internal/diff"
	"github.com/onembyte/kolkrabbi/internal/redact"
)

// diffContext is how much unchanged code surrounds each hunk. More than a
// confirmation shows, because this is read to decide whether to keep a
// session's work rather than to approve one edit.
const diffContext = 3

// diffLinesPerFile bounds each file's diff. A session that rewrote twenty files
// is not something anyone reads in a terminal in full, and the truncation says
// what it hid.
const diffLinesPerFile = 120

// diffFiles bounds how many files one answer shows, for the same reason: a
// command can change thousands.
const diffFiles = 30

// changesPerTurn bounds what `/changes` lists of one turn.
const changesPerTurn = 40

// printChanges lists what each turn changed.
func (a *app) printChanges(ctx context.Context, store *checkpoint.Store) {
	defer a.printUnlisted(store)
	changes, err := store.Changes(ctx)
	if !a.anyChanges(changes, err) {
		return
	}
	for start := 0; start < len(changes); {
		turn, end := changes[start].Turn, start
		for ; end < len(changes) && changes[end].Turn == turn; end++ {
			c := changes[end]
			if end-start >= changesPerTurn {
				continue
			}
			by := ""
			if c.Tool != "" {
				by = " (" + c.Tool + ")"
			}
			fmt.Fprintf(a.stdout, "turn %-3d %-8s %s%s\n", turn, c.Kind, displayPath(c.Path), by)
		}
		if left := end - start - changesPerTurn; left > 0 {
			fmt.Fprintf(a.stdout, "turn %-3d and %d more files\n", turn, left)
		}
		start = end
	}
	if doubt := withoutEnd(changes); doubt != "" {
		fmt.Fprintln(a.stdout, doubt)
	}
}

// printSessionDiff shows what this session changed, as diffs.
//
// `/changes` lists paths and verbs, which answers "did it touch anything" and
// not "should I keep this". Deciding that means reading the actual change, and
// until now that meant leaving Kolkrabbi.
func (a *app) printSessionDiff(ctx context.Context, store *checkpoint.Store, only string) {
	defer a.printUnlisted(store)
	changes, err := store.SessionChanges(ctx)
	if !a.anyChanges(changes, err) {
		return
	}
	if only != "" {
		if changes = matchingChanges(changes, only); len(changes) == 0 {
			if err == nil {
				fmt.Fprintf(a.stdout, "%s was not changed by this session.\n", only)
			}
			return
		}
	}
	for _, c := range changes[:min(len(changes), diffFiles)] {
		a.printOneDiff(ctx, store, c)
	}
	if left := len(changes) - diffFiles; left > 0 {
		fmt.Fprintf(a.stdout, "\n%d more files changed. /diff <file> shows one of them.\n", left)
	}
	if doubt := withoutEnd(changes); doubt != "" {
		fmt.Fprintln(a.stdout, "\n"+doubt)
	}
}

// printUnlisted says that there can be more changes than the ones that are known.
func (a *app) printUnlisted(store *checkpoint.Store) {
	if store.Unseen() {
		a.printUnseen("some turns", "are not in this, if there are any")
	}
}

// anyChanges reports whether there is something to list. A list that could not
// be read in full says so, and is never called empty.
func (a *app) anyChanges(changes []checkpoint.Change, err error) bool {
	if err != nil {
		fmt.Fprintf(a.stderr, "the changes could not all be read: %v\n", err)
	} else if len(changes) == 0 {
		fmt.Fprintln(a.stdout, "no file changes recorded this session.")
	}
	return len(changes) > 0
}

// withoutEnd says which turns may have more in their list than they changed: kolk
// was stopped in them, or they are older than the record of when a turn ends.
func withoutEnd(changes []checkpoint.Change) string {
	turn := 0
	for _, c := range changes {
		switch {
		case c.Unended == 0 || c.Unended == turn:
		case turn == 0:
			turn = c.Unended
		default:
			return "It is not known when some of the turns ended, so what you or another program changed after them is included."
		}
	}
	if turn == 0 {
		return ""
	}
	return fmt.Sprintf("It is not known when turn %d ended, so what you or another program changed after it is included.", turn)
}

func (a *app) printOneDiff(ctx context.Context, store *checkpoint.Store, c checkpoint.Change) {
	label := displayPath(c.Path)
	before, after, err := store.Compare(ctx, c)
	if err != nil {
		fmt.Fprintf(a.stderr, "%s: %v\n", label, err)
		return
	}
	what, body := "", ""
	switch {
	case !before.There && !after.There:
		what = "created and deleted again"
	case !before.There && after.Not != "":
		what = "new file, not shown: " + after.Not
	case !before.There:
		what, body = "new file", everyLine("+", after.Text)
	case !after.There && before.Not != "":
		what = "deleted, not shown: " + before.Not
	case !after.There:
		what, body = "deleted", everyLine("-", before.Text)
	case before.Text == after.Text && before.Not == after.Not && before.Executable != after.Executable:
		what = "executable now"
		if before.Executable {
			what = "not executable any more"
		}
	case before.Not != "" || after.Not != "":
		if before.Text != "" && before.Text == after.Text && before.Not == after.Not {
			fmt.Fprintf(a.stdout, unchangedLine, label)
			return
		}
		why := after.Not
		if why == "" {
			why = "it was " + before.Not
		}
		what = "changed, not shown: " + why
	case before.Text == after.Text:
		fmt.Fprintf(a.stdout, unchangedLine, label)
		return
	case unixEndings(before.Text) == unixEndings(after.Text):
		// At the end of a line, where nobody sees it: each line would be shown twice.
		what = "only the line endings changed: " + endings(before.Text) + " before, " + endings(after.Text) + " now"
	default:
		body = diff.Unified(before.Text, after.Text, diffContext)
	}
	if c.Also != "" {
		if what != "" {
			what += "; "
		}
		what += "also changed by " + c.Also
	}
	if what != "" {
		label += " — " + what
	}
	fmt.Fprintf(a.stdout, "\n%s\n", label)
	if body != "" {
		a.printDiffLines(body)
	}
}

func unixEndings(text string) string { return strings.ReplaceAll(text, "\r\n", "\n") }

// endings names how the lines of a text end.
func endings(text string) string {
	switch strings.Count(text, "\r\n") {
	case 0:
		return "LF"
	case strings.Count(text, "\n"):
		return "CRLF"
	}
	return "mixed"
}

// unchangedLine is for a file that was touched and then put back. An empty diff
// under a heading reads as a bug.
const unchangedLine = "\n%s — unchanged: the session edited it and it is back to where it started\n"

// printDiffLines writes the body of one file's diff.
//
// What a file held is kept so /undo can put the bytes back, not so /diff can
// print them: the file may be the .env, and its diff is two secrets. Every
// rendered line goes through the scrubber the transcript goes through (plan 32
// §4).
func (a *app) printDiffLines(body string) {
	fmt.Fprint(a.stdout, redact.Scrub(diff.Truncate(body, diffLinesPerFile)))
}

// matchingChanges narrows to what the user named, matched on the tail of the
// path so `/diff agent.go` works without typing the directory.
func matchingChanges(changes []checkpoint.Change, only string) []checkpoint.Change {
	wanted := filepath.ToSlash(strings.TrimSpace(only))
	var matched []checkpoint.Change
	for _, c := range changes {
		slashed := filepath.ToSlash(c.Path)
		if slashed == wanted || strings.HasSuffix(slashed, "/"+wanted) {
			matched = append(matched, c)
		}
	}
	return matched
}

// displayPath shows a path the way the person typing it would.
func displayPath(path string) string {
	cwd, err := os.Getwd()
	if err != nil {
		return shownName(path)
	}
	rel, err := filepath.Rel(cwd, path)
	if err != nil || strings.HasPrefix(rel, "..") {
		return shownName(path)
	}
	return shownName(filepath.ToSlash(rel))
}

// shownName is a file's name as it is written to a terminal. A name can hold
// anything but a slash and a zero; what would move the cursor or start a new
// line is spelled out.
func shownName(name string) string {
	if !strings.ContainsFunc(name, unicode.IsControl) {
		return name
	}
	var b strings.Builder
	for _, r := range name {
		if !unicode.IsControl(r) {
			b.WriteRune(r)
			continue
		}
		quoted := strconv.QuoteRune(r)
		b.WriteString(quoted[1 : len(quoted)-1])
	}
	return b.String()
}

// everyLine renders a file that is all new, or all gone, as the change it is.
func everyLine(sign, content string) string {
	if content == "" {
		return sign + "\n"
	}
	var b strings.Builder
	for _, line := range strings.Split(strings.TrimSuffix(content, "\n"), "\n") {
		b.WriteString(sign + line + "\n")
	}
	return b.String()
}
