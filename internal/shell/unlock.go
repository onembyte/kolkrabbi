package shell

import (
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/onembyte/kolkrabbi/internal/atomicfile"
)

// Unlock has kolk write to the folders that these files are in, where it may: a program can
// make a folder read only that is the person's own. The names are from root, with forward
// slashes. One that ends in a slash is a folder, with all that is in it. Unlock returns
// those that cannot be changed all the same, and what gives the folders their permissions
// back. Chmod is os.Chmod, but for the tests.
func Unlock(chmod func(string, os.FileMode) error, root string, names ...string) (locked map[string]bool, lock func()) {
	type folder struct {
		path string
		mode os.FileMode
	}
	root = RealPath(root) // it can have been given by the name of a link
	locked = map[string]bool{}
	var opened []folder
	free := map[string]bool{} // what is known of each folder
	open := func(at string) (is, may bool) {
		if may, known := free[at]; known {
			return true, may
		}
		info, err := os.Lstat(at)
		if err != nil || !info.IsDir() {
			return false, false
		}
		may = atomicfile.MayWriteIn(at)
		if mode := info.Mode() & (os.ModePerm | os.ModeSetuid | os.ModeSetgid | os.ModeSticky); !may && chmod(at, mode|0o700) == nil {
			opened = append(opened, folder{at, mode})
			may = atomicfile.MayWriteIn(at)
		}
		free[at] = may
		return true, may
	}
	for _, name := range names {
		// The last folder on the way that is there is the one that counts.
		is, may := open(root)
		inside := strings.TrimSuffix(name, "/")
		for i, r := range inside {
			if r != '/' {
				continue
			}
			on, this := open(filepath.Join(root, filepath.FromSlash(name[:i])))
			if !on {
				break
			}
			is, may = on, this
		}
		at := filepath.Join(root, filepath.FromSlash(inside))
		if is && !may || atomicfile.IsLocked(at) {
			locked[name] = true
			continue
		}
		if inside == name {
			continue
		}
		// A folder is asked for before it is read, so one that was closed is open by then.
		_ = filepath.WalkDir(at, func(path string, _ fs.DirEntry, _ error) error {
			if on, may := open(path); on && !may || !on && atomicfile.IsLocked(path) {
				locked[name] = true
				return fs.SkipAll
			}
			return nil
		})
	}
	return locked, func() {
		for _, f := range slices.Backward(opened) {
			if info, err := os.Lstat(f.path); err == nil && info.IsDir() {
				_ = chmod(f.path, f.mode)
			}
		}
	}
}
