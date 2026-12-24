package saga

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/onembyte/kolkrabbi/internal/engine"
	"github.com/onembyte/kolkrabbi/internal/shell"
)

// A person has files that git does not have yet, and does not ignore either: what they have
// written today, for one. There is no other copy of those, and a chapter can delete or change
// them. So the mark has their text, as git objects that no commit has, like the rest of it.

const (
	maxKept    = 10 << 20  // the largest file that a mark has
	maxAllKept = 100 << 20 // and all of them together
)

// makeOwnFiles makes a folder that git takes for a repository, with no more in it than that,
// and prints where it is, and where the objects of the person's are. In theirs, git holds
// what it makes of a file, with other line endings for one. Here it holds the file. How their
// disk keeps names and permissions is in their settings, so those are read.
const makeOwnFiles = `own=$(git rev-parse --absolute-git-dir)/kolk-chapter-files && objects=$(cd -- "$(git rev-parse --git-path objects)" && pwd) &&
theirs=$(cd -- "$(git rev-parse --git-common-dir)" && pwd) &&
rm -rf -- "$own" && mkdir -p -- "$own/refs" "$own/info" && echo "ref: refs/heads/none" >"$own/HEAD" && printf %%s %s >"$own/info/attributes" || exit
if test "$(git rev-parse --show-object-format)" = sha256; then
	git config -f "$own/config" core.repositoryFormatVersion 1 && git config -f "$own/config" extensions.objectFormat sha256 || exit
fi
git config -f "$own/config" include.path "$theirs/config" && printf '%%s\0' "$own" "$objects"`

// ownFiles makes that folder, and returns how a git command begins that is to use it, and
// what removes it.
func (c commandCheckpointer) ownFiles(repoDir string) (git string, done func(), err error) {
	at, err := c.names(fmt.Sprintf(makeOwnFiles, shell.Quote(shell.NoConversion)), repoDir, "reading the files that are not in git")
	if err != nil {
		return "", nil, err
	}
	if len(at) != 2 {
		return "", nil, fmt.Errorf("saga: reading the repository: it is at %q", at)
	}
	own := shell.Quote(at[0])
	git = "GIT_DIR=" + own + " GIT_WORK_TREE=. GIT_INDEX_FILE=" + own + "/index GIT_OBJECT_DIRECTORY=" + shell.Quote(at[1]) + " git --literal-pathspecs"
	for _, set := range append([][2]string{{"core.fsmonitor", "false"}}, shell.OwnGitSettings...) {
		git += " -c " + set[0] + "=" + set[1]
	}
	c, stop := c.evenIfStopped()
	return git + " ", func() { _ = c.mustRun("rm -rf -- "+own, repoDir, "clearing up"); stop() }, nil
}

// keep makes a tree of files, and returns those that it does not have: what is too large,
// what kolk cannot read, and what is a repository.
func (c commandCheckpointer) keep(git, repoDir string, names []string) (tree string, not []string, err error) {
	var in []string
	room := int64(maxAllKept)
	for _, name := range names {
		size, may := mayKeep(filepath.Join(repoDir, filepath.FromSlash(name)))
		if !may || size > min(maxKept, room) {
			not = append(not, name)
			continue
		}
		in, room = append(in, name), room-size
	}
	if len(in) == 0 {
		return "", not, nil
	}
	const what = "keeping the files that are not in git"
	if err := c.mustRun(git+"read-tree --empty", repoDir, what); err != nil {
		return "", nil, err
	}
	if err := c.inParts(git+"add -f -- ", in, repoDir, what); err != nil {
		return "", nil, err
	}
	tree, err = c.output(git+"write-tree", repoDir, what)
	return strings.TrimSpace(tree), not, err
}

func mayKeep(path string) (size int64, may bool) {
	info, err := os.Lstat(path)
	if err != nil || info.Mode()&fs.ModeSymlink != 0 {
		return 0, err == nil
	}
	if !info.Mode().IsRegular() {
		return 0, false
	}
	file, err := os.Open(path)
	if err != nil {
		return 0, false
	}
	return info.Size(), file.Close() == nil
}

// notInGit is what a chapter did to those files: which are gone, or have a folder in their
// place, which have something else in them, and which are gone and in no mark.
type notInGit struct{ gone, changed, lost []string }

func (n notInGit) any() bool { return len(n.gone)+len(n.changed)+len(n.lost) > 0 }

func (c commandCheckpointer) nowOf(git, repoDir string, mark *ChapterMark) (now notInGit, err error) {
	var kept []string
	if mark.Kept != "" {
		const what = "comparing the files that are not in git"
		if err := c.mustRun(git+"read-tree "+mark.Kept, repoDir, what); err != nil {
			return now, err
		}
		if kept, err = c.names(git+"ls-files -z", repoDir, what); err != nil {
			return now, err
		}
		_, _, lock := unlock(repoDir, hidden(repoDir, kept))
		defer lock()
		// The first one looks into the files, and fails when it finds a difference.
		differ, err := c.names(git+"update-index -q --refresh >/dev/null; "+git+"diff-files -z --name-only", repoDir, what)
		if err != nil {
			return now, err
		}
		// When a chapter goes on, what it had made before that is in there too.
		for _, name := range subtract(differ, subtract(kept, mark.untracked())) {
			if on, is := onDisk(repoDir, name); is && !strings.HasSuffix(on, "/") {
				now.changed = append(now.changed, name)
			} else {
				now.gone = append(now.gone, name)
			}
		}
	}
	for _, name := range subtract(mark.untracked(), append(kept, sagaArtifactName)) {
		if _, is := onDisk(repoDir, name); !is && mark.Exact {
			now.lost = append(now.lost, name)
		}
	}
	return now, nil
}

// notInGitNow is nowOf, for who only wants to know.
func (c commandCheckpointer) notInGitNow(repoDir string, mark *ChapterMark) (now notInGit, err error) {
	if err := mark.keeps(); err != nil || len(mark.Untracked) == 0 {
		return now, err
	}
	git, done, err := c.ownFiles(repoDir)
	if err != nil {
		return now, err
	}
	defer done()
	return c.nowOf(git, repoDir, mark)
}

// keeps refuses a mark whose tree is no hash: anybody can have written that.
func (m *ChapterMark) keeps() error {
	if m.Kept != "" && !isHex(m.Kept) {
		return fmt.Errorf("saga: the mark %q is not a tree hash", m.Kept)
	}
	return nil
}

// putBackNotInGit has them as they were at the mark, and returns those that it wrote, and
// those that kolk may not. What it writes over can have been the person's, or that of a
// program of theirs, so it keeps a copy of that, and says so.
func (c commandCheckpointer) putBackNotInGit(repoDir string, mark *ChapterMark) (files, locked []string, err error) {
	if err := mark.keeps(); err != nil || len(mark.Untracked) == 0 {
		return nil, nil, err
	}
	git, done, err := c.ownFiles(repoDir)
	if err != nil {
		return nil, nil, err
	}
	defer done()
	now, err := c.nowOf(git, repoDir, mark)
	if err != nil {
		return nil, nil, err
	}
	was, not, err := c.keep(git, repoDir, now.changed)
	if err != nil {
		return nil, nil, err
	}
	locked, files, lock := unlock(repoDir, append(now.gone, subtract(now.changed, not)...))
	defer lock()
	if len(files) > 0 {
		const what = "putting back the files that are not in git"
		if err := c.mustRun(git+"read-tree "+mark.Kept, repoDir, what); err != nil {
			return nil, nil, err
		}
		if err := c.inParts(git+"checkout-index -f -- ", files, repoDir, what); err != nil {
			return nil, nil, err
		}
	}
	changed := subtract(files, now.gone)
	c.sayWayBack("The chapter had changed files of yours that are not in git, and they are as they were again", "what it had in them", was, changed)
	c.tell("The chapter has changed files of yours that are not in git, and they stay like that, because kolk can keep no copy of what is in them: %s", not)
	c.tell(noCopy, now.lost)
	return files, locked, nil
}

const noCopy = "The chapter has deleted files of yours that are not in git, and kolk has no copy of them: %s"

// sayNotInGit says what a chapter that has passed did to them.
func (c commandCheckpointer) sayNotInGit(mark *ChapterMark, now notInGit) {
	c.sayWayBack("The chapter has deleted files of yours that are not in git", "them again", mark.Kept, now.gone)
	c.tell(noCopy, now.lost)
	c.sayWayBack("The chapter has changed files of yours that are not in git, so they are not in its commit", "them as they were", mark.Kept, now.changed)
}

// sayWayBack names files, with the command that has them again as they are in a commit or a
// tree that git has for some weeks.
func (c commandCheckpointer) sayWayBack(what, again, from string, names []string) {
	if len(names) == 0 || c.say == nil {
		return
	}
	said, file := engine.SomeNames(names), "<file>"
	if said == names[0] {
		file = shell.Quote(said)
	} else {
		again += ", for each file"
	}
	c.say("%s: %s. git keeps a copy for some weeks. To have %s: git restore --source=%.12s -- %s", what, said, again, from, file)
}
