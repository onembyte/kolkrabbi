package checkpoint

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/onembyte/kolkrabbi/internal/shell"
)

// locks are those that git takes in the store for a snapshot.
var locks = []string{"index.lock", "HEAD.lock", "config.lock", "refs/heads/main.lock"}

// leaves puts a lock into the store, as a git does that is killed.
func leaves(t *testing.T, store *Store, lock string, age time.Duration) string {
	t.Helper()
	put(t, store.shadow.dir, lock, "")
	path, then := filepath.Join(store.shadow.dir, lock), time.Now().Add(-age)
	if err := os.Chtimes(path, then, then); err != nil {
		t.Fatal(err)
	}
	return path
}

// Up to 1.3.7 every snapshot that somebody cancelled left a lock, and a machine that goes
// off can still. The session is as good as ever when it is opened again.
func TestASessionOpensAgainAfterALockWasLeft(t *testing.T) {
	t.Parallel()
	for _, lock := range locks {
		for _, command := range everyRewind {
			t.Run(lock+", "+command, func(t *testing.T) {
				t.Parallel()
				gitOr(t, "git is required for the shadow store")
				store, project := freshProject(t)
				s := session{t, store, project}
				s.turn("kept.txt")
				path := leaves(t, store, lock, time.Hour)

				s = s.again()
				if s.store.Notice() != "" {
					t.Fatalf("no snapshots: %s", s.store.Notice())
				}
				if _, err := os.Lstat(path); err == nil {
					t.Error("the lock is still there")
				}
				s.takes(command, []string{"kept.txt"}, nil) // before any other turn
				s.turn("later.txt")
				if s.store.Notice() != "" {
					t.Fatalf("the snapshots stopped: %s", s.store.Notice())
				}
				s.takes(command, []string{"later.txt"}, nil)
				holds(t, project, map[string]string{"kept.txt": "one\n", "later.txt": ""})
			})
		}
	}
}

// A git can still be at work, for a kolk that was killed or for another one. None of kolk's
// commands takes longer than the time it is given.
func TestALockThatMayBeInUseStays(t *testing.T) {
	t.Parallel()
	gitOr(t, "git is required for the shadow store")
	store, project := freshProject(t)
	path := leaves(t, store, "index.lock", shell.DefaultTimeout+5*time.Second)
	fresh := leaves(t, store, "HEAD.lock", 0)
	session{t, store, project}.again()
	for _, lock := range []string{path, fresh} {
		if _, err := os.Lstat(lock); err != nil {
			t.Errorf("%s: %v", filepath.Base(lock), err)
		}
	}
}

// Everything in the store of an old session is old, and only the locks are nobody's.
func TestAnOldSessionKeepsItsStore(t *testing.T) {
	t.Parallel()
	gitOr(t, "git is required for the shadow store")
	store, project := freshProject(t)
	s := session{t, store, project}
	s.turn("kept.txt")
	leaves(t, store, "index.lock", 0)
	then := time.Now().AddDate(0, -1, 0)
	err := filepath.WalkDir(store.shadow.dir, func(path string, _ os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		return os.Chtimes(path, then, then)
	})
	if err != nil {
		t.Fatal(err)
	}
	before := tree(t, store.shadow.dir)
	delete(before, "index.lock")
	s = s.again()
	after := tree(t, store.shadow.dir)
	for name := range before {
		if _, there := after[name]; !there {
			t.Errorf("%s is gone", name)
		}
	}
	if _, there := after["index.lock"]; there {
		t.Error("the lock is still there")
	}
	s.takes("undo", []string{"kept.txt"}, nil)
}
