package checkpoint

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func cancelled() context.Context {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	return ctx
}

// Somebody who cancels a turn says nothing about the store. The turn has done nothing, and
// the ones before and after it can be taken back as ever.
func TestACancelledTurnDoesNotStopTheSnapshots(t *testing.T) {
	t.Parallel()
	for _, command := range everyRewind {
		t.Run(command, func(t *testing.T) {
			t.Parallel()
			eachWay(t, func(t *testing.T, s session) {
				strategy, notice := s.store.Strategy(), s.store.Notice()
				s.turn("kept.txt")
				put(t, s.project, "mine.txt", "my own\n")
				s.store.BeginTurn(cancelled())
				s.store.EndTurn(context.Background())
				if s.store.Strategy() != strategy || s.store.Notice() != notice {
					t.Fatalf("%s: %q", s.store.Strategy(), s.store.Notice())
				}
				s = s.again()
				s.turn("later.txt")
				s.takes(command, []string{"later.txt"}, nil)
				if command == "undo" || command == "undo all" {
					s.takes(command, nil, nil) // the one that was cancelled
				}
				if command == "rewind all" || command == "undo all" {
					return // all of it goes back, my own file as well
				}
				s.takes(command, []string{"kept.txt"}, nil)
				holds(t, s.project, map[string]string{"kept.txt": "one\n", "later.txt": "", "mine.txt": "my own\n"})
			})
		})
	}
}

// A turn that waited and was to go on is where it was when that is cancelled. What the
// person did in between is still theirs.
func TestACancelledResumeLeavesTheTurnAsItWas(t *testing.T) {
	t.Parallel()
	for _, command := range []string{"undo", "rewind"} {
		t.Run(command, func(t *testing.T) {
			t.Parallel()
			eachWay(t, func(t *testing.T, s session) {
				s.turn("kept.txt")
				put(t, s.project, "mine.txt", "my own\n")
				s.store.ResumeTurn(cancelled())
				s.store.EndTurn(context.Background())
				put(t, s.project, "more.txt", "my own\n")
				s = s.again()
				s.takes(command, []string{"kept.txt"}, nil)
				holds(t, s.project, map[string]string{"kept.txt": "one\n", "mine.txt": "my own\n", "more.txt": "my own\n"})
			})
		})
	}
}

// Git is in the middle of it then, and has a lock on the store.
func TestASnapshotThatIsCancelledHalfWay(t *testing.T) {
	t.Parallel()
	gitOr(t, "git is required for the shadow store")
	store, project := freshProject(t)
	for n := range 3000 {
		put(t, project, fmt.Sprintf("many%d.txt", n), fmt.Sprintf("%d\n", n))
	}
	lock := filepath.Join(store.shadow.dir, "index.lock")
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	begun := make(chan bool)
	go func() {
		for end := time.Now().Add(20 * time.Second); time.Now().Before(end); time.Sleep(time.Millisecond) {
			if _, err := os.Stat(lock); err == nil {
				cancel()
				begun <- true
				return
			}
		}
		begun <- false
	}()
	store.BeginTurn(ctx)
	if !<-begun {
		t.Fatal("git never had a lock on the store")
	}
	store.EndTurn(context.Background())
	if _, err := os.Stat(lock); err == nil {
		t.Error("git still has a lock on the store")
	}
	s := session{t, store, project}
	s.turn("kept.txt")
	if store.Notice() != "" {
		t.Fatalf("the snapshots stopped: %s", store.Notice())
	}
	s.takes("undo", []string{"kept.txt"}, nil)
}

// When the store fails, the turn goes on all the same, and nobody knows from where. That is
// not a turn that was cancelled.
func TestAResumeThatTheStoreMissedIsNotCancelled(t *testing.T) {
	t.Parallel()
	gitOr(t, "git is required for the shadow store")
	store, project := freshProject(t)
	s := session{t, store, project}
	s.turn("kept.txt")
	put(t, project, "mine.txt", "my own\n")
	put(t, store.shadow.dir, "index.lock", "")
	store.ResumeTurn(context.Background())
	put(t, project, "later.txt", "by a command\n")
	remove(t, store.shadow.dir, "index.lock")
	store.EndTurn(context.Background())

	var unknown *UnknownEnd
	if _, _, _, err := store.UndoLastTurn(context.Background(), false); !errors.As(err, &unknown) {
		t.Errorf("it is taken back as if all of it were known: %v", err)
	}
	holds(t, project, map[string]string{"kept.txt": "by a turn\n", "mine.txt": "my own\n", "later.txt": "by a command\n"})
}
