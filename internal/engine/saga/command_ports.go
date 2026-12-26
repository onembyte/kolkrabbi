package saga

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"iter"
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
		case result.failed():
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

// sagaArtifactName is the progress artifact the saga keeps in the repository.
const sagaArtifactName = "SAGA.md"

// errNoMark is for a chapter of which nobody knows what is its own.
var errNoMark = errors.New("saga: there is no mark of how the files were when the chapter began, so nothing is committed or taken back")

// commandCheckpointer makes saga commits through a CommandRunner.
type commandCheckpointer struct {
	ctx    context.Context
	runner CommandRunner
	say    func(format string, args ...any) // nil when nobody listens
}

// NewCommandCheckpointer returns a GitCheckpointer backed by a command runner.
func NewCommandCheckpointer(ctx context.Context, runner CommandRunner) GitCheckpointer {
	return commandCheckpointer{ctx: ctx, runner: runner}
}

// CommitChapter stages what the chapter changed and commits it, returning the short hash.
func (c commandCheckpointer) CommitChapter(repoDir string, chapterNum int, summary string, mark *ChapterMark) (string, error) {
	if mark == nil {
		return "", errNoMark
	}
	if err := nothingUnderWay(c.ctx, c.runner, repoDir); err != nil {
		return "", err
	}
	was, err := c.goForward(repoDir, mark)
	if err != nil {
		return "", err
	}
	commit := "git commit -m " + shell.Quote(fmt.Sprintf("saga(chapter %d): %s", chapterNum, summary))
	if mark.overDirtyTree() {
		err = c.commitOwn(commit, repoDir, mark, was)
	} else {
		if err = c.mustRun("git add "+c.outside(repoDir)+"-A", repoDir, "commit"); err != nil {
			return "", err
		}
		var all bool
		if all, err = c.allCommitted(repoDir, mark, ""); err == nil && !all {
			err = c.makeCommit(commit, repoDir)
		}
	}
	if err != nil {
		return "", err
	}

	c, done := c.evenIfStopped()
	defer done()
	_ = c.sayWhere(repoDir, mark) // the commit is made, whatever comes of this
	result, err := c.runner.Answer(c.ctx, "git rev-parse --short HEAD", repoDir)
	if err != nil {
		return "", fmt.Errorf("saga: commit identity could not run: %w", err)
	}
	if result.failed() {
		return "", fmt.Errorf("saga: commit identity failed: %s", result.why())
	}
	hash := strings.TrimSpace(result.Output)
	if hash == "" {
		// Recording a chapter as committed at revision "" is worse than
		// failing: it reads as done and cannot be rewound to.
		return "", fmt.Errorf("saga: commit identity was empty")
	}
	return hash, nil
}

// tell says something about files, when there are any.
func (c commandCheckpointer) tell(format string, names []string) {
	if len(names) > 0 && c.say != nil {
		c.say(format, engine.SomeNames(names))
	}
}

// commitOwn commits what the chapter changed, and nothing of what the person has changed
// or staged. The commit is made from an index of its own, which begins as the last commit.
// Theirs gets the chapter's files too, or those would show up in it as taken back.
func (c commandCheckpointer) commitOwn(commit, repoDir string, mark *ChapterMark, was string) error {
	changed, made, err := c.chapterPaths(repoDir, mark)
	if err != nil {
		return err
	}
	undone, err := c.undone(repoDir, mark)
	if err != nil {
		return err
	}
	changed = append(subtract(changed, undone), undone...)
	base, staged, err := mark.compareWith()
	if err != nil {
		return err
	}
	inBase, err := c.names("git ls-tree -r -z --name-only "+base, repoDir, "commit")
	if err != nil {
		return err
	}
	thrown, theirs, over, err := c.thrownAway(repoDir, mark, was, changed, inBase)
	if err != nil {
		return err
	}
	changed = subtract(changed, theirs)
	secret, err := c.fromIgnored(repoDir, mark, append(changed, made...))
	if err != nil {
		return err
	}
	out := slices.Sorted(maps.Keys(secret.from))
	changed, made = secret.without(changed), secret.without(made)
	// The artifact rides with every chapter commit, as it always has; a
	// path that did not change is a no-op to add.
	gone, there, err := c.goneAndThere(repoDir, changed, append(made, sagaArtifactName))
	if err != nil {
		return err
	}
	mixed, stay, err := c.mixed(repoDir, mark, append(changed, made...), secret)
	if err != nil {
		return err
	}
	again := len(mixed) > 0 && stay == ""
	begin := mark.began()
	if !again {
		if begin, err = c.headTree(repoDir); err != nil {
			return err
		}
	}
	own, done, err := c.indexOf(repoDir, begin)
	if err != nil {
		return err
	}
	defer done()
	outside := c.outside(repoDir)
	for _, index := range []ownIndex{{}, own} {
		if err := c.put(index, outside, gone, there, repoDir); err != nil {
			return err
		}
	}
	// What the chapter has staged of the person's is not staged any more afterwards, and what
	// it has taken out is. It would be in their own next commit, and it can be a key.
	stray, err := c.names("git diff-index --cached -z --name-only --no-renames --ignore-submodules=dirty "+staged, repoDir, "commit")
	if err != nil {
		return err
	}
	stray = slices.DeleteFunc(subtract(stray, append(gone, there...)), func(name string) bool {
		return mark.waited[name] || !again && slices.Contains(mixed, name)
	})
	indexed, _, err := c.indexed(repoDir, "commit")
	if err != nil {
		return err
	}
	announced, err := c.announced(repoDir, mark, subtract(inBase, append(gone, there...)))
	if err != nil {
		return err
	}
	untracked, err := c.names("git ls-files -z --others --exclude-standard", repoDir, "commit")
	if err != nil {
		return err
	}
	now, err := c.notInGitNow(repoDir, mark)
	if err != nil {
		return err
	}
	old, err := c.commitAs(own, commit, repoDir, mark, again)
	if err != nil {
		return err
	}
	c, stop := c.evenIfStopped()
	defer stop()
	// A hook can have changed what was committed, a formatter for one. The commit is
	// made, so this may fail, on an editor that has locked their index: it has the
	// chapter's files already, as they were before the hook.
	_ = c.inParts("git --literal-pathspecs reset -q -- ", append(gone, there...), repoDir, "commit")
	_ = c.inParts("git --literal-pathspecs reset -q "+staged+" -- ", stray, repoDir, "commit")
	_ = c.announce(repoDir, announced, "commit")
	c.tell("Not in the commit, because git ignored these when the chapter began, under another name. To have one in git, commit it yourself: %s", secret.named(subtract(out, mixed)))
	out = subtract(append(subtract(stray, subtract(stray, indexed)), untracked...), mixed)
	_, around := mark.madeSince(repoDir, out)
	ignored := outsideOf(mark.ignored)
	seen := slices.DeleteFunc(out, func(name string) bool { return !ignored.has(name) })
	c.tell("Not in the commit, because git ignored it when the chapter began: %s", seen)
	c.tell("Not in the commit, because there are files of yours in it: %s", around)
	c.sayNotInGit(mark, now, ", so they are not in its commit")
	slices.Sort(thrown)
	c.sayWayBack("The chapter has taken out changes of yours that were in no commit", "them again", mark.Snapshot, thrown)
	c.sayHow("The chapter has taken out changes of yours in files that it has written in as well", "see yours, in the lines with a minus", "git diff ", mark.Snapshot, over)
	if !again {
		c.tell("The chapter has committed changes of yours as well, and kolk leaves its commits as they are "+stay+": %s", secret.named(mixed))
		return nil
	}
	c.tell("The chapter had committed changes of yours as well: %s. Its work is committed again, without them.", secret.named(mixed))
	_ = c.nameCommits(repoDir, madeCommits, "", old) // the commit is made, whatever comes of this
	return nil
}

// indexed returns the names that are in the index. Where one is a file there and a folder on
// disk, folder says so: the file is gone, and what is in the folder has names of its own.
func (c commandCheckpointer) indexed(repoDir, what string) (names []string, folder func(string) bool, err error) {
	entries, err := c.names("git ls-files -z --stage", repoDir, what)
	links := map[string]bool{}
	for _, entry := range entries {
		mode, name, _ := strings.Cut(entry, "\t")
		links[name] = strings.HasPrefix(mode, "160000 ")
		names = append(names, name)
	}
	return names, func(name string) bool {
		on, _ := onDisk(repoDir, name)
		return !links[name] && strings.HasSuffix(on, "/")
	}, err
}

// undone are the files of a chapter that are not as in the last commit. One that it has
// committed by itself and then undone is as it was when the chapter began, so chapterPaths
// does not have it. What the person had changed before that, or while the chapter waited, is
// theirs.
func (c commandCheckpointer) undone(repoDir string, mark *ChapterMark) ([]string, error) {
	if moved, err := c.HeadMoved(repoDir, mark); err != nil || !moved || mark.Branch == "" {
		return nil, err
	}
	theirs, err := c.edited(repoDir, mark)
	if err != nil {
		return nil, err
	}
	now, _, err := c.differing(repoDir, "HEAD", "", "commit")
	if err != nil {
		return nil, err
	}
	now, _ = mark.madeSince(repoDir, subtract(now, theirs))
	return slices.DeleteFunc(now, func(name string) bool { return mark.waited[name] }), nil
}

// goneAndThere splits what changed into the files that are neither on disk nor in the index,
// on which git add fails, and the others.
func (c commandCheckpointer) goneAndThere(repoDir string, changed, made []string) (gone, there []string, err error) {
	indexed, folder, err := c.indexed(repoDir, "commit")
	if err != nil {
		return nil, nil, err
	}
	gone = subtract(changed, indexed)
	for _, name := range subtract(changed, gone) {
		if _, is := onDisk(repoDir, name); is && !folder(name) {
			there = append(there, name)
		} else {
			gone = append(gone, name)
		}
	}
	return gone, append(there, made...), nil
}

// put has the files of the tree in an index: the person's, or one of ownIndex.
func (c commandCheckpointer) put(index ownIndex, outside string, gone, there []string, repoDir string) error {
	git := index.use + "git --literal-pathspecs "
	// By force, because git will not forget what is neither in the last commit nor on disk.
	if err := c.inParts(git+"rm "+outside+"-q -f --cached --ignore-unmatch -- ", gone, repoDir, "commit"); err != nil {
		return err
	}
	// They are named because they are the chapter's, also when git ignores them.
	return c.inParts(git+"add "+outside+"-A -f -- ", there, repoDir, "commit")
}

// outside is what git add and git rm are told in a sparse checkout. Without it they refuse
// the files outside of what is checked out, or leave them out and do not say so. Before
// 2.34 git does not know the word, and does not need it.
func (c commandCheckpointer) outside(repoDir string) string {
	const ask = `test "$(git config --type=bool core.sparseCheckout)" = true && git add -h 2>&1 | grep -q sparse`
	if result, err := c.runner.Answer(c.ctx, ask, repoDir); err != nil || result.failed() {
		return ""
	}
	return "--sparse "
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
// repository inside this one without, once it is staged. What a link leads to is not in the
// repository, and can be anybody's.
func onDisk(repoDir, name string) (string, bool) {
	name = strings.TrimSuffix(name, "/")
	for folder := path.Dir(name); folder != "."; folder = path.Dir(folder) {
		info, err := os.Lstat(filepath.Join(repoDir, filepath.FromSlash(folder)))
		if err == nil && info.Mode()&fs.ModeSymlink != 0 {
			return name, false
		}
	}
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
// as it was.
//
// A chapter can leave folders that are read only. Those that are the person's are opened
// for as long as this takes; what is in the others stays, and is returned.
func (c commandCheckpointer) RollbackChapter(repoDir string, mark *ChapterMark) (left []string, err error) {
	back, err := c.takeBack(repoDir, mark, nil)
	if err == nil {
		err = c.takeBackCommits(repoDir, mark)
	}
	if err == nil && len(back.stays)+len(back.lost) > 0 {
		// What stays is the person's from now on, and of what is lost they have been told.
		mark.remember(append(subtract(mark.untracked(), back.lost), back.stays...))
	}
	return back.locked, err
}

// takenBack is what became of the files that a chapter changed: those that are as they
// were, those that kolk may not change, and those that may not be the chapter's alone. Those
// in stays the chapter has only moved, and those in lost were not in git and are gone.
type takenBack struct{ files, locked, kept, stays, lost []string }

// takeBack is RollbackChapter. With the last attempt it takes back what that did, and
// nothing that is different since.
func (c commandCheckpointer) takeBack(repoDir string, mark *ChapterMark, last *attempt) (back takenBack, err error) {
	if mark == nil {
		return back, errNoMark
	}
	if err := nothingUnderWay(c.ctx, c.runner, repoDir); err != nil {
		return back, err
	}
	base, staged, err := mark.compareWith()
	if err != nil {
		return back, err
	}
	inBase, err := c.names("git ls-tree -r -z --name-only "+base, repoDir, "rollback")
	if err != nil {
		return back, err
	}
	locked, _, lock := unlock(repoDir, hidden(repoDir, inBase))
	defer lock()
	back.locked = locked
	changed, moved, err := c.differing(repoDir, base, "--diff-filter=MDT ", "rollback")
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
	// The saga writes its own file anew, with what a person has written in it by now.
	changed = own(subtract(subtract(changed, back.locked), []string{sagaArtifactName}))
	// What a link points to has a history of its own, and may have work in it.
	for _, name := range subtract(changed, subtract(changed, moved)) {
		back.locked = append(back.locked, name+"/")
	}
	locked, rest, lock := unlock(repoDir, subtract(changed, moved))
	defer lock()
	rest, brought, err := c.clearFor(repoDir, mark, rest)
	if err != nil {
		return back, err
	}
	defer func() {
		slices.Sort(brought)
		c.tell(onlyMoved, slices.Compact(brought))
	}()
	back.files, back.locked = rest, append(back.locked, locked...)
	// They are named one by one. For all of the tree git writes the person's own edits
	// anew, which fails when kolk may not change one, and gives them other line endings.
	if err := c.inParts("git --literal-pathspecs checkout "+base+" -- ", rest, repoDir, "rollback"); err != nil {
		return back, err
	}
	remove := func(made []string) error {
		// The saga's own artifact is never a chapter's file: it is written after
		// the mark on the wake that creates it, and a rollback that removed it would
		// erase the record of the rollback.
		var there []string
		made, around := mark.madeSince(repoDir, made)
		if last == nil {
			back.locked = append(back.locked, around...)
		} else {
			back.kept = append(back.kept, around...)
		}
		for _, name := range subtract(made, []string{sagaArtifactName}) {
			if name, is := onDisk(repoDir, name); is {
				there = append(there, name)
			}
		}
		locked, rest, lock := unlock(repoDir, own(there))
		defer lock()
		stays, err := c.onlyCopies(repoDir, mark, rest)
		if err != nil {
			return err
		}
		rest, brought, back.stays = subtract(rest, stays), append(brought, stays...), append(back.stays, stays...)
		back.files, back.locked = append(back.files, rest...), append(back.locked, locked...)
		return c.inParts("rm -rf -- ", rest, repoDir, "rollback")
	}
	indexed, folder, err := c.indexed(repoDir, "rollback")
	if err != nil {
		return back, err
	}
	// A file of the person that was not in git can be in the index by now: a
	// chapter may have run git add -A.
	if err := remove(slices.DeleteFunc(subtract(indexed, inBase), folder)); err != nil {
		return back, err
	}
	untracked, err := c.names("git ls-files -z --others --exclude-standard", repoDir, "rollback")
	if err != nil {
		return back, err
	}
	if err := remove(untracked); err != nil {
		return back, err
	}
	theirs, err := c.putBackNotInGit(repoDir, mark, last, brought)
	if err != nil {
		return back, err
	}
	back.files, back.locked, back.kept = append(back.files, theirs.files...), append(back.locked, theirs.locked...), append(back.kept, theirs.kept...)
	back.lost = theirs.lost
	slices.Sort(back.kept)
	back.kept = slices.Compact(back.kept)
	announced, err := c.announced(repoDir, mark, inBase)
	if err != nil {
		return back, err
	}
	if last != nil {
		// The person can have thought better of telling git.
		announced = subtract(announced, subtract(announced, indexed))
	}
	if last == nil || last.asStaged {
		err = c.mustRun("git read-tree --reset "+staged, repoDir, "rollback")
	} else {
		// The person has staged something since, so only what the attempt did goes back.
		did := append(subtract(slices.Collect(maps.Keys(last.did)), back.kept), last.staged...)
		slices.Sort(did)
		did = slices.Compact(did)
		err = c.inParts("git --literal-pathspecs reset -q "+staged+" -- ", did, repoDir, "rollback")
	}
	if err != nil {
		return back, err
	}
	return back, c.announce(repoDir, announced, "rollback")
}

// announce tells git of files again that the person had told it of, with git add -N.
func (c commandCheckpointer) announce(repoDir string, files []string, what string) error {
	if len(files) == 0 {
		return nil
	}
	return c.inParts("git --literal-pathspecs add "+c.outside(repoDir)+"-N -f -- ", files, repoDir, what)
}

// announced are the files of a mark that the person had told git of, with git add -N, and
// not staged. The marks of 1.3.7 have none.
func (c commandCheckpointer) announced(repoDir string, mark *ChapterMark, files []string) (names []string, err error) {
	if mark.Snapshot == "" || !mark.Exact {
		return nil, nil
	}
	staged, err := c.names("git ls-tree -r -z --name-only "+mark.Snapshot+"^2", repoDir, "rollback")
	if err != nil {
		return nil, err
	}
	for _, name := range subtract(files, staged) {
		if _, is := onDisk(repoDir, name); is {
			names = append(names, name)
		}
	}
	return names, nil
}

// stillThere says what a rollback left: what is locked, and the repositories inside the
// project, whose names end in a slash. The next mark has it, so no later chapter commits
// it or takes it back.
func stillThere(left []string) string {
	var locked, inner []string
	for _, name := range left {
		if strings.HasSuffix(name, "/") {
			inner = append(inner, name)
		} else {
			locked = append(locked, name)
		}
	}
	said := ""
	if len(locked) > 0 {
		said = "; still as the chapter left it, because kolk may not change it or the folder it is in: " + engine.SomeNames(locked)
	}
	if len(inner) > 0 {
		said += "; still as the chapter left it, because it is a repository of its own: " + engine.SomeNames(inner)
	}
	return said
}

func (c commandCheckpointer) output(command, repoDir, what string) (string, error) {
	result, err := c.runner.Answer(c.ctx, command, repoDir)
	if err != nil {
		return "", fmt.Errorf("saga: %s could not run: %w", what, err)
	}
	if result.failed() {
		return "", fmt.Errorf("saga: %s failed: %s", what, result.why())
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
	for part := range partsOf(files) {
		if err := c.mustRun(command+quoteAll(part), repoDir, what); err != nil {
			return err
		}
	}
	return nil
}

// partsOf are files in parts that are short enough for one command.
func partsOf(files []string) iter.Seq[[]string] {
	return func(yield func([]string) bool) {
		for len(files) > 0 {
			n, size := 0, 0
			for n < len(files) && (n == 0 || size+len(files[n]) < maxNames) {
				size += len(shell.Quote(files[n])) + 1
				n++
			}
			if !yield(files[:n]) {
				return
			}
			files = files[n:]
		}
	}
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

// overDirtyTree reports that the mark was taken over a tree that already had
// uncommitted work, or files that git ignores. Over a clean tree everything dirty afterwards is the
// chapter's, and the whole-tree commands are exactly right.
func (m *ChapterMark) overDirtyTree() bool {
	return m != nil && (m.Snapshot != "" || len(m.Untracked)+len(m.ignored) > 0)
}

// differs compares what is in the files: one of the person that was not staged looks
// different otherwise. The settings are for reading a diff, and git fails on an order file
// that is gone.
const differs = "git -c diff.autoRefreshIndex=true diff -O/dev/null -z --no-renames --ignore-submodules=dirty "

// differing are the files that are not as they are in a commit. A repository inside this
// one is a link to a commit there. The links that are at another one, or gone, are in moved
// too.
func (c commandCheckpointer) differing(repoDir, base, filter, what string) (names, moved []string, err error) {
	// Each is ":mode mode object object status" and a name.
	raw, err := c.names(differs+"--raw --no-abbrev "+filter+base, repoDir, what)
	if err != nil {
		return nil, nil, err
	}
	for i := 0; i+1 < len(raw); i += 2 {
		is, name := strings.Fields(raw[i]), raw[i+1]
		if len(is) == 5 && is[0] == ":160000" {
			// Git lists a link that is not at the commit that is staged, also when it is
			// where it was at the base.
			at, err := c.runner.Answer(c.ctx, "git "+shell.Quote("--git-dir="+name+"/.git")+" rev-parse -q --verify HEAD", repoDir)
			if err != nil {
				return nil, nil, fmt.Errorf("saga: %s could not run: %w", what, err)
			}
			if strings.TrimSpace(at.Output) == is[2] {
				continue
			}
			moved = append(moved, name)
		}
		names = append(names, name)
	}
	return names, moved, nil
}

// chapterPaths lists what the chapter changed: tracked paths that differ from
// the mark's snapshot (edits, deletions, and files it added to the index) and, in
// made, untracked files the mark did not list. The user's pre-existing dirty files
// are in the snapshot as they were, so an unchanged one does not appear. One that was
// untracked is theirs also when the chapter staged it, and one that they had staged also when
// the chapter unstaged it.
func (c commandCheckpointer) chapterPaths(repoDir string, mark *ChapterMark) (changed, made []string, err error) {
	base, _, err := mark.compareWith()
	if err != nil {
		return nil, nil, err
	}
	changed, _, err = c.differing(repoDir, base, "", "commit")
	if err != nil {
		return nil, nil, err
	}
	untracked, err := c.names("git ls-files -z --others --exclude-standard", repoDir, "commit")
	if err != nil {
		return nil, nil, err
	}
	unstaged, err := c.unstaged(repoDir, mark, changed)
	if err != nil {
		return nil, nil, err
	}
	if len(unstaged) > 0 {
		// Git takes a file that is not in the index for a deleted one. With an index that
		// has it, git says whether it is as it was.
		own, done, err := c.indexOf(repoDir, base)
		if err != nil {
			return nil, nil, err
		}
		defer done()
		differ, err := c.names(own.use+differs+"--name-only "+base, repoDir, "commit")
		if err != nil {
			return nil, nil, err
		}
		changed, untracked = subtract(changed, unstaged), subtract(untracked, unstaged)
		untracked = append(untracked, subtract(unstaged, subtract(unstaged, differ))...)
	}
	changed, _ = mark.madeSince(repoDir, changed)
	made, _ = mark.madeSince(repoDir, untracked)
	return changed, made, nil
}

// unstaged are those of the files that the person had staged as new, or told git of, and that
// are on disk and not in the index any more. One that was in the last commit is not among
// them: a chapter can take that out of git.
func (c commandCheckpointer) unstaged(repoDir string, mark *ChapterMark, changed []string) ([]string, error) {
	if !mark.isPlace() || len(changed) == 0 {
		return nil, nil
	}
	indexed, _, err := c.indexed(repoDir, "commit")
	if err != nil {
		return nil, err
	}
	names := slices.DeleteFunc(subtract(changed, indexed), func(name string) bool {
		on, is := onDisk(repoDir, name)
		return !is || strings.HasSuffix(on, "/")
	})
	if len(names) == 0 {
		return nil, nil
	}
	before, err := c.names("git ls-tree -r -z --name-only "+mark.began(), repoDir, "commit")
	return subtract(names, before), err
}

// HasChanges reports whether there is anything to check: files that are different, or what
// the chapter has committed by itself.
func (c commandCheckpointer) HasChanges(repoDir string, mark *ChapterMark) (bool, error) {
	if moved, err := c.HeadMoved(repoDir, mark); err != nil || moved {
		return moved, err
	}
	if mark.overDirtyTree() {
		changed, made, err := c.chapterPaths(repoDir, mark)
		if err != nil || len(changed)+len(made) > 0 {
			return err == nil, err
		}
		now, err := c.notInGitNow(repoDir, mark)
		return now.any(), err
	}
	result, err := c.runner.Answer(c.ctx, "git status --porcelain", repoDir)
	if err != nil {
		return false, fmt.Errorf("saga: reading the worktree could not run: %w", err)
	}
	if result.failed() {
		return false, fmt.Errorf("saga: reading the worktree failed: %s", result.why())
	}
	return strings.TrimSpace(result.Output) != "", nil
}

func (c commandCheckpointer) mustRun(command, repoDir, what string) error {
	result, err := c.runner.Run(c.ctx, command, repoDir)
	if err != nil {
		return fmt.Errorf("saga: %s could not run: %w", what, err)
	}
	if result.failed() {
		return fmt.Errorf("saga: %s failed: %s", what, result.why())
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
