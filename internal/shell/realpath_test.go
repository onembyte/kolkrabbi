package shell

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

// A file has one name before it is made, while it exists and after it is gone,
// also when a directory above it is a link.
func TestRealPathNamesWhatIsNotThere(t *testing.T) {
	t.Parallel()
	if runtime.GOOS == "windows" {
		t.Skip("symlink semantics")
	}
	real, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(t.TempDir(), "link")
	if err := os.Symlink(real, link); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(real, "nowhere"), filepath.Join(real, "dangling")); err != nil {
		t.Fatal(err)
	}
	for path, want := range map[string]string{
		link:                                  real,
		filepath.Join(link, "a.txt"):          filepath.Join(real, "a.txt"),
		filepath.Join(link, "a", "b", "c.md"): filepath.Join(real, "a", "b", "c.md"),
		filepath.Join(link, "x", "..", "a"):   filepath.Join(real, "a"),
		filepath.Join(link, "dangling"):       filepath.Join(real, "dangling"),
		string(filepath.Separator):            string(filepath.Separator),
	} {
		if got := RealPath(path); got != want {
			t.Errorf("RealPath(%q) = %q, want %q", path, got, want)
		}
	}
	file := filepath.Join(link, "made.txt")
	before := RealPath(file)
	if err := os.WriteFile(file, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	while := RealPath(file)
	if err := os.Remove(file); err != nil {
		t.Fatal(err)
	}
	if after := RealPath(file); before != while || after != while {
		t.Errorf("before %q, while %q, after %q", before, while, after)
	}
}
