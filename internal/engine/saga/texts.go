package saga

import (
	"fmt"
	"strings"
	"unicode/utf8"
)

// SAGA.md is a page for people, and what the next wake knows. A line of it begins with what it
// is. The goal and what a gate said can have lines that begin the same way, so what follows
// their first line stands four spaces in, and is never read as anything else.

const textIndent = "    "

// textLines is a text as it is in SAGA.md.
func textLines(text string) string {
	lines := strings.Split(text, "\n")
	for i := 1; i < len(lines); i++ {
		if strings.TrimSpace(lines[i]) == "" {
			lines[i] = "" // some projects refuse a commit with spaces at the end of a line
		} else {
			lines[i] = textIndent + lines[i]
		}
	}
	return strings.Join(lines, "\n")
}

// textReader puts a text together again. To is nil where none is being read.
type textReader struct {
	to    *string
	lines []string
	blank int // empty lines at the end, which are of the text when more of it follows
}

// begin takes the first line of a text.
func (r *textReader) begin(to *string, line string) {
	r.end()
	r.to, r.lines = to, []string{strings.TrimSpace(line)}
}

func (r *textReader) end() {
	if r.to != nil {
		*r.to = strings.Join(r.lines[:len(r.lines)-r.blank], "\n")
	}
	*r = textReader{}
}

// goesOn reports whether a line belongs to the text, and takes it. Up to 1.3.7 the lines were
// not set in, so one that is nothing of the saga's own does too.
func (r *textReader) goesOn(line string) bool {
	if r.to == nil {
		return false
	}
	if strings.TrimSpace(line) == "" {
		r.lines, r.blank = append(r.lines, ""), r.blank+1
		return true
	}
	if isSagas(line) {
		r.end()
		return false
	}
	for range len(textIndent) {
		line = strings.TrimPrefix(line, " ")
	}
	r.lines, r.blank = append(r.lines, line), 0
	return true
}

// isSagas reports whether a line is a heading or a field of SAGA.md.
func isSagas(line string) bool {
	for _, is := range []string{"# SAGA:", "- **", "### Chapter ", "## " + sectionCriteria, "## " + sectionChapters, "## " + sectionRisks} {
		if strings.HasPrefix(line, is) {
			return true
		}
	}
	return false
}

// maxGateOutput is how much of what a gate said a model reads, in bytes, and SAGA.md keeps.
const maxGateOutput = 12000

// shortened leaves out the middle of a long output, by whole lines where it has them. How it
// begins says what does not build, and how it ends which tests fail.
func shortened(output string) string {
	output = strings.TrimSpace(output)
	if len(output) <= maxGateOutput {
		return output
	}
	first, last := output[:maxGateOutput/3], output[len(output)-maxGateOutput*2/3:]
	if i := strings.LastIndexByte(first, '\n'); i > len(first)/2 {
		first = first[:i]
	}
	if i := strings.IndexByte(last, '\n'); i >= 0 && i < len(last)/2 {
		last = last[i+1:]
	}
	for len(first) > 0 && !utf8.RuneStart(output[len(first)]) {
		first = first[:len(first)-1]
	}
	for len(last) > 0 && !utf8.RuneStart(last[0]) {
		last = last[1:]
	}
	return fmt.Sprintf("%s\n... %d bytes are left out here ...\n%s", first, len(output)-len(first)-len(last), last)
}
