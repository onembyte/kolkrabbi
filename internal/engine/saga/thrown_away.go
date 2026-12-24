package saga

import (
	"os"
	"path/filepath"
	"slices"

	"github.com/onembyte/kolkrabbi/internal/engine"
	"github.com/onembyte/kolkrabbi/internal/shell"
)

// A chapter that wants to begin anew can run git checkout, git stash or git reset --hard. When
// it passes after that, the person's edits are gone from their files. kolk does not put them
// back by itself: a chapter that moves a function out of a file that they had changed can leave
// it just like that, and their text beside its own would break what has just passed. The mark
// has them, so kolk says which they are, and what brings them back.

// thrownAway are the files in which the person had changes, and that are as in a commit now, or
// as they were staged: the chapter has changed them, and not written them. It can have gone back
// to was, an older commit. The staged ones have changes of the person's in them still.
func (c commandCheckpointer) thrownAway(repoDir string, mark *ChapterMark, was string, changed, inBase []string) (names, staged []string, err error) {
	if !mark.isPlace() || len(changed) == 0 {
		return nil, nil, nil
	}
	edited, err := c.edited(repoDir, mark)
	if err != nil {
		return nil, nil, err
	}
	left := subtract(changed, subtract(changed, edited))
	asIn := func(tree string) (same []string, err error) {
		if tree == "" || len(left) == 0 {
			return nil, nil
		}
		differ, _, err := c.differing(repoDir, tree, "", "commit")
		if err != nil {
			return nil, err
		}
		same = subtract(left, differ)
		names, left = append(names, same...), subtract(left, same)
		return same, nil
	}
	for _, tree := range []string{mark.began(), was} {
		if _, err := asIn(tree); err != nil {
			return nil, nil, err
		}
	}
	if staged, err = asIn(mark.staged()); err != nil {
		return nil, nil, err
	}
	// Git checkout leaves a file with nothing in it when they had only told git of it.
	announced, err := c.announced(repoDir, mark, subtract(left, subtract(left, inBase)))
	if err != nil {
		return nil, nil, err
	}
	for _, name := range announced {
		if info, err := os.Lstat(filepath.Join(repoDir, filepath.FromSlash(name))); err == nil && info.Mode().IsRegular() && info.Size() == 0 {
			names, staged = append(names, name), append(staged, name)
		}
	}
	return names, staged, nil
}

// sayThrownAway names them, with the command that brings them back.
func (c commandCheckpointer) sayThrownAway(mark *ChapterMark, names []string) {
	if len(names) == 0 || c.say == nil {
		return
	}
	slices.Sort(names)
	said, each, file := engine.SomeNames(names), ", for each file", "<file>"
	if said == names[0] {
		each, file = "", shell.Quote(said)
	}
	c.say("The chapter has taken out changes of yours that were in no commit: %s. git keeps them for some weeks. To have them again%s: git restore --source=%.12s -- %s", said, each, mark.Snapshot, file)
}
