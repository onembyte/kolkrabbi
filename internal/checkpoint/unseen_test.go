package checkpoint

import (
	"context"
	"testing"
)

// unseen checks what the store says of an undo, and of a rewind and one of all, before
// any of them.
func (s session) unseen(undo, rewind, all bool) {
	s.t.Helper()
	if got := s.store.LastTurnUnseen(); got != undo {
		s.t.Errorf("undo: %v, want %v", got, undo)
	}
	if _, _, got := s.store.NextRewind(context.Background(), false); got != rewind {
		s.t.Errorf("rewind: %v, want %v", got, rewind)
	}
	if _, _, got := s.store.NextRewind(context.Background(), true); got != all {
		s.t.Errorf("rewind all: %v, want %v", got, all)
	}
}

// saw is a turn in which nothing ran but kolk's own edits.
func (s session) saw(files ...string) {
	s.t.Helper()
	s.store.BeginTurn(context.Background())
	for _, name := range files {
		edit(s.t, s.store, s.project, name, "by a turn\n")
	}
	s.store.SawAll()
	s.store.EndTurn(context.Background())
}

// A snapshot has whatever a turn changed. Without one there are only the copies of what
// kolk edits, and a store knows that this is all when it is told, and not before.
func TestWhatATurnWithoutASnapshotMayHaveChanged(t *testing.T) {
	t.Parallel()
	eachWay(t, func(t *testing.T, s session) {
		blind := s.store.shadow == nil
		s.unseen(false, false, false)
		s.saw("one.txt")
		s.unseen(false, false, false)
		s.saw()
		s.unseen(false, false, false)
		s.turn("two.txt")
		s.unseen(blind, blind, blind)
		s.again().unseen(blind, blind, blind)

		// It ran, whatever was said of the ones after it.
		s.saw()
		s.unseen(false, blind, blind)
		s.saw("three.txt")
		s.unseen(false, false, false)
		s.takes("rewind", []string{"three.txt"}, nil)
		s.unseen(false, blind, blind)
	})
}

// Nobody has said that a turn is over in which kolk was killed. One that waited and goes on
// is as open as at first.
func TestATurnWithoutASnapshotThatDidNotSaySo(t *testing.T) {
	t.Parallel()
	eachWay(t, func(t *testing.T, s session) {
		blind := s.store.shadow == nil
		s.saw("one.txt")
		s.store.ResumeTurn(context.Background())
		s.store.EndTurn(context.Background())
		s.unseen(blind, blind, blind)

		s.store.BeginTurn(context.Background())
		s.store.SawAll()
		s = s.again()
		s.unseen(blind, blind, blind)
	})
}

// What a rewind took back with a snapshot was all of it, though the snapshot is gone.
func TestATurnThatARewindTookBackHidesNothing(t *testing.T) {
	t.Parallel()
	gitOr(t, "git is required for the shadow store")
	for _, command := range []string{"rewind", "rewind all"} {
		store, project := freshProject(t)
		s := session{t, store, project}
		s.turn("one.txt")
		s.turn("two.txt")
		s.turn()
		s.takes(command, []string{"two.txt"}, nil)
		s.unseen(false, false, false)
		s.again().unseen(false, false, false)
	}
}

// Once the snapshots have stopped, a rewind of the turn before leaves what a command did
// since. One of all has the snapshot to go back to, and leaves nothing.
func TestWhatARewindPastATurnWithoutASnapshotLeaves(t *testing.T) {
	t.Parallel()
	gitOr(t, "git is required for the shadow store")
	store, project := freshProject(t)
	s := session{t, store, project}
	s.turn("both.txt")
	s.turn("kept.txt")
	over := stopped(t, s)
	put(t, project, "command.txt", "by a command\n")
	store.EndTurn(context.Background())
	over()
	s.unseen(true, true, false)
	put(t, project, "kept.txt", "my own\n")
	s.takes("rewind", nil, []string{"kept.txt"})
	s.unseen(true, true, false)
	s.takes("rewind all", []string{"command.txt", "kept.txt"}, nil)
	holds(t, project, map[string]string{"command.txt": "", "kept.txt": "one\n"})
}

// What a rewind left is finished by one of all, and that is about the turn it was for,
// whatever there is of the turns before it.
func TestARewindThatFinishesOneWithoutASnapshot(t *testing.T) {
	t.Parallel()
	gitOr(t, "git is required for the shadow store")
	for _, snapshot := range []bool{true, false} {
		store, project := freshProject(t)
		s := session{t, store, project}
		var over func()
		if snapshot {
			s.turn("kept.txt")
			over = stopped(t, s)
			store.EndTurn(context.Background())
		} else {
			s.turn("before.txt")
			over = stopped(t, s)
			edit(t, store, project, "kept.txt", "by a turn\n")
			store.EndTurn(context.Background())
		}
		over()
		put(t, project, "kept.txt", "my own\n")
		s.takes("rewind", nil, []string{"kept.txt"})
		s.unseen(true, true, !snapshot)
	}
}

// There is nothing to take back, and that is not to say that nothing was changed.
func TestNoRewindForWhatNobodySaw(t *testing.T) {
	t.Parallel()
	eachWay(t, func(t *testing.T, s session) {
		s.saw()
		over := func() {}
		if s.store.shadow != nil {
			over = stopped(t, s)
		} else {
			s.store.BeginTurn(context.Background())
		}
		put(t, s.project, "command.txt", "by a command\n")
		s.store.EndTurn(context.Background())
		over()
		if _, found, unseen := s.store.NextRewind(context.Background(), true); found || !unseen {
			t.Errorf("found %v, unseen %v", found, unseen)
		}
		s.unseen(true, true, true)
		s.takes("undo", nil, nil)
		s.unseen(false, false, false)
	})
}
