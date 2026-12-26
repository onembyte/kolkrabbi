package checkpoint

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strconv"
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

// Lost is what an undo says of a file whose text git has removed all the same, or a disk has
// damaged.
const Lost = "what it was before the turn is gone or damaged"

// onlyOne ends the reason why another file stays, when it has that text.
const onlyOne = ", and there is no other copy"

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

// unreadable reports which of the texts that a snapshot holds of these files are gone or
// damaged. It has git read each to its end: only then does it find that one is cut off, and
// a checkout has removed the file by that time.
func (s *Shadow) unreadable(ctx context.Context, files ...heldFile) (map[string]bool, error) {
	var ask []string
	for _, f := range files {
		if f.blob != "" && f.mode != "160000" {
			ask = append(ask, f.blob)
		}
	}
	lost := map[string]bool{}
	for len(ask) > 0 {
		read := textsRead{lost: lost}
		result, err := s.sh.Run(ctx, shell.Cmd{Command: "git cat-file --batch", Dir: s.workTree, Env: s.gitEnv(), Stdin: strings.NewReader(strings.Join(ask, "\n") + "\n"), Stdout: &read})
		if err == nil && result.OK() {
			break
		}
		if err != nil || ctx.Err() != nil || read.left == 0 {
			return nil, errors.New(failure(result, err))
		}
		// Git ends at a text that it cannot read on.
		lost[ask[read.whole]] = true
		ask = ask[read.whole+1:]
	}
	return lost, nil
}

// textsRead takes what git cat-file --batch writes: a line about each text, the text and the
// end of a line, or only a line when there is none.
type textsRead struct {
	line  []byte
	left  int64 // what is still to come of a text
	whole int   // how many it is done with
	lost  map[string]bool
}

func (r *textsRead) Write(p []byte) (int, error) {
	n := len(p)
	for len(p) > 0 {
		if r.left > 0 {
			part := min(r.left, int64(len(p)))
			if r.left, p = r.left-part, p[part:]; r.left == 0 {
				r.whole++
			}
			continue
		}
		line, rest, ended := bytes.Cut(p, []byte("\n"))
		r.line, p = append(r.line, line...), rest
		if !ended {
			break
		}
		name, about, _ := strings.Cut(string(r.line), " ") // "blob" and the size, or "missing"
		r.line = nil
		if about == "missing" {
			r.lost[name] = true
			r.whole++
			continue
		}
		size, err := strconv.ParseInt(strings.TrimPrefix(about, "blob "), 10, 64)
		if err != nil {
			return 0, err
		}
		r.left = size + 1
	}
	return n, nil
}

// oneUnreadable is for when reading them has failed: whether that is why.
func (s *Shadow) oneUnreadable(ctx context.Context, files ...heldFile) bool {
	lost, err := s.unreadable(ctx, files...)
	return err == nil && len(lost) > 0
}

// lookAgain is unreadable, after git has looked at the files once more: when one of them was
// only moved, its text is there.
func (s *Shadow) lookAgain(ctx context.Context, files []heldFile) (map[string]bool, error) {
	lost, err := s.unreadable(ctx, files...)
	if err != nil || len(lost) == 0 {
		return nil, err
	}
	if _, err := s.addAll(ctx); err != nil {
		return nil, err
	}
	return s.unreadable(ctx, files...)
}

// makeKept makes the folder: git complains about one that is not there.
func (s *Shadow) makeKept() error {
	return os.MkdirAll(filepath.Join(s.dir, keptFolder), 0o700)
}
