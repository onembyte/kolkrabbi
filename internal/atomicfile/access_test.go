package atomicfile

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"
)

func TestWhatMayBeChanged(t *testing.T) {
	t.Parallel()
	if runtime.GOOS == "windows" || os.Getuid() == 0 {
		t.Skip("folders that cannot be written")
	}
	dir := t.TempDir()
	at := func(name string) string { return filepath.Join(dir, name) }
	for name, mode := range map[string]os.FileMode{"open": 0o700, "read only": 0o500, "not listed": 0o300, "closed": 0} {
		if err := os.Mkdir(at(name), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.Chmod(at(name), mode); err != nil {
			t.Fatal(err)
		}
		if may := MayWriteIn(at(name)); may != (name == "open") {
			t.Errorf("%s: it may be written to: %v", name, may)
		}
	}
	if MayWriteIn(at("nothing")) {
		t.Error("a folder that is not there may be written to")
	}
	// A file that is read only can be replaced: that is up to its folder.
	if err := os.WriteFile(at("file"), nil, 0o400); err != nil {
		t.Fatal(err)
	}
	if IsLocked(at("file")) || IsLocked(at("nothing")) || IsLocked(at("closed")) {
		t.Error("something is locked that is not")
	}
	if runtime.GOOS != "darwin" {
		return // only macOS lets the owner of a file lock it
	}
	if out, err := exec.Command("chflags", "uchg", at("file")).CombinedOutput(); err != nil {
		t.Fatalf("%v: %s", err, out)
	}
	if !IsLocked(at("file")) {
		t.Error("a locked file is not")
	}
	if out, err := exec.Command("chflags", "nouchg", at("file")).CombinedOutput(); err != nil {
		t.Fatalf("%v: %s", err, out)
	}
}
