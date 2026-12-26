//go:build !windows

package atomicfile

import (
	"io/fs"
	"os"
	"path/filepath"
	"syscall"
	"testing"
	"time"
)

// owned is a file or a folder of some user.
type owned struct {
	mode fs.FileMode
	uid  uint32
}

func (o owned) Name() string       { return "it" }
func (o owned) Size() int64        { return 0 }
func (o owned) Mode() fs.FileMode  { return o.mode }
func (o owned) ModTime() time.Time { return time.Time{} }
func (o owned) IsDir() bool        { return o.mode.IsDir() }
func (o owned) Sys() any           { return &syscall.Stat_t{Uid: o.uid} }

// In a folder with the sticky bit, as /tmp has, everybody can make files, and only the owner
// of a file or of the folder can remove one or put another in its place.
func TestInAStickyFolderAFileIsItsOwners(t *testing.T) {
	t.Parallel()
	const me, they, others = 501, 0, 70
	const shared = fs.ModeDir | 0o777
	for name, c := range map[string]struct {
		folder, file owned
		me           int
		want         bool
	}{
		"theirs, in theirs":           {owned{shared | fs.ModeSticky, they}, owned{0o666, they}, me, true},
		"theirs, in that of others":   {owned{shared | fs.ModeSticky, others}, owned{0o666, they}, me, true},
		"mine, in theirs":             {owned{shared | fs.ModeSticky, they}, owned{0o644, me}, me, false},
		"theirs, in mine":             {owned{shared | fs.ModeSticky, me}, owned{0o644, they}, me, false},
		"theirs, and it is no sticky": {owned{shared, they}, owned{0o644, they}, me, false},
		"theirs, and kolk is root":    {owned{shared | fs.ModeSticky, others}, owned{0o644, others}, 0, false},
	} {
		if got := onlyTheirs(c.folder, c.file, c.me); got != c.want {
			t.Errorf("%s: %v", name, got)
		}
	}

	// A folder of one's own can have the bit, too.
	dir := t.TempDir()
	if err := os.Chmod(dir, 0o777|os.ModeSticky); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "mine"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if IsLocked(filepath.Join(dir, "mine")) || IsLocked(filepath.Join(dir, "nothing")) {
		t.Error("a file of my own is locked")
	}
}

// The system has such files itself. This only looks at them.
func TestSomebodyElsesFileInASharedFolderIsLocked(t *testing.T) {
	t.Parallel()
	if os.Geteuid() == 0 {
		t.Skip("root may change all of them")
	}
	for _, folder := range []string{"/private/tmp", "/tmp", "/var/tmp"} {
		about, err := os.Lstat(folder)
		if err != nil || about.Mode()&os.ModeSticky == 0 || about.Sys().(*syscall.Stat_t).Uid == uint32(os.Geteuid()) {
			continue
		}
		entries, err := os.ReadDir(folder)
		if err != nil {
			continue
		}
		for _, entry := range entries {
			info, err := entry.Info()
			if err != nil {
				continue // it is gone by now
			}
			mine := info.Sys().(*syscall.Stat_t).Uid == uint32(os.Geteuid())
			at := filepath.Join(folder, entry.Name())
			if locked := IsLocked(at); locked == mine {
				if _, err := os.Lstat(at); err == nil {
					t.Errorf("%s is mine: %v, and it is locked: %v", at, mine, locked)
				}
			}
			if !mine {
				return
			}
		}
	}
	t.Skip("nobody else has a file in a shared folder here")
}
