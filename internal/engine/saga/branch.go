package saga

import (
	"context"
	"fmt"
	"strings"

	"github.com/onembyte/kolkrabbi/internal/engine"
	"github.com/onembyte/kolkrabbi/internal/shell"
)

// noBranch is in a mark when the person was on a commit, and on no branch.
const noBranch = "detached"

// allCommitted reports that a chapter has committed its work by itself, and that there is
// nothing to add to that in an index.
func (c commandCheckpointer) allCommitted(repoDir string, mark *ChapterMark, use string) (bool, error) {
	if moved, err := c.HeadMoved(repoDir, mark); err != nil || !moved {
		return false, err
	}
	names, err := c.names(use+"git diff-index --cached -z --name-only --ignore-submodules=none HEAD", repoDir, "commit")
	return err == nil && len(names) == 0, err
}

// makeCommit makes a chapter's commit. When kolk is stopped in the meantime, the commit can
// have been made all the same. Then it counts, because the chapter has passed.
func (c commandCheckpointer) makeCommit(commit, repoDir string) error {
	before, err := c.head(repoDir)
	if err != nil {
		return err
	}
	err = c.mustRun(commit, repoDir, "commit")
	if err == nil || c.ctx.Err() == nil {
		return err
	}
	after, done := c.evenIfStopped()
	defer done()
	if now, readErr := after.head(repoDir); readErr != nil || now == before {
		return err
	}
	return nil
}

// evenIfStopped is for what has to be done when kolk is stopped as well.
func (c commandCheckpointer) evenIfStopped() (commandCheckpointer, context.CancelFunc) {
	ctx, done := context.WithTimeout(context.WithoutCancel(c.ctx), noteTime)
	c.ctx = ctx
	return c, done
}

// isPlace reports that a mark says where the person was. It can be read from a file, and what
// is in there goes into a command.
func (m *ChapterMark) isPlace() bool {
	return (m.Head == noCommitYet || isHex(m.Head)) && (m.Branch == noBranch || strings.HasPrefix(m.Branch, "refs/heads/"))
}

// place says where the person is, in one word to compare: the last commit, their branch,
// what the mark's branch has, and which branches elsewhere have that commit. It is empty when
// the mark was taken there.
func (c commandCheckpointer) place(repoDir string, mark *ChapterMark) (string, error) {
	if !mark.isPlace() {
		return "", nil
	}
	head, err := c.head(repoDir)
	if err != nil {
		return "", err
	}
	branch, err := c.output(readBranch, repoDir, "reading the branch")
	if err != nil || head == mark.Head && strings.TrimSpace(branch) == mark.Branch {
		return "", err
	}
	place, err := c.output("{ echo "+head+"; "+readBranch+"; git rev-parse -q --verify "+shell.Quote(mark.Branch)+"; "+
		"git for-each-ref --format='%(refname)' --contains "+head+" refs/remotes; } 2>/dev/null | git hash-object --stdin", repoDir, "reading the branch")
	return strings.TrimSpace(place), err
}

// asItWasLeft reports that an attempt has made commits, or changed to another branch, and
// that the person has done nothing with that since.
func (c commandCheckpointer) asItWasLeft(repoDir string, mark *ChapterMark) (bool, error) {
	if mark.Ended == "" {
		return false, nil
	}
	place, err := c.place(repoDir, mark)
	return place == mark.Ended, err
}

// commitsSince names the commits that are there now, on the person's branch as well, and were
// not when the chapter began.
func (c commandCheckpointer) commitsSince(repoDir string, mark *ChapterMark) (commits []string, err error) {
	head, err := c.head(repoDir)
	if err != nil || head == noCommitYet {
		return nil, err
	}
	list := "git rev-list --first-parent --format='%h %s' " + head
	if mark.Branch != noBranch {
		list += " $(git rev-parse -q --verify " + shell.Quote(mark.Branch) + ")"
	}
	if mark.Head != noCommitYet {
		list += " --not " + mark.Head
	}
	out, err := c.output(list, repoDir, "reading the commits")
	for i, line := range strings.Split(strings.TrimSuffix(out, "\n"), "\n") {
		if i%2 == 1 { // after a line with the whole hash
			commits = append(commits, line)
		}
	}
	return commits, err
}

// takeBackCommits puts the person's branch where it was when the chapter began, and them on
// it. A model can commit, amend, or change to another branch, and what failed its checks is
// not to stay in the history as if it had passed. No commit is deleted: they are named, and
// git has them until it clears up, some weeks later. A branch that the chapter made stays.
//
// Kolk cannot tell a commit of the chapter's from one that the person has made meanwhile, no
// more than it can with a file. While a chapter works the project is the chapter's.
func (c commandCheckpointer) takeBackCommits(repoDir string, mark *ChapterMark) error {
	const what = "taking back what the chapter committed"
	if mark.Head == "" || mark.Branch == "" {
		return nil
	}
	head, err := c.head(repoDir)
	if err != nil {
		return err
	}
	branch, err := c.output(readBranch, repoDir, what)
	if err != nil {
		return err
	}
	switched := strings.TrimSpace(branch) != mark.Branch
	if head == mark.Head && !switched {
		return nil
	}
	if !mark.isPlace() {
		return fmt.Errorf("saga: %q on %q is not a place to go back to", mark.Head, mark.Branch)
	}

	commits, err := c.commitsSince(repoDir, mark)
	if err != nil {
		return err
	}
	const why = "-m 'kolk: the chapter was taken back' "
	theirs := shell.Quote(mark.Branch)
	name, move := strings.TrimPrefix(mark.Branch, "refs/heads/"), ""
	switch {
	case mark.Branch == noBranch:
		name, move = "your branch", "git update-ref --no-deref "+why+"HEAD "+mark.Head
	case mark.Head == noCommitYet:
		move = "git symbolic-ref " + why + "HEAD " + theirs + " && if git rev-parse -q --verify HEAD; then git update-ref " + why + "-d HEAD; fi"
	default:
		move = "git update-ref " + why + theirs + " " + mark.Head + " && git symbolic-ref " + why + "HEAD " + theirs
	}
	if err := c.mustRun(move, repoDir, what); err != nil {
		return err
	}

	if switched && c.say != nil {
		back := "on " + name
		if mark.Branch == noBranch {
			back = "where you were"
		}
		c.say("The chapter had switched to another branch. You are back %s.", back)
	}
	return c.nameCommits(repoDir, name, commits)
}

// nameCommits says which commits are not on a branch any more, and where they still are. No
// name is for the branch that the person is on.
func (c commandCheckpointer) nameCommits(repoDir, name string, commits []string) error {
	if len(commits) == 0 || c.say == nil {
		return nil
	}
	if name == "" {
		branch, err := c.output(readBranch, repoDir, "reading the branch")
		if err != nil {
			return err
		}
		if name = strings.TrimPrefix(strings.TrimSpace(branch), "refs/heads/"); name == noBranch {
			name = "your branch"
		}
	}
	hash, _, _ := strings.Cut(commits[0], " ")
	refs, err := c.output("git for-each-ref --format='%(refname)' --contains "+hash, repoDir, "reading the branches")
	if err != nil {
		return err
	}
	where := "git keeps them for some weeks"
	if on := strings.Fields(refs); len(on) > 0 {
		for i := range on {
			for _, kind := range []string{"refs/heads/", "refs/remotes/", "refs/tags/"} {
				on[i] = strings.TrimPrefix(on[i], kind)
			}
		}
		where = "still on " + engine.SomeNames(on)
	}
	c.say("The chapter had made commits. They are not on %s now, and %s: %s", name, where, engine.SomeNames(commits))
	return nil
}

const readBranch = "git symbolic-ref -q HEAD || echo " + noBranch
