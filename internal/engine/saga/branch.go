package saga

import (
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
	if mark.Head != noCommitYet && !isHex(mark.Head) || mark.Branch != noBranch && !strings.HasPrefix(mark.Branch, "refs/heads/") {
		return fmt.Errorf("saga: %q on %q is not a place to go back to", mark.Head, mark.Branch)
	}

	theirs, now := shell.Quote(mark.Branch), "$(git rev-parse -q --verify HEAD) "
	list := "git rev-list --first-parent --format='%h %s' " + now
	if mark.Branch != noBranch {
		list += "$(git rev-parse -q --verify " + theirs + ") "
	}
	if mark.Head != noCommitYet {
		list += "--not " + mark.Head
	}
	var commits []string
	if head != noCommitYet {
		out, err := c.output(list, repoDir, what)
		if err != nil {
			return err
		}
		for i, line := range strings.Split(strings.TrimSuffix(out, "\n"), "\n") {
			if i%2 == 1 { // after a line with the whole hash
				commits = append(commits, line)
			}
		}
	}

	const why = "-m 'kolk: the chapter was taken back' "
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
	if len(commits) == 0 {
		return nil
	}
	hash, _, _ := strings.Cut(commits[0], " ")
	refs, err := c.output("git for-each-ref --format='%(refname)' --contains "+hash, repoDir, what)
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
	if c.say != nil {
		c.say("The chapter had made commits. They are not on %s now, and %s: %s", name, where, engine.SomeNames(commits))
	}
	return nil
}

const readBranch = "git symbolic-ref -q HEAD || echo " + noBranch
