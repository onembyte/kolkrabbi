package cli

import (
	"bytes"
	"context"
	"strings"

	"github.com/onembyte/kolkrabbi/internal/shell"
)

// uncommittedFiles builds the look the engine asks for at the start of a turn.
//
// It reuses what the saga already does — `git status --porcelain` — rather than
// growing a second way to ask the same question. It reads the **user's own**
// repository, which is a different thing from the shadow store's `GIT_DIR`:
// that one records snapshots, this one reports what the person has not
// committed.
//
// Everything about it fails quietly. A directory that is not a repository, a
// machine without git, a command that errors: all mean "nothing to say", never
// a failed turn. Dirty-tree awareness is a courtesy, and a courtesy that can
// break a turn is a defect.
func uncommittedFiles(root string) func(context.Context) []string {
	sh := shell.New()
	return func(ctx context.Context) []string {
		var out bytes.Buffer // git also warns, about a folder it may not open for one
		result, err := sh.Run(ctx, shell.Cmd{Command: "git status --porcelain -z", Dir: root, Stdout: &out})
		if err != nil || !result.OK() || result.ExitCode != 0 {
			return nil
		}
		// Each is "XY name" and a zero byte. After a rename or a copy the old name is a
		// field of its own; the new one is what is on disk now.
		var files []string
		for fields := strings.Split(out.String(), "\x00"); len(fields) > 0; fields = fields[1:] {
			if len(fields[0]) < 4 {
				continue
			}
			files = append(files, shownName(fields[0][3:]))
			if strings.ContainsAny(fields[0][:2], "RC") && len(fields) > 1 {
				fields = fields[1:]
			}
		}
		return files
	}
}
