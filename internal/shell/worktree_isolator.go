package shell

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// WorktreeIsolator is the engine's Isolator (plan 36) over the git plumbing
// in this file's neighbour: a detached worktree per task under one store
// directory, outside every project. It holds no state but the store; every
// answer comes from git at the time of asking.
type WorktreeIsolator struct {
	store string
}

// NewWorktreeIsolator makes an isolator whose trees live under store, which
// need not exist yet.
func NewWorktreeIsolator(store string) WorktreeIsolator {
	return WorktreeIsolator{store: store}
}

// Isolate makes a tree for one task, seeded with root's uncommitted state,
// and returns it. A root that is not a repository, or has no commit to
// branch from, is refused with a reason the status row can show; the caller
// then runs the task in the shared tree.
func (w WorktreeIsolator) Isolate(ctx context.Context, root, name string) (string, error) {
	if _, _, ok := RepoState(ctx, root); !ok {
		return "", errors.New("not a git repository, or git is not installed")
	}
	seed, err := TreePatch(ctx, root)
	if err != nil {
		return "", err
	}
	dir := filepath.Join(w.store, name)
	if err := AddWorktree(ctx, root, dir, seed); err != nil {
		return "", err
	}
	return dir, nil
}

// Resume admits only the saved task's exact directory, still registered in
// this repository. Resolving the store permits normal platform aliases (such
// as /var on macOS), but replacing the task directory with a symlink does not.
func (w WorktreeIsolator) Resume(ctx context.Context, root, name, dir string) error {
	if name == "" || name == "." || filepath.Base(name) != name {
		return errors.New("invalid saved worktree identity")
	}
	store, err := filepath.EvalSymlinks(w.store)
	if err != nil {
		return fmt.Errorf("saved worktree store: %w", err)
	}
	store, err = filepath.Abs(store)
	if err != nil {
		return err
	}
	info, err := os.Lstat(dir)
	if err != nil || !info.IsDir() {
		return fmt.Errorf("saved worktree %s is missing or replaced", dir)
	}
	actual, err := filepath.EvalSymlinks(dir)
	if err != nil {
		return err
	}
	actual, err = filepath.Abs(actual)
	if err != nil || actual != filepath.Join(store, name) {
		return errors.New("saved worktree is outside this task's directory")
	}
	common := func(path string) (string, error) {
		out, err := git(ctx, path, nil, nil, "rev-parse", "--path-format=absolute", "--git-common-dir")
		if err != nil {
			return "", err
		}
		return filepath.EvalSymlinks(strings.TrimSpace(string(out)))
	}
	rootCommon, err := common(root)
	if err != nil {
		return err
	}
	taskCommon, err := common(actual)
	if err != nil || taskCommon != rootCommon {
		return errors.New("saved worktree belongs to a different repository")
	}
	listed, err := git(ctx, root, nil, nil, "worktree", "list", "--porcelain", "-z")
	if err != nil {
		return err
	}
	for _, field := range strings.Split(string(listed), "\x00") {
		if strings.HasPrefix(field, "worktree ") {
			path, err := filepath.EvalSymlinks(strings.TrimPrefix(field, "worktree "))
			if err == nil && path == actual {
				// One that an earlier version made has no mark yet.
				if _, err := git(ctx, dir, nil, nil, "rev-parse", "--verify", "--quiet", seedRef); err != nil {
					return markSeed(ctx, dir)
				}
				return nil
			}
		}
	}
	return errors.New("saved worktree is no longer registered in this project")
}

// Landing is what a task did in its own tree that is not in the person's files the
// way the task left it.
type Landing struct {
	// Commits is how many commits it made. What they changed is brought over; they
	// are not in the person's history.
	Commits int
	// Ignored are the files and folders that git ignores, a folder with a slash at
	// its end. They go with the tree.
	Ignored []string
	// Nested are the folders that git takes for repositories of their own and does
	// not look into.
	Nested []string
	// Closed are the folders that kolk may not look into, with a slash at their end.
	Closed []string
	// Unkept are the links and submodules that it changed, which keep is not asked about.
	Unkept []string
	// Tree is the task's tree when it holds what is nowhere else, and has to stay for
	// that: work of the task, or an ignored file that it moved in.
	Tree string
}

// Land applies what happened in dir to root, committed there or not. A patch
// that does not fit is refused as a whole; the work is kept beside the store as
// a patch file, and the refusal names both the file git stopped at and where the
// work is. Work that is in no patch stays in the tree.
//
// keep is given the files of root that are about to be written or deleted, by their names
// in it, once it is known that all of it fits. When it fails nothing is written. It can
// be nil.
func (w WorktreeIsolator) Land(ctx context.Context, root, dir string, keep func(files []string) error) (Landing, error) {
	closed := openFolders(dir)
	// A tree without its mark is not the one that was made: a task that replaced
	// the repository in it has a HEAD of its own, and nothing to compare with.
	commits, err := git(ctx, dir, nil, nil, "rev-list", "--count", seedRef+"..HEAD")
	var work treeWork
	base, apart := seedRef, func(patch []byte) []patchPart { return []patchPart{{text: patch}} }
	var own ownBytes
	if err == nil {
		own, err = bytesOf(ctx, dir)
	}
	if err == nil {
		if start, err := os.ReadFile(own.start()); err == nil {
			base, apart = strings.TrimSpace(string(start)), func(patch []byte) []patchPart { return own.parts(root, patch) }
		} else {
			own = "" // an earlier version made the tree, with what git makes of the files
		}
		work, err = takeTree(ctx, dir, base, own)
	}
	if err != nil {
		return Landing{Closed: closed, Tree: dir}, fmt.Errorf("%w; the task's work is still in %s", err, dir)
	}
	left := Landing{Ignored: work.ignored, Nested: work.nested, Closed: closed, Unkept: work.others}
	left.Commits, _ = strconv.Atoi(strings.TrimSpace(string(commits)))
	if len(work.nested)+len(closed) > 0 {
		left.Tree = dir
	}
	moved := broughtIn(root, dir)
	before := make([]time.Time, len(moved))
	for i, name := range moved {
		before[i] = written(filepath.Join(root, name))
	}
	err = applyParts(ctx, root, apart(work.patch), func() error {
		if keep == nil || len(work.files) == 0 {
			return nil
		}
		return keep(work.files)
	})
	if err != nil {
		kept := filepath.Join(w.store, filepath.Base(dir)+".patch")
		if writeErr := os.WriteFile(kept, work.patch, 0o600); writeErr != nil {
			left.Tree = dir
			return left, fmt.Errorf("%w; the task's work is still in %s: %w", err, dir, writeErr)
		}
		return left, fmt.Errorf("%w; the task's work is kept at %s", err, kept)
	}
	for i, name := range moved {
		if among(name, work.ignored) {
			left.Tree = dir
			continue
		}
		// It keeps its date in the project, so that an undo can tell that the task did
		// not write it.
		to := filepath.Join(root, name)
		if is := written(to); !is.Equal(before[i]) {
			_ = os.Chtimes(to, time.Time{}, written(filepath.Join(dir, name)))
		}
	}
	return left, nil
}

// Release removes the tree, unless there are files in it that the task moved in from
// elsewhere and that were not brought over: those it returns. The task's own work has
// landed or been kept by the time this runs, or nobody wants it, and a removal that
// fails leaves a directory git will prune on the next add.
func (w WorktreeIsolator) Release(ctx context.Context, root, dir string) (stays []string) {
	openFolders(dir)
	if stays = broughtIn(root, dir); len(stays) == 0 {
		_ = RemoveWorktree(ctx, root, dir)
	}
	return stays
}
