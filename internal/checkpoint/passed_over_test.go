package checkpoint

import (
	"context"
	"errors"
	"testing"
)

// In a repository a turn that only talked is on record too, and a rewind took that
// one back: it said that there was nothing, and the next one took back the edits.
func TestARewindIsForTheLastTurnThatChangedFiles(t *testing.T) {
	t.Parallel()
	for _, command := range []string{"rewind", "rewind all"} {
		t.Run(command, func(t *testing.T) {
			t.Parallel()
			eachWay(t, func(t *testing.T, s session) {
				s.turn("one.txt")
				s.turn("kept.txt", ".env")
				s.turn()
				s.turn()
				s = s.again()
				s.takes(command, []string{".env", "kept.txt"}, nil)
				holds(t, s.project, map[string]string{"kept.txt": "one\n", ".env": "KEY=original\n", "one.txt": "by a turn\n"})
				s = s.again()
				s.takes(command, []string{"one.txt"}, nil)
				s.takes(command, nil, nil)
			})
		})
	}
}

// The snapshots of a turn that is passed over have the edits in them.
func TestWhatARewindTookBackStaysBack(t *testing.T) {
	t.Parallel()
	for _, command := range everyRewind {
		t.Run(command, func(t *testing.T) {
			t.Parallel()
			eachWay(t, func(t *testing.T, s session) {
				s.turn("kept.txt", "made.txt")
				s.turn()
				s.takes("rewind", []string{"kept.txt", "made.txt"}, nil)
				s = s.again()
				if n := len(s.store.snapshots) + len(s.store.spans) + backups(t, s.store); n != 0 {
					t.Errorf("%d records are left of the two turns", n)
				}
				s.takes(command, nil, nil)
				s.takes(command, nil, nil)
				holds(t, s.project, map[string]string{"kept.txt": "one\n", "made.txt": ""})
			})
		})
	}
}

func TestARewindPastAQuestionLeavesOwnChanges(t *testing.T) {
	t.Parallel()
	eachWay(t, func(t *testing.T, s session) {
		s.turn("kept.txt", ".env", "made.txt")
		put(t, s.project, ".env", "MINE\n")
		s.turn()
		put(t, s.project, "kept.txt", "MINE\n")
		s.takes("rewind", []string{"made.txt"}, []string{".env", "kept.txt"})
		holds(t, s.project, map[string]string{"kept.txt": "MINE\n", ".env": "MINE\n", "made.txt": ""})
		s = s.again()
		s.takes("rewind all", []string{".env", "kept.txt"}, nil)
		holds(t, s.project, map[string]string{"kept.txt": "one\n", ".env": "KEY=original\n"})
	})
}

func TestATurnThatChangedOneFileInItsSecondPartIsNotPassedOver(t *testing.T) {
	t.Parallel()
	eachWay(t, func(t *testing.T, s session) {
		s.turn("one.txt")
		s.turn()
		s.store.ResumeTurn(context.Background())
		edit(t, s.store, s.project, "kept.txt", "by a turn\n")
		s.store.EndTurn(context.Background())
		s.takes("rewind", []string{"kept.txt"}, nil)
		s.takes("rewind", []string{"one.txt"}, nil)
	})
}

// What the person changed while a turn waited is not the turn's.
func TestATurnThatOnlyWaitedIsPassedOver(t *testing.T) {
	t.Parallel()
	eachWay(t, func(t *testing.T, s session) {
		s.turn("one.txt")
		s.turn()
		put(t, s.project, "kept.txt", "MINE\n")
		s.store.ResumeTurn(context.Background())
		s.store.EndTurn(context.Background())
		s.takes("rewind", []string{"one.txt"}, nil)
		holds(t, s.project, map[string]string{"kept.txt": "MINE\n"})
	})
}

// One that is refused has passed nothing over yet.
func TestARefusedRewindPastAQuestionCanBeSaidAgain(t *testing.T) {
	t.Parallel()
	eachWay(t, func(t *testing.T, s session) {
		s.store.BeginTurn(context.Background())
		edit(t, s.store, s.project, "kept.txt", "by a turn\n")
		s = s.again() // it was killed there
		s.turn()
		for range 2 {
			var unknown *UnknownEnd
			if _, _, _, err := s.store.RewindLastTurn(context.Background(), false); !errors.As(err, &unknown) {
				t.Fatalf("err %v, want a refusal", err)
			}
			if after, found, _ := s.store.NextRewind(context.Background(), false); after != 1 || !found {
				t.Errorf("the next rewind is for the turn %d from the end, %v", after, found)
			}
		}
		s.takes("rewind all", []string{"kept.txt"}, nil)
	})
}

func TestWhichTurnTheNextRewindIsFor(t *testing.T) {
	t.Parallel()
	eachWay(t, func(t *testing.T, s session) {
		next := func(all bool, wantAfter int, wantFound bool) {
			t.Helper()
			if after, found, _ := s.store.NextRewind(context.Background(), all); after != wantAfter || found != wantFound {
				t.Errorf("all %v: %d turns after it, %v; want %d, %v", all, after, found, wantAfter, wantFound)
			}
		}
		next(false, 0, false)
		s.turn()
		next(false, 0, false)
		next(true, 0, false)
		s.turn("one.txt")
		next(false, 0, true)
		s.turn("kept.txt")
		s.turn()
		s.turn()
		next(false, 2, true)
		put(t, s.project, "kept.txt", "MINE\n")
		s.takes("rewind", nil, []string{"kept.txt"})
		next(false, 3, true) // one.txt
		next(true, 2, true)  // what the rewind left of kept.txt
		s = s.again()
		s.takes("rewind all", []string{"kept.txt"}, nil)
		next(true, 3, true)
		s.takes("undo", nil, nil)
		next(false, 2, true)
		s.takes("rewind", []string{"one.txt"}, nil)
		next(false, 0, false)
	})
}
