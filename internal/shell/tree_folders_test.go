package shell

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// A task can leave folders that nobody may write to, as the module cache of Go is, or that
// are closed. What it did there arrives, and the tree goes.
func TestATreeWithLockedFoldersLandsAndGoes(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct {
		does  string
		lands map[string]string
	}{
		"read only":              {"mkdir -p mod/a; echo new > mod/a/x.txt; chmod 555 mod/a mod", map[string]string{"mod/a/x.txt": "new\n"}},
		"read only, and ignored": {"mkdir -p build/a; echo b > build/a/b; echo new > new.txt; chmod 555 build/a build", map[string]string{"new.txt": "new\n", "build": "<missing>"}},
		"closed":                 {"mkdir -p in/deep; echo new > in/deep/x.txt; chmod 000 in/deep in", map[string]string{"in/deep/x.txt": "new\n"}},
		"closed, with a tracked file in it": {"echo changed > sub/s.txt; chmod 000 sub",
			map[string]string{"sub/s.txt": "changed\n"}},
		"closed, and a tracked file gone from it": {"rm sub/s.txt; echo more > sub/more.txt; chmod 000 sub",
			map[string]string{"sub/s.txt": "<missing>", "sub/more.txt": "more\n"}},
		"no way to the files": {"mkdir in; echo new > in/x.txt; chmod 600 in", map[string]string{"in/x.txt": "new\n"}},
		"the tree itself":     {"echo new > new.txt; chmod 500 .", map[string]string{"new.txt": "new\n"}},
		"a read only file":    {"echo new > new.txt; chmod 400 new.txt", map[string]string{"new.txt": "new\n"}},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			o := newOwnTree(t)
			o.does(t, c.does)
			t.Cleanup(func() { openFolders(o.dir) })
			got, err := o.iso.Land(context.Background(), o.repo, o.dir, nil)
			if err != nil || got.Tree != "" || len(got.Closed) > 0 {
				t.Fatalf("landing %+v, %v", got, err)
			}
			for file, want := range c.lands {
				if got := read(t, filepath.Join(o.repo, file)); got != want {
					t.Errorf("%s holds %q, want %q", file, got, want)
				}
			}
			if stays := o.iso.Release(context.Background(), o.repo, o.dir); len(stays) > 0 || there(o.dir) {
				t.Errorf("the tree is still there, for %q", stays)
			}
		})
	}
}

// Of a stopped run nothing is landed. What was moved into a closed folder is seen anyway.
func TestAStoppedTreeWithLockedFolders(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct {
		does  string
		stays []string
	}{
		"read only":               {"mkdir mod; echo new > mod/x.txt; chmod 555 mod", nil},
		"closed":                  {"mkdir in; echo new > in/x.txt; chmod 000 in", nil},
		"closed, with their file": {"mkdir in; mv $DOWN/key in/key; chmod 000 in", []string{"in/key"}},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			o, does := besideTree(t)
			does(c.does)
			t.Cleanup(func() { openFolders(o.dir) })
			stays := o.iso.Release(context.Background(), o.repo, o.dir)
			if !slices.Equal(stays, c.stays) || there(o.dir) != (c.stays != nil) {
				t.Errorf("it stays for %q, there: %v", stays, there(o.dir))
			}
		})
	}
}

// Kolk cannot tell what is in a folder that it may not open. The tree stays, and it is named.
// What the project has in that folder is not taken for deleted.
func TestAFolderThatCannotBeOpenedIsNamed(t *testing.T) {
	t.Parallel()
	repo, git := testRepo(t)
	write(t, filepath.Join(repo, "in", "theirs", "kept.txt"), "kept\n")
	git("add", "-A")
	git("commit", "-q", "-m", "two")
	o := ownTree{repo: repo, iso: NewWorktreeIsolator(filepath.Join(t.TempDir(), "trees"))}
	o.isolate(t)
	o.does(t, "echo new > in/theirs/x.txt; echo new > new.txt; chmod 000 in/theirs")
	t.Cleanup(func() { _ = os.Chmod(filepath.Join(o.dir, "in", "theirs"), 0o700) })
	got, err := o.iso.Land(context.Background(), o.repo, o.dir, nil)
	if err != nil || got.Tree != o.dir || !slices.Equal(got.Closed, []string{"in/theirs/"}) {
		t.Errorf("landing %+v, %v", got, err)
	}
	if got := read(t, filepath.Join(o.repo, "new.txt")); got != "new\n" {
		t.Errorf("new.txt holds %q", got)
	}
	if got := read(t, filepath.Join(repo, "in", "theirs", "kept.txt")); got != "kept\n" {
		t.Errorf("kept.txt holds %q", got)
	}
}

// Git stops at the first thing that it may not remove, and has forgotten the tree by then.
// Only what cannot go stays.
func TestATreeGoesAsFarAsItCan(t *testing.T) {
	t.Parallel()
	for _, relative := range []bool{false, true} { // as git can write it, since 2.48
		o := newOwnTree(t)
		if relative {
			link := filepath.Join(o.dir, ".git")
			to, err := filepath.Rel(RealPath(o.dir), RealPath(strings.TrimSpace(strings.TrimPrefix(read(t, link), "gitdir: "))))
			if err != nil {
				t.Fatal(err)
			}
			write(t, link, "gitdir: "+to+"\n")
		}
		o.does(t, "mkdir -p a/theirs z; echo x > a/theirs/x.txt; echo x > z/x.txt; chmod 555 a/theirs")
		t.Cleanup(func() { _ = os.Chmod(filepath.Join(o.dir, "a", "theirs"), 0o700) })
		o.iso.Release(context.Background(), o.repo, o.dir)
		for name, want := range map[string]bool{"a/theirs/x.txt": true, "z": false, "sub": false, "a.txt": false} {
			if got := there(filepath.Join(o.dir, name)); got != want {
				t.Errorf("%s is there: %v (relative: %v)", name, got, relative)
			}
		}
	}
}

// Git does not remove a tree that a person has locked, with git worktree lock, nor one that
// it does not know. Neither does kolk.
func TestATreeThatGitRefusesToRemoveStays(t *testing.T) {
	t.Parallel()
	for _, does := range []string{"git worktree lock .", "echo 'gitdir: /nowhere' > .git; touch -t 202001010000 .git", "rm .git", "rm .git; git init -q"} {
		o := newOwnTree(t)
		o.does(t, "mkdir mod; echo new > mod/x.txt; chmod 555 mod; "+does)
		t.Cleanup(func() { openFolders(o.dir) })
		o.iso.Release(context.Background(), o.repo, o.dir)
		if got := read(t, filepath.Join(o.dir, "mod", "x.txt")); got != "new\n" {
			t.Errorf("%s: mod/x.txt holds %q", does, got)
		}
	}
}

func TestOnlyFoldersInATreeAreNamed(t *testing.T) {
	t.Parallel()
	shut := filepath.Join(t.TempDir(), "theirs")
	if err := os.Mkdir(shut, 0); err != nil {
		t.Fatal(err)
	}
	for _, tree := range []string{shut, filepath.Join(t.TempDir(), "gone")} {
		if closed := openFolders(tree); closed != nil {
			t.Errorf("%q is closed", closed)
		}
	}
}
