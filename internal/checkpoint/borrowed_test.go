//go:build !windows

package checkpoint

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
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
		for _, at := range copiesOf(t, store, project, text) {
			if err := os.Remove(at); err != nil {
				t.Fatal(err)
			}
		}
	}
}

// damages has them there still, and cuts them off.
func damages(t *testing.T, store *Store, project string, texts ...string) {
	t.Helper()
	for _, text := range texts {
		at := copiesOf(t, store, project, text)
		if len(at) == 0 {
			t.Fatalf("nothing has %q", text)
		}
		for _, at := range at {
			cutsOff(t, at)
		}
	}
}

// copiesOf is where a text is in all of them.
func copiesOf(t *testing.T, store *Store, project, text string) (at []string) {
	t.Helper()
	cmd := exec.Command("git", "hash-object", "--stdin")
	cmd.Stdin = strings.NewReader(text)
	out, err := cmd.Output()
	if err != nil {
		t.Fatal(err)
	}
	blob := strings.TrimSpace(string(out))
	for _, objects := range []string{filepath.Join(project, ".git", "objects"), filepath.Join(store.shadow.dir, "objects"), filepath.Join(store.shadow.dir, keptFolder)} {
		if name := filepath.Join(objects, blob[:2], blob[2:]); isThere(name) {
			at = append(at, name)
		}
	}
	return at
}

// A text that is there can be damaged all the same. Git says so when it reads it to the end,
// which it does when it has removed the file already.
func TestATextIsReadBeforeItIsNeeded(t *testing.T) {
	t.Parallel()
	gitOr(t, "git is required for the shadow store")
	long := strings.Repeat("a line of a file that is longer than a pipe takes in one go\n", 9000)
	like := strings.Repeat("0123456789012345678901234567890123456789 missing\n0123456789012345678901234567890123456789 blob 7\n", 3)
	texts := []string{"zero\n", "", long, like, "two\n", long + "again\n", "no line end"}
	for name, damage := range map[string]func(whole []byte) []byte{
		"none":              func(whole []byte) []byte { return whole },
		"the end is gone":   func(whole []byte) []byte { return whole[:len(whole)-3] },
		"half of it is":     func(whole []byte) []byte { return whole[:len(whole)/2] },
		"all of it is":      func([]byte) []byte { return nil },
		"all but its start": func(whole []byte) []byte { return whole[:4] },
		"another letter": func(whole []byte) []byte {
			whole = slices.Clone(whole)
			whole[len(whole)-5] ^= 1
			return whole
		},
	} {
		for _, which := range [][]int{{0}, {2}, {6}, {1, 3}, {2, 5}, {0, 1, 2, 3, 4, 5, 6}} {
			t.Run(fmt.Sprintf("%s, %v", name, which), func(t *testing.T) {
				t.Parallel()
				store, project := freshProject(t)
				for i, text := range texts {
					put(t, project, fmt.Sprintf("%d.txt", i), text)
				}
				store.BeginTurn(context.Background())
				index, err := store.shadow.inIndex(context.Background())
				if err != nil {
					t.Fatal(err)
				}
				var files []heldFile
				want := map[string]bool{}
				for i, text := range texts {
					files = append(files, index[fmt.Sprintf("%d.txt", i)])
					if !slices.Contains(which, i) {
						continue
					}
					at := copiesOf(t, store, project, text)
					if len(at) != 1 {
						t.Fatalf("%d.txt is at %q", i, at)
					}
					whole, err := os.ReadFile(at[0])
					if err != nil {
						t.Fatal(err)
					}
					if err := errors.Join(os.Chmod(at[0], 0o600), os.WriteFile(at[0], damage(whole), 0o600)); err != nil {
						t.Fatal(err)
					}
					if name != "none" {
						want[files[i].blob] = true
					}
				}
				files = append(files, files[0], heldFile{name: "made.txt"}, heldFile{name: "in", mode: "160000", blob: strings.Repeat("1", 40)})
				got, err := store.shadow.unreadable(context.Background(), files...)
				if err != nil || !maps.Equal(got, want) {
					t.Errorf("%v, %v; want %v", got, err, want)
				}
			})
		}
	}
	// Some can be gone and others damaged.
	mixed, folder := freshProject(t)
	for i := range 24 {
		put(t, folder, fmt.Sprintf("%d.txt", i), fmt.Sprintf("text %d\n", i))
	}
	mixed.BeginTurn(context.Background())
	held, err := mixed.shadow.inIndex(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	var all []heldFile
	want := map[string]bool{}
	for i := range 24 {
		f, text := held[fmt.Sprintf("%d.txt", i)], fmt.Sprintf("text %d\n", i)
		switch all = append(all, f); i % 3 {
		case 0:
			forgets(t, mixed, folder, text)
			want[f.blob] = true
		case 1:
			damages(t, mixed, folder, text)
			want[f.blob] = true
		}
	}
	if got, err := mixed.shadow.unreadable(context.Background(), all...); err != nil || !maps.Equal(got, want) {
		t.Errorf("%v, %v; want %v", got, err, want)
	}

	// What git says can come in parts of any size.
	said := "aa blob 7\ntwo\nbb\n\nbb missing\ncc blob 0\n\ndd blob 3\nend\nee blob 9\ncut"
	for size := 1; size <= len(said); size++ {
		read := textsRead{lost: map[string]bool{}}
		for part := range slices.Chunk([]byte(said), size) {
			if n, err := read.Write(part); n != len(part) || err != nil {
				t.Fatalf("in parts of %d: %d, %v", size, n, err)
			}
		}
		if read.whole != 4 || read.left != 7 || !maps.Equal(read.lost, map[string]bool{"bb": true}) {
			t.Errorf("in parts of %d: %+v", size, read)
		}
	}
	if _, err := (&textsRead{}).Write([]byte("aa tree of some kind\n")); err == nil {
		t.Error("it takes anything for an answer")
	}

	// When git cannot be asked, that is no word about a text.
	store, project := freshProject(t)
	put(t, project, "a.txt", long)
	store.BeginTurn(context.Background())
	index, err := store.shadow.inIndex(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	over, cancel := context.WithCancel(context.Background())
	cancel()
	if got, err := store.shadow.unreadable(over, index["a.txt"]); err == nil {
		t.Errorf("nobody has looked, and it says %v", got)
	}
}

// damagedStays is what is different when the text is there and damaged. Git does not write
// one that it has, so what a command made of the file is all there is of it.
var damagedStays = map[string]map[string]string{
	"moved":                   {"own.txt": "", "moved.txt": "own\n", "other.txt": "other\n"},
	"moved over one":          {"own.txt": "", "other.txt": "own\n"},
	"moved into its own name": {"own.txt/own.txt": "own\n", "other.txt": "other\n"},
	"there again":             {"own.txt": "own\n", "other.txt": "other\n"},
}

// A file whose text is gone, or damaged, stays as it is, and the others are put back.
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
		"changed":                 {"echo by > own.txt; echo by > other.txt; echo by > made.txt", "true", []string{"own\n"}, map[string]string{"own.txt": "by\n", "other.txt": "other\n", "made.txt": ""}, nil, []string{"own.txt"}},
		"in a repository":         {"git -C in commit -q --allow-empty -m two; echo by > other.txt", "true", nil, map[string]string{"other.txt": "other\n"}, nil, nil},
		"deleted":                 {"rm own.txt; rm other.txt", "true", []string{"own\n"}, map[string]string{"own.txt": "", "other.txt": "other\n"}, nil, []string{"own.txt"}},
		"both":                    {"echo by > own.txt; rm other.txt", "true", []string{"own\n", "other\n"}, map[string]string{"own.txt": "by\n", "other.txt": ""}, nil, []string{"other.txt", "own.txt"}},
		"moved":                   {"mv own.txt moved.txt; echo by > other.txt", "true", []string{"own\n"}, map[string]string{"own.txt": "own\n", "moved.txt": "", "other.txt": "other\n"}, nil, nil},
		"moved over one":          {"mv own.txt other.txt", "true", []string{"own\n"}, map[string]string{"own.txt": "own\n", "other.txt": "other\n"}, nil, nil},
		"moved into its own name": {"mv own.txt t; mkdir own.txt; mv t own.txt/own.txt; echo by > other.txt", "true", []string{"own\n"}, map[string]string{"own.txt": "own\n", "other.txt": "other\n"}, nil, nil},
		// Git does not look again into a copy that was made a while ago.
		"copied, and changed": {"cp own.txt copy.txt; echo by > own.txt; echo by > other.txt; sleep 1.1", "true", []string{"own\n"}, map[string]string{"own.txt": "by\n", "copy.txt": "own\n", "other.txt": "other\n"}, nil, []string{"own.txt"}},
		"a folder there":      {"rm own.txt; mkdir own.txt; echo by > own.txt/by.txt; echo by > other.txt", "true", []string{"own\n"}, map[string]string{"own.txt/by.txt": "", "other.txt": "other\n"}, nil, []string{"own.txt"}},
		"nobody's change":     {"echo by > other.txt", "true", []string{"own\n"}, map[string]string{"own.txt": "own\n", "other.txt": "other\n"}, nil, nil},
		"changed by both":     {"sed 's/^2$/by/' long.txt > t; mv t long.txt; echo by > other.txt", "echo mine >> long.txt", []string{"1\n2\n3\n4\n5\n"}, map[string]string{"long.txt": "1\nby\n3\n4\n5\nmine\n", "other.txt": "other\n"}, nil, []string{"long.txt"}},
		"later, by them":      {"echo by > other.txt", "echo mine > own.txt", []string{"own\n"}, map[string]string{"own.txt": "mine\n", "other.txt": "other\n"}, nil, nil},
		"there again":         {"rm own.txt; echo by > other.txt", "echo own > own.txt", []string{"own\n"}, map[string]string{"own.txt": "own\n", "other.txt": "other\n"}, nil, nil},
		"there, different":    {"rm own.txt; echo by > other.txt", "echo mine > own.txt", []string{"own\n"}, map[string]string{"own.txt": "mine\n", "other.txt": "other\n"}, nil, []string{"own.txt"}},
	} {
		for i, command := range append(everyRewind, everyRewind...) {
			damaged := i >= len(everyRewind)
			t.Run(name+map[bool]string{true: ", damaged"}[damaged]+", "+command, func(t *testing.T) {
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
				want, left := c.want, c.left
				if damaged {
					damages(t, store, project, c.gone...)
					if stays, is := damagedStays[name]; is {
						want, left = stays, []string{"own.txt"}
					}
				} else {
					forgets(t, store, project, c.gone...)
				}

				take, all := store.UndoLastTurn, strings.HasSuffix(command, " all")
				if strings.HasPrefix(command, "rewind") {
					take = store.RewindLastTurn
				}
				restored, _, kept, err := take(context.Background(), all)
				if err != nil {
					t.Fatal(err)
				}
				if all && name == "later, by them" {
					left = []string{"own.txt"}
				}
				var names []string
				for name, why := range kept {
					if why == Lost {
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
				holds(t, project, want)
				holds(t, project, map[string]string{"first.txt": "first\n"})
				for name, text := range want {
					if text == "own\n" && name != "own.txt" && kept[name] != "what own.txt was before the turn, and there is no other copy" {
						t.Errorf("%s: %q", name, kept[name])
					}
				}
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
