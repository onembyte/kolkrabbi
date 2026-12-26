package checkpoint

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"slices"
	"sort"
	"strings"

	"github.com/onembyte/kolkrabbi/internal/shell"
)

// heldFile is one file that differs between a snapshot and a later state, with
// what the snapshot holds of it. Nothing is held of a file that was not there.
type heldFile struct {
	name string // from the project root, with forward slashes
	kind string
	mode string // git's: 100755 is executable, 120000 a link, 160000 a repository
	blob string
	// left is how the later state has it, in the form of before: empty when it is
	// gone. The tree has no blobs, so for a file that differs there it only says
	// that there is one.
	left string
}

// before is the state a snapshot holds, to tell it from another: empty when the
// file was not there.
func (f heldFile) before() string {
	if f.blob == "" {
		return ""
	}
	return f.mode + " " + f.blob
}

// after is the file as the later of two snapshots has it.
func (f heldFile) after() heldFile {
	mode, blob, _ := strings.Cut(f.left, " ")
	return heldFile{name: f.name, mode: mode, blob: blob}
}

// A move is reported as a file that is gone and one that is new, and a
// repository inside the project like a file, whatever the person's own git
// settings say about either. It has changed when it is on another commit: whether
// files in it are not committed says nothing about since when.
const compareOptions = " --raw -z --no-abbrev --no-renames --ignore-submodules=dirty "

// between compares each snapshot with the one after it, in one git process
// however long the session is. There is one list less than there are commits.
func (s *Shadow) between(ctx context.Context, commits []string) ([][]heldFile, error) {
	if len(commits) < 2 {
		return nil, nil
	}
	// One line per comparison: the later commit, and the one to call its parent.
	var pairs strings.Builder
	lists := map[string]int{}
	for i, commit := range commits[1:] {
		fmt.Fprintf(&pairs, "%s %s\n", commit, commits[i])
		lists[commit] = i
	}
	fields, err := s.fields(ctx, "git diff-tree --stdin -r"+compareOptions, strings.NewReader(pairs.String()))
	if err != nil {
		return nil, fmt.Errorf("checkpoint: comparing the snapshots: %w", err)
	}
	closed, err := s.closedAt(ctx, commits...)
	if err != nil {
		return nil, err
	}
	between := make([][]heldFile, len(commits)-1)
	at := -1
	for i := 0; i < len(fields); i++ {
		if list, heading := lists[fields[i]]; heading {
			at = list
			continue
		}
		if i++; at < 0 || i == len(fields) {
			return nil, errors.New("checkpoint: git compared the snapshots in a form kolk does not know")
		}
		between[at] = append(between[at], heldAs(fields[i-1], fields[i]))
	}
	for i, files := range between {
		between[i] = withClosed(files, closed[i], closed[i+1])
	}
	return between, nil
}

// since compares one snapshot with the work tree as it is now. Nothing is known of what
// was closed then.
func (s *Shadow) since(ctx context.Context, commit string) ([]heldFile, error) {
	closed, err := s.closedSince(ctx, commit)
	if err != nil {
		return nil, err
	}
	compare := "git diff" + compareOptions + shell.Quote(commit) + " --"
	fields, err := s.fields(ctx, compare, nil)
	if err != nil {
		// Git reads the old text of a file that was written since it last looked, and that
		// can be gone. When it has looked again it compares without.
		if _, err = s.addAll(ctx); err == nil {
			fields, err = s.fields(ctx, compare, nil)
		}
	}
	if err != nil {
		return nil, fmt.Errorf("checkpoint: comparing against the snapshot: %w", err)
	}
	var files []heldFile
	at := map[string]int{}
	for i := 1; i < len(fields); i += 2 {
		at[fields[i]] = len(files)
		files = append(files, heldAs(fields[i-1], fields[i]))
	}
	// A file made since is not in the shadow index, so `diff` cannot see it, and
	// it is precisely the case /undo must report.
	made, err := s.fields(ctx, "git ls-files -z --others --exclude-standard", nil)
	if err != nil {
		return nil, fmt.Errorf("checkpoint: listing new files: %w", err)
	}
	for _, name := range made {
		name = strings.TrimSuffix(name, "/") // a repository of its own
		if i, known := at[name]; known {
			// Gone in the index, which a later snapshot moved on, and there again
			// since.
			files[i].kind, files[i].left = Edited, "there"
			if same, err := s.unchanged(ctx, files[i]); err != nil {
				return nil, err
			} else if same {
				files[i].name = ""
			}
			continue
		}
		files = append(files, heldFile{name: name, kind: Created, left: "there"})
	}
	for i, f := range files {
		if f.kind != Created && f.name != "" && isClosed(s.absolute(f.name)) {
			files[i].kind, files[i].left = Edited, closedLeft
		}
	}
	files = slices.DeleteFunc(files, func(f heldFile) bool { return f.name == "" || closed.has(f.name) })
	sort.Slice(files, func(i, j int) bool { return files[i].name < files[j].name })
	return files, nil
}

// unchanged reports whether the file in the tree is the one the snapshot holds.
func (s *Shadow) unchanged(ctx context.Context, f heldFile) (bool, error) {
	before, err := s.version(ctx, f)
	if err != nil {
		if s.oneUnreadable(ctx, f) {
			return false, nil
		}
		return false, err
	}
	now, err := onDisk(s.absolute(f.name))
	return err == nil && before == now && before.Not != tooLarge, err
}

// heldAs reads one of git's raw lines, ":100644 100755 blob blob M", with the
// name that follows it.
func heldAs(raw, name string) heldFile {
	f := heldFile{name: name, kind: Edited}
	parts := strings.Fields(strings.TrimPrefix(raw, ":"))
	if len(parts) < 5 {
		return f
	}
	if parts[4] == "D" {
		f.kind = Deleted
	} else {
		f.left = parts[1] + " " + parts[3]
	}
	if parts[4] == "A" {
		f.kind = Created
		return f
	}
	f.mode, f.blob = parts[0], parts[2]
	return f
}

// fields runs a git command that ends each field with a zero byte, the only one
// that cannot be in a file's name. What git says on the side is kept out of it.
func (s *Shadow) fields(ctx context.Context, command string, stdin io.Reader) ([]string, error) {
	out, err := s.answer(ctx, command, stdin)
	if err != nil || out == "" {
		return nil, err
	}
	return strings.Split(strings.TrimSuffix(out, "\x00"), "\x00"), nil
}

// answer is what a git command wrote to its standard output, and nothing of what it said
// on the side: with some settings git has a complaint before every answer.
func (s *Shadow) answer(ctx context.Context, command string, stdin io.Reader) (string, error) {
	var out bytes.Buffer
	result, err := s.sh.Run(ctx, shell.Cmd{Command: command, Dir: s.workTree, Env: s.gitEnv(), Stdin: stdin, Stdout: &out})
	if err != nil || !result.OK() {
		return "", errors.New(failure(result, err))
	}
	return out.String(), nil
}

// version reads what a snapshot holds of one file, as a checkout would write it.
func (s *Shadow) version(ctx context.Context, f heldFile) (Version, error) {
	switch {
	case f.blob == "":
		return Version{}, nil
	case f.mode == "160000":
		return Version{There: true, Not: repository}, nil
	}
	command := "git cat-file --filters --path=" + shell.Quote(f.name) + " " + f.blob
	if f.mode == "120000" {
		command = "git cat-file blob " + f.blob
	}
	var h head
	result, err := s.sh.Run(ctx, shell.Cmd{Command: command, Dir: s.workTree, Env: s.gitEnv(), Stdout: &h})
	if !h.over && (err != nil || !result.OK()) {
		return Version{}, fmt.Errorf("checkpoint: reading %s from the snapshot: %s", f.name, failure(result, err))
	}
	v := versionOf(h.text.String(), h.over)
	v.Executable = f.mode == "100755"
	if f.mode == "120000" {
		v.Not = "a link"
	}
	return v, nil
}
