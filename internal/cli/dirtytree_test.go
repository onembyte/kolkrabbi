package cli

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestUncommittedFilesNamesWhatIsChanged(t *testing.T) {
	t.Parallel()
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git is required")
	}
	dir := t.TempDir()
	for _, args := range [][]string{
		{"init", "--quiet", "--initial-branch=main"},
		{"config", "user.email", "t@example.invalid"},
		{"config", "user.name", "T"},
	} {
		cmd := exec.Command("git", args...)
		cmd.Dir = dir
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v: %s", args, err, out)
		}
	}
	if err := os.WriteFile(filepath.Join(dir, "kept.txt"), []byte("one\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{{"add", "-A"}, {"commit", "--quiet", "-m", "first"}} {
		cmd := exec.Command("git", args...)
		cmd.Dir = dir
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v: %s", args, err, out)
		}
	}

	look := uncommittedFiles(dir)
	if files := look(context.Background()); len(files) != 0 {
		t.Fatalf("a clean tree reported %v", files)
	}

	if err := os.WriteFile(filepath.Join(dir, "kept.txt"), []byte("two\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "new.txt"), []byte("x\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	files := look(context.Background())
	joined := strings.Join(files, " ")
	for _, want := range []string{"kept.txt", "new.txt"} {
		if !strings.Contains(joined, want) {
			t.Errorf("uncommitted files %v omit %s", files, want)
		}
	}
}

// A courtesy that can break a turn is a defect: everything about this fails
// quietly.
func TestUncommittedFilesSaysNothingOutsideARepository(t *testing.T) {
	t.Parallel()
	if files := uncommittedFiles(t.TempDir())(context.Background()); files != nil {
		t.Errorf("a directory that is not a repository reported %v", files)
	}
}

// Each is named as it is. Only what would start a new line in the note is spelled out:
// the note is one file a line, and a file's name is not kolk's own text.
func TestUncommittedFilesAreNamedAsTheyAre(t *testing.T) {
	t.Parallel()
	dir := complainingRepo(t)
	gitIn(t, dir, "mv kept.txt 'renamed é.txt'")
	want := []string{"renamed é.txt"}
	for name, shown := range map[string]string{
		"a -> b.txt": "a -> b.txt", "clé.txt": "clé.txt", "new\nline.txt": `new\nline.txt`, "with space.txt": "with space.txt", "z": "z",
	} {
		if err := os.WriteFile(filepath.Join(dir, name), nil, 0o600); err != nil {
			t.Fatal(err)
		}
		want = append(want, shown)
	}
	files := uncommittedFiles(dir)(context.Background())
	slices.Sort(files)
	slices.Sort(want)
	if !slices.Equal(files, want) {
		t.Errorf("the changed files are %q, want %q", files, want)
	}
}
