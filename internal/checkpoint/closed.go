package checkpoint

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strconv"
	"strings"
	"syscall"
)

// What an undo says of a file or folder that kolk may not read, such as one that a
// container made as another user. No snapshot has it, so what was in it is not known.
const (
	Closed        = "kolk may not read it, or could not when the turn ended"
	ClosedFolder  = "a folder that kolk may not look into, or could not when the turn ended"
	ClosedChanged = "changed, and kolk could not read it before the turn"
	ClosedDeleted = "deleted, and kolk could not read it before the turn"
)

// closedFile is what a comparison says of one, in words that follow "it is".
const closedFile = "a file that kolk may not read"

// closedLeft is heldFile.left for a file that was closed at the later of two moments.
const closedLeft = "closed"

// closedNames are the files and folders that kolk could not read at one moment. A
// folder has a slash at the end and stands for all that is in it.
type closedNames map[string]bool

func (c closedNames) has(name string) bool {
	if len(c) == 0 {
		return false
	}
	for i, r := range name {
		if r == '/' && c[name[:i+1]] {
			return true
		}
	}
	return c[name]
}

// isGone reports whether an error says that there is nothing at a path.
func isGone(err error) bool { return os.IsNotExist(err) || errors.Is(err, syscall.ENOTDIR) }

// isClosed reports whether something is at path that kolk may not read, or may be. Of a
// folder that can be listed and not entered it says so of each thing in it.
func isClosed(path string) bool {
	info, err := os.Lstat(path)
	switch {
	case err != nil:
		return !isGone(err)
	case !info.IsDir() && !info.Mode().IsRegular(): // opening a pipe would wait for ever
		return false
	}
	f, err := os.Open(path)
	if err != nil {
		return !isGone(err)
	}
	_ = f.Close()
	return false
}

// addAll has the store's index describe the tree as it is now, and returns what kolk may
// not read, which is not in it. Git adds the rest when it is told to, and says that it
// failed, or complains about a folder. Then it is asked again without those, so that
// anything else it cannot add is still a failure: an undo would delete it.
func (s *Shadow) addAll(ctx context.Context) (closedNames, error) {
	const add = "git add -A --ignore-errors"
	result, err := s.git(ctx, add)
	if err == nil && !result.OK() && s.linkRepositories(ctx) {
		result, err = s.git(ctx, add)
	}
	if err == nil && result.OK() && result.Output == "" {
		return nil, nil
	}
	closed, dropped, listing := s.closedNow(ctx)
	if listing != nil || len(closed) == 0 {
		if err == nil && result.OK() {
			return nil, listing
		}
		return nil, errors.New(failure(result, err))
	}
	if _, err := s.fields(ctx, "git update-index --force-remove -z --stdin", zeroEnded(dropped)); err != nil {
		return nil, err
	}
	rest := []string{"."}
	for name := range closed {
		rest = append(rest, ":(exclude,literal)"+name)
	}
	_, err = s.fields(ctx, "git add -A --pathspec-from-file=- --pathspec-file-nul", zeroEnded(rest))
	return closed, err
}

func zeroEnded(names []string) *strings.Reader {
	if len(names) == 0 {
		return strings.NewReader("")
	}
	return strings.NewReader(strings.Join(names, "\x00") + "\x00")
}

// closedNow finds what kolk may not read among what git could not add, and the names in
// the index that are of it.
func (s *Shadow) closedNow(ctx context.Context) (closed closedNames, dropped []string, err error) {
	closed = closedNames{}
	lists := map[string][]string{}
	for _, of := range []string{"--cached", "--modified", "--others --exclude-standard", "--others --exclude-standard --directory"} {
		if lists[of], err = s.fields(ctx, "git ls-files -z "+of, nil); err != nil {
			return nil, nil, err
		}
	}
	looked := map[string]bool{}
	for _, name := range lists["--cached"] {
		for i, r := range name {
			if folder := name[:i+1]; r == '/' && !looked[folder] {
				looked[folder] = true
				if !closed.has(folder) && isClosed(s.absolute(folder)) {
					closed[folder] = true
				}
			}
		}
	}
	for _, name := range lists["--others --exclude-standard --directory"] {
		if strings.HasSuffix(name, "/") {
			s.closedIn(name, closed)
		}
	}
	for _, name := range append(lists["--modified"], lists["--others --exclude-standard"]...) {
		if !strings.HasSuffix(name, "/") && !closed.has(name) && isClosed(s.absolute(name)) {
			closed[name] = true
		}
	}
	for _, name := range lists["--cached"] {
		if closed.has(name) {
			dropped = append(dropped, name)
		}
	}
	return closed, dropped, nil
}

// closedIn looks for closed folders in one that git has nothing of.
func (s *Shadow) closedIn(folder string, closed closedNames) {
	path := s.absolute(folder)
	if isClosed(path) {
		closed[folder] = true
		return
	}
	entries, _ := os.ReadDir(path)
	for _, entry := range entries {
		if entry.IsDir() {
			s.closedIn(folder+entry.Name()+"/", closed)
		}
	}
}

// inMessage writes the names into the message of a snapshot, one on a line. A name can
// have any byte in it but one.
func (c closedNames) inMessage() string {
	var lines strings.Builder
	for _, name := range slices.Sorted(maps.Keys(c)) {
		lines.WriteString("\n" + strconv.QuoteToASCII(name))
	}
	if lines.Len() == 0 {
		return ""
	}
	return "\n" + lines.String()
}

func closedInMessage(message string) closedNames {
	closed := closedNames{}
	for _, line := range strings.Split(message, "\n") {
		if name, err := strconv.Unquote(line); err == nil {
			closed[name] = true
		}
	}
	return closed
}

// closedAt is what was closed when each of these snapshots was taken. They say so
// themselves, for a session that goes on another day.
func (s *Shadow) closedAt(ctx context.Context, commits ...string) ([]closedNames, error) {
	var ask []string
	for _, commit := range commits {
		if _, known := s.closed[commit]; !known {
			ask = append(ask, commit)
		}
	}
	if len(ask) > 0 {
		said, err := s.fields(ctx, "git -c log.showSignature=false log --no-walk --stdin -z --format=%H%n%B", strings.NewReader(strings.Join(ask, "\n")+"\n"))
		if err != nil {
			return nil, fmt.Errorf("checkpoint: reading what the snapshots do not have: %w", err)
		}
		for _, one := range said {
			commit, message, _ := strings.Cut(one, "\n")
			s.closed[commit] = closedInMessage(message)
		}
	}
	at := make([]closedNames, len(commits))
	for i, commit := range commits {
		at[i] = s.closed[commit]
	}
	return at, nil
}

// closedSince is all that was closed at one of these snapshots.
func (s *Shadow) closedSince(ctx context.Context, commits ...string) (closedNames, error) {
	at, err := s.closedAt(ctx, commits...)
	all := closedNames{}
	for _, closed := range at {
		maps.Copy(all, closed)
	}
	return all, err
}

// withClosed corrects what two snapshots say. Nothing is known of what was closed at the
// first. What was closed at the second is not gone; how it was left is not known.
func withClosed(files []heldFile, before, after closedNames) []heldFile {
	if len(before)+len(after) == 0 {
		return files
	}
	files = slices.DeleteFunc(files, func(f heldFile) bool { return before.has(f.name) })
	var known []string
	for i, f := range files {
		if after.has(f.name) {
			files[i].kind, files[i].left = Edited, closedLeft
			known = append(known, f.name)
		}
	}
	for name := range after {
		if !before.has(name) && !slices.ContainsFunc(known, func(k string) bool { return isOrIn(k, []string{name}) }) {
			files = append(files, heldFile{name: name, kind: Created, left: closedLeft})
		}
	}
	sort.Slice(files, func(i, j int) bool { return files[i].name < files[j].name })
	return files
}

// openFolders opens those that closed files are in, where it may, and reports
// whether it opened one.
func (s *Shadow) openFolders(files []heldFile) (opened bool) {
	for _, f := range files {
		for i, r := range f.name {
			if r != '/' || f.left != closedLeft {
				continue
			}
			folder := s.absolute(f.name[:i])
			if info, err := os.Lstat(folder); err == nil && info.IsDir() && info.Mode().Perm()&0o500 != 0o500 {
				opened = chmodFolder(folder, info.Mode().Perm()|0o700) == nil || opened
			}
		}
	}
	return opened
}

// removeMade removes the files that git does not have, but for those in stays and what
// was closed. It goes on after one that it cannot remove, and says so of the first.
func (s *Shadow) removeMade(ctx context.Context, stays []string, closed closedNames) error {
	made, failed := s.fields(ctx, "git ls-files -z --others --exclude-standard", nil)
	stay := map[string]bool{}
	for _, name := range stays {
		stay[name] = true
	}
	for _, name := range made {
		if strings.HasSuffix(name, "/") || stay[name] || closed.has(name) { // or a repository of its own
			continue
		}
		if err := os.Remove(s.absolute(name)); err != nil && !isGone(err) && failed == nil {
			failed = err
		}
		s.dropEmptyFolders(name)
	}
	return failed
}

// closedFolders are the folders that were closed at a later snapshot of a turn, or of one
// after it, and not when it began. An undo cannot tell what is in them.
func (s *Store) closedFolders(ctx context.Context, turn int, commit string) ([]string, error) {
	commits := []string{commit}
	for t, spans := range s.spans {
		for _, span := range spans {
			for _, c := range []string{span.From, span.To} {
				if t >= turn && c != "" && c != commit {
					commits = append(commits, c)
				}
			}
		}
	}
	at, err := s.shadow.closedAt(ctx, commits...)
	if err != nil {
		return nil, err
	}
	var folders []string
	for _, closed := range at[1:] {
		for name := range closed {
			if strings.HasSuffix(name, "/") && !at[0].has(name) && isFolder(filepath.Clean(s.shadow.absolute(name))) {
				folders = append(folders, name)
			}
		}
	}
	return folders, nil
}
