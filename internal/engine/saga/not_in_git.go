package saga

import (
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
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

// places are where a repository has its things: what is of this working tree alone, its
// objects, and what all its working trees share.
type places struct{ own, objects, common, hash string }

const whereIsIt = "git rev-parse --absolute-git-dir --git-path objects --git-common-dir --show-object-format"

func (c commandCheckpointer) places(repoDir string) (places, error) {
	const what = "reading where the repository is"
	said, err := c.output(whereIsIt, repoDir, what)
	if err != nil {
		return places{}, err
	}
	at := strings.Split(strings.TrimSuffix(said, "\n"), "\n")
	if len(at) != 4 { // there is a line end in the name of a folder
		at = nil
		for _, one := range []string{"--absolute-git-dir", "--git-path objects", "--git-common-dir", "--show-object-format"} {
			if said, err = c.output("git rev-parse "+one, repoDir, what); err != nil {
				return places{}, err
			}
			at = append(at, strings.TrimSuffix(said, "\n"))
		}
	}
	for i, name := range at[:3] {
		if filepath.IsAbs(name) {
			continue
		}
		if at[i], err = filepath.Abs(filepath.Join(repoDir, name)); err != nil {
			return places{}, fmt.Errorf("saga: %s failed: %w", what, err)
		}
	}
	return places{at[0], at[1], at[2], at[3]}, nil
}

// ownFiles makes a folder that git takes for a repository, with no more in it than that, and
// returns how a git command begins that is to use it, and what removes it. In the person's,
// git holds what it makes of a file, with other line endings for one. Here it holds the file.
// How their disk keeps names and permissions is in their settings, so those are read.
func (c commandCheckpointer) ownFiles(repoDir string) (git string, done func(), err error) {
	at, err := c.places(repoDir)
	if err != nil {
		return "", nil, err
	}
	const what = "reading the files that are not in git"
	own, config := filepath.Join(at.own, "kolk-chapter-files"), ""
	if at.hash == "sha256" {
		config = "[core]\n\trepositoryFormatVersion = 1\n[extensions]\n\tobjectFormat = sha256\n"
	}
	config += "[include]\n\tpath = \"" + strings.NewReplacer(`\`, `\\`, `"`, `\"`, "\n", `\n`).Replace(filepath.Join(at.common, "config")) + "\"\n"
	done = func() { _ = os.RemoveAll(own) }
	done() // what a kolk that was killed has left
	for _, folder := range []string{"refs", "info"} {
		if err := os.MkdirAll(filepath.Join(own, folder), 0o700); err != nil {
			return "", nil, fmt.Errorf("saga: %s failed: %w", what, err)
		}
	}
	for name, text := range map[string]string{"HEAD": "ref: refs/heads/none\n", "info/attributes": shell.NoConversion, "config": config} {
		if err := os.WriteFile(filepath.Join(own, name), []byte(text), 0o600); err != nil {
			done()
			return "", nil, fmt.Errorf("saga: %s failed: %w", what, err)
		}
	}
	quoted := shell.Quote(own)
	git = "GIT_DIR=" + quoted + " GIT_WORK_TREE=. GIT_INDEX_FILE=" + shell.Quote(filepath.Join(own, "index")) + " GIT_OBJECT_DIRECTORY=" + shell.Quote(at.objects) + " git --literal-pathspecs"
	for _, set := range append([][2]string{{"core.fsmonitor", "false"}}, shell.OwnGitSettings...) {
		git += " -c " + set[0] + "=" + set[1]
	}
	return git + " ", done, nil
}

// keep makes a tree of files, and returns those that it does not have: what is too large,
// what kolk cannot read, and what is a repository.
func (c commandCheckpointer) keep(git, repoDir string, names []string) (tree string, not []string, err error) {
	var in []string
	room := int64(maxAllKept)
	for _, name := range names {
		size, may := mayKeep(filepath.Join(repoDir, filepath.FromSlash(name)))
		if _, is := onDisk(repoDir, name); !is || !may || size > min(maxKept, room) {
			not = append(not, name)
			continue
		}
		in, room = append(in, name), room-size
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
// place, and which have something else in them. Of those that are in no mark, lost are gone,
// and written are no longer as large or as old.
type notInGit struct{ gone, changed, lost, written []string }

func (n notInGit) any() bool { return len(n.gone)+len(n.changed)+len(n.lost)+len(n.written) > 0 }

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
		for _, name := range differ {
			if on, is := onDisk(repoDir, name); is && !strings.HasSuffix(on, "/") {
				now.changed = append(now.changed, name)
			} else {
				now.gone = append(now.gone, name)
			}
		}
	}
	for _, name := range subtract(mark.untracked(), append(kept, sagaArtifactName)) {
		on, is := onDisk(repoDir, name)
		was := mark.uncopied[name]
		if (!is || on != name) && mark.Exact {
			now.lost = append(now.lost, name)
		} else if was != nil {
			info, err := os.Lstat(filepath.Join(repoDir, filepath.FromSlash(name)))
			if err == nil && (info.Size() != was.Size() || !info.ModTime().Equal(was.ModTime())) {
				now.written = append(now.written, name)
			}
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

// putBackNotInGit has them as they were at the mark. With the last attempt those that are
// different since stay. What it writes over can have been the person's, or that of a program
// of theirs, so it keeps a copy of that, and says so. What stays is not written over.
func (c commandCheckpointer) putBackNotInGit(repoDir string, mark *ChapterMark, last *attempt, stays []string) (back takenBack, err error) {
	if err := mark.keeps(); err != nil || len(mark.Untracked) == 0 {
		return back, err
	}
	git, done, err := c.ownFiles(repoDir)
	if err != nil {
		return back, err
	}
	defer done()
	now, err := c.nowOf(git, repoDir, mark)
	if err != nil {
		return back, err
	}
	if last != nil {
		now.lost = nil // it can have been the person
		for _, names := range []*[]string{&now.gone, &now.changed} {
			*names = slices.DeleteFunc(*names, func(name string) bool {
				if last.didTo[name] && !last.sinceTo[name] && !last.inTheWay(repoDir, name) {
					return false
				}
				if last.didTo[name] {
					back.kept = append(back.kept, name)
				}
				return true
			})
		}
	}
	free := notInTheWay(now.gone, stays)
	c.sayWayBack("Files of yours that are not in git are not back, because something else stays in their place", "one again", mark.Kept, subtract(now.gone, free))
	now.gone = free
	was, not, err := c.keep(git, repoDir, now.changed)
	if err != nil {
		return back, err
	}
	var lock func()
	back.locked, back.files, lock = unlock(repoDir, append(now.gone, subtract(now.changed, not)...))
	defer lock()
	if len(back.files) > 0 {
		const what = "putting back the files that are not in git"
		if err := c.mustRun(git+"read-tree "+mark.Kept, repoDir, what); err != nil {
			return back, err
		}
		if err := c.inParts(git+"checkout-index -f -- ", back.files, repoDir, what); err != nil {
			return back, err
		}
	}
	changed := subtract(back.files, now.gone)
	c.sayWayBack("The chapter had changed files of yours that are not in git, and they are as they were again", "what it had in them", was, changed)
	c.tell("The chapter has changed files of yours that are not in git, and they stay like that, because kolk can keep no copy of what is in them: %s", not)
	c.tell(noCopy, now.lost)
	c.tell(noOldCopy, now.written)
	for _, name := range now.written {
		delete(mark.uncopied, name) // they have been told
	}
	back.lost = now.lost
	return back, nil
}

// noteNotInGit notes down how an attempt leaves them.
func (c commandCheckpointer) noteNotInGit(repoDir string, mark *ChapterMark) (now notInGit, err error) {
	if err := mark.keeps(); err != nil || mark.Kept == "" {
		return now, err
	}
	git, done, err := c.ownFiles(repoDir)
	if err != nil {
		return now, err
	}
	defer done()
	if now, err = c.nowOf(git, repoDir, mark); err != nil {
		return now, err
	}
	mark.KeptAfter, _, err = c.keep(git, repoDir, subtract(mark.untracked(), []string{sagaArtifactName}))
	return now, err
}

// lastToNotInGit is what the last attempt did to them, but for those that are as they were
// at the mark again, and what is different since.
func (c commandCheckpointer) lastToNotInGit(repoDir string, mark *ChapterMark) (did, since map[string]bool, err error) {
	if mark.KeptAfter == "" {
		return nil, nil, nil // there were none, or kolk did not note them down then
	}
	git, done, err := c.ownFiles(repoDir)
	if err != nil {
		return nil, nil, err
	}
	defer done()
	now, _, err := c.keep(git, repoDir, subtract(mark.untracked(), []string{sagaArtifactName}))
	if err != nil {
		return nil, nil, err
	}
	differ := func(one, other string) map[string]bool {
		names, wrong := c.between(repoDir, one, other)
		if wrong != nil {
			err = wrong
		}
		in := map[string]bool{}
		for _, name := range names {
			in[name] = true
		}
		return in
	}
	did, since = differ(mark.Kept, mark.KeptAfter), differ(mark.KeptAfter, now)
	still := differ(mark.Kept, now)
	maps.DeleteFunc(did, func(name string, _ bool) bool { return !still[name] })
	return did, since, err
}

// withoutNotInGit has a new mark say that those which an attempt changed are as they were when
// that began. It adds to kept what is different since.
func (c commandCheckpointer) withoutNotInGit(repoDir string, mark, old *ChapterMark, last *attempt, kept []string) ([]string, error) {
	inBase, err := c.names("git ls-tree -r -z --name-only "+mark.base(), repoDir, "going on")
	if err != nil {
		return nil, err
	}
	var its []string
	did := slices.Sorted(maps.Keys(last.didTo))
	open := subtract(did, inBase) // the others the person has staged, or committed, since
	for _, name := range did {
		if last.sinceTo[name] || last.inTheWay(repoDir, name) || !slices.Contains(open, name) {
			kept = append(kept, name)
		} else {
			its = append(its, name)
		}
	}
	untracked := subtract(append(subtract(mark.untracked(), its), its...), []string{sagaArtifactName})
	if len(untracked) == 0 {
		mark.Kept = "" // it has what the attempt made
		return kept, nil
	}
	mark.remember(untracked)
	git, done, err := c.ownFiles(repoDir)
	if err != nil {
		return nil, err
	}
	defer done()
	if mark.Kept, _, err = c.keep(git, repoDir, untracked); err != nil || len(its) == 0 {
		return kept, err
	}
	if err := c.inParts(git+"reset -q "+old.Kept+" -- ", its, repoDir, "going on"); err != nil {
		return nil, err
	}
	tree, err := c.output(git+"write-tree", repoDir, "going on")
	mark.Kept = strings.TrimSpace(tree)
	return kept, err
}

// sayNotAsTheyWere is for an attempt that is not taken back. After a kill nobody can tell
// what it did, and all that are different are named.
func (c commandCheckpointer) sayNotAsTheyWere(repoDir string, mark *ChapterMark) {
	did, _, err := c.lastToNotInGit(repoDir, mark)
	if err != nil {
		return
	}
	if now, err := c.notInGitNow(repoDir, mark); err == nil {
		names := append(now.gone, now.changed...)
		slices.Sort(names)
		if mark.KeptAfter != "" {
			names = slices.DeleteFunc(names, func(name string) bool { return !did[name] })
		}
		c.sayWayBack("Files of yours that are not in git are not as they were when the chapter began", "them as they were", mark.Kept, names)
	}
}

const noCopy = "The chapter has deleted files of yours that are not in git, and kolk has no copy of them: %s"

// noOldCopy does not say by whom: only the date is known, and a program of the person's can
// have written to such a file as well.
const noOldCopy = "Files of yours that are not in git were written to while the chapter was at work. kolk has no copy of how they were, so they stay like that: %s"

// sayNotInGit says what a chapter did to them.
func (c commandCheckpointer) sayNotInGit(mark *ChapterMark, now notInGit, andSo string) {
	c.sayWayBack("The chapter has deleted files of yours that are not in git", "them again", mark.Kept, now.gone)
	c.tell(noCopy, now.lost)
	c.tell(noOldCopy, now.written)
	c.sayWayBack("The chapter has changed files of yours that are not in git"+andSo, "them as they were", mark.Kept, now.changed)
}

// sayWayBack names files, with the command that has them again as they are in a commit or a
// tree that git has for some weeks.
func (c commandCheckpointer) sayWayBack(what, again, from string, names []string) {
	c.sayHow(what, "have "+again, "git restore --source=", from, names)
}

// sayHow says something of files, and which command does what to them. It ends in from, a
// commit or a tree.
func (c commandCheckpointer) sayHow(what, to, command, from string, names []string) {
	if len(names) == 0 || c.say == nil {
		return
	}
	said, file := engine.SomeNames(names), "<file>"
	if said == names[0] {
		file = shell.Quote(said)
	} else {
		to += ", for each file"
	}
	c.say("%s: %s. git keeps a copy for some weeks. To %s: %s%.12s -- %s", what, said, to, command, from, file)
}
