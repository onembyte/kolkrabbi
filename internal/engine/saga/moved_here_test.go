//go:build !windows

package saga

import (
	"os"
	"os/exec"
	"slices"
	"strings"
	"testing"
)

const (
	hides = "echo .env > .gitignore; git add .gitignore; git commit -qm rules; echo secret > .env"
	large = "dd if=/dev/zero of=large bs=1048576 count=0 seek=11 2>/dev/null; echo own >> large"
	// Beside the project.
	logo      = "mkdir ../out; echo logo > ../out/logo.png"
	largeLogo = "mkdir ../out; dd if=/dev/zero of=../out/logo.png bs=1048576 count=0 seek=11 2>/dev/null; echo own >> ../out/logo.png"
)

// movedHere is what a chapter can have moved instead of written: what the person has, what the
// chapter does, what is true when it was taken back, which files are named because they stay,
// and which because git has a copy.
var movedHere = map[string]struct{ before, chapter, then, stays, copied string }{
	"an ignored file":         {hides, "mkdir config; mv .env config/env", `test "$(cat config/env)" = secret`, "config/env", ""},
	"an ignored one, staged":  {hides, "mkdir config; mv .env config/env; git add -A", `test "$(cat config/env)" = secret && test -z "$(git ls-files config)"`, "config/env", ""},
	"a large file":            {large, "mkdir by; mv large by/", `test "$(tail -c 4 by/large)" = own`, "by/large", ""},
	"a repository":            {theirs["a repository"], "mkdir by; mv own by/", `test "$(cat by/own/own.txt)" = own && git -C by/own log -1 --format=%s | grep -q one`, "by/own/", ""},
	"a copy of a repository":  {theirs["a repository"], "cp -R own copy; rm -rf own", `test "$(cat copy/own.txt)" = own`, "copy/", ""},
	"one that it staged":      {theirs["a repository"], "mkdir by; mv own by/; git add -A 2>/dev/null", `test "$(cat by/own/own.txt)" = own && test -z "$(git ls-files by)"`, "by/own/", ""},
	"one from outside":        {"git init -q ../out; echo own > ../out/own.txt", "mv ../out in", `test "$(cat in/own.txt)" = own`, "in/", ""},
	"a file from outside":     {logo, "mv ../out/logo.png .", `test "$(cat logo.png)" = logo`, "logo.png", ""},
	"one that it staged too":  {logo, "mv ../out/logo.png .; git add -A", `test "$(cat logo.png)" = logo && test -z "$(git ls-files logo.png)"`, "logo.png", ""},
	"one that it committed":   {logo, "mv ../out/logo.png .; git add -A; git commit -qm its", `test "$(cat logo.png)" = logo`, "logo.png", ""},
	"a folder from outside":   {logo + "; mkdir ../out/in; echo two > ../out/in/two", "mv ../out by", `test "$(cat by/logo.png by/in/two)" = "$(printf 'logo\ntwo')"`, "by/in/two, by/logo.png", ""},
	"a link":                  {"mkdir ../out; ln -s nowhere ../out/link", "mv ../out/link .", `test "$(readlink link)" = nowhere`, "link", ""},
	"a file that is closed":   {logo + "; chmod 000 ../out/logo.png", "mv ../out/logo.png .", `chmod 600 logo.png; test "$(cat logo.png)" = logo`, "logo.png", ""},
	"odd names":               {"mkdir ../out; echo logo > '../out/-a b\n[c].png'", "mv ../out/* .", `test "$(cat './-a b` + "\n" + `[c].png')" = logo`, `"-a b\n[c].png"`, ""},
	"over a file of git":      {logo, "mv ../out/logo.png user.txt", `test "$(cat user.txt)" = committed`, "", "user.txt"},
	"over an edited one":      {logo + "; echo own > user.txt", "mv ../out/logo.png user.txt", `test "$(cat user.txt)" = own`, "", "user.txt"},
	"in the place of a file":  {logo, "rm user.txt; mkdir user.txt; mv ../out/logo.png user.txt/", `test "$(cat user.txt)" = committed`, "", "user.txt/logo.png"},
	"in the place of folders": {logo + "; mkdir -p lib/in; echo a > lib/in/a.txt; git add lib; git commit -qm lib", "rm -rf lib; mv ../out/logo.png lib", `test "$(cat lib/in/a.txt)" = a`, "", "lib"},
	"large, over a file":      {largeLogo, "mv ../out/logo.png user.txt", `test "$(tail -c 4 user.txt)" = own`, "user.txt", ""},
	"large, in its place":     {largeLogo, "rm user.txt; mkdir user.txt; mv ../out/logo.png user.txt/", `test "$(tail -c 4 user.txt/logo.png)" = own`, "user.txt/logo.png", ""},
	"for one not in git":      {logo + "; echo own > own.txt", "rm own.txt; mkdir own.txt; mv ../out/logo.png own.txt/", `test "$(cat own.txt/logo.png)" = logo`, "own.txt/logo.png", "own.txt"},
	"for a folder of those":   {logo + "; mkdir own; echo own > own/own.txt", "rm -rf own; mv ../out/logo.png own", `test "$(cat own)" = logo`, "own", "own/own.txt"},

	// The same text is somewhere else, or there is nothing to lose.
	"a file of git":             {"true", "mkdir by; mv user.txt by/", "test ! -e by/user.txt && test -f user.txt", "", ""},
	"an edited one":             {"echo own > user.txt", "mkdir by; mv user.txt by/", `test ! -e by/user.txt && test "$(cat user.txt)" = own`, "", ""},
	"with other line endings":   {`git config core.autocrlf input; printf 'a\r\n' > crlf.txt; git add crlf.txt 2>/dev/null; git commit -qm crlf; ` + logo, "mkdir by; mv crlf.txt ../out/logo.png by/", "test ! -e by/crlf.txt && test -f crlf.txt && test -f by/logo.png", "by/logo.png", ""},
	"a link of git":             {"ln -s nowhere link; git add link; git commit -qm link", "mkdir by; mv link by/", "test ! -L by/link && test -L link", "", ""},
	"a new file":                {"echo own > own.txt", "mkdir by; mv own.txt by/", `test ! -e by/own.txt && test "$(cat own.txt)" = own`, "", ""},
	"an ignored one, copied":    {hides, "cp -p .env env", "test ! -e env && test -f .env", "", ""},
	"a large one, copied":       {large, "cp -p large copy", "test ! -e copy && test -f large", "", ""},
	"from outside, copied":      {logo, "cp ../out/logo.png .", "test ! -e logo.png", "", ""},
	"nothing in it":             {"mkdir ../out; touch ../out/empty", "mv ../out/empty .", "test ! -e empty", "", ""},
	"what npm installs":         {"true", "mkdir -p node_modules/x; echo m > node_modules/x/i.js; touch -t 198510260815 node_modules/x/i.js", "test ! -e node_modules/x/i.js", "", ""},
	"a clone":                   {"git init -q ../out; git -C ../out -c user.name=n -c user.email=n@e commit -q --allow-empty -m one", "git clone -q ../out clone 2>/dev/null; mkdir clone/node_modules; echo m > clone/node_modules/i.js; touch -t 198510260815 clone/node_modules/i.js", "test ! -e clone", "", ""},
	"over a file, and the same": {"echo own > own.txt", "cp -p own.txt user.txt", `test "$(cat user.txt)" = committed`, "", ""},
	"many of them":              {"mkdir ../out; for i in $(seq 100 399); do echo $i > ../out/$i; done; cp -Rp ../out own", "mv ../out by", "test -z \"$(find by -type f)\"", "", ""},
}

// notAgain are those for which the next attempt has another answer, that was there before: it
// touches no repository, and nothing at all when kolk could not read a file.
var notAgain = []string{"a clone", "a file that is closed"}

// staysAndCopies are the names in what was said: of files that stay, and of those that git has.
func staysAndCopies(said string) (stays, copied string) {
	for _, line := range strings.Split(said, "\n") {
		if _, names, is := strings.Cut(line, "They may be the only copies, so they stay: "); is {
			stays += names
		}
	}
	for _, way := range wayBack.FindAllStringSubmatch(said, -1) {
		if strings.Contains(way[1], "has not written") || strings.Contains(way[1], "in their place") {
			copied += way[2]
		}
	}
	return stays, copied
}

func checkMovedHere(t *testing.T, dir, said, then, stays, copied string) {
	t.Helper()
	runs(t, dir, then)
	if made, tracked := readFile(t, dir, "made.txt"), readFile(t, dir, "tracked.txt"); made != "<missing>" || tracked != "committed\n" {
		t.Errorf("the chapter's %q and %q are left", made, tracked)
	}
	if s, c := staysAndCopies(said); s != stays || c != copied {
		t.Errorf("it says that %q stays and that there is a copy of %q:\n%s", s, c, said)
	}
	for _, way := range wayBack.FindAllStringSubmatch(said, -1) {
		if strings.Contains(way[1], "has not written") {
			runs(t, dir, "rm -rf "+strings.Split(copied, "/")[0]+"; "+way[4]+way[5])
			if got := readFile(t, dir, copied); got != "logo\n" {
				t.Errorf("the copy of %s has %q", copied, got)
			}
		}
	}
}

const byIt = "; echo by > made.txt; echo by > tracked.txt"

// What a chapter has moved and not written may be the person's, and the only one there is. A
// rollback leaves it where it is, and says so.
func TestARollbackLeavesWhatTheChapterOnlyMoved(t *testing.T) {
	t.Parallel()
	for name, c := range movedHere {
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
			runs(t, dir, c.chapter+byIt)
			if _, err := checkpointer.RollbackChapter(dir, saved(t, mark)); err != nil {
				t.Fatal(err)
			}
			checkMovedHere(t, dir, said.String(), c.then, c.stays, c.copied)
		})
	}
}

// The next attempt after one that failed does the same, and what stays is the person's then.
func TestTheNextAttemptLeavesWhatTheLastOneOnlyMoved(t *testing.T) {
	t.Parallel()
	for name, c := range movedHere {
		if slices.Contains(notAgain, name) {
			continue
		}
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			dir := gitRepo(t)
			runs(t, dir, c.before)
			_, again := twice(t, dir, "failed", func() { runs(t, dir, c.chapter+byIt) }, func() {})
			if strings.HasSuffix(c.stays, "/") {
				c.stays = "" // of a repository it says that the person may have changed it
			}
			if got := committed(t, dir); got != "second.txt" {
				t.Errorf("the next commit has %q", got)
			}
			checkMovedHere(t, dir, again, c.then, c.stays, c.copied)
		})
	}
}

// One that goes on after a limit has a mark of its own, which is younger than what it did
// before. It wrote that, and moved the rest.
func TestAChapterThatGoesOnLeavesWhatItOnlyMoved(t *testing.T) {
	t.Parallel()
	for name, c := range movedHere {
		if slices.Contains(notAgain, name) {
			continue
		}
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			dir := gitRepo(t)
			runs(t, dir, c.before)
			said, err := pausedOnce(t, dir, c.chapter+byIt, "true", "echo by > second.txt", "false", nil)
			if err == nil || readFile(t, dir, "second.txt") != "<missing>" {
				t.Errorf("it ends with %v", err)
			}
			if strings.HasSuffix(c.stays, "/") {
				c.stays = ""
			}
			checkMovedHere(t, dir, said, c.then, c.stays, c.copied)
		})
	}
}

// A mark of an earlier version does not say when it was taken.
func TestAMarkWithoutATimeTakesAllBack(t *testing.T) {
	t.Parallel()
	dir := gitRepo(t)
	runs(t, dir, logo)
	checkpointer := NewCommandCheckpointer(t.Context(), realRunner{})
	mark, err := checkpointer.MarkChapter(dir)
	if err != nil {
		t.Fatal(err)
	}
	mark.Since = 0
	runs(t, dir, "mv ../out/logo.png .")
	if _, err := checkpointer.RollbackChapter(dir, &mark); err != nil || readFile(t, dir, "logo.png") != "<missing>" {
		t.Errorf("%v, and logo.png is there", err)
	}
}

// The names of texts are those that git gives them, for files and for links, in a repository
// of either kind.
func TestATextHasTheNameThatGitGivesIt(t *testing.T) {
	t.Parallel()
	for _, kind := range []string{"sha1", "sha256"} {
		dir := t.TempDir()
		runs(t, dir, "git init -q --object-format="+kind+" .; printf 'some\\r\\ntext' > file; ln -s 'to there' link; git add file link")
		for _, name := range []string{"file", "link"} {
			info, err := os.Lstat(dir + "/" + name)
			if err != nil {
				t.Fatal(err)
			}
			out, err := exec.Command("git", "-C", dir, "rev-parse", ":"+name).Output()
			if err != nil {
				t.Fatal(err)
			}
			want := strings.TrimSpace(string(out))
			if got, err := textOf(dir+"/"+name, info, len(want)); err != nil || got != want {
				t.Errorf("%s, %s: %s, %v, and git says %s", kind, name, got, err, want)
			}
		}
	}
}

// When the checks have failed, what stays is the person's and no longer the chapter's. It is
// said once, and the next attempt does not touch it or speak of it.
func TestWhatStaysAfterARollbackIsThePersons(t *testing.T) {
	t.Parallel()
	dir := gitRepo(t)
	runs(t, dir, hides+"; "+logo+"; "+theirs["a repository"]+"; echo mine > mine.txt")
	var out strings.Builder
	state := &SagaState{Goal: "g", Status: SagaStatusInProgress, MaxStrikes: 5, Chapters: []Chapter{{Number: 1, Title: "one", Status: StatusPending}}}
	runner := &SagaRunner{Runner: realRunner{}, Write: os.WriteFile, Out: &out, Detector: fixedDetector{{Name: "gate", Command: "test -e second.txt"}}}
	runner.Worker = &worksAgain{do: []func() error{
		func() error { runs(t, dir, "mkdir by; mv .env by/env; mv own ../out/logo.png by/"+byIt); return nil },
		func() error { runs(t, dir, "echo by > second.txt"); return nil },
	}}
	if err := runner.RunChapter(t.Context(), dir, state, 0); err == nil {
		t.Fatal("the first attempt passed")
	}
	first := out.String()
	if stays, _ := staysAndCopies(first); stays != "by/env, by/logo.png, by/own/" || strings.Contains(first, "still in your files") || strings.Count(first, ": own/") != 1 {
		t.Errorf("it says\n%s", first)
	}
	if state, err := ParseSagaMarkdown(readFile(t, dir, sagaArtifactName)); err != nil {
		t.Fatal(err)
	} else if got := strings.Join(state.Chapters[0].Mark.untracked(), " "); got != "mine.txt by/env by/logo.png by/own/" {
		t.Errorf("the mark has %q as the person's", got)
	}
	out.Reset()
	if err := runner.RunChapter(t.Context(), dir, state, 0); err != nil {
		t.Fatal(err)
	}
	if second := out.String(); second != "chapter 1: one\n" {
		t.Errorf("then it says\n%s", second)
	}
	runs(t, dir, `test "$(cat by/env by/logo.png by/own/own.txt)" = "$(printf 'secret\nlogo\nown')"`)
	if got := committed(t, dir); got != "second.txt" {
		t.Errorf("the commit has %q", got)
	}
}

// Anybody can have written the saga's file. What it has in the place of a tree is no command.
func TestNoTreeOfAMarkIsRun(t *testing.T) {
	t.Parallel()
	for name, set := range map[string]func(m *ChapterMark, run string){
		"the files that are not in git": func(m *ChapterMark, run string) { m.Kept += run },
		"the files":                     func(m *ChapterMark, run string) { m.Snapshot += run },
	} {
		for _, run := range []string{"; touch pwned;", "$(touch pwned)", "'; touch pwned; '"} {
			dir := gitRepo(t)
			runs(t, dir, logo+"; echo own | tee own.txt > user.txt")
			checkpointer := NewCommandCheckpointer(t.Context(), realRunner{})
			mark, err := checkpointer.MarkChapter(dir)
			if err != nil {
				t.Fatal(err)
			}
			set(&mark, run)
			runs(t, dir, "mv ../out/logo.png .")
			if _, err := checkpointer.RollbackChapter(dir, &mark); err == nil {
				t.Errorf("%s, %s: it is taken for a tree", name, run)
			}
			if readFile(t, dir, "pwned") != "<missing>" || readFile(t, dir, "logo.png") != "logo\n" {
				t.Errorf("%s, %s: it was run, or the file is gone", name, run)
			}
		}
	}
}
