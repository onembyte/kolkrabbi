package checkpoint

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// movedFile is what a file or folder that git ignores became, when a command gave it
// another name, or copied it before the original went. No snapshot has the original, so
// what the turn seems to have made is all there is of it. A folder's name ends with a
// slash.
type movedFile struct {
	Name string `json:"name"`
	From string `json:"from"`
	Now  string `json:"now"` // how it was when the turn ended, as statOf says it
	// Left is the same for what had the old name by then.
	Left string      `json:"left"`
	Mode os.FileMode `json:"mode"` // the permissions of the original
}

// nameTaken ends the reason why a moved folder stays where it is.
const nameTaken = ", and there is another one now"

// Settled reports whether an undo of all can do no more about a file that was left.
func Settled(why string) bool {
	return slices.Contains([]string{Elsewhere, ClosedFolder, ClosedChanged, ClosedDeleted, Lost}, why) || strings.HasSuffix(why, nameTaken) || strings.HasSuffix(why, onlyOne)
}

// movedSince finds, among what differs from a snapshot and what differs from before, the
// files and folders that git ignored then under another name, where they are not as they
// were any more. When git cannot say what differs there are none.
func (s *Shadow) movedSince(ctx context.Context, before map[string]ignoredFile, commit string) (moved []movedFile) {
	gone := map[int64][]string{} // by size, so that few are compared with each new file
	for name, was := range before {
		if was.gone(s.absolute(name)) {
			gone[sizeOf(was.info)] = append(gone[sizeOf(was.info)], name)
		}
	}
	if len(gone) == 0 {
		return nil
	}
	for _, names := range gone {
		slices.Sort(names)
	}
	names, err := s.ChangedSince(ctx, commit)
	if err != nil {
		return nil
	}
	ignored, _ := s.fields(ctx, listIgnored, nil)
	for _, name := range ignored {
		if was, known := before[name]; !known || was.gone(s.absolute(name)) {
			names = append(names, name)
		}
	}
	seen, found := map[string]bool{}, map[string]bool{}
	for _, name := range names {
		// The file, and each folder on the way to it.
		for ; name != "" && !seen[name]; name = name[:strings.LastIndexByte(strings.TrimSuffix(name, "/"), '/')+1] {
			seen[name] = true
			path := s.absolute(name)
			info, err := os.Stat(path)
			if err != nil {
				continue
			}
			from, text := "", ""
			for _, one := range gone[sizeOf(info)] {
				was := before[one]
				if !was.isNow(path, info, &text) {
					continue
				}
				if from == "" || found[from] && !found[one] {
					from = one
				}
				if os.SameFile(was.info, info) { // not only alike
					from = one
					break
				}
			}
			if from != "" {
				found[from] = true
				now, _ := statOf(path)
				left, _ := statOf(s.absolute(from))
				moved = append(moved, movedFile{Name: name, From: from, Now: now, Left: left, Mode: before[from].info.Mode().Perm()})
			}
		}
	}
	return moved
}

// sizeOf is the size of a file, and the same for every folder.
func sizeOf(info os.FileInfo) int64 {
	if info.IsDir() {
		return -1
	}
	return info.Size()
}

// gone reports whether what was at path is something else now, or nothing.
func (f ignoredFile) gone(path string) bool {
	if !f.info.IsDir() {
		return f.became(path) != ""
	}
	now, err := os.Stat(path)
	return err != nil || !os.SameFile(f.info, now)
}

// isNow reports whether it is what has the name path now. A file is known by its text,
// or by its size and the time of its last write when that was not read. A folder is
// known by something in it, because the number that tells folders apart is used again
// when one is deleted. text keeps the fingerprint of path.
func (f ignoredFile) isNow(path string, now os.FileInfo, text *string) bool {
	switch {
	case f.info.IsDir():
		for _, was := range f.inside {
			is, err := os.Lstat(filepath.Join(path, was.Name()))
			if err == nil && is.Size() == was.Size() && is.ModTime().Equal(was.ModTime()) {
				return true
			}
		}
		return false
	case !now.Mode().IsRegular():
		return false
	case f.hash == "":
		return f.info.ModTime().Equal(now.ModTime())
	}
	if *text == "" {
		*text = fingerprint(path)
	}
	return *text == f.hash
}

// movedIn are the files that a turn moved, with those of the turns after it: their
// record goes as well. The last come first, because of two that have the same name now
// the first is what counts.
func (s *Store) movedIn(turn int) (moved []movedFile) {
	for t := s.turn; t >= turn; t-- {
		for i := len(s.spans[t]) - 1; i >= 0; i-- {
			moved = append(moved, s.spans[t][i].Moved...)
		}
	}
	return moved
}

// bringBack gives moved files their old names, before anything else is put back. It
// returns the names that are back, and why the others stay where they are: the old name
// is taken, or they changed since. Then nothing may remove them. For an undo of all, a
// file that has the old name now is no reason, and nor is what is in later: the names
// that changed after the turn. modes are the permissions of the files that were there,
// for what is put back in their place.
func (s *Store) bringBack(turn int, moved []movedFile, all bool, later map[string]bool) (back []string, stays map[string]string, modes map[string]os.FileMode) {
	stays = map[string]string{}
	var names []string
	for _, m := range moved {
		names = append(names, m.Name)
	}
	modes = s.shadow.modesOf(names)
	for i, m := range moved {
		name := m.Name
		at, old := s.shadow.absolute(name), s.shadow.absolute(m.From)
		now, _ := statOf(at)
		there, _ := statOf(old)
		if now == missing || slices.Contains(names[:i], name) || slices.Contains(back, m.From) {
			continue
		}
		if now != folder && there != folder && fingerprint(at) == fingerprint(old) {
			continue // somebody put it back
		}
		changed := now != m.Now || now == folder && under(name, later)
		free := there == missing || there != folder && now != folder && (all || there == m.Left)
		locked, lock := unlock(s.shadow.workTree, strings.TrimSuffix(name, "/"), strings.TrimSuffix(m.From, "/"))
		if changed || !free || len(locked) > 0 || !s.shadow.giveName(at, m.From, m.Mode) {
			stays[name] = "what " + m.From + " was before the turn"
			if there == folder && now == folder {
				stays[name] += nameTaken
			} else if len(locked) > 0 {
				stays[name] += notAllowed
			}
			lock()
			continue
		}
		back = append(back, m.From)
		s.shadow.dropEmptyFolders(strings.TrimSuffix(name, "/"))
		lock()
		for t := turn; t <= s.turn; t++ {
			for _, span := range s.spans[t] {
				delete(span.Ignored, m.From)
			}
		}
	}
	return back, stays, modes
}

// giveName moves what is at path to a name in the project, over a file or an empty
// folder that has it, gives a file these permissions, and reports whether it could.
func (s *Shadow) giveName(path, name string, mode os.FileMode) bool {
	to := s.absolute(name)
	if !s.reachable(strings.TrimSuffix(name, "/")) || isFolder(to) && !clearEmpty(to) || os.MkdirAll(filepath.Dir(to), 0o755) != nil {
		return false
	}
	if os.Rename(path, to) != nil {
		return false
	}
	if info, err := os.Lstat(to); err == nil && info.Mode().IsRegular() { // a copy may have others
		_ = os.Chmod(to, mode)
	}
	return true
}

// under reports whether one of names is in the folder.
func under(folder string, names map[string]bool) bool {
	for name := range names {
		if strings.HasPrefix(name, folder) {
			return true
		}
	}
	return false
}

// isOrIn reports whether name is one of these, or in a folder that is.
func isOrIn(name string, these []string) bool {
	for _, one := range these {
		if name == one || strings.HasSuffix(one, "/") && strings.HasPrefix(name, one) {
			return true
		}
	}
	return false
}
