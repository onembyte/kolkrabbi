package checkpoint

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
)

// Span is a stretch of time in which a turn ran, between two snapshots of the
// whole tree. What changed inside it is the turn's; what changed outside is the
// person's, or another program's, and is never taken back. A turn has one, and
// another for each time it waited for a limit to lift and went on.
type Span struct {
	From string `json:"from"`
	To   string `json:"to,omitempty"` // empty until the turn ends
}

// What Entry.After says instead of a fingerprint, for a file whose state at the
// end of the turn is no longer the question.
const (
	afterOwnChange = "changed" // it changed while the turn waited, by another hand
	afterUnknown   = "unknown" // the turn did not say when it stopped
)

// Why a file is left as it is.
const (
	changedLater = "changed after the turn"
	samePlace    = "changed after the turn, in the same place"
	inTheWay     = "something else is in its place now"
)

// BeginTurn opens a new turn; subsequent Records belong to it. When a shadow
// store is attached it snapshots the whole work tree as it is before anything in
// this turn runs. Per turn is the cadence item 32 chose: a whole-tree snapshot
// already contains every path git adds, so re-taking one per tool call would
// multiply the cost to record states nothing can address.
func (s *Store) BeginTurn(ctx context.Context) {
	if s.running {
		s.markCopies()
	}
	s.turn++
	s.snapshotTurn(ctx, s.turn)
	s.running = true
}

// EndTurn records how the turn left the project, so that what changes from now
// on is known not to be its doing. A turn that has ended already stays as it is.
func (s *Store) EndTurn(ctx context.Context) {
	if !s.running {
		return
	}
	s.running = false
	s.markCopies()
	if spans := s.spans[s.turn]; s.shadow != nil && len(spans) > 0 {
		if commit, err := s.shadow.Snapshot(ctx, s.turn); err == nil {
			spans[len(spans)-1].To = commit
		}
	}
	// Without the record the turn has no known end, and a rewind says so.
	_ = s.saveManifest()
}

// ResumeTurn goes on with the current turn after it stopped to wait. A turn that
// never stopped, because it only changed to another model, just goes on.
func (s *Store) ResumeTurn(ctx context.Context) {
	if s.running {
		return
	}
	if s.turn == 0 {
		s.BeginTurn(ctx)
		return
	}
	s.running = true
	for i, e := range s.entries {
		if e.Turn != s.turn {
			continue
		}
		switch e.After {
		case "":
			s.entries[i].After = afterUnknown
		case fingerprint(e.Path), afterUnknown:
		default:
			s.entries[i].After = afterOwnChange
		}
	}
	if s.shadow != nil {
		began, begun := s.snapshots[s.turn]
		if begun && len(s.spans[s.turn]) == 0 {
			s.spans[s.turn] = []Span{{From: began}}
		}
		commit, err := s.shadow.Snapshot(ctx, s.turn)
		if err == nil && !begun {
			s.snapshots[s.turn] = commit
		}
		s.spans[s.turn] = append(s.spans[s.turn], Span{From: commit})
	}
	_ = s.saveManifest()
}

// markCopies notes how each file copied in this turn is now.
func (s *Store) markCopies() {
	for i, e := range s.entries {
		if e.Turn == s.turn && e.After != afterOwnChange && e.After != afterUnknown {
			s.entries[i].After = fingerprint(e.Path)
		}
	}
}

// missing is the fingerprint of a file that is not there.
const missing = "missing"

// fingerprint tells one state of a file from another.
func fingerprint(path string) string {
	info, err := os.Stat(path)
	if os.IsNotExist(err) || errors.Is(err, syscall.ENOTDIR) {
		return missing
	}
	if err != nil || !info.Mode().IsRegular() { // reading a pipe would wait for ever
		return "unreadable"
	}
	f, err := os.Open(path)
	if err != nil {
		return "unreadable"
	}
	defer func() { _ = f.Close() }()
	hash := sha256.New()
	if _, err := io.Copy(hash, f); err != nil {
		return "unreadable"
	}
	return hex.EncodeToString(hash.Sum(nil))
}

// ended reports whether it is known when the turn ran and when it did not.
func (s *Store) ended(turn int) bool {
	for _, e := range s.entries {
		if e.Turn == turn && (e.After == "" || e.After == afterUnknown) {
			return false
		}
	}
	if _, snapshot := s.snapshots[turn]; !snapshot {
		return true
	}
	spans := s.spans[turn]
	return len(spans) > 0 && !slices.ContainsFunc(spans, func(p Span) bool { return p.From == "" || p.To == "" })
}

// lastTurn is the most recent turn that has not been taken back, or -1.
func (s *Store) lastTurn() int {
	last := -1
	for _, e := range s.entries {
		last = max(last, e.Turn)
	}
	for turn := range s.snapshots {
		last = max(last, turn)
	}
	return last
}

// RewindLastTurn puts back what the most recent turn changed and drops its
// record. It returns the files that are as the turn found them; those that changed
// again after it, which have that change still and the turn's no more; and why each
// other one was left as it is. Only a rewind of all puts everything back.
//
// When it is not known where the turn ended, nothing is touched and the error is
// an *UnknownEnd that says which files are in question.
func (s *Store) RewindLastTurn(ctx context.Context, all bool) (restored, parted []string, kept map[string]string, err error) {
	last := s.lastTurn()
	if last == -1 {
		return nil, nil, nil, nil
	}
	commit, snapshot := s.snapshots[last]
	if snapshot && s.shadow == nil {
		return nil, nil, nil, fmt.Errorf("checkpoint: turn %d was captured as a whole-tree snapshot, "+
			"and this session can no longer read the store that holds it", last)
	}
	switch {
	case all && snapshot:
		restored, err = s.rewindSnapshot(ctx, last, commit)
	case all:
		restored, err = s.restoreEntries(last, nil)
	case !s.ended(last):
		err = s.inQuestion(ctx, last)
	default:
		restored, parted, kept, err = s.takeBack(ctx, last)
	}
	if err != nil {
		return restored, parted, kept, err
	}
	delete(s.snapshots, last)
	delete(s.spans, last)
	return restored, parted, kept, s.forgetEntries(last)
}

// inQuestion refuses to take back a turn whose end is not known, unless nothing
// is different from where it began.
func (s *Store) inQuestion(ctx context.Context, turn int) error {
	var names []string
	if commit, snapshot := s.snapshots[turn]; snapshot {
		var err error
		if names, err = s.shadow.ChangedSince(ctx, commit); err != nil {
			return err
		}
	}
	for _, e := range s.entries {
		if name := s.nameOf(e.Path); e.Turn == turn && !slices.Contains(names, name) && !s.asRecorded(e) {
			names = append(names, name)
		}
	}
	if len(names) == 0 {
		return nil
	}
	slices.Sort(names)
	return &UnknownEnd{Files: names}
}

// UnknownEnd is the refusal to take back a turn that did not say where it ended:
// kolk was killed in it, or it was recorded before turns said so. What it changed
// cannot be told from what changed since, so nothing was touched.
type UnknownEnd struct {
	Files []string // what is not as it was when the turn began
}

func (e *UnknownEnd) Error() string {
	return "it is not known when the turn ended, so what it changed cannot be told from what changed since: " + strings.Join(e.Files, ", ")
}

// asRecorded reports whether the file is again what it was when it was copied.
func (s *Store) asRecorded(e Entry) bool {
	if !e.Existed {
		return fingerprint(e.Path) == missing
	}
	return fingerprint(e.Path) == fingerprint(filepath.Join(s.dir, e.Backup))
}

// takeBack puts back what the turn changed and nobody has changed since. Out of a
// file that somebody has, it takes the turn's part, where the two can be told apart.
func (s *Store) takeBack(ctx context.Context, turn int) (restored, parted []string, kept map[string]string, err error) {
	changes, err := s.changesOf(ctx, s.spans[turn])
	if err != nil {
		return nil, nil, nil, err
	}
	kept = map[string]string{}
	restored, err = s.restoreEntries(turn, func(e Entry) bool {
		name := s.nameOf(e.Path)
		if changes.covers(name) {
			return false
		}
		// A file that is not there holds nobody's work, and its copy may be all
		// that is left of it. One that changed while the turn waited has no
		// fingerprint to be equal to.
		if now := fingerprint(e.Path); now != missing && now != e.After {
			kept[s.shownAs(turn, e.Path)] = changedLater
			return false
		}
		return true
	})
	for i, path := range restored {
		restored[i] = s.shownAs(turn, path)
	}
	if err != nil {
		return restored, parted, kept, err
	}
	var back []heldFile
	var both []string
	for _, name := range changes.names() {
		f := changes.files[name]
		switch {
		case changes.hidden[name]:
		case !changes.differs[name]:
			if f.kind != Created {
				restored = append(restored, name)
			}
		case f.mode == "160000" || isRepository(s.shadow.absolute(name)):
			kept[name] = repository
		case changes.later[name] && s.shadow.reachable(name) && isThere(s.shadow.absolute(name)):
			both = append(both, name)
		default:
			back = append(back, f)
		}
	}
	if len(back) > 0 {
		done, blocked, err := s.shadow.putBack(ctx, s.spans[turn][0].From, back, changes.removed)
		restored = append(restored, done...)
		for _, name := range blocked {
			kept[name] = inTheWay
		}
		if err != nil {
			return restored, parted, kept, err
		}
	}
	for _, name := range both {
		why, err := s.shadow.takeOut(ctx, name, changes.steps[name])
		if err != nil {
			return restored, parted, kept, err
		}
		if why != "" {
			kept[name] = why
		} else {
			parted = append(parted, name)
		}
	}
	return restored, parted, kept, nil
}

// shownAs is a file's name in what a rewind returns: from the project root for a
// turn with a snapshot, as it was recorded for one without.
func (s *Store) shownAs(turn int, path string) string {
	if _, snapshot := s.snapshots[turn]; snapshot {
		return s.nameOf(path)
	}
	return path
}

func isRepository(path string) bool { return isThere(filepath.Join(path, ".git")) }

// isThere reports whether something has that name, a link to nothing included.
func isThere(path string) bool {
	_, err := os.Lstat(path)
	return err == nil
}

// turnChanges is what a turn's snapshots say about it.
type turnChanges struct {
	files   map[string]heldFile   // what it changed, as it was before
	steps   map[string][]heldFile // the same, for each time it ran
	removed map[string]bool       // of those, what it left deleted
	later   map[string]bool       // what changed when the turn was not running
	differs map[string]bool       // what is not now as it was when the turn began
	// hidden is what the turn let git see by changing the ignore rules. It was
	// there before, for all a snapshot knows, so it is not the turn's to remove.
	hidden map[string]bool
}

// covers reports whether the snapshots know about a file, so that its copy, if
// there is one, has nothing to add.
func (c turnChanges) covers(name string) bool {
	_, changed := c.files[name]
	return changed && !c.hidden[name]
}

func (c turnChanges) names() []string {
	var names []string
	for name := range c.files {
		names = append(names, name)
	}
	slices.Sort(names)
	return names
}

func (s *Store) changesOf(ctx context.Context, spans []Span) (turnChanges, error) {
	c := turnChanges{files: map[string]heldFile{}, steps: map[string][]heldFile{}, removed: map[string]bool{}, later: map[string]bool{}, differs: map[string]bool{}}
	if len(spans) == 0 {
		return c, nil
	}
	var commits []string
	for _, span := range spans {
		commits = append(commits, span.From, span.To)
	}
	between, err := s.shadow.between(ctx, commits)
	if err != nil {
		return c, err
	}
	now, err := s.shadow.since(ctx, commits[len(commits)-1])
	if err != nil {
		return c, err
	}
	start, err := s.shadow.since(ctx, commits[0])
	if err != nil {
		return c, err
	}
	rules, made := false, []string(nil)
	for i, files := range append(between, now) {
		for _, f := range files {
			if i%2 == 1 {
				c.later[f.name] = true
				continue
			}
			c.steps[f.name] = append(c.steps[f.name], f)
			if _, known := c.files[f.name]; !known {
				c.files[f.name] = f
				if f.kind == Created {
					made = append(made, f.name)
				}
			}
			c.removed[f.name] = f.kind == Deleted
			rules = rules || path.Base(f.name) == ".gitignore"
		}
	}
	for _, f := range start {
		c.differs[f.name] = true
	}
	if rules && len(made) > 0 {
		c.hidden, err = s.shadow.ignoredAt(ctx, commits[0], made)
	}
	return c, err
}
