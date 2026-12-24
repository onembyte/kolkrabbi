package saga

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// Names that git writes in another way than they are, that are a pattern, or that a shell
// could take for something else.
var oddNames = []string{
	"clé.txt", "with space.txt", " space first.txt", "space last.txt ", "a -> b.txt", `"quoted".txt`, `"all of it"`, "it's.txt",
	`back\slash.txt`, "new\nline.txt", "tab\t.txt", "[ID].tsx", "*.txt", ":x.txt", "-n.txt", "$HOME.txt", "\xe9-latin.txt",
}

// namesHere leaves out what this machine has no file for.
func namesHere(t *testing.T) []string {
	t.Helper()
	dir := t.TempDir()
	return slices.DeleteFunc(slices.Clone(oddNames), func(name string) bool {
		return os.WriteFile(filepath.Join(dir, name), nil, 0o600) != nil
	})
}

// left is what a repository has beside what gitRepo made and the saga's own file.
func left(t *testing.T, dir string) []string {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, entry := range entries {
		if !slices.Contains([]string{".git", "tracked.txt", "user.txt", sagaArtifactName}, entry.Name()) {
			names = append(names, entry.Name())
		}
	}
	return names
}

// saved is the mark as another day reads it: out of the saga's file.
func saved(t *testing.T, mark ChapterMark) *ChapterMark {
	t.Helper()
	state, err := ParseSagaMarkdown(FormatSagaMarkdown(&SagaState{Goal: "g", Chapters: []Chapter{{Number: 1, Title: "one", Status: StatusExecuting, Mark: &mark}}}))
	if err != nil {
		t.Fatalf("the saga cannot be read back: %v", err)
	}
	if len(state.Chapters) != 1 || state.Chapters[0].Mark == nil {
		t.Fatalf("the saga is read back as %+v", state)
	}
	return state.Chapters[0].Mark
}

func TestAChapterMayMakeAFileOfAnyName(t *testing.T) {
	t.Parallel()
	for _, name := range namesHere(t) {
		for _, step := range []string{"commit", "commit an edit", "roll back", "roll back what is staged", "roll back an edit"} {
			t.Run(fmt.Sprintf("%s %q", step, name), func(t *testing.T) {
				t.Parallel()
				dir := gitRepo(t)
				if strings.HasSuffix(step, "an edit") {
					writeFile(t, dir, name, "committed\n")
					gitOut(t, dir, "add", "-A")
					gitOut(t, dir, "commit", "--quiet", "-m", "with it")
				}
				writeFile(t, dir, "user.txt", "the person's own\n")
				checkpointer := NewCommandCheckpointer(context.Background(), realRunner{})
				mark, err := checkpointer.MarkChapter(dir)
				if err != nil {
					t.Fatal(err)
				}
				writeFile(t, dir, sagaArtifactName, "the saga\n")
				writeFile(t, dir, name, "by the chapter\n")
				if strings.HasPrefix(step, "commit") {
					if _, err := checkpointer.CommitChapter(dir, 1, "one", &mark); err != nil {
						t.Fatal(err)
					}
					if got := gitOut(t, dir, "show", "HEAD:"+name); got != "by the chapter\n" {
						t.Errorf("the commit has %q", got)
					}
					if status := gitOut(t, dir, "status", "--porcelain"); status != " M user.txt\n" {
						t.Errorf("after the commit there is %q", status)
					}
					return
				}
				if step == "roll back what is staged" {
					gitOut(t, dir, "add", "-A", "--", ".", ":!user.txt")
				}
				if _, err := checkpointer.RollbackChapter(dir, saved(t, mark)); err != nil {
					t.Fatal(err)
				}
				if step == "roll back an edit" {
					if got := readFile(t, dir, name); got != "committed\n" {
						t.Errorf("it is %q", got)
					}
				} else if names := left(t, dir); len(names) != 0 {
					t.Errorf("%q is left", names)
				}
			})
		}
	}
}

func TestARollbackKeepsThePersonsFileOfAnyName(t *testing.T) {
	t.Parallel()
	for _, name := range namesHere(t) {
		t.Run(fmt.Sprintf("%q", name), func(t *testing.T) {
			t.Parallel()
			dir := gitRepo(t)
			writeFile(t, dir, name, "the person's own\n")
			checkpointer := NewCommandCheckpointer(context.Background(), realRunner{})
			mark, err := checkpointer.MarkChapter(dir)
			if err != nil {
				t.Fatal(err)
			}
			writeFile(t, dir, "made.txt", "by the chapter\n")
			if _, err := checkpointer.RollbackChapter(dir, saved(t, mark)); err != nil {
				t.Fatal(err)
			}
			if names := left(t, dir); !slices.Equal(names, []string{name}) {
				t.Errorf("%q is left", names)
			}
		})
	}
}

// A name that is a pattern stands for no other file.
func TestAChapterCommitTakesNoFileThatItsNamesMatch(t *testing.T) {
	t.Parallel()
	dir := gitRepo(t)
	writeFile(t, dir, "I.tsx", "the person's own\n")
	writeFile(t, dir, "notes.md", "the person's own\n")
	checkpointer := NewCommandCheckpointer(context.Background(), realRunner{})
	mark, err := checkpointer.MarkChapter(dir)
	if err != nil {
		t.Fatal(err)
	}
	writeFile(t, dir, sagaArtifactName, "the saga\n")
	writeFile(t, dir, "[ID].tsx", "by the chapter\n")
	writeFile(t, dir, "*.md", "by the chapter\n")
	if _, err := checkpointer.CommitChapter(dir, 1, "one", &mark); err != nil {
		t.Fatal(err)
	}
	if status := gitOut(t, dir, "status", "--porcelain"); status != "?? I.tsx\n?? notes.md\n" {
		t.Errorf("of the person's files there is %q", status)
	}
}

// What a chapter moves or removes with git is in the index already, and git add does not
// know the old name any more.
func TestAChapterMayMoveAndRemoveWithGit(t *testing.T) {
	t.Parallel()
	for command, want := range map[string]string{
		"git mv tracked.txt moved.txt":                "D\ttracked.txt\nA\tmoved.txt\n",
		"mv tracked.txt moved.txt; git add moved.txt": "D\ttracked.txt\nA\tmoved.txt\n",
		"mv tracked.txt moved.txt":                    "D\ttracked.txt\nA\tmoved.txt\n",
		"git rm --quiet tracked.txt":                  "D\ttracked.txt\n",
		"git rm --quiet --cached tracked.txt":         "", // it is there, so it is taken again
	} {
		dir := gitRepo(t)
		writeFile(t, dir, "user.txt", "the person's own\n")
		checkpointer := NewCommandCheckpointer(context.Background(), realRunner{})
		mark, err := checkpointer.MarkChapter(dir)
		if err != nil {
			t.Fatal(err)
		}
		writeFile(t, dir, sagaArtifactName, "the saga\n")
		if result, err := (realRunner{}).Run(context.Background(), command, dir); err != nil || result.Failure != "" {
			t.Fatalf("%s: %v %s", command, err, result.Failure)
		}
		if _, err := checkpointer.CommitChapter(dir, 1, "one", &mark); err != nil {
			t.Errorf("%s: %v", command, err)
			continue
		}
		got := strings.Replace(gitOut(t, dir, "show", "--format=", "--name-status", "--no-renames", "HEAD"), "A\t"+sagaArtifactName+"\n", "", 1)
		lines, wanted := strings.SplitAfter(got, "\n"), strings.SplitAfter(want, "\n")
		slices.Sort(lines)
		slices.Sort(wanted)
		if !slices.Equal(lines, wanted) {
			t.Errorf("%s: the commit has %q, want %q", command, got, want)
		}
		if got := readFile(t, dir, "user.txt"); got != "the person's own\n" {
			t.Errorf("%s: user.txt is %q", command, got)
		}
	}
}

type countingRunner struct {
	realRunner
	commands int
}

func (r *countingRunner) Run(ctx context.Context, command, dir string) (CommandResult, error) {
	r.commands++
	return r.realRunner.Run(ctx, command, dir)
}

// More names than fit on a command line, and more than fit on one of the lines that a
// scanner takes.
func TestASagaWorksWithVeryManyFiles(t *testing.T) {
	t.Parallel()
	const files = 2000
	many := func(dir, who string) {
		for i := range files {
			writeFile(t, dir, fmt.Sprintf("%s-%04d-%s", who, i, strings.Repeat("n", 200)), "")
		}
	}
	for _, step := range []string{"commit", "roll back", "roll back what is staged"} {
		dir := gitRepo(t)
		many(dir, "own")
		runner := &countingRunner{}
		checkpointer := NewCommandCheckpointer(context.Background(), runner)
		mark, err := checkpointer.MarkChapter(dir)
		if err != nil {
			t.Fatal(err)
		}
		many(dir, "chapter")
		writeFile(t, dir, sagaArtifactName, "the saga\n")
		switch step {
		case "commit":
			_, err = checkpointer.CommitChapter(dir, 1, "one", &mark)
		case "roll back what is staged":
			gitOut(t, dir, "add", "chapter-*")
			fallthrough
		default:
			_, err = checkpointer.RollbackChapter(dir, saved(t, mark))
		}
		if err != nil {
			t.Errorf("%s: %.200v", step, err)
			continue
		}
		if runner.commands > 30 {
			t.Errorf("%s: %d commands", step, runner.commands)
		}
		own, made := 0, 0
		for _, name := range left(t, dir) {
			if strings.HasPrefix(name, "own") {
				own++
			} else {
				made++
			}
		}
		committed := strings.Count(gitOut(t, dir, "ls-tree", "--name-only", "HEAD"), "chapter-")
		want := map[bool]int{true: files}[step == "commit"]
		if own != files || made != want || committed != want {
			t.Errorf("%s: %d of the person's, %d of the chapter's, %d committed; want %d, %d and %d", step, own, made, committed, files, want, want)
		}
	}
}

// A saga that 1.3.7 began goes on: its marks have names as git writes them for a person,
// without the spaces around them, and no more than a megabyte of them.
func TestAMarkOfAnEarlierVersionProtectsWhatItNames(t *testing.T) {
	t.Parallel()
	dir := gitRepo(t)
	own := []string{"clé.txt", `"quoted".txt`, " space first.txt", "tab\t.txt", "plain.txt"}
	for _, name := range own {
		writeFile(t, dir, name, "the person's own\n")
	}
	mark := &ChapterMark{Head: "abc1234"}
	for line := range strings.Lines(gitOut(t, dir, "ls-files", "--others", "--exclude-standard")) {
		mark.Untracked = append(mark.Untracked, strings.TrimSpace(line))
	}
	writeFile(t, dir, "made.txt", "by the chapter\n")
	checkpointer := NewCommandCheckpointer(context.Background(), realRunner{})
	if _, err := checkpointer.RollbackChapter(dir, mark); err != nil {
		t.Fatal(err)
	}
	slices.Sort(own)
	if names := left(t, dir); !slices.Equal(names, own) {
		t.Errorf("%q is left, want %q", names, own)
	}

	// Where the list was cut, nobody knows whose the others are.
	writeFile(t, dir, "made.txt", "by the chapter\n")
	for size := 0; size < 1<<20; size += 201 {
		mark.Untracked = append(mark.Untracked, strings.Repeat("n", 200))
	}
	mark.Untracked = slices.DeleteFunc(mark.Untracked, func(name string) bool { return name == "plain.txt" })
	if _, err := checkpointer.RollbackChapter(dir, mark); err != nil {
		t.Fatal(err)
	}
	if names := left(t, dir); !slices.Contains(names, "plain.txt") || !slices.Contains(names, "made.txt") {
		t.Errorf("%q is left", names)
	}
}
