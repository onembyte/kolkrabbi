package shell

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// broughtIn are the files in a task's tree that are older than the tree and not in root,
// by their names in it. Git wrote all that the tree began with, and the task did not write
// these either: it moved them in, from a folder of the person's or out of an archive, and
// nothing says that there is another. What a package manager installs is left out. It has
// old dates too, and can be had again.
func broughtIn(root, dir string) (names []string) {
	first, err := os.Stat(filepath.Join(dir, ".git")) // git writes it before the files
	if err != nil {
		return nil
	}
	_ = filepath.WalkDir(dir, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return nil //nolint:nilerr // a folder that cannot be read; the others can
		}
		if entry.IsDir() {
			if path != dir && installed(path) {
				return filepath.SkipDir
			}
			return nil
		}
		name := strings.TrimPrefix(path, dir+string(filepath.Separator))
		info, err := entry.Info()
		if err == nil && info.Mode().IsRegular() && info.ModTime().Before(first.ModTime()) && !sameFile(info, filepath.Join(root, name)) {
			names = append(names, filepath.ToSlash(name))
		}
		return nil
	})
	return names
}

// installed reports whether a package manager keeps the folder: npm, Python or Composer.
func installed(folder string) bool {
	if filepath.Base(folder) == "node_modules" {
		return true
	}
	for _, its := range []string{"pyvenv.cfg", "composer/installed.json"} {
		if _, err := os.Stat(filepath.Join(folder, its)); err == nil {
			return true
		}
	}
	return false
}

// sameFile reports whether the file at path has this size and date, as a copy that keeps
// the date has. Some disks round a date to two seconds.
func sameFile(info os.FileInfo, path string) bool {
	other, err := os.Lstat(path)
	return err == nil && other.Mode().IsRegular() && other.Size() == info.Size() &&
		other.ModTime().Sub(info.ModTime()).Abs() <= 2*time.Second
}

// written is when the file at path was last written, or no time when there is none.
func written(path string) time.Time {
	info, err := os.Lstat(path)
	if err != nil || !info.Mode().IsRegular() {
		return time.Time{}
	}
	return info.ModTime()
}

// among reports whether name is one of these, or in a folder that is. A folder may have
// a slash at its end.
func among(name string, these []string) bool {
	for _, one := range these {
		if name == one || strings.HasPrefix(name, strings.TrimSuffix(one, "/")+"/") {
			return true
		}
	}
	return false
}
