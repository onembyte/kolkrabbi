package shell

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/onembyte/kolkrabbi/internal/exectest"
)

// conversion is a way in which git keeps some files in another form than the one they have
// in the tree, with a text that does not survive it.
type conversion struct {
	attributes string
	settings   [][2]string
	text       string
}

var conversions = map[string]conversion{
	"none":                         {"", nil, "one\r\ntwo\n"},
	"git finds the text":           {"* text=auto\n", nil, "one\r\ntwo\r\n"},
	"with both endings":            {"* text=auto\n", nil, "one\r\ntwo\nthree\r\n"},
	"always as Unix has it":        {"*.txt text eol=lf\n", nil, "one\r\ntwo\r\n"},
	"always as Windows has it":     {"*.txt text eol=crlf\n", nil, "one\ntwo\n"},
	"by its ending alone":          {"*.txt eol=crlf\n", nil, "one\ntwo\n"},
	"the old name for it":          {"*.txt crlf\n", nil, "one\r\ntwo\r\n"},
	"by a setting":                 {"", [][2]string{{"core.autocrlf", "true"}}, "one\ntwo\n"},
	"by another":                   {"", [][2]string{{"core.autocrlf", "input"}}, "one\r\ntwo\r\n"},
	"with the name of the version": {"*.txt ident\n", nil, "$Id: of another tool $\ntwo\n"},
	"in another encoding":          {"*.txt working-tree-encoding=UTF-16\n", nil, "\xff\xfeo\x00n\x00\n\x00"},
	"through a filter":             {"*.txt filter=strip\n", [][2]string{{"filter.strip.clean", "grep -v output"}, {"filter.strip.smudge", "cat"}, {"filter.strip.required", "true"}}, "code\noutput 42\n"},
}

// project is that project, with files whose names git has to be told with care.
func (c conversion) project(t *testing.T, committed bool) (repo string, git func(...string) string) {
	t.Helper()
	repo, git = testRepo(t)
	for _, setting := range c.settings {
		git("config", setting[0], setting[1])
	}
	write(t, filepath.Join(repo, ".gitattributes"), c.attributes)
	for _, name := range []string{"a.txt", "same.txt", "sub/clé.txt", "sub/\"it's\".txt", "\"b.txt", "two\nlines.txt", "back\\slash.txt", "return\r"} {
		write(t, filepath.Join(repo, name), c.text)
	}
	for _, name := range []string{"same.txt", "a.txt"} {
		if err := os.Chmod(filepath.Join(repo, name), 0o700); err != nil {
			t.Fatal(err)
		}
	}
	if committed {
		git("add", "-A")
		git("commit", "-q", "-m", "two")
	}
	return repo, git
}

// Git has each of these files in another form, or would write it in another one. A task
// starts with the bytes that the person has, and what it did arrives as it left it: the
// files that it did not touch stay as they were.
func TestATaskHasTheBytesOfThePerson(t *testing.T) {
	t.Parallel()
	for name, c := range conversions {
		for _, committed := range []bool{true, false} {
			t.Run(name+map[bool]string{true: "", false: ", not committed"}[committed], func(t *testing.T) {
				t.Parallel()
				repo, _ := c.project(t, committed)
				before := filesOf(t, repo)
				o := ownTree{repo: repo, iso: NewWorktreeIsolator(filepath.Join(t.TempDir(), "trees"))}
				o.isolate(t)
				if got := filesOf(t, o.dir); !equalFiles(got, before) {
					t.Errorf("the task starts with %q\nthe person has %q", got, before)
				}
				does := `git status --porcelain >&2; test -z "$(git status --porcelain)"; rm sub/clé.txt; mv back*.txt sub; chmod 700 \"b.txt; `
				if name == "in another encoding" { // git adds nothing that is not in it
					o.does(t, does+`printf 'm\000\r\000\n\000' >> a.txt; printf '\377\376n\000\r\000\n\000' > new.txt`)
				} else {
					o.does(t, does+`printf 'more\r\n' >> a.txt; printf 'new\r\nline\n' > new.txt`)
				}
				want := filesOf(t, o.dir)
				o.land(t)
				if got := filesOf(t, repo); !equalFiles(got, want) {
					t.Errorf("the task left %q\nthe person has %q", want, got)
				}
				for _, file := range []string{"same.txt", "a.txt", "\"b.txt"} {
					if info, err := os.Stat(filepath.Join(repo, file)); err != nil || info.Mode()&0o100 == 0 {
						t.Errorf("%s cannot be run: %v", file, err)
					}
				}
			})
		}
	}
}

func (o ownTree) land(t *testing.T) {
	t.Helper()
	left, err := o.iso.Land(context.Background(), o.repo, o.dir, nil)
	if err != nil || left.Tree != "" {
		t.Fatalf("%+v: %v", left, err)
	}
}

// What git takes for no change is one: other endings, or an output that a filter takes out.
func TestAChangeOfATaskThatGitDoesNotSeeArrives(t *testing.T) {
	t.Parallel()
	for name, does := range map[string]string{
		"git finds the text":       `printf 'one\ntwo\n' > a.txt`,
		"always as Windows has it": `printf 'one\r\ntwo\r\n' > a.txt`,
		"through a filter":         `printf 'code\noutput 43\n' > a.txt`,
	} {
		repo, _ := conversions[name].project(t, true)
		o := ownTree{repo: repo, iso: NewWorktreeIsolator(filepath.Join(t.TempDir(), "trees"))}
		o.isolate(t)
		o.does(t, does)
		want := filesOf(t, o.dir)
		o.land(t)
		if got := filesOf(t, repo); !equalFiles(got, want) || got["a.txt"] == conversions[name].text {
			t.Errorf("%s: the task left %q\nthe person has %q", name, want, got)
		}
	}
}

// A task may be the one that tells git to convert. That is a line in one file, and not a
// change to all the others.
func TestATaskThatWritesAttributesChangesNothingElse(t *testing.T) {
	t.Parallel()
	repo, _ := conversions["none"].project(t, true)
	o := ownTree{repo: repo, iso: NewWorktreeIsolator(filepath.Join(t.TempDir(), "trees"))}
	o.isolate(t)
	o.does(t, `echo '*.txt text' > .gitattributes`)
	want := filesOf(t, o.dir)
	o.land(t)
	if got := filesOf(t, repo); !equalFiles(got, want) || got["a.txt"] != "one\r\ntwo\n" {
		t.Errorf("the task left %q\nthe person has %q", want, got)
	}
}

// Two tasks and the person change different lines of one file: each keeps its endings.
func TestTheLinesOfTwoTasksMeetInAFileWithReturns(t *testing.T) {
	t.Parallel()
	c := conversions["git finds the text"]
	c.text = "1\r\n2\r\n3\r\n4\r\n5\r\n6\r\n7\r\n8\r\n9\r\n10\r\n11\r\n12\r\n13\r\n14\r\n15\r\n"
	repo, git := c.project(t, true)
	iso := NewWorktreeIsolator(filepath.Join(t.TempDir(), "trees"))
	var trees []string
	for _, name := range []string{"t_one", "t_two"} {
		dir, err := iso.Isolate(context.Background(), repo, name)
		if err != nil {
			t.Fatal(err)
		}
		trees = append(trees, dir)
	}
	replace := func(dir, was, is string) {
		text := filesOf(t, dir)["a.txt"]
		if !strings.Contains(text, was) {
			t.Fatalf("no %q in %q", was, text)
		}
		write(t, filepath.Join(dir, "a.txt"), strings.Replace(text, was, is, 1))
	}
	replace(trees[0], "1\r\n", "ONE\r\n")
	replace(trees[1], "15\r\n", "FIFTEEN\r\n")
	replace(repo, "8\r\n", "mine\r\n")
	for _, dir := range trees {
		if _, err := iso.Land(context.Background(), repo, dir, nil); err != nil {
			t.Fatal(err)
		}
	}
	want := strings.NewReplacer("15", "FIFTEEN", "8", "mine").Replace(c.text)
	want = "ONE" + strings.TrimPrefix(want, "1")
	if got := filesOf(t, repo)["a.txt"]; got != want {
		t.Errorf("the file is %q, not %q", got, want)
	}

	// And where they change the same line, the person can bring over what is kept.
	dir, err := iso.Isolate(context.Background(), repo, "t_three")
	if err != nil {
		t.Fatal(err)
	}
	replace(dir, "ONE\r\n", "UNO\r\n")
	replace(repo, "ONE\r\n", "EINS\r\n")
	if _, err := iso.Land(context.Background(), repo, dir, nil); err == nil {
		t.Fatal("two changes to one line, and no refusal")
	}
	replace(repo, "EINS\r\n", "ONE\r\n")
	git("apply", filepath.Join(filepath.Dir(dir), "t_three.patch"))
	if got := filesOf(t, repo)["a.txt"]; !strings.HasPrefix(got, "UNO\r\n2\r\n") {
		t.Errorf("with the patch that is kept the file is %q", got)
	}
}

// git-lfs puts a large file somewhere else, and git has a few lines that name it. The
// bytes come back from there, so they are not kept once more, and it is git-lfs that
// writes the file for the person.
func TestALargeFileOfGitLFSArrives(t *testing.T) {
	t.Parallel()
	bin := filepath.Join(t.TempDir(), "lfs")
	exectest.Write(t, bin, `#!/bin/sh
store=$(git rev-parse --path-format=absolute --git-common-dir)/lfs; mkdir -p "$store"
if [ "$1" = clean ]; then
	cat > "$store/$$"; id=$(git hash-object --no-filters "$store/$$"); mv "$store/$$" "$store/$id"
	printf 'version https://git-lfs.github.com/spec/v1\noid sha256:%s\nsize 1\n' "$id"
else
	id=$(sed -n 's/^oid sha256://p'); test -n "$id"; cat "$store/$id"
fi
`)
	c := conversion{attributes: "* text=auto\n*.bin filter=lfs diff=lfs merge=lfs -text\n", text: "one\r\n", settings: [][2]string{
		{"filter.lfs.clean", Quote(bin) + " clean"}, {"filter.lfs.smudge", Quote(bin) + " smudge"}, {"filter.lfs.required", "true"},
	}}
	repo, git := c.project(t, true)
	for _, name := range []string{"same.bin", "changes.bin", "goes.bin", "moves.bin"} {
		write(t, filepath.Join(repo, name), "large\x00file "+name+"\r\n")
	}
	git("add", "-A")
	git("commit", "-q", "-m", "large files")
	write(t, filepath.Join(repo, "mine.bin"), "mine\x00\r\n")
	o := ownTree{repo: repo, iso: NewWorktreeIsolator(filepath.Join(t.TempDir(), "trees"))}
	o.isolate(t)
	if got, want := filesOf(t, o.dir), filesOf(t, repo); !equalFiles(got, want) {
		t.Errorf("the task starts with %q\nthe person has %q", got, want)
	}
	id := strings.TrimSpace(git("hash-object", "--no-filters", "same.bin"))
	if copies, _ := filepath.Glob(filepath.Join(repo, ".git", "worktrees", "*", "kolk", "objects", id[:2], id[2:])); len(copies) > 0 {
		t.Errorf("a large file is kept once more: %q", copies)
	}
	o.does(t, `printf 'other\000\r\n' > changes.bin; printf 'new\000\r\n' > new.bin; rm goes.bin; mv moves.bin sub/moved.bin; printf 'two\r\n' >> a.txt`)
	want := filesOf(t, o.dir)
	o.land(t)
	if got := filesOf(t, repo); !equalFiles(got, want) {
		t.Errorf("the task left %q\nthe person has %q", want, got)
	}

	// Refused as a whole, whichever of the two does not fit.
	for i, mine := range []string{"changes.bin", "a.txt"} {
		o.iso, o.dir = NewWorktreeIsolator(filepath.Join(t.TempDir(), "trees")), ""
		o.isolate(t)
		o.does(t, `echo theirs > changes.bin; printf 'theirs\r\n' > a.txt`)
		write(t, filepath.Join(repo, mine), []string{"mine\x00", "mine\r\n"}[i])
		before := filesOf(t, repo)
		if _, err := o.iso.Land(context.Background(), repo, o.dir, nil); err == nil {
			t.Errorf("%s changed on both sides, and no refusal", mine)
		}
		if got := filesOf(t, repo); !equalFiles(got, before) {
			t.Errorf("%s changed on both sides: the person had %q and has %q", mine, before, got)
		}
	}
}

// The repository of the person has no part of it afterwards, and the ways a repository
// can be laid out make no difference.
func TestBytesArriveInEveryKindOfRepository(t *testing.T) {
	t.Parallel()
	for name, prepare := range map[string]string{
		"in SHA-256":              `git init -q --object-format=sha256 r`,
		"without a tree":          `git init -q --bare b.git; git -C b.git worktree add -q --orphan -b x ../r || { git init -q r0; git -C r0 commit -q --allow-empty -m x; git clone -q --bare r0 b2.git; git -C b2.git worktree add -q --detach ../r; }`,
		"with its folder apart":   `git init -q --separate-git-dir apart r`,
		"in a folder with quotes": `mkdir 'a "b" \c'; git init -q 'a "b" \c/r'; ln -s 'a "b" \c/r' r`,
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			top := t.TempDir()
			run := func(script string) {
				t.Helper()
				cmd := exec.Command("sh", "-ec", script)
				cmd.Dir = top
				cmd.Env = append(os.Environ(), "GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@t", "GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@t")
				if out, err := cmd.CombinedOutput(); err != nil {
					t.Fatalf("%s: %v\n%s", script, err, out)
				}
			}
			run(prepare)
			run(`cd r; echo '* text=auto' > .gitattributes; printf 'one\r\ntwo\r\n' > a.txt; printf 'a\0\r\n' > b.bin; git add -A; git commit -q -m one; printf 'mine\r\n' >> a.txt`)
			repo, err := filepath.EvalSymlinks(filepath.Join(top, "r"))
			if err != nil {
				t.Fatal(err)
			}
			o := ownTree{repo: repo, iso: NewWorktreeIsolator(filepath.Join(t.TempDir(), "trees"))}
			o.isolate(t)
			o.does(t, `printf 'more\r\n' >> a.txt; printf 'c\0\r\n' > b.bin`)
			o.land(t)
			if got := filesOf(t, repo); got["a.txt"] != "one\r\ntwo\r\nmine\r\nmore\r\n" || got["b.bin"] != "c\x00\r\n" {
				t.Errorf("the person has %q", got)
			}
			run(`cd r; for f in a.txt b.bin; do ! git cat-file -e $(git hash-object --no-filters $f) || { echo $f is in the repository; exit 1; }; done`)
			o.iso.Release(context.Background(), repo, o.dir)
			if _, err := os.Stat(o.dir); !errors.Is(err, os.ErrNotExist) {
				t.Errorf("the tree is still there: %v", err)
			}
			err = filepath.WalkDir(top, func(path string, _ os.DirEntry, err error) error {
				if filepath.Base(path) == "kolk" {
					t.Errorf("left behind: %s", path)
				}
				return err
			})
			if err != nil {
				t.Error(err)
			}
		})
	}
}

// A disk that has no links is in the settings of the repository, and those count.
func TestWhatTheDiskOfThePersonCanDoCounts(t *testing.T) {
	t.Parallel()
	repo, git := testRepo(t)
	git("config", "core.symlinks", "false")
	o := ownTree{repo: repo, iso: NewWorktreeIsolator(filepath.Join(t.TempDir(), "trees"))}
	o.isolate(t)
	o.does(t, "ln -s a.txt link")
	o.land(t)
	if info, err := os.Lstat(filepath.Join(repo, "link")); err != nil || !info.Mode().IsRegular() {
		t.Errorf("a link was made: %v, %v", info, err)
	}
}

// A link is a name in git. What it leads to is no file of the project.
func TestNoBytesGoThroughALink(t *testing.T) {
	t.Parallel()
	repo, git := conversions["git finds the text"].project(t, true)
	if err := os.Symlink("../outside.txt", filepath.Join(repo, "link.txt")); err != nil {
		t.Fatal(err)
	}
	git("add", "-A")
	git("commit", "-q", "-m", "a link")
	trees := filepath.Join(t.TempDir(), "trees")
	write(t, filepath.Join(filepath.Dir(repo), "outside.txt"), "beside the project\r\n")
	write(t, filepath.Join(trees, "outside.txt"), "beside the tree\n")
	o := ownTree{repo: repo, iso: NewWorktreeIsolator(trees)}
	o.isolate(t)
	if got := read(t, filepath.Join(trees, "outside.txt")); got != "beside the tree\n" {
		t.Errorf("the file outside is %q", got)
	}
}

// A task that an earlier version began has a tree without the note of its bytes. It is
// brought over as that version would have done it.
func TestATreeOfAnEarlierVersionLandsAsItDid(t *testing.T) {
	t.Parallel()
	repo, git := conversions["git finds the text"].project(t, true)
	o := ownTree{repo: repo, iso: NewWorktreeIsolator(filepath.Join(t.TempDir(), "trees"))}
	o.isolate(t)
	notes, _ := filepath.Glob(filepath.Join(repo, ".git", "worktrees", "*", "kolk"))
	if len(notes) != 1 {
		t.Fatalf("the notes are %q", notes)
	}
	if err := os.RemoveAll(notes[0]); err != nil {
		t.Fatal(err)
	}
	if err := o.iso.Resume(context.Background(), repo, "t_one", o.dir); err != nil {
		t.Fatal(err)
	}
	o.does(t, `printf 'one\ntwo\nthree\n' > a.txt; echo new > new.txt`)
	o.land(t)
	if got := filesOf(t, repo); got["a.txt"] != "one\ntwo\nthree\n" || got["new.txt"] != "new\n" || got["same.txt"] != "one\r\ntwo\r\n" {
		t.Errorf("the person has %q", got)
	}
	if got := git("status", "--porcelain"); got != " M a.txt\n?? new.txt\n" {
		t.Errorf("git status says %q", got)
	}
}
