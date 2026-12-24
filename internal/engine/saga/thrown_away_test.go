package saga

import (
	"context"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// filesIn has the mode and the text of each file, but for the chapter's own.
func filesIn(t *testing.T, dir string) map[string]string {
	t.Helper()
	files := map[string]string{}
	err := filepath.WalkDir(dir, func(at string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() {
			if entry.Name() == ".git" {
				return fs.SkipDir
			}
			return nil
		}
		name, _ := filepath.Rel(dir, at)
		info, err := entry.Info()
		if err != nil {
			return err
		}
		var text []byte
		if to, err := os.Readlink(at); err == nil {
			text = []byte("-> " + to)
		} else if text, err = os.ReadFile(at); err != nil {
			return err
		}
		if name != "made.txt" && name != sagaArtifactName {
			files[name] = fmt.Sprintf("%o %s", info.Mode().Perm()&0o100, text)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return files
}

var bringsBack = regexp.MustCompile(`The chapter has taken out changes of yours that were in no commit: (.*)\. git keeps a copy for some weeks\. To have them again(?:, for each file)?: (git restore --source=[0-9a-f]{12} -- )(.*)\n`)

// bring does what kolk says that brings the files back, and returns their names.
func bring(t *testing.T, dir, said string) string {
	t.Helper()
	found := bringsBack.FindStringSubmatch(said)
	if found == nil {
		return ""
	}
	names := strings.Split(found[1], ", ")
	for _, name := range names {
		if len(names) == 1 {
			name = found[3]
		} else if found[3] != "<file>" {
			t.Errorf("for more files it says %q", found[3])
		}
		runs(t, dir, found[2]+name)
	}
	return strings.Join(names, " ")
}

// What a chapter threw away of the person's edits is named when it passes, with what brings
// it back. None of it is in the chapter's commit, also not what was staged of a file that had
// more in it.
func TestEditsThatAChapterThrewAwayComeBack(t *testing.T) {
	t.Parallel()
	gone := map[string]string{ // with git checkout, and with the others
		"an edit":                   "user.txt, user.txt",
		"a staged edit":             ", user.txt",
		"an edit staged in part":    "user.txt, user.txt",
		"a staged new file":         ", own.txt",
		"a new file staged in part": "own.txt, own.txt",
		"a deleted file":            "user.txt, user.txt",
		"a staged deletion":         ", user.txt",
		"a file to be added later":  "own.txt, own.txt",
		"an ignored one, for later": "own.log, own.log",
		"a staged edit, taken back": "user.txt, ",
		"a folder for a file":       "user.txt, user.txt",
		"only ignored ones in it":   "user.txt, user.txt",
		"a folder for a staged one": "own.txt, ",
		"an executable":             "user.txt, user.txt",
		"a moved file":              ", own.txt user.txt",
		"some of each":              "user.txt, own.txt user.txt",
	}
	chapters := map[string]string{
		"nothing":     "true",
		"checkout":    "git checkout -q .",
		"reset":       "git reset -q --hard",
		"reset, back": "git reset -q --hard HEAD~1",
		"and staged":  "git checkout -q .; git add -A 2>/dev/null",
		"committed":   "git checkout -q .; echo by > made.txt; git add -A 2>/dev/null; git commit -qm its",
	}
	eachOfTheirs(t, chapters, func(t *testing.T, dir, chapter string, _ GitCheckpointer) {
		_, state, _ := strings.Cut(strings.ReplaceAll(t.Name(), "_", " "), "/")
		for name := range chapters {
			state = strings.TrimSuffix(state, ", "+name)
		}
		want, others, _ := strings.Cut(gone[state], ", ")
		if chapter == "true" {
			want = ""
		} else if !strings.Contains(chapter, "checkout") {
			want = others
		}
		runs(t, dir, secondCommit)
		var said strings.Builder
		checkpointer := saysIt(&said)
		all := tree(t, dir, "made.txt")
		before, at := filesIn(t, dir), strings.TrimSpace(gitOut(t, dir, "rev-parse", "HEAD"))
		mark, err := checkpointer.MarkChapter(dir)
		if err != nil {
			t.Fatal(err)
		}
		writeFile(t, dir, sagaArtifactName, "the saga\n")
		runs(t, dir, chapter+"; echo by > made.txt")
		if _, err := checkpointer.CommitChapter(dir, 1, "one", &mark); err != nil {
			t.Fatal(err)
		}
		back := strings.Contains(chapter, "HEAD~1")
		files := "A\tSAGA.md\nA\tmade.txt\n"
		if back {
			files = "A\tSAGA.md\nD\tlast.txt\nA\tmade.txt\n"
		}
		if got := gitOut(t, dir, "diff", "--name-status", at, "HEAD"); got != files {
			t.Errorf("the commits have %q", got)
		}
		got := bring(t, dir, said.String())
		if got != want {
			t.Errorf("it brings back %q, not %q, and says %q", got, want, said.String())
		}
		after := filesIn(t, dir)
		count := len(before)
		for name := range before { // git removes a folder that is in the way, with what it does not know
			if strings.Contains(name, "/") && want != "" {
				delete(before, name)
			}
		}
		if back {
			delete(before, "last.txt")
		}
		if !maps.Equal(after, before) {
			t.Errorf("the person had %q, and has %q", before, after)
		}
		if got := tree(t, dir, "made.txt"); got != all && len(after) == count && !strings.Contains(chapter, "reset") {
			t.Errorf("the person had\n%s\nand has\n%s", all, got)
		}
	})
}

// The person's edit is not in the file either when the chapter went back to a commit with
// another text of it. What the chapter wrote itself is not of that kind.
func TestWhatAChapterWroteItselfIsNotThrownAway(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct{ before, chapter, names, commit string }{
		"an older text":             {"echo two > user.txt; git commit -qam two; echo own > user.txt", "git reset -q --hard HEAD~1; echo by > made.txt", "user.txt", "made.txt user.txt"},
		"changed by both":           {"echo own > user.txt", "echo by >> user.txt", "", "user.txt"},
		"an edit of its own":        {"echo own > user.txt", "echo by > tracked.txt", "", "tracked.txt"},
		"told git of":               {"echo own > own.txt; git add -N own.txt", "echo by >> own.txt", "", "own.txt"},
		"empty, and theirs deleted": {"git rm -q user.txt", ": > user.txt; git add user.txt", "", "user.txt"},
		"with no commit left":       {"echo own > user.txt", "git update-ref -d HEAD; echo by >> user.txt", "", "user.txt"},
		"taken back by itself":      {"echo own > user.txt", "echo by > tracked.txt; git checkout -q tracked.txt; echo by > made.txt", "", "made.txt"},
		"a name to be quoted":       {"echo own > \"it's.txt\"; git add .", "git reset -q --hard; echo by > made.txt", "it's.txt", "made.txt"},
		"a name with a line":        {"echo own > \"$(printf 'a\\tb.txt')\"; git add .", "git reset -q --hard; echo by > made.txt", `"a\tb.txt"`, "made.txt"},
		"many":                      {"for i in 1 2 3 4 5 6 7 8; do echo own > $i.txt; done; git add .", "git reset -q --hard; echo by > made.txt", "1.txt, 2.txt, 3.txt, 4.txt, 5.txt and 3 more", "made.txt"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			dir := gitRepo(t)
			runs(t, dir, c.before)
			var said strings.Builder
			checkpointer := saysIt(&said)
			mark, err := checkpointer.MarkChapter(dir)
			if err != nil {
				t.Fatal(err)
			}
			writeFile(t, dir, sagaArtifactName, "the saga\n")
			runs(t, dir, c.chapter)
			if _, err := checkpointer.CommitChapter(dir, 1, "one", &mark); err != nil {
				t.Fatal(err)
			}
			if got := committed(t, dir); got != c.commit {
				t.Errorf("the commit has %q", got)
			}
			found := bringsBack.FindStringSubmatch(said.String())
			if found == nil {
				found = []string{"", "", "", ""}
			}
			if found[1] != c.names {
				t.Errorf("it names %q, and says %q", found[1], said.String())
			}
			if one := map[string]string{"user.txt": "'user.txt'", "it's.txt": `'it'\''s.txt'`, "": ""}; found[3] != "<file>" && found[3] != one[c.names] || one[c.names] != "" && found[3] == "<file>" {
				t.Errorf("for %q it says %q", c.names, found[3])
			}
		})
	}
}

// The saga's own file is in each chapter's commit, also when the chapter deleted it. A
// repair can do that as well.
func TestAChapterThatDeletesTheSagasFileIsCommitted(t *testing.T) {
	t.Parallel()
	for _, before := range []string{"true", "echo own > user.txt", "echo old > SAGA.md; git add SAGA.md; git commit -qm saga; echo own > user.txt", "echo old > SAGA.md; git add SAGA.md; git commit -qm saga"} {
		for _, chapter := range []string{"git clean -fdq; rm -f SAGA.md; echo by > made.txt", "echo by > made.txt"} {
			t.Run(before+", "+chapter, func(t *testing.T) {
				t.Parallel()
				dir := gitRepo(t)
				runs(t, dir, before)
				state := &SagaState{Goal: "g", Status: SagaStatusInProgress, MaxStrikes: 5, Chapters: []Chapter{{Number: 1, Title: "one", Status: StatusPending}}}
				repairs := 0
				runner := &SagaRunner{
					Runner: realRunner{}, Write: os.WriteFile, Detector: fixedDetector{{Name: "gate", Command: "test -e fixed.txt"}},
					Worker: &worksAgain{do: []func() error{func() error { runs(t, dir, chapter); return nil }}},
					Repairer: repairs1(func() {
						repairs++
						runs(t, dir, "rm -f SAGA.md; echo by > fixed.txt")
					}),
				}
				if err := runner.RunChapter(context.Background(), dir, state, 0); err != nil || repairs != 1 {
					t.Fatalf("it ends with %v, after %d repairs", err, repairs)
				}
				got := strings.Fields(gitOut(t, dir, "show", "--format=", "--name-only", "HEAD"))
				if !slices.Equal(got, []string{"SAGA.md", "fixed.txt", "made.txt"}) {
					t.Errorf("the commit has %q", got)
				}
				saved, err := ParseSagaMarkdown(gitOut(t, dir, "show", "HEAD:SAGA.md"))
				if err != nil || saved.Chapters[0].Status != StatusExecuting {
					t.Errorf("a restart would find %+v, %v", saved, err)
				}
			})
		}
	}
}

type repairs1 func()

func (r repairs1) Repair(context.Context, Chapter, string) error { r(); return nil }
