package checkpoint

import (
	"context"
	"encoding/json"
	"errors"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// session is a project with a store, in a repository or outside one.
type session struct {
	t       *testing.T
	store   *Store
	project string
}

func eachWay(t *testing.T, run func(*testing.T, session)) {
	t.Helper()
	t.Run("in a repository", func(t *testing.T) {
		t.Parallel()
		gitOr(t, "git is required for the shadow store")
		store, project := freshProject(t)
		run(t, session{t, store, project})
	})
	t.Run("outside one", func(t *testing.T) {
		t.Parallel()
		store, err := Open(t.TempDir())
		if err != nil {
			t.Fatal(err)
		}
		project := t.TempDir()
		put(t, project, "kept.txt", "one\n")
		put(t, project, ".env", "KEY=original\n")
		run(t, session{t, store, project})
	})
}

// turn is one turn that writes the files it is given, or only talks.
func (s session) turn(files ...string) {
	s.t.Helper()
	s.store.BeginTurn(context.Background())
	for _, name := range files {
		edit(s.t, s.store, s.project, name, "by a turn\n")
	}
	s.store.EndTurn(context.Background())
}

// takes checks one undo or rewind: which files are back, and which were left.
func (s session) takes(command string, back, left []string) {
	s.t.Helper()
	all := strings.HasSuffix(command, " all")
	take := s.store.UndoLastTurn
	if strings.HasPrefix(command, "rewind") {
		take = s.store.RewindLastTurn
	}
	restored, _, kept, err := take(context.Background(), all)
	if err != nil {
		s.t.Fatalf("%s: %v", command, err)
	}
	for i, name := range restored {
		restored[i] = strings.TrimPrefix(filepath.ToSlash(name), filepath.ToSlash(s.project)+"/")
	}
	slices.Sort(restored)
	keptNames := slices.Sorted(maps.Keys(kept))
	for i, name := range keptNames {
		keptNames[i] = strings.TrimPrefix(filepath.ToSlash(name), filepath.ToSlash(s.project)+"/")
	}
	if !slices.Equal(restored, back) || !slices.Equal(keptNames, left) {
		s.t.Errorf("%s: %q are back and %q left, want %q and %q", command, restored, keptNames, back, left)
	}
}

func (s session) again() session {
	s.t.Helper()
	store, err := Open(s.store.dir)
	if err != nil {
		s.t.Fatal(err)
	}
	if s.store.shadow != nil {
		store.UseShadow(context.Background(), s.project)
	}
	return session{s.t, store, s.project}
}

// An undo that left a file of the last turn is finished by the next one of all.
// It is not one more turn.
func TestAnUndoOfAllFinishesTheOneThatLeftFiles(t *testing.T) {
	t.Parallel()
	eachWay(t, func(t *testing.T, s session) {
		s.turn("one.txt")
		s.turn()
		s.turn("kept.txt", ".env", "two.txt")
		put(t, s.project, "kept.txt", "MINE\n")
		put(t, s.project, ".env", "MINE\n")
		if s.store.Unfinished() {
			t.Error("unfinished before anything was taken back")
		}
		s.takes("undo", []string{"two.txt"}, []string{".env", "kept.txt"})
		if !s.store.Unfinished() {
			t.Error("two files were left, and nothing is unfinished")
		}
		s = s.again() // it is remembered with the session
		s.takes("undo all", []string{".env", "kept.txt"}, nil)
		holds(t, s.project, map[string]string{"kept.txt": "one\n", ".env": "KEY=original\n", "one.txt": "by a turn\n"})
		if s.store.Unfinished() {
			t.Error("still unfinished")
		}
		s.takes("undo all", nil, nil) // the question in between
		s.takes("undo all", []string{"one.txt"}, nil)
		s.takes("undo all", nil, nil)
		if n := backups(t, s.store); n != 0 {
			t.Errorf("%d copies are left", n)
		}
	})
}

// The plain one goes on to the turn before, as it does when nothing was left.
func TestAnUndoAfterOneThatLeftFilesIsForTheTurnBefore(t *testing.T) {
	t.Parallel()
	eachWay(t, func(t *testing.T, s session) {
		s.turn("zero.txt")
		s.turn("one.txt")
		s.turn("kept.txt", ".env")
		put(t, s.project, "kept.txt", "MINE\n")
		put(t, s.project, ".env", "MINE\n")
		s.takes("undo", nil, []string{".env", "kept.txt"})
		s.takes("undo", []string{"one.txt"}, nil)
		holds(t, s.project, map[string]string{"kept.txt": "MINE\n", ".env": "MINE\n"})
		// What was left of the later turn is put back to where the earlier began,
		// and what the earlier did does not come back with it.
		s.takes("undo all", []string{".env", "kept.txt"}, nil)
		holds(t, s.project, map[string]string{"kept.txt": "one\n", ".env": "KEY=original\n", "zero.txt": "by a turn\n"})
		if exists(s.project, "one.txt") {
			t.Error("a turn that was taken back is there again")
		}
		s.takes("undo", []string{"zero.txt"}, nil)
	})
}

// A rewind takes back the files and leaves the conversation. The undo that
// follows is for the same turn, whose files are back already.
func TestAnUndoAfterARewindIsForTheSameTurn(t *testing.T) {
	t.Parallel()
	eachWay(t, func(t *testing.T, s session) {
		s.turn("zero.txt")
		s.turn("one.txt")
		s.turn("two.txt")
		s.takes("rewind", []string{"two.txt"}, nil)
		s.takes("undo", nil, nil)
		s.takes("rewind", []string{"one.txt"}, nil)
		s = s.again()
		s.takes("undo", nil, nil)
		s.takes("undo", []string{"zero.txt"}, nil)
	})
}

func TestRewindsGoBackFurtherThanTheConversation(t *testing.T) {
	t.Parallel()
	eachWay(t, func(t *testing.T, s session) {
		s.turn("zero.txt")
		s.turn("one.txt")
		s.turn("two.txt")
		s.takes("rewind", []string{"two.txt"}, nil)
		s.takes("rewind", []string{"one.txt"}, nil)
		s.turn("three.txt")
		s.takes("undo", []string{"three.txt"}, nil)
		s.takes("undo", nil, nil)
		s.takes("undo", nil, nil)
		s.takes("undo", []string{"zero.txt"}, nil)
	})
}

// After a rewind that left files, an undo of all is for both halves of the turn.
func TestAnUndoOfAllAfterARewindThatLeftFiles(t *testing.T) {
	t.Parallel()
	eachWay(t, func(t *testing.T, s session) {
		s.turn("one.txt")
		s.turn("kept.txt")
		put(t, s.project, "kept.txt", "MINE\n")
		s.takes("rewind", nil, []string{"kept.txt"})
		if s.store.Unfinished() {
			t.Error("the conversation still has the turn, so its undo is not done")
		}
		s.takes("undo all", []string{"kept.txt"}, nil)
		s.takes("undo", []string{"one.txt"}, nil)
	})
}

// The undo in between takes the turn out of the conversation and has nothing to do
// with its files. What was left of them can still be put back.
func TestAnUndoAfterARewindKeepsWhatTheRewindLeft(t *testing.T) {
	t.Parallel()
	eachWay(t, func(t *testing.T, s session) {
		s.turn("one.txt")
		s.turn("kept.txt")
		put(t, s.project, "kept.txt", "MINE\n")
		s.takes("rewind", nil, []string{"kept.txt"})
		s.takes("undo", nil, nil)
		if !s.store.Unfinished() {
			t.Error("the conversation has lost the turn, and a file of it was left")
		}
		s.takes("undo all", []string{"kept.txt"}, nil)
		holds(t, s.project, map[string]string{"kept.txt": "one\n", "one.txt": "by a turn\n"})
		s.takes("undo", []string{"one.txt"}, nil)
	})
}

// Two rewinds, of which the first left a file: that file is now one the second
// turn has to put back, and the conversation still has that turn.
func TestWhatTwoRewindsLeftBelongsToTheEarlierTurn(t *testing.T) {
	t.Parallel()
	eachWay(t, func(t *testing.T, s session) {
		s.turn("zero.txt")
		s.turn("one.txt")
		s.turn("kept.txt")
		put(t, s.project, "kept.txt", "MINE\n")
		s.takes("rewind", nil, []string{"kept.txt"})
		s.takes("rewind", []string{"one.txt"}, nil)
		s.takes("undo", nil, nil)
		if s.store.Unfinished() {
			t.Error("the conversation still has the earlier turn")
		}
		s.takes("undo all", []string{"kept.txt"}, nil)
		s.takes("undo", []string{"zero.txt"}, nil)
	})
}

func TestARewindOfAllFinishesTheOneThatLeftFiles(t *testing.T) {
	t.Parallel()
	eachWay(t, func(t *testing.T, s session) {
		s.turn("one.txt")
		s.turn("kept.txt")
		put(t, s.project, "kept.txt", "MINE\n")
		s.takes("rewind", nil, []string{"kept.txt"})
		s.takes("rewind all", []string{"kept.txt"}, nil)
		s.takes("undo", nil, nil)
		s.takes("undo", []string{"one.txt"}, nil)
	})
}

// A turn that only talked is a turn. Where there is no repository nothing is
// recorded of it, and an undo took back the files of the one before.
func TestAQuestionIsATurnToTakeBack(t *testing.T) {
	t.Parallel()
	eachWay(t, func(t *testing.T, s session) {
		s.turn("one.txt")
		s.turn()
		s = s.again()
		s.turn()
		s.takes("undo", nil, nil)
		s = s.again()
		s.takes("undo all", nil, nil)
		s = s.again()
		holds(t, s.project, map[string]string{"one.txt": "by a turn\n"})
		s.takes("undo", []string{"one.txt"}, nil)
	})
}

// What was left is the person's once something else is asked.
func TestANewTurnEndsTheUndoBeforeIt(t *testing.T) {
	t.Parallel()
	eachWay(t, func(t *testing.T, s session) {
		s.turn("one.txt")
		s.turn("kept.txt", ".env")
		put(t, s.project, "kept.txt", "MINE\n")
		put(t, s.project, ".env", "MINE\n")
		s.takes("undo", nil, []string{".env", "kept.txt"})
		s.turn()
		if s.store.Unfinished() {
			t.Error("the undo is still unfinished")
		}
		s.takes("undo all", nil, nil)
		holds(t, s.project, map[string]string{"kept.txt": "MINE\n", ".env": "MINE\n", "one.txt": "by a turn\n"})
		s.takes("undo", []string{"one.txt"}, nil)
		if n := backups(t, s.store); n != 0 {
			t.Errorf("%d copies are left", n)
		}
	})
}

// What is as it was is not said to be put back.
func TestFinishingSaysOnlyWhatItPutBack(t *testing.T) {
	t.Parallel()
	eachWay(t, func(t *testing.T, s session) {
		s.turn("kept.txt", ".env")
		put(t, s.project, "kept.txt", "MINE\n")
		put(t, s.project, ".env", "MINE\n")
		s.takes("undo", nil, []string{".env", "kept.txt"})
		put(t, s.project, "kept.txt", "one\n")
		s.takes("undo all", []string{".env"}, nil)
	})
}

func TestAFinishThatStopsCanBeRunAgain(t *testing.T) {
	t.Parallel()
	eachWay(t, func(t *testing.T, s session) {
		s.turn("one.txt")
		s.turn(".env")
		put(t, s.project, ".env", "MINE\n")
		s.takes("undo", nil, []string{".env"})
		copies, err := filepath.Glob(filepath.Join(s.store.dir, "*.bak"))
		if err != nil || len(copies) != 1 {
			t.Fatalf("%q, %v", copies, err)
		}
		if err := os.Rename(copies[0], copies[0]+".away"); err != nil {
			t.Fatal(err)
		}
		if _, _, _, err := s.store.UndoLastTurn(context.Background(), true); err == nil {
			t.Fatal("it went on without the copy")
		}
		if !s.store.Unfinished() {
			t.Error("it stopped, and nothing is unfinished")
		}
		if err := os.Rename(copies[0]+".away", copies[0]); err != nil {
			t.Fatal(err)
		}
		s.takes("undo all", []string{".env"}, nil)
		s.takes("undo", []string{"one.txt"}, nil)
	})
}

// A refusal touches nothing, and what is asked next is about the same turn.
func TestAnUndoThatIsRefusedIsForTheSameTurnNextTime(t *testing.T) {
	t.Parallel()
	eachWay(t, func(t *testing.T, s session) {
		s.turn("one.txt")
		s.store.BeginTurn(context.Background())
		edit(t, s.store, s.project, "kept.txt", "by a turn\n")
		s = s.again() // killed in the middle of the turn
		var unknown *UnknownEnd
		if _, _, _, err := s.store.UndoLastTurn(context.Background(), false); !errors.As(err, &unknown) {
			t.Fatalf("want a refusal, got %v", err)
		}
		s.takes("undo all", []string{"kept.txt"}, nil)
		holds(t, s.project, map[string]string{"one.txt": "by a turn\n"})
		s.takes("undo", []string{"one.txt"}, nil)
	})
}

func TestAKilledQuestionIsATurnToo(t *testing.T) {
	t.Parallel()
	eachWay(t, func(t *testing.T, s session) {
		s.turn("one.txt")
		s.store.BeginTurn(context.Background())
		s = s.again()
		s.takes("undo", nil, nil)
		s.takes("undo", []string{"one.txt"}, nil)
	})
}

func TestATurnThatWentOnIsTakenBackOnce(t *testing.T) {
	t.Parallel()
	eachWay(t, func(t *testing.T, s session) {
		s.turn("one.txt")
		s.turn("two.txt")
		s.store.ResumeTurn(context.Background())
		s.store.EndTurn(context.Background())
		s.takes("undo", []string{"two.txt"}, nil)
		s.takes("undo", []string{"one.txt"}, nil)
	})
}

// Without git the snapshots of a session cannot be read. It says so, and changes
// nothing; with git it goes on where it was.
func TestAnUndoThatCannotReadItsSnapshotsSaysSo(t *testing.T) {
	t.Parallel()
	gitOr(t, "git is required for the shadow store")
	store, project := freshProject(t)
	s := session{t, store, project}
	s.turn("one.txt")
	s.turn("kept.txt")
	put(t, project, "kept.txt", "MINE\n")
	refused := func() {
		t.Helper()
		without, err := Open(store.dir)
		if err != nil {
			t.Fatal(err)
		}
		for _, take := range []func(context.Context, bool) ([]string, []string, map[string]string, error){without.UndoLastTurn, without.RewindLastTurn} {
			if _, _, _, err := take(context.Background(), true); err == nil || !strings.Contains(err.Error(), "can no longer read the store") {
				t.Errorf("want a refusal, got %v", err)
			}
		}
		holds(t, project, map[string]string{"kept.txt": "MINE\n", "one.txt": "by a turn\n"})
	}
	refused()
	s = s.again()
	s.takes("undo", nil, []string{"kept.txt"})
	refused()
	s = s.again()
	s.takes("undo all", []string{"kept.txt"}, nil)
	s.takes("undo", []string{"one.txt"}, nil)
}

// The subagents of a turn that was taken back went with it. One of them taken
// back once more would write over what was done since.
func TestTheSubagentsOfATurnTakenBackAreTakenBack(t *testing.T) {
	t.Parallel()
	gitOr(t, "git is required for the shadow store")
	for _, command := range []string{"undo", "rewind", "undo all"} {
		t.Run(command, func(t *testing.T) {
			t.Parallel()
			store, project := freshProject(t)
			s := session{t, store, project}
			aTask(t, store, func() { put(t, project, "early.txt", "the task\n") })
			aTask(t, store, func() { put(t, project, "kept.txt", "the task\n") })
			s.takes(command, []string{"kept.txt"}, nil)
			put(t, project, "kept.txt", "MINE\n")
			if result, err := store.RewindTask(context.Background(), 2); err == nil || !strings.Contains(err.Error(), "already taken back") {
				t.Errorf("%+v, %v", result, err)
			}
			holds(t, project, map[string]string{"kept.txt": "MINE\n"})
			if result, err := s.again().store.RewindTask(context.Background(), 1); err != nil || !slices.Equal(result.Restored, []string{"early.txt"}) {
				t.Errorf("the one of the turn before: %+v, %v", result, err)
			}
		})
	}
}

// A session from before turns were counted has only its records to go by.
func TestASessionFromBeforeIsTakenBackByItsRecords(t *testing.T) {
	t.Parallel()
	eachWay(t, func(t *testing.T, s session) {
		s.turn("one.txt")
		s.turn("two.txt")
		path := s.store.manifestPath()
		b, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		var old map[string]any
		if err := json.Unmarshal(b, &old); err != nil {
			t.Fatal(err)
		}
		if _, there := old["standing"]; !there {
			t.Fatalf("what the conversation has is not recorded: %s", b)
		}
		delete(old, "standing")
		if b, err = json.Marshal(old); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, b, 0o600); err != nil {
			t.Fatal(err)
		}
		s = s.again()
		if s.store.shadow == nil {
			// Its last turn only talked, waited for a limit and goes on in this version.
			// It is counted from then on, so an undo leaves the files of the one before.
			before := s.again()
			before.store.turn++
			before.store.ResumeTurn(context.Background())
			before.store.EndTurn(context.Background())
			before.takes("undo", nil, nil)
			if err := os.WriteFile(path, b, 0o600); err != nil {
				t.Fatal(err)
			}
		}
		// The turn that waited for a limit goes on in this version, and is one.
		s.store.ResumeTurn(context.Background())
		edit(t, s.store, s.project, "more.txt", "by a turn\n")
		s.store.EndTurn(context.Background())
		s.turn("three.txt")
		s.takes("undo", []string{"three.txt"}, nil)
		s.takes("undo", []string{"more.txt", "two.txt"}, nil)
		s.takes("undo", []string{"one.txt"}, nil)
		s.takes("undo", nil, nil)
	})
}

// The conversation holds what it was told about single subagents, and an undo has
// to know which of that is about the turn it takes.
func TestWhichSubagentsAnUndoTakes(t *testing.T) {
	t.Parallel()
	gitOr(t, "git is required for the shadow store")
	store, project := freshProject(t)
	s := session{t, store, project}
	ctx := context.Background()
	worked := func(names ...string) {
		t.Helper()
		s.store.BeginTurn(ctx)
		for _, name := range names {
			task := s.store.BeginTask(ctx, name)
			put(t, project, name, "the task\n")
			s.store.EndTask(ctx, task)
		}
		s.store.EndTurn(ctx)
	}
	are := func(when string, want ...int) {
		t.Helper()
		if got := s.store.LastTurnTasks(); !slices.Equal(got, want) {
			t.Errorf("%s: %v, want %v", when, got, want)
		}
	}
	are("before the first turn")
	worked("one.txt")
	worked("two.txt", "three.txt")
	are("after two turns", 2, 3)
	if _, err := s.store.RewindTask(ctx, 2); err != nil {
		t.Fatal(err)
	}
	are("with one of them taken back", 2, 3)
	s.takes("rewind", []string{"three.txt"}, nil)
	are("after a rewind, which leaves the conversation", 2, 3)
	s = s.again()
	are("in a later process", 2, 3)
	worked()
	are("after a question")
	s.takes("undo", nil, nil)
	are("after the undo of the question", 2, 3)
	s.takes("undo", nil, nil)
	are("after one more", 1)
	s.takes("undo", []string{"one.txt"}, nil)

	// A session from before turns were counted has only its records to go by.
	worked("four.txt")
	worked("five.txt")
	s.store.standing = nil
	are("in an old session", 5)
}
