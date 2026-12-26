package checkpoint

import (
	"context"
	"errors"
	"fmt"
	"io"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/onembyte/kolkrabbi/internal/shell"
)

// The three things that can have happened to a file.
const (
	Created = "created"
	Edited  = "edited"
	Deleted = "deleted"
)

// Change is one file that is not what it was when a turn, or the session, began.
type Change struct {
	Turn int    // the turn it changed in
	Kind string // Created, Edited or Deleted
	Path string // absolute
	// Tool is the tool of kolk's that wrote the file, known when the file was
	// copied first. It is empty for a change the snapshots show: they see what
	// changed, by whatever hand.
	Tool string
	// Also says who else changed the file since the session first did, in words
	// that follow "it was also changed by". It is empty when nobody is known to have.
	Also string
	// Unended is a turn that did not say when it ended, so what changed after it
	// may be in this as well. It is 0 when there is none.
	Unended int

	// What the file held before: a copy, or an object in the snapshot store.
	entry *Entry
	held  heldFile
}

// Version is one side of a change.
type Version struct {
	There      bool
	Executable bool
	Text       string
	// Not says why the file is not shown as lines, in words that follow "it is".
	Not string
}

// Who else changed a file. When no turn ran it was not kolk. A file known from its
// copies can have been changed by a command of a later turn, which nothing saw.
const (
	ByAnother       = "you or another program"
	BySomethingElse = "something other than kolk's own edits"
)

// maxVersion is as much of one file as a comparison reads. A file larger than
// this is named and not shown; nobody reads it in a terminal.
const maxVersion = 2 << 20

const tooLarge, repository = "larger than 2 MB", RepositoryInside

// RepositoryInside is also why an undo leaves such a folder as it is, one of all too.
const RepositoryInside = "a folder with a repository of its own"

// Changes lists what each turn changed, turn by turn, for every turn that has not
// been taken back. What changed when no turn ran is in none of them.
//
// The files a turn's snapshots do not hold come after the ones they do, from
// their copies; a turn without a snapshot has its copies alone.
//
// When the snapshots cannot be read, what the copies know comes with the error.
func (s *Store) Changes(ctx context.Context) ([]Change, error) {
	parts, err := s.stretches(ctx)
	inTurn := inTurns(parts)
	turns := map[int]bool{}
	for turn := range inTurn {
		turns[turn] = true
	}
	for _, e := range s.entries {
		turns[e.Turn] = true
	}
	var changes []Change
	for _, turn := range slices.Sorted(maps.Keys(turns)) {
		shown := map[string]bool{}
		for _, c := range inTurn[turn] {
			shown[c.held.name] = true
			changes = append(changes, s.located(c))
		}
		for i, e := range s.entries {
			if e.Turn == turn && !shown[s.nameOf(e.Path)] {
				changes = append(changes, fromCopy(&s.entries[i]))
			}
		}
	}
	return changes, err
}

// SessionChanges lists each file that a turn changed and that is not now what it
// was before the first one did, once.
//
// The oldest state wins, whichever store has it: a diff of the session answers
// "what has it done to my file", and against a later state it would answer "what
// did the last turn do", which is a different and much less useful question.
// Files known from their copies are in the order they were first touched, which
// is the order someone will look for them in.
func (s *Store) SessionChanges(ctx context.Context) ([]Change, error) {
	var order []string
	copies := map[string][]*Entry{}
	for i, e := range s.entries {
		name := s.nameOf(e.Path)
		if copies[name] == nil {
			order = append(order, name)
		}
		copies[name] = append(copies[name], &s.entries[i])
	}
	held, err := s.sinceFirst(ctx)
	var changes []Change
	shown := map[string]bool{}
	for _, c := range held {
		if known := copies[c.held.name]; len(known) > 0 && known[0].Turn < c.Turn {
			continue
		}
		shown[c.held.name] = true
		changes = append(changes, s.located(c))
	}
	for _, name := range order {
		if !shown[name] {
			changes = append(changes, s.sinceCopy(copies[name]))
		}
	}
	return changes, err
}

// located gives a change that a snapshot shows the place of its file.
func (s *Store) located(c Change) Change {
	c.Path = s.shadow.absolute(c.held.name)
	return c
}

func fromCopy(e *Entry) Change {
	kind := Edited
	switch {
	case !e.Existed:
		kind = Created
	case e.After == missing:
		kind = Deleted
	}
	return Change{Turn: e.Turn, Kind: kind, Path: e.Path, Tool: e.Tool, entry: e}
}

// nameOf is what git calls the file at path, so that a copy and a snapshot of one
// file are known to be the same. A file outside the project keeps its path.
func (s *Store) nameOf(path string) string {
	if s.root != "" {
		if name, inside := s.inProject(shell.RealPath(path)); inside {
			return name
		}
	}
	return path
}

// Compare reads both sides of a change: the file as it was, and as it is now.
func (s *Store) Compare(ctx context.Context, c Change) (before, after Version, err error) {
	if c.entry == nil {
		if before, err = s.shadow.version(ctx, c.held); err == nil && c.Kind != Deleted {
			after, err = onDisk(c.Path)
		}
		return before, after, err
	}
	if c.entry.Existed {
		text, over, err := readHead(filepath.Join(s.dir, c.entry.Backup))
		if err != nil {
			return before, after, fmt.Errorf("missing backup for %s: %w", c.Path, err)
		}
		before = versionOf(text, over)
		before.Executable = c.entry.Mode&0o100 != 0
	}
	// A link that leads where it led when the file was copied is the way to that
	// file. Any other is a link, and is not followed.
	path := c.Path
	if c.entry.Real != "" && shell.RealPath(path) == c.entry.Real {
		path = c.entry.Real
	}
	after, err = onDisk(path)
	return before, after, err
}

// onDisk is the file at path now. A link is described and never followed: it may
// lead out of the project, or to a device that has no end.
func onDisk(path string) (Version, error) {
	if isClosed(path) && !isFolder(path) {
		return Version{There: true, Not: closedFile}, nil
	}
	info, err := os.Lstat(path)
	switch {
	case isGone(err):
		return Version{}, nil
	case err != nil:
		return Version{}, err
	case info.Mode()&os.ModeSymlink != 0:
		target, err := os.Readlink(path)
		return Version{There: true, Text: target, Not: "a link"}, err
	case info.IsDir():
		if _, err := os.Lstat(filepath.Join(path, ".git")); err == nil {
			return Version{There: true, Not: repository}, nil
		}
		return Version{There: true, Not: "a folder"}, nil
	case !info.Mode().IsRegular():
		return Version{There: true, Not: "not a regular file"}, nil
	}
	text, over, err := readHead(path)
	if err != nil {
		return Version{}, err
	}
	v := versionOf(text, over)
	v.Executable = info.Mode()&0o100 != 0
	return v, nil
}

// versionOf describes the contents of a regular file.
func versionOf(text string, over bool) Version {
	switch {
	case over:
		return Version{There: true, Not: tooLarge}
	case strings.IndexByte(text[:min(len(text), 8000)], 0) >= 0:
		return Version{There: true, Text: text, Not: "a binary file"}
	}
	return Version{There: true, Text: text}
}

func readHead(path string) (text string, over bool, err error) {
	f, err := os.Open(path)
	if err != nil {
		return "", false, err
	}
	defer func() { _ = f.Close() }()
	var h head
	if _, err := io.Copy(&h, f); err != nil && !h.over {
		return "", false, err
	}
	return h.text.String(), h.over, nil
}

// head keeps what a comparison reads of one file. It refuses the rest, which
// also ends the program that is writing it.
type head struct {
	text strings.Builder
	over bool
}

func (h *head) Write(p []byte) (int, error) {
	if h.over || len(p) > maxVersion-h.text.Len() {
		h.over = true
		return 0, errors.New(tooLarge)
	}
	return h.text.Write(p)
}
