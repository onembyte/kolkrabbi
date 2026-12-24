package saga

import (
	"context"
	"fmt"
	"strings"
	"testing"
)

const makesRepository = "git init -q in 2>/dev/null; " + inner + "commit -q --allow-empty -m one"

// A folder of the person's in the project that is a repository, or that a chapter makes one.
var personsFolder = map[string]struct{ person, chapter string }{
	"staged with the rest":            {makesRepository, "git add -A 2>/dev/null"},
	"staged by name":                  {makesRepository, "git add -f in 2>/dev/null"},
	"ignored, and staged":             {"echo in/ > .git/info/exclude; " + makesRepository, "git add -f in 2>/dev/null"},
	"ignored, and the rule goes":      {"echo in/ > .git/info/exclude; " + makesRepository, "rm -f .git/info/exclude; git add -A 2>/dev/null"},
	"ignored, and only the rule goes": {"echo in/ > .git/info/exclude; " + makesRepository, "rm -f .git/info/exclude"},
	"no repository any more":          {makesRepository, "rm -rf in/.git"},
	"no repository, and staged":       {makesRepository, "rm -rf in/.git; git add -A"},
	"made one":                        {"true", makesRepository},
	"made one, and staged":            {"true", makesRepository + "; git add -A 2>/dev/null"},
	"ignored, and made one":           {"echo in/ > .git/info/exclude", makesRepository + "; git add -f in 2>/dev/null"},
	"without a commit":                {"git init -q in", "git add in 2>/dev/null || true"},
}

// What is in such a folder is not in git here, so nothing brings it back.
func TestAFolderOfThePersonsStaysThoughItIsARepository(t *testing.T) {
	t.Parallel()
	for name, c := range personsFolder {
		for _, own := range []string{"true", "echo own > user.txt"} {
			for _, ends := range []string{"committed", "taken back", "stopped", "goes on", "goes on and fails", "goes on, unstages it and fails"} {
				t.Run(name+", "+own+", "+ends, func(t *testing.T) {
					t.Parallel()
					dir := gitRepo(t)
					runs(t, dir, "mkdir -p in/deep; echo mine | tee in/a.txt > in/deep/b.txt; "+c.person+"; "+own)
					first, commit := "echo by > first.txt; "+c.chapter, "first.txt"
					switch ends {
					case "stopped":
						twice(t, dir, "stopped", func() { runs(t, dir, first) }, func() {})
						commit = "second.txt"
					case "goes on", "goes on and fails", "goes on, unstages it and fails":
						gate, second := "false", "echo by > second.txt"
						if ends == "goes on" {
							gate = "true"
						} else if strings.Contains(ends, "unstages") {
							second += "; git reset -q"
						}
						if _, err := pausedOnce(t, dir, first, "true", second, gate, nil); (err == nil) != (gate == "true") {
							t.Fatal(err)
						}
						commit = "first.txt second.txt"
					default:
						checkpointer := NewCommandCheckpointer(context.Background(), realRunner{})
						mark, err := checkpointer.MarkChapter(dir)
						if err != nil {
							t.Fatal(err)
						}
						writeFile(t, dir, sagaArtifactName, "the saga\n")
						runs(t, dir, first)
						if ends == "committed" {
							_, err = checkpointer.CommitChapter(dir, 1, "one", &mark)
						} else {
							_, err = checkpointer.RollbackChapter(dir, &mark)
						}
						if err != nil {
							t.Fatal(err)
						}
					}
					if got := readFile(t, dir, "in/a.txt") + readFile(t, dir, "in/deep/b.txt"); got != "mine\nmine\n" {
						t.Errorf("there is %q", got)
					}
					if got := gitOut(t, dir, "ls-files", "in"); got != "" {
						t.Errorf("staged is %q", got)
					}
					if ends == "taken back" || strings.HasSuffix(ends, "fails") {
						if got := readFile(t, dir, "first.txt") + gitOut(t, dir, "log", "--format=%s"); got != "<missing>first\n" {
							t.Errorf("there is %q", got)
						}
					} else if got := committed(t, dir); got != commit {
						t.Errorf("the commit has %s, not %s", got, commit)
					}
				})
			}
		}
	}
}

// Such a folder is named when the chapter has made it a repository.
func TestAFolderWithFilesOfThePersonsIsNamed(t *testing.T) {
	t.Parallel()
	for chapter, named := range map[string]string{"true": "", makesRepository: "in/", makesRepository + "; git add -A 2>/dev/null": "in/", "git add -A 2>/dev/null": ""} {
		dir, person := gitRepo(t), "mkdir in; echo mine > in/a.txt"
		if strings.HasPrefix(chapter, "git add") {
			person += "; " + makesRepository // their own, so there is nothing to say
		}
		runs(t, dir, person)
		var said strings.Builder
		checkpointer := commandCheckpointer{ctx: context.Background(), runner: realRunner{}, say: func(format string, args ...any) { fmt.Fprintf(&said, format, args...) }}
		mark, err := checkpointer.MarkChapter(dir)
		if err != nil {
			t.Fatal(err)
		}
		runs(t, dir, chapter)
		if left, err := checkpointer.RollbackChapter(dir, &mark); err != nil || strings.Join(left, " ") != named {
			t.Errorf("%s: %q, %v", chapter, left, err)
		}
		writeFile(t, dir, sagaArtifactName, "the saga\n")
		runs(t, dir, "echo by > made.txt; "+chapter)
		if _, err := checkpointer.CommitChapter(dir, 1, "one", &mark); err != nil {
			t.Fatal(err)
		}
		want := ""
		if named != "" {
			want = "Not in the commit, because there are files of yours in it: in/"
		}
		if said.String() != want {
			t.Errorf("%s: it says %q", chapter, said.String())
		}

		dir = gitRepo(t)
		runs(t, dir, person)
		_, again := twice(t, dir, "stopped", func() { runs(t, dir, "echo by > first.txt; "+chapter) }, func() {})
		if want := "; left as it is, because you may have changed it since: in/"; strings.Contains(again, want) != (named != "") {
			t.Errorf("%s: it says %q", chapter, again)
		}
	}
}

// A file that a chapter has put in the place of such a folder is the chapter's.
func TestAFileInThePlaceOfAFolderIsTheChapters(t *testing.T) {
	t.Parallel()
	for _, staged := range []string{"true", "git add -A"} {
		dir := gitRepo(t)
		runs(t, dir, "mkdir in; echo mine > in/a.txt")
		checkpointer := NewCommandCheckpointer(context.Background(), realRunner{})
		mark, err := checkpointer.MarkChapter(dir)
		if err != nil {
			t.Fatal(err)
		}
		chapter := "rm -r in; echo by > in; " + staged
		runs(t, dir, chapter)
		if left, err := checkpointer.RollbackChapter(dir, &mark); err != nil || len(left) > 0 || readFile(t, dir, "in") != "<missing>" {
			t.Errorf("%s: %q, %v, and in is %q", staged, left, err, readFile(t, dir, "in"))
		}
		writeFile(t, dir, sagaArtifactName, "the saga\n")
		runs(t, dir, "mkdir in; "+chapter)
		if _, err := checkpointer.CommitChapter(dir, 1, "one", &mark); err != nil {
			t.Fatal(err)
		}
		if got := committed(t, dir); got != "in" {
			t.Errorf("%s: the commit has %s", staged, got)
		}
	}
}

// The person is taking a key out of git, and has not committed that yet.
func TestAKeyThatThePersonTakesOutOfGitStaysOut(t *testing.T) {
	t.Parallel()
	for _, goes := range []string{"rm .gitignore; git add -A", "git add -f .env"} {
		dir := gitRepo(t)
		runs(t, dir, "echo SECRET > .env; git add .env; git commit -qm two; git rm -q --cached .env; echo .env > .gitignore; echo SECOND > .env")
		checkpointer := NewCommandCheckpointer(context.Background(), realRunner{})
		mark, err := checkpointer.MarkChapter(dir)
		if err != nil {
			t.Fatal(err)
		}
		writeFile(t, dir, sagaArtifactName, "the saga\n")
		runs(t, dir, "echo by > made.txt; "+goes)
		if _, err := checkpointer.CommitChapter(dir, 1, "one", &mark); err != nil {
			t.Fatal(err)
		}
		if got := readFile(t, dir, ".env") + gitOut(t, dir, "ls-files", ".env") + committed(t, dir); got != "SECOND\nmade.txt" {
			t.Errorf("%s: there is %q", goes, got)
		}
	}
}
