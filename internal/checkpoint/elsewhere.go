package checkpoint

import (
	"context"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/onembyte/kolkrabbi/internal/shell"
)

// Why an undo leaves a file that a command brought into the project: from a folder
// beside it, from one that git ignores, or out of an archive. The turn did not write
// it, and nothing says that there is another.
const (
	Elsewhere     = "last written before that work began, so it may be the only copy"
	ElsewhereOver = "what is there now was last written before that work began, so it may be the only copy"
)

// snapshotMessage says in a snapshot when it was begun, which is before anything that
// it is the beginning of. Git itself notes no more than the second.
func snapshotMessage(turn int, began time.Time) string {
	return fmt.Sprintf("kolk snapshot: turn %d began %d", turn, began.UnixNano())
}

// began is when a snapshot was begun, and long ago for one that does not say.
func (s *Shadow) began(ctx context.Context, commit string) (time.Time, error) {
	said, err := s.fields(ctx, "git cat-file commit "+shell.Quote(commit), nil)
	if err != nil {
		return time.Time{}, fmt.Errorf("checkpoint: reading when the snapshot was taken: %w", err)
	}
	_, at, _ := strings.Cut(strings.Join(said, ""), " began ")
	at, _, _ = strings.Cut(at, "\n")
	nanoseconds, _ := strconv.ParseInt(strings.TrimSpace(at), 10, 64)
	return time.Unix(0, nanoseconds), nil
}

// fromElsewhere finds those of files that are older than the snapshot and have a text
// that is nowhere in it, and says why each stays. A text that is in it was only moved or
// copied, and what is back has it again; and so was that of a file here that git ignores.
func (s *Shadow) fromElsewhere(ctx context.Context, commit string, files []heldFile) (map[string]string, error) {
	if len(files) == 0 {
		return nil, nil
	}
	began, err := s.began(ctx, commit)
	if err != nil {
		return nil, err
	}
	var old strings.Builder
	found := map[string]string{}
	for _, f := range files {
		path := s.absolute(f.name)
		info, err := os.Lstat(path)
		switch {
		case err != nil || info.IsDir() || !info.ModTime().Before(began) || !s.reachable(f.name):
		case !isClosed(path):
			old.WriteString(f.name + "\x00")
		case f.kind == Created: // its text cannot be looked for
			found[f.name] = Elsewhere
		}
	}
	if old.Len() == 0 {
		return found, nil
	}
	err = s.fromSnapshot(ctx, commit, func(git indexed) error {
		held, err := git.fields(ctx, "git ls-files -s -z")
		if err != nil {
			return err
		}
		texts := map[string]bool{}
		for _, line := range held { // "100644 blob 0", a tab and the name
			if parts := strings.Fields(line); len(parts) > 1 {
				texts[parts[1]] = true
			}
		}
		if err := git.run(ctx, "git update-index --add --replace -z --stdin", old.String()); err != nil {
			return err
		}
		now, err := git.fields(ctx, "git diff-index --cached"+compareOptions+shell.Quote(commit))
		for i := 1; i < len(now); i += 2 {
			switch f := heldAs(now[i-1], now[i]); {
			case f.kind == Deleted || texts[f.after().blob]:
			case f.kind == Created:
				found[f.name] = Elsewhere
			default:
				found[f.name] = ElsewhereOver
			}
		}
		return err
	})
	if err != nil {
		return nil, fmt.Errorf("checkpoint: comparing the new files with the snapshot: %w", err)
	}
	return found, s.dropCopies(ctx, found)
}

// dropCopies takes out of found what has the text of a file that git ignores.
func (s *Shadow) dropCopies(ctx context.Context, found map[string]string) error {
	if len(found) == 0 {
		return nil
	}
	ignored, err := s.fields(ctx, listAllIgnored, nil)
	if err != nil {
		return fmt.Errorf("checkpoint: listing the files git ignores: %w", err)
	}
	sizes, same := map[int64]bool{}, map[string][]string{} // the names by their text
	for name := range found {
		at := s.absolute(name)
		if info, err := os.Lstat(at); err == nil && info.Mode().IsRegular() && !isClosed(at) {
			sizes[info.Size()] = true
			text := fingerprint(at)
			same[text] = append(same[text], name)
		}
	}
	for _, other := range ignored {
		at := s.absolute(other)
		info, err := os.Lstat(at)
		if err != nil || !info.Mode().IsRegular() || !sizes[info.Size()] || found[other] != "" {
			continue
		}
		for _, name := range same[fingerprint(at)] {
			delete(found, name)
		}
	}
	return nil
}

// inTheWayOf reports whether one of files, which is gone, cannot come back while name is
// there: one of the two is a folder of the other's name.
func inTheWayOf(files []heldFile, name string) bool {
	for _, f := range files {
		if strings.HasPrefix(f.name, name+"/") || strings.HasPrefix(name, f.name+"/") {
			return true
		}
	}
	return false
}
