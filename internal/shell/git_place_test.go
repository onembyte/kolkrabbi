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

// startedByGit is kolk in a repository, started by git: by a hook of a commit that is
// being made, or by an alias. The tests that use it are not parallel, because it is the
// environment and the folder of the whole process.
func startedByGit(t *testing.T, repo string, variables map[string]string) {
	t.Helper()
	t.Chdir(repo)
	for name, value := range variables {
		t.Setenv(name, value)
	}
}

func hookOf(repo string) map[string]map[string]string {
	return map[string]map[string]string{
		"a hook":                    {"GIT_INDEX_FILE": ".git/index", "GIT_PREFIX": ""},
		"a hook of commit --all":    {"GIT_INDEX_FILE": filepath.Join(repo, ".git", "index")},
		"a hook in a worktree":      {"GIT_DIR": filepath.Join(repo, ".git"), "GIT_INDEX_FILE": filepath.Join(repo, ".git", "index")},
		"an alias with --work-tree": {"GIT_DIR": filepath.Join(repo, ".git"), "GIT_WORK_TREE": repo},
	}
}

// With GIT_DIR in the environment, the commit that a task's tree starts from was made on
// the person's branch; with GIT_INDEX_FILE, what they had not staged was staged.
func TestATreeOfATaskLeavesTheRepositoryKolkWasStartedInAlone(t *testing.T) {
	base, _ := testRepo(t)
	for name := range hookOf(base) {
		t.Run(name, func(t *testing.T) {
			repo, git := testRepo(t)
			write(t, filepath.Join(repo, "a.txt"), "changed\n")
			write(t, filepath.Join(repo, "staged.txt"), "staged\n")
			git("add", "staged.txt")
			write(t, filepath.Join(repo, "untracked.txt"), "untracked\n")
			status, head := git("status", "--porcelain"), git("rev-parse", "HEAD")

			var landed Landing
			t.Run("run", func(t *testing.T) {
				startedByGit(t, repo, hookOf(repo)[name])
				o := ownTree{repo: repo, iso: NewWorktreeIsolator(filepath.Join(t.TempDir(), "trees"))}
				o.isolate(t)
				if got := read(t, filepath.Join(o.dir, "untracked.txt")); got != "untracked\n" {
					t.Errorf("the task's tree has %q", got)
				}
				// What the task runs is about its tree too.
				result, err := New().Run(context.Background(), Cmd{Dir: o.dir,
					Command: "echo new > new.txt && git add new.txt && git -c user.name=t -c user.email=t@t commit -qm mine && git status --porcelain"})
				if err != nil || !result.OK() || result.Output != "" {
					t.Errorf("in the task's tree: %q %s %v", result.Output, result.Failure, err)
				}
				if landed, err = o.iso.Land(context.Background(), repo, o.dir, nil); err != nil {
					t.Error(err)
				}
				o.iso.Release(context.Background(), repo, o.dir)
			})
			if landed.Commits != 1 || read(t, filepath.Join(repo, "new.txt")) != "new\n" {
				t.Errorf("landed %+v, new.txt is %q", landed, read(t, filepath.Join(repo, "new.txt")))
			}
			if now := git("rev-parse", "HEAD"); now != head {
				t.Errorf("the person's branch has %s", git("log", "--oneline"))
			}
			if now := git("status", "--porcelain"); now != status+"?? new.txt\n" && now != strings.Replace(status, "?? untracked", "?? new.txt\n?? untracked", 1) {
				t.Errorf("the person's status was %q and is %q", status, now)
			}
		})
	}
}

// A child is told what git said of the repository it works in, and nothing of another. A
// hook that asks for a commit message needs the first: the commit has an index of its own.
func TestAChildIsToldOnlyAboutItsOwnRepository(t *testing.T) {
	repo, git := testRepo(t)
	write(t, filepath.Join(repo, "sub", "s.txt"), "s\n")
	tree := filepath.Join(t.TempDir(), "tree")
	git("worktree", "add", "-q", "--detach", tree)
	plain := t.TempDir()
	startedByGit(t, repo, map[string]string{"GIT_DIR": filepath.Join(repo, ".git"), "GIT_INDEX_FILE": "x", "GIT_EDITOR": "ed"})
	const ask = `for v in GIT_DIR GIT_INDEX_FILE GIT_EDITOR; do eval "echo $v=\$$v"; done`
	ways := map[string]func(dir string) string{
		"a command": func(dir string) string {
			result, err := New().Run(context.Background(), Cmd{Command: ask, Dir: dir})
			if err != nil {
				t.Fatal(err)
			}
			return result.Output
		},
		"a run": func(dir string) string {
			var out strings.Builder
			if err := RunLinesWithOptions(context.Background(), "sh", []string{"-c", ask}, nil, func(line []byte) error {
				out.Write(line)
				out.WriteByte('\n')
				return nil
			}, ProcessOptions{Dir: dir}); err != nil {
				t.Fatal(err)
			}
			return out.String()
		},
		"a process that stays": func(dir string) string {
			process, err := StartLinesProcessWithOptions(context.Background(), "sh", []string{"-c", ask}, ProcessOptions{Dir: dir})
			if err != nil {
				t.Fatal(err)
			}
			defer func() { _ = process.Close() }()
			var out strings.Builder
			for {
				line, err := process.Next(context.Background())
				if err != nil {
					return out.String()
				}
				out.Write(line)
				out.WriteByte('\n')
			}
		},
	}
	told := "GIT_DIR=" + filepath.Join(repo, ".git") + "\nGIT_INDEX_FILE=x\nGIT_EDITOR=ed\n"
	for way, run := range ways {
		for dir, want := range map[string]string{
			"": told, repo: told, filepath.Join(repo, "sub"): told,
			tree: "GIT_DIR=\nGIT_INDEX_FILE=\nGIT_EDITOR=ed\n", plain: "GIT_DIR=\nGIT_INDEX_FILE=\nGIT_EDITOR=ed\n",
		} {
			if got := run(dir); got != want {
				t.Errorf("%s in %q is told %q", way, dir, got)
			}
		}
	}
	// Who names a repository names all of it.
	result, err := New().Run(context.Background(), Cmd{Command: ask, Dir: repo, Env: []string{"GIT_DIR=other"}})
	if err != nil || result.Output != "GIT_DIR=other\nGIT_INDEX_FILE=\nGIT_EDITOR=ed\n" {
		t.Errorf("with a repository of its own it is told %q, %v", result.Output, err)
	}
	t.Chdir(tree)
	if in, out := ways["a command"](tree), ways["a command"](plain); in != told || out == told {
		t.Errorf("started in a worktree, it is told %q there and %q elsewhere", in, out)
	}
	// Outside of any repository, somebody set these by hand, for the files of their home.
	inside := filepath.Join(plain, "sub")
	if err := os.Mkdir(inside, 0o750); err != nil {
		t.Fatal(err)
	}
	t.Chdir(plain)
	if got := ways["a command"](inside); got != told {
		t.Errorf("outside of any repository it is told %q", got)
	}
}

// Git says itself which of its variables belong to one repository.
func TestTheVariablesOfOneRepositoryAreThoseThatGitNames(t *testing.T) {
	t.Parallel()
	out, err := exec.Command("git", "rev-parse", "--local-env-vars").Output()
	if err != nil {
		t.Skip("git is not installed")
	}
	// These two are settings that somebody gave for this run.
	settings := []string{"GIT_CONFIG_PARAMETERS", "GIT_CONFIG_COUNT"}
	for _, name := range strings.Fields(string(out)) {
		if !slices.Contains(gitPlace, name) && !slices.Contains(settings, name) {
			t.Errorf("%s is not among them", name)
		}
	}
}
