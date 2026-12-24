package saga

import (
	"context"
	"io/fs"
	"os"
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

// lockedChapters is what a chapter does in a folder, DIR, that nobody may write to in the
// end, and what stays of that when the folder is somebody else's.
var lockedChapters = map[string]struct {
	chapter string
	stays   []string
}{
	"changes a file":                       {"echo by > DIR/a.txt", []string{"DIR/a.txt"}},
	"changes and stages it":                {"echo by > DIR/a.txt; git add -A", []string{"DIR/a.txt"}},
	"removes a file":                       {"rm DIR/a.txt", []string{"DIR/a.txt"}},
	"removes one with git":                 {"git rm -q DIR/a.txt", []string{"DIR/a.txt"}},
	"makes a file":                         {"echo by > DIR/made.txt", []string{"DIR/made.txt"}},
	"makes and stages one":                 {"echo by > DIR/made.txt; git add -A", []string{"DIR/made.txt"}},
	"makes a folder in it":                 {"mkdir -p DIR/m/n; echo by > DIR/m/n/x; chmod 555 DIR/m/n DIR/m", nil},
	"makes a repository in it":             {"git init -q DIR/repo; git -C DIR/repo -c user.name=t -c user.email=t@example.invalid commit -q --allow-empty -m one; mkdir DIR/repo/m; echo by > DIR/repo/m/x; chmod 555 DIR/repo/m", []string{"DIR/repo/"}},
	"makes and stages one more repository": {"git init -q DIR/repo; git -C DIR/repo -c user.name=t -c user.email=t@example.invalid commit -q --allow-empty -m one; echo by > DIR/repo/x; git add -A", []string{"DIR/repo/"}},
	"puts a folder in place":               {"rm DIR/a.txt; mkdir DIR/a.txt; echo by > DIR/a.txt/x; chmod 555 DIR/a.txt", []string{"DIR/a.txt"}},
	"changes nothing in it":                {"true", nil},
	"only looks different":                 {"touch -t 200001010000 DIR/a.txt", nil},
	"makes the file executable":            {"chmod 755 DIR/a.txt", []string{"DIR/a.txt"}},
}

// folders gives the permissions of each folder that is in the tree.
func folders(t *testing.T, dir string) string {
	t.Helper()
	var said strings.Builder
	err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() && d.Name() == ".git" {
			return fs.SkipDir
		}
		if name, _ := filepath.Rel(dir, path); d.IsDir() {
			info, err := d.Info()
			if err != nil {
				return err
			}
			said.WriteString(name + " " + info.Mode().String() + "\n")
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return said.String()
}

// lockedRepo has a folder with a file in it, and changes of the person around it.
func lockedRepo(t *testing.T, folder string) string {
	t.Helper()
	if runtime.GOOS == "windows" || os.Getuid() == 0 {
		t.Skip("nothing is locked for this user")
	}
	dir := gitRepo(t)
	t.Cleanup(func() { runs(t, dir, "chmod -R u+rwx .") })
	runs(t, dir, "mkdir "+folder+" && echo one > "+folder+"/a.txt && echo two > "+folder+"/b.txt && echo z > zz.txt && git add . && git commit -qm two && echo mine | tee "+folder+"/b.txt "+folder+"/mine.txt >> user.txt")
	return dir
}

// A chapter can leave a folder that nobody may write to: a Go module cache is one. What is
// in it goes back as well, and the folder is as the chapter left it.
func TestARollbackOpensTheFoldersThatItMay(t *testing.T) {
	t.Parallel()
	for name, c := range lockedChapters {
		for _, mode := range []string{"555", "000"} {
			t.Run(name+", "+mode, func(t *testing.T) {
				t.Parallel()
				dir := lockedRepo(t, "sub")
				want := tree(t, dir) + readFile(t, dir, "sub/a.txt") + readFile(t, dir, "sub/mine.txt")
				checkpointer := NewCommandCheckpointer(context.Background(), realRunner{})
				mark, err := checkpointer.MarkChapter(dir)
				if err != nil {
					t.Fatal(err)
				}
				runs(t, dir, "echo by > tracked.txt; rm zz.txt; echo by > zzz.txt; "+strings.ReplaceAll(c.chapter, "DIR", "sub")+"; chmod "+mode+" sub")
				if left, err := checkpointer.RollbackChapter(dir, saved(t, mark)); err != nil || len(left) > 0 {
					t.Fatalf("%v, and %q stay", err, left)
				}
				info, err := os.Stat(filepath.Join(dir, "sub"))
				if err != nil {
					t.Fatal(err)
				}
				runs(t, dir, "chmod 755 sub")
				if got := tree(t, dir) + readFile(t, dir, "sub/a.txt") + readFile(t, dir, "sub/mine.txt"); got != want {
					t.Errorf("there was\n%s\nand is\n%s", want, got)
				}
				if got := "0" + info.Mode().String(); !strings.HasPrefix(got, map[string]string{"555": "0dr-xr-xr-x", "000": "0d---------"}[mode]) {
					t.Errorf("the folder is %s now", got)
				}
			})
		}
	}
}

// What kolk may not change stays and is named, and all the rest goes back.
func TestARollbackGoesOnAfterWhatItMayNotChange(t *testing.T) {
	t.Parallel()
	for name, c := range lockedChapters {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			in := func(text string) string { return strings.ReplaceAll(text, "DIR", "theirs") }
			dir := lockedRepo(t, "theirs")
			checkpointer := NewCommandCheckpointer(context.Background(), realRunner{})
			mark, err := checkpointer.MarkChapter(dir)
			if err != nil {
				t.Fatal(err)
			}
			staged := gitOut(t, dir, "ls-files", "-s")
			runs(t, dir, "echo by > tracked.txt; rm zz.txt; echo by > zzz.txt; echo by > yyy.txt; git add yyy.txt; "+in(c.chapter)+"; chmod 555 theirs")
			before := folders(t, dir)
			left, err := checkpointer.RollbackChapter(dir, saved(t, mark))
			if err != nil {
				t.Fatal(err)
			}
			if got, want := strings.Join(left, " "), in(strings.Join(c.stays, " ")); got != want {
				t.Errorf("%q stays, not %q", got, want)
			}
			for file, want := range map[string]string{"tracked.txt": "committed\n", "user.txt": "committed\nmine\n", "zz.txt": "z\n", "zzz.txt": "<missing>", "yyy.txt": "<missing>", "theirs/mine.txt": "mine\n", "theirs/b.txt": "mine\n"} {
				if got := readFile(t, dir, file); got != want {
					t.Errorf("%s is %q, not %q", file, got, want)
				}
			}
			if got := gitOut(t, dir, "ls-files", "-s"); got != staged {
				t.Errorf("staged was\n%s\nand is\n%s", staged, got)
			}
			if after := folders(t, dir); after != before {
				t.Errorf("the folders were\n%s\nand are\n%s", before, after)
			}
		})
	}
}

// A folder that is closed for good hides its files from git, which says nothing of them.
func TestARollbackNamesWhatItMayNotLookAt(t *testing.T) {
	t.Parallel()
	dir := lockedRepo(t, "theirs")
	checkpointer := NewCommandCheckpointer(context.Background(), realRunner{})
	mark, err := checkpointer.MarkChapter(dir)
	if err != nil {
		t.Fatal(err)
	}
	runs(t, dir, "echo by > theirs/a.txt; echo by > tracked.txt; chmod 000 theirs")
	left, err := checkpointer.RollbackChapter(dir, saved(t, mark))
	if err != nil || !slices.Equal(left, []string{"theirs/a.txt", "theirs/b.txt"}) {
		t.Errorf("%v, and %q stays", err, left)
	}
	if got := readFile(t, dir, "tracked.txt"); got != "committed\n" {
		t.Errorf("tracked.txt is %q", got)
	}
}

// A repository that a chapter made goes whole or not at all: half of one is of no use.
func TestARollbackLeavesARepositoryWhole(t *testing.T) {
	t.Parallel()
	lockedBy := map[string]string{"a folder": "chmod 555 repo/theirs", "a closed folder": "chmod 000 repo/theirs"}
	if runtime.GOOS == "darwin" {
		lockedBy["a file"] = "chflags uchg repo/z"
	}
	for name, command := range lockedBy {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			dir := lockedRepo(t, "sub")
			t.Cleanup(func() {
				if name == "a file" {
					runs(t, dir, "chflags nouchg repo/z")
				}
			})
			checkpointer := NewCommandCheckpointer(context.Background(), realRunner{})
			mark, err := checkpointer.MarkChapter(dir)
			if err != nil {
				t.Fatal(err)
			}
			runs(t, dir, "git init -q repo; mkdir repo/m repo/theirs; echo by | tee repo/m/x repo/theirs/x > repo/z; chmod 555 repo/m; "+command+"; echo by > tracked.txt; echo by > made.txt")
			before := gitOut(t, dir, "-C", "repo", "rev-parse", "--git-dir")
			left, err := checkpointer.RollbackChapter(dir, saved(t, mark))
			if err != nil || !slices.Equal(left, []string{"repo/"}) {
				t.Errorf("%v, and %q stays", err, left)
			}
			if after := gitOut(t, dir, "-C", "repo", "rev-parse", "--git-dir"); after != before || readFile(t, dir, "repo/m/x")+readFile(t, dir, "repo/z") != "by\nby\n" {
				t.Error("part of the repository is gone")
			}
			if info, err := os.Stat(filepath.Join(dir, "repo/m")); err != nil || info.Mode().Perm() != 0o555 {
				t.Errorf("repo/m is %v now, %v", info.Mode(), err)
			}
			if a, made := readFile(t, dir, "tracked.txt"), readFile(t, dir, "made.txt"); a != "committed\n" || made != "<missing>" {
				t.Errorf("tracked.txt is %q and made.txt %q", a, made)
			}
		})
	}
}

// Without a mark only the files that git has go back, and no other one is touched.
func TestARollbackWithoutAMarkGoesOnToo(t *testing.T) {
	t.Parallel()
	for _, folder := range []string{"sub", "theirs"} {
		dir := lockedRepo(t, folder)
		runs(t, dir, "echo by > tracked.txt; rm zz.txt; echo by > "+folder+"/a.txt; echo by > "+folder+"/made.txt; chmod 555 "+folder)
		left, err := NewCommandCheckpointer(context.Background(), realRunner{}).RollbackChapter(dir, nil)
		stays, text := []string{folder + "/a.txt", folder + "/b.txt"}, "by\n"
		if folder == "sub" {
			stays, text = nil, "one\n"
		}
		if err != nil || !slices.Equal(left, stays) {
			t.Errorf("%s: %v, and %q stay, not %q", folder, err, left, stays)
		}
		for file, want := range map[string]string{"tracked.txt": "committed\n", "zz.txt": "z\n", folder + "/a.txt": text, folder + "/made.txt": "by\n"} {
			if got := readFile(t, dir, file); got != want {
				t.Errorf("%s is %q, not %q", file, got, want)
			}
		}
	}
}

// A program that ran as another user can leave a file that kolk may not even read. It goes
// back all the same when the folder is the person's.
func TestARollbackPutsBackWhatItMayNotRead(t *testing.T) {
	t.Parallel()
	dir := lockedRepo(t, "sub")
	checkpointer := NewCommandCheckpointer(context.Background(), realRunner{})
	mark, err := checkpointer.MarkChapter(dir)
	if err != nil {
		t.Fatal(err)
	}
	// As long as it was, so that only its text could tell.
	runs(t, dir, "echo two > sub/a.txt; chmod 000 sub/a.txt; echo by > sub/made.txt; chmod 000 sub/made.txt")
	if left, err := checkpointer.RollbackChapter(dir, saved(t, mark)); err != nil || len(left) > 0 {
		t.Fatalf("%v, and %q stay", err, left)
	}
	if a, made := readFile(t, dir, "sub/a.txt"), readFile(t, dir, "sub/made.txt"); a != "one\n" || made != "<missing>" {
		t.Errorf("a.txt is %q and made.txt %q", a, made)
	}
}

// What the person has set for reading a diff is not for this.
func TestARollbackDoesNotFollowTheSettingsForReading(t *testing.T) {
	t.Parallel()
	dir := lockedRepo(t, "theirs")
	checkpointer := NewCommandCheckpointer(context.Background(), realRunner{})
	mark, err := checkpointer.MarkChapter(dir)
	if err != nil {
		t.Fatal(err)
	}
	runs(t, dir, "git config diff.orderFile gone; git config diff.autoRefreshIndex false; echo by > tracked.txt; touch -t 200001010000 theirs/a.txt; chmod 555 theirs")
	if left, err := checkpointer.RollbackChapter(dir, saved(t, mark)); err != nil || len(left) > 0 || readFile(t, dir, "tracked.txt") != "committed\n" {
		t.Errorf("%v, and %q stay", err, left)
	}
}

// The person reads which files stayed, and so does the next chapter's planner, in SAGA.md.
func TestAFailedChapterSaysWhatStayed(t *testing.T) {
	t.Parallel()
	for name, resumed := range map[string]bool{"after its gates": false, "when it is taken up again": true} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			dir := lockedRepo(t, "theirs")
			leaves := func() { runs(t, dir, "echo by > theirs/a.txt; echo by > tracked.txt; chmod 555 theirs") }
			var got string
			if resumed {
				_, got = twice(t, dir, "stopped", leaves, func() {})
			} else {
				state := &SagaState{Goal: "g", Status: SagaStatusInProgress, MaxStrikes: 3, Chapters: []Chapter{{Number: 1, Title: "one", Status: StatusPending}}}
				runner := &SagaRunner{Runner: realRunner{}, Write: os.WriteFile, Detector: fixedDetector{{Name: "gate", Command: "exit 1"}}, Worker: &worksAgain{do: []func() error{func() error { leaves(); return nil }}}}
				if err := runner.RunChapter(context.Background(), dir, state, 0); err == nil {
					t.Fatal("the chapter passed")
				}
				got = readFile(t, dir, sagaArtifactName)
			}
			if !strings.Contains(got, "theirs/a.txt") || !strings.Contains(got, "kolk may not change") || strings.Contains(got, "tracked.txt") {
				t.Errorf("it says %q", got)
			}
			if got := readFile(t, dir, "tracked.txt"); got != "committed\n" {
				t.Errorf("tracked.txt is %q", got)
			}
		})
	}
}
