package checkpoint

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/onembyte/kolkrabbi/internal/atomicfile"
	"github.com/onembyte/kolkrabbi/internal/shell"
)

// Locked is what an undo says of a file that kolk may read and not change, such as one that
// a container made in a folder of its own.
const Locked = "kolk may not change it, or the folder it is in"

// notAllowed ends the reason why a file that was moved stays, when it is for the same.
const notAllowed = ", and kolk may not put it back"

// MayNot reports whether a file was left because the system does not let kolk change it, or
// put it where it was.
func MayNot(why string) bool { return why == Locked || strings.HasSuffix(why, notAllowed) }

// chmodFolder is os.Chmod, but for the tests.
var chmodFolder = os.Chmod

// unlock has kolk write to the folders that these files are in, where it may: a program can
// make a folder read only that is the person's own. The names are from root, with forward
// slashes. It returns those that cannot be changed all the same, and what gives the folders
// their permissions back.
func unlock(root string, names ...string) (locked map[string]bool, lock func()) {
	type folder struct {
		path string
		mode os.FileMode
	}
	root = shell.RealPath(root) // it can have been given by the name of a link
	locked = map[string]bool{}
	var opened []folder
	free := map[string]bool{} // what is known of each folder
	open := func(at string) (is, may bool) {
		if may, known := free[at]; known {
			return true, may
		}
		info, err := os.Lstat(at)
		if err != nil || !info.IsDir() {
			return false, false
		}
		may = atomicfile.MayWriteIn(at)
		if mode := info.Mode() & (os.ModePerm | os.ModeSetuid | os.ModeSetgid | os.ModeSticky); !may && chmodFolder(at, mode|0o700) == nil {
			opened = append(opened, folder{at, mode})
			may = atomicfile.MayWriteIn(at)
		}
		free[at] = may
		return true, may
	}
	for _, name := range names {
		// The last folder on the way that is there is the one that counts.
		is, may := open(root)
		for i, r := range name {
			if r != '/' {
				continue
			}
			on, this := open(filepath.Join(root, filepath.FromSlash(name[:i])))
			if !on {
				break
			}
			is, may = on, this
		}
		if is && !may || atomicfile.IsLocked(filepath.Join(root, filepath.FromSlash(name))) {
			locked[name] = true
		}
	}
	return locked, func() {
		for _, f := range slices.Backward(opened) {
			if isFolder(f.path) {
				_ = chmodFolder(f.path, f.mode)
			}
		}
	}
}

// whyLocked says of each of these files that kolk may not change why it stays. So does a
// new one with the text of another that cannot go back: it can be all there is of that.
func (s *Shadow) whyLocked(ctx context.Context, files []heldFile, locked map[string]bool) (map[string]string, error) {
	why, was := map[string]string{}, map[string]string{}
	for _, f := range files {
		if !locked[f.name] {
			continue
		}
		why[f.name] = Locked
		if f.left == closedLeft {
			why[f.name] = Closed
		}
		if f.kind != Created {
			was[f.blob] = f.name
		}
	}
	if len(was) == 0 {
		return why, nil
	}
	// Somebody can have changed them since the last snapshot.
	if _, err := s.addAll(ctx); err != nil {
		return why, err
	}
	now, err := s.inIndex(ctx)
	for _, f := range files {
		from := was[now[f.name].blob]
		if from == "" || f.kind != Created || why[f.name] != "" {
			continue
		}
		if info, err := os.Lstat(s.absolute(f.name)); err == nil && info.Size() > 0 {
			why[f.name] = "what " + from + " was before the turn" + notAllowed
		}
	}
	return why, err
}

// inIndex is what the store's index has, which is the tree as addAll last saw it.
func (s *Shadow) inIndex(ctx context.Context) (map[string]heldFile, error) {
	lines, err := s.fields(ctx, "git ls-files -s -z", nil)
	files := map[string]heldFile{}
	for _, line := range lines { // "100644 blob 0", a tab and the name
		about, name, _ := strings.Cut(line, "\t")
		if parts := strings.Fields(about); len(parts) == 3 {
			files[name] = heldFile{name: name, mode: parts[0], blob: parts[1]}
		}
	}
	return files, err
}

// but is the snapshot with these files as they are now, for git to put the tree back to.
func (s *Shadow) but(ctx context.Context, commit string, asTheyAre []string) (string, error) {
	now, err := s.inIndex(ctx)
	if err != nil {
		return "", err
	}
	var there strings.Builder
	for _, name := range asTheyAre {
		if f, is := now[name]; is {
			there.WriteString(f.mode + " " + f.blob + "\t" + name + "\x00")
		}
	}
	var made string
	err = s.fromSnapshot(ctx, commit, func(git indexed) error {
		if err := git.run(ctx, "git update-index --force-remove -z --stdin", strings.Join(asTheyAre, "\x00")+"\x00"); err != nil {
			return err
		}
		if err := git.run(ctx, "git update-index -z --index-info", there.String()); err != nil {
			return err
		}
		tree, err := git.fields(ctx, "git write-tree")
		if err != nil {
			return err
		}
		answer, err := git.fields(ctx, "git commit-tree -m left "+strings.TrimSpace(tree[0]))
		made = strings.TrimSpace(answer[0])
		return err
	})
	return made, err
}
