package checkpoint

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/onembyte/kolkrabbi/internal/shell"
)

// Shadow is a git object store that lives outside the work tree it snapshots.
//
// Every command runs with an explicit GIT_DIR and GIT_WORK_TREE, so the
// project's own .git — its index, HEAD, stash stack and reflog — is never
// touched. That is the whole reason this exists in preference to `git stash`
// or a branch, and `TestShadowNeverTouchesTheUsersOwnGitState` is the test that
// says so. It must not be deleted.
//
// The store is cheap because objects/info/alternates points at the project's
// own object database: a blob git already has is referenced, not rehashed. On
// this repository — 544 files, a 222 MB .git — that is 63 ms for the first
// snapshot, 15 ms for each one after, and a store of about 150 KB.
type Shadow struct {
	dir      string // the shadow GIT_DIR
	workTree string // the project
	sh       shell.Shell
	closed   map[string]closedNames // by snapshot, as far as they were asked for
	kept     string                 // the tree of the last snapshot that the store can do on its own
}

// gitEnv keeps every path out of the command line. The shell interprets
// Command, so a project path with a space or a quote in it would be a bug
// waiting for the right directory name; passed as environment it is data.
func (s *Shadow) gitEnv() []string {
	return []string{
		"GIT_DIR=" + s.dir,
		"GIT_WORK_TREE=" + s.workTree,
		// The snapshot is machinery, not authorship. Identity is fixed so it
		// never reads the user's config, prompts, or fails on a machine where
		// user.email was never set.
		"GIT_AUTHOR_NAME=kolk",
		"GIT_AUTHOR_EMAIL=kolk@localhost",
		"GIT_COMMITTER_NAME=kolk",
		"GIT_COMMITTER_EMAIL=kolk@localhost",
	}
}

func (s *Shadow) git(ctx context.Context, command string) (shell.Result, error) {
	return s.sh.Run(ctx, shell.Cmd{Command: command, Dir: s.workTree, Env: s.gitEnv()})
}

// OpenShadow creates or reopens the store for one project.
//
// It returns an error for a directory that is not a git repository, and for any
// git that cannot complete the setup. Both are the same answer to the caller:
// use the copy store instead. There is deliberately no version check — the
// probe is the operation itself, which cannot be wrong about the machine it is
// running on.
func OpenShadow(ctx context.Context, dir, workTree string) (*Shadow, error) {
	projectGit, err := os.Stat(filepath.Join(workTree, ".git"))
	if err != nil {
		return nil, fmt.Errorf("checkpoint: %s is not a git repository", workTree)
	}

	s := &Shadow{dir: dir, workTree: workTree, sh: shell.New(), closed: map[string]closedNames{}}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, err
	}
	s.removeOldLocks()

	began, err := begin(ctx, dir, workTree)
	if err != nil {
		return nil, err
	}

	// `git init` is the one command that must not see GIT_WORK_TREE: git
	// refuses a work tree at creation time, and there is nothing to work on
	// yet anyway. The branch has a name of its own, because git makes nothing when
	// the one that the person has set is no name for a branch.
	initResult, err := s.sh.Run(ctx, shell.Cmd{Command: "git -c init.defaultBranch=main init --quiet --bare", Dir: dir, Env: []string{"GIT_DIR=" + dir}})
	if err != nil || !initResult.OK() {
		return nil, fmt.Errorf("checkpoint: creating the shadow store: %s", failure(initResult, err))
	}

	// Reuse the project's blobs rather than rehashing the tree. A snapshot of a
	// large checkout is then O(changed), not O(repository).
	altDir := filepath.Join(dir, "objects", "info")
	if err := os.MkdirAll(altDir, 0o700); err != nil {
		return nil, err
	}
	objects := filepath.Join(workTree, ".git", "objects")
	if !projectGit.IsDir() {
		// It says where the repository is. When git does not find one there, the
		// snapshots do without: they copy the tree.
		if elsewhere, err := shell.ObjectDir(ctx, workTree); err == nil {
			objects = elsewhere
		}
	}
	// Git complains with every answer about a folder that is gone.
	borrowed := "../" + keptFolder + "\n"
	if err := s.makeKept(); err != nil {
		return nil, err
	}
	if info, err := os.Stat(objects); err == nil && info.IsDir() {
		borrowed += objects + "\n"
	}
	if err := os.WriteFile(filepath.Join(altDir, "alternates"), []byte(borrowed), 0o600); err != nil {
		return nil, err
	}

	// Long paths and symlinks are the project's business, not ours: a snapshot
	// that rewrote them would restore something the user never wrote. core.autocrlf
	// is for a store of an earlier version, which begin leaves alone. fsmonitor
	// is off because the store has no daemon, and manyFiles keeps the index cheap on
	// a large checkout. Nothing is compressed: a large file that a filter keeps out of
	// the project's own repository is copied before the first turn, and compressing it
	// takes four times as long.
	settings := append([][2]string{
		{"core.autocrlf", "false"},
		{"core.longpaths", "true"},
		{"core.symlinks", "true"},
		{"core.fsmonitor", "false"},
		{"core.compression", "0"},
		{"feature.manyFiles", "true"},
	}, shell.OwnGitSettings...)
	if began {
		settings = append(settings, [2]string{"core.excludesFile", "/dev/null"}) // begin has read it
	}
	if err := configure(filepath.Join(dir, "config"), settings); err != nil {
		return nil, fmt.Errorf("checkpoint: configuring the shadow store: %w", err)
	}
	return s, nil
}

// configure writes settings behind those that git has made there, of which the last one
// counts. Git itself writes one at a time, and each is a program to start.
func configure(file string, settings [][2]string) error {
	had, err := os.ReadFile(file)
	if err != nil {
		return err
	}
	var missing strings.Builder
	for _, setting := range settings {
		section, name, _ := strings.Cut(setting[0], ".")
		if line := fmt.Sprintf("[%s] %s = %s\n", section, name, setting[1]); !strings.Contains(string(had), line) {
			missing.WriteString(line)
		}
	}
	if missing.Len() == 0 {
		return nil
	}
	end, err := os.OpenFile(file, os.O_APPEND|os.O_WRONLY, 0)
	if err != nil {
		return err
	}
	_, err = end.WriteString("\n" + missing.String())
	return errors.Join(err, end.Close())
}

// begin tells a new store how to take the files, and reports whether it is one. Each file
// is kept byte for byte, whatever the project's .gitattributes say: the attributes of the
// store come before those. And the rules by which the person has git ignore files, beside
// .gitignore, are those of now for as long as the session goes on: when one is gone, what
// it named is no new file, which an undo would delete.
//
// A store that is there already goes on as it began. It may be of an earlier version, and
// hold what git made of the files, and files that the person has git ignore.
func begin(ctx context.Context, dir, workTree string) (bool, error) {
	if _, err := os.Stat(filepath.Join(dir, "HEAD")); err == nil {
		return false, nil
	}
	if err := os.MkdirAll(filepath.Join(dir, "info"), 0o700); err != nil {
		return true, err
	}
	if err := os.WriteFile(filepath.Join(dir, "info", "exclude"), shell.IgnoreRules(ctx, workTree), 0o600); err != nil {
		return true, err
	}
	return true, os.WriteFile(filepath.Join(dir, "info", "attributes"), []byte(shell.NoConversion), 0o600)
}

// removeOldLocks removes the locks of a git that was killed. Nothing could be recorded or
// put back with one. Every command of kolk's is stopped after a time, so a lock that is
// much older is in nobody's use.
func (s *Shadow) removeOldLocks() {
	for _, folder := range []string{s.dir, filepath.Join(s.dir, "refs", "heads")} {
		entries, _ := os.ReadDir(folder) // a new store has none
		for _, entry := range entries {
			info, err := entry.Info()
			if err == nil && strings.HasSuffix(entry.Name(), ".lock") && time.Since(info.ModTime()) > 2*shell.DefaultTimeout {
				_ = os.Remove(filepath.Join(folder, entry.Name()))
			}
		}
	}
}

// Snapshot records the whole work tree as it is now and returns the commit.
//
// It is called once per turn, not once per tool call: a whole-tree snapshot
// already contains every path, so re-taking one per write would multiply the
// cost to record states nothing can address.
func (s *Shadow) Snapshot(ctx context.Context, turn int) (string, error) {
	message := snapshotMessage(turn, time.Now())
	closed, err := s.addAll(ctx)
	if err != nil {
		return "", fmt.Errorf("checkpoint: staging the snapshot: %w", err)
	}
	record := func() error {
		_, err := s.fields(ctx, "git commit --quiet --allow-empty -F -", strings.NewReader(message+closed.inMessage()))
		return err
	}
	if err = record(); err != nil {
		// Git does not look into a file that is as it was, and what the store has of it can
		// be gone. So it begins anew, once.
		if _, again := s.fields(ctx, "git read-tree --empty", nil); again == nil {
			if closed, again = s.addAll(ctx); again == nil {
				err = record()
			}
		}
	}
	if err != nil {
		return "", fmt.Errorf("checkpoint: recording the snapshot: %w", err)
	}
	head, err := s.answer(ctx, "git rev-parse HEAD "+shell.Quote("HEAD^{tree}"), nil)
	if err != nil {
		return "", fmt.Errorf("checkpoint: reading the snapshot: %w", err)
	}
	commit, tree, _ := strings.Cut(strings.TrimSpace(head), "\n")
	s.closed[commit] = closed
	s.keep(ctx, tree)
	return commit, nil
}

// linkRepositories puts the repositories inside the project that are not in the index
// yet into it, and reports whether there were any. Git adds a repository as the commit
// it is on, and fails when there is one that is on none. They are
// recorded here as being on something that is no commit. Adding them again corrects
// those that have one, and git takes the others for unchanged until they do.
func (s *Shadow) linkRepositories(ctx context.Context) bool {
	names, err := s.fields(ctx, "git ls-files -z --others --exclude-standard", nil)
	if err != nil {
		return false
	}
	nothing, err := s.answer(ctx, "git hash-object --stdin", nil)
	if err != nil {
		return false
	}
	var links strings.Builder
	for _, name := range names {
		if folder, is := strings.CutSuffix(name, "/"); is {
			fmt.Fprintf(&links, "160000 %s\t%s\x00", strings.TrimSpace(nothing), folder)
		}
	}
	if links.Len() == 0 {
		return false
	}
	_, err = s.fields(ctx, "git update-index --add -z --index-info", strings.NewReader(links.String()))
	return err == nil
}

// Dir is where the store lives, so a caller can report or delete it.
func (s *Shadow) Dir() string { return s.dir }

func failure(result shell.Result, err error) string {
	switch {
	case err != nil:
		return err.Error()
	case result.Failure != "":
		return result.Failure + ": " + strings.TrimSpace(result.Output)
	default:
		return strings.TrimSpace(result.Output)
	}
}

// The two ways a turn's file state can be captured.
const (
	StrategyCopy   = "copy"   // a backup file per write, before the write
	StrategyShadow = "shadow" // a whole-tree snapshot per turn, in a git store outside the tree
)

// UseShadow attaches a shadow store to s when the project qualifies, and says
// nothing when it does not qualify for a reason the user cannot act on.
//
// There is no git version check here on purpose (item 32): opening the store is
// itself the probe, and a probe cannot be wrong about the machine it runs on.
// Not a repository, no git on PATH, a store that will not open — one answer, so
// that the alternative to snapshotting is never failing the turn.
func (s *Store) UseShadow(ctx context.Context, workTree string) {
	// Whichever store ends up capturing turns, the copy store's restores are
	// confined to this root from here on -- the same root the file tools are
	// jailed to, resolved, so the two cannot disagree about what the project is.
	if strings.TrimSpace(workTree) != "" {
		s.root = shell.RealPath(workTree)
	}
	shadow, err := OpenShadow(ctx, filepath.Join(s.dir, "shadow.git"), workTree)
	if err != nil {
		s.fellBack = "Snapshots cover kolk's own edits only: " + reasonOf(err) +
			". `/undo` will not restore changes made by bash."
		return
	}
	s.shadow = shadow
}

// taking reports whether turns are captured in the shadow store. One that has failed is
// still read: what it holds of the turns before is as good as it was.
func (s *Store) taking() bool { return s.shadow != nil && !s.stopped }

// Strategy reports which store is capturing turns.
func (s *Store) Strategy() string {
	if s.taking() {
		return StrategyShadow
	}
	return StrategyCopy
}

// Notice is the one sentence a session prints when it could not snapshot the
// whole tree, or stopped being able to: at the start, or in the turn that it
// happens in. It is empty when the shadow store is working, and it never changes
// after it is set: a fallback that re-announced itself every turn would be noise
// about a decision already made.
func (s *Store) Notice() string { return s.fellBack }

// snapshotTurn is called from BeginTurn. A failure here is never fatal — it
// costs this session its whole-tree snapshots and nothing else, and the copy
// store carries on underneath.
func (s *Store) snapshotTurn(ctx context.Context, turn int) {
	if !s.taking() {
		return
	}
	commit, err := s.shadow.Snapshot(ctx, turn)
	if err != nil && ctx.Err() != nil {
		return // the turn was cancelled: it does nothing, and the store is as good as before
	}
	if err != nil {
		s.stopped = true
		s.fellBack = "Whole-tree snapshots stopped working and this session will not retry them: " +
			reasonOf(err) + ". From now on `/undo` restores kolk's own edits, but not what bash changes."
		return
	}
	s.snapshots[turn] = commit
	// A turn that began inside another ends that one, which had no time of its own
	// to say so.
	if before := s.spans[turn-1]; s.running && len(before) > 0 && before[len(before)-1].To == "" {
		before[len(before)-1].To = commit
	}
	s.spans[turn] = []Span{{From: commit}}
	s.ignored = s.shadow.ignored(ctx, s.ignored, commit)
	// The commit is worthless without the index that names it: a snapshot the
	// manifest does not record is one no rewind can ever find.
	if err := s.saveManifest(); err != nil {
		s.stopped = true
		delete(s.snapshots, turn)
		delete(s.spans, turn)
		s.fellBack = "The snapshot index could not be written, so this session will not snapshot " +
			"the whole tree: " + reasonOf(err) + ". From now on `/undo` restores kolk's own edits, but not what bash changes."
	}
}

// reasonOf is the line of an error that says what went wrong, so the sentence a user
// reads is about their machine rather than about our call stack. Git marks that line:
// what it complains about comes before it, and what follows from it or could help after.
func reasonOf(err error) string {
	text := strings.TrimPrefix(strings.TrimSpace(err.Error()), "checkpoint: ")
	reason, _, _ := strings.Cut(text, "\n")
	for line := range strings.Lines(text) {
		if said, marked := failedOn(line); marked {
			reason = said
			break
		}
	}
	return strings.TrimRight(reason, ". \r\n")
}

// failedOn is what git says in a line that it marks as an error, without the mark and
// without what kolk put before it.
func failedOn(line string) (said string, marked bool) {
	for _, mark := range []string{"error: ", "fatal: "} {
		if before, after, found := strings.Cut(line, mark); found && (before == "" || strings.HasSuffix(before, ": ")) {
			return after, true
		}
	}
	return "", false
}

// sinceButRevealed is since by the ignore rules that the snapshot has: without the
// files that the project ignored then, which are returned by themselves, and with the
// new ones that it ignores only now. The rules can be the same again: a snapshot
// between the two holds the first all the same.
func (s *Shadow) sinceButRevealed(ctx context.Context, commit string) (files []heldFile, revealed map[string]bool, err error) {
	files, err = s.since(ctx, commit)
	var made, hidden []string
	known := map[string]bool{}
	for _, f := range files {
		known[f.name] = true
		if f.kind == Created {
			made = append(made, f.name)
		}
		if path.Base(f.name) == ".gitignore" && hidden == nil && err == nil {
			hidden, err = s.fields(ctx, listAllIgnored, nil)
		}
	}
	if err != nil || len(made)+len(hidden) == 0 {
		return files, nil, err
	}
	closed, err := s.closedSince(ctx, commit)
	if err != nil {
		return files, nil, err
	}
	revealed, err = s.ignoredAt(ctx, commit, append(made, hidden...))
	files = slices.DeleteFunc(files, func(f heldFile) bool { return revealed[f.name] })
	for _, name := range hidden {
		if !revealed[name] && !known[name] && !closed.has(name) {
			files = append(files, heldFile{name: name, kind: Created, left: "there"})
		}
	}
	return files, revealed, err
}

// ChangedSince lists what differs between the work tree and one snapshot.
// It is read before a restore, so a rewind can say what it put back.
func (s *Shadow) ChangedSince(ctx context.Context, commit string) ([]string, error) {
	files, err := s.since(ctx, commit)
	if err != nil {
		return nil, err
	}
	var paths []string
	for _, f := range files {
		paths = append(paths, f.name)
	}
	return paths, nil
}

// RestoreTo puts the work tree back to one snapshot.
//
// This is the most destructive operation in the package, and two things bound
// it. Everything runs with GIT_WORK_TREE set to the project, so git cannot
// reach outside it whatever the snapshot contains. And of the new files only
// those are removed that git would add, so one the project ignores — build
// output, a local .env — is left alone: the snapshot never held it, so putting
// the tree "back" cannot mean deleting it. The same goes for what kolk could not
// read when the snapshot was taken.
//
// Git has to be told of those among them that a later snapshot holds: it removes what
// it knows and the snapshot does not have. Those that the ignore rules hid for a while
// are in leave. In stays are the files that are not the snapshot's and stay all the same,
// and in asTheyAre those that are and are left all the same.
func (s *Shadow) RestoreTo(ctx context.Context, commit string, leave, stays, asTheyAre []string) error {
	closed, err := s.closedSince(ctx, commit)
	if err != nil {
		return err
	}
	leave = append(leave, stays...)
	if len(closed) > 0 {
		names, err := s.fields(ctx, "git ls-files -z", nil)
		if err != nil {
			return fmt.Errorf("checkpoint: listing the files that stay: %w", err)
		}
		leave = append(leave, slices.DeleteFunc(names, func(name string) bool { return !closed.has(name) })...)
	}
	if _, err := s.fields(ctx, "git update-index --force-remove -z --stdin", zeroEnded(leave)); err != nil {
		return fmt.Errorf("checkpoint: leaving out the files that stay: %w", err)
	}
	if len(asTheyAre) > 0 {
		if commit, err = s.but(ctx, commit, asTheyAre); err != nil {
			return fmt.Errorf("checkpoint: leaving what kolk may not change: %w", err)
		}
	}
	if result, err := s.git(ctx, "git reset --hard --quiet "+shell.Quote(commit)); err != nil || !result.OK() {
		return fmt.Errorf("checkpoint: restoring the snapshot: %s", failure(result, err))
	}
	// Git does not have those that are closed, so they look new.
	if err := s.removeMade(ctx, append(asTheyAre, stays...), closed); err != nil {
		return fmt.Errorf("checkpoint: removing files created since the snapshot: %w", err)
	}
	return nil
}

// needCopies are those of paths, made absolute, that the snapshot of this turn does not
// hold, so that they have to be copied before they are written. That is a file git does not
// add: one the project ignores, or one in a repository of its own inside it.
// The snapshot is asked rather than the ignore rules, which the turn itself can
// change. A file outside the project is never put back, so it needs no copy. Without a
// snapshot all the others do, and outside of a repository every one.
func (s *Store) needCopies(ctx context.Context, paths []string) (need []string) {
	commit, taken := "", false
	if s.shadow != nil {
		commit, taken = s.snapshots[s.turn]
	}
	holds := func(name string) bool { return s.shadow.holds(ctx, commit, name) }
	if taken && len(paths) > 1 {
		all := s.shadow.names(ctx, commit)
		holds = func(name string) bool { return all[name] }
	}
	for _, path := range paths {
		abs, err := filepath.Abs(path)
		if err != nil {
			abs = path
		}
		if s.shadow != nil {
			if name, inside := s.inProject(shell.RealPath(abs)); !inside || taken && holds(name) {
				continue
			}
		}
		need = append(need, abs)
	}
	return need
}

// inProject names a resolved path from the project root, the way git does.
func (s *Store) inProject(real string) (string, bool) {
	if !beneath(s.root, real) {
		return "", false
	}
	rel, err := filepath.Rel(s.root, real)
	return filepath.ToSlash(rel), err == nil
}

// holds reports whether one snapshot has a file at path. A git that cannot
// answer counts as no: a copy too many costs a file, one too few loses it.
func (s *Shadow) holds(ctx context.Context, commit, path string) bool {
	result, err := s.git(ctx, "git cat-file -e "+shell.Quote(commit+":"+path))
	return err == nil && result.OK()
}

// names are all the files that one snapshot has: one question for many files. No answer
// counts as none.
func (s *Shadow) names(ctx context.Context, commit string) map[string]bool {
	fields, _ := s.fields(ctx, "git ls-tree -r -z --name-only "+commit, nil)
	names := make(map[string]bool, len(fields))
	for _, name := range fields {
		names[name] = true
	}
	return names
}

// rewindSnapshot puts the whole work tree back to the snapshot taken at the
// start of one turn, with whatever has changed since: the person's own work as
// well, which is why it has to be asked for. A repository inside the project is
// left as it is, and named: no snapshot has its files.
//
// The files the snapshot does not hold go back first, from their copies. The
// snapshot has the last word: a file made by a command and then edited was
// copied as the command left it, and was not there when the turn began.
//
// The paths are read before the restore, not after: afterwards there is by
// construction nothing left to compare.
func (s *Store) rewindSnapshot(ctx context.Context, turn int, copies []Entry, moved []movedFile, commit string) (changed []string, kept map[string]string, err error) {
	// What the person moved since is lost by it just the same.
	moved = append(moved, s.shadow.movedSince(ctx, s.ignored, commit)...)
	back, kept, replaced := s.bringBack(turn, moved, true, nil)
	defer s.shadow.reapplyModes(replaced)
	moves := slices.Sorted(maps.Keys(kept))
	since, revealed, err := s.shadow.sinceButRevealed(ctx, commit)
	if err == nil && s.shadow.openFolders(since) {
		since, revealed, err = s.shadow.sinceButRevealed(ctx, commit)
	}
	if err != nil {
		return back, nil, err
	}
	folders, err := s.closedFolders(ctx, turn, commit)
	if err != nil {
		return back, nil, err
	}
	for _, name := range folders {
		kept[name] = ClosedFolder
	}
	elsewhere, err := s.shadow.fromElsewhere(ctx, commit, since)
	if err != nil {
		return back, nil, err
	}
	names := make([]string, len(since))
	for i, f := range since {
		names[i] = f.name
	}
	locked, lock := unlock(s.shadow.workTree, names...)
	defer lock()
	why, err := s.shadow.whyStays(ctx, since, locked)
	if err != nil {
		return back, nil, err
	}
	comeBack := slices.DeleteFunc(slices.Clone(since), func(f heldFile) bool { return why[f.name] == Lost })
	var stays, asTheyAre []string
	changed = slices.Clone(back)
	leave := slices.Sorted(maps.Keys(revealed))
	for _, f := range since {
		moved := isOrIn(f.name, moves)
		if (moved || elsewhere[f.name] != "") && f.kind == Created && !inTheWayOf(since, f.name) {
			stays = append(stays, f.name)
			if !moved {
				kept[f.name] = Elsewhere
			}
		} else if why[f.name] != "" && (locked[f.name] || f.kind != Created || !inTheWayOf(comeBack, f.name)) {
			if !isOrIn(f.name, folders) { // then the folder is named
				kept[f.name] = why[f.name]
			}
			if f.kind != Created {
				asTheyAre = append(asTheyAre, f.name)
			} else {
				stays = append(stays, f.name)
			}
		} else if f.mode == "160000" || isRepository(s.shadow.absolute(f.name)) {
			kept[f.name] = RepositoryInside
		} else {
			changed = append(changed, f.name)
			maps.DeleteFunc(kept, func(name, _ string) bool { return isOrIn(f.name, []string{name}) })
		}
	}
	copied, lockedCopies, err := s.restoreEntries(copies, func(e Entry) bool { return !slices.Contains(back, s.nameOf(e.Path)) })
	for _, path := range copied {
		if name, inside := s.inProject(shell.RealPath(path)); inside {
			path = name
		}
		if !slices.Contains(changed, path) {
			changed = append(changed, path)
		}
	}
	if err != nil {
		return copied, nil, err
	}
	for _, path := range lockedCopies {
		kept[s.nameOf(path)] = Locked
	}
	modes := s.shadow.modesOf(changed)
	if err := s.shadow.RestoreTo(ctx, commit, leave, stays, asTheyAre); err != nil {
		return copied, nil, err
	}
	s.shadow.reapplyModes(modes)
	return changed, kept, nil
}

// modesOf reads the permission bits of the regular files among paths, before a
// git restore rewrites them. Git recreates a changed file at the index mode
// filtered by umask -- 0644 for anything not executable -- so a user's 0600
// .env would come back world-readable. The current mode is the best knowledge
// there is of what the user wants: the shadow store records content, not modes,
// and a file's mode almost never changes between a snapshot and its undo. One that
// its owner may not read is given back to be read.
func (s *Shadow) modesOf(paths []string) map[string]os.FileMode {
	modes := make(map[string]os.FileMode, len(paths))
	for _, path := range paths {
		abs := s.absolute(path)
		if info, err := os.Lstat(abs); err == nil && info.Mode().IsRegular() {
			modes[abs] = info.Mode().Perm()
			if modes[abs]&0o400 == 0 {
				modes[abs] |= 0o600
			}
		}
	}
	return modes
}

// reapplyModes puts the modes read by modesOf back on every path that is still
// a regular file after the restore. A path the restore removed is left alone.
// Whether a file can be run is what a snapshot does record, so that is as git
// just wrote it.
func (s *Shadow) reapplyModes(modes map[string]os.FileMode) {
	for abs, perm := range modes {
		info, err := os.Lstat(abs)
		if err != nil || !info.Mode().IsRegular() {
			continue
		}
		perm = runnable(perm, info.Mode()&0o100 != 0)
		if info.Mode().Perm() != perm {
			_ = os.Chmod(abs, perm)
		}
	}
}

// absolute anchors a path at the work tree; one that is already absolute is
// returned as it is.
func (s *Shadow) absolute(path string) string {
	if filepath.IsAbs(path) {
		return path
	}
	return filepath.Join(s.workTree, filepath.FromSlash(path))
}
