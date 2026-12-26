//go:build !windows

package checkpoint

import (
	"context"
	"io/fs"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// sh runs a script in the project, as the person or a turn would.
func sh(t *testing.T, project, script string) {
	t.Helper()
	cmd := exec.Command("sh", "-e", "-c", script)
	cmd.Dir = project
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("%s: %v: %s", script, err, out)
	}
}

// onlyInGit are texts that the person's repository has and that no commit of theirs has, or
// none that will stay.
var onlyInGit = map[string]string{
	"staged":              "echo mine > kept.txt; git add kept.txt",
	"staged and packed":   "echo mine > kept.txt; git add kept.txt; git gc -q",
	"staged, new":         "mkdir -p a/b; echo mine > a/b/own.txt; echo two > 'a/é \"b\".txt'; git add a",
	"a program":           "echo mine > kept.txt; chmod +x kept.txt; git add kept.txt",
	"a link":              "ln -s kept.txt link; git add link",
	"stashed, all of it":  "git add .gitignore; git commit -qm rules; echo mine > kept.txt; git stash -q; git stash apply -q",
	"beside a repository": "git init -q in; git -C in -c user.name=T -c user.email=t@example.invalid commit -q --allow-empty -m in; echo mine > kept.txt; git add kept.txt",
	"stashed":             "echo mine > kept.txt; git stash -q; git stash apply -q",
	"from a branch":       "git checkout -q -b other; mkdir a; echo mine > a/own.txt; git add a; git commit -qm two; git checkout -q main; git checkout -q other -- a; git reset -q; git branch -q -D other; git reflog expire --expire-unreachable=now --all",
	"many of them":        "mkdir many; for i in $(seq 300); do echo mine $i > many/$i.txt; done; git add many",
	"in a new repository": "rm -rf .git; git init -q -b main; git config user.name T; git config user.email t@example.invalid; echo mine > own.txt; git add .",
	"nothing":             "true",
}

// Git removes what nothing in the repository leads to any more, some weeks later or at once.
// What a snapshot has can be among that, and an undo needs it all the same.
func TestWhatGitRemovesIsStillPutBack(t *testing.T) {
	t.Parallel()
	const turn = "find . -name .git -prune -o -type f ! -name .gitignore ! -name .env -exec sh -c 'echo by a turn > \"$1\"; chmod -x \"$1\"' - {} ';'; rm -f link; echo made > made.txt; git add -A; git stash drop -q 2>/dev/null || true"
	const clean = "; git gc -q --prune=now"
	for state, before := range onlyInGit {
		for when, does := range map[string][2]string{"in the turn": {turn + clean, "true"}, "after it": {turn, "true" + clean}} {
			for _, command := range everyRewind {
				t.Run(state+", "+when+", "+command, func(t *testing.T) {
					t.Parallel()
					gitOr(t, "git is required for the shadow store")
					store, project := freshProject(t)
					sh(t, project, before)
					was := tree(t, project)
					store.BeginTurn(context.Background())
					sh(t, project, does[0])
					store.EndTurn(context.Background())
					sh(t, project, does[1])
					take := store.UndoLastTurn
					if strings.HasPrefix(command, "rewind") {
						take = store.RewindLastTurn
					}
					if _, _, kept, err := take(context.Background(), strings.HasSuffix(command, " all")); err != nil || len(kept) > 0 {
						t.Fatalf("%v, %v", kept, err)
					}
					sameTree(t, project, was)
					if store.Strategy() != StrategyShadow {
						t.Errorf("the snapshots stopped: %s", store.Notice())
					}
				})
			}
		}
	}
}

func sameTree(t *testing.T, project string, was map[string]string) {
	t.Helper()
	now := tree(t, project)
	for name, text := range was {
		if now[name] != text {
			t.Errorf("%s = %q, want %q", name, now[name], text)
		}
	}
	for name := range now {
		if _, had := was[name]; !had {
			t.Errorf("%s is there", name)
		}
	}
}

// ownCopies counts what the store keeps of the project's objects.
func ownCopies(t *testing.T, store *Store) int {
	t.Helper()
	n := 0
	err := filepath.WalkDir(filepath.Join(store.shadow.dir, "kept"), func(_ string, entry fs.DirEntry, err error) error {
		if err == nil && !entry.IsDir() {
			n++
		}
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return n
}

// The store is small because it borrows. Only what the last commit does not have is copied,
// and that once.
func TestAStoreCopiesOnlyWhatGitMayRemove(t *testing.T) {
	t.Parallel()
	gitOr(t, "git is required for the shadow store")
	store, project := freshProject(t)
	sh(t, project, "mkdir -p a/b c; echo one > a/b/one.txt; echo two > c/two.txt; git add .; git commit -qm two")
	turn := func(script string) {
		t.Helper()
		store.BeginTurn(context.Background())
		sh(t, project, script)
		store.EndTurn(context.Background())
	}
	turn("true")
	if n := ownCopies(t, store); n != 0 {
		t.Errorf("of a project that is as in its last commit it has %d", n)
	}
	turn("echo new > a/new.txt; echo three > c/two.txt") // the store has written those itself
	if n := ownCopies(t, store); n != 0 {
		t.Errorf("of files that are not staged it has %d", n)
	}
	sh(t, project, "echo staged > a/b/one.txt; git add a/b/one.txt")
	turn("true")
	n := ownCopies(t, store)
	if n == 0 || n > 4 { // the text, and at most the folders on the way to it
		t.Errorf("of one file that is staged it has %d", n)
	}
	turn("true")
	turn("echo four > c/two.txt")
	if again := ownCopies(t, store); again != n {
		t.Errorf("it had %d, and has %d", n, again)
	}
}

// forgets takes a text out of the store and out of the repository, and what the store keeps
// of it: a store of an earlier version keeps nothing.
func forgets(t *testing.T, store *Store, project string, texts ...string) {
	t.Helper()
	for _, text := range texts {
		cmd := exec.Command("git", "hash-object", "--stdin")
		cmd.Stdin = strings.NewReader(text)
		out, err := cmd.Output()
		if err != nil {
			t.Fatal(err)
		}
		blob := strings.TrimSpace(string(out))
		sh(t, project, "rm -f .git/objects/"+blob[:2]+"/"+blob[2:]+" '"+store.shadow.dir+"'/*/"+blob[:2]+"/"+blob[2:])
	}
}

// A file whose text is gone stays as it is, and the others are put back.
func TestAnUndoLeavesAFileThatItCannotPutBack(t *testing.T) {
	t.Parallel()
	const in = "git init -q in; git -C in config user.name T; git -C in config user.email t@example.invalid; git -C in commit -q --allow-empty -m one"
	for name, c := range map[string]struct {
		turn, person string
		gone         []string
		want         map[string]string // after undo and rewind
		all          map[string]string // after those of all, when that is something else
		left         []string
	}{
		"changed":          {"echo by > own.txt; echo by > other.txt; echo by > made.txt", "true", []string{"own\n"}, map[string]string{"own.txt": "by\n", "other.txt": "other\n", "made.txt": ""}, nil, []string{"own.txt"}},
		"in a repository":  {"git -C in commit -q --allow-empty -m two; echo by > other.txt", "true", nil, map[string]string{"other.txt": "other\n"}, nil, nil},
		"deleted":          {"rm own.txt; rm other.txt", "true", []string{"own\n"}, map[string]string{"own.txt": "", "other.txt": "other\n"}, nil, []string{"own.txt"}},
		"both":             {"echo by > own.txt; rm other.txt", "true", []string{"own\n", "other\n"}, map[string]string{"own.txt": "by\n", "other.txt": ""}, nil, []string{"other.txt", "own.txt"}},
		"moved":            {"mv own.txt moved.txt; echo by > other.txt", "true", []string{"own\n"}, map[string]string{"own.txt": "own\n", "moved.txt": "", "other.txt": "other\n"}, nil, nil},
		"a folder there":   {"rm own.txt; mkdir own.txt; echo by > own.txt/by.txt; echo by > other.txt", "true", []string{"own\n"}, map[string]string{"own.txt/by.txt": "", "other.txt": "other\n"}, nil, []string{"own.txt"}},
		"nobody's change":  {"echo by > other.txt", "true", []string{"own\n"}, map[string]string{"own.txt": "own\n", "other.txt": "other\n"}, nil, nil},
		"changed by both":  {"sed 's/^2$/by/' long.txt > t; mv t long.txt; echo by > other.txt", "echo mine >> long.txt", []string{"1\n2\n3\n4\n5\n"}, map[string]string{"long.txt": "1\nby\n3\n4\n5\nmine\n", "other.txt": "other\n"}, nil, []string{"long.txt"}},
		"later, by them":   {"echo by > other.txt", "echo mine > own.txt", []string{"own\n"}, map[string]string{"own.txt": "mine\n", "other.txt": "other\n"}, nil, nil},
		"there again":      {"rm own.txt; echo by > other.txt", "echo own > own.txt", []string{"own\n"}, map[string]string{"own.txt": "own\n", "other.txt": "other\n"}, nil, nil},
		"there, different": {"rm own.txt; echo by > other.txt", "echo mine > own.txt", []string{"own\n"}, map[string]string{"own.txt": "mine\n", "other.txt": "other\n"}, nil, []string{"own.txt"}},
	} {
		for _, command := range everyRewind {
			t.Run(name+", "+command, func(t *testing.T) {
				t.Parallel()
				gitOr(t, "git is required for the shadow store")
				store, project := freshProject(t)
				// Git looks again into a file that is as new as its index, and finds the text there.
				sh(t, project, "echo own > own.txt; echo other > other.txt; seq 5 > long.txt; touch -t 202001010000 *.txt; "+in)
				store.BeginTurn(context.Background())
				sh(t, project, "echo first > first.txt")
				store.EndTurn(context.Background())
				store.BeginTurn(context.Background())
				sh(t, project, c.turn)
				store.EndTurn(context.Background())
				sh(t, project, c.person)
				forgets(t, store, project, c.gone...)

				take, all := store.UndoLastTurn, strings.HasSuffix(command, " all")
				if strings.HasPrefix(command, "rewind") {
					take = store.RewindLastTurn
				}
				restored, _, kept, err := take(context.Background(), all)
				if err != nil {
					t.Fatal(err)
				}
				left := c.left
				if all && name == "later, by them" {
					left = []string{"own.txt"}
				}
				var names []string
				for name, why := range kept {
					if why == Removed {
						names = append(names, name)
					}
					if slices.Contains(restored, name) {
						t.Errorf("%s is put back and kept", name)
					}
				}
				slices.Sort(names)
				if !slices.Equal(names, left) {
					t.Errorf("it leaves %v, and not %q", kept, left)
				}
				holds(t, project, c.want)
				holds(t, project, map[string]string{"first.txt": "first\n"})
				if len(left) > 0 && store.Unfinished() && name != "there, different" {
					t.Errorf("it says that an undo of all can do more")
				}
				if store.BeginTurn(context.Background()); store.Strategy() != StrategyShadow {
					t.Errorf("the snapshots stopped: %s", store.Notice())
				}
			})
		}
	}
}
