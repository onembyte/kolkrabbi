package checkpoint

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/onembyte/kolkrabbi/internal/shell"
)

// putBack makes each of files what the snapshot holds of it, and touches nothing
// else: not another file, not the project's index, and nothing beyond a link. It
// returns what is back, and why the others are not.
func (s *Shadow) putBack(ctx context.Context, commit string, files []heldFile, removed map[string]bool) (done []string, left map[string]string, err error) {
	var held, made, names []string
	for _, f := range files {
		names = append(names, f.name)
	}
	locked, lock := unlock(s.workTree, names...)
	defer lock()
	if left, err = s.whyLocked(ctx, files, locked); err != nil {
		return nil, left, err
	}
	for _, f := range files {
		if left[f.name] != "" {
			continue
		}
		if f.kind == Created {
			made = append(made, f.name)
		} else {
			held = append(held, f.name)
		}
	}
	// First what the turn made: a folder of it can stand where a file was.
	for _, name := range made {
		if !s.reachable(name) || isFolder(s.absolute(name)) {
			left[name] = inTheWay
			continue
		}
		if err := os.Remove(s.absolute(name)); err != nil && !os.IsNotExist(err) {
			return done, left, fmt.Errorf("checkpoint: removing %s: %w", name, err)
		}
		done = append(done, name)
	}
	var back []string
	for _, name := range held {
		if s.roomFor(name, removed[name]) {
			back = append(back, name)
		} else {
			left[name] = inTheWay
		}
	}
	if len(back) > 0 {
		modes := s.modesOf(back)
		err := s.fromSnapshot(ctx, commit, func(git indexed) error {
			return git.run(ctx, "git checkout-index -f -z --stdin", strings.Join(back, "\x00")+"\x00")
		})
		if err != nil {
			return done, left, fmt.Errorf("checkpoint: restoring the snapshot: %w", err)
		}
		s.reapplyModes(modes)
		done = append(done, back...)
	}
	for _, name := range made {
		s.dropEmptyFolders(name)
	}
	// The store's index goes on from the tree as it is. Without this a file the
	// turn deleted, and that is back, is one git has to be asked about each time.
	_, _ = s.git(ctx, "git add -A --ignore-errors")
	return done, left, nil
}

// reachable reports whether every folder on the way to a file is a folder of the
// project. One that is a link now leads somewhere else, and one that is a file
// now belongs to whoever put it there.
func (s *Shadow) reachable(name string) bool {
	parts := strings.Split(name, "/")
	for i := 1; i < len(parts); i++ {
		info, err := os.Lstat(s.absolute(strings.Join(parts[:i], "/")))
		if os.IsNotExist(err) {
			return true
		}
		if err != nil || !info.IsDir() {
			return false
		}
	}
	return true
}

// roomFor reports whether a file can be written back at name. The turn's own
// version is there, or nothing is; a folder is only cleared away when it is empty.
func (s *Shadow) roomFor(name string, removed bool) bool {
	if !s.reachable(name) {
		return false
	}
	at := s.absolute(name)
	if isFolder(at) {
		return clearEmpty(at)
	}
	return !removed || !isThere(at)
}

func isFolder(path string) bool {
	info, err := os.Lstat(path)
	return err == nil && info.IsDir()
}

// clearEmpty removes a folder that holds nothing but folders.
func clearEmpty(dir string) bool {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return false
	}
	for _, entry := range entries {
		if !entry.IsDir() || !clearEmpty(filepath.Join(dir, entry.Name())) {
			return false
		}
	}
	return os.Remove(dir) == nil
}

// dropEmptyFolders removes the folders a removed file leaves empty, as git does.
func (s *Shadow) dropEmptyFolders(name string) {
	if !s.reachable(name) {
		return
	}
	for {
		slash := strings.LastIndexByte(name, '/')
		if slash < 0 {
			return
		}
		name = name[:slash]
		if err := os.Remove(s.absolute(name)); err != nil && !os.IsNotExist(err) {
			return
		}
	}
}

// indexed runs git with an index of its own that holds one snapshot.
type indexed struct {
	shadow *Shadow
	index  string
	tree   string // the work tree
}

func (g indexed) command(command, stdin string) shell.Cmd {
	env := append(g.shadow.gitEnv(), "GIT_INDEX_FILE="+g.index, "GIT_WORK_TREE="+g.tree)
	return shell.Cmd{Command: command, Dir: g.tree, Env: env, Stdin: strings.NewReader(stdin)}
}

func (g indexed) run(ctx context.Context, command, stdin string) error {
	result, err := g.shadow.sh.Run(ctx, g.command(command, stdin))
	if err != nil || !result.OK() {
		return errors.New(failure(result, err))
	}
	return nil
}

// fields is run for a command that ends each field of its answer with a zero byte.
func (g indexed) fields(ctx context.Context, command string) ([]string, error) {
	var out strings.Builder
	cmd := g.command(command, "")
	cmd.Stdout = &out
	if result, err := g.shadow.sh.Run(ctx, cmd); err != nil || !result.OK() {
		return nil, errors.New(failure(result, err))
	}
	return strings.Split(strings.TrimSuffix(out.String(), "\x00"), "\x00"), nil
}

// fromSnapshot reads one snapshot into an index that is thrown away afterwards,
// so that the store's own goes on describing the tree as it was last seen.
func (s *Shadow) fromSnapshot(ctx context.Context, commit string, use func(indexed) error) error {
	dir, err := os.MkdirTemp(s.dir, "index-")
	if err != nil {
		return err
	}
	defer func() { _ = os.RemoveAll(dir) }()
	git := indexed{shadow: s, index: filepath.Join(dir, "index"), tree: s.workTree}
	if err := git.run(ctx, "git read-tree "+shell.Quote(commit), ""); err != nil {
		return err
	}
	return use(git)
}

// ignoredAt reports which of the names the project ignored when the snapshot was
// taken, whatever its rules are now. The rules of that time are written to a
// folder of their own and asked there.
func (s *Shadow) ignoredAt(ctx context.Context, commit string, names []string) (map[string]bool, error) {
	ignored := map[string]bool{}
	err := s.fromSnapshot(ctx, commit, func(git indexed) error {
		rules := filepath.Join(filepath.Dir(git.index), "rules")
		if err := os.Mkdir(rules, 0o700); err != nil {
			return err
		}
		held, err := git.fields(ctx, "git ls-files -z -- "+shell.Quote(":(glob)**/.gitignore"))
		if err != nil {
			return err
		}
		if err := git.run(ctx, "git checkout-index -z --stdin --prefix="+shell.Quote(filepath.ToSlash(rules)+"/"), strings.Join(held, "\x00")); err != nil {
			return err
		}
		git.tree = rules
		var found strings.Builder
		cmd := git.command("git check-ignore --no-index -z --stdin", strings.Join(names, "\x00")+"\x00")
		cmd.Stdout = &found
		// It ends with 1 when it ignores none of them, which is an answer.
		if result, err := s.sh.Run(ctx, cmd); err != nil || !result.OK() && result.ExitCode != 1 {
			return errors.New(failure(result, err))
		}
		for _, name := range strings.Split(found.String(), "\x00") {
			if name != "" {
				ignored[name] = true
			}
		}
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("checkpoint: reading the ignore rules of the snapshot: %w", err)
	}
	return ignored, nil
}
