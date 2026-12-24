package saga

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path"
	"path/filepath"
	"slices"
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
	// The artifact rides with every chapter commit, as it always has; a
	// path that did not change is a no-op to add.
	gone, there, err := c.goneAndThere(repoDir, changed, append(made, sagaArtifactName))
	if err != nil {
		return err
	}
	own, done, err := c.ownIndex(repoDir, "HEAD")
	if err != nil {
		return err
	}
	defer done()
	for _, index := range []string{"", own} {
		if err := c.put(index, gone, there, repoDir); err != nil {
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

// goneAndThere splits what changed into the files that are neither on disk nor in the index,
// on which git add fails, and the others.
func (c commandCheckpointer) goneAndThere(repoDir string, changed, made []string) (gone, there []string, err error) {
	indexed, err := c.names("git ls-files -z", repoDir, "commit")
	if err != nil {
		return nil, nil, err
	}
	deleted, err := c.names("git ls-files -z --deleted", repoDir, "commit")
	if err != nil {
		return nil, nil, err
	}
	gone = subtract(changed, subtract(indexed, deleted))
	return gone, append(subtract(changed, gone), made...), nil
}

// ownIndex makes an index beside the person's, which begins as a commit. It returns what to
// put before a git command that is to use it, and what removes it.
func (c commandCheckpointer) ownIndex(repoDir, begin string) (own string, done func(), err error) {
	path, err := c.output("git rev-parse --git-path kolk-chapter-index", repoDir, "commit")
	if err != nil {
		return "", nil, err
	}
	index := shell.Quote(strings.TrimSuffix(path, "\n"))
	done = func() { _ = c.mustRun("rm -f -- "+index, repoDir, "commit") }
	if err := c.mustRun("git read-tree --reset --index-output="+index+" "+begin, repoDir, "commit"); err != nil {
		done()
		return "", nil, err
	}
	return "GIT_INDEX_FILE=" + index + " ", done, nil
}

// put has the files of the tree in an index: the person's, or one of ownIndex.
func (c commandCheckpointer) put(index string, gone, there []string, repoDir string) error {
	git := index + "git --literal-pathspecs "
	if err := c.inParts(git+"rm -q --cached --ignore-unmatch -- ", gone, repoDir, "commit"); err != nil {
		return err
	}
	// They are named because they are the chapter's, also when git ignores them.
	return c.inParts(git+"add -A -f -- ", there, repoDir, "commit")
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
		// A folder that is in the place of a file goes, with all that is in it.
		asked[i], _ = onDisk(repoDir, name)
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

// onDisk is the name with a slash at its end when it is a folder's. Git writes that of a
// repository inside this one without, once it is staged.
func onDisk(repoDir, name string) (string, bool) {
	name = strings.TrimSuffix(name, "/")
	info, err := os.Lstat(filepath.Join(repoDir, filepath.FromSlash(name)))
	if err == nil && info.IsDir() {
		name += "/"
	}
	return name, err == nil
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
	back, err := c.takeBack(repoDir, mark, nil)
	return back.locked, err
}

// takenBack is what became of the files that a chapter changed: those that are as they
// were, those that kolk may not change, and those that may not be the chapter's alone.
type takenBack struct{ files, locked, kept []string }

// takeBack is RollbackChapter. With the last attempt it takes back what that did, and
// nothing that is different since.
func (c commandCheckpointer) takeBack(repoDir string, mark *ChapterMark, last *attempt) (back takenBack, err error) {
	if err := nothingUnderWay(c.ctx, c.runner, repoDir); err != nil {
		return back, err
	}
	base, staged := "HEAD", "HEAD"
	if mark != nil && mark.Snapshot != "" {
		if !isHex(mark.Snapshot) {
			return back, fmt.Errorf("saga: rollback mark %q is not a commit hash", mark.Snapshot)
		}
		// The second parent of what git stash makes is the index as it was.
		base, staged = mark.Snapshot, mark.Snapshot+"^2"
	}
	inBase, err := c.names("git ls-tree -r -z --name-only "+base, repoDir, "rollback")
	if err != nil {
		return back, err
	}
	locked, _, lock := unlock(repoDir, hidden(repoDir, inBase))
	defer lock()
	back.locked = locked
	changed, err := c.names(differs+"--diff-filter=MDT "+base, repoDir, "rollback")
	if err != nil {
		return back, err
	}
	// own leaves out what may not be the chapter's alone.
	own := func(names []string) (its []string) {
		for _, name := range names {
			switch {
			case last == nil || last.alone(name) && !last.inTheWay(repoDir, name):
				its = append(its, name)
			case last.did[name] || !last.since[name] && name != sagaArtifactName:
				back.kept = append(back.kept, name)
			}
		}
		return its
	}
	changed = own(subtract(changed, back.locked))
	locked, rest, lock := unlock(repoDir, changed)
	defer lock()
	back.files, back.locked = rest, append(back.locked, locked...)
	// They are named one by one. For all of the tree git writes the person's own edits
	// anew, which fails when kolk may not change one, and gives them other line endings.
	if err := c.inParts("git --literal-pathspecs checkout "+base+" -- ", rest, repoDir, "rollback"); err != nil || mark == nil {
		return back, err
	}
	remove := func(made []string) error {
		// The saga's own artifact is never a chapter's file: it is written after
		// the mark on the wake that creates it, and a rollback that removed it would
		// erase the record of the rollback.
		var there []string
		for _, name := range subtract(mark.madeSince(made), []string{sagaArtifactName}) {
			if name, is := onDisk(repoDir, name); is {
				there = append(there, name)
			}
		}
		locked, rest, lock := unlock(repoDir, own(there))
		defer lock()
		back.files, back.locked = append(back.files, rest...), append(back.locked, locked...)
		return c.inParts("rm -rf -- ", rest, repoDir, "rollback")
	}
	indexed, err := c.names("git ls-files -z", repoDir, "rollback")
	if err != nil {
		return back, err
	}
	// A file of the person that was not in git can be in the index by now: a
	// chapter may have run git add -A.
	if err := remove(subtract(indexed, inBase)); err != nil {
		return back, err
	}
	untracked, err := c.names("git ls-files -z --others --exclude-standard", repoDir, "rollback")
	if err != nil {
		return back, err
	}
	if err := remove(untracked); err != nil {
		return back, err
	}
	slices.Sort(back.kept)
	back.kept = slices.Compact(back.kept)
	if last == nil || last.asStaged {
		return back, c.mustRun("git read-tree --reset "+staged, repoDir, "rollback")
	}
	// The person has staged something since, so only what the attempt did goes back.
	did := subtract(slices.Collect(maps.Keys(last.did)), back.kept)
	return back, c.inParts("git --literal-pathspecs reset -q "+staged+" -- ", did, repoDir, "rollback")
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

// differs asks for the files that are not as they are in a commit. It compares what is in
// them: a file of the person that was not staged looks different otherwise. The settings
// are for reading a diff, and git fails on an order file that is gone.
const differs = "git -c diff.autoRefreshIndex=true diff -O/dev/null -z --no-renames --name-only "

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
	changed, err = c.names(differs+base, repoDir, "commit")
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
