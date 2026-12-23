package checkpoint

import (
	"context"
	"maps"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"testing"
)

// aTask runs one subagent in a turn of its own.
func aTask(t *testing.T, store *Store, work func()) {
	t.Helper()
	store.BeginTurn(context.Background())
	task := store.BeginTask(context.Background(), "one")
	work()
	store.EndTask(context.Background(), task)
	store.EndTurn(context.Background())
}

func taskBack(t *testing.T, store *Store, restored []string, kept map[string]string) {
	t.Helper()
	result, err := store.RewindTask(context.Background(), 1)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(result.Restored, restored) || !maps.Equal(result.Kept, kept) {
		t.Errorf("restored %q, kept %q\nwant     %q, kept %q", result.Restored, result.Kept, restored, kept)
	}
}

// A name can also be a pattern to git, or an instruction, and then stand for
// another file: one that comes before it in the alphabet.
func TestATaskIsTakenBackByNameAndNotByPattern(t *testing.T) {
	t.Parallel()
	gitOr(t, "git is required for the shadow store")
	if runtime.GOOS == "windows" {
		t.Skip("these names cannot be made there")
	}
	store, project := freshProject(t)
	alsoMeant := map[string]string{
		"[ID].tsx": "I.tsx", "app/[2024].md": "app/2.md", "a*c.txt": "a c.txt", "b?.txt": "b!.txt",
		":x.txt": "x.txt", ":(top)y.txt": "y.txt", ":!z.txt": "z.txt",
	}
	var names []string
	for name, other := range alsoMeant {
		names = append(names, name)
		put(t, project, name, "original\n")
		put(t, project, other, "original\n")
	}
	slices.Sort(names)
	aTask(t, store, func() {
		for _, name := range names {
			put(t, project, name, "the task\n")
		}
	})
	for _, other := range alsoMeant {
		put(t, project, other, "MINE\n")
	}
	taskBack(t, store, names, nil)
	for name, other := range alsoMeant {
		holds(t, project, map[string]string{name: "original\n", other: "MINE\n"})
	}
}

// A task that takes a rule out of .gitignore lets git see files that were there
// before. They are not the task's to remove.
func TestATaskLeavesWhatItOnlyLetGitSee(t *testing.T) {
	t.Parallel()
	gitOr(t, "git is required for the shadow store")
	store, project := freshProject(t)
	put(t, project, ".gitignore", ".env\n*.log\n")
	put(t, project, ".env", "KEY=MINE\n")
	put(t, project, "sub/.gitignore", "secret.txt\n")
	put(t, project, "sub/secret.txt", "KEY=MINE\n")
	for n, rules := range []string{".gitignore", "sub/.gitignore"} {
		aTask(t, store, func() {
			put(t, project, rules, "*.log\n")
			put(t, project, "made.txt", "the task\n")
		})
		result, err := store.RewindTask(context.Background(), n+1)
		if err != nil || len(result.Kept) > 0 || !slices.Equal(result.Restored, slices.Sorted(slices.Values([]string{"made.txt", rules}))) {
			t.Errorf("%s: %+v, %v", rules, result, err)
		}
		holds(t, project, map[string]string{
			".gitignore": ".env\n*.log\n", ".env": "KEY=MINE\n",
			"sub/.gitignore": "secret.txt\n", "sub/secret.txt": "KEY=MINE\n",
		})
		if exists(project, "made.txt") {
			t.Error("a file the task made is still there")
		}
	}
}

// A repository holds more than the snapshot knows of, so it stays, and the rest
// is taken back all the same.
func TestATaskThatMadeARepositoryIsTakenBackWithoutIt(t *testing.T) {
	t.Parallel()
	gitOr(t, "git is required for the shadow store")
	store, project := freshProject(t)
	aTask(t, store, func() {
		nested := filepath.Join(project, "nested")
		put(t, nested, "in.txt", "the task\n")
		gitOut(t, nested, "init", "--quiet")
		gitOut(t, nested, "add", "-A")
		gitOut(t, nested, "-c", "user.name=t", "-c", "user.email=t@example.invalid", "commit", "--quiet", "-m", "x")
		put(t, project, "a.txt", "the task\n")
		put(t, project, "z.txt", "the task\n")
	})
	taskBack(t, store, []string{"a.txt", "z.txt"}, map[string]string{"nested": repository})
	holds(t, project, map[string]string{"nested/in.txt": "the task\n"})
	if exists(project, "a.txt") || exists(project, "z.txt") {
		t.Error("a file the task made is still there")
	}
}

// Of a repository that is gone the snapshot only knows which commit it was at.
func TestATaskThatRemovedARepositoryDoesNotSayItIsBack(t *testing.T) {
	t.Parallel()
	gitOr(t, "git is required for the shadow store")
	store, project := freshProject(t)
	nested := filepath.Join(project, "nested")
	put(t, nested, "in.txt", "original\n")
	gitOut(t, nested, "init", "--quiet")
	gitOut(t, nested, "add", "-A")
	gitOut(t, nested, "-c", "user.name=t", "-c", "user.email=t@example.invalid", "commit", "--quiet", "-m", "x")
	aTask(t, store, func() {
		put(t, project, "kept.txt", "the task\n")
		if err := os.RemoveAll(nested); err != nil {
			t.Fatal(err)
		}
	})
	taskBack(t, store, []string{"kept.txt"}, map[string]string{"nested": repository})
	if exists(project, "nested") {
		t.Error("an empty folder was put where the repository was")
	}
}

func TestATaskTakesItsFoldersWithIt(t *testing.T) {
	t.Parallel()
	gitOr(t, "git is required for the shadow store")
	store, project := freshProject(t)
	put(t, project, "was/file.txt", "original\n")
	aTask(t, store, func() {
		put(t, project, "new/deep/a.txt", "the task\n")
		if err := os.Remove(filepath.Join(project, "kept.txt")); err != nil {
			t.Fatal(err)
		}
		put(t, project, "kept.txt/a.txt", "the task\n")
		if err := os.RemoveAll(filepath.Join(project, "was")); err != nil {
			t.Fatal(err)
		}
		put(t, project, "was", "the task\n")
	})
	taskBack(t, store, []string{"kept.txt", "kept.txt/a.txt", "new/deep/a.txt", "was", "was/file.txt"}, nil)
	holds(t, project, map[string]string{"kept.txt": "one\n", "was/file.txt": "original\n"})
	if exists(project, "new") {
		t.Error("a folder the task made is still there, and empty")
	}
}

// What is as it was before the task needs nothing, and is not said to be back.
func TestATaskSaysOnlyWhatItPutBack(t *testing.T) {
	t.Parallel()
	gitOr(t, "git is required for the shadow store")
	store, project := freshProject(t)
	put(t, project, "b.txt", "original\n")
	aTask(t, store, func() {
		put(t, project, "b.txt", "the task\n")
		put(t, project, "kept.txt", "the task\n")
		put(t, project, "made.txt", "the task\n")
	})
	put(t, project, "b.txt", "original\n")
	if err := os.Remove(filepath.Join(project, "made.txt")); err != nil {
		t.Fatal(err)
	}
	taskBack(t, store, []string{"kept.txt"}, nil)
	holds(t, project, map[string]string{"kept.txt": "one\n", "b.txt": "original\n"})
}

// A file git has been told to ignore since is not in what it compares. What is
// there cannot be told from somebody's work, so it stays, and is named.
func TestAFileOfATaskThatIsIgnoredSinceIsLeftAndNamed(t *testing.T) {
	t.Parallel()
	gitOr(t, "git is required for the shadow store")
	store, project := freshProject(t)
	store.BeginTurn(context.Background())
	task := store.BeginTask(context.Background(), "one")
	put(t, project, "made.gen", "the task\n")
	put(t, project, "kept.txt", "the task\n")
	store.EndTask(context.Background(), task)
	put(t, project, ".gitignore", ".env\n*.gen\n")
	store.EndTurn(context.Background())
	put(t, project, "made.gen", "MINE\n")
	taskBack(t, store, []string{"kept.txt"}, map[string]string{"made.gen": ignoredSince})
	holds(t, project, map[string]string{"kept.txt": "one\n", "made.gen": "MINE\n"})
}

// The way to a file can lead out of the project by now.
func TestATaskRemovesNothingThroughALink(t *testing.T) {
	t.Parallel()
	gitOr(t, "git is required for the shadow store")
	store, project := freshProject(t)
	outside := t.TempDir()
	put(t, outside, "made.txt", "MINE\n")
	store.BeginTurn(context.Background())
	task := store.BeginTask(context.Background(), "one")
	put(t, project, "way/made.txt", "the task\n")
	put(t, project, "kept.txt", "the task\n")
	store.EndTask(context.Background(), task)
	if err := os.RemoveAll(filepath.Join(project, "way")); err != nil {
		t.Fatal(err)
	}
	link(t, outside, project, "way")
	store.EndTurn(context.Background())
	taskBack(t, store, []string{"kept.txt"}, nil)
	holds(t, outside, map[string]string{"made.txt": "MINE\n"})
}

// Whether a file is ignored says nothing about one the snapshot holds.
func TestATaskGivesBackAFileThatIsIgnoredAndHeld(t *testing.T) {
	t.Parallel()
	gitOr(t, "git is required for the shadow store")
	store, project := freshProject(t)
	put(t, project, "a.gen", "original\n")
	store.BeginTurn(context.Background())
	put(t, project, ".gitignore", "*.gen\n")
	task := store.BeginTask(context.Background(), "one")
	put(t, project, ".gitignore", "")
	put(t, project, "a.gen", "the task\n")
	put(t, project, "made.txt", "the task\n")
	store.EndTask(context.Background(), task)
	store.EndTurn(context.Background())
	taskBack(t, store, []string{".gitignore", "a.gen", "made.txt"}, nil)
	holds(t, project, map[string]string{".gitignore": "*.gen\n", "a.gen": "original\n"})
}

// Something else can be where a file was, that git does not show.
func TestATaskLeavesWhatIsInItsWay(t *testing.T) {
	t.Parallel()
	gitOr(t, "git is required for the shadow store")
	store, project := freshProject(t)
	put(t, project, "gone.txt", "original\n")
	store.BeginTurn(context.Background())
	task := store.BeginTask(context.Background(), "one")
	remove(t, project, "gone.txt")
	put(t, project, "kept.txt", "the task\n")
	store.EndTask(context.Background(), task)
	store.BeginTask(context.Background(), "two")
	put(t, project, ".gitignore", ".env\ngone.txt\n")
	put(t, project, "gone.txt", "MINE\n")
	store.EndTurn(context.Background())
	taskBack(t, store, []string{"kept.txt"}, map[string]string{"gone.txt": inTheWay})
	holds(t, project, map[string]string{"kept.txt": "one\n", "gone.txt": "MINE\n"})
}
