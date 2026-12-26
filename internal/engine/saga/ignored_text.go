package saga

import (
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"

	"github.com/onembyte/kolkrabbi/internal/shell"
)

// What git ignores is often a key, and a chapter can put its text where git sees it: it moves
// .env, or copies it. The name is a new one then, so kolk goes by the text. What it notes of
// that when a chapter begins is only in memory: a short key can be guessed from its hash.

// ignoredText is one of the files that git ignored when the chapter began.
type ignoredText struct {
	name     string
	size, at int64
	text     string // see textOf; none for one that is large, or that kolk may not read
	// again is set when the chapter has written it again with the same text, as one does that
	// builds. Then a copy can be of its own.
	again bool
}

// span is a time from when to when, in nanoseconds.
type span [2]int64

const (
	maxNoted    = 20000 // so many are looked at, those in the fewest folders first
	maxRead     = 1000  // and of so many, and none larger, the text is read
	maxReadSize = 64 << 10
	minSame     = 8 // two files with a text shorter than this can have it by chance
)

// noteTexts looks at files as they are now. What a package manager installs is no secret.
func (m *ChapterMark) noteTexts(repoDir string, names []string) {
	names = slices.DeleteFunc(slices.Clone(names), shell.InInstalled(repoDir))
	depth := func(i int) int { return strings.Count(names[i], "/") }
	sort.SliceStable(names, func(i, j int) bool { return depth(i) < depth(j) })
	read := 0
	for _, name := range names[:min(len(names), maxNoted)] {
		path := filepath.Join(repoDir, filepath.FromSlash(name))
		info, err := os.Lstat(path)
		if err != nil || !info.Mode().IsRegular() || info.Size() == 0 {
			continue
		}
		noted := ignoredText{name: name, size: info.Size(), at: info.ModTime().UnixNano()}
		if noted.size <= maxReadSize && read < maxRead {
			noted.text, _ = textOf(path, info, len(m.Head))
			read++
		}
		m.texts = append(m.texts, noted)
	}
}

// notBuilt forgets those that were last written while one of the chapters was at work.
func (m *ChapterMark) notBuilt(chapters []Chapter) {
	m.texts = slices.DeleteFunc(m.texts, func(was ignoredText) bool {
		return slices.ContainsFunc(chapters, func(chapter Chapter) bool {
			return slices.ContainsFunc(chapter.Worked, func(in span) bool { return in[0] <= was.at && was.at <= in[1] })
		})
	})
}

// now is the text that the file has under its own name, and whether nobody has written it
// since. One of another size is not read: it can have grown very large.
func (was ignoredText) now(repoDir string, length int) (text string, same bool) {
	path := filepath.Join(repoDir, filepath.FromSlash(was.name))
	info, err := os.Lstat(path)
	if err != nil || !info.Mode().IsRegular() || info.Size() != was.size {
		return "", false
	}
	if same = info.ModTime().UnixNano() == was.at; !same || was.text == "" {
		text, _ = textOf(path, info, length)
	}
	return text, same
}

// is reports whether a file has this text. One that was moved has its date as well.
func (was ignoredText) is(info fs.FileInfo, text string) bool {
	if info.ModTime().UnixNano() == was.at {
		return was.text == "" || was.text == text
	}
	return was.text == text && was.size >= minSame && !was.again
}

// fromTheirs is what a chapter has of the files that git ignored: from has the name of each file
// with the name of the one it is from, and texts what git calls their texts.
type fromTheirs struct{ from, texts map[string]string }

// fromIgnored finds those of files that have the text of one that git ignored, when that text
// is not in the commit that the chapter began on.
func (c commandCheckpointer) fromIgnored(repoDir string, mark *ChapterMark, files []string) (fromTheirs, error) {
	found := fromTheirs{map[string]string{}, map[string]string{}}
	sizes := map[int64][]ignoredText{}
	like := map[int64]bool{}
	infos := map[string]fs.FileInfo{}
	for _, name := range files {
		if info, err := os.Lstat(filepath.Join(repoDir, filepath.FromSlash(name))); err == nil && info.Mode().IsRegular() {
			infos[name], like[info.Size()] = info, true
		}
	}
	for _, was := range mark.texts {
		if was.text != "" || like[was.size] {
			text, same := was.now(repoDir, len(mark.Head))
			if was.text == "" {
				was.text = text
			}
			was.again = !same && text != "" && text == was.text
		}
		sizes[was.size] = append(sizes[was.size], was)
		if was.text != "" && was.size >= minSame && !was.again {
			found.texts[was.text] = was.name
		}
	}
	texts := map[string]string{}
	for name, info := range infos {
		if sizes[info.Size()] == nil {
			continue
		}
		path := filepath.Join(repoDir, filepath.FromSlash(name))
		text, err := textOf(path, info, len(mark.Head))
		if err != nil {
			return found, err // git cannot read it either
		}
		for _, was := range sizes[info.Size()] {
			if was.is(info, text) {
				found.from[name], texts[name] = was.name, text
				break
			}
		}
	}
	if len(found.from) == 0 {
		return found, nil
	}
	inGit, err := c.textsIn(repoDir, mark.began())
	if err != nil {
		return found, err
	}
	asGit, err := c.asGitHasThem(repoDir, slices.Sorted(maps.Keys(texts)))
	if err != nil {
		return found, err
	}
	for name, text := range texts {
		if inGit[text] || inGit[asGit[name]] {
			delete(found.from, name)
			continue
		}
		found.texts[text], found.texts[asGit[name]] = found.from[name], found.from[name]
	}
	return found, nil
}

// inCommit adds the files that have such a text in a commit of the chapter's own. Each of raw
// is ":mode mode object object status" and a name. It returns all of the names.
func (h fromTheirs) inCommit(raw []string) (names, with []string) {
	for i := 0; i+1 < len(raw); i += 2 {
		names = append(names, raw[i+1])
		if is := strings.Fields(raw[i]); len(is) == 5 && h.texts[is[3]] != "" {
			with = append(with, raw[i+1])
			h.from[raw[i+1]] = h.texts[is[3]]
		}
	}
	return names, with
}

// without are the names that have no such text.
func (h fromTheirs) without(names []string) []string {
	return slices.DeleteFunc(slices.Clone(names), func(name string) bool { return h.from[name] != "" })
}

// named has each name with the one it is from.
func (h fromTheirs) named(names []string) (named []string) {
	for _, name := range names {
		if from := h.from[name]; from != "" && from != name {
			name += " (" + from + ")"
		}
		named = append(named, name)
	}
	return named
}

// notInGit forgets the texts that are in the commit that the chapter began on.
func (c commandCheckpointer) notInGit(repoDir string, mark *ChapterMark, h fromTheirs) error {
	if len(h.texts) == 0 {
		return nil
	}
	inGit, err := c.textsIn(repoDir, mark.began())
	maps.DeleteFunc(h.texts, func(text, _ string) bool { return inGit[text] })
	return err
}

// textsIn are the names that git gives the texts in a tree.
func (c commandCheckpointer) textsIn(repoDir, tree string) (map[string]bool, error) {
	lines, err := c.names("git ls-tree -r -z "+tree, repoDir, "looking for other copies")
	texts := map[string]bool{}
	for _, line := range lines { // "100644 blob <hash>", a tab and the name
		about, _, _ := strings.Cut(line, "\t")
		texts[about[strings.LastIndexByte(about, ' ')+1:]] = true
	}
	return texts, err
}

// asGitHasThem returns what git calls the text of each file. It may have another text of one
// than the disk, with other line endings.
func (c commandCheckpointer) asGitHasThem(repoDir string, files []string) (map[string]string, error) {
	texts := map[string]string{}
	for part := range partsOf(files) {
		result, err := c.runner.Answer(c.ctx, "git hash-object -- "+quoteAll(part), repoDir)
		if err != nil {
			return nil, err
		}
		if lines := strings.Fields(result.Output); !result.failed() && len(lines) == len(part) {
			for i, name := range part {
				texts[name] = lines[i]
			}
		}
	}
	return texts, nil
}
