package saga

import (
	"context"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// moreOfTheirs are files that the person has, and that git does not have yet, besides those of
// theirs.
var moreOfTheirs = map[string]string{
	"in folders":            "mkdir -p own/a; echo own > own/a/own.txt; echo two > own/two.txt",
	"a link":                "ln -s nowhere own.txt",
	"a program":             "echo own > own.txt; chmod +x own.txt",
	"an empty one":          ": > own.txt",
	"other line endings":    "printf '* text=auto ident\\n' > .gitattributes; git add .gitattributes; git commit -qm rules; printf 'own\\r\\n$Id$\\r\\n' > own.txt",
	"line endings by git":   "git config core.autocrlf true; printf 'own\\n' > own.txt",
	"odd names":             "for n in 'clé.txt' 'it'\\''s own.txt' '-f' '[a-z].txt' ':x.txt' \"$(printf 'a\\nb.txt')\" ' own.txt '; do echo own > \"./$n\"; done",
	"beside a sparse tree":  "mkdir in out; echo in > in/in.txt; echo out > out/out.txt; git add in out; git commit -qm two; git sparse-checkout set in; mkdir -p out; echo own > out/own.txt; echo own > own.txt",
	"in a read-only folder": "mkdir own; echo own > own/own.txt; chmod 500 own",
	"with an edit":          "echo own > own.txt; echo own > user.txt; git add user.txt; echo two > user.txt",
}

// harm is what a chapter does to them.
var harm = map[string]string{
	"nothing":           "true",
	"git clean":         "chmod -R u+w . 2>/dev/null; git clean -fdq",
	"git stash":         "chmod -R u+w . 2>/dev/null; git stash -q -u 2>/dev/null; true",
	"committed, undone": "chmod -R u+w . 2>/dev/null; git add -A 2>/dev/null; git commit -qm its; git reset -q --hard HEAD~1",
	"written over":      "chmod -R u+w . 2>/dev/null; find . -path ./.git -prune -o -name '*own*' ! -type d -exec sh -c 'rm -f \"$1\"; echo by > \"$1\"; chmod +x \"$1\"' - {} ';'",
	"added to":          "chmod -R u+w . 2>/dev/null; for f in own.txt own/own.txt own/a/own.txt; do test ! -f $f || echo by >> $f; done",
	"gone, and closed":  "chmod -R u+w . 2>/dev/null; if test -d own; then rm -rf own/*; chmod 500 own; fi",
	"moved":             "chmod -R u+w . 2>/dev/null; mkdir by; for f in own*; do test ! -e $f || mv $f by/; done",
	"a folder there":    "chmod -R u+w . 2>/dev/null; rm -rf own own.txt; mkdir own.txt; echo by > own.txt/by.txt; echo by > own",
	"a link there":      "chmod -R u+w . 2>/dev/null; rm -rf own own.txt; mkdir by; echo by > by/own.txt; ln -s by own; ln -s by/own.txt own.txt",
}

func eachHarm(t *testing.T, run func(t *testing.T, dir, state, harm string)) {
	all := maps.Clone(theirs)
	maps.Copy(all, moreOfTheirs)
	for state, before := range all {
		for name, chapter := range harm {
			if state == "a repository" && !strings.Contains("nothing, git clean, git stash, committed, undone", name) {
				continue // it has a history of its own, and no mark has that
			}
			t.Run(state+", "+name, func(t *testing.T) {
				t.Parallel()
				dir := gitRepo(t)
				t.Cleanup(func() { runs(t, dir, "chmod -R u+w .") })
				runs(t, dir, before)
				run(t, dir, state, chapter)
			})
		}
	}
}

// A chapter that is taken back leaves the person's files as they were, also those that git
// does not have.
func TestARollbackPutsBackWhatGitDoesNotHave(t *testing.T) {
	t.Parallel()
	eachHarm(t, func(t *testing.T, dir, state, chapter string) {
		checkpointer := saysIt(new(strings.Builder))
		mark, err := checkpointer.MarkChapter(dir)
		if err != nil {
			t.Fatal(err)
		}
		before, all := filesIn(t, dir), gitOut(t, dir, "status", "--porcelain", "-uall")+gitOut(t, dir, "ls-files", "--stage")
		writeFile(t, dir, sagaArtifactName, "the saga\n")
		runs(t, dir, chapter+"; echo by > made.txt")
		left, err := checkpointer.RollbackChapter(dir, saved(t, mark))
		if err != nil || len(left) > 0 {
			t.Fatalf("it leaves %q, %v", left, err)
		}
		after := filesIn(t, dir)
		delete(before, "user.txt/own.log") // no mark has what git ignores
		delete(after, "user.txt/own.log")
		delete(after, "by/own.log") // nor is that the chapter's for sure
		if !maps.Equal(after, before) {
			t.Errorf("the person had %q, and has %q", before, after)
		}
		if got := strings.Replace(gitOut(t, dir, "status", "--porcelain", "-uall"), "?? SAGA.md\n", "", 1) + gitOut(t, dir, "ls-files", "--stage"); got != all {
			t.Errorf("git had\n%s\nand has\n%s", all, got)
		}
		if extra, _ := filepath.Glob(filepath.Join(dir, ".git", "kolk*")); len(extra) != 0 {
			t.Errorf("%q is left in the repository", extra)
		}
	})
}

var (
	wayBack = regexp.MustCompile(`(?m)^(.*?): (.*?)\. git keeps .* for some weeks\. To have (.*?)(?:, for each file)?: (git restore --source=[0-9a-f]{12} -- )(.*)$`)
	deleted = "The chapter has deleted files of yours that are not in git"
	written = "The chapter has changed files of yours that are not in git, so they are not in its commit"
)

// When it passes, those that it deleted or changed are named, each with what brings it back.
func TestWhatAChapterDidToFilesThatGitDoesNotHaveIsSaid(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct{ before, chapter, says, commit string }{
		"nothing":             {"echo own > own.txt", "true", "", "made.txt"},
		"deleted":             {"echo own > own.txt", "git clean -fdq", deleted + "|own.txt|them again|'own.txt'", "made.txt"},
		"changed":             {"echo own > own.txt", "echo by >> own.txt", written + "|own.txt|them as they were|'own.txt'", "made.txt"},
		"made a program":      {"echo own > own.txt", "chmod +x own.txt", written + "|own.txt|them as they were|'own.txt'", "made.txt"},
		"a folder there":      {"echo own > own.txt", "rm own.txt; mkdir own.txt; echo by > own.txt/by.txt", deleted + "|own.txt|them again|'own.txt'", "made.txt own.txt/by.txt"},
		"touched":             {"echo own > own.txt", "touch -t 202001010000 own.txt", "", "made.txt"},
		"both":                {"echo own > own.txt; echo two > two.txt", "rm own.txt; echo by > two.txt", deleted + "|own.txt|them again|'own.txt'\n" + written + "|two.txt|them as they were|'two.txt'", "made.txt"},
		"many":                {"for i in 1 2 3 4 5 6 7; do echo $i > own$i.txt; done", "rm own*", deleted + "|own1.txt, own2.txt, own3.txt, own4.txt, own5.txt and 2 more|them again|<file>", "made.txt"},
		"with an edit":        {"echo own > own.txt; echo own > user.txt", "git reset -q --hard; rm own.txt", deleted + "|own.txt|them again|'own.txt'\nThe chapter has taken out changes of yours that were in no commit|user.txt|them again|'user.txt'", "made.txt"},
		"in a new repository": {"mkdir own; git init -q own; echo own > own/own.txt", "touch own/own.txt", "", "made.txt"},
		"kept by no disk":     {"git config core.fileMode false; echo own > own.txt", "chmod +x own.txt", "", "made.txt"},
		"in its repository":   {theirs["a repository"], "git -C own -c user.name=n -c user.email=n@e commit -q --allow-empty -m by", "", "made.txt"},
		"the saga's own":      {"echo own > SAGA.md", "echo by > SAGA.md", "", "made.txt"},
		"committed, changed":  {"echo own > own.txt", "echo by > own.txt; echo by > made.txt; git add -A; git commit -qm its", written + "|own.txt|them as they were|'own.txt'", "made.txt"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			dir := gitRepo(t)
			runs(t, dir, c.before)
			var said strings.Builder
			checkpointer := saysIt(&said)
			before := filesIn(t, dir)
			mark, err := checkpointer.MarkChapter(dir)
			if err != nil {
				t.Fatal(err)
			}
			runs(t, dir, c.chapter+"; echo by > made.txt")
			writeFile(t, dir, sagaArtifactName, "the saga\n")
			if _, err := checkpointer.CommitChapter(dir, 1, "one", saved(t, mark)); err != nil {
				t.Fatal(err)
			}
			if got := committed(t, dir); got != c.commit {
				t.Errorf("the commit has %q", got)
			}
			var says []string
			for _, found := range wayBack.FindAllStringSubmatch(said.String(), -1) {
				if strings.Contains(found[1], "made commits") {
					continue
				}
				says = append(says, strings.Join([]string{found[1], found[2], found[3], found[5]}, "|"))
				if found[5] != "<file>" && name != "a folder there" {
					runs(t, dir, found[4]+found[5])
				}
			}
			if got := strings.Join(says, "\n"); got != c.says {
				t.Errorf("it says\n%s\nnot\n%s\n\n%s", got, c.says, said.String())
			}
			if after := filesIn(t, dir); !strings.Contains(c.says, "<file>") && name != "a folder there" && name != "kept by no disk" && !maps.Equal(after, before) {
				t.Errorf("the person had %q, and has %q", before, after)
			}
		})
	}
}

// A rollback writes over what the chapter had in such a file, which can have been the
// person's, or another program's. So that has a copy as well.
func TestWhatARollbackWritesOverIsKept(t *testing.T) {
	t.Parallel()
	dir := gitRepo(t)
	runs(t, dir, "echo own > own.txt; echo own > gone.txt; echo own > large.txt")
	var said strings.Builder
	checkpointer := saysIt(&said)
	mark, err := checkpointer.MarkChapter(dir)
	if err != nil {
		t.Fatal(err)
	}
	runs(t, dir, "echo own.txt > .git/rules; git config core.excludesFile .git/rules; echo by > own.txt; rm gone.txt; dd if=/dev/zero of=large.txt bs=1048576 count=0 seek=11 2>/dev/null")
	if left, err := checkpointer.RollbackChapter(dir, saved(t, mark)); err != nil || len(left) > 0 {
		t.Fatalf("it leaves %q, %v", left, err)
	}
	if one, two := readFile(t, dir, "own.txt"), readFile(t, dir, "gone.txt"); one != "own\n" || two != "own\n" {
		t.Errorf("the person has %q and %q", one, two)
	}
	if got := len(readFile(t, dir, "large.txt")); got != 11<<20 {
		t.Errorf("a file that kolk could keep no copy of has %d bytes", got)
	}
	found := wayBack.FindStringSubmatch(said.String())
	if found == nil || found[1] != "The chapter had changed files of yours that are not in git, and they are as they were again" || found[2] != "own.txt" || found[3] != "what it had in them" {
		t.Fatalf("it says %q", said.String())
	}
	if !strings.Contains(said.String(), "The chapter has changed files of yours that are not in git, and they stay like that, because kolk can keep no copy of what is in them: large.txt\n") {
		t.Errorf("it says %q", said.String())
	}
	runs(t, dir, found[4]+found[5])
	if got := readFile(t, dir, "own.txt"); got != "by\n" {
		t.Errorf("the chapter had %q", got)
	}
}

// A mark has no copy of what is large, of what kolk cannot read, nor of a repository. When a
// chapter deletes one, that is said.
func TestWhatAMarkHasNoCopyOfIsSaid(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct{ before, chapter, says string }{
		"large":        {"dd if=/dev/zero of=large bs=1048576 count=0 seek=11 2>/dev/null; echo own > own.txt", "rm large", "large"},
		"just not":     {"dd if=/dev/zero of=large bs=1048576 count=0 seek=10 2>/dev/null", "rm large", ""},
		"many of them": {"for i in 01 02 03 04 05 06 07 08 09 10 11; do dd if=/dev/zero of=large$i bs=1048576 count=0 seek=10 2>/dev/null; done", "rm large*", "large11"},
		"closed":       {"echo own > closed; chmod 000 closed", "rm -f closed", "closed"},
		"a repository": {theirs["a repository"], "rm -rf own", "own/"},
		"still there":  {"dd if=/dev/zero of=large bs=1048576 count=0 seek=11 2>/dev/null", "echo by >> large", ""},
	} {
		for _, passes := range []bool{true, false} {
			t.Run(name+map[bool]string{true: ", passes", false: ", fails"}[passes], func(t *testing.T) {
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
				runs(t, dir, c.chapter+"; echo by > made.txt")
				if passes {
					_, err = checkpointer.CommitChapter(dir, 1, "one", saved(t, mark))
				} else {
					_, err = checkpointer.RollbackChapter(dir, saved(t, mark))
				}
				if err != nil {
					t.Fatal(err)
				}
				_, got, _ := strings.Cut(said.String(), "The chapter has deleted files of yours that are not in git, and kolk has no copy of them: ")
				if got, _, _ = strings.Cut(got, "\n"); got != c.says {
					t.Errorf("it says %q", said.String())
				}
			})
		}
	}
}

// Of those a mark knows how large they were and when they were written, so that a person hears
// of a change that nobody can undo.
func TestAChangeWithoutACopyIsSaid(t *testing.T) {
	t.Parallel()
	const large = "dd if=/dev/zero of=large bs=1048576 count=0 seek=11 2>/dev/null; echo own > own.txt"
	const written, lost = "Files of yours that are not in git were written to while the chapter was at work. kolk has no copy of how they were, so they stay like that: ", "The chapter has deleted files of yours that are not in git, and kolk has no copy of them: "
	for name, c := range map[string]struct{ before, chapter, written, lost string }{
		"more in it":       {large, "echo by >> large", "large", ""},
		"less in it":       {large, "echo by > large", "large", ""},
		"as much in it":    {large, "printf by | dd of=large conv=notrunc 2>/dev/null", "large", ""},
		"an older one":     {large + "; mkdir ../old; cp large ../old/large; touch -t 202001010000 ../old/large", "mv ../old/large large", "large", ""},
		"of the same date": {large, "touch -r large ../date; echo by >> large; touch -r ../date large", "large", ""},
		"only read":        {large, "cat large > /dev/null", "", ""},
		"another file":     {large, "echo by >> own.txt", "", ""},
		"of many":          {"for i in 01 02 03 04 05 06 07 08 09 10 11 12; do dd if=/dev/zero of=large$i bs=1048576 count=0 seek=10 2>/dev/null; done", "echo by >> large12", "large12", ""},
		"closed":           {"echo own > closed; chmod 000 closed", "chmod 600 closed; echo by >> closed", "closed", ""},
		"a folder there":   {large, "rm large; mkdir large; echo by > large/by.txt", "", "large"},
		"a file there":     {theirs["a repository"], "rm -rf own; echo by > own", "", "own/"},
		"a repository":     {theirs["a repository"], "echo by > own/by.txt", "", ""},
		"in a repository":  {theirs["a repository"], "cd own; git -c user.name=by -c user.email=by@example.invalid commit -q --allow-empty -m by", "", ""},
		"one and the next": {large + "; cp large more", "echo by >> large; rm more", "large", "more"},
	} {
		for _, passes := range []bool{true, false} {
			t.Run(name+map[bool]string{true: ", passes", false: ", fails"}[passes], func(t *testing.T) {
				t.Parallel()
				dir := filepath.Join(t.TempDir(), "project")
				if err := os.Rename(gitRepo(t), dir); err != nil {
					t.Fatal(err)
				}
				runs(t, dir, c.before)
				writeFile(t, dir, sagaArtifactName, "the saga\n")
				var said strings.Builder
				checkpointer := saysIt(&said)
				mark, err := checkpointer.MarkChapter(dir)
				if err != nil {
					t.Fatal(err)
				}
				runs(t, dir, c.chapter)
				if changed, err := checkpointer.HasChanges(dir, &mark); err != nil || changed != (c.written+c.lost != "" || name == "another file") {
					t.Errorf("it has changed something: %v, %v", changed, err)
				}
				runs(t, dir, "echo by > made.txt")
				if passes {
					_, err = checkpointer.CommitChapter(dir, 1, "one", &mark)
				} else {
					_, err = checkpointer.RollbackChapter(dir, &mark)
				}
				if err != nil {
					t.Fatal(err)
				}
				for what, want := range map[string]string{written: c.written, lost: c.lost} {
					_, got, _ := strings.Cut(said.String(), what)
					if got, _, _ = strings.Cut(got, "\n"); got != want {
						t.Errorf("not %q, it says %q", want, said.String())
					}
				}
			})
		}
	}
}

// failsOnce is a chapter whose gates fail, and what is said of it.
func failsOnce(t *testing.T, dir, chapter string) string {
	t.Helper()
	var said strings.Builder
	state := &SagaState{Goal: "g", Status: SagaStatusInProgress, MaxStrikes: 5, Chapters: []Chapter{{Number: 1, Title: "one", Status: StatusPending}}}
	runner := &SagaRunner{Runner: realRunner{}, Write: os.WriteFile, Out: &said, Detector: fixedDetector{{Name: "gate", Command: "false"}}}
	runner.Worker = &worksAgain{do: []func() error{func() error { runs(t, dir, "echo by > made.txt; "+chapter); return nil }}}
	if err := runner.RunChapter(context.Background(), dir, state, 0); err == nil {
		t.Fatal("it passed")
	}
	return said.String()
}

// A repository that a chapter has brought in and staged stays when that is taken back. Git
// had it as a file, and it is a folder, so it can seem to be gone.
func TestARepositoryThatStaysIsNotGone(t *testing.T) {
	t.Parallel()
	dir := filepath.Join(t.TempDir(), "project")
	if err := os.Rename(gitRepo(t), dir); err != nil {
		t.Fatal(err)
	}
	runs(t, dir, "git clone -q . ../lib; touch -t 202001010000 ../lib/* ../lib; echo own > own.txt")
	said := failsOnce(t, dir, "mv ../lib lib; git add -A")
	if !strings.Contains(said, "lib") || strings.Contains(said, "The chapter has deleted files of yours") || readFile(t, dir, "lib/user.txt") == "<missing>" {
		t.Errorf("it says %q", said)
	}
}

// It is said when an attempt stops, and only by the one that did it: what was written while
// a chapter waited is the person's own.
func TestAChangeWithoutACopyIsSaidOnce(t *testing.T) {
	t.Parallel()
	const large, by, says = "dd if=/dev/zero of=large bs=1048576 count=0 seek=11 2>/dev/null", "echo by >> large", "were written to while the chapter was at work. kolk has no copy of how they were, so they stay like that: large"
	for name, c := range map[string]struct {
		first, person, second string
		once, again           bool
	}{
		"by the first":    {by, "true", "true", true, false},
		"by the person":   {"true", by, "true", false, false},
		"by the second":   {"true", "true", by, false, true},
		"by all of them":  {by, by, by, true, true},
		"new, and larger": {"true", "cp large more", "echo by >> more", false, false},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			dir := gitRepo(t)
			runs(t, dir, large)
			said, err := pausedOnce(t, dir, "echo by > made.txt; "+c.first, c.person, c.second, "true", nil)
			if err != nil || strings.Contains(said, says) != c.again {
				t.Errorf("it goes on, with %v, and says %q", err, said)
			}
			if name == "new, and larger" && !strings.Contains(said, "so they stay like that: more") {
				t.Errorf("it says %q", said)
			}
			for _, end := range []string{"failed", "stopped at a gate", "its gates fail"} {
				dir = gitRepo(t)
				runs(t, dir, large)
				var once, again string
				if end == "its gates fail" { // it is taken back at once
					once = failsOnce(t, dir, c.first)
				} else {
					once, again = twice(t, dir, end, func() { runs(t, dir, c.first) }, func() { runs(t, dir, c.person) })
				}
				if got := strings.Count(once, says); (got == 1) != c.once || got > 1 || strings.Contains(again, "stay like that") {
					t.Errorf("%s: it says %q, and then %q", end, once, again)
				}
			}
		})
	}
}

// A chapter that works only on such files has changed something: its checks run, and when they
// fail it is taken back.
func TestAChapterOfFilesThatGitDoesNotHaveIsChecked(t *testing.T) {
	t.Parallel()
	for chapter, want := range map[string]bool{"echo by >> own.txt": true, "rm own.txt": true, "true": false, "touch own.txt": false, "rm SAGA.md": false, "chmod 000 in": false, "rm in/own.txt; chmod 000 in": true} {
		dir := gitRepo(t)
		t.Cleanup(func() { runs(t, dir, "chmod u+rwx in") })
		runs(t, dir, "echo own > own.txt; echo the saga > SAGA.md; mkdir in; echo own > in/own.txt")
		checkpointer := saysIt(new(strings.Builder))
		mark, err := checkpointer.MarkChapter(dir)
		if err != nil {
			t.Fatal(err)
		}
		runs(t, dir, chapter)
		if got, err := checkpointer.HasChanges(dir, saved(t, mark)); err != nil || got != want {
			t.Errorf("%s: %v, %v", chapter, got, err)
		}
	}
}

// A mark of 1.3.7 has no copies, and some names not as they are. One that somebody has written
// by hand can have a command in the place of the tree.
func TestAMarkFromElsewhereHasNoSuchFiles(t *testing.T) {
	t.Parallel()
	dir := gitRepo(t)
	runs(t, dir, "echo own > ' own.txt'")
	var said strings.Builder
	checkpointer := saysIt(&said)
	mark, err := checkpointer.MarkChapter(dir)
	if err != nil {
		t.Fatal(err)
	}
	old := mark
	old.Exact, old.Kept, old.Untracked = false, "", []string{"own.txt"}
	if changed, err := checkpointer.HasChanges(dir, &old); err != nil || changed {
		t.Errorf("%v, %v", changed, err)
	}
	for _, run := range []string{"; touch pwned;", "$(touch pwned)", "'; touch pwned; '"} {
		bad := mark
		bad.Kept += run
		if _, err := checkpointer.HasChanges(dir, &bad); err == nil {
			t.Errorf("%s: it is compared", run)
		}
		if _, err := checkpointer.RollbackChapter(dir, &bad); err == nil {
			t.Errorf("%s: it is taken back", run)
		}
		if got := readFile(t, dir, "pwned"); got != "<missing>" {
			t.Errorf("%s: it was run", run)
		}
	}
}
