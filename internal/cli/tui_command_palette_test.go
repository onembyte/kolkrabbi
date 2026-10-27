package cli

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/onembyte/kolkrabbi/internal/engine"
	"github.com/onembyte/kolkrabbi/internal/session"
)

// The blank-Enter command palette in a real session: Enter on the empty idle
// composer opens the palette, choosing a row only drafts the command, and the
// draft submits on its own Enter like any typed line.

type paletteFrames struct {
	mu sync.Mutex
	bytes.Buffer
	opened, drafted    chan struct{}
	openOnce, doneOnce sync.Once
}

func (w *paletteFrames) Write(p []byte) (int, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	n, err := w.Buffer.Write(p)
	frame := string(p)
	if strings.Contains(frame, "choose commands") {
		w.openOnce.Do(func() { close(w.opened) })
	} else if strings.Contains(frame, "/exit") && !strings.Contains(frame, "choose commands") {
		// The composer holds /exit with the palette gone: a draft, not a
		// submitted line — the palette's own rows all carry "choose commands"
		// in the same frame.
		w.doneOnce.Do(func() { close(w.drafted) })
	}
	return n, err
}

func TestTUIBlankEnterOpensTheCommandPaletteAndDraftsOnly(t *testing.T) {
	isolateHome(t)
	input, writer, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer input.Close()
	defer writer.Close()
	output := &paletteFrames{opened: make(chan struct{}), drafted: make(chan struct{})}
	a := &app{stdout: output, stderr: output, terminalInput: input, terminalOutput: os.Stdout,
		enterRaw:     func(*os.File) (func() error, error) { return func() error { return nil }, nil },
		terminalSize: func(*os.File) (int, int) { return 100, 24 }}
	ag := engine.New(engine.Options{Model: "mock/model", Mode: engine.ModeCode, Effort: "medium", Sess: session.New(t.TempDir(), "mock/model"), Out: output})
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	result := make(chan error, 1)
	go func() {
		// A blank Enter on the idle composer: the palette, not a no-op.
		if _, err := writer.Write([]byte("\r")); err != nil {
			result <- err
			return
		}
		select {
		case <-output.opened:
		case <-ctx.Done():
			result <- fmt.Errorf("the command palette did not open on blank Enter")
			return
		}
		// Choose exit: the row must land in the composer and stop there.
		if _, err := writer.Write([]byte("exit\r")); err != nil {
			result <- err
			return
		}
		select {
		case <-output.drafted:
		case <-ctx.Done():
			result <- fmt.Errorf("the chosen command never reached the composer draft")
			return
		}
		// The session is still running — choosing drafted, nothing executed.
		// The second Enter submits the draft like any typed line; /exit then
		// ends the session for real, which is what lets tuiRepl return.
		_, err := writer.Write([]byte("\r"))
		result <- err
	}()
	replErr := a.tuiRepl(ctx, ag)
	if err := <-result; err != nil {
		t.Fatal(err)
	}
	if replErr != nil {
		t.Fatal(replErr)
	}
	if !strings.Contains(output.String(), "choose commands") {
		t.Fatal("no palette frame was ever rendered")
	}
}
