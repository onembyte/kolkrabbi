package checkpoint

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// A rewind writes bytes to a path it recorded earlier. Between the two, a bash
// command -- the model's, or a background one it left running -- can replace
// that path with a symlink to somewhere else. Writing "the file back" would
// then write the backup's bytes into a file outside the project. The restore
// has to notice, refuse, and leave both the target and the backup alone.
func TestRewindRefusesToWriteThroughASymlinkPlantedAtThePath(t *testing.T) {
	t.Parallel()
	if runtime.GOOS == "windows" {
		t.Skip("symlink semantics")
	}
	work, outside := t.TempDir(), t.TempDir()
	victim := filepath.Join(outside, "authorized_keys")
	if err := os.WriteFile(victim, []byte("keep\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	s, err := Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	s.UseShadow(context.Background(), work) // no .git: the copy store, confined to work
	p := filepath.Join(work, "a.txt")
	if err := os.WriteFile(p, []byte("v1\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	s.BeginTurn(context.Background())
	if err := s.Record(context.Background(), "edit_file", p); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte("v2\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	// The swap.
	if err := os.Remove(p); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(victim, p); err != nil {
		t.Fatal(err)
	}

	_, err = endAndRewind(s)
	if got, _ := os.ReadFile(victim); string(got) != "keep\n" {
		t.Fatalf("the rewind wrote through the symlink: %s = %q", victim, got)
	}
	if err == nil {
		t.Fatal("the rewind reported success while the path was a symlink out of the project")
	}
	if !strings.Contains(err.Error(), "a.txt") {
		t.Errorf("the refusal does not name the path: %v", err)
	}
}

// The same escape one level up: the file's directory is swapped for a symlink,
// so the recorded path still "exists" but lives somewhere else now.
func TestRewindRefusesToWriteThroughASymlinkedParentDirectory(t *testing.T) {
	t.Parallel()
	if runtime.GOOS == "windows" {
		t.Skip("symlink semantics")
	}
	work, outside := t.TempDir(), t.TempDir()
	s, err := Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	s.UseShadow(context.Background(), work)
	sub := filepath.Join(work, "sub")
	if err := os.Mkdir(sub, 0o755); err != nil {
		t.Fatal(err)
	}
	p := filepath.Join(sub, "a.txt")
	if err := os.WriteFile(p, []byte("v1\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	s.BeginTurn(context.Background())
	if err := s.Record(context.Background(), "edit_file", p); err != nil {
		t.Fatal(err)
	}
	if err := os.RemoveAll(sub); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, sub); err != nil {
		t.Fatal(err)
	}

	_, err = endAndRewind(s)
	if _, statErr := os.Lstat(filepath.Join(outside, "a.txt")); statErr == nil {
		t.Fatalf("the rewind created %s outside the project through the symlinked directory", filepath.Join(outside, "a.txt"))
	}
	if err == nil {
		t.Fatal("the rewind reported success while the directory was a symlink out of the project")
	}
}

// A link can take the place of a folder that is in git, and the names of the files in it lead
// to other files then. No undo may touch those: they are not in the project.
func TestAnUndoStaysOutOfALinkedFolder(t *testing.T) {
	t.Parallel()
	const link, folder = "rm -r out; ln -s \"$1\" out", "rm out; mkdir out; echo 1 > out/a.txt"
	for name, c := range map[string]struct{ before, turn, after string }{
		"the turn made it":                 {"true", link, "true"},
		"the person made it before":        {link, "echo by > kept.txt", "true"},
		"the person made it after":         {"true", "echo by > out/a.txt; echo by > out/new.txt", link},
		"the turn made a folder of it":     {link, folder, "true"},
		"the person made a folder of that": {"true", link, folder},
		"the turn made it, and staged all": {"true", link + "; git add -A", "true"},
	} {
		for _, how := range []string{"undo", "undo all", "rewind all", "task"} {
			t.Run(name+", "+how, func(t *testing.T) {
				t.Parallel()
				ctx := context.Background()
				store, project := storeOnProject(t)
				elsewhere := t.TempDir()
				run := func(command string) {
					t.Helper()
					cmd := exec.Command("sh", "-c", "set -- '"+elsewhere+"'; "+command)
					cmd.Dir = project
					if out, err := cmd.CombinedOutput(); err != nil {
						t.Fatalf("%s: %v: %s", command, err, out)
					}
				}
				run("mkdir out; echo 1 > out/a.txt; echo 1 > out/b.txt; echo theirs > \"$1/a.txt\"; echo theirs > \"$1/b.txt\"; echo theirs > \"$1/new.txt\"; " + c.before)
				store.EndTurn(ctx)
				state := func() string {
					to, _ := os.Readlink(filepath.Join(project, "out"))
					return to + read(t, project, "out/a.txt") + read(t, project, "out/b.txt") + read(t, project, "out/new.txt") + read(t, project, "kept.txt")
				}
				was := state()
				store.BeginTurn(ctx)
				task := store.BeginTask(ctx, "it")
				run(c.turn)
				store.EndTask(ctx, task)
				store.EndTurn(ctx)
				run(c.after)
				var err error
				switch how {
				case "undo":
					_, _, _, err = store.UndoLastTurn(ctx, false)
				case "undo all":
					_, _, _, err = store.UndoLastTurn(ctx, true)
				case "rewind all":
					_, _, _, err = store.RewindLastTurn(ctx, true)
				case "task":
					_, err = store.RewindTask(ctx, 1)
				}
				if err != nil {
					t.Error(err)
				}
				if got := state(); (c.after == "true" || strings.HasSuffix(how, "all")) && got != was {
					t.Errorf("it was\n%s\nand is\n%s", was, got)
				}
				for _, name := range []string{"a.txt", "b.txt", "new.txt"} {
					if got := read(t, elsewhere, name); got != "theirs\n" {
						t.Errorf("the other %s is %q", name, got)
					}
				}
			})
		}
	}
}
