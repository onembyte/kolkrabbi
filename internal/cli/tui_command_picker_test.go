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
	"github.com/onembyte/kolkrabbi/internal/tui"
)

type commandPickerFrames struct {
	mu sync.Mutex
	bytes.Buffer
	opened, applied     chan struct{}
	openOnce, applyOnce sync.Once
	sawPicker           bool
}

type draftPickerFrames struct {
	mu sync.Mutex
	bytes.Buffer
	opened, inserted     chan struct{}
	openOnce, insertOnce sync.Once
	sawPicker            bool
}

func (w *draftPickerFrames) Write(p []byte) (int, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	n, err := w.Buffer.Write(p)
	frame := string(p)
	if strings.Contains(frame, "choose localia") {
		w.sawPicker = true
		w.openOnce.Do(func() { close(w.opened) })
	} else if w.sawPicker && strings.Contains(frame, "/localia pull ") && strings.Contains(frame, "state ready") {
		w.insertOnce.Do(func() { close(w.inserted) })
	}
	return n, err
}

func TestTUICommandMenuInsertsDraftWithoutRunningIt(t *testing.T) {
	isolateHome(t)
	input, writer, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer input.Close()
	defer writer.Close()
	output := &draftPickerFrames{opened: make(chan struct{}), inserted: make(chan struct{})}
	a := &app{stdout: output, stderr: output, terminalInput: input, terminalOutput: os.Stdout,
		enterRaw:     func(*os.File) (func() error, error) { return func() error { return nil }, nil },
		terminalSize: func(*os.File) (int, int) { return 100, 24 }}
	ag := engine.New(engine.Options{Model: "mock/model", Mode: engine.ModeCode, Effort: "medium", Sess: session.New(t.TempDir(), "mock/model"), Out: output})
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	result := make(chan error, 1)
	go func() {
		if _, err := writer.Write([]byte("/localia\r")); err != nil {
			result <- err
			return
		}
		select {
		case <-output.opened:
		case <-ctx.Done():
			result <- fmt.Errorf("localia menu did not open")
			return
		}
		if _, err := writer.Write([]byte("pull\r")); err != nil {
			result <- err
			return
		}
		select {
		case <-output.inserted:
		case <-ctx.Done():
			result <- fmt.Errorf("pull draft did not appear")
			return
		}
		_, err := writer.Write([]byte("\x03/exit\r"))
		result <- err
	}()
	replErr := a.tuiRepl(ctx, ag)
	if err := <-result; err != nil {
		t.Fatal(err)
	}
	if replErr != nil {
		t.Fatal(replErr)
	}
	if strings.Contains(output.String(), "pulling ") {
		t.Fatal("selecting a draft started a pull")
	}
}

func TestFixedChoiceCommandsOfferTheirChoicesAndKeepCurrent(t *testing.T) {
	t.Parallel()
	ag := engine.New(engine.Options{Mode: engine.ModeCode, Effort: "medium", Permission: engine.PermissionAsk})
	for command, current := range map[string]string{"/mode": "code", "/effort": "medium", "/permissions": "ask", "/sandbox": "off", "/theme": tui.ActiveTheme()} {
		t.Run(command, func(t *testing.T) {
			answer, shown := tuiCommandPickerCommand(context.Background(), func(_ context.Context, rows []tui.ModelPickEntry) (string, bool) {
				if len(rows) < 2 {
					t.Fatalf("%s has too few choices", command)
				}
				for _, row := range rows {
					if row.ID == current {
						if !row.Current || row.Command != command+" "+current {
							t.Fatalf("current row = %+v", row)
						}
						return row.Command, true
					}
				}
				t.Fatalf("%s has no current %s", command, current)
				return "", false
			}, ag, command)
			if !shown || answer != command+" "+current {
				t.Fatalf("%s: shown=%v answer=%q", command, shown, answer)
			}
		})
	}
}

func TestCommandPickerCancellationAndExplicitArguments(t *testing.T) {
	t.Parallel()
	ag := engine.New(engine.Options{Mode: engine.ModeCode})
	answer, shown := tuiCommandPickerCommand(context.Background(), func(context.Context, []tui.ModelPickEntry) (string, bool) { return "", false }, ag, "/mode")
	if !shown || answer != "" || ag.Mode != engine.ModeCode {
		t.Fatal("cancel changed the session")
	}
	for _, prompt := range []string{"/mode chat", "/permissions ask", "/sandbox off", "/theme nord", "/update", "/exit"} {
		if _, shown := tuiCommandPickerCommand(context.Background(), func(context.Context, []tui.ModelPickEntry) (string, bool) {
			t.Fatal("explicit or unrelated command opened the picker")
			return "", false
		}, ag, prompt); shown {
			t.Fatalf("%s was intercepted", prompt)
		}
	}
}

func TestCommandMenusOfferActionsAndDrafts(t *testing.T) {
	t.Parallel()
	ag := engine.New(engine.Options{Mode: engine.ModeCode})
	for _, tc := range []struct{ prompt, id, command, draft string }{
		{"/models", "refresh", "/models --refresh", ""},
		{"/pmodels", "refresh", "/pmodels-refresh", ""},
		{"/localia", "pull", "", "/localia pull "},
		{"/mcp", "remove", "", "/mcp rm "},
		{"/plans", "login", "", "/plans login "},
		{"/devices", "revoke", "", "/devices revoke "},
		{"/key", "why", "/key --why", ""},
	} {
		t.Run(tc.prompt, func(t *testing.T) {
			_, shown := tuiCommandPickerCommand(context.Background(), func(_ context.Context, rows []tui.ModelPickEntry) (string, bool) {
				for _, row := range rows {
					if row.ID == tc.id {
						if row.Command != tc.command || row.Draft != tc.draft {
							t.Fatalf("row = %+v", row)
						}
						return "", false
					}
				}
				t.Fatalf("%s missing %s", tc.prompt, tc.id)
				return "", false
			}, ag, tc.prompt)
			if !shown {
				t.Fatalf("%s did not open a menu", tc.prompt)
			}
		})
	}
}

func TestCommandMenusHaveOnlyExplicitActionsOrArgumentDrafts(t *testing.T) {
	t.Parallel()
	for _, prompt := range []string{"/models", "/pmodels", "/plans", "/plogin", "/localia", "/mcp", "/devices", "/key", "/stats", "/version", "/dash", "/rate", "/compact", "/plan", "/undo", "/resume", "/continue", "/remember", "/diff"} {
		rows := tuiCommandMenu(prompt)
		if len(rows) == 0 {
			t.Fatalf("%s has no menu", prompt)
		}
		for _, row := range rows {
			if (row.Command == "") == (row.Draft == "") || row.Name == "" || row.PickerTitle != strings.TrimPrefix(prompt, "/") {
				t.Fatalf("%s ambiguous row: %+v", prompt, row)
			}
			if row.Draft != "" && !strings.HasSuffix(row.Draft, " ") {
				t.Fatalf("%s incomplete draft: %+v", prompt, row)
			}
		}
	}
}

func (w *commandPickerFrames) Write(p []byte) (int, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	n, err := w.Buffer.Write(p)
	frame := string(p)
	if strings.Contains(frame, "choose mode") {
		w.sawPicker = true
		w.openOnce.Do(func() { close(w.opened) })
	} else if w.sawPicker && strings.Contains(frame, "mode: chat") && strings.Contains(frame, "state ready") {
		w.applyOnce.Do(func() { close(w.applied) })
	}
	return n, err
}

func TestTUIModeCommandUsesSearchablePicker(t *testing.T) {
	isolateHome(t)
	input, writer, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer input.Close()
	defer writer.Close()
	output := &commandPickerFrames{opened: make(chan struct{}), applied: make(chan struct{})}
	a := &app{stdout: output, stderr: output, terminalInput: input, terminalOutput: os.Stdout,
		enterRaw:     func(*os.File) (func() error, error) { return func() error { return nil }, nil },
		terminalSize: func(*os.File) (int, int) { return 100, 24 }}
	ag := engine.New(engine.Options{Model: "mock/model", Mode: engine.ModeCode, Effort: "medium", Sess: session.New(t.TempDir(), "mock/model"), Out: output})
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	result := make(chan error, 1)
	go func() {
		if _, err := writer.Write([]byte("/mode\r")); err != nil {
			result <- err
			return
		}
		select {
		case <-output.opened:
		case <-ctx.Done():
			result <- fmt.Errorf("/mode picker did not open")
			return
		}
		if _, err := writer.Write([]byte("chat\r")); err != nil {
			result <- err
			return
		}
		select {
		case <-output.applied:
		case <-ctx.Done():
			result <- fmt.Errorf("mode did not apply")
			return
		}
		_, err := writer.Write([]byte("/exit\r"))
		result <- err
	}()
	replErr := a.tuiRepl(ctx, ag)
	if err := <-result; err != nil {
		t.Fatal(err)
	}
	if replErr != nil {
		t.Fatal(replErr)
	}
	if ag.Mode != engine.ModeChat {
		t.Fatalf("mode = %s", ag.Mode)
	}
}
