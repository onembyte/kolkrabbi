package checkpoint

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

var everyRewind = []string{"undo", "undo all", "rewind", "rewind all"}

// A file that is as it was before the turn already, whoever saw to that, is not
// said to be put back.
func TestWhatIsBackAlreadyIsNotSaidToBePutBack(t *testing.T) {
	t.Parallel()
	for _, command := range everyRewind {
		t.Run(command, func(t *testing.T) {
			t.Parallel()
			eachWay(t, func(t *testing.T, s session) {
				put(t, s.project, "other.txt", "one\n")
				s.turn("kept.txt", ".env", "other.txt", "made.txt", "made.env")
				put(t, s.project, "kept.txt", "one\n")
				put(t, s.project, ".env", "KEY=original\n")
				remove(t, s.project, "made.txt")
				s.takes(command, []string{"made.env", "other.txt"}, nil)
				holds(t, s.project, map[string]string{"kept.txt": "one\n", ".env": "KEY=original\n",
					"other.txt": "one\n", "made.txt": "", "made.env": ""})
			})
		})
	}
}

func TestATurnWhoseFilesAreAllBackPutsNoneBack(t *testing.T) {
	t.Parallel()
	for _, command := range everyRewind {
		t.Run(command, func(t *testing.T) {
			t.Parallel()
			eachWay(t, func(t *testing.T, s session) {
				s.turn("made.txt")
				s.turn("kept.txt", ".env")
				put(t, s.project, "kept.txt", "one\n")
				put(t, s.project, ".env", "KEY=original\n")
				s.takes(command, nil, nil)
				s.takes(command, []string{"made.txt"}, nil)
			})
		})
	}
}

// What a file holds is not all there is to put back.
func TestAFileWithOnlyItsPermissionsChangedIsPutBack(t *testing.T) {
	t.Parallel()
	if runtime.GOOS == "windows" {
		t.Skip("no such permissions")
	}
	for _, command := range everyRewind {
		t.Run(command, func(t *testing.T) {
			t.Parallel()
			eachWay(t, func(t *testing.T, s session) {
				env := filepath.Join(s.project, ".env")
				if err := os.Chmod(env, 0o600); err != nil {
					t.Fatal(err)
				}
				s.turn(".env")
				put(t, s.project, ".env", "KEY=original\n")
				if err := os.Chmod(env, 0o644); err != nil {
					t.Fatal(err)
				}
				s.takes(command, []string{".env"}, nil)
				if info, err := os.Stat(env); err != nil || info.Mode().Perm() != 0o600 {
					t.Errorf(".env is %v, %v", info.Mode(), err)
				}
			})
		})
	}
}

// Nothing is written to a file that is back already, so what is wrong with writing
// there does not stop the undo of the others.
func TestALinkToTheSameTextDoesNotStopTheUndo(t *testing.T) {
	t.Parallel()
	gitOr(t, "git is required for the shadow store")
	store, project := freshProject(t)
	s := session{t, store, project}
	s.turn(".env", "kept.txt")
	elsewhere := t.TempDir()
	put(t, elsewhere, "env", "KEY=original\n")
	remove(t, project, ".env")
	link(t, filepath.Join(elsewhere, "env"), project, ".env")
	s.takes("undo", []string{"kept.txt"}, nil)
	if to, err := os.Readlink(filepath.Join(project, ".env")); err != nil || to != filepath.Join(elsewhere, "env") {
		t.Errorf("the person's link is %q, %v", to, err)
	}
}

// A session from before permissions were noted has none to compare.
func TestACopyWithoutPermissionsIsComparedByItsText(t *testing.T) {
	t.Parallel()
	eachWay(t, func(t *testing.T, s session) {
		s.turn(".env", "made.env")
		for i := range s.store.entries {
			s.store.entries[i].Mode = 0
		}
		put(t, s.project, ".env", "KEY=original\n")
		s.takes("undo", []string{"made.env"}, nil)
	})
}
