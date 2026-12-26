//go:build !windows

package checkpoint

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/onembyte/kolkrabbi/internal/exectest"
	"github.com/onembyte/kolkrabbi/internal/shell"
)

// A session waits for its store before the first turn, and a git takes some milliseconds to
// start, on a Mac eight. The store is made with one, and two read the person's ignore rules.
func TestAStoreIsMadeWithFewCommands(t *testing.T) {
	git, err := exec.LookPath("git")
	if err != nil {
		t.Skip("git is required")
	}
	project, folder, store := newProject(t), t.TempDir(), t.TempDir()
	asked := filepath.Join(folder, "asked")
	exectest.Write(t, filepath.Join(folder, "git"), "#!/bin/sh\necho \"$*\" >> '"+asked+"'\nexec '"+git+"' \"$@\"\n")
	t.Setenv("PATH", folder+string(os.PathListSeparator)+os.Getenv("PATH"))
	for _, when := range []struct {
		what string
		most int
	}{{"a new store", 3}, {"one that is there", 1}} {
		if _, err := OpenShadow(t.Context(), store, project); err != nil {
			t.Fatal(err)
		}
		said, _ := os.ReadFile(asked)
		if n := strings.Count(string(said), "\n"); n > when.most {
			t.Errorf("%s starts git %d times, not %d:\n%s", when.what, n, when.most, said)
		}
		_ = os.Remove(asked)
	}
}

// The settings are written by kolk, and git has to read them as they are meant. They come
// behind those that are there, and only once.
func TestAStoreHasItsSettings(t *testing.T) {
	t.Parallel()
	gitOr(t, "git is required")
	project, store := newProject(t), t.TempDir()
	// One of an earlier version, which git has written, with one that is different now.
	earlier := t.TempDir()
	gitOut(t, earlier, "init", "--quiet", "--bare", ".")
	gitOut(t, earlier, "config", "core.compression", "9")
	for _, at := range []struct {
		dir  string
		more [][2]string
	}{{store, [][2]string{{"core.excludesFile", "/dev/null"}}}, {earlier, nil}} {
		var size int64
		for range 3 {
			if _, err := OpenShadow(t.Context(), at.dir, project); err != nil {
				t.Fatal(err)
			}
			info, err := os.Stat(filepath.Join(at.dir, "config"))
			if err != nil {
				t.Fatal(err)
			}
			if size != 0 && info.Size() != size {
				t.Errorf("the settings went from %d bytes to %d", size, info.Size())
			}
			size = info.Size()
		}
		for _, want := range append(append(at.more, [][2]string{
			{"core.autocrlf", "false"}, {"core.longpaths", "true"}, {"core.symlinks", "true"}, {"core.fsmonitor", "false"},
			{"core.compression", "0"}, {"feature.manyFiles", "true"}, {"core.bare", "true"},
		}...), shell.OwnGitSettings...) {
			if got := strings.TrimSpace(gitOut(t, at.dir, "--git-dir=.", "config", want[0])); got != want[1] {
				t.Errorf("%s is %q, not %q", want[0], got, want[1])
			}
		}
	}
	if out, err := exec.Command("git", "--git-dir="+earlier, "config", "--file", filepath.Join(earlier, "config"), "core.excludesFile").Output(); err == nil {
		t.Errorf("a store of an earlier version ignores by %q", out)
	}
}
