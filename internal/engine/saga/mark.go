package saga

import (
	"context"
	"fmt"
	"path"
	"slices"
	"strings"

	"github.com/onembyte/kolkrabbi/internal/engine"
	"github.com/onembyte/kolkrabbi/internal/shell"
)

// A chapter begins with a mark: how the person's files are, and what they have staged. A
// rollback goes back to it, and a commit has only what is different from it. Without one
// nobody can tell what is the chapter's, so a chapter that cannot have one does not begin.

// noCommitYet is the Head of a mark in a repository that has no commit yet.
const noCommitYet = "none"

// markScript prints the last commit, or none, and then a commit of the files as they are,
// whose second parent has what is staged, as git stash makes it. That one is left out when
// all is as in the last commit.
//
// Git stash cannot do that before the first commit, nor with a file that was only announced,
// with git add -N. Such a file is in the files here, and not in what is staged.
//
// All of it is done in a copy of the person's index, which an editor may have locked. That
// has the time of theirs, by which git knows which files it has to look into. The names are
// for the commits, which are not the person's.
//
// Git add passes over what is outside of a sparse checkout, and since 2.54 over a repository
// inside this one that is not to be watched. Those files are staged by their names.
const markScript = byKolk + `
own=$(git rev-parse --git-path kolk-chapter-index) && index=$(git rev-parse --git-path index) || exit
trap 'rm -f -- "$own" "$own-names"' EXIT
if test -f "$index"; then cp -p -- "$index" "$own" || exit; fi
staged=$(GIT_INDEX_FILE="$own" git write-tree) || exit
files=$(
	export GIT_INDEX_FILE="$own"
	git add -u && git diff-files -z --name-only --ignore-submodules=dirty >"$own-names" &&
		git update-index -z --remove --stdin <"$own-names" && git write-tree
) || exit
if head=$(git rev-parse -q --verify HEAD); then
	echo "$head"
	last=$(git rev-parse "$head^{tree}") || exit
	if test "$staged" = "$last" && test "$files" = "$last"; then exit 0; fi
else
	git symbolic-ref -q HEAD >/dev/null || exit
	echo none
	head=$(git mktree </dev/null) && head=$(git commit-tree -m none "$head") || exit
fi
staged=$(git commit-tree -m staged -p "$head" "$staged") && git commit-tree -m files -p "$head" -p "$staged" "$files"`

const byKolk = "export GIT_AUTHOR_NAME=kolk GIT_AUTHOR_EMAIL=kolk@localhost GIT_COMMITTER_NAME=kolk GIT_COMMITTER_EMAIL=kolk@localhost"

// commitScript makes such a commit of trees: the last commit, what is staged, and the files.
const commitScript = byKolk + `
head=%s
staged=$(git commit-tree -m staged -p "$head" %s) && git commit-tree -m files -p "$head" -p "$staged" %s`

// MarkChapter notes down how the tree is when a chapter begins.
func (c commandCheckpointer) MarkChapter(repoDir string) (ChapterMark, error) {
	if err := c.committer(repoDir); err != nil {
		return ChapterMark{}, err
	}
	out, err := c.output(markScript, repoDir, "mark")
	if err != nil {
		if c.ctx.Err() != nil {
			return ChapterMark{}, err
		}
		if names, _ := c.names(differs+"--name-only --diff-filter=U", repoDir, "mark"); len(names) > 0 {
			return ChapterMark{}, fmt.Errorf("saga: there are conflicts that are not resolved, and a chapter could not be taken back over those. Resolve them first: %s", engine.SomeNames(names))
		}
		// Git says one thing in several lines, the first of which has the file.
		why, _, _ := strings.Cut(strings.TrimPrefix(err.Error(), "saga: mark failed: "), "\n")
		return ChapterMark{}, fmt.Errorf("saga: git cannot note down how your files are, so a chapter could not be taken back: %s", why)
	}
	untracked, err := c.names("git ls-files -z --others --exclude-standard", repoDir, "mark")
	if err != nil {
		return ChapterMark{}, err
	}
	head, snapshot, _ := strings.Cut(strings.TrimSpace(out), "\n")
	mark := ChapterMark{Snapshot: snapshot, Head: head, Exact: true}
	mark.remember(untracked)
	return mark, nil
}

const whoCommits = "git var GIT_AUTHOR_IDENT && git var GIT_COMMITTER_IDENT"

// committer refuses when git has nobody to make a commit by. It would say so when the
// chapter is done and paid for.
func (c commandCheckpointer) committer(repoDir string) error {
	result, err := c.runner.Answer(c.ctx, whoCommits, repoDir)
	if err != nil {
		return fmt.Errorf("saga: reading who commits could not run: %w", err)
	}
	if !result.failed() {
		return nil
	}
	if err := c.ctx.Err(); err != nil {
		return err
	}
	// Git says much, and what is wrong last.
	why := strings.TrimSpace(result.Said)
	why = strings.TrimPrefix(why[strings.LastIndexByte(why, '\n')+1:], "fatal: ")
	return fmt.Errorf("saga: a chapter could not be committed, because git cannot say by whom: %s. Tell it with git config, user.name and user.email", why)
}

// head is the last commit, or noCommitYet.
func (c commandCheckpointer) head(repoDir string) (string, error) {
	head, err := c.output("git rev-parse -q --verify HEAD || { git symbolic-ref -q HEAD >/dev/null && echo none; }", repoDir, "reading HEAD")
	return strings.TrimSpace(head), err
}

// headTree is the commit that a chapter's own is made on, or a tree with nothing in it.
func (c commandCheckpointer) headTree(repoDir string) (string, error) {
	head, err := c.head(repoDir)
	if head != noCommitYet || err != nil {
		return "HEAD", err
	}
	tree, err := c.output("git mktree </dev/null", repoDir, "commit")
	return strings.TrimSpace(tree), err
}

// ownIndex is an index beside the person's.
type ownIndex struct {
	path string // quoted
	use  string // goes before a git command that is to use it
}

// indexOf makes one that begins as a commit or a tree, and returns what removes it.
func (c commandCheckpointer) indexOf(repoDir, begin string) (own ownIndex, done func(), err error) {
	file, err := c.output("git rev-parse --git-path kolk-chapter-index", repoDir, "reading the repository")
	if err != nil {
		return own, nil, err
	}
	own.path = shell.Quote(strings.TrimSuffix(file, "\n"))
	own.use = "GIT_INDEX_FILE=" + own.path + " "
	done = func() { _ = c.mustRun("rm -f -- "+own.path, repoDir, "clearing up") }
	if err := c.mustRun("git read-tree --reset --index-output="+own.path+" "+begin, repoDir, "commit"); err != nil {
		done()
		return own, nil, err
	}
	return own, done, nil
}

// rulesOf is a tree that has the ignore rules of when a mark was taken just now, also those
// that are in no commit.
func (c commandCheckpointer) rulesOf(repoDir string, mark *ChapterMark) (string, error) {
	rules := slices.DeleteFunc(mark.untracked(), func(name string) bool { return path.Base(name) != ".gitignore" })
	own, done, err := c.indexOf(repoDir, mark.base())
	if err != nil {
		return "", err
	}
	defer done()
	if err := c.put(own, nil, rules, repoDir); err != nil {
		return "", err
	}
	tree, err := c.output(own.use+"git write-tree", repoDir, "noting the ignore rules")
	return strings.TrimSpace(tree), err
}

// hiddenAt returns those of the names that git ignores by the rules of a commit, whatever
// the rules are now. The files with the rules are written to a folder of their own, and git
// is asked there.
func (c commandCheckpointer) hiddenAt(repoDir, commit string, names []string) (hidden []string, err error) {
	const what = "reading the ignore rules"
	if commit == "" || len(names) == 0 {
		return nil, nil
	}
	if !isHex(commit) {
		return nil, fmt.Errorf("saga: %q is not a commit or a tree", commit)
	}
	rules, err := c.names("git ls-tree -r -z --name-only "+commit, repoDir, what)
	if err != nil {
		return nil, err
	}
	rules = slices.DeleteFunc(rules, func(name string) bool { return path.Base(name) != ".gitignore" })
	own, done, err := c.indexOf(repoDir, commit)
	if err != nil {
		return nil, err
	}
	defer done()
	folder := own.path + "-rules" // two quoted words side by side are one
	if err := c.mustRun("rm -rf -- "+folder+" && mkdir "+folder, repoDir, what); err != nil {
		return nil, err
	}
	defer func() { _ = c.mustRun("rm -rf -- "+folder, repoDir, "clearing up") }()
	if err := c.inParts(own.use+"git checkout-index -q --prefix="+folder+"/ -- ", rules, repoDir, what); err != nil {
		return nil, err
	}
	for part := range parts(names) {
		// It ends with 1 when it ignores none of them, which is an answer.
		some, err := c.names("{ printf '%s\\0' "+quoteAll(part)+" | git --work-tree="+folder+" check-ignore --no-index -z --stdin || test $? = 1; }", repoDir, what)
		if err != nil {
			return nil, err
		}
		hidden = append(hidden, some...)
	}
	return hidden, nil
}

// HeadMoved reports that the repository's HEAD is no longer the commit the
// mark was taken on -- the chapter, or something else, has been committed since.
func (c commandCheckpointer) HeadMoved(repoDir string, mark *ChapterMark) (bool, error) {
	if mark == nil || mark.Head == "" {
		return false, nil
	}
	head, err := c.head(repoDir)
	return head != mark.Head, err
}

// underWay are the things that a person can be in the middle of, by what git keeps for
// them. A rebase of the old kind and git am use the same folder.
var underWay = []struct{ is, what string }{
	{"rebase-merge", "a rebase"}, {"rebase-apply/applying", "git am"}, {"rebase-apply", "a rebase"}, {"BISECT_LOG", "a bisect"},
	{"MERGE_HEAD", "a merge"}, {"CHERRY_PICK_HEAD", "a cherry-pick"}, {"REVERT_HEAD", "a revert"},
}

// nothingUnderWay refuses while the person is in the middle of a merge, for one. The next
// commit is the end of that, whatever is in it, and a rollback would take back what they
// have resolved so far. What is committed in a rebase or a bisect is gone from the branch
// when they stop it.
func nothingUnderWay(ctx context.Context, runner CommandRunner, repoDir string) error {
	ask := "for it in"
	for _, one := range underWay {
		ask += " " + one.is
	}
	c := commandCheckpointer{ctx: ctx, runner: runner}
	found, err := c.output(ask+`; do test -e "$(git rev-parse --git-path $it)" && echo $it; done; true`, repoDir, "reading what is under way")
	if err != nil {
		return err
	}
	found, _, _ = strings.Cut(found, "\n")
	for _, one := range underWay {
		if one.is == found {
			return fmt.Errorf("saga: %s is under way in this repository, and a chapter would come in between; finish it or stop it first", one.what)
		}
	}
	return nil
}
