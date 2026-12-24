package shell

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/onembyte/kolkrabbi/internal/atomicfile"
)

// chmodInTree is os.Chmod, but for the tests.
var chmodInTree = os.Chmod

// openFolders has kolk look into all of a task's tree, and remove it. A task can leave
// folders that nobody may write to, as the module cache of Go is, or that are closed, and
// git passes over those with a warning. It returns the ones that stay closed, which are
// somebody else's, as a container leaves them: by their names in the tree, with a slash at
// the end.
func openFolders(dir string) (closed []string) {
	_ = filepath.WalkDir(dir, func(path string, entry fs.DirEntry, err error) error {
		// A folder is asked about before it is read, and again when it cannot be.
		if err != nil {
			if path != dir {
				name := strings.TrimPrefix(path, dir+string(filepath.Separator))
				closed = append(closed, filepath.ToSlash(name)+"/")
			}
		} else if entry.IsDir() && !atomicfile.MayWriteIn(path) {
			if info, err := entry.Info(); err == nil {
				_ = chmodInTree(path, info.Mode()|0o700)
			}
		}
		return nil
	})
	return closed
}
