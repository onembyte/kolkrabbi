package checkpoint

import (
	"context"
	"io/fs"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
)

// A test cannot make a folder that belongs to somebody else. One whose name begins with
// "theirs" stands for that: its permissions are not kolk's to change.
func TestMain(m *testing.M) {
	chmodFolder = func(path string, mode os.FileMode) error {
		if strings.HasPrefix(filepath.Base(path), "theirs") {
			return &fs.PathError{Op: "chmod", Path: path, Err: fs.ErrPermission}
		}
		return os.Chmod(path, mode)
	}
	os.Exit(m.Run())
}

// lockedCase is what a turn does in a folder, DIR, that nobody may write to in the end.
type lockedCase struct {
	before, turn, after string            // commands: the last one is the person's
	back                []string          // what an undo puts back beside the open files, when it may open DIR
	parted              []string          // of those, what only a part of is taken back, unless it is all
	kept                map[string]string // what it leaves, and why, when it may not
	still               []string          // what it puts back all the same
	lost                []string          // of what git ignores, for an undo of the turn
}

var lockedCases = map[string]lockedCase{
	"a file it made": {
		turn: "mkdir DIR && echo m > DIR/m && chmod 555 DIR",
		back: []string{"DIR/m"}, kept: map[string]string{"DIR/m": Locked},
	},
	"files it made deep down": {
		turn: "mkdir -p DIR/a/b && echo m > DIR/a/b/m && echo n > DIR/a/n && chmod 555 DIR/a/b DIR/a DIR",
		back: []string{"DIR/a/b/m", "DIR/a/n"}, kept: nil, still: []string{"DIR/a/b/m", "DIR/a/n"},
	},
	"a file it changed": {
		before: "mkdir DIR && echo d > DIR/db", turn: "echo t > DIR/db && chmod 555 DIR",
		back: []string{"DIR/db"}, kept: map[string]string{"DIR/db": Locked},
	},
	"a file it changed in a folder that was locked": {
		before: "mkdir DIR && echo d > DIR/db && chmod 555 DIR", turn: "echo t > DIR/db",
		back: []string{"DIR/db"}, kept: map[string]string{"DIR/db": Locked},
	},
	"a file it deleted": {
		before: "mkdir DIR && echo d > DIR/db && echo e > DIR/other", turn: "rm DIR/db && chmod 555 DIR",
		back: []string{"DIR/db"}, kept: map[string]string{"DIR/db": Locked},
	},
	"a folder it deleted": {
		before: "mkdir -p DIR/sub && echo d > DIR/sub/x && echo e > DIR/other", turn: "rm -r DIR/sub && chmod 555 DIR",
		back: []string{"DIR/sub/x"}, kept: map[string]string{"DIR/sub/x": Locked},
	},
	"a folder it made a file": {
		before: "mkdir -p DIR/sub && echo d > DIR/sub/x", turn: "rm -r DIR/sub && echo f > DIR/sub && chmod 555 DIR",
		back: []string{"DIR/sub", "DIR/sub/x"}, kept: map[string]string{"DIR/sub": Locked, "DIR/sub/x": Locked},
	},
	"a file it moved out": {
		before: "mkdir DIR && echo d > DIR/db", turn: "mv DIR/db moved && chmod 555 DIR",
		back: []string{"DIR/db", "moved"}, kept: map[string]string{"DIR/db": Locked, "moved": "what DIR/db was before the turn" + notAllowed},
	},
	"an empty file it moved out": {
		before: "mkdir DIR && : > DIR/db", turn: "mv DIR/db moved && chmod 555 DIR",
		back: []string{"DIR/db", "moved"}, kept: map[string]string{"DIR/db": Locked}, still: []string{"moved"},
	},
	"a file it moved in": {
		before: "mkdir DIR && echo d > db", turn: "mv db DIR/moved && chmod 555 DIR",
		back: []string{"DIR/moved", "db"}, kept: map[string]string{"DIR/moved": Locked}, still: []string{"db"},
	},
	"a file that the person changed too": {
		before: "mkdir DIR && printf '1\\n2\\n3\\n4\\n5\\n' > DIR/both", turn: "printf 't\\n2\\n3\\n4\\n5\\n' > DIR/both",
		after:  "echo p >> DIR/both && chmod 555 DIR",
		parted: []string{"DIR/both"}, back: []string{"DIR/both"}, kept: map[string]string{"DIR/both": Locked},
	},
	"a file that git ignores, moved out": {
		before: "mkdir DIR && echo s > DIR/old.cfg", turn: "mv DIR/old.cfg moved && chmod 555 DIR",
		back: []string{"DIR/old.cfg"}, kept: map[string]string{"moved": "what DIR/old.cfg was before the turn" + notAllowed}, lost: []string{"DIR/"},
	},
	"a file that git ignores, moved in": {
		before: "mkdir DIR && echo s > .env2.cfg", turn: "mv .env2.cfg DIR/moved && chmod 555 DIR",
		back: []string{".env2.cfg"}, kept: map[string]string{"DIR/moved": "what .env2.cfg was before the turn" + notAllowed}, lost: []string{".env2.cfg"},
	},
	"files that are as they were": {
		before: "mkdir DIR && echo d > DIR/db", turn: "chmod 555 DIR",
	},
}

func (c lockedCase) in(folder string) lockedCase {
	named := func(text string) string { return strings.ReplaceAll(text, "DIR", folder) }
	all := func(texts []string) (out []string) {
		for _, text := range texts {
			out = append(out, named(text))
		}
		return out
	}
	kept := map[string]string{}
	for name, why := range c.kept {
		kept[named(name)] = named(why)
	}
	return lockedCase{named(c.before), named(c.turn), named(c.after), all(c.back), all(c.parted), kept, all(c.still), all(c.lost)}
}

// filesIn is each file under dir with its text and whether it can be run, but for git's own.
func filesIn(t *testing.T, dir string) map[string]string {
	t.Helper()
	files := map[string]string{}
	err := filepath.WalkDir(dir, func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.Name() == ".git" {
			if err == nil {
				err = filepath.SkipDir
			}
			return err
		}
		if !entry.IsDir() {
			name, _ := filepath.Rel(dir, path)
			files[name] = read(t, dir, name)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return files
}

// A folder can be one that kolk may read and not write to, because a program made it as
// another user, or because it is meant to be read only. An undo opens what it may, and has
// it as it was afterwards. The rest it leaves, and it goes on with everything else.
func TestAnUndoGoesOnAfterWhatItMayNotChange(t *testing.T) {
	t.Parallel()
	gitOr(t, "git is required for the shadow store")
	for name, c := range lockedCases {
		for _, folder := range []string{"mine", "theirs"} {
			for _, way := range []string{"undo", "undo all", "undo task"} {
				t.Run(name+", "+folder+", "+way, func(t *testing.T) {
					t.Parallel()
					c, may, all := c.in(folder), folder == "mine", way == "undo all"
					if name == "files it made deep down" && !may {
						t.Skip("only the last folder counts, and this one is kolk's to open")
					}
					if way == "undo task" && c.after != "" {
						t.Skip("a file that was changed after the task stays")
					}
					store, project := freshProject(t)
					needsClosing(t, project)
					ctx := context.Background()
					put(t, project, "open.txt", "one\n")
					does(t, project, c.before+"\n:")
					before := filesIn(t, project)
					store.BeginTurn(ctx)
					task := store.BeginTask(ctx, "one")
					does(t, project, "echo t > open.txt && mkdir -p made && echo m > made/made.txt")
					does(t, project, c.turn+"\n:")
					store.EndTask(ctx, task)
					store.EndTurn(ctx)
					does(t, project, c.after+"\n:")
					after := filesIn(t, project)

					var restored, parted []string
					var left map[string]string
					var err error
					if way == "undo task" {
						var result TaskRewind
						result, err = store.RewindTask(ctx, 1)
						restored, left = result.Restored, result.Kept
					} else {
						restored, parted, left, err = store.UndoLastTurn(ctx, all)
					}
					if err != nil {
						t.Fatal(err)
					}
					want := slices.Concat([]string{"made/made.txt", "open.txt"}, c.still)
					wantLeft, wantParted := c.kept, []string(nil)
					if may {
						want, wantLeft = slices.Concat([]string{"made/made.txt", "open.txt"}, c.back), nil
						if len(c.parted) > 0 && !all {
							want, wantParted = []string{"made/made.txt", "open.txt"}, c.parted
						}
					}
					slices.Sort(want)
					slices.Sort(restored)
					if !slices.Equal(restored, want) || !slices.Equal(parted, wantParted) {
						t.Errorf("restored %q and in part %q, want %q and %q", restored, parted, want, wantParted)
					}
					if way != "undo task" && !may {
						for _, name := range c.lost {
							wantLeft[name] = IgnoredDeleted
						}
					}
					if !maps.Equal(left, wantLeft) {
						t.Errorf("left %q, want %q", left, wantLeft)
					}
					if way == "undo" && store.Unfinished() != (len(wantLeft) > 0) {
						t.Errorf("an undo of all can do more, once it may: %v", store.Unfinished())
					}

					wantFiles := before
					if !may {
						wantFiles = after
						delete(wantFiles, filepath.Join("made", "made.txt"))
						for _, name := range append(c.still, "open.txt") {
							if text, was := before[name]; was {
								wantFiles[name] = text
							} else {
								delete(wantFiles, name)
							}
						}
					} else if wantParted != nil {
						wantFiles[c.parted[0]] = "1\n2\n3\n4\n5\np\n"
					}
					if got := filesIn(t, project); !maps.Equal(got, wantFiles) {
						t.Errorf("there is %q, want %q", got, wantFiles)
					}
					info, err := os.Stat(filepath.Join(project, folder))
					if err == nil && info.Mode().Perm() != 0o555 {
						t.Errorf("the folder is %v afterwards", info.Mode())
					}
					// A folder that an undo leaves empty goes, as git has none of those.
					held := !may
					for name := range before {
						held = held || strings.HasPrefix(filepath.ToSlash(name), folder+"/")
					}
					if held == os.IsNotExist(err) {
						t.Errorf("the folder is there: %v, want %v", !held, held)
					}
				})
			}
		}
	}
}

// Once kolk may change them, an undo of all puts back what the first one left.
func TestWhatWasLockedCanBePutBackLater(t *testing.T) {
	t.Parallel()
	gitOr(t, "git is required for the shadow store")
	store, project := freshProject(t)
	needsClosing(t, project)
	ctx := context.Background()
	does(t, project, "mkdir theirs && echo d > theirs/db")
	store.BeginTurn(ctx)
	does(t, project, "echo t > theirs/db && echo m > theirs/m && chmod 555 theirs")
	store.EndTurn(ctx)
	if _, _, left, err := store.UndoLastTurn(ctx, false); err != nil || len(left) != 2 {
		t.Fatalf("left %q: %v", left, err)
	}
	does(t, project, "chmod 755 theirs")
	restored, _, left, err := store.UndoLastTurn(ctx, true)
	slices.Sort(restored)
	if err != nil || len(left) > 0 || !slices.Equal(restored, []string{"theirs/db", "theirs/m"}) {
		t.Errorf("restored %q, left %q: %v", restored, left, err)
	}
	if got := read(t, project, "theirs/db") + read(t, project, "theirs/m"); got != "d\n" {
		t.Errorf("there is %q", got)
	}
}

// The project's own folder counts as well, also when kolk was started in a link to it.
func TestAProjectThatIsLockedItself(t *testing.T) {
	t.Parallel()
	gitOr(t, "git is required for the shadow store")
	for _, all := range []bool{false, true} {
		beside := t.TempDir()
		project := filepath.Join(beside, "theirs")
		if err := os.Rename(newProject(t), project); err != nil {
			t.Fatal(err)
		}
		needsClosing(t, project)
		link(t, project, beside, "link")
		store, err := Open(t.TempDir())
		if err != nil {
			t.Fatal(err)
		}
		ctx := context.Background()
		does(t, project, "mkdir in && echo one > in/a")
		store.UseShadow(ctx, filepath.Join(beside, "link"))
		store.BeginTurn(ctx)
		does(t, project, "echo t > kept.txt && echo t > in/a && echo m > in/m && rm -f gone.txt && chmod 555 .")
		store.EndTurn(ctx)
		restored, _, left, err := store.UndoLastTurn(ctx, all)
		slices.Sort(restored)
		if err != nil || !slices.Equal(restored, []string{"in/a", "in/m"}) || !maps.Equal(left, map[string]string{"kept.txt": Locked}) {
			t.Errorf("restored %q, left %q: %v", restored, left, err)
		}
		if got := read(t, project, "in/a") + read(t, project, "in/m") + read(t, project, "kept.txt"); got != "one\nt\n" {
			t.Errorf("there is %q", got)
		}
	}
}

// kolk's own edits have a copy where no snapshot has them. The same goes for those.
func TestACopyIsNotPutWhereKolkMayNotWrite(t *testing.T) {
	t.Parallel()
	gitOr(t, "git is required for the shadow store")
	for _, repository := range []bool{false, true} {
		for _, folder := range []string{"mine", "theirs"} {
			for _, all := range []bool{false, true} {
				name := folder + map[bool]string{false: "", true: ", in a repository"}[repository] + map[bool]string{false: "", true: ", all"}[all]
				t.Run(name, func(t *testing.T) {
					t.Parallel()
					ctx := context.Background()
					store, project := freshProject(t)
					if !repository {
						var err error
						project = t.TempDir()
						if store, err = Open(t.TempDir()); err != nil {
							t.Fatal(err)
						}
						store.UseShadow(ctx, project)
					}
					needsClosing(t, project)
					put(t, project, folder+"/old.cfg", "s\n")
					put(t, project, "first.cfg", "f\n")
					put(t, project, "last.cfg", "l\n")
					before := filesIn(t, project)
					store.BeginTurn(ctx)
					for _, name := range []string{"first.cfg", folder + "/old.cfg", folder + "/new.cfg", "last.cfg"} {
						edit(t, store, project, name, "by kolk\n")
					}
					store.EndTurn(ctx)
					does(t, project, "chmod 555 "+folder)
					restored, _, left, err := store.UndoLastTurn(ctx, all)
					if err != nil {
						t.Fatal(err)
					}
					want := before
					if folder == "theirs" {
						want["theirs/old.cfg"], want["theirs/new.cfg"] = "by kolk\n", "by kolk\n"
					}
					if got := filesIn(t, project); !maps.Equal(got, want) {
						t.Errorf("there is %q, want %q", got, want)
					}
					n := 0
					for name, why := range left {
						if why == Locked && (strings.HasSuffix(name, "theirs/old.cfg") || strings.HasSuffix(name, "theirs/new.cfg")) {
							n++
						}
					}
					if folder == "theirs" && (n != 2 || len(left) != 2 || len(restored) != 2) || folder == "mine" && (len(left) != 0 || len(restored) != 4) {
						t.Errorf("restored %q, left %q", restored, left)
					}
					if info, err := os.Stat(filepath.Join(project, folder)); err != nil || info.Mode().Perm() != 0o555 {
						t.Errorf("the folder is %v afterwards: %v", info, err)
					}
				})
			}
		}
	}
}

// Of a file in a folder that cannot be entered nothing is known, so it is left, unless all
// is to go back. Then the folders on the way get their permissions back as well.
func TestFoldersInALockedFolderAreLockedAgain(t *testing.T) {
	t.Parallel()
	for _, all := range []bool{false, true} {
		project, ctx := t.TempDir(), context.Background()
		store, err := Open(t.TempDir())
		if err != nil {
			t.Fatal(err)
		}
		store.UseShadow(ctx, project)
		needsClosing(t, project)
		put(t, project, "mine/in/a", "one\n")
		store.BeginTurn(ctx)
		edit(t, store, project, "mine/in/a", "by kolk\n")
		store.EndTurn(ctx)
		does(t, project, "chmod 555 mine/in && chmod 600 mine")
		want, text := map[string]string{filepath.Join(project, "mine", "in", "a"): Closed}, "by kolk\n"
		if all {
			want, text = nil, "one\n"
		}
		if _, _, left, err := store.UndoLastTurn(ctx, all); err != nil || !maps.Equal(left, want) {
			t.Errorf("left %q, want %q: %v", left, want, err)
		}
		outer, err := os.Stat(filepath.Join(project, "mine"))
		does(t, project, "chmod 700 mine")
		inner, err2 := os.Stat(filepath.Join(project, "mine", "in"))
		if err != nil || err2 != nil || outer.Mode().Perm() != 0o600 || inner.Mode().Perm() != 0o555 {
			t.Errorf("the folders are %v and %v afterwards", outer, inner)
		}
		if got := read(t, project, "mine/in/a"); got != text {
			t.Errorf("there is %q, want %q", got, text)
		}
	}
}

// A folder that kolk may not look into stops an undo of all no more than others do.
func TestAnUndoOfAllGoesOnAfterAFolderItMayNotLookInto(t *testing.T) {
	t.Parallel()
	gitOr(t, "git is required for the shadow store")
	store, project := freshProject(t)
	needsClosing(t, project)
	ctx := context.Background()
	does(t, project, "mkdir theirs theirs4 && echo d > theirs/db && echo d > theirs4/db && echo one > open.txt")
	store.BeginTurn(ctx)
	does(t, project, "echo t > theirs/db && echo t > theirs4/db && echo t > open.txt && mkdir theirs2 && echo n > theirs2/n && chmod 0 theirs theirs2 theirs4/db && chmod 555 theirs4")
	store.EndTurn(ctx)
	does(t, project, "mkdir theirs3 && echo p > theirs3/p && chmod 0 theirs3")
	restored, _, left, err := store.UndoLastTurn(ctx, true)
	want := map[string]string{"theirs/": ClosedFolder, "theirs2/": ClosedFolder, "theirs4/db": Closed}
	if err != nil || !slices.Equal(restored, []string{"open.txt"}) || !maps.Equal(left, want) {
		t.Errorf("restored %q, left %q: %v", restored, left, err)
	}
	does(t, project, "chmod -R u+rwX .")
	if got := read(t, project, "open.txt") + read(t, project, "theirs/db") + read(t, project, "theirs2/n") + read(t, project, "theirs3/p") + read(t, project, "theirs4/db"); got != "one\nt\nn\np\nt\n" {
		t.Errorf("there is %q", got)
	}
}

// Everything goes back but what cannot, and the folders kolk opened to try are as they were.
func TestAnUndoOfAllAndWhatIsInTheWayOfIt(t *testing.T) {
	t.Parallel()
	gitOr(t, "git is required for the shadow store")
	store, project := freshProject(t)
	needsClosing(t, project)
	ctx := context.Background()
	does(t, project, "mkdir theirs mine moved && echo d > theirs/db && echo s > mine/a.cfg && echo x > moved/x")
	store.BeginTurn(ctx)
	does(t, project, "rm -r moved && mv theirs/db moved && mv mine/a.cfg theirs/a && chmod 555 mine theirs")
	store.EndTurn(ctx)
	restored, _, left, err := store.UndoLastTurn(ctx, true)
	slices.Sort(restored)
	want := map[string]string{"theirs/db": Locked, "theirs/a": "what mine/a.cfg was before the turn" + notAllowed, "mine/": IgnoredDeleted}
	if err != nil || !slices.Equal(restored, []string{"moved", "moved/x"}) || !maps.Equal(left, want) {
		t.Errorf("restored %q, left %q: %v", restored, left, err)
	}
	if got := read(t, project, "moved/x") + read(t, project, "theirs/a"); got != "x\ns\n" {
		t.Errorf("there is %q", got)
	}
	if info, err := os.Stat(filepath.Join(project, "mine")); err != nil || info.Mode().Perm() != 0o555 {
		t.Errorf("the folder is %v afterwards: %v", info, err)
	}
}

// A file can be locked by itself. macOS lets its owner do that.
func TestALockedFileIsLeft(t *testing.T) {
	t.Parallel()
	gitOr(t, "git is required for the shadow store")
	if runtime.GOOS != "darwin" {
		t.Skip("files that their owner can lock")
	}
	for _, all := range []bool{false, true} {
		store, project := freshProject(t)
		t.Cleanup(func() { _ = exec.Command("chflags", "-R", "nouchg", project).Run() })
		ctx := context.Background()
		does(t, project, "echo one > open.txt && echo one > locked.txt && mkdir folder && echo one > folder/a")
		store.BeginTurn(ctx)
		does(t, project, "echo t > open.txt && echo t > locked.txt && echo m > made.txt && echo t > folder/a && chflags uchg locked.txt made.txt folder")
		store.EndTurn(ctx)
		restored, _, left, err := store.UndoLastTurn(ctx, all)
		if want := map[string]string{"locked.txt": Locked, "made.txt": Locked, "folder/a": Locked}; err != nil || !slices.Equal(restored, []string{"open.txt"}) || !maps.Equal(left, want) {
			t.Errorf("restored %q, left %q: %v", restored, left, err)
		}
	}
}
