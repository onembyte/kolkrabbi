package saga

import (
	"fmt"
	"strings"
	"testing"
)

// The numbers of a saga file were read by fmt.Sscanf, which is 54 KB of the program.
// What replaced it reads the same, in files that kolk wrote and in those a person edited.
// It also reads the ones without the spaces, where Sscanf stopped at the first number.
func TestNumbersReadAsSscanfReadsThem(t *testing.T) {
	t.Parallel()
	ends := []string{"", " ", ")", " limit", "s", " limit (raised)", "x9"}
	spaces := strings.NewReplacer("/", " / ", "·", " · ", "$ ", "$")
	// scanned is what Sscanf reads, of the text as it is or with the spaces it needs.
	scanned := func(said, format string, first, second any, reset func()) {
		reset()
		if n, _ := fmt.Sscanf(said, format, first, second); n < 2 {
			reset()
			_, _ = fmt.Sscanf(spaces.Replace(said), format, first, second)
		}
	}
	for _, c := range []struct {
		format string
		before []string
		texts  []string
		float  bool
	}{
		{"Chapter %d / %d", []string{"Chapter", "/"}, []string{"Chapter 3 / 15", "Chapter 3/15", "Chapter  3  /  15", "Chapter 0 / 0", "Chapter -1 / 15", "Chapter +3 / 15",
			"Chapter 3", "Chapter 3 /", "Chapter / 15", "Chapter x / 15", "Chapter three / 15", "Chapter", "3 / 15", "", "chapter 3 / 15", "Chapter 3 of 15"}, false},
		{"%d / %d", []string{"", "/"}, []string{"2 / 3", "2/3", "2 /3", " 2 / 3", "2", "/ 3", "", "2 - 3", "none"}, false},
		{"$%f / $%f", []string{"$", "/ $"}, []string{"$1.25 / $5.00", "$0.00 / $50.00", "$1/$5", "$ 1 / $ 5", "$1.25 / 5", "$1.25", "1.25 / $5.00", "$.5 / $5.", "$1e3 / $2E-2",
			"$inf / $5", "$1 / $+Inf", "$-1 / $5", "$1,250.00 / $5", "$ / $5", "", "$1.2.3 / $5", "$1 / $5 / $9", "$- / $5"}, true},
		{"$%f · %ds", []string{"$", "·"}, []string{"$0.12 · 34s", "$0.12·34s", "$0.12", "$0.12 - 34s", "0.12 · 34s", "$0.12 · s"}, true},
	} {
		for _, text := range c.texts {
			for _, end := range ends {
				said := text + end
				const unset = -99
				var want, got string
				if c.float {
					var first, second float64
					scanned(said, strings.ReplaceAll(c.format, "%d", "%f"), &first, &second, func() { first, second = unset, unset })
					want = fmt.Sprint(first, second)
					first, second = unset, unset
					setFloats(numbersIn(said, c.before...), &first, &second)
					got = fmt.Sprint(first, second)
				} else {
					var first, second int
					scanned(said, c.format, &first, &second, func() { first, second = unset, unset })
					want = fmt.Sprint(first, second)
					first, second = unset, unset
					setInts(numbersIn(said, c.before...), &first, &second)
					got = fmt.Sprint(first, second)
				}
				if got != want {
					t.Errorf("%q in %q: read %s, Sscanf reads %s", c.format, said, got, want)
				}
			}
		}
	}
}

// What a person wrote by hand leaves the rest of the state alone.
func TestAnEditedSagaFileIsRead(t *testing.T) {
	t.Parallel()
	s, err := ParseSagaMarkdown("# SAGA: g\n- **Status**: in-progress (Chapter 4/20)\n- **Cumulative Cost**: $1.50 / $1e2 limit\n- **Strikes**: 1/5\n" +
		"## Chapter Log\n### Chapter 1: a\n- **Cost**: $0.25 · 61s\n### Chapter 2: b\n- **Cost**: about a dollar\n")
	if err != nil {
		t.Fatal(err)
	}
	if s.ActiveChapter != 4 || s.MaxChapters != 20 || s.CumulativeCost != 1.5 || s.CostLimit != 100 || s.Strikes != 1 || s.MaxStrikes != 5 {
		t.Errorf("read %+v", s)
	}
	if len(s.Chapters) != 2 || s.Chapters[0].CostUSD != 0.25 || s.Chapters[0].DurationSec != 61 || s.Chapters[1].CostUSD != 0 {
		t.Errorf("chapters %+v", s.Chapters)
	}
	if s, err = ParseSagaMarkdown("- **Status**: in-progress (soon)\n- **Cumulative Cost**: nothing yet\n- **Strikes**: none\n"); err != nil || s.MaxChapters != 15 || s.CostLimit != 5 || s.Strikes != 0 {
		t.Errorf("without numbers: %+v, %v", s, err)
	}
	if s, err = ParseSagaMarkdown("- **Status**: in-progress (Chapter 99999999999999999999 / 1.5)\n- **Cumulative Cost**: $1e999 / $1e999\n"); err != nil || s.ActiveChapter != 0 || s.MaxChapters != 15 || s.CumulativeCost != 0 || s.CostLimit != 5 {
		t.Errorf("with numbers that are none: %+v, %v", s, err)
	}
}

// Every try that fails makes an error, so they can be counted. Not parallel: the count
// is of the whole process.
func TestALineOfSignsIsNotTriedAtEveryLength(t *testing.T) {
	for _, piece := range []string{"+", "1e", "1.", "inf"} {
		line := "$" + strings.Repeat(piece, 10000)
		if tries := testing.AllocsPerRun(5, func() { numbersIn(line, "$", "/ $") }); tries > 500 {
			t.Errorf("a line of %q: %v allocations", piece, tries)
		}
	}
}
