package saga

import (
	"context"
	"fmt"
	"io/fs"
	"maps"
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

// staged is what was in the index then.
func (m *ChapterMark) staged() string {
	if m.Snapshot == "" {
		return m.Head
	}
	return m.Snapshot + "^2"
}

// compareWith is what git is to compare the files with, and what is staged. A chapter can
// have made commits since the mark, so it is not the last one, but for a mark of 1.3.7 or
// before, which does not say on which branch it was taken.
func (m *ChapterMark) compareWith() (files, staged string, err error) {
	if m.Snapshot != "" {
		if !isHex(m.Snapshot) {
			return "", "", fmt.Errorf("saga: the mark %q is not a commit hash", m.Snapshot)
		}
		return m.base(), m.staged(), nil
	}
	if m.Branch == "" || !isHex(m.Head) {
		return "HEAD", "HEAD", nil
	}
	return m.base(), m.staged(), nil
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
	if err := c.put(own, c.outside(repoDir), subtract(gone, []string{sagaArtifactName}), there, repoDir); err != nil {
		return "", err
	}
	tree, err := c.output(own.use+"git write-tree", repoDir, "noting the files")
	return strings.TrimSpace(tree), err
}

const diffTrees = "git diff-tree -r -z --no-renames --name-only "

// between are the names of the files that are different in two trees.
func (c commandCheckpointer) between(repoDir, one, other string) ([]string, error) {
	if !isHex(one) || !isHex(other) {
		return nil, fmt.Errorf("saga: %q or %q is not a tree", one, other)
	}
	return c.names(diffTrees+one+" "+other, repoDir, "comparing the files")
}

// attempt is what is known of the last one: the files it changed, those that are different
// since, whether what is staged is as it left it, and which files it staged that are.
type attempt struct {
	did, since map[string]bool
	asStaged   bool
	staged     []string
	// The same for the person's files that are not in git. Those have trees of their own.
	didTo, sinceTo map[string]bool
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
	if last.didTo, last.sinceTo, err = c.lastToNotInGit(repoDir, mark); err != nil {
		return nil, err
	}
	for _, name := range did {
		last.did[name] = true
	}
	for _, name := range since {
		last.since[name] = true
	}
	staged, err := c.output("git write-tree", repoDir, "reading what is staged")
	if err != nil || !isHex(mark.Staged) {
		return last, c.ctx.Err()
	}
	last.asStaged = strings.TrimSpace(staged) == mark.Staged
	if last.staged, err = c.names(diffTrees+mark.staged()+" "+mark.Staged, repoDir, "comparing what is staged"); err != nil {
		return nil, err
	}
	other, err := c.names(diffTrees+mark.Staged+" "+strings.TrimSpace(staged), repoDir, "comparing what is staged")
	if err != nil {
		return nil, err
	}
	last.staged = subtract(last.staged, other)
	return last, nil
}

// noteEnd notes down how an attempt leaves the tree, also when the person has stopped it.
// When that does not work the mark says nothing of it, and the next attempt touches nothing.
//
// When its work stands, a request that the session has saved can go on with it.
func (r *SagaRunner) noteEnd(ctx context.Context, repoDir string, state *SagaState, chapter *Chapter, stands bool) {
	mark := chapter.Mark
	if mark == nil {
		return
	}
	if stands && r.Saved != nil {
		mark.Request = r.Saved()
	}
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), noteTime)
	defer cancel()
	c := commandCheckpointer{ctx: ctx, runner: r.Runner}
	tree, err := c.treeNow(repoDir, mark)
	if err != nil {
		return
	}
	did, err := c.between(repoDir, mark.base(), tree)
	if err != nil {
		return
	}
	place, err := c.place(repoDir, mark)
	if err != nil {
		return
	}
	now, err := c.noteNotInGit(repoDir, mark)
	if err != nil {
		return
	}
	had, err := c.fromIgnored(repoDir, mark, did)
	if err != nil {
		return
	}
	mark.FromIgnored = slices.Sorted(maps.Keys(had.from))
	staged, _ := c.output("git write-tree", repoDir, "noting what is staged")
	mark.After, mark.Staged, mark.Ended = tree, strings.TrimSpace(staged), place
	var commits, in []string
	if place != "" {
		if commits, err = c.commitsSince(repoDir, mark); err != nil {
			return
		}
	}
	if terminalSagaStop(state) == StopNone {
		r.hold(ctx, repoDir, chapter.Number, mark)
	} else {
		r.hold(ctx, repoDir, chapter.Number, &ChapterMark{})
	}
	then := "The next attempt takes that back; commit what you want to keep"
	if len(did)+len(now.gone)+len(now.changed) > 0 {
		in = append(in, "in your files")
	}
	if len(commits) > 0 {
		in = append(in, "in commits: "+engine.SomeNames(commits))
		then = "The next attempt takes that back, the commits as well; commit on top of them, or give them a branch, to keep them"
	}
	switch {
	case terminalSagaStop(state) != StopNone:
		then = "Nothing takes it back: this saga makes no other attempt"
	case mark.Request != "":
		then = "/resume goes on with it; a new attempt takes it back"
	}
	if len(in) > 0 {
		r.say("chapter %d: what it did so far is still %s. %s", chapter.Number, strings.Join(in, " and "), then)
	}
	c.say = r.say
	c.sayNotInGit(mark, now, "")
}

// markGoingOn is the mark for the attempt that this wake is to go on with: how the files are
// now, without what the attempt did. What the person did while it waited is in there, and so
// it is not the chapter's to commit, or to take back. When kolk cannot tell the two apart
// the attempt does not go on.
func (r *SagaRunner) markGoingOn(ctx context.Context, repoDir string, chapter *Chapter) (mark ChapterMark, goesOn bool, err error) {
	if chapter.Mark == nil || chapter.Mark.Request == "" || chapter.Mark.Request != r.GoOn {
		return mark, false, nil
	}
	c := commandCheckpointer{ctx: ctx, runner: r.Runner}
	if mark, err = c.MarkChapter(repoDir); err != nil {
		return mark, false, &notBegunError{err: err}
	}
	mark.Since = chapter.Mark.Since
	kept, err := c.without(repoDir, &mark, chapter.Mark)
	if err != nil {
		return mark, false, ctx.Err()
	}
	if len(kept) > 0 {
		r.say("chapter %d: you may have changed these while it waited, so they count as yours: %s", chapter.Number, engine.SomeNames(kept))
	}
	return mark, true, nil
}

// without has a new mark say that the files which an attempt changed are as they were when
// that began. Those that are different since, or in a commit by now, stay as they are in it,
// and the ones that are not committed are returned.
func (c commandCheckpointer) without(repoDir string, mark, old *ChapterMark) (kept []string, err error) {
	last, err := c.lastAttempt(repoDir, old)
	if err != nil {
		return nil, err
	}
	left, err := c.asItWasLeft(repoDir, old)
	if err != nil {
		return nil, err
	}
	changed, made, err := c.chapterPaths(repoDir, old)
	if err != nil {
		return nil, err
	}
	its := slices.DeleteFunc(slices.Sorted(maps.Keys(last.did)), func(name string) bool {
		return !last.alone(name) || last.inTheWay(repoDir, name)
	})
	kept = slices.DeleteFunc(subtract(append(changed, made...), its), func(name string) bool {
		return !last.did[name] && last.since[name] || name == sagaArtifactName
	})
	moved, err := c.HeadMoved(repoDir, old)
	if err != nil {
		return nil, err
	}
	if moved = moved && !left; moved {
		last.staged = nil // the person has made a commit of what was staged
		changed, made, err = c.chapterPaths(repoDir, &ChapterMark{Untracked: old.Untracked, Exact: old.Exact})
		if err != nil {
			return nil, err
		}
		open := append(changed, made...)
		its, kept = subtract(its, subtract(its, open)), subtract(kept, subtract(kept, open))
	}
	slices.Sort(kept)
	kept = slices.Compact(kept)
	asStaged := last.asStaged && !moved
	// Files of the person that the attempt has staged, or committed: they were neither staged
	// nor announced at the mark.
	unstaged := subtract(last.staged, its)
	for _, tree := range []string{old.staged(), old.base()} {
		names, err := c.names("git ls-tree -r -z --name-only "+tree, repoDir, "going on")
		if err != nil {
			return nil, err
		}
		unstaged = subtract(unstaged, names)
	}
	if len(its)+len(unstaged) == 0 && !left {
		return c.withoutNotInGit(repoDir, mark, old, last, kept)
	}

	// The two trees of the new mark, with those files as they are in the old one's.
	tree := func(now, then string, names []string) (string, error) {
		own, done, err := c.indexOf(repoDir, now)
		if err != nil {
			return "", err
		}
		defer done()
		if err := c.inParts(own.use+"git --literal-pathspecs reset -q "+then+" -- ", names, repoDir, "going on"); err != nil {
			return "", err
		}
		out, err := c.output(own.use+"git write-tree", repoDir, "going on")
		return strings.TrimSpace(out), err
	}
	files, err := tree(mark.base(), old.base(), append(unstaged, its...))
	if err != nil {
		return nil, err
	}
	staged := old.staged() + "^{tree}"
	if !asStaged {
		// The person has staged something since, so only what the attempt did goes back.
		if staged, err = tree(mark.staged(), old.staged(), append(subtract(last.staged, its), its...)); err != nil {
			return nil, err
		}
	}
	from := mark
	if left {
		// Its commits are the chapter's as well, to check and to take back.
		from, mark.Head, mark.Branch, mark.At, mark.waited = old, old.Head, old.Branch, old.At, map[string]bool{}
		for name := range last.did {
			mark.waited[name] = last.since[name]
		}
		for _, name := range kept {
			mark.waited[strings.TrimSuffix(name, "/")] = true
		}
	}
	out, err := c.output(fmt.Sprintf(commitScript, from.began(), staged, files), repoDir, "going on")
	if err != nil {
		return nil, err
	}
	mark.Snapshot = strings.TrimSpace(out)
	untracked := subtract(mark.untracked(), its)
	for _, name := range unstaged {
		if on, is := onDisk(repoDir, name); is {
			untracked = append(untracked, on) // with a slash, as git will list a repository
		}
	}
	mark.remember(untracked)
	return c.withoutNotInGit(repoDir, mark, old, last, kept)
}

const cannotTell = "chapter %d: kolk cannot tell what the last attempt did from what you did. All of it stays, and no chapter commits it%s"

// takeBackLastAttempt puts back what the last attempt at a chapter changed, but for what is
// different since. Its work is not for the next one to build on, and must not be in that
// one's commit as if it had been meant (V34.3e.1).
func (r *SagaRunner) takeBackLastAttempt(ctx context.Context, repoDir string, chapter *Chapter) error {
	mark, c := chapter.Mark, commandCheckpointer{ctx: ctx, runner: r.Runner, say: r.say}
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
	left, err := c.asItWasLeft(repoDir, mark)
	if err != nil {
		return fmt.Errorf("saga: chapter %d: reading the branch before retrying: %w", chapter.Number, err)
	}
	if moved && !left {
		// The chapter was committed and only the record of it was lost (the
		// artifact write after the commit failed), or the person has committed it, or done
		// something else with the commits that it had made.
		// Going back to the mark would revert committed work in the worktree; the retry
		// runs on what is there (V34.3e.3).
		did, _ := c.between(repoDir, mark.base(), mark.After)
		if !stopped && len(did) == 0 {
			c.sayNotAsTheyWere(repoDir, mark)
			return nil
		}
		changed, made, err := c.chapterPaths(repoDir, &ChapterMark{Untracked: mark.Untracked, Exact: mark.Exact})
		if err != nil {
			return fmt.Errorf("saga: chapter %d: reading what is not committed: %w", chapter.Number, err)
		}
		rest := subtract(did, subtract(did, append(changed, made...)))
		if len(rest) > 0 {
			r.say("chapter %d: resuming; HEAD moved since the chapter began, so its work stands. Not committed, and no chapter commits it: %s", chapter.Number, engine.SomeNames(rest))
		} else {
			r.say("chapter %d: resuming; HEAD moved since the chapter began, so its work stands", chapter.Number)
		}
		c.sayNotAsTheyWere(repoDir, mark)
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
		c.sayNotAsTheyWere(repoDir, mark)
		return nil
	}
	back, err := c.takeBack(repoDir, mark, last)
	if err == nil && left {
		err = c.takeBackCommits(repoDir, mark)
	}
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
