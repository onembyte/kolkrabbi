package checkpoint

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/onembyte/kolkrabbi/internal/atomicfile"
	"github.com/onembyte/kolkrabbi/internal/shell"
)

// takeOut takes out of a file each thing the turn did to it, the last one first,
// and leaves what somebody else did. When the two cannot be told apart it touches
// nothing and returns why. The file is read, changed and written in one go, so that
// a change made during a long undo is not written over.
func (s *Shadow) takeOut(ctx context.Context, name string, steps []heldFile) (why string, err error) {
	locked, lock := unlock(s.workTree, name)
	defer lock()
	if locked[name] {
		return Locked, nil
	}
	at := s.absolute(name)
	info, err := os.Lstat(at)
	if err != nil {
		return "", err
	}
	now, err := onDisk(at)
	if err != nil {
		return "", err
	}
	if now.Not != "" {
		return changedLater, nil
	}
	text, perm := now.Text, info.Mode().Perm()
	for _, step := range slices.Backward(steps) {
		before, err := s.version(ctx, step)
		var after Version
		if err == nil {
			after, err = s.version(ctx, step.after())
		}
		if err != nil {
			if s.oneRemoved(ctx, step, step.after()) {
				return Removed, nil
			}
			return "", err
		}
		// A file that the turn made or removed has no two versions to compare, and
		// one that is not text has no lines.
		if !before.There || !after.There || before.Not != "" || after.Not != "" {
			return changedLater, nil
		}
		if before.Executable != after.Executable {
			perm = runnable(perm, before.Executable)
		}
		var apart bool
		if text, apart, err = s.merge(ctx, text, after.Text, before.Text); err != nil {
			return "", fmt.Errorf("checkpoint: taking the turn out of %s: %w", name, err)
		}
		if !apart {
			return samePlace, nil
		}
	}
	if text == now.Text && perm == info.Mode().Perm() {
		return "", nil
	}
	if err := atomicfile.WriteBeneath(s.workTree, at, []byte(text), perm); err != nil {
		return "", fmt.Errorf("checkpoint: writing %s: %w", name, err)
	}
	return "", nil
}

// runnable gives who may read a file the right to run it, or takes it from all.
func runnable(perm os.FileMode, yes bool) os.FileMode {
	if yes {
		return perm | perm&0o444>>2
	}
	return perm &^ 0o111
}

// merge brings into a text what leads from one version to another, and reports
// whether that was possible: it is not where the text changed in the same place.
func (s *Shadow) merge(ctx context.Context, text, from, to string) (string, bool, error) {
	dir, err := os.MkdirTemp(s.dir, "merge-")
	if err != nil {
		return "", false, err
	}
	defer func() { _ = os.RemoveAll(dir) }()
	for name, body := range map[string]string{"text": text, "from": from, "to": to} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o600); err != nil {
			return "", false, err
		}
	}
	var merged strings.Builder
	result, err := s.sh.Run(ctx, shell.Cmd{Command: "git merge-file -p -q text from to", Dir: dir, Env: s.gitEnv(), Stdout: &merged})
	switch {
	case err != nil:
		return "", false, err
	case result.OK():
		return merged.String(), true, nil
	case result.ExitCode > 0 && result.ExitCode <= 127: // so many places are in the way
		return "", false, nil
	}
	return "", false, errors.New(failure(result, nil))
}
