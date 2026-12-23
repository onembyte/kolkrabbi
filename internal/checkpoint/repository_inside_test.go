package checkpoint

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
)

const committing = "git add -A && git -c user.name=t -c user.email=t@example.invalid commit --quiet -m x"

// The repositories a project can have inside it, as commands that make one. Git adds
// one as the commit it is on, and adds nothing at all when there is one without.
var insides = map[string]string{
	"empty":              "mkdir nested && git init --quiet nested",
	"with files":         "mkdir nested && git init --quiet nested && echo f > nested/f.txt",
	"with a commit":      "mkdir nested && git init --quiet nested && echo f > nested/f.txt && cd nested && " + committing,
	"with more than one": "mkdir nested && git init --quiet nested && echo f > nested/f.txt && cd nested && " + committing + " && echo g > g.txt",
	"further down":       "mkdir -p made/deep/nested && git init --quiet made/deep/nested && echo f > made/deep/nested/f.txt",
	"one of each":        "mkdir nested 'the other' && git init --quiet nested && echo f > nested/f.txt && git init --quiet 'the other' && cd 'the other' && echo g > g.txt && " + committing,
	"two":                "mkdir nested 'the other' && git init --quiet nested && git init --quiet 'the other'",
}

func does(t *testing.T, dir, command string) {
	t.Helper()
	cmd := exec.Command("sh", "-c", command)
	cmd.Dir = dir
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("%s: %v: %s", command, err, out)
	}
}

// everything is every file under dir but those of the project's own .git.
func everything(t *testing.T, dir string) []string {
	t.Helper()
	var names []string
	err := filepath.WalkDir(dir, func(path string, _ os.DirEntry, err error) error {
		if path == filepath.Join(dir, ".git") {
			return filepath.SkipDir
		}
		names = append(names, path)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return names
}

// repositoriesHeld is how many repositories the newest snapshot has.
func repositoriesHeld(t *testing.T, store *Store) int {
	t.Helper()
	files, err := store.shadow.fields(context.Background(), "git ls-tree -r -z HEAD", nil)
	if err != nil {
		t.Fatal(err)
	}
	n := 0
	for _, f := range files {
		if strings.HasPrefix(f, "160000 ") {
			n++
		}
	}
	return n
}

func eachInside(t *testing.T, run func(t *testing.T, s session, inside string)) {
	t.Helper()
	for name, inside := range insides {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			gitOr(t, "git is required for the shadow store")
			store, project := freshProject(t)
			run(t, session{t, store, project}, inside)
			if store.Notice() != "" || store.Strategy() != StrategyShadow {
				t.Errorf("the snapshots stopped: %s", store.Notice())
			}
		})
	}
}

func TestARepositoryInsideDoesNotStopTheSnapshots(t *testing.T) {
	t.Parallel()
	for _, command := range everyRewind {
		t.Run(command, func(t *testing.T) {
			t.Parallel()
			eachInside(t, func(t *testing.T, s session, inside string) {
				does(t, s.project, inside)
				before := everything(t, s.project)
				for range 2 {
					s.store.BeginTurn(context.Background())
					put(t, s.project, "kept.txt", "by a command\n")
					put(t, s.project, "made.txt", "by a command\n")
					s.store.EndTurn(context.Background())
					if n := repositoriesHeld(t, s.store); n != strings.Count(inside, "git init") {
						t.Errorf("the snapshot has %d repositories", n)
					}
					s.takes(command, []string{"kept.txt", "made.txt"}, nil)
				}
				if after := everything(t, s.project); !slices.Equal(before, after) {
					t.Errorf("there was %q\nand is %q", before, after)
				}
			})
		})
	}
}

func TestARepositoryMadeInATurnIsLeftAndNamed(t *testing.T) {
	t.Parallel()
	for _, command := range everyRewind {
		t.Run(command, func(t *testing.T) {
			t.Parallel()
			eachInside(t, func(t *testing.T, s session, inside string) {
				names := []string{"nested"}
				if strings.Contains(inside, "deep") {
					names = []string{"made/deep/nested"}
				} else if strings.Contains(inside, "other") {
					names = []string{"nested", "the other"}
				}
				s.store.BeginTurn(context.Background())
				put(t, s.project, "kept.txt", "by a command\n")
				does(t, s.project, inside)
				s.store.EndTurn(context.Background())
				before := everything(t, s.project)
				s.takes(command, []string{"kept.txt"}, names)
				if after := everything(t, s.project); !slices.Equal(before, after) {
					t.Errorf("there was %q\nand is %q", before, after)
				}
				holds(t, s.project, map[string]string{"kept.txt": "one\n"})
				if all := strings.HasSuffix(command, " all"); all == (s.store.left != nil) {
					t.Errorf("there is something to finish: %v", !all)
				}
				s.turn("kept.txt")
				s.takes(command, []string{"kept.txt"}, nil)
			})
		})
	}
}

// Files that are not committed are no change of the repository they are in.
func TestARepositoryInsideIsNotInQuestion(t *testing.T) {
	t.Parallel()
	eachInside(t, func(t *testing.T, s session, inside string) {
		does(t, s.project, inside)
		s.store.BeginTurn(context.Background())
		put(t, s.project, "kept.txt", "by a command\n")
		s = s.again()
		var unknown *UnknownEnd
		if _, _, _, err := s.store.UndoLastTurn(context.Background(), false); !errors.As(err, &unknown) || !slices.Equal(unknown.Files, []string{"kept.txt"}) {
			t.Errorf("err %v, want a refusal for kept.txt alone", err)
		}
	})
}

func TestTheFirstCommitOfARepositoryInsideIsAChange(t *testing.T) {
	t.Parallel()
	for _, command := range everyRewind {
		t.Run(command, func(t *testing.T) {
			t.Parallel()
			gitOr(t, "git is required for the shadow store")
			store, project := freshProject(t)
			does(t, project, insides["with files"])
			store.BeginTurn(context.Background())
			does(t, filepath.Join(project, "nested"), committing)
			store.EndTurn(context.Background())
			session{t, store, project}.takes(command, nil, []string{"nested"})
			if !exists(project, "nested/f.txt") {
				t.Error("nested/f.txt is gone")
			}
		})
	}
}

// Everything in one that was deleted is gone, and an undo has no copy of it.
func TestARepositoryInsideThatWasDeletedIsNotSaidToBeBack(t *testing.T) {
	t.Parallel()
	for _, command := range everyRewind {
		t.Run(command, func(t *testing.T) {
			t.Parallel()
			eachInside(t, func(t *testing.T, s session, inside string) {
				if strings.Contains(inside, "other") || strings.Contains(inside, "deep") {
					return
				}
				does(t, s.project, inside)
				s.store.BeginTurn(context.Background())
				put(t, s.project, "kept.txt", "by a command\n")
				if err := os.RemoveAll(filepath.Join(s.project, "nested")); err != nil {
					t.Fatal(err)
				}
				s.store.EndTurn(context.Background())
				s.takes(command, []string{"kept.txt"}, []string{"nested"})
			})
		})
	}
}

// A file that git cannot read is in no snapshot, and putting everything back removes
// what is in none. So the snapshots stop there, and it is said.
func TestAFileThatCannotBeReadStopsTheSnapshots(t *testing.T) {
	t.Parallel()
	if runtime.GOOS == "windows" || os.Getuid() == 0 {
		t.Skip("files that cannot be read")
	}
	gitOr(t, "git is required for the shadow store")
	store, project := freshProject(t)
	does(t, project, insides["empty"])
	put(t, project, "secret", "s\n")
	if err := os.Chmod(filepath.Join(project, "secret"), 0); err != nil {
		t.Fatal(err)
	}
	store.BeginTurn(context.Background())
	if store.Strategy() != StrategyCopy || !strings.Contains(store.Notice(), "secret") {
		t.Errorf("%s: %q", store.Strategy(), store.Notice())
	}
}
