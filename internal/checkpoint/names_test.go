package checkpoint

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"testing"
)

// Names git writes in quotes, or that a list read line by line takes apart.
var awkwardNames = []string{"clé.txt", "日本.md", " a space.txt ", "a\nline.txt", `a "quote".txt`, "a\ttab.txt", "one -> two.txt"}

// awkwardProject has one private file under each of those names.
func awkwardProject(t *testing.T) (*Store, string) {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("these names cannot be made there")
	}
	store, project := freshProject(t)
	for _, name := range awkwardNames {
		if err := os.WriteFile(filepath.Join(project, name), []byte("original\n"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return store, project
}

func TestAnUndoNamesEveryFileAsItIsCalled(t *testing.T) {
	t.Parallel()
	gitOr(t, "git is required for the shadow store")
	store, project := awkwardProject(t)
	store.BeginTurn(context.Background())
	for _, name := range awkwardNames {
		write(t, project, name, "changed\n")
	}
	restored := rewind(t, store)
	want := slices.Sorted(slices.Values(awkwardNames))
	if !slices.Equal(restored, want) {
		t.Errorf("restored %q\nwant     %q", restored, want)
	}
	for _, name := range awkwardNames {
		if got := read(t, project, name); got != "original\n" {
			t.Errorf("%q = %q", name, got)
		}
		// A private file stays private: git would write it back as 0644.
		if info, err := os.Stat(filepath.Join(project, name)); err != nil || info.Mode().Perm() != 0o600 {
			t.Errorf("%q: mode %v, %v", name, info.Mode(), err)
		}
	}
}

func TestATaskIsTakenBackWhateverItsFilesAreCalled(t *testing.T) {
	t.Parallel()
	gitOr(t, "git is required for the shadow store")
	store, project := awkwardProject(t)
	store.BeginTurn(context.Background())
	task := store.BeginTask(context.Background(), "rename things")
	for _, name := range awkwardNames {
		write(t, project, name, "changed\n")
	}
	write(t, project, "é new.txt", "made\n")
	store.EndTask(context.Background(), task)
	if _, err := store.RewindTask(context.Background(), 1); err != nil {
		t.Fatal(err)
	}
	for _, name := range awkwardNames {
		if got := read(t, project, name); got != "original\n" {
			t.Errorf("%q = %q after the task was taken back", name, got)
		}
	}
	if exists(project, "é new.txt") {
		t.Error("a file the task made is still there")
	}
}

// A file that was moved is two names: one that is gone and one that is new. Git
// would report a move as the new name alone once it has seen both.
func TestATaskThatMovedAFileIsTakenBackWhole(t *testing.T) {
	t.Parallel()
	gitOr(t, "git is required for the shadow store")
	store, project := freshProject(t)
	store.BeginTurn(context.Background())
	first := store.BeginTask(context.Background(), "move it")
	if err := os.Rename(filepath.Join(project, "kept.txt"), filepath.Join(project, "moved.txt")); err != nil {
		t.Fatal(err)
	}
	// Another task starts before the first is recorded, so git knows the new name.
	store.BeginTask(context.Background(), "look on")
	store.EndTask(context.Background(), first)
	if got := store.TaskSnapshots()[0].Paths; !slices.Equal(got, []string{"kept.txt", "moved.txt"}) {
		t.Errorf("the task changed %q", got)
	}
}
