package checkpoint

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Git can have something to say with every answer: about a setting that has gone out of
// use, or about a repository it borrows from that is gone. That is not part of the answer.
func TestTheSnapshotsWorkWithAGitThatComplains(t *testing.T) {
	t.Parallel()
	for name, complain := range map[string]func(t *testing.T, s session){
		"about a setting": func(t *testing.T, s session) {
			does(t, s.store.shadow.dir, "GIT_DIR=. git config core.fsyncObjectFiles true")
		},
		"about a folder of objects that is gone": func(t *testing.T, s session) {
			alternates := filepath.Join(s.store.shadow.dir, "objects", "info", "alternates")
			text, err := os.ReadFile(alternates)
			if err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(alternates, append(text, "/gone/away/objects\n"...), 0o600); err != nil {
				t.Fatal(err)
			}
		},
	} {
		for _, command := range everyRewind {
			t.Run(name+", "+command, func(t *testing.T) {
				t.Parallel()
				eachInside(t, func(t *testing.T, s session, inside string) {
					complain(t, s)
					does(t, s.project, inside)
					s.turn("kept.txt")
					if s.store.Notice() != "" {
						t.Fatalf("no snapshots: %s", s.store.Notice())
					}
					if n := repositoriesHeld(t, s.store); n != strings.Count(inside, "git init") {
						t.Errorf("the snapshot has %d repositories", n)
					}
					s.takes(command, []string{"kept.txt"}, nil)
					holds(t, s.project, map[string]string{"kept.txt": "one\n"})
				})
			})
		}
	}
}

// A store that names a folder which is not there makes every git command complain.
func TestTheSnapshotsBorrowOnlyFromAFolderThatIsThere(t *testing.T) {
	t.Parallel()
	gitOr(t, "git is required for the shadow store")
	beside := t.TempDir()
	if err := os.Rename(newProject(t), filepath.Join(beside, "main")); err != nil {
		t.Fatal(err)
	}
	does(t, beside, "git -C main worktree add --quiet ../it && mv main gone")
	dir := t.TempDir()
	for _, step := range []struct {
		does string
		want string
	}{
		{"true", ""},
		{"mv gone main", filepath.Join(beside, "main", ".git", "objects")},
		{"mv main gone", ""},
	} {
		does(t, beside, step.does)
		store, err := OpenShadow(t.Context(), dir, filepath.Join(beside, "it"))
		if err != nil {
			t.Fatal(err)
		}
		text, err := os.ReadFile(filepath.Join(store.dir, "objects", "info", "alternates"))
		if err != nil {
			t.Fatal(err)
		}
		got := strings.TrimSpace(strings.TrimPrefix(string(text), "../kept\n"))
		if real, err := filepath.EvalSymlinks(got); err == nil && got != "" {
			got = real
		}
		want := step.want
		if real, err := filepath.EvalSymlinks(want); err == nil && want != "" {
			want = real
		}
		if got != want {
			t.Errorf("after %q the store borrows from %q, want %q", step.does, got, want)
		}
	}
}
