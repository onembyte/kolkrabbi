package saga

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

// A link can take the place of a folder that is in git. The names of the files in it lead to
// other files then, which are not the chapter's and may not be in the project at all.
func TestALinkInThePlaceOfAFolder(t *testing.T) {
	t.Parallel()
	const linked = "rm -r out; ln -s \"$1\" out"
	for name, c := range map[string]struct{ before, chapter, committed string }{
		"the person's":                        {linked, "echo by > tracked.txt", "tracked.txt"},
		"the person's, staged":                {linked + "; git add -A", "echo by > tracked.txt", "tracked.txt"},
		"the person's, and all is staged":     {linked, "echo by > tracked.txt; git add -A", "tracked.txt"},
		"the chapter's":                       {"echo own > user.txt", linked, "out out/a.txt out/b.txt"},
		"the chapter's, staged":               {"echo own > user.txt", linked + "; git add -A", "out out/a.txt out/b.txt"},
		"the chapter's, and nothing was ours": {"true", linked, "out out/a.txt out/b.txt"},
		"the chapter's, over an edit":         {"echo own > out/a.txt", linked, "out out/a.txt out/b.txt"},
		"the chapter's, further up":           {"echo own > user.txt", "rm -r up; ln -s \"$1\" up", "up up/in/c.txt"},
	} {
		for _, end := range []string{"commit", "rollback"} {
			t.Run(name+", "+end, func(t *testing.T) {
				t.Parallel()
				dir, elsewhere := gitRepo(t), t.TempDir()
				run := func(command string) { runs(t, dir, "set -- '"+elsewhere+"'; "+command) }
				run("mkdir -p out up/in; echo 1 > out/a.txt; echo 1 > out/b.txt; echo 1 > up/in/c.txt; git add .; git commit -qm more; mkdir \"$1/in\"; for f in a.txt b.txt in/c.txt; do echo theirs > \"$1/$f\"; done; " + c.before)
				state := func() string {
					link, _ := os.Readlink(filepath.Join(dir, "out"))
					return link + "\n" + gitOut(t, dir, "status", "--porcelain") + readFile(t, dir, "out/a.txt") + readFile(t, dir, "up/in/c.txt") + readFile(t, dir, "user.txt")
				}
				was := state()
				checkpointer := NewCommandCheckpointer(context.Background(), realRunner{})
				taken, err := checkpointer.MarkChapter(dir)
				if err != nil {
					t.Fatal(err)
				}
				mark := saved(t, taken)
				run(c.chapter)
				if end == "commit" {
					writeFile(t, dir, sagaArtifactName, "the saga\n")
					if _, err := checkpointer.CommitChapter(dir, 1, "one", mark); err != nil {
						t.Fatal(err)
					}
					if got := committed(t, dir); got != c.committed {
						t.Errorf("the commit has %s, not %s", got, c.committed)
					}
				} else {
					if left, err := checkpointer.RollbackChapter(dir, mark); err != nil || len(left) > 0 {
						t.Errorf("%q stay, %v", left, err)
					}
					if got := state(); got != was {
						t.Errorf("it was\n%s\nand is\n%s", was, got)
					}
				}
				for _, name := range []string{"a.txt", "b.txt", "in/c.txt"} {
					if got := readFile(t, elsewhere, name); got != "theirs\n" {
						t.Errorf("the other %s is %q", name, got)
					}
				}
			})
		}
	}
}
