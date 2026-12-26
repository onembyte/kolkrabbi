//go:build !windows

package saga

import (
	"regexp"
	"strings"
	"testing"

	"github.com/onembyte/kolkrabbi/internal/shell"
)

// The person has changed line 3 of ten and put one after line 8.
const (
	tenLines = "seq 10 > ten.txt; seq 10 > other.txt; git add .; git commit -qm ten"
	twoEdits = tenLines + "; sed 's/^3$/mine/;s/^8$/8+mine too/' ten.txt | tr + '\\n' > t; mv t ten.txt"
	itsLine  = "sed 's/^6$/its/' ten.txt > t; mv t ten.txt"
	line3    = tenLines + "; sed 's/^3$/mine/' ten.txt > t; mv t ten.txt"
	behind8  = tenLines + "; sed 's/^8$/8+mine/' ten.txt | tr + '\\n' > t; mv t ten.txt"
	back     = "git checkout -q -- ten.txt; "
)

// An edit is gone as well when the chapter has written in the file after that. Then the file
// is not as in any commit, and what says so is that the old lines are there again.
func TestEditsThatAChapterWroteOverAreNamed(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct{ before, chapter, gone, shows string }{
		"checkout":              {twoEdits, "git checkout -q -- ten.txt; " + itsLine, "ten.txt", "mine"},
		"stash":                 {twoEdits, "git stash -q; " + itsLine, "ten.txt", "mine too"},
		"reset":                 {twoEdits, "git reset -q --hard; " + itsLine, "ten.txt", "mine"},
		"written by hand":       {twoEdits, "seq 10 > ten.txt; " + itsLine, "ten.txt", "mine"},
		"and committed":         {twoEdits, "git checkout -q -- ten.txt; " + itsLine + "; git commit -qam its", "ten.txt", "mine"},
		"one of two":            {twoEdits, "grep -v 'mine too' ten.txt > t; mv t ten.txt; " + itsLine, "ten.txt", "mine too"},
		"written over one":      {twoEdits, "git checkout -q -- ten.txt; sed 's/^3$/its/' ten.txt > t; mv t ten.txt", "ten.txt", "mine too"},
		"lines they took out":   {tenLines + "; sed 5d ten.txt > t; mv t ten.txt", "git checkout -q -- ten.txt; sed 's/^9$/its/' ten.txt > t; mv t ten.txt", "ten.txt", ""},
		"as it was staged":      {tenLines + "; sed 's/^3$/staged/' ten.txt > t; mv t ten.txt; git add ten.txt; sed 's/^staged$/mine/' ten.txt > t; mv t ten.txt", back + itsLine, "ten.txt", "mine"},
		"a staged one":          {twoEdits + "; git add ten.txt", "git reset -q --hard; " + itsLine, "ten.txt", "mine"},
		"behind the next line":  {line3, back + "sed 's/^4$/4+its/' ten.txt | tr + '\\n' > t; mv t ten.txt", "ten.txt", "mine"},
		"a name with a star":    {tenLines + "; seq 10 > 'a*.txt'; seq 10 > ab.txt; git add .; git commit -qm star; echo mine | tee -a 'a*.txt' >> ab.txt", "git checkout -q .; sed 's/^6$/its/' 'a*.txt' > t; mv t 'a*.txt'", "a*.txt", "mine"},
		"as in an older commit": {tenLines + "; sed 's/^9$/nine/' ten.txt > t; mv t ten.txt; git commit -qam nine; sed 's/^9$/mine/;s/^nine$/mine/' ten.txt > t; mv t ten.txt", "git reset -q --hard HEAD~1; " + itsLine, "ten.txt", "mine"},
		"two files":             {twoEdits + "; cp ten.txt other.txt", "git checkout -q .; " + itsLine + "; cp ten.txt other.txt", "other.txt, ten.txt", "mine"},
		"an odd name":           {tenLines + "; git mv ten.txt 'a\n\"b'; git commit -qm odd; echo mine >> 'a\n\"b'", "git checkout -q .; sed 's/^6$/its/' 'a\n\"b' > t; mv t 'a\n\"b'", `"a\n\"b"`, "mine"},
		"other line endings":    {"git config core.autocrlf true; " + tenLines + "; sed 's/^3$/mine/' ten.txt > t; mv t ten.txt", "git checkout -q -- ten.txt; tr -d '\\r' < ten.txt | sed 's/^8$/its/' > t; mv t ten.txt", "ten.txt", "mine"},
		"beside a link":         {twoEdits + "; echo mine >> other.txt", "git checkout -q -- ten.txt; " + itsLine + "; rm other.txt; ln -s ten.txt other.txt", "ten.txt", "mine"},

		"beside them":           {twoEdits, itsLine, "", ""},
		"right beside them":     {twoEdits, "sed 's/^4$/its/;s/^9$/its/' ten.txt > t; mv t ten.txt", "", ""},
		"in them":               {twoEdits, "sed 's/mine/mine and its/' ten.txt > t; mv t ten.txt", "", ""},
		"in them and beside":    {behind8, "sed 's/^8$/its/;s/^mine$/mine and its/' ten.txt | tr + '\\n' > t; mv t ten.txt", "", ""},
		"in a part of theirs":   {tenLines + "; sed 's/^[345]$/mine/' ten.txt > t; mv t ten.txt", back + "sed 's/^5$/its/' ten.txt | tr + '\\n' > t; mv t ten.txt", "", ""},
		"in the line behind it": {behind8, back + "sed 's/^9$/its/' ten.txt | tr + '\\n' > t; mv t ten.txt", "", ""},
		"put right before it":   {tenLines + "; sed 's/^4$/mine/' ten.txt > t; mv t ten.txt", back + "sed 's/^3$/3+its/' ten.txt | tr + '\\n' > t; mv t ten.txt", "", ""},
		"only taken back":       {twoEdits, back + "true", "", ""},
		"told git of":           {"seq 5 > ten.txt; git add -N ten.txt", back + "true", "", ""},
		"before all":            {twoEdits, "(seq 20 30; cat ten.txt) > t; mv t ten.txt", "", ""},
		"its own file":          {twoEdits, "sed 's/^6$/its/' other.txt > t; mv t other.txt", "", ""},
		"the same line again":   {"printf 'b\\n\\n\\n' > ten.txt; git add .; git commit -qm gaps; echo >> ten.txt", "printf 'b\\nits\\n\\n\\n\\n' > ten.txt", "", ""},
		"the same line before":  {"printf 'a\\na\\na\\n' > ten.txt; git add .; git commit -qm same; printf 'a\\na\\n\\na\\n' > ten.txt", "printf 'a\\na\\na\\n\\na\\n' > ten.txt", "", ""},
		"the saga's file":       {"seq 10 > SAGA.md; git add .; git commit -qm saga; sed 's/^3$/mine/' SAGA.md > t; mv t SAGA.md", "seq 10 | sed 's/^6$/its/' > SAGA.md", "", ""},
		"no lines":              {"printf 'a\\0b\\n' > ten.txt; git add .; git commit -qm ten; printf 'a\\0mine\\n' > ten.txt", "git checkout -q -- ten.txt; printf 'its\\n' >> ten.txt", "", ""},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			said, dir := commitsHidden(t, c.before, c.chapter+"; echo by > made.txt")
			found := writtenOver.FindStringSubmatch(said)
			if found == nil {
				found = make([]string, 4)
			}
			if found[1] != c.gone {
				t.Fatalf("it names %q, not %q, and says\n%s", found[1], c.gone, said)
			}
			if c.gone == "" {
				return
			}
			file := found[3]
			if strings.Contains(c.gone, ", ") {
				if file != "<file>" {
					t.Errorf("for more files it says %q", file)
				}
				file, _, _ = strings.Cut(c.gone, ", ")
			}
			if name == "an odd name" {
				file = "'a\n\"b'"
			} else if strings.Contains(c.gone, ", ") {
				file = shell.Quote(file)
			}
			had := readFile(t, dir, "ten.txt")
			runs(t, dir, found[2]+file+" > .git/shown")
			if shown := readFile(t, dir, ".git/shown"); !strings.Contains(shown, "\n-"+c.shows) {
				t.Errorf("the command shows\n%s", shown)
			}
			if got := readFile(t, dir, "ten.txt"); got != had {
				t.Errorf("the command changed the file:\n%s", got)
			}
		})
	}
}

var writtenOver = regexp.MustCompile(`The chapter has taken out changes of yours in files that it has written in as well: (.*)\. git keeps a copy for some weeks\. To see yours, in the lines with a minus(?:, for each file)?: (git diff [0-9a-f]{12} -- )(.*)\n`)
