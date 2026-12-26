package saga

import (
	"context"
	"os"
	"path/filepath"
	"strings"

	"github.com/onembyte/kolkrabbi/internal/shell"
)

// A mark is made of git's objects, and nothing in the repository leads to them. Git removes
// such objects after some weeks, and an attempt can wait for longer than that; with
// `git gc --prune=now` they go at once, and a chapter may run that itself. Then nothing of
// the person's could be put back.
//
// So they are in a pack of their own, with a file beside it that has git keep it. A fetch
// does the same while it runs. A name in the repository would do too, but others see those,
// and `git push --mirror` sends them, with all that the person has not committed.

// heldFor begins what such a file says. The working tree that it is for comes after it,
// because all those of a repository share the packs.
const heldFor = "kolk chapter "

// hold has git keep what the mark is made of, and nothing that was held before for this
// working tree. A mark with nothing in it lets go of all of it: git then does with it what
// it does with anything that nobody needs.
func (c commandCheckpointer) hold(repoDir string, mark *ChapterMark) error {
	at, err := c.places(repoDir)
	if err != nil {
		return err
	}
	tree := "."
	if _, err := os.Stat(filepath.Join(at.own, "commondir")); err == nil {
		tree = linkedTrees + filepath.Base(at.own)
	}
	objects := ""
	for _, object := range []string{mark.Snapshot, mark.Kept, mark.After, mark.Staged, mark.KeptAfter} {
		if isHex(object) {
			objects += object + "\n"
		}
	}
	pack := ""
	if objects != "" {
		if isHex(mark.Head) {
			// The branch, or its log, has git keep that. Its files have to be named too: beside
			// a tree, git leaves out nothing for a commit.
			objects += "^" + mark.Head + "\n^" + mark.Head + "^{tree}\n"
		}
		command := "printf %s " + shell.Quote(objects) + " | git pack-objects --quiet --revs --stdout --window=0 | git index-pack --stdin --keep=" + shell.Quote(heldFor+tree)
		if pack, err = c.output(command, repoDir, "having git keep them"); err != nil {
			return err
		}
		_, pack, _ = strings.Cut(strings.TrimSpace(pack), "\t")
	}
	folder := filepath.Join(at.objects, "pack")
	packs, _ := os.ReadDir(folder) // there is none before the first pack
	for _, entry := range packs {
		if !strings.HasSuffix(entry.Name(), ".keep") || entry.Name() == "pack-"+pack+".keep" {
			continue
		}
		file := filepath.Join(folder, entry.Name())
		text, _ := os.ReadFile(file)
		held, is := strings.CutPrefix(strings.TrimSpace(string(text)), heldFor)
		if is && (held == tree || strings.HasPrefix(held, linkedTrees) && gone(filepath.Join(at.common, filepath.FromSlash(held)))) {
			if err := os.Remove(file); err != nil {
				return err
			}
		}
	}
	return nil
}

const linkedTrees = "worktrees/"

func gone(path string) bool {
	_, err := os.Stat(path)
	return os.IsNotExist(err)
}

// hold is for the mark of the chapter at work. That goes on without it.
func (r *SagaRunner) hold(ctx context.Context, repoDir string, chapter int, mark *ChapterMark) {
	err := commandCheckpointer{ctx: ctx, runner: r.Runner}.hold(repoDir, mark)
	if err != nil && ctx.Err() == nil {
		r.say("chapter %d: do not run git gc before it is over, because it could remove what kolk needs to take the chapter back: %s", chapter, strings.TrimPrefix(err.Error(), "saga: "))
	}
}
