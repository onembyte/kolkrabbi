//go:build !windows

package atomicfile

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"syscall"
)

// MayWriteIn reports whether kolk may look into a folder and change what is in it.
func MayWriteIn(folder string) bool { return syscall.Access(folder, 7) == nil }

// IsLocked reports whether kolk cannot put another file in the place of this one, though it
// may write to the folder. The permissions of the file do not matter for that. But it can be
// one that nobody may change, or one that only its owner may remove.
func IsLocked(path string) bool {
	if errors.Is(syscall.Access(path, 2), syscall.EPERM) {
		return true
	}
	file, err := os.Lstat(path)
	if err != nil {
		return false
	}
	folder, err := os.Stat(filepath.Dir(path))
	return err == nil && onlyTheirs(folder, file, os.Geteuid())
}

// onlyTheirs reports whether a file is not for me to remove: in a folder with the sticky
// bit, as /tmp has, that is up to its owner and to the owner of the folder.
func onlyTheirs(folder, file fs.FileInfo, me int) bool {
	if me == 0 || folder.Mode()&fs.ModeSticky == 0 {
		return false
	}
	for _, info := range []fs.FileInfo{folder, file} {
		if about, known := info.Sys().(*syscall.Stat_t); !known || int(about.Uid) == me {
			return false
		}
	}
	return true
}
