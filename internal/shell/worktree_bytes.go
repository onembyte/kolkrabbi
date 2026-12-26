package shell

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// NoConversion are the attributes that turn off all that git can do to a file on its way
// in and out: other line endings, a version's name in $Id$, another encoding, and a
// filter, which takes the output out of a notebook or puts a large file somewhere else.
const NoConversion = "* -text -ident -filter !working-tree-encoding\n"

// ownBytes is a folder that git can use as a repository and that converts nothing. The
// tree of a task belongs to the person's repository, where git holds what it makes of a
// file: with it a task would begin with other bytes than the person has, and a patch would
// write other bytes than the task did. So the files as they are go here, and the patch
// that brings them over is applied from here. It is in the folder that git keeps for the
// tree, and removes with it.
type ownBytes string

// bytesOf is where they are for the tree at dir.
func bytesOf(ctx context.Context, dir string) (ownBytes, error) {
	at, err := gitPath(ctx, dir, "kolk")
	return ownBytes(at), err
}

// start is the file that names the tree object the task began with. An earlier version
// has none.
func (o ownBytes) start() string { return filepath.Join(string(o), "start") }

// env has git put new objects here. Those of the person's repository are read.
func (o ownBytes) env() []string {
	return []string{"GIT_OBJECT_DIRECTORY=" + filepath.Join(string(o), "objects")}
}

// noteStart notes down the files of the tree at dir, which are as the task finds them.
func noteStart(ctx context.Context, repo, dir string) error {
	o, err := bytesOf(ctx, dir)
	if err != nil {
		return err
	}
	if err := o.make(ctx, repo); err != nil {
		return err
	}
	index, err := newOwnIndex(dir, o.env())
	if err != nil {
		return err
	}
	defer index.remove()
	index.git(ctx, nil, "read-tree", "HEAD")
	index.takeBytes(ctx)
	id := index.git(ctx, nil, "write-tree")
	if index.err != nil {
		return index.err
	}
	return os.WriteFile(o.start(), id, 0o600)
}

// make writes the little that git takes for a repository. The person's own settings are
// read too: how their disk keeps names, links and permissions is in there.
func (o ownBytes) make(ctx context.Context, repo string) error {
	objects, err := ObjectDir(ctx, repo)
	if err != nil {
		return err
	}
	theirs, err := gitPath(ctx, repo, "config")
	if err != nil {
		return err
	}
	config := "[include]\n\tpath = " + inQuotes(theirs) + "\n"
	if format, err := git(ctx, repo, nil, nil, "rev-parse", "--show-object-format"); err == nil && strings.TrimSpace(string(format)) != "sha1" {
		config = "[core]\n\trepositoryFormatVersion = 1\n[extensions]\n\tobjectFormat = " + strings.TrimSpace(string(format)) + "\n" + config
	}
	if err := os.MkdirAll(filepath.Join(string(o), "refs"), 0o700); err != nil {
		return err
	}
	for _, file := range [][2]string{
		{"HEAD", "ref: refs/heads/none\n"}, {"config", config},
		{"info/attributes", NoConversion}, {"objects/info/alternates", objects + "\n"},
	} {
		path := filepath.Join(string(o), file[0])
		if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
			return err
		}
		if err := os.WriteFile(path, []byte(file[1]), 0o600); err != nil {
			return err
		}
	}
	return nil
}

// patchPart is a part of a patch, and what git has to be told to apply it.
type patchPart struct {
	text []byte
	env  []string
}

// parts are what a landing applies. The files go to root byte for byte, as they are in the
// tree. Those of git-lfs go through the person's repository, where git-lfs is set up.
func (o ownBytes) parts(root string, patch []byte) []patchPart {
	files, named := largeFilesApart(patch)
	return []patchPart{{files, []string{"GIT_DIR=" + string(o), "GIT_WORK_TREE=" + root}}, {named, nil}}
}

// applyParts writes all of the parts to root, or nothing. ready runs when it is known that
// they fit, and before any of it is written.
func applyParts(ctx context.Context, root string, parts []patchPart, ready func() error) error {
	apply := func(how ...string) error {
		for _, part := range parts {
			if len(bytes.TrimSpace(part.text)) == 0 {
				continue
			}
			if _, err := git(ctx, root, part.text, part.env, append([]string{"apply", "--whitespace=nowarn", "--binary"}, how...)...); err != nil {
				return err
			}
		}
		return nil
	}
	if err := apply("--check", "-"); err != nil {
		return err
	}
	if err := ready(); err != nil {
		return err
	}
	return apply("-")
}

// largeFilesApart takes the files that git-lfs keeps out of a patch.
func largeFilesApart(patch []byte) (files, named []byte) {
	const next, pointer = "\ndiff --git ", "version https://git-lfs.github.com/spec/"
	for len(patch) > 0 {
		one := patch
		if end := bytes.Index(patch, []byte(next)); end >= 0 {
			one = patch[:end+1]
		}
		patch = patch[len(one):]
		if slices.ContainsFunc([]string{"\n ", "\n+", "\n-"}, func(line string) bool { return bytes.Contains(one, []byte(line+pointer)) }) {
			named = append(named, one...)
		} else {
			files = append(files, one...)
		}
	}
	return files, named
}

// ownIndex is an index that only kolk reads. The one of the tree stays as it is.
type ownIndex struct {
	dir, path string
	env       []string
	err       error // the first one; nothing runs after it
}

func newOwnIndex(dir string, env []string) (*ownIndex, error) {
	file, err := os.CreateTemp("", "kolk-index-*")
	if err != nil {
		return nil, err
	}
	index := &ownIndex{dir: dir, path: file.Name(), env: append([]string{"GIT_INDEX_FILE=" + file.Name()}, env...)}
	_ = file.Close()
	// git wants to create the index itself; an empty existing file reads as a
	// corrupt one.
	index.remove()
	return index, nil
}

func (x *ownIndex) remove() { _ = os.Remove(x.path) }

func (x *ownIndex) git(ctx context.Context, stdin []byte, args ...string) (out []byte) {
	if x.err == nil {
		out, x.err = git(ctx, x.dir, stdin, x.env, args...)
	}
	return out
}

// takeBytes puts the files that git converts into the index as they are.
func (x *ownIndex) takeBytes(ctx context.Context) {
	var names []string
	modes := map[string]string{}
	for _, entry := range zeroTerminated(x.git(ctx, nil, "ls-files", "--stage", "-z")) {
		about, name, _ := strings.Cut(entry, "\t")
		// A sparse checkout has some only in the index.
		if strings.HasPrefix(about, "100") && isFile(filepath.Join(x.dir, name)) {
			names = append(names, name)
			modes[name], _, _ = strings.Cut(about, " ")
		}
	}
	if x.err == nil {
		names, x.err = converted(ctx, x.dir, names)
	}
	if len(names) == 0 || x.err != nil {
		return
	}
	var list, entries bytes.Buffer
	for _, name := range names {
		list.WriteString(inQuotes(name) + "\n")
	}
	ids := strings.Fields(string(x.git(ctx, list.Bytes(), "hash-object", "-w", "--no-filters", "--stdin-paths")))
	for i, id := range ids {
		entries.WriteString(modes[names[i]] + " " + id + "\t" + names[i] + "\x00")
	}
	x.git(ctx, entries.Bytes(), "update-index", "-z", "--index-info")
}

// converted is which of these files git may hold in another form. What git-lfs keeps is
// not among them: its bytes come back as they were, and there can be very many.
func converted(ctx context.Context, dir string, names []string) (these []string, err error) {
	if len(names) == 0 {
		return nil, nil
	}
	if out, err := git(ctx, dir, nil, nil, "config", "--get", "core.autocrlf"); err == nil &&
		!slices.Contains([]string{"false", "no", "off", "0"}, strings.ToLower(strings.TrimSpace(string(out)))) {
		return names, nil
	}
	out, err := git(ctx, dir, []byte(strings.Join(names, "\x00")+"\x00"), nil, "check-attr", "-z", "--stdin",
		"text", "crlf", "eol", "ident", "filter", "working-tree-encoding")
	said := strings.Split(string(out), "\x00") // the name, the attribute, its value
	for i := 0; i+2 < len(said); i += 3 {
		name, attribute, value := said[i], said[i+1], said[i+2]
		if value == "unspecified" || value == "unset" || attribute == "filter" && value == "lfs" ||
			len(these) > 0 && these[len(these)-1] == name {
			continue
		}
		these = append(these, name)
	}
	return these, err
}

// giveBytes gives the files that git converts, in the tree that it just wrote at dir, the
// bytes they have in repo. It reports whether any had others.
func giveBytes(ctx context.Context, repo, dir string) (given bool, err error) {
	all, err := git(ctx, dir, nil, nil, "ls-files", "--cached", "--others", "--exclude-standard", "-z")
	if err != nil {
		return false, err
	}
	names, err := converted(ctx, dir, zeroTerminated(all))
	if err != nil {
		return false, err
	}
	for _, name := range names {
		from, to := filepath.Join(repo, name), filepath.Join(dir, name)
		if !isFile(from) || !isFile(to) {
			continue // a sparse checkout leaves files out, and one can go
		}
		theirs, err := os.ReadFile(from)
		if err != nil {
			return given, err
		}
		its, err := os.ReadFile(to)
		if err != nil {
			return given, err
		}
		if bytes.Equal(its, theirs) {
			continue
		}
		given = true
		if err := os.WriteFile(to, theirs, 0o600); err != nil { // it keeps its permissions
			return given, err
		}
	}
	return given, nil
}

func isFile(path string) bool {
	info, err := os.Lstat(path)
	return err == nil && info.Mode().IsRegular()
}

// inQuotes writes a name as git reads it from a list of names or from its settings.
func inQuotes(name string) string {
	return `"` + strings.NewReplacer(`\`, `\\`, `"`, `\"`, "\n", `\n`).Replace(name) + `"`
}
