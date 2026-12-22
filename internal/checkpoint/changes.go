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
	"syscall"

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

// maxVersion is as much of one file as a comparison reads. A file larger than
// this is named and not shown; nobody reads it in a terminal.
const maxVersion = 2 << 20

const tooLarge, repository = "larger than 2 MB", "a folder with a repository of its own"

// Changes lists what each turn changed, turn by turn, for every turn that has not
// been taken back.
//
// A turn with a snapshot runs from there to the next snapshot, or to now. What
// the person or another program changed in that time is in it as well, as it is
// in what a rewind takes back. The files a snapshot does not hold come after,
// from their copies; a turn without a snapshot has its copies alone.
//
// When the snapshots cannot be read, what the copies know comes with the error.
func (s *Store) Changes(ctx context.Context) ([]Change, error) {
	turns := slices.Sorted(maps.Keys(s.snapshots))
	windows, err := s.windows(ctx, turns)
	for _, e := range s.entries {
		if _, found := slices.BinarySearch(turns, e.Turn); !found {
			turns = append(turns, e.Turn)
			slices.Sort(turns)
		}
	}
	var changes []Change
	for _, turn := range turns {
		shown := map[string]bool{}
		for _, f := range windows[turn] {
			shown[f.name] = true
			changes = append(changes, s.fromSnapshot(turn, f))
		}
		for i, e := range s.entries {
			if e.Turn == turn && !shown[s.nameOf(e.Path)] {
				changes = append(changes, fromCopy(&s.entries[i]))
			}
		}
	}
	return changes, err
}

// SessionChanges lists each file that is not what it was before the session
// first changed it, once.
//
// The oldest state wins, whichever store has it: a diff of the session answers
// "what has it done to my file", and against a later state it would answer "what
// did the last turn do", which is a different and much less useful question.
// Files known from their copies are in the order they were first touched, which
// is the order someone will look for them in.
func (s *Store) SessionChanges(ctx context.Context) ([]Change, error) {
	var oldest []Change
	copied := map[string]int{} // the turn of the oldest copy, by name
	for i, e := range s.entries {
		name := s.nameOf(e.Path)
		if _, seen := copied[name]; !seen {
			copied[name] = e.Turn
			oldest = append(oldest, fromCopy(&s.entries[i]))
		}
	}
	turns := slices.Sorted(maps.Keys(s.snapshots))
	if len(turns) == 0 {
		return oldest, nil
	}
	first := turns[0]
	files, err := s.sinceTurn(ctx, first)
	var changes []Change
	shown := map[string]bool{}
	for _, f := range files {
		if turn, seen := copied[f.name]; seen && turn < first {
			continue
		}
		shown[f.name] = true
		changes = append(changes, s.fromSnapshot(first, f))
	}
	for _, c := range oldest {
		if !shown[s.nameOf(c.Path)] {
			changes = append(changes, c)
		}
	}
	return changes, err
}

// windows compares each snapshot with the one after it, and the last with the
// tree as it is now.
func (s *Store) windows(ctx context.Context, turns []int) (map[int][]heldFile, error) {
	if len(turns) == 0 {
		return nil, nil
	}
	last := turns[len(turns)-1]
	now, err := s.sinceTurn(ctx, last)
	if err != nil {
		return nil, err
	}
	commits := make([]string, len(turns))
	for i, turn := range turns {
		commits[i] = s.snapshots[turn]
	}
	between, err := s.shadow.between(ctx, commits)
	if err != nil {
		return nil, err
	}
	windows := map[int][]heldFile{last: now}
	for i, files := range between {
		windows[turns[i]] = files
	}
	return windows, nil
}

func (s *Store) sinceTurn(ctx context.Context, turn int) ([]heldFile, error) {
	if s.shadow == nil {
		return nil, errors.New("checkpoint: this session has whole-tree snapshots, and the store that holds them can no longer be read")
	}
	return s.shadow.since(ctx, s.snapshots[turn])
}

func (s *Store) fromSnapshot(turn int, f heldFile) Change {
	return Change{Turn: turn, Kind: f.kind, Path: s.shadow.absolute(f.name), held: f}
}

func fromCopy(e *Entry) Change {
	kind := Edited
	if !e.Existed {
		kind = Created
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
	info, err := os.Lstat(path)
	switch {
	case os.IsNotExist(err), errors.Is(err, syscall.ENOTDIR):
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
