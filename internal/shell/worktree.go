package shell

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

// The git plumbing under plan 36: a subagent that writes files gets a worktree
// of its own, seeded with what the user has not committed, and what it did
// there comes back as a patch and lands in the user's tree. Everything here
// runs git; nothing here decides. The engine decides, through a port, and
// never sees a process.
//
// Two promises hold throughout. The user's index, branch, stash stack and
// reflog are never touched: a patch is taken through a throwaway index file,
// and applied to the working tree alone. And nothing is forced: a patch that
// does not fit is refused with git's own words, which name the file.

// worktreeDeadline bounds one git call. Adding a worktree checks out a whole
// tree, which on a large repository is the slowest thing here.
const worktreeDeadline = 2 * time.Minute

// seedRef is where a task's tree started: the person's HEAD, with what was not
// committed on top. Git keeps what is under refs/worktree to the worktree it was
// written in.
const seedRef = "refs/worktree/kolk/seed"

// gitIdentity lets the seed commit happen on a machine where git has no
// user.name; it is kolk's commit in kolk's worktree, never the user's.
var gitIdentity = []string{
	"GIT_AUTHOR_NAME=kolk", "GIT_AUTHOR_EMAIL=kolk@localhost",
	"GIT_COMMITTER_NAME=kolk", "GIT_COMMITTER_EMAIL=kolk@localhost",
}

// OwnGitSettings are what git does for kolk whatever the person has set. Their
// settings are for the commits they make: a signature asks for a passphrase, and a
// hook does its work, when they commit and not when kolk notes down a tree. A tree
// with other line endings than theirs is noted down all the same. The order in which
// they read a diff comes from a file, and without that file git compares nothing. An
// index in two parts leaves one of them in their repository when kolk removes its own.
// And git tidies up a repository after a commit of theirs, not after one that they do not
// see: it goes on behind the session, and what kolk has noted down is rubbish to it.
var OwnGitSettings = [][2]string{
	{"commit.gpgSign", "false"},
	{"core.hooksPath", "/dev/null"},
	{"core.safecrlf", "false"},
	{"core.splitIndex", "false"},
	{"diff.orderFile", "/dev/null"},
	{"gc.auto", "0"},
	{"maintenance.auto", "false"},
}

// git runs one git command in dir with stdin, returning stdout, and on failure
// an error carrying git's stderr trimmed to one line group. extra is appended
// to the environment.
func git(ctx context.Context, dir string, stdin []byte, extra []string, args ...string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(ctx, worktreeDeadline)
	defer cancel()
	argv := []string{"-C", dir}
	for _, setting := range OwnGitSettings {
		argv = append(argv, "-c", setting[0]+"="+setting[1])
	}
	cmd := exec.CommandContext(ctx, "git", append(argv, args...)...)
	stopsAsAGroup(cmd)
	// It is about the tree at dir, wherever git started kolk itself.
	cmd.Env = append(withoutGitPlace(inheritedEnv(dir, nil)), extra...)
	if stdin != nil {
		cmd.Stdin = bytes.NewReader(stdin)
	}
	var out, errOut bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errOut
	if err := cmd.Run(); err != nil {
		if ctx.Err() != nil {
			return nil, fmt.Errorf("git %s: did not finish within %s", args[0], worktreeDeadline)
		}
		msg := strings.TrimSpace(errOut.String())
		if msg == "" {
			msg = err.Error()
		}
		return nil, fmt.Errorf("git %s: %s", args[0], msg)
	}
	return out.Bytes(), nil
}

// ObjectDir is where the repository that dir is in has its objects. For a linked
// worktree that is the repository it was made from.
func ObjectDir(ctx context.Context, dir string) (string, error) {
	return gitPath(ctx, dir, "objects")
}

// gitPath is where git keeps something for the repository, or the worktree, at dir.
func gitPath(ctx context.Context, dir, what string) (string, error) {
	out, err := git(ctx, dir, nil, nil, "rev-parse", "--git-path", what)
	if err != nil {
		return "", err
	}
	path := strings.TrimSuffix(string(out), "\n")
	if !filepath.IsAbs(path) {
		path = filepath.Join(dir, path)
	}
	return path, nil
}

// TreePatch is the difference between a working tree and its HEAD — staged,
// unstaged and untracked, as one binary patch — with the ignored files and the
// repositories inside it left out. It stages nothing: the tree is added to a
// throwaway index that is deleted before this returns, so the user's own index
// is exactly as it was.
//
// A repository with no commit has no HEAD to differ from, and a plain
// directory has nothing at all; both are errors, and the caller's answer to
// either is to not isolate.
func TreePatch(ctx context.Context, dir string) ([]byte, error) {
	taken, err := takeTree(ctx, dir, "HEAD", "")
	return taken.patch, err
}

// treeWork is a working tree against one of its commits.
type treeWork struct {
	patch []byte
	// ignored and nested are what the patch cannot have: what git ignores, and the
	// folders it takes for repositories of their own.
	ignored, nested []string
	// files are what the patch changes, writes or deletes that is a plain file, before or
	// after it. others are links and submodules.
	files, others []string
}

// takeTree reads a working tree through an index that begins as base. One that
// began empty would leave out the tracked files that an ignore rule covers, and
// the patch would delete them. With own the files are taken byte for byte, as base
// has them then.
func takeTree(ctx context.Context, dir, base string, own ownBytes) (treeWork, error) {
	var env []string
	if own != "" {
		env = own.env()
	}
	index, err := newOwnIndex(dir, env)
	if err != nil {
		return treeWork{}, err
	}
	defer index.remove()
	run := func(args ...string) []byte { return index.git(ctx, nil, args...) }
	var taken treeWork
	run("read-tree", base)
	sparse := isSparse(ctx, dir)
	if sparse && index.err == nil {
		// The files that a sparse checkout leaves out are not on disk, and not deleted.
		var known []byte
		known, index.err = git(ctx, dir, nil, nil, "ls-files", "-t", "-z")
		index.git(ctx, leftOut(run("ls-files", "--deleted", "-z"), known), "update-index", "--skip-worktree", "-z", "--stdin")
	}
	add := addAll(sparse)
	// Git lists a file by its name, and a repository it will not look into by the
	// folder's, with a slash.
	for _, name := range zeroTerminated(run("ls-files", "--others", "--exclude-standard", "-z")) {
		if folder, is := strings.CutSuffix(name, "/"); is {
			taken.nested = append(taken.nested, folder)
			add = append(add, ":(exclude,literal)"+folder)
		}
	}
	// A submodule is a commit to git, whatever its folder holds.
	for _, entry := range zeroTerminated(run("ls-files", "--stage", "-z")) {
		if _, name, _ := strings.Cut(entry, "\t"); strings.HasPrefix(entry, "160000 ") {
			if inside, _ := os.ReadDir(filepath.Join(dir, name)); len(inside) > 0 {
				taken.nested = append(taken.nested, name)
			}
		}
	}
	run(add...)
	if own != "" {
		index.takeBytes(ctx)
	}
	taken.ignored = zeroTerminated(run("ls-files", "--others", "--ignored", "--exclude-standard", "--directory", "--no-empty-directory", "-z"))
	// Not "git diff", which is for reading: it writes what the person has set for that,
	// names without their a/ and b/ or a text converted from the file, and git apply
	// takes some of those for changes to other files.
	taken.patch = run("diff-index", "--cached", "--patch", "--binary", "--find-renames", "--no-color", "--no-ext-diff", "--no-textconv", base, "--")
	// Each entry is ":<mode before> <mode after> …" and then the name.
	changed := zeroTerminated(run("diff-index", "--cached", "--raw", "-z", base, "--"))
	for i := 0; i+1 < len(changed); i += 2 {
		before, after, _ := strings.Cut(strings.TrimPrefix(changed[i], ":"), " ")
		if isPlain(before) || before == "000000" && isPlain(after) {
			taken.files = append(taken.files, changed[i+1])
		} else {
			taken.others = append(taken.others, changed[i+1])
		}
	}
	return taken, index.err
}

// isPlain is whether a mode of git's, first in s, is that of a file with a text.
func isPlain(s string) bool { return strings.HasPrefix(s, "100") }

// addAll adds every change of a tree. In a sparse checkout git refuses a file outside
// of what is checked out, unless it is told that the file is meant.
func addAll(sparse bool) []string {
	if sparse {
		return []string{"add", "--sparse", "-A", "--", "."}
	}
	return []string{"add", "-A", "--", "."}
}

// isSparse is whether only a part of the files is checked out in dir. Each worktree has
// its own answer.
func isSparse(ctx context.Context, dir string) bool {
	out, err := git(ctx, dir, nil, nil, "config", "--type=bool", "--get", "core.sparseCheckout")
	return err == nil && strings.TrimSpace(string(out)) == "true"
}

// leftOut is which of the files that are not on disk a sparse checkout leaves out, by
// what the tree's own index knows of them. The others were deleted.
func leftOut(missing, known []byte) []byte {
	out := map[string]bool{}
	for _, entry := range zeroTerminated(known) {
		if name, is := strings.CutPrefix(entry, "S "); is {
			out[name] = true
		}
	}
	var names []byte
	for _, name := range zeroTerminated(missing) {
		if out[name] {
			names = append(append(names, name...), 0)
		}
	}
	return names
}

func zeroTerminated(out []byte) []string {
	return strings.FieldsFunc(string(out), func(r rune) bool { return r == 0 })
}

// ApplyPatch applies a patch from TreePatch to a working tree, and only the
// working tree: the index is not staged, so what lands looks to the user like
// an edit they have not yet added. An empty patch is nothing to do. A patch
// that does not fit is refused as a whole — git applies none of it — with the
// file named in the error.
func ApplyPatch(ctx context.Context, dir string, patch []byte) error {
	if len(bytes.TrimSpace(patch)) == 0 {
		return nil
	}
	_, err := git(ctx, dir, patch, nil, "apply", "--whitespace=nowarn", "--binary", "-")
	return err
}

// AddWorktree checks out a detached worktree of repo's HEAD at dir, applies
// the seed patch and commits it there, so that what the worktree is compared
// with later has the seed in it, and only the work is a difference. The commit
// is on a detached HEAD in the worktree alone; no branch of the user's moves.
// The files that git converts then get the bytes they have in repo.
//
// dir must not exist. A failure after the checkout removes what was made:
// a half-seeded worktree is worse than none, because a subagent in it would
// not see what the user sees.
func AddWorktree(ctx context.Context, repo, dir string, seed []byte) error {
	if _, err := os.Stat(dir); err == nil {
		return fmt.Errorf("worktree %s already exists", dir)
	}
	if err := os.MkdirAll(filepath.Dir(dir), 0o750); err != nil {
		return err
	}
	if _, err := git(ctx, repo, nil, nil, "worktree", "add", "--detach", "--quiet", dir, "HEAD"); err != nil {
		return err
	}
	err := seedWorktree(ctx, repo, dir, seed)
	if err == nil {
		err = noteStart(ctx, repo, dir)
	}
	if err != nil {
		_ = RemoveWorktree(ctx, repo, dir)
		return err
	}
	return nil
}

func seedWorktree(ctx context.Context, repo, dir string, seed []byte) error {
	if err := ApplyPatch(ctx, dir, seed); err != nil {
		return fmt.Errorf("seeding the worktree: %w", err)
	}
	// Before git adds the files: it takes one of another size than it knows for changed.
	given, err := giveBytes(ctx, repo, dir)
	if err != nil {
		return fmt.Errorf("seeding the worktree: %w", err)
	}
	seeded := len(bytes.TrimSpace(seed)) > 0
	if seeded || given {
		if _, err := git(ctx, dir, nil, nil, addAll(isSparse(ctx, dir))...); err != nil {
			return err
		}
	}
	if !seeded {
		return markSeed(ctx, dir)
	}
	if _, err := git(ctx, dir, nil, gitIdentity, "commit", "--quiet", "--allow-empty",
		"-m", "kolk: the user's uncommitted tree, as this task found it"); err != nil {
		return err
	}
	return markSeed(ctx, dir)
}

// markSeed notes where the task starts from. HEAD does not say it for long: the
// task may commit.
func markSeed(ctx context.Context, dir string) error {
	_, err := git(ctx, dir, nil, nil, "update-ref", seedRef, "HEAD")
	return err
}

// RemoveWorktree deletes a worktree and its registration in repo. Force is
// deliberate: the worktree's work has either landed or been kept as a patch
// by the time this runs, and a dirty worktree left behind is a leak. A
// directory that is already gone is pruned rather than reported.
//
// Git refuses some, one that a person has locked for example, and those stay. Others it
// begins to remove, stops at the first thing that it may not, and has forgotten by then:
// the rest of such a tree goes too.
func RemoveWorktree(ctx context.Context, repo, dir string) error {
	if _, err := os.Stat(dir); errors.Is(err, os.ErrNotExist) {
		_, err := git(ctx, repo, nil, nil, "worktree", "prune")
		return err
	}
	link, _ := os.ReadFile(filepath.Join(dir, ".git"))
	its, _ := strings.CutPrefix(strings.TrimSpace(string(link)), "gitdir: ")
	if !filepath.IsAbs(its) {
		its = filepath.Join(RealPath(dir), its)
	}
	known := func() bool { _, err := os.Stat(its); return err == nil }
	was := known()
	_, err := git(ctx, repo, nil, nil, "worktree", "remove", "--force", dir)
	if err != nil && was && !known() {
		return os.RemoveAll(dir)
	}
	return err
}
