package checkpoint

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/onembyte/kolkrabbi/internal/shell"
)

// A snapshot borrows what the project's repository has already. Git keeps that for as long as
// something there leads to it: a commit, or what is staged. The rest it removes after some
// weeks, and at once with `git gc --prune=now`. So the store has copies of its own of what is
// in a snapshot and not in the person's last commit.

// keptFolder is where those are. It is a folder of objects of its own, because git copies
// nothing into the store that it can borrow.
const keptFolder = "kept"

// Removed is what an undo says of a file whose text git has removed all the same.
const Removed = "git has removed what it was before the turn"

// keep copies them. It may fail: before an undo writes over a file it looks whether it has
// what goes there.
func (s *Shadow) keep(ctx context.Context, tree string) {
	if tree == s.kept {
		return
	}
	var last strings.Builder
	result, err := s.sh.Run(ctx, shell.Cmd{Command: "git rev-parse --quiet --verify " + shell.Quote("HEAD^{tree}"), Dir: s.workTree, Stdout: &last})
	from := strings.TrimSpace(last.String())
	if err != nil {
		return
	}
	if !result.OK() { // there is no commit yet
		if from, err = s.answer(ctx, "git mktree", strings.NewReader("")); err != nil {
			return
		}
		from = strings.TrimSpace(from)
	}
	if from != tree {
		fields, err := s.fields(ctx, "git diff-tree -r -t"+compareOptions+from+" "+tree, nil)
		if err != nil {
			return
		}
		borrowed := []string{tree}
		for i := 0; i+1 < len(fields); i += 2 {
			if f := heldAs(fields[i], fields[i+1]).after(); f.blob != "" && f.mode != "160000" {
				borrowed = append(borrowed, f.blob)
			}
		}
		borrowed = slices.DeleteFunc(borrowed, func(object string) bool {
			in := filepath.Join(object[:2], object[2:])
			return isThere(filepath.Join(s.dir, "objects", in)) || isThere(filepath.Join(s.dir, keptFolder, in))
		})
		if len(borrowed) > 0 {
			const pack = "git pack-objects --quiet --stdout --window=0 | GIT_OBJECT_DIRECTORY="
			command := pack + shell.Quote(filepath.Join(s.dir, keptFolder)) + " git unpack-objects -q"
			if _, err := s.answer(ctx, command, strings.NewReader(strings.Join(borrowed, "\n")+"\n")); err != nil {
				return
			}
		}
	}
	s.kept = tree
}

// removed reports which of the texts that a snapshot holds of these files are gone.
func (s *Shadow) removed(ctx context.Context, files ...heldFile) (map[string]bool, error) {
	var ask strings.Builder
	for _, f := range files {
		if f.blob != "" && f.mode != "160000" {
			ask.WriteString(f.blob + "\n")
		}
	}
	if ask.Len() == 0 {
		return nil, nil
	}
	answer, err := s.answer(ctx, "git cat-file --batch-check", strings.NewReader(ask.String()))
	gone := map[string]bool{}
	for _, line := range strings.Split(answer, "\n") {
		if blob, is := strings.CutSuffix(line, " missing"); is {
			gone[blob] = true
		}
	}
	return gone, err
}

// oneRemoved is for when reading them has failed: whether that is why.
func (s *Shadow) oneRemoved(ctx context.Context, files ...heldFile) bool {
	gone, err := s.removed(ctx, files...)
	return err == nil && len(gone) > 0
}

// lookAgain is removed, after git has looked at the files once more: when one of them was
// only moved, its text is there.
func (s *Shadow) lookAgain(ctx context.Context, files []heldFile) (map[string]bool, error) {
	gone, err := s.removed(ctx, files...)
	if err != nil || len(gone) == 0 {
		return nil, err
	}
	if _, err := s.addAll(ctx); err != nil {
		return nil, err
	}
	return s.removed(ctx, files...)
}

// makeKept makes the folder: git complains about one that is not there.
func (s *Shadow) makeKept() error {
	return os.MkdirAll(filepath.Join(s.dir, keptFolder), 0o700)
}
