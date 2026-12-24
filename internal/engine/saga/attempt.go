package saga

import (
	"context"
	"fmt"
	"io/fs"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/onembyte/kolkrabbi/internal/engine"
)

// An attempt at a chapter can end with its work in the tree: it was stopped, the model
// failed, or a hook refused the commit. The next one begins where that one began. The
// person has had the project to themselves in between, for minutes or for days, so what
// the attempt left is noted down when it ends. What is different by the next one is theirs.

// noteTime is how long that may take. Nobody may be waiting any more.
const noteTime = 30 * time.Second

// base is what the files were when the chapter began.
func (m *ChapterMark) base() string {
	if m.Snapshot == "" {
		return m.Head
	}
	return m.Snapshot
}

// treeNow is the tree as it is, as an object of git. What was there at the mark and not in
// git is not in it, and neither is a repository inside this one, nor the saga's own file.
func (c commandCheckpointer) treeNow(repoDir string, mark *ChapterMark) (string, error) {
	if !isHex(mark.base()) {
		return "", fmt.Errorf("saga: the mark has no commit to compare with")
	}
	inBase, err := c.names("git ls-tree -r -z --name-only "+mark.base(), repoDir, "noting the files")
	if err != nil {
		return "", err
	}
	_, _, lock := unlock(repoDir, hidden(repoDir, inBase))
	defer lock()
	changed, made, err := c.chapterPaths(repoDir, mark)
	if err != nil {
		return "", err
	}
	gone, there, err := c.goneAndThere(repoDir, changed, made)
	if err != nil {
		return "", err
	}
	own, done, err := c.indexOf(repoDir, mark.base())
	if err != nil {
		return "", err
	}
	defer done()
	there = slices.DeleteFunc(there, func(name string) bool {
		name, _ = onDisk(repoDir, name)
		return name == sagaArtifactName || strings.HasSuffix(name, "/")
	})
	if err := c.put(own, subtract(gone, []string{sagaArtifactName}), there, repoDir); err != nil {
		return "", err
	}
	tree, err := c.output(own.use+"git write-tree", repoDir, "noting the files")
	return strings.TrimSpace(tree), err
}

// between are the names of the files that are different in two trees.
func (c commandCheckpointer) between(repoDir, one, other string) ([]string, error) {
	if !isHex(one) || !isHex(other) {
		return nil, fmt.Errorf("saga: %q or %q is not a tree", one, other)
	}
	return c.names("git diff-tree -r -z --no-renames --name-only "+one+" "+other, repoDir, "comparing the files")
}

// attempt is what is known of the last one: the files it changed, those that are different
// since, and whether what is staged is as it left it.
type attempt struct {
	did, since map[string]bool
	asStaged   bool
}

// alone reports whether a file is the attempt's, and as it left it.
func (a *attempt) alone(name string) bool { return a.did[name] && !a.since[name] }

// inTheWay reports whether a file that the attempt changed or removed can only be put back
// over something that may be the person's: a file where one of its folders was, or what is
// in a folder that has its place.
func (a *attempt) inTheWay(repoDir, name string) bool {
	for i, r := range name {
		if r == '/' {
			if on, is := onDisk(repoDir, name[:i]); is && !strings.HasSuffix(on, "/") {
				return !a.alone(on)
			}
		}
	}
	if on, _ := onDisk(repoDir, name); !strings.HasSuffix(on, "/") {
		return false
	}
	root := filepath.Join(repoDir, filepath.FromSlash(name))
	return nil != filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		if in, err := filepath.Rel(repoDir, path); err != nil || !a.alone(filepath.ToSlash(in)) {
			return fs.ErrExist
		}
		return nil
	})
}

func (c commandCheckpointer) lastAttempt(repoDir string, mark *ChapterMark) (*attempt, error) {
	did, err := c.between(repoDir, mark.base(), mark.After)
	if err != nil {
		return nil, err
	}
	now, err := c.treeNow(repoDir, mark)
	if err != nil {
		return nil, err
	}
	since, err := c.between(repoDir, mark.After, now)
	if err != nil {
		return nil, err
	}
	last := &attempt{did: map[string]bool{}, since: map[string]bool{}}
	for _, name := range did {
		last.did[name] = true
	}
	for _, name := range since {
		last.since[name] = true
	}
	staged, err := c.output("git write-tree", repoDir, "reading what is staged")
	last.asStaged = err == nil && strings.TrimSpace(staged) == mark.Staged
	return last, nil
}

// noteEnd notes down how an attempt leaves the tree, also when the person has stopped it.
// When that does not work the mark says nothing of it, and the next attempt touches nothing.
func (r *SagaRunner) noteEnd(ctx context.Context, repoDir string, chapter *Chapter) {
	mark := chapter.Mark
	if mark == nil {
		return
	}
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), noteTime)
	defer cancel()
	c := commandCheckpointer{ctx: ctx, runner: r.Runner}
	moved, err := c.HeadMoved(repoDir, mark)
	if err != nil {
		return
	}
	tree, err := c.treeNow(repoDir, mark)
	if err != nil {
		return
	}
	did, err := c.between(repoDir, mark.base(), tree)
	if err != nil {
		return
	}
	staged, _ := c.output("git write-tree", repoDir, "noting what is staged")
	mark.After, mark.Staged = tree, strings.TrimSpace(staged)
	if len(did) > 0 && !moved { // a chapter that has committed something stands
		r.say("chapter %d: what it did so far is still in your files. The next attempt takes that back; commit what you want to keep", chapter.Number)
	}
}

const cannotTell = "chapter %d: kolk cannot tell what the last attempt did from what you did. All of it stays, and no chapter commits it%s"

// takeBackLastAttempt puts back what the last attempt at a chapter changed, but for what is
// different since. Its work is not for the next one to build on, and must not be in that
// one's commit as if it had been meant (V34.3e.1).
func (r *SagaRunner) takeBackLastAttempt(ctx context.Context, repoDir string, chapter *Chapter) error {
	mark, c := chapter.Mark, commandCheckpointer{ctx: ctx, runner: r.Runner}
	stopped := chapter.Status == StatusExecuting
	if mark == nil {
		if stopped {
			r.say(cannotTell, chapter.Number, "")
		}
		return nil
	}
	moved, err := c.HeadMoved(repoDir, mark)
	if err != nil {
		return fmt.Errorf("saga: chapter %d: reading HEAD before retrying: %w", chapter.Number, err)
	}
	if moved {
		// The chapter was committed and only the record of it was lost (the
		// artifact write after the commit failed), or the person has committed it.
		// Going back to the mark would revert committed work in the worktree; the retry
		// runs on what is there (V34.3e.3).
		did, _ := c.between(repoDir, mark.base(), mark.After)
		if !stopped && len(did) == 0 {
			return nil
		}
		changed, made, err := c.chapterPaths(repoDir, &ChapterMark{Untracked: mark.Untracked, Exact: mark.Exact})
		if err != nil {
			return fmt.Errorf("saga: chapter %d: reading what is not committed: %w", chapter.Number, err)
		}
		rest := subtract(did, subtract(did, append(changed, made...)))
		if len(rest) > 0 {
			r.say("chapter %d: resuming; HEAD moved since the chapter began, so its work stands. Not committed, and no chapter commits it: %s", chapter.Number, engine.SomeNames(rest))
			return nil
		}
		r.say("chapter %d: resuming; HEAD moved since the chapter began, so its work stands", chapter.Number)
		return nil
	}
	last, err := c.lastAttempt(repoDir, mark)
	if err != nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		// It was killed, or there is a file that cannot be read. Git also throws away what
		// the mark refers to, some weeks later, and then there are no names to give.
		if changed, made, err := c.chapterPaths(repoDir, mark); err != nil {
			r.say(cannotTell, chapter.Number, "")
		} else if names := subtract(append(changed, made...), []string{sagaArtifactName}); len(names) > 0 {
			slices.Sort(names)
			r.say(cannotTell, chapter.Number, ": "+engine.SomeNames(slices.Compact(names)))
		}
		return nil
	}
	back, err := c.takeBack(repoDir, mark, last)
	if err != nil {
		return fmt.Errorf("saga: chapter %d: taking back the last attempt before retrying: %w", chapter.Number, err)
	}
	if len(back.files)+len(back.locked)+len(back.kept) == 0 {
		return nil
	}
	kept := ""
	if len(back.kept) > 0 {
		kept = "; left as it is, because you may have changed it since: " + engine.SomeNames(back.kept)
	}
	r.say("chapter %d: resuming; what the last attempt did was taken back%s%s", chapter.Number, kept, stillThere(back.locked))
	return nil
}
