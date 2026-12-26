//go:build !windows

package shell

import (
	"os"
	"path/filepath"
	"syscall"
	"testing"
)

// The folder may be written to, and still a file in it is not for kolk to replace. The
// system has such files itself: this only asks about one.
func TestUnlockLeavesSomebodyElsesFileInASharedFolder(t *testing.T) {
	t.Parallel()
	if os.Geteuid() == 0 {
		t.Skip("root may change all of them")
	}
	for _, folder := range []string{"/private/tmp", "/tmp", "/var/tmp"} {
		about, err := os.Lstat(folder)
		if err != nil || about.Mode()&os.ModeSticky == 0 || about.Sys().(*syscall.Stat_t).Uid == uint32(os.Geteuid()) {
			continue
		}
		theirs, err := filepath.Glob(filepath.Join(folder, "*"))
		if err != nil {
			t.Fatal(err)
		}
		for _, at := range theirs {
			info, err := os.Lstat(at)
			if err != nil || info.Sys().(*syscall.Stat_t).Uid == uint32(os.Geteuid()) {
				continue
			}
			name := filepath.Base(at)
			locked, lock := Unlock(func(path string, _ os.FileMode) error {
				t.Errorf("it changes the permissions of %s", path)
				return os.ErrPermission
			}, folder, name, "nothing-of-this-name")
			lock()
			if _, err := os.Lstat(at); err == nil && (len(locked) != 1 || !locked[name]) {
				t.Errorf("of %s and a file that is not there it says %v", at, locked)
			}
			return
		}
	}
	t.Skip("nobody else has a file in a shared folder here")
}
