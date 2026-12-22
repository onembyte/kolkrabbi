// Package checkpoint records the state of files before a turn changes them, so
// changes can be rewound turn by turn.
//
// In a git repository a turn begins with a snapshot of the whole tree, which
// covers what bash changes too. A file the snapshot does not hold, and every
// file where there is no repository, is copied before one of the agent's own
// file tools (write_file/edit_file) writes to it; what bash does to such a file
// cannot be taken back.
package checkpoint

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/onembyte/kolkrabbi/internal/atomicfile"
	"github.com/onembyte/kolkrabbi/internal/shell"
)

type Entry struct {
	Seq     int       `json:"seq"`
	Turn    int       `json:"turn"`
	Tool    string    `json:"tool"`
	Path    string    `json:"path"`
	Existed bool      `json:"existed"`
	Backup  string    `json:"backup,omitempty"` // filename within the store dir
	Time    time.Time `json:"time"`
	// Mode is the permission bits the file had when it was recorded, so a
	// restore that has to recreate it (the file was removed since) gives it
	// back its own mode rather than inventing one. Zero in manifests written
	// before this field existed; the restore then keeps whatever mode the file
	// has now, and only invents 0644 when there is no file at all.
	Mode os.FileMode `json:"mode,omitempty"`
	// Real is where Path resolved to when it was recorded, links included. A
	// restore resolves Path again and refuses when the answer has changed:
	// a link planted at the path or at one of its directories since would
	// otherwise turn "put my file back" into a write somewhere else.
	Real string `json:"real,omitempty"`
}

type manifest struct {
	Turn    int     `json:"turn"`
	Seq     int     `json:"seq"`
	Entries []Entry `json:"entries"`
	// Snapshots maps a turn to the shadow commit taken at its start. A turn
	// that appears here is rewound to it, and its Entries are the files the
	// commit does not hold; one that does not has Entries alone. So a session
	// that gained or lost `git` half-way through still rewinds each turn the way
	// that turn was recorded.
	Snapshots map[int]string `json:"snapshots,omitempty"`
	// Tasks are the per-subagent snapshots, so a rewind survives the session
	// that took them: the commits live in the shadow store either way, and a
	// list nothing records is a list no rewind can find.
	Tasks []TaskSnapshot `json:"tasks,omitempty"`
}

type Store struct {
	dir     string
	root    string // the project root, resolved; empty means unconfined
	turn    int
	seq     int
	entries []Entry

	// shadow is the whole-tree snapshot store, when the project qualifies for
	// one. nil means this session captures turns by copying files before they
	// are written, which misses everything `bash` does.
	shadow    *Shadow
	fellBack  string
	snapshots map[int]string
	// tasks are the per-subagent snapshots of this session, in the order the
	// run took them (A33.8).
	tasks []TaskSnapshot
}

// Open creates or reopens a checkpoint store at dir.
func Open(dir string) (*Store, error) {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, err
	}
	s := &Store{dir: dir, snapshots: map[int]string{}}
	b, err := os.ReadFile(s.manifestPath())
	if os.IsNotExist(err) {
		return s, nil
	}
	if err != nil {
		return nil, err
	}
	var m manifest
	if err := json.Unmarshal(b, &m); err != nil {
		return nil, fmt.Errorf("corrupt checkpoint manifest: %w", err)
	}
	s.turn, s.seq, s.entries, s.snapshots, s.tasks = m.Turn, m.Seq, m.Entries, m.Snapshots, m.Tasks
	if s.snapshots == nil {
		s.snapshots = map[int]string{}
	}
	return s, nil
}

func (s *Store) manifestPath() string { return filepath.Join(s.dir, "manifest.json") }

func (s *Store) saveManifest() error {
	b, err := json.MarshalIndent(manifest{Turn: s.turn, Seq: s.seq, Entries: s.entries, Snapshots: s.snapshots, Tasks: s.tasks}, "", " ")
	if err != nil {
		return err
	}
	// The manifest is the index of every backup: lose it half-written and the
	// backups on disk become unreachable, which is the same as losing them.
	return atomicfile.Write(s.manifestPath(), b, 0o600)
}

// BeginTurn marks the start of a new user turn; subsequent Records belong to it.
// BeginTurn opens a new turn and, when a shadow store is attached, snapshots
// the whole work tree as it is before anything in this turn runs. Per turn is
// the cadence item 32 chose: a whole-tree snapshot already contains every path,
// so re-taking one per tool call would multiply the cost to record states
// nothing can address.
func (s *Store) BeginTurn(ctx context.Context) {
	s.turn++
	s.snapshotTurn(ctx, s.turn)
}

// Record snapshots the current state of path before it is modified. Call it
// after user confirmation but before the actual write/edit.
func (s *Store) Record(ctx context.Context, tool, path string) error {
	abs, err := filepath.Abs(path)
	if err != nil {
		abs = path
	}
	if s.shadow != nil && !s.needsCopy(ctx, abs) {
		return nil
	}
	content, err := os.ReadFile(abs)
	existed := err == nil
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	var mode os.FileMode
	if existed {
		if info, err := os.Stat(abs); err == nil {
			mode = info.Mode().Perm()
		}
	}
	s.seq++
	e := Entry{Seq: s.seq, Turn: s.turn, Tool: tool, Path: abs, Existed: existed, Time: time.Now(), Mode: mode, Real: shell.RealPath(abs)}
	if existed {
		e.Backup = fmt.Sprintf("%06d.bak", s.seq)
		if err := os.WriteFile(filepath.Join(s.dir, e.Backup), content, 0o600); err != nil {
			return err
		}
	}
	s.entries = append(s.entries, e)
	return s.saveManifest()
}

// RewindLastTurn restores every file changed in the most recent turn that has
// recorded changes, newest change first, and drops those entries. Returns the
// restored paths, or (nil, nil) if there is nothing to rewind.
func (s *Store) RewindLastTurn(ctx context.Context) ([]string, error) {
	last := -1
	for _, e := range s.entries {
		if e.Turn > last {
			last = e.Turn
		}
	}
	for turn := range s.snapshots {
		if turn > last {
			last = turn
		}
	}
	if last == -1 {
		return nil, nil
	}
	if commit, ok := s.snapshots[last]; ok {
		return s.rewindSnapshot(ctx, last, commit)
	}

	restored, err := s.restoreEntries(last)
	if err != nil {
		return restored, err
	}
	return restored, s.forgetEntries(last)
}

// restoreEntries puts back every file copied in one turn, newest change first,
// and returns their paths. It forgets nothing: when it is refused half-way, or
// what comes after it fails, the same rewind can be run again.
func (s *Store) restoreEntries(turn int) ([]string, error) {
	var restored []string
	for i := len(s.entries) - 1; i >= 0; i-- {
		e := s.entries[i]
		if e.Turn != turn {
			continue
		}
		if !e.Existed {
			if err := removeCreated(e); err != nil {
				return restored, err
			}
		} else {
			data, err := os.ReadFile(filepath.Join(s.dir, e.Backup))
			if err != nil {
				return restored, fmt.Errorf("missing backup for %s: %w", e.Path, err)
			}
			if err := s.restore(e, data); err != nil {
				return restored, err
			}
		}
		restored = append(restored, e.Path)
	}
	return restored, nil
}

// removeCreated takes away a file the turn created. One that is no longer there
// is done, and so is one whose place a directory has taken. A directory above it
// that is a link now would send the removal somewhere else, so that is refused,
// as restore refuses to write there; a link at the path itself is only unlinked.
func removeCreated(e Entry) error {
	info, err := os.Lstat(e.Path)
	switch {
	case os.IsNotExist(err), errors.Is(err, syscall.ENOTDIR), err == nil && info.IsDir():
		return nil
	case err != nil:
		return err
	}
	if in := shell.RealPath(filepath.Dir(e.Path)); e.Real != "" && in != filepath.Dir(e.Real) {
		return fmt.Errorf("checkpoint: %s is in %s now, not in %s where it was created; refusing to remove it there. Remove the link and run /undo again", e.Path, in, filepath.Dir(e.Real))
	}
	if err := os.Remove(e.Path); err != nil && !os.IsNotExist(err) {
		return err
	}
	return nil
}

// forgetEntries drops one turn's copies once it has been taken back. The record
// goes first: a copy nothing names is litter, and a name without its copy is a
// rewind that cannot be done.
func (s *Store) forgetEntries(turn int) error {
	var keep, done []Entry
	for _, e := range s.entries {
		if e.Turn == turn {
			done = append(done, e)
		} else {
			keep = append(keep, e)
		}
	}
	s.entries = keep
	if err := s.saveManifest(); err != nil {
		return err
	}
	for _, e := range done {
		if e.Backup != "" {
			_ = os.Remove(filepath.Join(s.dir, e.Backup))
		}
	}
	return nil
}

// Changes returns a copy of all recorded (not yet rewound) changes, in order.
func (s *Store) Changes() []Entry {
	out := make([]Entry, len(s.entries))
	copy(out, s.entries)
	return out
}

// ChangedPaths lists each file this session touched, once, in the order it was
// first touched.
//
// A file edited three times is one changed file. First-touched order is the
// order someone will look for it: it is the order things happened in.
func (s *Store) ChangedPaths() []string {
	seen := make(map[string]bool, len(s.entries))
	paths := make([]string, 0, len(s.entries))
	for _, e := range s.entries {
		if seen[e.Path] {
			continue
		}
		seen[e.Path] = true
		paths = append(paths, e.Path)
	}
	return paths
}

// Original returns a file's contents as they were before this session first
// touched it, and whether it existed then.
//
// The *first* backup, not the most recent one: a session diff answers "what has
// this session done to my file", and against the previous edit it would answer
// "what did the last turn do", which is a different and much less useful
// question.
func (s *Store) Original(path string) ([]byte, bool, error) {
	for _, e := range s.entries {
		if e.Path != path {
			continue
		}
		if !e.Existed {
			return nil, false, nil
		}
		content, err := os.ReadFile(filepath.Join(s.dir, e.Backup))
		if err != nil {
			return nil, true, fmt.Errorf("missing backup for %s: %w", path, err)
		}
		return content, true, nil
	}
	return nil, false, fmt.Errorf("%s was not changed by this session", path)
}

// writeRestored puts a backup's bytes back at path with the mode the file was
// recorded with. A recorded mode wins over whatever the path has now; without
// one (an older manifest) the current mode is kept, and 0644 is used only when
// the file has to be created from nothing. The chmod after the write matters
// for the recorded case: writing into an existing file keeps its inode and so
// its current mode, which is not necessarily the recorded one.
func writeRestored(path string, data []byte, recorded os.FileMode) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	perm := restorePerm(path, recorded)
	if err := os.WriteFile(path, data, perm); err != nil {
		return err
	}
	if recorded != 0 {
		return os.Chmod(path, recorded)
	}
	return nil
}

// restorePerm is the mode a restored file gets: the recorded one; failing that
// (an older manifest) the mode the path has now; failing that, 0644.
func restorePerm(path string, recorded os.FileMode) os.FileMode {
	if recorded != 0 {
		return recorded
	}
	if info, err := os.Lstat(path); err == nil && info.Mode().IsRegular() {
		return info.Mode().Perm()
	}
	return 0o644
}

// restore puts one entry's bytes back. Unconfined (no root: the jail is off
// too), it writes in place as it always did. Confined, it resolves the path
// again and refuses when it no longer resolves where it was recorded or lands
// outside the root -- naming both, so the user can see the link and remove it
// -- and then writes through a root-anchored walk that cannot be redirected
// between the check and the write. Refusing leaves the backup and its manifest
// entry in place: `/undo` can be run again once the path is honest.
func (s *Store) restore(e Entry, data []byte) error {
	if s.root == "" {
		return writeRestored(e.Path, data, e.Mode)
	}
	real := shell.RealPath(e.Path)
	if e.Real != "" && real != e.Real {
		return fmt.Errorf("checkpoint: %s now resolves to %s, not %s where it was recorded; refusing to write through it. Remove the link and run /undo again", e.Path, real, e.Real)
	}
	if !beneath(s.root, real) {
		return fmt.Errorf("checkpoint: %s resolves to %s, outside the project %s; refusing to write there", e.Path, real, s.root)
	}
	return atomicfile.WriteBeneath(s.root, real, data, restorePerm(real, e.Mode))
}

// beneath reports whether path is strictly inside root, both already resolved.
func beneath(root, path string) bool {
	rel, err := filepath.Rel(root, path)
	if err != nil || rel == "." || rel == ".." {
		return false
	}
	return !strings.HasPrefix(rel, ".."+string(filepath.Separator))
}
