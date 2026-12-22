package checkpoint

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
)

// A whole-tree snapshot holds what git would add, and that is not every file:
// not one the project ignores, and not one inside a nested repository. When
// kolk's own tools change such a file, the snapshot cannot put it back, so the
// file is copied first, as it is in a folder that is no repository at all.

// ignoringProject is a repository that ignores .env, *.cfg and out/, with an
// .env in it.
func ignoringProject(t *testing.T) (*Store, string) {
	t.Helper()
	store, project := storeOnProject(t)
	write(t, project, ".gitignore", ".env\n*.cfg\nout/\n")
	write(t, project, ".env", "KEY=original\n")
	return store, project
}

// edit is what kolk's file tools do: ask for the copy, then write.
func edit(t *testing.T, store *Store, project, name, body string) {
	t.Helper()
	path := filepath.Join(project, filepath.FromSlash(name))
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := store.Record(context.Background(), "write_file", path); err != nil {
		t.Fatalf("recording %s: %v", name, err)
	}
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
}

func rewind(t *testing.T, store *Store) []string {
	t.Helper()
	restored, err := store.RewindLastTurn(context.Background())
	if err != nil {
		t.Fatalf("rewind: %v", err)
	}
	slices.Sort(restored)
	return restored
}

// backups counts the copies the store keeps.
func backups(t *testing.T, store *Store) int {
	t.Helper()
	found, err := filepath.Glob(filepath.Join(store.dir, "*.bak"))
	if err != nil {
		t.Fatal(err)
	}
	return len(found)
}

func TestUndoPutsBackAnIgnoredFileKolkEdited(t *testing.T) {
	t.Parallel()
	gitOr(t, "git is required for the shadow store")
	store, project := ignoringProject(t)
	if err := os.Chmod(filepath.Join(project, ".env"), 0o640); err != nil {
		t.Fatal(err)
	}

	store.BeginTurn(context.Background())
	edit(t, store, project, ".env", "KEY=changed\n")
	edit(t, store, project, ".env", "KEY=changed twice\n")
	edit(t, store, project, "made.cfg", "new\n")
	edit(t, store, project, "out/deep/made.txt", "new\n")
	edit(t, store, project, "kept.txt", "changed\n")

	restored := rewind(t, store)
	if want := []string{".env", "kept.txt", "made.cfg", "out/deep/made.txt"}; !slices.Equal(restored, want) {
		t.Errorf("restored %q, want %q: each once, named from the project", restored, want)
	}
	if got := read(t, project, ".env"); got != "KEY=original\n" {
		t.Errorf(".env = %q after the undo", got)
	}
	if got := read(t, project, "kept.txt"); got != "one\n" {
		t.Errorf("kept.txt = %q after the undo", got)
	}
	if exists(project, "made.cfg") || exists(project, "out/deep/made.txt") {
		t.Error("an ignored file kolk created is still there")
	}
	if runtime.GOOS != "windows" {
		if info, err := os.Stat(filepath.Join(project, ".env")); err != nil || info.Mode().Perm() != 0o640 {
			t.Errorf(".env came back as %v, %v", info.Mode(), err)
		}
	}
	if left := backups(t, store); left != 0 || len(store.Changes()) != 0 {
		t.Errorf("%d copies and %d records are left of a turn that was taken back", left, len(store.Changes()))
	}
}

// What the snapshot holds is not copied a second time.
func TestAFileTheSnapshotHoldsIsNotCopied(t *testing.T) {
	t.Parallel()
	gitOr(t, "git is required for the shadow store")
	store, project := ignoringProject(t)
	write(t, project, "odd 'name: $HOME.txt", "odd\n")
	store.BeginTurn(context.Background())
	edit(t, store, project, "kept.txt", "changed\n")
	edit(t, store, project, "odd 'name: $HOME.txt", "changed\n")
	if n := backups(t, store); n != 0 {
		t.Fatalf("%d copies of files the snapshot already holds", n)
	}
	rewind(t, store)
	if got := read(t, project, "odd 'name: $HOME.txt"); got != "odd\n" {
		t.Errorf("the oddly named file = %q", got)
	}
}

// The snapshot is asked, not the ignore rules: they can change within the turn.
func TestAnIgnoredFileIsPutBackWhenTheTurnChangedTheRules(t *testing.T) {
	t.Parallel()
	gitOr(t, "git is required for the shadow store")
	store, project := ignoringProject(t)
	store.BeginTurn(context.Background())
	edit(t, store, project, ".gitignore", "*.cfg\n")
	edit(t, store, project, ".env", "KEY=changed\n")
	rewind(t, store)
	if got := read(t, project, ".env"); got != "KEY=original\n" {
		t.Errorf(".env = %q after the undo", got)
	}
	if got := read(t, project, ".gitignore"); got != ".env\n*.cfg\nout/\n" {
		t.Errorf(".gitignore = %q after the undo", got)
	}
}

// Two kinds of file git does not add although the project uses them: one it
// tracks against its own rules, and one inside a repository of its own.
func TestFilesGitDoesNotAddArePutBack(t *testing.T) {
	t.Parallel()
	gitOr(t, "git is required for the shadow store")
	store, project := ignoringProject(t)
	if err := os.MkdirAll(filepath.Join(project, "out"), 0o755); err != nil {
		t.Fatal(err)
	}
	write(t, project, "out/bundle.js", "built\n")
	gitOut(t, project, "add", "-f", "out/bundle.js")
	nested := filepath.Join(project, "vendor", "lib")
	if err := os.MkdirAll(nested, 0o755); err != nil {
		t.Fatal(err)
	}
	write(t, project, "vendor/lib/lib.c", "theirs\n")
	for _, args := range [][]string{{"init", "--quiet"}, {"add", "-A"}, {"-c", "user.name=T", "-c", "user.email=t@example.invalid", "commit", "--quiet", "-m", "lib"}} {
		cmd := exec.Command("git", args...)
		cmd.Dir = nested
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v: %s", args, err, out)
		}
	}
	store.BeginTurn(context.Background())
	edit(t, store, project, "out/bundle.js", "changed\n")
	edit(t, store, project, "vendor/lib/lib.c", "changed\n")
	rewind(t, store)
	if got := read(t, project, "out/bundle.js"); got != "built\n" {
		t.Errorf("the tracked build output = %q", got)
	}
	if got := read(t, project, "vendor/lib/lib.c"); got != "theirs\n" {
		t.Errorf("the nested repository's file = %q", got)
	}
}

// A file bash made and kolk then edited was not there when the turn began, so it
// is not there after the undo, whatever the copy says.
func TestAFileMadeInTheTurnIsGoneAfterTheUndo(t *testing.T) {
	t.Parallel()
	gitOr(t, "git is required for the shadow store")
	store, project := ignoringProject(t)
	store.BeginTurn(context.Background())
	write(t, project, "made.txt", "by bash\n")
	edit(t, store, project, "made.txt", "by kolk\n")
	if restored := rewind(t, store); !slices.Equal(restored, []string{"made.txt"}) {
		t.Errorf("restored %q", restored)
	}
	if exists(project, "made.txt") {
		t.Error("a file made in the turn is still there")
	}
}

// Each turn takes back its own edit, also after kolk was closed in between.
func TestAnIgnoredFileGoesBackTurnByTurnAcrossARestart(t *testing.T) {
	t.Parallel()
	gitOr(t, "git is required for the shadow store")
	store, project := ignoringProject(t)
	store.BeginTurn(context.Background())
	edit(t, store, project, ".env", "KEY=first\n")
	store.BeginTurn(context.Background())
	edit(t, store, project, ".env", "KEY=second\n")

	again, err := Open(store.dir)
	if err != nil {
		t.Fatal(err)
	}
	again.UseShadow(context.Background(), project)
	for _, want := range []string{"KEY=first\n", "KEY=original\n"} {
		rewind(t, again)
		if got := read(t, project, ".env"); got != want {
			t.Fatalf(".env = %q, want %q", got, want)
		}
	}
	// What was taken back is not offered again after another restart.
	if again, err = Open(store.dir); err != nil {
		t.Fatal(err)
	}
	if left := again.Changes(); len(left) != 0 {
		t.Errorf("%d records are left: %+v", len(left), left)
	}
}

// A file outside the project is not kolk's to put back, and one edited there must
// not make the turn impossible to undo.
func TestAFileOutsideTheProjectDoesNotStopTheUndo(t *testing.T) {
	t.Parallel()
	gitOr(t, "git is required for the shadow store")
	store, project := ignoringProject(t)
	outside := t.TempDir()
	write(t, outside, "notes.txt", "before\n")
	store.BeginTurn(context.Background())
	edit(t, store, outside, "notes.txt", "after\n")
	edit(t, store, project, ".env", "KEY=changed\n")
	if restored := rewind(t, store); !slices.Equal(restored, []string{".env"}) {
		t.Errorf("restored %q", restored)
	}
	if got := read(t, outside, "notes.txt"); got != "after\n" {
		t.Errorf("the file outside = %q", got)
	}
}

// A refusal says what is in the way and asks for another /undo. By then every
// copy must still be there, also those of the files put back before it stopped.
func TestAnUndoThatWasRefusedCanBeRunAgain(t *testing.T) {
	t.Parallel()
	if runtime.GOOS == "windows" {
		t.Skip("symlink semantics")
	}
	gitOr(t, "git is required for the shadow store")
	for name, repository := range map[string]bool{"in a repository": true, "outside one": false} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			var store *Store
			var project string
			if repository {
				store, project = ignoringProject(t)
			} else {
				var err error
				if store, err = Open(t.TempDir()); err != nil {
					t.Fatal(err)
				}
				project = t.TempDir()
				store.UseShadow(context.Background(), project)
				write(t, project, ".env", "KEY=original\n")
				write(t, project, "kept.txt", "one\n")
			}
			write(t, project, "a.cfg", "mine\n")
			store.BeginTurn(context.Background())
			edit(t, store, project, "a.cfg", "changed\n")
			edit(t, store, project, ".env", "KEY=changed\n")
			edit(t, store, project, "kept.txt", "changed\n")
			swapped := filepath.Join(project, "a.cfg")
			if err := os.Remove(swapped); err != nil {
				t.Fatal(err)
			}
			elsewhere := t.TempDir()
			write(t, elsewhere, "theirs.txt", "keep\n")
			if err := os.Symlink(filepath.Join(elsewhere, "theirs.txt"), swapped); err != nil {
				t.Fatal(err)
			}

			if _, err := store.RewindLastTurn(context.Background()); err == nil || !strings.Contains(err.Error(), "a.cfg") {
				t.Fatalf("err = %v, want a refusal that names a.cfg", err)
			}
			if got := read(t, elsewhere, "theirs.txt"); got != "keep\n" {
				t.Fatalf("the link's target = %q", got)
			}
			if err := os.Remove(swapped); err != nil {
				t.Fatal(err)
			}
			rewind(t, store)
			for file, want := range map[string]string{"a.cfg": "mine\n", ".env": "KEY=original\n", "kept.txt": "one\n"} {
				if got := read(t, project, file); got != want {
					t.Errorf("%s = %q, want %q", file, got, want)
				}
			}
			if n := backups(t, store); n != 0 {
				t.Errorf("%d copies are left", n)
			}
		})
	}
}

// Taking back a file kolk created removes it. When a directory above it has
// become a link since, that would remove somebody else's file of the same name.
func TestACreatedFileIsNotRemovedThroughALink(t *testing.T) {
	t.Parallel()
	if runtime.GOOS == "windows" {
		t.Skip("symlink semantics")
	}
	gitOr(t, "git is required for the shadow store")
	store, project := ignoringProject(t)
	elsewhere := t.TempDir()
	write(t, elsewhere, "made.txt", "theirs\n")
	store.BeginTurn(context.Background())
	edit(t, store, project, "out/made.txt", "kolk's\n")
	if err := os.RemoveAll(filepath.Join(project, "out")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(elsewhere, filepath.Join(project, "out")); err != nil {
		t.Fatal(err)
	}
	if _, err := store.RewindLastTurn(context.Background()); err == nil || !strings.Contains(err.Error(), "made.txt") {
		t.Errorf("err = %v, want a refusal that names the file", err)
	}
	if got := read(t, elsewhere, "made.txt"); got != "theirs\n" {
		t.Errorf("the other file = %q", got)
	}
}

// What the turn itself did to a file kolk made does not stop the undo.
func TestACreatedFileThatIsGoneIsDone(t *testing.T) {
	t.Parallel()
	gitOr(t, "git is required for the shadow store")
	store, project := ignoringProject(t)
	store.BeginTurn(context.Background())
	for _, name := range []string{"gone.txt", "folder.txt", "was/inside.txt", "out/folder.cfg"} {
		edit(t, store, project, name, "new\n")
		if err := os.RemoveAll(filepath.Join(project, strings.Split(name, "/")[0])); err != nil {
			t.Fatal(err)
		}
	}
	write(t, project, "was", "a file now\n")
	for _, folder := range []string{"folder.txt", "out/folder.cfg"} {
		if err := os.MkdirAll(filepath.Join(project, folder, "deep"), 0o755); err != nil {
			t.Fatal(err)
		}
		write(t, project, folder+"/deep/x", "x\n")
	}
	rewind(t, store)
	if exists(project, "was") || exists(project, "folder.txt") {
		t.Error("something made in the turn is still there")
	}
}

// A project reached through a link has one name for a file, there or not.
func TestAProjectReachedThroughALinkIsPutBack(t *testing.T) {
	t.Parallel()
	if runtime.GOOS == "windows" {
		t.Skip("symlink semantics")
	}
	gitOr(t, "git is required for the shadow store")
	real := newProject(t)
	project := filepath.Join(t.TempDir(), "link")
	if err := os.Symlink(real, project); err != nil {
		t.Fatal(err)
	}
	store, err := Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	store.UseShadow(context.Background(), project)
	write(t, project, ".gitignore", "*.cfg\n")
	write(t, project, "mine.cfg", "mine\n")
	store.BeginTurn(context.Background())
	edit(t, store, project, "mine.cfg", "changed\n")
	edit(t, store, project, "made.cfg", "new\n")
	if err := os.Remove(filepath.Join(project, "mine.cfg")); err != nil {
		t.Fatal(err)
	}
	if restored := rewind(t, store); !slices.Equal(restored, []string{"made.cfg", "mine.cfg"}) {
		t.Errorf("restored %q", restored)
	}
	if got := read(t, project, "mine.cfg"); got != "mine\n" || exists(project, "made.cfg") {
		t.Errorf("mine.cfg = %q, made.cfg there: %v", got, exists(project, "made.cfg"))
	}
}
