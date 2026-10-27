package local

import (
	"bytes"
	"strings"
	"sync"
)

// serveLogDefaultLines bounds the tail a panel can show. A server left running
// for hours writes far more than any frame renders; the panel wants the recent
// lines, never the whole stream.
const serveLogDefaultLines = 200

// ServeLog is the bounded tail of a started server's own terminal output. It is
// the io.Writer a managed `ollama serve` writes to, and the source a live side
// panel reads: the server's writes are split into lines, only the most recent
// ones are kept, and every write signals a watcher without ever making the
// server wait on the terminal.
type ServeLog struct {
	mu      sync.Mutex
	limit   int
	lines   []string
	partial strings.Builder
	// changed has room for one pending signal. A watcher that fell behind sees
	// one signal and then a fresh snapshot; the writer never blocks.
	changed chan struct{}
}

// NewServeLog returns a log keeping at most limit lines; a non-positive limit
// is the default bound.
func NewServeLog(limit int) *ServeLog {
	if limit <= 0 {
		limit = serveLogDefaultLines
	}
	return &ServeLog{limit: limit, changed: make(chan struct{}, 1)}
}

// Write buffers p as lines, keeping only the most recent ones. The tail of p
// after the last newline is held for the next write, so a line split across
// two writes renders whole.
func (l *ServeLog) Write(p []byte) (int, error) {
	written := len(p)
	l.mu.Lock()
	for len(p) > 0 {
		index := bytes.IndexByte(p, '\n')
		if index < 0 {
			l.partial.Write(p)
			break
		}
		l.partial.Write(p[:index])
		l.appendLine(l.partial.String())
		l.partial.Reset()
		p = p[index+1:]
	}
	l.mu.Unlock()
	select {
	case l.changed <- struct{}{}:
	default:
	}
	return written, nil
}

// appendLine keeps only the most recent limit lines.
func (l *ServeLog) appendLine(line string) {
	l.lines = append(l.lines, line)
	if len(l.lines) > l.limit {
		l.lines = l.lines[len(l.lines)-l.limit:]
	}
}

// Snapshot copies the kept lines, with any unterminated tail as the last one.
func (l *ServeLog) Snapshot() []string {
	l.mu.Lock()
	defer l.mu.Unlock()
	lines := make([]string, 0, len(l.lines)+1)
	lines = append(lines, l.lines...)
	if l.partial.Len() > 0 {
		lines = append(lines, l.partial.String())
	}
	return lines
}

// Changed receives one signal per write, coalesced: a watcher drains one and
// reads a snapshot, so a server writing in bursts cannot flood the terminal
// with repaints.
func (l *ServeLog) Changed() <-chan struct{} { return l.changed }
