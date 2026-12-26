package checkpoint

import (
	"context"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
)

// leftover is what is still on record of a turn that was taken back, because some
// of its files were left as they were. Only a rewind of all has a use for it.
type leftover struct {
	Turn    int         `json:"turn"`
	Commit  string      `json:"commit,omitempty"` // where the turn began; empty when it has copies alone
	Entries []Entry     `json:"entries,omitempty"`
	Moved   []movedFile `json:"moved,omitempty"`
}

// RewindLastTurn puts back what a turn changed and drops its record: the last one
// that changed a file, whatever the conversation still says about it. The record of
// the turns after it goes as well: they only talked. It returns the files
// it put back; those that changed again after the turn, which have that change still
// and the turn's no more; and why each other one was left as it is, those among them
// that git ignores and nothing has a copy of. A file that was
// as the turn found it already is none of these.
//
// Only a rewind of all puts everything back, but for a repository inside the project.
// When the rewind or undo before it left files, it finishes that one, and goes no
// further.
//
// When it is not known where the turn ended, nothing is touched and the error is
// an *UnknownEnd that says which files are in question.
func (s *Store) RewindLastTurn(ctx context.Context, all bool) (restored, parted []string, kept map[string]string, err error) {
	if all && s.left != nil {
		restored, kept, err = s.finish(ctx)
		return restored, nil, kept, err
	}
	return s.rewindTurn(ctx, s.lastChanged(ctx), all)
}

// NextRewind is how many turns of the conversation came after the one that
// RewindLastTurn takes back, and whether there is one. Unseen is set when that turn,
// or one after it, may have changed files that nothing is known of, and that will be as
// they are. A rewind of all has them back too, when it has a snapshot to go back to.
func (s *Store) NextRewind(ctx context.Context, all bool) (after int, found, unseen bool) {
	turn := s.lastChanged(ctx)
	commit := s.snapshots[turn]
	if all && s.left != nil {
		turn, commit = s.left.Turn, s.left.Commit
	}
	if turn < 0 {
		return 0, false, s.Unseen()
	}
	for _, standing := range s.standing {
		if standing > turn {
			after++
		}
	}
	return after, true, (!all || commit == "") && s.unseenSince(turn)
}

// UndoLastTurn is RewindLastTurn for the last turn of the conversation, which is
// about to lose it. The files of that turn can be back already, and a turn that
// only talked has none.
func (s *Store) UndoLastTurn(ctx context.Context, all bool) (restored, parted []string, kept map[string]string, err error) {
	if all && s.left != nil {
		gone := s.Unfinished()
		if restored, kept, err = s.finish(ctx); err != nil || gone {
			return restored, nil, kept, err
		}
		return restored, nil, kept, s.dropStanding()
	}
	if restored, parted, kept, err = s.rewindTurn(ctx, s.lastStanding(), all); err != nil {
		return restored, parted, kept, err
	}
	return restored, parted, kept, s.dropStanding()
}

// Unfinished reports whether an undo left files of a turn that the conversation
// does not have any more. Then an undo of all is about those files alone.
func (s *Store) Unfinished() bool {
	return s.left != nil && !slices.Contains(s.standing, s.left.Turn)
}

// dropStanding records that the conversation has lost its last turn.
func (s *Store) dropStanding() error {
	if len(s.standing) == 0 {
		return nil
	}
	s.standing = s.standing[:len(s.standing)-1]
	return s.saveManifest()
}

// lastStanding is the last turn of the conversation. A session from a version that
// did not count them has only its records to go by.
func (s *Store) lastStanding() int {
	if n := len(s.standing); n > 0 {
		return s.standing[n-1]
	}
	return s.lastRecorded()
}

// LastTurnTasks are the subagents that worked in the last turn of the conversation,
// by the number that RewindTask takes.
func (s *Store) LastTurnTasks() []int {
	var tasks []int
	turn := s.lastStanding()
	for i, task := range s.tasks {
		if task.Turn == turn {
			tasks = append(tasks, i+1)
		}
	}
	return tasks
}

// lastRecorded is the most recent turn whose files have not been taken back, or -1.
func (s *Store) lastRecorded() int { return s.recordedBefore(s.turn + 1) }

func (s *Store) recordedBefore(end int) int {
	last := -1
	for _, e := range s.entries {
		if e.Turn < end {
			last = max(last, e.Turn)
		}
	}
	for turn := range s.snapshots {
		if turn < end {
			last = max(last, turn)
		}
	}
	return last
}

// lastChanged is the most recent turn on record that changed a file, or -1. Where
// there is a repository, a turn that only talked is on record too.
func (s *Store) lastChanged(ctx context.Context) int {
	turn := s.lastRecorded()
	for turn >= 0 && s.onlyTalked(ctx, turn) {
		turn = s.recordedBefore(turn)
	}
	return turn
}

// onlyTalked reports whether it is certain that a turn changed nothing that can be put
// back: it has an end, no file of it was copied, it moved none that git ignores, and
// its snapshots are alike each time it ran.
func (s *Store) onlyTalked(ctx context.Context, turn int) bool {
	if _, snapshot := s.snapshots[turn]; !snapshot || s.shadow == nil || !s.ended(turn) || len(s.copiesOf(turn)) > 0 {
		return false
	}
	var commits []string
	for _, span := range s.spans[turn] {
		if len(span.Moved) > 0 {
			return false
		}
		commits = append(commits, span.From, span.To)
	}
	steps, err := s.shadow.between(ctx, commits)
	for i := 0; i < len(steps); i += 2 {
		if len(steps[i]) > 0 {
			return false
		}
	}
	return err == nil
}

func (s *Store) copiesOf(turn int) []Entry {
	var copies []Entry
	for _, e := range s.entries {
		if e.Turn == turn {
			copies = append(copies, e)
		}
	}
	return copies
}

func (s *Store) rewindTurn(ctx context.Context, turn int, all bool) (restored, parted []string, kept map[string]string, err error) {
	commit, snapshot := s.snapshots[turn]
	copies := s.copiesOf(turn)
	switch {
	case !snapshot && len(copies) == 0:
		return nil, nil, nil, nil
	case snapshot && s.shadow == nil:
		return nil, nil, nil, unreadable(turn)
	case all && snapshot:
		restored, kept, err = s.rewindSnapshot(ctx, turn, copies, s.movedIn(turn), commit)
	case all:
		restored, kept, err = s.restoreCopies(copies)
	case !s.ended(turn):
		err = s.inQuestion(ctx, turn)
	default:
		restored, parted, kept, err = s.takeBack(ctx, turn)
	}
	if err != nil {
		return restored, parted, kept, err
	}
	left := false
	for _, why := range kept {
		left = left || !all && !Settled(why)
	}
	if snapshot {
		for name, how := range s.lost(turn) {
			if _, said := kept[name]; !said {
				kept[name] = how
			}
		}
	}
	return restored, parted, kept, s.forget(turn, left)
}

func unreadable(turn int) error {
	return fmt.Errorf("checkpoint: turn %d was captured as a whole-tree snapshot, "+
		"and this session can no longer read the store that holds it", turn)
}

// restoreCopies puts back every file that has a copy among these, where that is all there is.
func (s *Store) restoreCopies(copies []Entry) (restored []string, kept map[string]string, err error) {
	restored, locked, err := s.restoreEntries(copies, nil)
	kept = map[string]string{}
	for _, path := range locked {
		kept[path] = Locked
	}
	return restored, kept, err
}

// forget drops the record of a turn that has been taken back, its subagents'
// included, and the snapshots of any turn after it: those have in them what this one
// did, and an undo would bring it back. When files of it were left, or of a later one, what a rewind of all
// needs is put aside: where this turn began, because the later one began with what
// this one had done.
//
// The record goes first: a copy nothing names is litter, and a name without its
// copy is a rewind that cannot be done.
func (s *Store) forget(turn int, left bool) error {
	copies := s.copiesOf(turn)
	if left || s.left != nil {
		aside := &leftover{Turn: turn, Commit: s.snapshots[turn], Entries: copies}
		moved := s.movedIn(turn)
		if s.left != nil {
			moved = append(s.left.Moved, moved...)
			aside.Entries = append(aside.Entries, s.left.Entries...)
		}
		aside.Moved = moved
		s.left, copies = aside, nil
	}
	for t := range s.snapshots {
		if t >= turn {
			s.seen = append(s.seen, t) // the snapshot had all that it changed
			delete(s.snapshots, t)
		}
	}
	maps.DeleteFunc(s.spans, func(t int, _ []Span) bool { return t >= turn })
	s.entries = slices.DeleteFunc(s.entries, func(e Entry) bool { return e.Turn == turn })
	for i := range s.tasks {
		if s.tasks[i].Turn == turn {
			s.tasks[i].Consumed = true
		}
	}
	return s.saveWithout(copies)
}

// finish puts back what the rewind before this one left, with whatever else has
// changed since the turn began.
func (s *Store) finish(ctx context.Context) (restored []string, kept map[string]string, err error) {
	left := s.left
	switch {
	case left.Commit == "":
		restored, kept, err = s.restoreCopies(left.Entries)
	case s.shadow == nil:
		err = unreadable(left.Turn)
	default:
		restored, kept, err = s.rewindSnapshot(ctx, left.Turn, left.Entries, left.Moved, left.Commit)
	}
	if err != nil {
		return restored, nil, err
	}
	return restored, kept, s.forgetLeft()
}

func (s *Store) forgetLeft() error {
	if s.left == nil {
		return nil
	}
	copies := s.left.Entries
	s.left = nil
	return s.saveWithout(copies)
}

// saveWithout records the store as it is, and then removes copies it no longer names.
func (s *Store) saveWithout(copies []Entry) error {
	if err := s.saveManifest(); err != nil {
		return err
	}
	for _, e := range copies {
		if e.Backup != "" {
			_ = os.Remove(filepath.Join(s.dir, e.Backup))
		}
	}
	return nil
}
