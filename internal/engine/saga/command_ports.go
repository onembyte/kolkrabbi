package saga

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"strings"

	"github.com/onembyte/kolkrabbi/internal/engine"
	"github.com/onembyte/kolkrabbi/internal/shell"
)

// The saga's quality gates and git checkpoints, expressed over the one command
// port the engine already has.
//
// These are the implementations the ports design was missing: ChapterVerifier
// was written against QualityGateRunner and GitCheckpointer, only fakes ever
// satisfied them, and a second ad-hoc implementation of the same behaviour grew
// beside it and was the one wired up. This is that behaviour, moved behind the
// ports it should always have been behind.
//
// Both carry a context. The ports were declared without one, which would have
// meant a quality gate nobody could interrupt — and `kolk saga stop` exists, so
// a `make check` that runs for two minutes has to be stoppable.

// commandGateRunner runs quality gates through a CommandRunner.
type commandGateRunner struct {
	ctx    context.Context
	runner CommandRunner
}

// NewCommandGateRunner returns a QualityGateRunner backed by a command runner.
func NewCommandGateRunner(ctx context.Context, runner CommandRunner) QualityGateRunner {
	return commandGateRunner{ctx: ctx, runner: runner}
}

// RunGates runs every gate and reports each one separately.
//
// Every gate runs even after one fails. Stopping at the first failure hides the
// rest, and naming gates individually is pointless if a run only ever tells you
// about the first broken one.
func (g commandGateRunner) RunGates(repoDir string, gates []QualityGate) []GateResult {
	results := make([]GateResult, 0, len(gates))
	for _, gate := range gates {
		if err := g.ctx.Err(); err != nil {
			results = append(results, GateResult{Gate: gate, Output: "not run: " + err.Error()})
			continue
		}
		result, err := g.runner.Run(g.ctx, gate.Command, repoDir)
		switch {
		case err != nil:
			// A gate that could not run is a gate that did not pass. Treating
			// it as success is how a broken toolchain becomes a green saga.
			results = append(results, GateResult{Gate: gate, Output: err.Error()})
		case result.Failure != "" || result.ExitCode != 0:
			results = append(results, GateResult{Gate: gate, Output: gateOutput(result)})
		default:
			results = append(results, GateResult{Gate: gate, Passed: true, Output: result.Output})
		}
	}
	return results
}

func gateOutput(result CommandResult) string {
	if strings.TrimSpace(result.Output) == "" {
		return result.Failure
	}
	if result.Failure == "" {
		return result.Output
	}
	return result.Output + "\n" + result.Failure
}

// commandCheckpointer makes saga commits through a CommandRunner.
// sagaArtifactName is the progress artifact the saga keeps in the repository.
const sagaArtifactName = "SAGA.md"

type commandCheckpointer struct {
	ctx    context.Context
	runner CommandRunner
}

// NewCommandCheckpointer returns a GitCheckpointer backed by a command runner.
func NewCommandCheckpointer(ctx context.Context, runner CommandRunner) GitCheckpointer {
	return commandCheckpointer{ctx: ctx, runner: runner}
}

// CommitChapter stages what the chapter changed and commits it, returning the short hash.
func (c commandCheckpointer) CommitChapter(repoDir string, chapterNum int, summary string, mark *ChapterMark) (string, error) {
	if err := nothingUnderWay(c.ctx, c.runner, repoDir); err != nil {
		return "", err
	}
	commit := "git commit -m " + shell.Quote(fmt.Sprintf("saga(chapter %d): %s", chapterNum, summary))
	var err error
	if mark.overDirtyTree() {
		err = c.commitOwn(commit, repoDir, mark)
	} else {
		err = c.mustRun("git add -A && "+commit, repoDir, "commit")
	}
	if err != nil {
		return "", err
	}

	result, err := c.runner.Answer(c.ctx, "git rev-parse --short HEAD", repoDir)
	if err != nil {
		return "", fmt.Errorf("saga: commit identity could not run: %w", err)
	}
	if result.Failure != "" || result.ExitCode != 0 {
		return "", fmt.Errorf("saga: commit identity failed: %s", result.Failure)
	}
	hash := strings.TrimSpace(result.Output)
	if hash == "" {
		// Recording a chapter as committed at revision "" is worse than
		// failing: it reads as done and cannot be rewound to.
		return "", fmt.Errorf("saga: commit identity was empty")
	}
	return hash, nil
}

// commitOwn commits what the chapter changed, and nothing of what the person has changed
// or staged. The commit is made from an index of its own, which begins as the last commit.
// Theirs gets the chapter's files too, or those would show up in it as taken back.
func (c commandCheckpointer) commitOwn(commit, repoDir string, mark *ChapterMark) error {
	changed, made, err := c.chapterPaths(repoDir, mark)
	if err != nil {
		return err
	}
	indexed, err := c.names("git ls-files -z", repoDir, "commit")
	if err != nil {
		return err
	}
	deleted, err := c.names("git ls-files -z --deleted", repoDir, "commit")
	if err != nil {
		return err
	}
	own, err := c.output("git rev-parse --git-path kolk-chapter-index", repoDir, "commit")
	if err != nil {
		return err
	}
	index := shell.Quote(strings.TrimSuffix(own, "\n"))
	defer func() { _ = c.mustRun("rm -f -- "+index, repoDir, "commit") }()
	if err := c.mustRun("git read-tree --reset --index-output="+index+" HEAD", repoDir, "commit"); err != nil {
		return err
	}

	// Git add fails on a name that is neither on disk nor in the index.
	gone := subtract(changed, subtract(indexed, deleted))
	// The artifact rides with every chapter commit, as it always has; a
	// path that did not change is a no-op to add.
	there := append(append(subtract(changed, gone), made...), sagaArtifactName)
	own = "GIT_INDEX_FILE=" + index + " "
	for _, git := range []string{"git --literal-pathspecs ", own + "git --literal-pathspecs "} {
		if err := c.inParts(git+"rm -q --cached --ignore-unmatch -- ", gone, repoDir, "commit"); err != nil {
			return err
		}
		// They are named because they are the chapter's, also when git ignores them.
		if err := c.inParts(git+"add -A -f -- ", there, repoDir, "commit"); err != nil {
			return err
		}
	}
	if err := c.mustRun(own+commit, repoDir, "commit"); err != nil {
		return err
	}
	// A hook can have changed what was committed, a formatter for one. The commit is
	// made, so this may fail, on an editor that has locked their index: it has the
	// chapter's files already, as they were before the hook.
	_ = c.inParts("git --literal-pathspecs reset -q -- ", append(gone, there...), repoDir, "commit")
	return nil
}

// nothingUnderWay refuses while the person is in the middle of a merge, a cherry-pick or a
// revert. The next commit is the end of that, whatever is in it, and a rollback would take
// back what they have resolved so far.
func nothingUnderWay(ctx context.Context, runner CommandRunner, repoDir string) error {
	c := commandCheckpointer{ctx: ctx, runner: runner}
	found, err := c.output("for head in MERGE_HEAD CHERRY_PICK_HEAD REVERT_HEAD; do git rev-parse -q --verify $head >/dev/null && echo $head; done; true", repoDir, "reading what is under way")
	if err != nil {
		return err
	}
	what, is := map[string]string{"MERGE_HEAD": "a merge", "CHERRY_PICK_HEAD": "a cherry-pick", "REVERT_HEAD": "a revert"}[strings.TrimSpace(found)]
	if !is {
		return nil
	}
	return fmt.Errorf("saga: %s is under way in this repository, which a saga would end or undo; finish it or stop it first", what)
}

// MarkChapter notes down how the tree is when a chapter begins.
func (c commandCheckpointer) MarkChapter(repoDir string) (ChapterMark, error) {
	// `git stash create` writes a commit object for the current worktree and
	// index without moving anything: the user's uncommitted edits, captured,
	// their history untouched. Empty output means a clean tree.
	snapshot, err := c.output("git stash create", repoDir, "mark")
	if err != nil {
		return ChapterMark{}, err
	}
	untracked, err := c.names("git ls-files -z --others --exclude-standard", repoDir, "mark")
	if err != nil {
		return ChapterMark{}, err
	}
	head, err := c.output("git rev-parse HEAD", repoDir, "mark")
	if err != nil {
		return ChapterMark{}, err
	}
	mark := ChapterMark{Snapshot: strings.TrimSpace(snapshot), Head: strings.TrimSpace(head), Exact: true}
	mark.remember(untracked)
	return mark, nil
}

// chmodFolder is os.Chmod, but for the tests.
var chmodFolder = os.Chmod

// unlock has kolk write to the folders that these files are in, where it may. It returns
// the files that stay locked, those that do not, and what locks the folders again.
func unlock(repoDir string, names []string) (locked, rest []string, lock func()) {
	asked := make([]string, len(names))
	for i, name := range names {
		asked[i] = name
		// A folder that is in the place of a file goes, with all that is in it.
		if info, err := os.Lstat(filepath.Join(repoDir, filepath.FromSlash(name))); err == nil && info.IsDir() {
			asked[i] = strings.TrimSuffix(name, "/") + "/"
		}
	}
	not, lock := shell.Unlock(chmodFolder, repoDir, asked...)
	for i, name := range names {
		if not[asked[i]] {
			locked = append(locked, name)
		} else {
			rest = append(rest, name)
		}
	}
	return locked, rest, lock
}

// hidden are the files in folders that kolk may not look into. Git passes over those.
func hidden(repoDir string, names []string) (in []string) {
	closed := map[string]bool{}
	for _, name := range names {
		folder := path.Dir(name)
		if _, known := closed[folder]; !known {
			_, err := os.Lstat(filepath.Join(repoDir, filepath.FromSlash(name)))
			closed[folder] = errors.Is(err, fs.ErrPermission)
		}
		if closed[folder] {
			in = append(in, name)
		}
	}
	return in
}

// RollbackChapter puts the tree back to the mark: tracked files to their
// content at chapter start (the user's own edits included, the chapter's
// gone), files that were not there at the mark removed, and what is staged
// as it was. Without a mark it
// does the one thing that cannot destroy the user's files: tracked files back
// to HEAD, untracked files left where they are.
//
// A chapter can leave folders that are read only. Those that are the person's are opened
// for as long as this takes; what is in the others stays, and is returned.
func (c commandCheckpointer) RollbackChapter(repoDir string, mark *ChapterMark) (left []string, err error) {
	if err := nothingUnderWay(c.ctx, c.runner, repoDir); err != nil {
		return nil, err
	}
	base, staged := "HEAD", "HEAD"
	if mark != nil && mark.Snapshot != "" {
		if !isHex(mark.Snapshot) {
			return nil, fmt.Errorf("saga: rollback mark %q is not a commit hash", mark.Snapshot)
		}
		// The second parent of what git stash makes is the index as it was.
		base, staged = mark.Snapshot, mark.Snapshot+"^2"
	}
	inBase, err := c.names("git ls-tree -r -z --name-only "+base, repoDir, "rollback")
	if err != nil {
		return nil, err
	}
	left, _, lock := unlock(repoDir, hidden(repoDir, inBase))
	defer lock()
	// Git diff follows the settings that the person has for reading one, and fails when
	// such a setting names a file that is gone. This does not. The index is refreshed first
	// for a file that only looks different.
	changed, err := c.names("git update-index -q --refresh >/dev/null 2>&1; git diff-index -z --no-renames --name-only --diff-filter=MDT "+base, repoDir, "rollback")
	if err != nil {
		return left, err
	}
	locked, rest, lock := unlock(repoDir, subtract(changed, left))
	defer lock()
	if left = append(left, locked...); len(left) == 0 {
		err = c.mustRun("git checkout "+base+" -- .", repoDir, "rollback")
	} else {
		err = c.inParts("git --literal-pathspecs checkout "+base+" -- ", rest, repoDir, "rollback")
	}
	if err != nil || mark == nil {
		return left, err
	}
	remove := func(command string, made []string) error {
		// The saga's own artifact is never a chapter's file: it is written after
		// the mark on the wake that creates it, and a rollback that removed it would
		// erase the record of the rollback.
		locked, rest, lock := unlock(repoDir, subtract(mark.madeSince(made), []string{sagaArtifactName}))
		defer lock()
		left = append(left, locked...)
		return c.inParts(command, rest, repoDir, "rollback")
	}
	indexed, err := c.names("git ls-files -z", repoDir, "rollback")
	if err != nil {
		return left, err
	}
	// A file of the person that was not in git can be in the index by now: a
	// chapter may have run git add -A.
	if err := remove("rm -f -- ", subtract(indexed, inBase)); err != nil {
		return left, err
	}
	untracked, err := c.names("git ls-files -z --others --exclude-standard", repoDir, "rollback")
	if err != nil {
		return left, err
	}
	if err := remove("rm -rf -- ", untracked); err != nil {
		return left, err
	}
	return left, c.mustRun("git read-tree --reset "+staged, repoDir, "rollback")
}

// stillThere says what a rollback left. The next mark has it, so no later chapter commits
// it or takes it back.
func stillThere(left []string) string {
	if len(left) == 0 {
		return ""
	}
	return "; still as the chapter left it, because kolk may not change it or the folder it is in: " + engine.SomeNames(left)
}

func (c commandCheckpointer) output(command, repoDir, what string) (string, error) {
	result, err := c.runner.Answer(c.ctx, command, repoDir)
	if err != nil {
		return "", fmt.Errorf("saga: %s could not run: %w", what, err)
	}
	if result.Failure != "" || result.ExitCode != 0 {
		return "", fmt.Errorf("saga: %s failed: %s", what, result.Failure)
	}
	return result.Output, nil
}

// names asks git for a list of files, with -z: each name ends with a zero byte, the only
// one that cannot be in a name. Without it git writes many names in another way than they
// are, "cl\303\251.txt" for clé.txt.
func (c commandCheckpointer) names(command, repoDir, what string) ([]string, error) {
	out, err := c.output(command, repoDir, what)
	if err != nil || out == "" {
		return nil, err
	}
	return strings.Split(strings.TrimSuffix(out, "\x00"), "\x00"), nil
}

// maxNames is how many bytes of names one command gets. Linux takes no more than 128 KB
// for all of a command that a shell is given.
const maxNames = 64 << 10

// inParts runs a command that ends in names of files, for as many of them at a time as fit.
// There is nothing to run for none.
func (c commandCheckpointer) inParts(command string, files []string, repoDir, what string) error {
	for len(files) > 0 {
		n, size := 0, 0
		for n < len(files) && (n == 0 || size+len(files[n]) < maxNames) {
			size += len(shell.Quote(files[n])) + 1
			n++
		}
		if err := c.mustRun(command+quoteAll(files[:n]), repoDir, what); err != nil {
			return err
		}
		files = files[n:]
	}
	return nil
}

// subtract returns the members of have that are not in except, in order.
func subtract(have, except []string) []string {
	skip := make(map[string]bool, len(except))
	for _, e := range except {
		skip[e] = true
	}
	var out []string
	for _, h := range have {
		if !skip[h] {
			out = append(out, h)
		}
	}
	return out
}

func quoteAll(paths []string) string {
	quoted := make([]string, len(paths))
	for i, p := range paths {
		quoted[i] = shell.Quote(p)
	}
	return strings.Join(quoted, " ")
}

// HasChanges reports whether the working tree has anything to commit.
// overDirtyTree reports that the mark was taken over a tree that already had
// uncommitted work. Over a clean tree everything dirty afterwards is the
// chapter's, and the whole-tree commands are exactly right.
func (m *ChapterMark) overDirtyTree() bool {
	return m != nil && (m.Snapshot != "" || len(m.Untracked) > 0)
}

// chapterPaths lists what the chapter changed: tracked paths that differ from
// the mark's snapshot (edits, deletions, and files it added to the index) and, in
// made, untracked files the mark did not list. The user's pre-existing dirty files
// are in the snapshot as they were, so an unchanged one does not appear. One that was
// untracked is theirs also when the chapter staged it.
func (c commandCheckpointer) chapterPaths(repoDir string, mark *ChapterMark) (changed, made []string, err error) {
	base := "HEAD"
	if mark.Snapshot != "" {
		if !isHex(mark.Snapshot) {
			return nil, nil, fmt.Errorf("saga: chapter mark %q is not a commit hash", mark.Snapshot)
		}
		base = mark.Snapshot
	}
	changed, err = c.names("git diff -z --no-renames --name-only "+base, repoDir, "commit")
	if err != nil {
		return nil, nil, err
	}
	untracked, err := c.names("git ls-files -z --others --exclude-standard", repoDir, "commit")
	if err != nil {
		return nil, nil, err
	}
	return mark.madeSince(changed), mark.madeSince(untracked), nil
}

func (c commandCheckpointer) HasChanges(repoDir string, mark *ChapterMark) (bool, error) {
	if mark.overDirtyTree() {
		changed, made, err := c.chapterPaths(repoDir, mark)
		return len(changed)+len(made) > 0, err
	}
	result, err := c.runner.Answer(c.ctx, "git status --porcelain", repoDir)
	if err != nil {
		return false, fmt.Errorf("saga: reading the worktree could not run: %w", err)
	}
	if result.Failure != "" || result.ExitCode != 0 {
		return false, fmt.Errorf("saga: reading the worktree failed: %s", result.Failure)
	}
	return strings.TrimSpace(result.Output) != "", nil
}

func (c commandCheckpointer) mustRun(command, repoDir, what string) error {
	result, err := c.runner.Run(c.ctx, command, repoDir)
	if err != nil {
		return fmt.Errorf("saga: %s could not run: %w", what, err)
	}
	if result.Failure != "" || result.ExitCode != 0 {
		return fmt.Errorf("saga: %s failed: %s", what, result.Failure)
	}
	return nil
}

// isHex accepts the one shape a snapshot may have: a git object hash. HEAD is
// the only other base and is a constant, so neither needs quoting.
func isHex(s string) bool {
	if len(s) < 7 || len(s) > 64 {
		return false
	}
	for _, r := range s {
		if (r < '0' || r > '9') && (r < 'a' || r > 'f') {
			return false
		}
	}
	return true
}

// HeadMoved reports that the repository's HEAD is no longer the commit the
// mark was taken on -- the chapter, or something else, has been committed since.
func (c commandCheckpointer) HeadMoved(repoDir string, mark *ChapterMark) (bool, error) {
	if mark == nil || mark.Head == "" {
		return false, nil
	}
	head, err := c.output("git rev-parse HEAD", repoDir, "resume")
	if err != nil {
		return false, err
	}
	return strings.TrimSpace(head) != mark.Head, nil
}
