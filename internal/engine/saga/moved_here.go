package saga

import (
	"crypto/sha1"
	"crypto/sha256"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/onembyte/kolkrabbi/internal/shell"
)

// A chapter can also move a file, from another place in the project or from outside of it.
// That is the person's, and it can be the only one there is. A file keeps its date when it is
// moved, so one that was last written before the chapter began is not the chapter's text.
// When that text is nowhere else, a rollback does not delete it.

const onlyMoved = "The chapter has put these here and has not written them. They may be the only copies, so they stay: %s"

// onlyCopies are those of files that the chapter has not written, and whose text is neither
// in the mark nor in a file of the person's that is still there.
func (c commandCheckpointer) onlyCopies(repoDir string, mark *ChapterMark, files []string) (only []string, err error) {
	if mark.Since == 0 {
		return nil, nil // a mark of an earlier version does not say
	}
	began, at := time.Unix(0, mark.Since), func(name string) string { return filepath.Join(repoDir, filepath.FromSlash(name)) }
	installed := shell.InInstalled(repoDir)
	old := map[string]fs.FileInfo{}
	for _, name := range files {
		info, err := os.Lstat(at(name))
		switch {
		case err != nil || installed(name):
		case info.IsDir():
			if c.lostRepository(repoDir, mark) || holdsOlder(at(name), began) {
				only = append(only, name)
			}
		case info.Size() > 0 && info.ModTime().Before(began):
			old[name] = info
		}
	}
	if len(old) == 0 {
		return only, nil
	}
	base, _, err := mark.compareWith()
	if err != nil {
		return nil, err
	}
	if err := mark.keeps(); err != nil {
		return nil, err
	}
	texts, kept := map[string]bool{}, map[string]bool{}
	const what = "looking for other copies"
	size := 0
	for _, tree := range []string{base, mark.Kept} {
		if tree == "" {
			continue
		}
		lines, err := c.names("git ls-tree -r -z "+tree, repoDir, what)
		if err != nil {
			return nil, err
		}
		for _, line := range lines { // "100644 blob <hash>", a tab and the name
			about, name, _ := strings.Cut(line, "\t")
			text := about[strings.LastIndexByte(about, ' ')+1:]
			texts[text], kept[name], size = true, tree == mark.Kept, len(text)
		}
	}
	// Of each that is not found: its text as it is on disk.
	open := map[string]string{}
	var regular []string
	for name, info := range old {
		text, err := textOf(at(name), info, size)
		if err != nil {
			only = append(only, name) // its text cannot be looked for
		} else if !texts[text] {
			open[name] = text
			if info.Mode().IsRegular() {
				regular = append(regular, name)
			}
		}
	}
	// Git may have another text of a file than the disk, with other line endings.
	for part := range partsOf(regular) {
		result, err := c.runner.Answer(c.ctx, "git hash-object -- "+quoteAll(part), repoDir)
		if err != nil {
			return nil, err
		}
		if lines := strings.Fields(result.Output); !result.failed() && len(lines) == len(part) {
			for i, name := range part {
				if texts[lines[i]] {
					delete(open, name)
				}
			}
		}
	}
	if len(open) > 0 {
		others, err := c.names("git ls-files -z --others --ignored --exclude-standard", repoDir, what)
		if err != nil {
			return nil, err
		}
		sizes := map[int64][]string{}
		for name := range open {
			sizes[old[name].Size()] = append(sizes[old[name].Size()], name)
		}
		for _, other := range append(others, mark.untracked()...) {
			info, err := os.Lstat(at(other))
			if err != nil || info.IsDir() || kept[other] || old[other] != nil || sizes[info.Size()] == nil {
				continue
			}
			if text, err := textOf(at(other), info, size); err == nil {
				for _, name := range sizes[info.Size()] {
					if open[name] == text {
						delete(open, name)
					}
				}
			}
		}
	}
	for name := range open {
		only = append(only, name)
	}
	slices.Sort(only)
	return only, nil
}

// textOf is the name that git gives the text of a file, or to where a link goes. It is of the
// length that the names in this repository have.
func textOf(path string, info fs.FileInfo, length int) (string, error) {
	h := sha1.New()
	if length == 2*sha256.Size {
		h = sha256.New()
	}
	if info.Mode()&fs.ModeSymlink != 0 {
		to, err := os.Readlink(path)
		_, _ = fmt.Fprintf(h, "blob %d\x00%s", len(to), to)
		return fmt.Sprintf("%x", h.Sum(nil)), err
	}
	file, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer func() { _ = file.Close() }()
	_, _ = fmt.Fprintf(h, "blob %d\x00", info.Size())
	_, err = io.Copy(h, file)
	return fmt.Sprintf("%x", h.Sum(nil)), err
}

// lostRepository reports whether a repository of the person's inside the project is gone. Any
// other that the chapter has made can be a copy of that, with new dates.
func (c commandCheckpointer) lostRepository(repoDir string, mark *ChapterMark) bool {
	return slices.ContainsFunc(append(mark.untracked(), mark.ignored...), func(name string) bool {
		_, is := onDisk(repoDir, name)
		return strings.HasSuffix(name, "/") && !is
	})
}

// holdsOlder reports whether there is a file in a folder that was last written before. Git
// shares objects between a repository and its clone, so theirs say nothing.
func holdsOlder(folder string, began time.Time) bool {
	installed := shell.InInstalled(folder)
	return nil != filepath.WalkDir(folder, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err // kolk cannot tell
		}
		name, err := filepath.Rel(folder, path)
		if err != nil {
			return err
		}
		if entry.IsDir() {
			if name == filepath.Join(".git", "objects") || name != "." && installed(filepath.ToSlash(name)+"/x") {
				return filepath.SkipDir
			}
			return nil
		}
		if info, err := entry.Info(); err != nil || info.Size() > 0 && info.ModTime().Before(began) {
			return fs.ErrExist
		}
		return nil
	})
}

// inPlaceOf are the files that go when git puts a file back: what has its name, what is in a
// folder that has it, and a file that is where one of its folders was.
func inPlaceOf(repoDir, name string) (files []string) {
	for i, r := range name {
		if r == '/' {
			if on, is := onDisk(repoDir, name[:i]); is && !strings.HasSuffix(on, "/") {
				return []string{on}
			}
		}
	}
	on, is := onDisk(repoDir, name)
	if !is || !strings.HasSuffix(on, "/") {
		return []string{name}
	}
	root := filepath.Join(repoDir, filepath.FromSlash(name))
	_ = filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		in, _ := filepath.Rel(repoDir, path)
		in = filepath.ToSlash(in)
		if entry == nil || !entry.IsDir() {
			files = append(files, in)
			return nil
		}
		if _, no := os.Lstat(filepath.Join(path, ".git")); err != nil || no == nil {
			files = append(files, in+"/")
			return filepath.SkipDir
		}
		return nil
	})
	return files
}

// clearFor has git keep a copy of what the chapter has moved to where files are to be put
// back. It returns those files that can be, and what stays because git can keep no copy.
func (c commandCheckpointer) clearFor(repoDir string, mark *ChapterMark, names []string) (free, stays []string, err error) {
	var there []string
	for _, name := range names {
		there = append(there, inPlaceOf(repoDir, name)...)
	}
	only, err := c.onlyCopies(repoDir, mark, there)
	if err != nil || len(only) == 0 {
		return names, nil, err
	}
	git, done, err := c.ownFiles(repoDir)
	if err != nil {
		return nil, nil, err
	}
	defer done()
	tree, stays, err := c.keep(git, repoDir, only)
	if err != nil {
		return nil, nil, err
	}
	c.sayWayBack("The chapter had put these over files of yours, and has not written them", "one again", tree, subtract(only, stays))
	return notInTheWay(names, stays), stays, nil
}

// notInTheWay are the names that can be put back while others stay.
func notInTheWay(names, stays []string) []string {
	return slices.DeleteFunc(slices.Clone(names), func(name string) bool {
		return slices.ContainsFunc(stays, func(other string) bool {
			other = strings.TrimSuffix(other, "/")
			return other == name || strings.HasPrefix(other, name+"/") || strings.HasPrefix(name, other+"/")
		})
	})
}
