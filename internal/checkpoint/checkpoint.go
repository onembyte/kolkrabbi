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
	"slices"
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
	// After is the file's fingerprint when the turn ended, so a rewind can tell
	// whether somebody has changed it since. Empty while the turn runs, and in
	// manifests written before this field existed.
	After string `json:"after,omitempty"`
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
	// Spans say when each of those turns ran. One that has none, or an open one,
	// did not say where it ended.
	Spans map[int][]Span `json:"spans,omitempty"`
	// Tasks are the per-subagent snapshots, so a rewind survives the session
	// that took them: the commits live in the shadow store either way, and a
	// list nothing records is a list no rewind can find.
	Tasks []TaskSnapshot `json:"tasks,omitempty"`
	// Standing are the turns the conversation still has, oldest first. A rewind
	// takes back files alone, and a turn can have none, so the last of these is not
	// always the last with a record. A session from before this has fewer here than
	// it has records.
	Standing []int     `json:"standing,omitempty"`
	Left     *leftover `json:"left,omitempty"`
	// Seen are the turns of which it is known that they hide nothing: whatever they
	// changed was recorded. A turn with a snapshot need not be here.
	Seen []int `json:"seen,omitempty"`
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
	stopped   bool // the shadow store has failed, and takes no more snapshots
	fellBack  string
	snapshots map[int]string
	spans     map[int][]Span
	running   bool // a turn is running, in this process
	// ignored is how the files that git ignores were when it began, or went on.
	ignored map[string]ignoredFile
	atTask  map[string]ignoredFile // the same for the subagent that works now
	// tasks are the per-subagent snapshots of this session, in the order the
	// run took them (A33.8).
	tasks    []TaskSnapshot
	standing []int     // the turns the conversation still has
	seen     []int     // the turns that hide nothing, see manifest
	left     *leftover // what the last undo or rewind did not put back
}

// Open creates or reopens a checkpoint store at dir.
func Open(dir string) (*Store, error) {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, err
	}
	s := &Store{dir: dir, snapshots: map[int]string{}, spans: map[int][]Span{}}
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
	s.turn, s.seq, s.entries, s.tasks = m.Turn, m.Seq, m.Entries, m.Tasks
	s.standing, s.left, s.seen = m.Standing, m.Left, m.Seen
	if m.Snapshots != nil {
		s.snapshots = m.Snapshots
	}
	if m.Spans != nil {
		s.spans = m.Spans
	}
	return s, nil
}

func (s *Store) manifestPath() string { return filepath.Join(s.dir, "manifest.json") }

func (s *Store) saveManifest() error {
	b, err := json.MarshalIndent(manifest{Turn: s.turn, Seq: s.seq, Entries: s.entries, Snapshots: s.snapshots, Spans: s.spans, Tasks: s.tasks, Standing: s.standing, Left: s.left, Seen: s.seen}, "", " ")
	if err != nil {
		return err
	}
	// The manifest is the index of every backup: lose it half-written and the
	// backups on disk become unreachable, which is the same as losing them.
	return atomicfile.Write(s.manifestPath(), b, 0o600)
}

// Record copies each of these files that no snapshot has, before they are modified in one
// go. Call it after user confirmation but before the actual write/edit. When one cannot be
// copied there is no record of any.
func (s *Store) Record(ctx context.Context, tool string, paths ...string) error {
	need := s.needCopies(ctx, paths)
	if len(need) == 0 {
		return nil
	}
	had := len(s.entries)
	var made []Entry
	for _, abs := range need {
		e, err := s.copyOf(tool, abs, len(paths) > 1)
		if err != nil {
			s.entries = s.entries[:had]
			return err
		}
		if e.Existed {
			s.entries = append(s.entries, e)
		} else {
			made = append(made, e)
		}
	}
	// They go back from the last to the first. What is new goes away before anything is
	// written: it can be a folder where a file was, or a file where a folder was.
	s.entries = append(s.entries, made...)
	return s.saveManifest()
}

// copyOf makes the entry of one file, with its copy. Of several files that change in one
// go, one can take the place of the folder that the others were in.
func (s *Store) copyOf(tool, abs string, several bool) (Entry, error) {
	s.noteEarlier(abs)
	content, err := os.ReadFile(abs)
	existed := err == nil
	if err != nil && !os.IsNotExist(err) && (!several || !isGone(err) && !isFolder(abs)) {
		return Entry{}, err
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
			return Entry{}, err
		}
	}
	return e, nil
}

// restoreEntries puts back every file that has a copy among these, newest first,
// and returns their paths, each once. A file that is as the oldest of its copies
// says is back already: nothing is written to it, and it is not among those paths.
// One that wanted refuses is left alone; it is asked before anything is written to
// the file, with its newest entry. So is one that kolk may not change, and those are
// returned too. It forgets nothing: when it is refused half-way,
// or what comes after it fails, the same rewind can be run again.
func (s *Store) restoreEntries(copies []Entry, wanted func(Entry) bool) (restored, locked []string, err error) {
	back := map[string]bool{}
	for _, e := range slices.Backward(copies) {
		want, asked := back[e.Path]
		if !asked {
			first := copies[slices.IndexFunc(copies, func(c Entry) bool { return c.Path == e.Path })]
			if s.asRecorded(first) {
				want = !modeAsRecorded(first)
			} else {
				want = wanted == nil || wanted(e)
			}
			if name, inside := s.inProject(shell.RealPath(e.Path)); want && inside {
				may, lock := unlock(s.root, name)
				defer lock()
				if want = !may[name]; !want {
					locked = append(locked, e.Path)
				}
			}
			back[e.Path] = want
			if want {
				restored = append(restored, e.Path)
			}
		}
		if !want {
			continue
		}
		if !e.Existed {
			if err := removeCreated(e); err != nil {
				return withoutPath(restored, e.Path), locked, err
			}
			continue
		}
		data, err := os.ReadFile(filepath.Join(s.dir, e.Backup))
		if err != nil {
			return withoutPath(restored, e.Path), locked, fmt.Errorf("missing backup for %s: %w", e.Path, err)
		}
		if err := s.restore(e, data); err != nil {
			return withoutPath(restored, e.Path), locked, err
		}
	}
	return restored, locked, nil
}

// modeAsRecorded reports whether a file has the permissions it had when it was
// copied, as far as those were noted.
func modeAsRecorded(e Entry) bool {
	if !e.Existed || e.Mode == 0 {
		return true
	}
	info, err := os.Stat(e.Path)
	return err == nil && info.Mode().Perm() == e.Mode
}

func withoutPath(paths []string, path string) []string {
	return slices.DeleteFunc(paths, func(p string) bool { return p == path })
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
		if isFolder(e.Path) {
			clearEmpty(e.Path)
		}
		return writeRestored(e.Path, data, e.Mode)
	}
	real := shell.RealPath(e.Path)
	if e.Real != "" && real != e.Real {
		return fmt.Errorf("checkpoint: %s now resolves to %s, not %s where it was recorded; refusing to write through it. Remove the link and run /undo again", e.Path, real, e.Real)
	}
	if !beneath(s.root, real) {
		return fmt.Errorf("checkpoint: %s resolves to %s, outside the project %s; refusing to write there", e.Path, real, s.root)
	}
	if isFolder(real) {
		clearEmpty(real)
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
