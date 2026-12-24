package checkpoint

import (
	"context"
	"fmt"
	"maps"
	"os"
	"slices"
)

// What an undo says of a file that git ignores, when it was not kolk's own edit that
// changed it. No snapshot has such a file, so there is nothing to put back.
const (
	IgnoredDeleted = "deleted"
	IgnoredChanged = "changed"
	IgnoredEarlier = "changed before kolk edited it; only kolk's edit is taken out"
)

// MaxIgnored is how many of them are noted for each time that a turn ran.
const MaxIgnored = 100

// Of so many files, and none larger, the text is read to tell whether they changed.
// The time of the last write says it for the others.
const (
	maxHashed     = 500
	maxHashedSize = 64 << 10
)

// ignoredFile is one state of a file that git ignores.
type ignoredFile struct {
	stat string // missing when it is not there; an empty folder is no loss either
	hash string // empty when its text was not read
	info os.FileInfo
	// closed is set for one that git does not ignore: kolk may not read it.
	closed bool
	// inside are some of the things in a folder, to know the folder by.
	inside []os.FileInfo
}

const (
	listAllIgnored = "git ls-files -z --others --ignored --exclude-standard"
	listIgnored    = listAllIgnored + " --directory" // a folder is one name
)

// ignored is how the files that git ignores are now, by name. A folder it ignores is
// one of them, with a slash at the end; it is not looked into. What was read before
// and has not been written since is not read again. When git cannot say there are
// none, and an undo names none. What was closed when the snapshot was taken is one of
// them too: no snapshot has it either.
func (s *Shadow) ignored(ctx context.Context, before map[string]ignoredFile, commit string) map[string]ignoredFile {
	names, _ := s.fields(ctx, listIgnored, nil)
	closed, _ := s.closedSince(ctx, commit)
	names = slices.AppendSeq(names, maps.Keys(closed))
	now := map[string]ignoredFile{}
	read := 0
	for _, name := range names {
		path := s.absolute(name)
		stat, size := statOf(path)
		if stat == missing {
			continue
		}
		f := ignoredFile{stat: stat}
		if was := before[name]; was.stat == stat {
			f = was
		}
		f.closed = closed[name]
		f.info, _ = os.Stat(path)
		if f.info == nil { // gone in between
			continue
		}
		if f.info.IsDir() {
			f.inside = someIn(path, 16)
		} else if f.hash == "" && size <= maxHashedSize && read < maxHashed && !isClosed(path) {
			f.hash = fingerprint(path)
			read++
		}
		now[name] = f
	}
	return now
}

func statOf(path string) (stat string, size int64) {
	info, err := os.Stat(path)
	if err != nil {
		return missing, 0
	}
	if !info.IsDir() {
		return fmt.Sprint(info.Size(), " ", info.ModTime().UnixNano()), info.Size()
	}
	if len(someIn(path, 1)) == 0 {
		return missing, 0
	}
	return folder, 0
}

// folder is what statOf says of a folder with something in it.
const folder = "folder"

// someIn are so many of the things in a folder, or none when it is empty or cannot be
// looked into.
func someIn(path string, many int) []os.FileInfo {
	dir, err := os.Open(path)
	if err != nil {
		return nil
	}
	defer func() { _ = dir.Close() }()
	inside, _ := dir.Readdir(many)
	return inside
}

// became is what happened to the file at path since it was f: one of the words above,
// or nothing.
func (f ignoredFile) became(path string) string {
	stat, _ := statOf(path)
	now, _ := os.Stat(path)
	switch {
	case stat == f.stat && (f.hash == "" || os.SameFile(f.info, now)): // two can be written at the same time
		return ""
	case stat == missing:
		return IgnoredDeleted
	case f.hash != "" && f.hash == fingerprint(path):
		return ""
	}
	return IgnoredChanged
}

// noteIgnored records what became of the files that git ignored when the turn began,
// or went on. Those that kolk edited have a copy.
func (s *Store) noteIgnored(span *Span) {
	var deleted, changed []string
	for name, was := range s.ignored {
		switch how := was.became(s.shadow.absolute(name)); {
		case how == "" || s.hasCopy(name):
		case how == IgnoredDeleted:
			deleted = append(deleted, name)
		default:
			changed = append(changed, name)
		}
	}
	slices.Sort(deleted) // a folder comes before what is in it
	slices.Sort(changed)
	for i, name := range append(deleted, changed...) {
		how := IgnoredChanged
		if i < len(deleted) {
			how = IgnoredDeleted
		}
		if s.ignored[name].closed {
			how = map[string]string{IgnoredDeleted: ClosedDeleted, IgnoredChanged: ClosedChanged}[how]
		}
		if len(span.Ignored) < MaxIgnored && !span.inDeleted(name) {
			span.note(name, how)
		}
	}
}

// hasCopy reports whether kolk copied the file in this turn, by the name it had then.
func (s *Store) hasCopy(name string) bool {
	return slices.ContainsFunc(s.entries, func(e Entry) bool {
		was, inside := s.inProject(e.Real)
		return e.Turn == s.turn && inside && was == name
	})
}

// inDeleted reports whether a folder that name is in is noted already.
func (p *Span) inDeleted(name string) bool {
	for i, c := range name {
		if c == '/' && i < len(name)-1 && p.Ignored[name[:i+1]] != "" {
			return true
		}
	}
	return false
}

func (p *Span) note(name, how string) {
	if p.Ignored == nil {
		p.Ignored = map[string]string{}
	}
	p.Ignored[name] = how
}

// noteEarlier records that something changed a file that git ignores before kolk's
// first edit of it in this turn: the copy that is about to be made has that in it.
func (s *Store) noteEarlier(path string) {
	name := s.nameOf(path)
	was, known := s.ignored[name]
	spans := s.spans[s.turn]
	if !known || !s.running || len(spans) == 0 || s.hasCopy(name) {
		return
	}
	switch was.became(path) {
	case IgnoredDeleted:
		spans[len(spans)-1].note(name, IgnoredDeleted)
	case IgnoredChanged:
		spans[len(spans)-1].note(name, IgnoredEarlier)
	}
}

// lost are the files that git ignores which are not as they were before a turn and
// cannot be put back, with those of the turns after it: their record goes as well.
func (s *Store) lost(turn int) map[string]string {
	lost := map[string]string{}
	for t := turn; t <= s.turn; t++ {
		for _, span := range s.spans[t] {
			for name, how := range span.Ignored {
				lost[name] = how
			}
		}
	}
	for name, how := range lost {
		stat, _ := statOf(s.shadow.absolute(name))
		if stat == missing {
			lost[name] = IgnoredDeleted
			if how == ClosedChanged || how == ClosedDeleted {
				lost[name] = ClosedDeleted
			}
		} else if how == IgnoredDeleted || how == ClosedDeleted { // somebody put it back
			delete(lost, name)
		}
	}
	return lost
}
