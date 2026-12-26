package saga

import (
	"errors"
	"slices"
	"strconv"
	"strings"
)

// A chapter's commit has nothing of what the person had changed. When a model commits by
// itself, with git add -A or with what was staged, its commits can have that. Then they are
// taken off the branch, and the chapter's work is committed again without it. Nothing is
// deleted: the old commits are named, and git keeps them for some weeks.

// began is the commit that the chapter began on. Before the first one it is a commit of
// kolk's, of no files.
func (m *ChapterMark) began() string {
	if m.Head == noCommitYet {
		return m.Snapshot + "^1"
	}
	return m.Head
}

// edited are the files in git that the person had changed when the chapter began, or staged.
func (c commandCheckpointer) edited(repoDir string, mark *ChapterMark) (names []string, err error) {
	for _, tree := range []string{mark.base(), mark.staged()} {
		these, err := c.names(diffTrees+mark.began()+" "+tree, repoDir, "commit")
		if err != nil {
			return nil, err
		}
		names = append(names, these...)
	}
	return names, nil
}

// mixed are the files in a chapter's own commits that only the person had changed: what was
// not in git when it began, and edits of theirs. One that both have changed is the chapter's,
// as it is in every commit. What git ignored counts under any name. When the commits have to
// stay as they are, stay says why.
func (c commandCheckpointer) mixed(repoDir string, mark *ChapterMark, changed []string, secret fromTheirs) (names []string, stay string, err error) {
	if moved, err := c.HeadMoved(repoDir, mark); err != nil || !moved {
		return nil, "", err
	}
	commits, stay, err := c.canGo(repoDir, mark)
	if err != nil {
		return nil, "", err
	}
	if stay != "" {
		commits = []string{"HEAD"}
	}
	if err := c.notInGit(repoDir, mark, secret); err != nil {
		return nil, "", err
	}
	var in, with []string
	for _, commit := range commits {
		raw, err := c.names("git diff-tree -r -z --no-renames --raw --no-abbrev "+mark.began()+" "+commit, repoDir, "reading the commits")
		if err != nil {
			return nil, "", err
		}
		these, those := secret.inCommit(raw)
		in, with = append(in, these...), append(with, those...)
	}
	edited, err := c.edited(repoDir, mark)
	if err != nil {
		return nil, "", err
	}
	made, _ := mark.madeSince(repoDir, in)
	names = append(subtract(in, subtract(made, subtract(edited, changed))), with...)
	names = slices.DeleteFunc(names, func(name string) bool { return name == sagaArtifactName || mark.waited[name] })
	slices.Sort(names)
	return slices.Compact(names), stay, nil
}

// canGo returns the commits that a chapter has made by itself. They can only be made again
// when they are nowhere else, and when there are no others among them: a chapter can go to a
// branch that was there, or merge one, and what is on that is not the chapter's.
func (c commandCheckpointer) canGo(repoDir string, mark *ChapterMark) (commits []string, stay string, err error) {
	since := " HEAD --not"
	if mark.Head != noCommitYet {
		since += " " + mark.Head
	}
	list, err := c.output("git rev-list --timestamp"+since, repoDir, "reading the commits")
	if err != nil {
		return nil, "", err
	}
	for _, line := range strings.Split(strings.TrimSpace(list), "\n") {
		at, commit, is := strings.Cut(line, " ")
		if !is {
			continue // it only went back to an older one
		}
		when, err := strconv.ParseInt(at, 10, 64)
		if err != nil {
			return nil, "", err
		}
		if when < mark.At {
			return nil, "because there are older commits among them", nil
		}
		commits = append(commits, commit)
	}
	here, err := c.output("git rev-list --count"+since+" --remotes", repoDir, "reading the commits")
	if err != nil {
		return nil, "", err
	}
	if strings.TrimSpace(here) != strconv.Itoa(len(commits)) {
		return nil, "because some of them are in another repository too", nil
	}
	branch, err := c.output(readBranch, repoDir, "reading the branch")
	if err != nil || strings.TrimSpace(branch) == mark.Branch || mark.Head == noCommitYet {
		return commits, "", err
	}
	onto, err := c.output("git rev-list --count "+mark.Head+" --not HEAD", repoDir, "reading the commits")
	if strings.TrimSpace(onto) != "0" {
		stay = "because they are on another branch"
	}
	return commits, stay, err
}

// commitAs makes the chapter's commit from an index of its own, when there is something in
// it. To commit again, the branch goes to where the chapter began first. The commits that are
// not on it any more are returned. When the commit is refused they are on it again.
func (c commandCheckpointer) commitAs(own ownIndex, commit, repoDir string, mark *ChapterMark, again bool) (gone []string, err error) {
	if !again {
		all, err := c.allCommitted(repoDir, mark, own.use)
		if err != nil || all {
			return nil, err
		}
		return nil, c.makeCommit(own.use+commit, repoDir)
	}
	head, err := c.head(repoDir)
	if err != nil {
		return nil, err
	}
	if gone, err = c.commitsSince(repoDir, mark); err != nil {
		return nil, err
	}
	its, err := c.names(own.use+"git diff-index --cached -z --name-only --ignore-submodules=none "+mark.began(), repoDir, "commit")
	if err != nil {
		return nil, err
	}
	if err = c.mustRun(goTo(mark.Head), repoDir, "commit"); err == nil && len(its) > 0 {
		err = c.makeCommit(own.use+commit, repoDir)
	}
	if err != nil {
		c, done := c.evenIfStopped()
		defer done()
		return nil, errors.Join(err, c.mustRun(goTo(head), repoDir, "putting the chapter's commits back"))
	}
	return gone, nil
}

// goTo has the branch that the person is on now begin at another commit.
func goTo(commit string) string {
	const move = "git update-ref -m 'kolk: the chapter is committed again' "
	if commit == noCommitYet {
		return move + "-d HEAD"
	}
	return move + "HEAD " + commit
}
