//go:build !windows

package saga

import (
	"errors"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"
)

const (
	aKey = "echo .env > .gitignore; git add .gitignore; git commit -qm rules; echo API_KEY=secret > .env"
	// A folder of secrets, and one large file that is ignored too.
	secrets = "printf 'secrets/\\n*.sql\\n' > .gitignore; git add .gitignore; git commit -qm rules; mkdir -p secrets/in; echo first key > secrets/a; echo second key > secrets/in/b"
	largeOf = "head -c 200000 /dev/zero | tr '\\0' x"
	itself  = "; echo by > made.txt; git add -A; git commit -qm its"
)

// What git ignored has no place in a commit under another name either. It can be a key.
var underAnotherName = map[string]struct{ before, chapter, log, status, says string }{
	"moved":                {aKey, "mkdir config; mv .env config/env", "", "?? config/env", "config/env (.env)"},
	"moved and staged":     {aKey, "mkdir config; mv .env config/env; git add -A", "", "?? config/env", "config/env (.env)"},
	"copied":               {aKey, "cp .env env.txt", "", "?? env.txt", "env.txt (.env)"},
	"written again":        {aKey, "cat .env > env.txt; rm .env", "", "?? env.txt", "env.txt (.env)"},
	"twice":                {aKey, "cp .env a.txt; mv .env b.txt", "", "?? a.txt\n?? b.txt", "a.txt (.env), b.txt (.env)"},
	"over a file of git":   {aKey, "cp .env user.txt", "", " M user.txt", "user.txt (.env)"},
	"over it, and staged":  {aKey, "cp .env user.txt; git add user.txt", "", " M user.txt", "user.txt (.env)"},
	"a folder":             {secrets, "mv secrets conf", "", "?? conf/a\n?? conf/in/b", "conf/a (secrets/a), conf/in/b (secrets/in/b)"},
	"a large one":          {secrets + "; " + largeOf + " > all.sql", "mv all.sql all.txt", "", "?? all.txt", "all.txt (all.sql)"},
	"a large one, copied":  {secrets + "; " + largeOf + " > all.sql", "cp all.sql all.txt", "", "?? all.txt", "all.txt (all.sql)"},
	"moved, then written":  {aKey, "mv .env env.txt; echo by > .env", "", "?? env.txt", "env.txt (.env)"},
	"an odd name":          {aKey, `cp .env "$(printf 'a\nb')"`, "", `?? "a\nb"`, `"a\nb (.env)"`},
	"in its first commit":  {"rm -rf .git; git init -q -b main; git config user.name n; git config user.email n@e; rm -f *; echo .env > .gitignore; echo API_KEY=secret > .env", "cp .env env.txt", "", "?? .gitignore\n?? env.txt", "env.txt (.env)"},
	"changed by itself":    {aKey, "cp .env env.txt; echo by >> env.txt", "env.txt", "", ""},
	"as in git":            {"echo '*.bak' > .gitignore; git add .gitignore; git commit -qm rules; cp user.txt user.bak", "cp user.bak again.txt", "again.txt", "", ""},
	"as in an edit":        {"echo '*.bak' > .gitignore; git add .gitignore; git commit -qm rules; echo edited by me > user.txt; cp user.txt user.bak", "cp user.bak again.txt", "", " M user.txt\n?? again.txt", "again.txt (user.bak)"},
	"as in one not in git": {"echo '*.bak' > .gitignore; git add .gitignore; git commit -qm rules; echo own text > own.txt; cp own.txt own.bak", "cp own.bak again.txt", "", "?? again.txt\n?? own.txt", "again.txt (own.bak)"},
	"nothing in it":        {"echo '*.bak' > .gitignore; git add .gitignore; git commit -qm rules; : > own.bak", ": > again.txt", "again.txt", "", ""},
	"nothing, moved":       {"echo '*.bak' > .gitignore; git add .gitignore; git commit -qm rules; : > own.bak", "mv own.bak again.txt", "again.txt", "", ""},
	"of the same date":     {aKey, "echo API_KEY=public > new.txt; touch -r .env new.txt", "new.txt", "", ""},
	"written by both":      {aKey, "echo API_KEY=secret > .env; cp .env env.txt", "env.txt", "", ""},
	"changed after that":   {aKey, "cp .env env.txt; echo API_KEY=public > .env", "", "?? env.txt", "env.txt (.env)"},
	"moved there and back": {aKey, "mv .env env.txt; cp env.txt .env", "", "?? env.txt", "env.txt (.env)"},
	"a large one of its":   {secrets + "; " + largeOf + " > all.sql", "head -c 200000 /dev/zero | tr '\\0' y > all.sql; cp all.sql all.txt", "all.txt", "", ""},
	"in git as lines":      {"git config core.autocrlf input; echo '*.bak' > .gitignore; git add .gitignore; git commit -qm rules; printf 'line one\\r\\nline two\\r\\n' > user.txt; git add user.txt 2>/dev/null; git commit -qm two; cp user.txt own.bak", "cp own.bak again.txt", "again.txt", "", ""},
	"sha256, first commit": {"rm -rf .git; git init -q -b main --object-format=sha256; git config user.name n; git config user.email n@e; rm -f *; echo .env > .gitignore; echo API_KEY=secret > .env", "cat .env > env.txt; rm .env", "", "?? .gitignore\n?? env.txt", "env.txt (.env)"},
	"next to nothing":      {"echo '*.bak' > .gitignore; git add .gitignore; git commit -qm rules; echo '{}' > own.bak", "echo '{}' > again.json", "again.json", "", ""},
	"next to it, moved":    {"echo '*.bak' > .gitignore; git add .gitignore; git commit -qm rules; echo 1234 > own.bak", "mv own.bak pin.txt", "", "?? pin.txt", "pin.txt (own.bak)"},
	"from outside":         {aKey + "; " + logo, "mv ../out/logo.png .", "logo.png", "", ""},
	"what npm installs":    {"echo node_modules > .gitignore; git add .gitignore; git commit -qm rules; mkdir -p node_modules/a; echo module text > node_modules/a/a.js", "cp node_modules/a/a.js a.js", "a.js", "", ""},
	"with sha256":          {"rm -rf .git; git init -q -b main --object-format=sha256; git config user.name n; git config user.email n@e; echo .env > .gitignore; git add -A; git commit -qm first; echo API_KEY=secret > .env", "cat .env > env.txt; rm .env", "", "?? env.txt", "env.txt (.env)"},
	"one that is closed":   {aKey + "; chmod 000 .env", "chmod 600 .env; mv .env env.txt", "", "?? env.txt", "env.txt (.env)"},
	"a link to it":         {aKey, "ln -s .env env.txt", "env.txt", "", ""},
}

const notUnderAnotherName = "Not in the commit, because git ignored these when the chapter began, under another name. To have one in git, commit it yourself: "

func TestNoCommitHasAnIgnoredFileUnderAnotherName(t *testing.T) {
	t.Parallel()
	for name, c := range underAnotherName {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			said, dir := commitsHidden(t, c.before, c.chapter+"; echo by > made.txt")
			want := strings.TrimSpace(c.log + " made.txt")
			if got := committed(t, dir); !sameNames(got, want) {
				t.Errorf("the commit has %q, not %q", got, want)
			}
			if got := statusOf(t, dir); got != c.status {
				t.Errorf("git says %q, not %q", got, c.status)
			}
			if c.says != "" {
				c.says = notUnderAnotherName + c.says + "\n"
			}
			if said != c.says {
				t.Errorf("it says\n%s\nnot\n%s", said, c.says)
			}
		})
	}
}

// Nor has a commit that the chapter makes by itself, also when it was only there for a while.
func TestAChaptersCommitsAreMadeAgainWithoutWhatWasIgnored(t *testing.T) {
	t.Parallel()
	const more = "; git rm -q --cached env.txt; mv env.txt .env; git commit -qm more"
	for name, c := range map[string]struct{ chapter, names string }{
		"moved":       {"mv .env env.txt" + itself, "env.txt (.env)"},
		"copied":      {"cp .env env.txt" + itself, "env.txt (.env)"},
		"for a while": {"mv .env env.txt" + itself + more, "env.txt (.env)"},
		"over a file": {"cp .env user.txt" + itself, "user.txt (.env)"},
		"then edited": {"cp .env env.txt" + itself + "; echo by >> env.txt; git commit -qam more", "env.txt (.env)"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			said, dir := commitsHidden(t, aKey, c.chapter)
			if got := gitOut(t, dir, "log", "--format=%s"); got != "saga(chapter 1): one\nrules\nfirst\n" {
				t.Errorf("the branch has\n%s", got)
			}
			if got := gitOut(t, dir, "log", "-p", "HEAD~1..HEAD"); name != "then edited" && strings.Contains(got, "API_KEY") {
				t.Errorf("the commit has the text:\n%s", got)
			}
			if want := "The chapter had committed changes of yours as well: " + c.names + ". Its work is committed again, without them.\n"; !strings.HasPrefix(said, want) || strings.Contains(said, notUnderAnotherName) {
				t.Errorf("it says\n%s\nnot\n%s", said, want)
			}
		})
	}
	t.Run("with other line endings", func(t *testing.T) {
		t.Parallel()
		said, dir := commitsHidden(t, "git config core.autocrlf input; "+aKey+"; printf 'API_KEY=secret\\r\\nAND=more\\r\\n' > .env", "mv .env env.txt"+itself)
		if got := gitOut(t, dir, "log", "-p", "HEAD~1..HEAD"); strings.Contains(got, "API_KEY") || !strings.HasPrefix(said, "The chapter had committed changes of yours as well: env.txt (.env)") {
			t.Errorf("it says %q, and the commit has\n%s", said, got)
		}
	})
	for name, c := range map[string]struct{ before, chapter string }{
		"as in git":       {"echo '*.bak' > .gitignore; git add .gitignore; git commit -qm rules; cp user.txt user.bak", "cp user.bak again.txt"},
		"written by both": {aKey, "echo API_KEY=secret > .env; cp .env env.txt"},
		"next to nothing": {"echo '*.bak' > .gitignore; git add .gitignore; git commit -qm rules; echo '{}' > own.bak", "echo '{}' > again.json"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			said, dir := commitsHidden(t, c.before, c.chapter+itself)
			if got := gitOut(t, dir, "log", "--format=%s"); got != "its\nrules\nfirst\n" || said != "" {
				t.Errorf("the branch has\n%s\nand it says %q", got, said)
			}
		})
	}
	t.Run("pushed", func(t *testing.T) {
		t.Parallel()
		said, _ := commitsHidden(t, aKey+"; git init -q --bare .git/there; git remote add there .git/there", "cp .env env.txt"+itself+"; git push -q there main 2>/dev/null")
		if want := "The chapter has committed changes of yours as well, and kolk leaves its commits as they are because some of them are in another repository too: env.txt (.env)\n"; said != want {
			t.Errorf("it says\n%s\nnot\n%s", said, want)
		}
	})
}

// commitsHidden has a chapter work, and commits it.
func commitsHidden(t *testing.T, before, chapter string) (said, dir string) {
	t.Helper()
	dir = gitRepo(t)
	runs(t, dir, before)
	var says strings.Builder
	checkpointer := saysIt(&says)
	mark, err := checkpointer.MarkChapter(dir)
	if err != nil {
		t.Fatal(err)
	}
	writeFile(t, dir, sagaArtifactName, "the saga\n")
	runs(t, dir, chapter)
	if _, err := checkpointer.CommitChapter(dir, 1, "one", &mark); err != nil {
		t.Fatal(err)
	}
	return says.String(), dir
}

func sameNames(a, b string) bool {
	one, two := strings.Fields(a), strings.Fields(b)
	return len(one) == len(two) && len(subtract(one, two)) == 0
}

// While a chapter waits for a limit nothing is known but what its mark says, and that is in a
// file. It has the names, and never a text or what could be made of one.
func TestAChapterThatGoesOnLeavesOutWhatWasIgnored(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct{ chapter, says string }{
		"moved":     {"mv .env env.txt", "env.txt"},
		"copied":    {"cp .env env.txt", "env.txt (.env)"},
		"committed": {"mv .env env.txt" + itself, "env.txt"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			dir := gitRepo(t)
			runs(t, dir, aKey)
			said, err := pausedOnce(t, dir, c.chapter, "true", "echo by > second.txt", "true", nil)
			if err != nil {
				t.Fatal(err)
			}
			if got := gitOut(t, dir, "log", "-p", "--all", "--format=%s"); strings.Contains(got, "+API_KEY") {
				t.Errorf("a commit has the text:\n%s", got)
			}
			if got := committed(t, dir); !strings.Contains(got, "second.txt") {
				t.Errorf("the commit has %q", got)
			}
			if !strings.Contains(said, ": "+c.says+"\n") && !strings.Contains(said, ": "+c.says+". Its") {
				t.Errorf("it does not name %s:\n%s", c.says, said)
			}
		})
	}
}

// A project can have very many files that git ignores, and what is a key is seldom deep down.
func TestTheIgnoredFilesInTheFewestFoldersAreReadFirst(t *testing.T) {
	t.Parallel()
	dir := gitRepo(t)
	runs(t, dir, "mkdir -p out/a; for i in $(seq 1100); do echo a text $i > out/a/$i; done; echo API_KEY=secret > zz.env")
	mark := ChapterMark{Head: strings.TrimSpace(gitOut(t, dir, "rev-parse", "HEAD"))}
	mark.noteTexts(dir, append(strings.Split(strings.TrimSpace(gitOut(t, dir, "ls-files", "--others", "out")), "\n"), "zz.env", "gone", "out/"))
	read := 0
	for _, was := range mark.texts {
		if was.text != "" {
			read++
		}
	}
	if len(mark.texts) != 1101 || mark.texts[0].name != "zz.env" || mark.texts[0].text == "" || read != maxRead {
		t.Errorf("%d are noted and %d read, and the first is %+v", len(mark.texts), read, mark.texts[0])
	}
}

// What a mark has of those is in no file: the text of a short key can be found from its hash.
func TestNothingMadeOfAnIgnoredTextIsWrittenDown(t *testing.T) {
	t.Parallel()
	dir := gitRepo(t)
	runs(t, dir, aKey)
	hash := strings.TrimSpace(gitOut(t, dir, "hash-object", ".env"))
	if _, err := pausedOnce(t, dir, "mv .env env.txt", "true", "echo by > second.txt", "false", func(*SagaState) {
		if saga := readFile(t, dir, sagaArtifactName); strings.Contains(saga, hash) || !strings.Contains(saga, `"fromIgnored":["env.txt"]`) {
			t.Errorf("SAGA.md has\n%s", saga)
		}
	}); err == nil {
		t.Error("the chapter passed")
	}
}

// What a chapter has built is not the person's, though git ignores it: not when it is built
// again in another chapter, or in the next attempt, and not when it is only copied then. What
// the person writes between two of them is.
func TestWhatAnEarlierChapterHasBuiltCanBeCommitted(t *testing.T) {
	t.Parallel()
	const builds = "mkdir -p dist; echo the built page > dist/page.html"
	for name, c := range map[string]struct{ first, gate, second, commit, says string }{
		"built again":           {builds, "", builds + "; cp -r dist docs", "docs/page.html", ""},
		"only copied":           {builds, "", "cp -r dist docs", "docs/page.html", ""},
		"built by the checks":   {"true", builds, "cp -r dist docs", "docs/page.html", ""},
		"moved":                 {builds, "", "mv dist docs", "docs/page.html", ""},
		"written by the person": {builds, "", "cp -r dist docs", "docs/page.html", "docs/key (dist/key)"},
		"there before":          {"true", "", "cp .env env.txt; echo by > two.txt", "two.txt", "env.txt (.env)"},
	} {
		for _, fails := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s, after a failure %v", name, fails), func(t *testing.T) {
				t.Parallel()
				dir := gitRepo(t)
				runs(t, dir, "printf 'dist/\\n.env\\n' > .gitignore; git add .gitignore; git commit -qm rules; echo API_KEY=secret > .env")
				state := &SagaState{Goal: "g", Status: SagaStatusInProgress, MaxStrikes: 5, Chapters: []Chapter{{Number: 1, Title: "one", Status: StatusPending}, {Number: 2, Title: "two", Status: StatusPending}}}
				var out strings.Builder
				var broken error
				gate, next := "true; "+c.gate, 1
				if fails {
					next = 0
					if gate += "; false"; c.gate == "" {
						broken = errors.New("no model")
					}
				}
				runner := &SagaRunner{Runner: realRunner{}, Detector: fixedDetector{{Name: "gate", Command: gate}}, Write: os.WriteFile, Out: &out, Worker: &worksAgain{do: []func() error{
					func() error { runs(t, dir, c.first+"; echo by > one.txt"); return broken },
					func() error { runs(t, dir, c.second); return nil },
				}}}
				if err := runner.RunChapter(t.Context(), dir, state, 0); (err != nil) != fails {
					t.Fatal(err)
				}
				time.Sleep(20 * time.Millisecond) // the date of a file can be some milliseconds behind
				if name == "written by the person" {
					runs(t, dir, "echo API_KEY=another > dist/key")
				}
				runner.Detector = noGates{}
				state, err := ParseSagaMarkdown(readFile(t, dir, sagaArtifactName))
				if err != nil {
					t.Fatal(err)
				}
				out.Reset()
				if err := runner.RunChapter(t.Context(), dir, state, next); err != nil {
					t.Fatal(err)
				}
				if got := committed(t, dir); got != c.commit {
					t.Errorf("the commit has %q, not %q", got, c.commit)
				}
				if said := out.String(); strings.Contains(said, notUnderAnotherName) != (c.says != "") || !strings.Contains(said, c.says) {
					t.Errorf("it does not say %q:\n%s", c.says, said)
				}
			})
		}
	}
}
