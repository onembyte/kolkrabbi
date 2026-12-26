package shell

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// ownTree is a project, and the tree a task was given in it.
type ownTree struct {
	repo, dir string
	iso       WorktreeIsolator
}

func newOwnTree(t *testing.T) ownTree {
	t.Helper()
	repo, git := testRepo(t)
	write(t, filepath.Join(repo, ".gitignore"), "build/\n.env\n*.log\nkept.log\n")
	write(t, filepath.Join(repo, "kept.log"), "tracked all the same\n")
	write(t, filepath.Join(repo, "sub", "s.txt"), "s\n")
	git("add", "-A")
	git("add", "-f", "kept.log")
	git("commit", "-q", "-m", "two")
	write(t, filepath.Join(repo, "a.txt"), "not committed yet\n")
	o := ownTree{repo: repo, iso: NewWorktreeIsolator(filepath.Join(t.TempDir(), "trees"))}
	o.isolate(t)
	return o
}

func (o *ownTree) isolate(t *testing.T) {
	t.Helper()
	dir, err := o.iso.Isolate(context.Background(), o.repo, "t_one")
	if err != nil {
		t.Fatal(err)
	}
	o.dir = dir
}

// does is what the task did in its tree.
func (o ownTree) does(t *testing.T, script string) {
	t.Helper()
	cmd := exec.Command("sh", "-ec", script)
	cmd.Dir = o.dir
	cmd.Env = append(os.Environ(), "GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@t", "GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@t",
		"GIT_CONFIG_COUNT=1", "GIT_CONFIG_KEY_0=protocol.file.allow", "GIT_CONFIG_VALUE_0=always")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("%s: %v\n%s", script, err, out)
	}
}

// Whatever a task did in its own tree is brought over, or it is named.
func TestNothingATaskDidIsLostWithoutAWord(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct {
		does  string
		lands map[string]string
		want  Landing
		stays bool
	}{
		"nothing": {"true", nil, Landing{}, false},
		"changes": {"echo new > new.txt; echo changed > a.txt; rm sub/s.txt",
			map[string]string{"new.txt": "new\n", "a.txt": "changed\n", "sub/s.txt": "<missing>"}, Landing{}, false},
		"commits": {"echo new > new.txt; git add new.txt; git commit -qm one; echo changed > a.txt; git commit -qam two",
			map[string]string{"new.txt": "new\n", "a.txt": "changed\n"}, Landing{Commits: 2}, false},
		"commits a part": {"echo new > new.txt; git add new.txt; git commit -qm one; echo more > more.txt",
			map[string]string{"new.txt": "new\n", "more.txt": "more\n"}, Landing{Commits: 1}, false},
		"commits on a branch": {"git checkout -qb theirs; echo new > new.txt; git add new.txt; git commit -qm one",
			map[string]string{"new.txt": "new\n"}, Landing{Commits: 1}, false},
		"commits, and goes back": {"echo new > new.txt; git add new.txt; git commit -qm one; git reset -q --hard HEAD~1",
			map[string]string{"new.txt": "<missing>", "a.txt": "not committed yet\n"}, Landing{}, false},
		"what git ignores": {"echo KEY=1 > .env; mkdir -p build/deep; echo b > build/deep/b; echo l > sub/x.log; echo new > new.txt",
			map[string]string{"new.txt": "new\n", ".env": "<missing>"}, Landing{Ignored: []string{".env", "build/", "sub/x.log"}}, false},
		"what it had git ignore": {"echo 'new.txt' >> .gitignore; echo new > new.txt",
			map[string]string{"new.txt": "<missing>"}, Landing{Ignored: []string{"new.txt"}}, false},
		"an empty ignored folder": {"mkdir -p build/out", nil, Landing{}, false},
		"a tracked file that a rule covers": {"echo changed > kept.log",
			map[string]string{"kept.log": "changed\n"}, Landing{}, false},
		"a repository without a commit": {"echo new > new.txt; mkdir app; git init -q app; echo code > app/main.go",
			map[string]string{"new.txt": "new\n", "app": "<missing>"}, Landing{Nested: []string{"app"}}, true},
		"a repository with a commit": {"echo new > new.txt; mkdir -p 'in/my [app]'; cd 'in/my [app]'; git init -q; echo code > main.go; git add .; git commit -qm first",
			map[string]string{"new.txt": "new\n", "in/my [app]": "<missing>"}, Landing{Nested: []string{"in/my [app]"}}, true},
		"a repository with the name of a pattern": {"mkdir '[xy]'; git init -q '[xy]'; echo new > x",
			map[string]string{"x": "new\n"}, Landing{Nested: []string{"[xy]"}}, true},
		"a file it has git track no longer": {"git rm -q --cached kept.log; git commit -qm one",
			map[string]string{"kept.log": "tracked all the same\n"}, Landing{Commits: 1}, false},
		"a repository where the project has files": {"git init -q sub; echo more > sub/more.txt",
			map[string]string{"sub/more.txt": "more\n"}, Landing{}, false},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			o := newOwnTree(t)
			o.does(t, c.does)
			if c.stays {
				c.want.Tree = o.dir
			}
			got, err := o.iso.Land(context.Background(), o.repo, o.dir, nil)
			if err != nil {
				t.Fatal(err)
			}
			if got.Commits != c.want.Commits || !slices.Equal(got.Ignored, c.want.Ignored) || !slices.Equal(got.Nested, c.want.Nested) || got.Tree != c.want.Tree {
				t.Errorf("landing %+v, want %+v", got, c.want)
			}
			for file, want := range c.lands {
				got := read(t, filepath.Join(o.repo, file))
				if _, err := os.Stat(filepath.Join(o.repo, file)); err == nil && want == "<missing>" || got != want {
					t.Errorf("%s holds %q, want %q", file, got, want)
				}
			}
			if read(t, filepath.Join(o.repo, "kept.log")) == "<missing>" {
				t.Error("a tracked file of the person's is gone")
			}
		})
	}
}

// With nothing uncommitted there is no commit of kolk's to begin with.
func TestATaskCommitsInATreeOfACleanProject(t *testing.T) {
	t.Parallel()
	repo, _ := testRepo(t)
	o := ownTree{repo: repo, iso: NewWorktreeIsolator(filepath.Join(t.TempDir(), "trees"))}
	o.isolate(t)
	o.does(t, "echo new > new.txt; git add new.txt; git commit -qm one")
	if got, err := o.iso.Land(context.Background(), o.repo, o.dir, nil); err != nil || got.Commits != 1 || got.Tree != "" {
		t.Errorf("landing %+v, %v", got, err)
	}
	if read(t, filepath.Join(o.repo, "new.txt")) != "new\n" {
		t.Error("new.txt did not arrive")
	}
}

// The tree has every file that git tracks, also one that a rule would leave out.
func TestATreeHasTheTrackedFilesThatARuleCovers(t *testing.T) {
	t.Parallel()
	o := newOwnTree(t)
	if got := read(t, filepath.Join(o.dir, "kept.log")); got != "tracked all the same\n" {
		t.Errorf("kept.log in the tree: %q", got)
	}
}

// A repository of the person's inside the project does not stop a task from getting a
// tree, and is not in it.
func TestAProjectWithARepositoryInsideIt(t *testing.T) {
	t.Parallel()
	o := newOwnTree(t)
	o.iso.Release(context.Background(), o.repo, o.dir)
	for _, script := range []string{"mkdir empty; git init -q empty; echo e > empty/e.txt", "mkdir full; cd full; git init -q; echo f > f.txt; git add .; git commit -qm f"} {
		ownTree{dir: o.repo}.does(t, script)
	}
	o.isolate(t)
	for _, name := range []string{"empty", "full"} {
		if _, err := os.Stat(filepath.Join(o.dir, name)); !os.IsNotExist(err) {
			t.Errorf("%s is in the tree: %v", name, err)
		}
	}
	o.does(t, "echo new > new.txt")
	if got, err := o.iso.Land(context.Background(), o.repo, o.dir, nil); err != nil || got.Tree != "" || len(got.Nested) != 0 {
		t.Errorf("landing %+v, %v", got, err)
	}
	if read(t, filepath.Join(o.repo, "new.txt")) != "new\n" || read(t, filepath.Join(o.repo, "full", "f.txt")) != "f\n" {
		t.Error("the project is not what it was, and the new file")
	}
}

// Git does not look into a submodule, so what a task puts in one is not in the patch.
func TestWorkInASubmoduleIsNamed(t *testing.T) {
	t.Parallel()
	o := newOwnTree(t)
	o.iso.Release(context.Background(), o.repo, o.dir)
	library, _ := testRepo(t)
	ownTree{dir: o.repo}.does(t, "git submodule --quiet add '"+library+"' lib; git commit -qm lib -- lib .gitmodules")
	o.isolate(t)
	if got, err := o.iso.Land(context.Background(), o.repo, o.dir, nil); err != nil || got.Tree != "" || len(got.Nested) != 0 {
		t.Errorf("a submodule nobody touched: landing %+v, %v", got, err)
	}
	o.does(t, "echo new > lib/new.txt")
	if got, err := o.iso.Land(context.Background(), o.repo, o.dir, nil); err != nil || got.Tree != o.dir || !slices.Equal(got.Nested, []string{"lib"}) {
		t.Errorf("a file in the submodule: landing %+v, %v", got, err)
	}
	if read(t, filepath.Join(o.repo, "lib", "a.txt")) != "a\n" {
		t.Error("the person's submodule was changed")
	}
}

// Work that cannot be read out of its tree is still in it.
func TestATreeThatCannotBeReadStays(t *testing.T) {
	t.Parallel()
	for name, does := range map[string]string{
		"no repository any more":     "echo new > new.txt; rm .git",
		"another repository":         "echo new > new.txt; rm .git; git init -q",
		"another one, with a commit": "echo new > new.txt; rm .git; git init -q; git add new.txt; git commit -qm mine",
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			o := newOwnTree(t)
			o.does(t, does)
			got, err := o.iso.Land(context.Background(), o.repo, o.dir, nil)
			if err == nil || !strings.Contains(err.Error(), o.dir) || got.Tree != o.dir {
				t.Errorf("landing %+v, %v; want a refusal that says the work is in %s", got, err, o.dir)
			}
			if read(t, filepath.Join(o.repo, "new.txt")) != "<missing>" || read(t, filepath.Join(o.repo, "a.txt")) != "not committed yet\n" {
				t.Error("something was brought over all the same")
			}
		})
	}
}

// A refused patch is kept as a file. What was never in the patch is named all the same.
func TestARefusedPatchStillNamesTheRest(t *testing.T) {
	t.Parallel()
	o := newOwnTree(t)
	o.does(t, "echo theirs > a.txt; echo KEY=1 > .env; mkdir app; git init -q app; echo code > app/main.go")
	write(t, filepath.Join(o.repo, "a.txt"), "moved on\n")
	got, err := o.iso.Land(context.Background(), o.repo, o.dir, nil)
	if err == nil || !strings.Contains(err.Error(), "kept at ") {
		t.Errorf("landing: %v, want a refusal with the patch kept", err)
	}
	if got.Tree != o.dir || !slices.Equal(got.Nested, []string{"app"}) || !slices.Equal(got.Ignored, []string{".env"}) {
		t.Errorf("landing %+v", got)
	}
}

// A tree that an earlier kolk made and a pause kept does not know where it started.
func TestAResumedTreeOfAnEarlierVersionLands(t *testing.T) {
	t.Parallel()
	o := newOwnTree(t)
	o.does(t, "git update-ref -d "+seedRef+"; echo new > new.txt")
	if err := o.iso.Resume(context.Background(), o.repo, "t_one", o.dir); err != nil {
		t.Fatal(err)
	}
	o.does(t, "git add new.txt; git commit -qm one")
	// Resumed twice: where it started is known by now, and stays.
	if err := o.iso.Resume(context.Background(), o.repo, "t_one", o.dir); err != nil {
		t.Fatal(err)
	}
	if got, err := o.iso.Land(context.Background(), o.repo, o.dir, nil); err != nil || got.Commits != 1 {
		t.Errorf("landing %+v, %v", got, err)
	}
	if read(t, filepath.Join(o.repo, "new.txt")) != "new\n" {
		t.Error("new.txt did not arrive")
	}
}

// Two trees at a time do not share the place where they started, and the project is
// left without a ref of kolk's.
func TestWhereATreeStartedIsItsOwn(t *testing.T) {
	t.Parallel()
	o := newOwnTree(t)
	other, err := o.iso.Isolate(context.Background(), o.repo, "t_two")
	if err != nil {
		t.Fatal(err)
	}
	o.does(t, "echo new > new.txt; git add new.txt; git commit -qm one")
	ownTree{dir: other}.does(t, "echo other > other.txt")
	for _, dir := range []string{o.dir, other} {
		if _, err := o.iso.Land(context.Background(), o.repo, dir, nil); err != nil {
			t.Fatal(err)
		}
		o.iso.Release(context.Background(), o.repo, dir)
	}
	if read(t, filepath.Join(o.repo, "new.txt")) != "new\n" || read(t, filepath.Join(o.repo, "other.txt")) != "other\n" {
		t.Error("the work of one of them did not arrive")
	}
	out, err := exec.Command("git", "-C", o.repo, "for-each-ref", "--format=%(refname)").CombinedOutput()
	if err != nil || strings.TrimSpace(string(out)) != "refs/heads/trunk" {
		t.Errorf("refs in the project: %q, %v", out, err)
	}
}
