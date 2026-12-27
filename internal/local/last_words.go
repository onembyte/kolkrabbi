package local

import (
	"bytes"
	"strings"
	"sync"
	"unicode"
)

// maxWords is how much of one line a person is told, in letters. A line is kept up to four
// times that in bytes, which is the most that a letter can take.
const maxWords = 300

// lastWords listens to a server that is starting, for why it did not: the first line in which it
// calls something an error, because what follows is often a trace, and else the last line.
type lastWords struct {
	mu                  sync.Mutex
	line, reason, spoke []byte
}

// Write never fails, so that a server's output goes on to whoever else reads it.
func (w *lastWords) Write(p []byte) (int, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	for rest := p; len(rest) > 0; {
		text, after, ended := bytes.Cut(rest, []byte("\n"))
		w.line = append(w.line, text[:min(len(text), 4*maxWords-len(w.line))]...)
		if ended {
			w.take()
		}
		rest = after
	}
	return len(p), nil
}

// take ends the line that is being written.
func (w *lastWords) take() {
	if isReason(w.line) && w.reason == nil {
		w.reason = bytes.Clone(w.line)
	}
	if len(bytes.TrimSpace(w.line)) > 0 {
		w.spoke = append(w.spoke[:0], w.line...)
	}
	w.line = w.line[:0]
}

// isReason knows the words with which Ollama, and the Go that it is written in, end.
func isReason(line []byte) bool {
	for _, word := range []string{"Error:", "panic:", "fatal error:"} {
		if bytes.HasPrefix(line, []byte(word)) {
			return true
		}
	}
	return false
}

// said returns what the server called an error, or "", and the last that it said at all.
func (w *lastWords) said() (reason, last string) {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.take()
	return shownLine(w.reason), shownLine(w.spoke)
}

// shownLine is a line of a program's output that can stand in a message: a terminal finds no
// codes in it, and it is not longer than maxWords.
func shownLine(line []byte) string {
	text := strings.Join(strings.Fields(strings.Map(func(r rune) rune {
		if unicode.IsControl(r) && !unicode.IsSpace(r) {
			return -1
		}
		return r
	}, string(line))), " ")
	if letters := []rune(text); len(letters) > maxWords {
		return string(letters[:maxWords]) + "…"
	}
	return text
}
