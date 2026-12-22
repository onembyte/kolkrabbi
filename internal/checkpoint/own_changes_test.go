package checkpoint

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"
)

// A turn is taken back; what happened to the project after it is not. These tests
// are about the person's own work: the file they changed while they read the
// answer, or in the week before they came back to the session.

const changedAfter = "changed after the turn"

// tree is every file under dir with its contents, links as what they lead to.
func tree(t *testing.T, dir string) map[string]string {
	t.Helper()
	found := map[string]string{}
	err := filepath.WalkDir(dir, func(path string, entry os.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			if entry != nil && entry.Name() == ".git" {
				return filepath.SkipDir
			}
			return err
		}
		name, _ := filepath.Rel(dir, path)
		if entry.Type()&os.ModeSymlink != 0 {
			target, err := os.Readlink(path)
			found[filepath.ToSlash(name)] = "-> " + target
			return err
		}
		body, err := os.ReadFile(path)
		found[filepath.ToSlash(name)] = string(body)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return found
}

// holds checks the named files, and that the ones named with "" are not there.
func holds(t *testing.T, dir string, want map[string]string) {
	t.Helper()
	found := tree(t, dir)
	for name, body := range want {
		got, there := found[name]
		if body == "" && there {
			t.Errorf("%s is there: %q", name, got)
		} else if got != body {
			t.Errorf("%s = %q, want %q", name, got, body)
		}
	}
}

// takesBack rewinds the last turn and checks what is said about it.
func takesBack(t *testing.T, store *Store, restored []string, kept map[string]string) {
	t.Helper()
	gotRestored, gotKept, err := store.RewindLastTurn(context.Background(), false)
	if err != nil {
		t.Fatalf("rewind: %v", err)
	}
	slices.Sort(gotRestored)
	if !slices.Equal(gotRestored, restored) {
		t.Errorf("restored %q, want %q", gotRestored, restored)
	}
	if !maps.Equal(gotKept, kept) {
		t.Errorf("kept %q, want %q", gotKept, kept)
	}
}

func put(t *testing.T, dir, name, body string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(filepath.Join(dir, name)), 0o755); err != nil {
		t.Fatal(err)
	}
	write(t, dir, name, body)
}

func link(t *testing.T, target, dir, name string) {
	t.Helper()
	if err := os.Symlink(target, filepath.Join(dir, name)); err != nil {
		t.Fatal(err)
	}
}

func TestAnUndoLeavesWhatWasChangedAfterTheTurn(t *testing.T) {
	t.Parallel()
	gitOr(t, "git is required for the shadow store")
	store, project := freshProject(t)
	for _, name := range []string{"mine.txt", "both.txt", "gone.txt", "byhand.txt", "removed.txt", "same.txt", "local.cfg", "shared.cfg"} {
		put(t, project, name, "original\n")
	}
	store.BeginTurn(context.Background())
	for _, name := range []string{"both.txt", "byhand.txt", "gone.txt", "same.txt"} {
		put(t, project, name, "by a command\n")
	}
	edit(t, store, project, "kept.txt", "by kolk\n")
	edit(t, store, project, "local.cfg", "by kolk\n")
	edit(t, store, project, "shared.cfg", "by kolk\n")
	put(t, project, "made/one.txt", "new\n")
	put(t, project, "made/two.txt", "new\n")
	put(t, project, "alone/three.txt", "new\n")
	edit(t, store, project, "made.cfg", "new\n")
	edit(t, store, project, "mademine.cfg", "new\n")
	remove(t, project, "removed.txt")
	store.EndTurn(context.Background())

	put(t, project, "mine.txt", "MINE\n")
	put(t, project, "both.txt", "by a command\nMINE\n")
	put(t, project, "byhand.txt", "original\n")
	remove(t, project, "gone.txt")
	put(t, project, "made/two.txt", "new\nMINE\n")
	put(t, project, "made/own.txt", "MINE\n")
	put(t, project, "shared.cfg", "by kolk\nMINE\n")
	put(t, project, "mademine.cfg", "MINE\n")
	put(t, project, "own.cfg", "MINE\n")
	put(t, project, "removed.txt", "MINE\n")

	takesBack(t, store,
		[]string{"alone/three.txt", "byhand.txt", "gone.txt", "kept.txt", "local.cfg", "made.cfg", "made/one.txt", "same.txt"},
		map[string]string{"both.txt": changedAfter, "made/two.txt": changedAfter,
			"shared.cfg": changedAfter, "mademine.cfg": changedAfter, "removed.txt": changedAfter})
	holds(t, project, map[string]string{
		"mine.txt": "MINE\n", "both.txt": "by a command\nMINE\n", "byhand.txt": "original\n", "gone.txt": "original\n", "same.txt": "original\n",
		"kept.txt": "one\n", "local.cfg": "original\n", "shared.cfg": "by kolk\nMINE\n", "made/one.txt": "",
		"made/two.txt": "new\nMINE\n", "made/own.txt": "MINE\n", "alone/three.txt": "", "made.cfg": "", "mademine.cfg": "MINE\n",
		"own.cfg": "MINE\n", "removed.txt": "MINE\n", ".env": "KEY=original\n",
	})
	if _, err := os.Stat(filepath.Join(project, "alone")); !os.IsNotExist(err) {
		t.Errorf("a folder the turn made and emptied is still there: %v", err)
	}
	if left := backups(t, store); left != 0 {
		t.Errorf("%d copies are left of a turn that was taken back", left)
	}
	takesBack(t, store, nil, nil)
}

// Without a repository there are only the copies, and the same rule.
func TestWithoutARepositoryOwnChangesAreLeftToo(t *testing.T) {
	t.Parallel()
	store, work := storeWith(t)
	for _, name := range []string{"a.txt", "b.txt", "c.txt", "mine.txt"} {
		put(t, work, name, "original\n")
	}
	at := func(name string) string { return filepath.Join(work, name) }
	store.BeginTurn(context.Background())
	for _, name := range []string{"a.txt", "b.txt", "c.txt", "made.txt", "mademine.txt"} {
		edit(t, store, work, name, "first\n")
		edit(t, store, work, name, "by kolk\n")
	}
	store.EndTurn(context.Background())
	put(t, work, "b.txt", "MINE\n")
	put(t, work, "c.txt", "original\n")
	put(t, work, "mine.txt", "MINE\n")
	put(t, work, "mademine.txt", "MINE\n")

	again, err := Open(store.dir)
	if err != nil {
		t.Fatal(err)
	}
	takesBack(t, again, []string{at("a.txt"), at("c.txt"), at("made.txt")}, map[string]string{at("b.txt"): changedAfter, at("mademine.txt"): changedAfter})
	holds(t, work, map[string]string{"a.txt": "original\n", "b.txt": "MINE\n", "c.txt": "original\n", "mine.txt": "MINE\n", "made.txt": "", "mademine.txt": "MINE\n"})
	takesBack(t, again, nil, nil)
}

// What the person did between two turns is still there when both are taken back.
func TestEachUndoLeavesWhatCameBetween(t *testing.T) {
	t.Parallel()
	gitOr(t, "git is required for the shadow store")
	store, project := freshProject(t)
	put(t, project, "b.txt", "original\n")
	put(t, project, "c.txt", "original\n")
	store.BeginTurn(context.Background())
	put(t, project, "kept.txt", "first turn\n")
	put(t, project, "b.txt", "first turn\n")
	store.EndTurn(context.Background())
	put(t, project, "c.txt", "MINE\n")
	put(t, project, "own.txt", "MINE\n")
	store.BeginTurn(context.Background())
	put(t, project, "kept.txt", "second turn\n")
	put(t, project, "c.txt", "MINE\nsecond turn\n")
	store.EndTurn(context.Background())
	put(t, project, "late.txt", "MINE\n")

	takesBack(t, store, []string{"c.txt", "kept.txt"}, nil)
	holds(t, project, map[string]string{"kept.txt": "first turn\n", "c.txt": "MINE\n", "b.txt": "first turn\n"})
	takesBack(t, store, []string{"b.txt", "kept.txt"}, nil)
	holds(t, project, map[string]string{"kept.txt": "one\n", "b.txt": "original\n", "c.txt": "MINE\n", "own.txt": "MINE\n", "late.txt": "MINE\n"})
}

// A turn that waits for a limit to lift goes on later. What the person did while
// it waited is theirs.
func TestWhatWasChangedWhileATurnWaitedIsLeft(t *testing.T) {
	t.Parallel()
	for name, project := range map[string]func(*testing.T) (*Store, string){"in a repository": freshProject, "outside one": storeWith} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			gitOr(t, "git is required for the shadow store")
			store, work := project(t)
			said := func(name string) string {
				if store.Strategy() == StrategyShadow {
					return name
				}
				return filepath.Join(work, name)
			}
			for _, name := range []string{"a.txt", "b.txt", "c.txt", "d.txt"} {
				put(t, work, name, "original\n")
			}
			store.BeginTurn(context.Background())
			edit(t, store, work, "a.txt", "by kolk\n")
			edit(t, store, work, "c.txt", "by kolk\n")
			edit(t, store, work, "made.txt", "by kolk\n")
			store.EndTurn(context.Background())
			put(t, work, "b.txt", "MINE\n")
			put(t, work, "c.txt", "by kolk\nMINE\n")
			again, err := Open(store.dir) // the limit can take a night
			if err != nil {
				t.Fatal(err)
			}
			again.UseShadow(context.Background(), work)
			again.ResumeTurn(context.Background())
			edit(t, again, work, "a.txt", "by kolk again\n")
			edit(t, again, work, "d.txt", "by kolk\n")
			edit(t, again, work, "made.txt", "by kolk again\n")
			again.EndTurn(context.Background())
			put(t, work, "e.txt", "MINE\n")
			again.EndTurn(context.Background()) // it has ended, and that is when

			takesBack(t, again, []string{said("a.txt"), said("d.txt"), said("made.txt")}, map[string]string{said("c.txt"): changedAfter})
			holds(t, work, map[string]string{"a.txt": "original\n", "b.txt": "MINE\n", "c.txt": "by kolk\nMINE\n", "d.txt": "original\n", "e.txt": "MINE\n", "made.txt": ""})
		})
	}
}

// A turn that goes on in the same breath has no pause to look for: the switch to
// another model happens inside it.
func TestATurnResumedInsideItselfIsOne(t *testing.T) {
	t.Parallel()
	gitOr(t, "git is required for the shadow store")
	store, project := freshProject(t)
	store.BeginTurn(context.Background())
	put(t, project, "kept.txt", "first model\n")
	store.ResumeTurn(context.Background())
	put(t, project, "made.txt", "second model\n")
	store.EndTurn(context.Background())
	store.EndTurn(context.Background())
	if spans := store.spans[1]; len(spans) != 1 {
		t.Errorf("spans %+v, want one", spans)
	}
	takesBack(t, store, []string{"kept.txt", "made.txt"}, nil)
}

// A program that was killed did not say where its turn ended, and one from before
// this was kept never did. Whose changes are whose is not known, so nothing is
// taken back unless the person says all of it.
func TestATurnWithoutAnEndIsNotGuessedAt(t *testing.T) {
	t.Parallel()
	gitOr(t, "git is required for the shadow store")
	older := func(_ *testing.T, store *Store, _ string) *Store {
		store.spans = map[int][]Span{}
		for i := range store.entries {
			store.entries[i].After = ""
		}
		return store
	}
	for name, reopen := range map[string]func(*testing.T, *Store, string) *Store{
		"killed": func(_ *testing.T, store *Store, _ string) *Store { return store },
		"killed and resumed": func(_ *testing.T, store *Store, _ string) *Store {
			store.ResumeTurn(context.Background())
			store.EndTurn(context.Background())
			return store
		},
		"from an older version": older,
		"from an older version and resumed": func(t *testing.T, store *Store, work string) *Store {
			older(t, store, work)
			store.ResumeTurn(context.Background())
			store.EndTurn(context.Background())
			return store
		},
	} {
		for where, project := range map[string]func(*testing.T) (*Store, string){"in a repository": freshProject, "outside one": storeWith} {
			t.Run(name+" "+where, func(t *testing.T) {
				t.Parallel()
				store, work := project(t)
				put(t, work, "a.txt", "original\n")
				store.BeginTurn(context.Background())
				edit(t, store, work, "a.txt", "changed\n")
				if strings.HasPrefix(name, "from an older version") {
					store.EndTurn(context.Background())
				}
				again, err := Open(store.dir)
				if err != nil {
					t.Fatal(err)
				}
				again.UseShadow(context.Background(), work)
				again = reopen(t, again, work)
				restored, kept, err := again.RewindLastTurn(context.Background(), false)
				var unknown *UnknownEnd
				if !errors.As(err, &unknown) || len(unknown.Files) != 1 || !strings.HasSuffix(unknown.Files[0], "a.txt") || len(restored)+len(kept) != 0 {
					t.Fatalf("restored %q, kept %q, err %v; want a refusal that names the file", restored, kept, err)
				}
				holds(t, work, map[string]string{"a.txt": "changed\n"})
				if restored, _, err = again.RewindLastTurn(context.Background(), true); err != nil || len(restored) != 1 {
					t.Fatalf("restored %q, %v", restored, err)
				}
				holds(t, work, map[string]string{"a.txt": "original\n"})
				takesBack(t, again, nil, nil)
			})
		}
	}
}

// Without an end there is still nothing to ask when nothing is different.
func TestATurnWithoutAnEndThatChangedNothingIsTakenBack(t *testing.T) {
	t.Parallel()
	gitOr(t, "git is required for the shadow store")
	store, _ := freshProject(t)
	store.BeginTurn(context.Background())
	takesBack(t, store, nil, nil)
	if len(store.snapshots)+len(store.spans) != 0 {
		t.Errorf("the turn is still recorded: %v %v", store.snapshots, store.spans)
	}
}

// "All" is what /undo did before it knew where a turn ended.
func TestAllPutsEverythingBackToWhereTheTurnBegan(t *testing.T) {
	t.Parallel()
	for name, project := range map[string]func(*testing.T) (*Store, string){"in a repository": freshProject, "outside one": storeWith} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			gitOr(t, "git is required for the shadow store")
			store, work := project(t)
			put(t, work, "a.txt", "original\n")
			store.BeginTurn(context.Background())
			edit(t, store, work, "a.txt", "by kolk\n")
			store.EndTurn(context.Background())
			put(t, work, "a.txt", "MINE\n")
			restored, kept, err := store.RewindLastTurn(context.Background(), true)
			if err != nil || len(restored) != 1 || len(kept) != 0 {
				t.Fatalf("restored %q, kept %q, %v", restored, kept, err)
			}
			holds(t, work, map[string]string{"a.txt": "original\n"})
			takesBack(t, store, nil, nil)
		})
	}
}

// A turn can take a rule out of .gitignore. What it then lets git see was there
// all along, and is not something the turn made.
func TestFilesThatWereIgnoredAreNotTakenForNewOnes(t *testing.T) {
	t.Parallel()
	gitOr(t, "git is required for the shadow store")
	for name, after := range map[string]string{"left alone": "", "changed again": "# MINE\n"} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			store, project := freshProject(t)
			put(t, project, "out/app", "built\n")
			put(t, project, "sub/.gitignore", "secret.txt\n")
			put(t, project, "sub/secret.txt", "KEY=original\n")
			put(t, project, "local.cfg", "original\n")
			store.BeginTurn(context.Background())
			put(t, project, ".gitignore", "nothing\n")
			remove(t, project, "sub/.gitignore")
			edit(t, store, project, "local.cfg", "by kolk\n")
			put(t, project, "made.txt", "new\n")
			store.EndTurn(context.Background())
			kept := map[string]string{}
			rules := ".env\n*.cfg\nout/\n"
			restored := []string{".gitignore", "local.cfg", "made.txt", "sub/.gitignore"}
			if after != "" {
				put(t, project, ".gitignore", after)
				kept[".gitignore"], rules, restored = changedAfter, after, restored[1:]
			}
			takesBack(t, store, restored, kept)
			holds(t, project, map[string]string{
				".gitignore": rules, "sub/.gitignore": "secret.txt\n", "made.txt": "",
				".env": "KEY=original\n", "out/app": "built\n", "sub/secret.txt": "KEY=original\n", "local.cfg": "original\n",
			})
		})
	}
}

// A file can have become a folder, and a folder a file or a link. Nothing of the
// person's is removed to make room, and nothing is removed through a link.
func TestWhatIsInTheWayIsLeft(t *testing.T) {
	t.Parallel()
	if runtime.GOOS == "windows" {
		t.Skip("links")
	}
	gitOr(t, "git is required for the shadow store")
	const inTheWay = "something else is in its place now"
	elsewhere := t.TempDir()
	put(t, elsewhere, "made.txt", "theirs\n")
	put(t, elsewhere, "held.txt", "theirs\n")
	store, project := freshProject(t)
	for _, name := range []string{"clean", "shared", "dir/held.txt", "linked/held.txt", "filed/held.txt"} {
		put(t, project, name, "original\n")
	}
	store.BeginTurn(context.Background())
	for _, name := range []string{"clean", "shared"} {
		remove(t, project, name)
		put(t, project, name+"/deep/new.txt", "new\n")
	}
	if err := os.RemoveAll(filepath.Join(project, "dir")); err != nil {
		t.Fatal(err)
	}
	put(t, project, "dir", "a file now\n")
	put(t, project, "linked/held.txt", "changed\n")
	put(t, project, "filed/held.txt", "changed\n")
	put(t, project, "made/made.txt", "new\n")
	store.EndTurn(context.Background())
	put(t, project, "shared/own.txt", "MINE\n")
	for _, name := range []string{"linked", "made", "filed"} {
		if err := os.RemoveAll(filepath.Join(project, name)); err != nil {
			t.Fatal(err)
		}
	}
	link(t, elsewhere, project, "linked")
	link(t, elsewhere, project, "made")
	put(t, project, "filed", "MINE\n")

	takesBack(t, store, []string{"clean", "clean/deep/new.txt", "dir", "dir/held.txt", "shared/deep/new.txt"},
		map[string]string{"shared": inTheWay, "linked/held.txt": inTheWay, "filed/held.txt": inTheWay})
	holds(t, project, map[string]string{
		"clean": "original\n", "dir/held.txt": "original\n", "shared/own.txt": "MINE\n", "shared/deep/new.txt": "",
		"linked": "-> " + elsewhere, "made": "-> " + elsewhere, "filed": "MINE\n",
	})
	holds(t, elsewhere, map[string]string{"made.txt": "theirs\n", "held.txt": "theirs\n"})
}

// A repository inside the project is not kolk's to take apart.
func TestARepositoryMadeInTheTurnIsLeft(t *testing.T) {
	t.Parallel()
	gitOr(t, "git is required for the shadow store")
	store, project := freshProject(t)
	store.BeginTurn(context.Background())
	nested := filepath.Join(project, "nested")
	if err := os.Mkdir(nested, 0o755); err != nil {
		t.Fatal(err)
	}
	gitOut(t, nested, "init", "--quiet")
	put(t, nested, "inside.txt", "x\n")
	gitOut(t, nested, "add", "-A")
	gitOut(t, nested, "-c", "user.name=t", "-c", "user.email=t@example.invalid", "commit", "--quiet", "-m", "x")
	put(t, project, "kept.txt", "two\n")
	store.EndTurn(context.Background())
	takesBack(t, store, []string{"kept.txt"}, map[string]string{"nested": repository})
	holds(t, project, map[string]string{"nested/inside.txt": "x\n", "kept.txt": "one\n"})
}

// Permissions come back as well: the person's own, and whether a file can be run.
func TestAnUndoPutsBackWhetherAFileCanBeRun(t *testing.T) {
	t.Parallel()
	if runtime.GOOS == "windows" {
		t.Skip("POSIX modes")
	}
	gitOr(t, "git is required for the shadow store")
	for _, all := range []bool{false, true} {
		store, project := freshProject(t)
		mode := func(name string, perm os.FileMode) {
			t.Helper()
			if err := os.Chmod(filepath.Join(project, name), perm); err != nil {
				t.Fatal(err)
			}
		}
		for _, name := range []string{"run.sh", "tool.sh", "private.sh"} {
			put(t, project, name, "true\n")
		}
		mode("tool.sh", 0o750)
		mode("private.sh", 0o600)
		store.BeginTurn(context.Background())
		mode("run.sh", 0o755)
		mode("tool.sh", 0o640)
		mode("private.sh", 0o700)
		store.EndTurn(context.Background())
		if _, _, err := store.RewindLastTurn(context.Background(), all); err != nil {
			t.Fatal(err)
		}
		for name, want := range map[string]os.FileMode{"run.sh": 0o644, "tool.sh": 0o750, "private.sh": 0o600} {
			if info, err := os.Stat(filepath.Join(project, name)); err != nil || info.Mode().Perm() != want {
				t.Errorf("all=%v: %s is %v, want %v (%v)", all, name, info.Mode().Perm(), want, err)
			}
		}
	}
}

// Taking back one subagent leaves the person's own changes as well, and is part
// of the turn for the undo that takes back the rest.
func TestTakingBackATaskLeavesOwnChanges(t *testing.T) {
	t.Parallel()
	gitOr(t, "git is required for the shadow store")
	store, project := freshProject(t)
	put(t, project, "b.txt", "original\n")
	put(t, project, "c.txt", "original\n")
	store.BeginTurn(context.Background())
	put(t, project, "kept.txt", "before the task\n")
	task := store.BeginTask(context.Background(), "one")
	put(t, project, "kept.txt", "the task\n")
	put(t, project, "b.txt", "the task\n")
	store.EndTask(context.Background(), task)
	put(t, project, "c.txt", "after the task\n")
	store.EndTurn(context.Background())
	put(t, project, "b.txt", "the task\nMINE\n")
	put(t, project, "own.txt", "MINE\n")

	result, err := store.RewindTask(context.Background(), 1)
	if err != nil || !slices.Equal(result.Restored, []string{"kept.txt"}) || !slices.Equal(result.Kept, []string{"b.txt"}) {
		t.Errorf("%+v, %v", result, err)
	}
	holds(t, project, map[string]string{"kept.txt": "before the task\n", "b.txt": "the task\nMINE\n"})
	takesBack(t, store, []string{"c.txt", "kept.txt"}, map[string]string{"b.txt": changedAfter})
	holds(t, project, map[string]string{"kept.txt": "one\n", "c.txt": "original\n", "b.txt": "the task\nMINE\n", "own.txt": "MINE\n"})
}

// Two names that differ in case are one file on many disks.
func TestAFileRenamedInCaseOnlyComesBack(t *testing.T) {
	t.Parallel()
	gitOr(t, "git is required for the shadow store")
	store, project := freshProject(t)
	put(t, project, "Readme.md", "original\n")
	if !exists(project, "README.md") {
		t.Skip("this disk tells the two apart")
	}
	for _, mine := range []bool{false, true} {
		store.BeginTurn(context.Background())
		if err := os.Rename(filepath.Join(project, "Readme.md"), filepath.Join(project, "README.md")); err != nil {
			t.Fatal(err)
		}
		store.EndTurn(context.Background())
		want := "original\n"
		if mine {
			want = "MINE\n"
			put(t, project, "README.md", want)
		}
		// Git may not see such a move at all; what matters is what the file holds.
		if _, _, err := store.RewindLastTurn(context.Background(), false); err != nil {
			t.Fatal(err)
		}
		if got := read(t, project, "README.md"); got != want {
			t.Errorf("mine=%v: the file holds %q", mine, got)
		}
	}
}

// The person's repository is theirs: an undo touches neither its index nor what
// they staged since.
func TestAnUndoLeavesWhatWasStaged(t *testing.T) {
	t.Parallel()
	gitOr(t, "git is required for the shadow store")
	store, project := freshProject(t)
	store.BeginTurn(context.Background())
	put(t, project, "made.txt", "new\n")
	store.EndTurn(context.Background())
	put(t, project, "own.txt", "MINE\n")
	gitOut(t, project, "add", "own.txt")
	takesBack(t, store, []string{"made.txt"}, nil)
	if got := gitOut(t, project, "diff", "--cached", "--name-only"); got != "own.txt\n" {
		t.Errorf("staged %q", got)
	}
	if out, err := exec.Command("git", "-C", project, "fsck").CombinedOutput(); err != nil {
		t.Errorf("fsck: %v: %s", err, out)
	}
}

// endAndRewind is for the tests about what a turn itself did: it ends, and it is
// taken back at once, so nothing can have changed in between.
func endAndRewind(s *Store) ([]string, error) {
	s.EndTurn(context.Background())
	restored, kept, err := s.RewindLastTurn(context.Background(), false)
	if err == nil && len(kept) > 0 {
		err = fmt.Errorf("left as they are: %v", kept)
	}
	return restored, err
}

// A turn that is taken back leaves nothing behind that a later question trips on:
// what it had deleted is not "changed" for being there again.
func TestWhatCameBackIsNotAChange(t *testing.T) {
	t.Parallel()
	gitOr(t, "git is required for the shadow store")
	store, project := freshProject(t)
	store.BeginTurn(context.Background())
	put(t, project, "kept.txt", "first turn\n")
	store.EndTurn(context.Background())
	store.BeginTurn(context.Background())
	remove(t, project, "kept.txt")
	store.EndTurn(context.Background())
	takesBack(t, store, []string{"kept.txt"}, nil)
	listed(t, store, project, "1 edited kept.txt")
	// Nor is it one git has to be asked about, file by file, from now on.
	if made, err := store.shadow.fields(context.Background(), "git ls-files -z --others --exclude-standard", nil); err != nil || len(made) != 0 {
		t.Errorf("new to the store: %q, %v", made, err)
	}
	remove(t, project, "kept.txt")
	store.BeginTurn(context.Background())
	store.EndTurn(context.Background())
	put(t, project, "kept.txt", "first turn\n") // put back by hand, after a snapshot without it
	takesBack(t, store, nil, nil)
	takesBack(t, store, []string{"kept.txt"}, nil)
	holds(t, project, map[string]string{"kept.txt": "one\n"})
}

// The same goes for taking back one subagent of a turn that was cut short.
func TestATaskOfATurnWithoutAnEndIsNotGuessedAt(t *testing.T) {
	t.Parallel()
	gitOr(t, "git is required for the shadow store")
	store, project := freshProject(t)
	store.BeginTurn(context.Background())
	task := store.BeginTask(context.Background(), "one")
	put(t, project, "kept.txt", "the task\n")
	store.EndTask(context.Background(), task)
	again, err := Open(store.dir)
	if err != nil {
		t.Fatal(err)
	}
	again.UseShadow(context.Background(), project)
	var unknown *UnknownEnd
	if result, err := again.RewindTask(context.Background(), 1); !errors.As(err, &unknown) || !slices.Equal(unknown.Files, []string{"kept.txt"}) {
		t.Fatalf("%+v, %v; want a refusal that names the file", result, err)
	}
	holds(t, project, map[string]string{"kept.txt": "the task\n"})
	// It can be asked again, and while the turn runs there is nothing to guess.
	if result, err := store.RewindTask(context.Background(), 1); err != nil || !slices.Equal(result.Restored, []string{"kept.txt"}) {
		t.Fatalf("%+v, %v", result, err)
	}
}

// It is asked once and answered in full: every file, in order, and none that is
// as it was.
func TestTheRefusalNamesWhatIsDifferent(t *testing.T) {
	t.Parallel()
	gitOr(t, "git is required for the shadow store")
	store, project := freshProject(t)
	put(t, project, "local.cfg", "original\n")
	store.BeginTurn(context.Background())
	edit(t, store, project, "local.cfg", "by kolk\n")
	edit(t, store, project, ".env", "by kolk\n")
	put(t, project, "kept.txt", "by a command\n")
	put(t, project, "local.cfg", "original\n")
	var unknown *UnknownEnd
	if _, _, err := store.RewindLastTurn(context.Background(), false); !errors.As(err, &unknown) || !slices.Equal(unknown.Files, []string{".env", "kept.txt"}) {
		t.Errorf("%v, want .env and kept.txt", err)
	}
}

// A turn that went on after a wait and was then cut short has no end either, even
// when only a command had changed anything by then.
func TestATurnKilledAfterItWentOnHasNoEnd(t *testing.T) {
	t.Parallel()
	gitOr(t, "git is required for the shadow store")
	store, project := freshProject(t)
	store.BeginTurn(context.Background())
	store.EndTurn(context.Background())
	store.ResumeTurn(context.Background())
	put(t, project, "kept.txt", "by a command\n")
	again, err := Open(store.dir)
	if err != nil {
		t.Fatal(err)
	}
	again.UseShadow(context.Background(), project)
	var unknown *UnknownEnd
	if restored, kept, err := again.RewindLastTurn(context.Background(), false); !errors.As(err, &unknown) {
		t.Errorf("restored %q, kept %q, %v; want a refusal", restored, kept, err)
	}
}

// A session can be resumed whose files were never looked at. The turn that goes
// on is then the first one known.
func TestATurnThatGoesOnUnknownIsTheFirst(t *testing.T) {
	t.Parallel()
	gitOr(t, "git is required for the shadow store")
	store, project := freshProject(t)
	store.ResumeTurn(context.Background())
	put(t, project, "kept.txt", "by a command\n")
	store.EndTurn(context.Background())
	listed(t, store, project, "1 edited kept.txt")
	takesBack(t, store, []string{"kept.txt"}, nil)
}

// A turn can delete a file and have git ignore its name. What the person then puts
// there is not in any snapshot, so nothing but looking tells that it is there.
func TestAnIgnoredFileInTheWayIsLeft(t *testing.T) {
	t.Parallel()
	gitOr(t, "git is required for the shadow store")
	store, project := freshProject(t)
	put(t, project, "settings.ini", "original\n")
	store.BeginTurn(context.Background())
	remove(t, project, "settings.ini")
	put(t, project, ".gitignore", ".env\n*.cfg\nout/\nsettings.ini\n")
	store.EndTurn(context.Background())
	put(t, project, "settings.ini", "MINE\n")
	takesBack(t, store, []string{".gitignore"}, map[string]string{"settings.ini": "something else is in its place now"})
	holds(t, project, map[string]string{"settings.ini": "MINE\n", ".gitignore": ".env\n*.cfg\nout/\n"})
}

// The names come from a comparison made a moment ago, and a folder can have become
// a link since. Nothing is removed on the other side of one.
func TestNothingIsRemovedThroughALink(t *testing.T) {
	t.Parallel()
	if runtime.GOOS == "windows" {
		t.Skip("links")
	}
	gitOr(t, "git is required for the shadow store")
	store, project := freshProject(t)
	store.BeginTurn(context.Background())
	elsewhere := t.TempDir()
	put(t, elsewhere, "made.txt", "theirs\n")
	if err := os.Mkdir(filepath.Join(elsewhere, "empty"), 0o755); err != nil {
		t.Fatal(err)
	}
	link(t, elsewhere, project, "linked")
	made := []heldFile{{name: "linked/made.txt", kind: Created}, {name: "linked/empty/gone.txt", kind: Created}}
	done, blocked, err := store.shadow.putBack(context.Background(), store.snapshots[1], made, nil)
	if err != nil || len(done) != 0 || !slices.Equal(blocked, []string{"linked/made.txt", "linked/empty/gone.txt"}) {
		t.Errorf("done %q, blocked %q, %v", done, blocked, err)
	}
	holds(t, project, map[string]string{"linked": "-> " + elsewhere})
	holds(t, elsewhere, map[string]string{"made.txt": "theirs\n"})
	if _, err := os.Stat(filepath.Join(elsewhere, "empty")); err != nil {
		t.Errorf("a folder behind the link: %v", err)
	}
}

// Whatever took a file's place is looked at without being opened: reading a pipe
// waits for somebody to write to it.
func TestAPipeInTheWayDoesNotHoldTheUndo(t *testing.T) {
	t.Parallel()
	store, work := storeWith(t)
	put(t, work, "a.txt", "original\n")
	store.BeginTurn(context.Background())
	edit(t, store, work, "a.txt", "by kolk\n")
	store.EndTurn(context.Background())
	remove(t, work, "a.txt")
	if out, err := exec.Command("mkfifo", filepath.Join(work, "a.txt")).CombinedOutput(); err != nil {
		t.Skipf("no pipes here: %v: %s", err, out)
	}
	ended := make(chan map[string]string, 1)
	go func() {
		_, kept, _ := store.RewindLastTurn(context.Background(), false)
		ended <- kept
	}()
	select {
	case kept := <-ended:
		if kept[filepath.Join(work, "a.txt")] != changedAfter {
			t.Errorf("kept %q", kept)
		}
	case <-time.After(20 * time.Second):
		t.Fatal("the undo waits for the pipe")
	}
}
