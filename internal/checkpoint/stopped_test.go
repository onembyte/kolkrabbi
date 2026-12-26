package checkpoint

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// stopped has the store fail as a turn begins, and leaves that turn at work. It returns
// what ends the trouble.
func stopped(t *testing.T, s session) (over func()) {
	t.Helper()
	dir := s.store.shadow.dir
	put(t, dir, "index.lock", "")
	s.store.BeginTurn(context.Background())
	if s.store.Notice() == "" {
		t.Fatal("the snapshots go on")
	}
	return func() { remove(t, dir, "index.lock") }
}

// The snapshots that were taken are as good as before when the next one cannot be. What
// stopped them can last or not.
func TestTheTurnsBeforeAFailureCanBeTakenBack(t *testing.T) {
	t.Parallel()
	for _, command := range everyRewind {
		for _, lasts := range []bool{true, false} {
			if lasts && strings.HasSuffix(command, " all") {
				continue // git puts a whole tree back with a lock of its own
			}
			t.Run(command+map[bool]string{true: ", and it lasts"}[lasts], func(t *testing.T) {
				t.Parallel()
				gitOr(t, "git is required for the shadow store")
				store, project := freshProject(t)
				s := session{t, store, project}
				s.turn("kept.txt", "both.txt")
				if over := stopped(t, s); !lasts {
					over()
				}
				edit(t, store, project, "later.txt", "by a turn\n")
				put(t, project, "command.txt", "by a command\n")
				put(t, project, "both.txt", "by a command\n")
				store.EndTurn(context.Background())

				s.takes(command, []string{"later.txt"}, nil)
				if strings.HasSuffix(command, " all") {
					s.takes(command, []string{"both.txt", "command.txt", "kept.txt"}, nil)
					holds(t, project, map[string]string{"kept.txt": "one\n", "both.txt": "", "later.txt": "", "command.txt": ""})
					return
				}
				s.takes(command, []string{"kept.txt"}, []string{"both.txt"})
				holds(t, project, map[string]string{"kept.txt": "one\n", "both.txt": "by a command\n", "later.txt": "", "command.txt": "by a command\n"})
			})
		}
	}
}

// Git cannot put a whole tree back while something holds the store. It says so, and the
// same command does it later.
func TestAnUndoOfAllWaitsForTheStore(t *testing.T) {
	t.Parallel()
	for _, command := range []string{"undo all", "rewind all"} {
		t.Run(command, func(t *testing.T) {
			t.Parallel()
			gitOr(t, "git is required for the shadow store")
			store, project := freshProject(t)
			s := session{t, store, project}
			s.turn("kept.txt")
			over := stopped(t, s)
			store.EndTurn(context.Background())
			if command == "undo all" {
				s.takes(command, nil, nil) // the turn that has no snapshot
			}
			take := store.UndoLastTurn
			if command == "rewind all" {
				take = store.RewindLastTurn
			}
			before := tree(t, project)
			if _, _, _, err := take(context.Background(), true); err == nil || !strings.Contains(err.Error(), "index.lock") {
				t.Fatalf("it does not say why: %v", err)
			}
			holds(t, project, before)
			over()
			s.takes(command, []string{"kept.txt"}, nil)
			holds(t, project, map[string]string{"kept.txt": "one\n"})
		})
	}
}

// Whether the store works again is not tried: a turn that has a snapshot and one that has
// none would take turns.
func TestAStoppedSessionTakesNoMoreSnapshots(t *testing.T) {
	t.Parallel()
	gitOr(t, "git is required for the shadow store")
	ctx := context.Background()
	store, project := freshProject(t)
	s := session{t, store, project}
	s.turn("kept.txt")
	stopped(t, s)()
	notice, taken := store.Notice(), len(store.snapshots)
	if task := store.BeginTask(ctx, "writer"); task != -1 {
		t.Errorf("a subagent has a snapshot: %d", task)
	}
	store.EndTurn(ctx)
	store.ResumeTurn(ctx)
	store.EndTurn(ctx)
	s.turn("later.txt")
	if store.Strategy() != StrategyCopy || len(store.snapshots) != taken || len(store.spans) != taken || store.Notice() != notice {
		t.Errorf("%s, %d snapshots, %d spans, %q", store.Strategy(), len(store.snapshots), len(store.spans), store.Notice())
	}

	// Its turns are on record all the same, one in which kolk is killed too, and it has
	// snapshots when it is opened again.
	store.BeginTurn(ctx)
	s = s.again()
	if s.store.turn != store.turn || s.store.Strategy() != StrategyShadow {
		t.Errorf("opened again: turn %d and %s, want turn %d", s.store.turn, s.store.Strategy(), store.turn)
	}
	s.takes("undo", nil, nil) // the one that was killed
	s.takes("undo", []string{"later.txt"}, nil)
	s.takes("undo", nil, nil)
	s.takes("undo", []string{"kept.txt"}, nil)
}

// What the turns before did is still known, and one subagent of theirs can be taken back.
func TestWhatIsKnownOfTheTurnsBeforeAFailure(t *testing.T) {
	t.Parallel()
	gitOr(t, "git is required for the shadow store")
	ctx := context.Background()
	store, project := freshProject(t)
	store.BeginTurn(ctx)
	put(t, project, "kept.txt", "by a command\n")
	task := store.BeginTask(ctx, "writer")
	put(t, project, "task.txt", "by a subagent\n")
	store.EndTask(ctx, task)
	store.EndTurn(ctx)
	stopped(t, session{t, store, project})
	edit(t, store, project, "later.txt", "by a turn\n")
	store.EndTurn(ctx)

	listed(t, store, project, "1 edited kept.txt", "1 created task.txt", "2 created later.txt write_file")
	put(t, project, "kept.txt", "by a command, or by hand\n")
	differs(t, store, project, map[string][4]string{
		"kept.txt":  {Edited, "one\n", "by a command, or by hand\n", BySomethingElse},
		"task.txt":  {Created, "", "by a subagent\n", ""},
		"later.txt": {Created, "", "by a turn\n", ""},
	})
	back, err := store.RewindTask(ctx, 1)
	if err != nil {
		t.Fatal(err)
	}
	if len(back.Restored) != 1 || len(back.Kept) != 0 {
		t.Errorf("%+v", back)
	}
	holds(t, project, map[string]string{"kept.txt": "by a command, or by hand\n", "task.txt": "", "later.txt": "by a turn\n"})
}

// A snapshot that is not on record cannot be found again, so that ends them too.
func TestTheTurnsBeforeARecordThatCouldNotBeWritten(t *testing.T) {
	t.Parallel()
	gitOr(t, "git is required for the shadow store")
	store, project := freshProject(t)
	s := session{t, store, project}
	s.turn("kept.txt")
	record := filepath.Join(store.dir, "manifest.json")
	for _, err := range []error{os.Rename(record, record+".aside"), os.Mkdir(record, 0o700)} {
		if err != nil {
			t.Fatal(err)
		}
	}
	store.BeginTurn(context.Background())
	put(t, project, "command.txt", "by a command\n")
	store.EndTurn(context.Background())
	for _, err := range []error{os.Remove(record), os.Rename(record+".aside", record)} {
		if err != nil {
			t.Fatal(err)
		}
	}
	if store.Strategy() != StrategyCopy || !strings.Contains(store.Notice(), "could not be written") {
		t.Fatalf("%s: %q", store.Strategy(), store.Notice())
	}
	s.turn("later.txt")
	if len(store.snapshots) != 1 {
		t.Errorf("%d snapshots", len(store.snapshots))
	}
	s.takes("undo", []string{"later.txt"}, nil)
	s.takes("undo", nil, nil)
	s.takes("undo", []string{"kept.txt"}, nil)
	holds(t, project, map[string]string{"kept.txt": "one\n", "command.txt": "by a command\n", "later.txt": ""})
}
