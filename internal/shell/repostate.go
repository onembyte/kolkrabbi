package shell

import (
	"context"
	"strings"
	"time"
)

// RepoState is what source control says about a working tree: the branch
// and how many paths differ from HEAD (staged, unstaged and untracked). ok is
// false where git is absent, the directory is not a repository, or git did
// not answer within the deadline — a view that asks this per card must never
// hang on one of them.
func RepoState(ctx context.Context, dir string) (branch string, dirty int, ok bool) {
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	// Asked in the background: git status would write what it found into the person's
	// index, and hold its lock while they use git themselves.
	run := func(args ...string) (string, bool) {
		out, err := git(ctx, dir, nil, []string{"GIT_OPTIONAL_LOCKS=0"}, args...)
		return string(out), err == nil
	}
	head, ok := run("rev-parse", "--abbrev-ref", "HEAD")
	if !ok {
		return "", 0, false
	}
	status, ok := run("status", "--porcelain", "--untracked-files=normal")
	if !ok {
		return "", 0, false
	}
	branch = strings.TrimSpace(head)
	for _, line := range strings.Split(status, "\n") {
		if strings.TrimSpace(line) != "" {
			dirty++
		}
	}
	return branch, dirty, true
}
