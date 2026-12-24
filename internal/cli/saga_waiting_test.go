package cli

import (
	"bufio"
	"context"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/onembyte/kolkrabbi/internal/continuity"
	"github.com/onembyte/kolkrabbi/internal/engine"
	"github.com/onembyte/kolkrabbi/internal/enginetest"
	"github.com/onembyte/kolkrabbi/internal/provider"
	"github.com/onembyte/kolkrabbi/internal/session"
)

// says is a step in which the model answers, and writes one in which it writes a file.
func says(text string) enginetest.Step { return enginetest.Step{Text: text} }

func writes(name string) enginetest.Step {
	call := provider.ToolCall{ID: "c_" + name, Type: "function"}
	call.Function.Name = "write_file"
	call.Function.Arguments = `{"path":"` + name + `","content":"by the chapter\n"}`
	return enginetest.Step{ToolCalls: []provider.ToolCall{call}}
}

var (
	noCredit = enginetest.Step{StatusCode: 402, ErrorBody: `{"error":{"message":"out of credit"}}`}
	refused  = enginetest.Step{StatusCode: 400, ErrorBody: `{"error":{"message":"nope"}}`}
)

// typed is what a person types, a line at a time. One that begins with a dollar sign they do
// in another window, when kolk is done with the line before. At one that says "wait" they do
// nothing until the limit has lifted, and kolk has gone on by itself.
type typed struct {
	lines []string
	sh    func(string) string
	wait  func()
}

func (r *typed) Read(p []byte) (int, error) {
	for len(r.lines) > 0 {
		line := r.lines[0]
		r.lines = r.lines[1:]
		if command, is := strings.CutPrefix(line, "$ "); is {
			r.sh(command)
			continue
		}
		if line == "wait" {
			r.wait()
			continue
		}
		return copy(p, line+"\n"), nil
	}
	return 0, io.EOF
}

// said is what a session says. It is said from two sides when kolk goes on by itself, and
// complete is closed when a chapter is.
type said struct {
	mu       sync.Mutex
	text     strings.Builder
	complete chan struct{}
}

func (s *said) Write(p []byte) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	before := strings.Contains(s.text.String(), "wake complete")
	s.text.Write(p)
	if !before && strings.Contains(s.text.String(), "wake complete") {
		close(s.complete)
	}
	return len(p), nil
}

func (s *said) String() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.text.String()
}

// A model that hits a limit has not failed at the chapter, and a chapter does not begin
// while a request waits. What the person types next must not cost the saga its strikes, nor
// the work that is done.
func TestASagaWhoseModelStops(t *testing.T) {
	const waits = "- **Status**: in-progress (Chapter 1 / 15)"
	for _, c := range []struct {
		name, typed string
		gate        string // the file that the project's gate wants
		steps       []enginetest.Step
		requests    int
		again       int    // the request that a second attempt begins with
		files       string // what is not committed
		commit      string // the files of the last commit
		saga, said  []string
		never       []string
	}{
		{
			name: "a pause", typed: "build the app /saga",
			steps: []enginetest.Step{says("write"), writes("one.txt"), noCredit}, requests: 3,
			files: "?? SAGA.md\n?? one.txt\n", commit: "user.txt\n",
			saga:  []string{waits, "- **Strikes**: 0 / 3", "- **Status**: executing"},
			said:  []string{"paused: mock/model hit its account quota", `saga "build the app": the chapter waits for the limit to lift, and that is no strike.`},
			never: []string{"chapter 1 failed", "to retry."},
		},
		{
			name: "a pause, and two more wakes", typed: "build the app /saga\nbuild the app /saga\ngo on /saga",
			steps: []enginetest.Step{says("write"), writes("one.txt"), noCredit}, requests: 3,
			files: "?? SAGA.md\n?? one.txt\n", commit: "user.txt\n",
			saga:  []string{waits, "- **Strikes**: 0 / 3", "- **Status**: executing"},
			said:  []string{"/resume to retry the waiting turn"},
			never: []string{"taken back", "your note for this wake"},
		},
		{
			name: "a pause that is discarded, and a wake", typed: "build the app /saga\n/resume discard\nbuild the app /saga",
			steps: []enginetest.Step{says("write"), writes("one.txt"), noCredit, writes("two.txt"), says("done"), says("title")}, requests: 6, again: 3,
			files: " M SAGA.md\n", commit: "SAGA.md\ntwo.txt\n",
			saga: []string{"- **Strikes**: 0 / 3", "- **Status**: completed"},
			said: []string{"what the last attempt did was taken back"},
		},
		{
			name: "a failure, and a wake", typed: "build the app /saga\nbuild the app /saga",
			steps: []enginetest.Step{says("write"), writes("one.txt"), refused, writes("two.txt"), says("done"), says("title")}, requests: 6, again: 3,
			files: " M SAGA.md\n", commit: "SAGA.md\ntwo.txt\n",
			saga: []string{"- **Strikes**: 0 / 3", "- **Status**: completed"},
			said: []string{"what the last attempt did was taken back"},
		},
		{
			name: "a failure, and a wake with a note", typed: "build the app /saga\ntry again /saga",
			steps: []enginetest.Step{says("write"), writes("one.txt"), refused, writes("two.txt"), says("done"), says("title")}, requests: 6, again: 3,
			files: " M SAGA.md\n", commit: "SAGA.md\ntwo.txt\n",
			saga:  []string{"- **Strikes**: 0 / 3", "- **Status**: completed"},
			said:  []string{"what the last attempt did was taken back"},
			never: []string{"an unfinished request"},
		},
		{
			name: "a pause while the gates are repaired", typed: "build the app /saga", gate: "two.txt",
			steps: []enginetest.Step{says("write"), writes("one.txt"), says("done"), noCredit}, requests: 4,
			files: "?? SAGA.md\n?? one.txt\n", commit: "Makefile\nuser.txt\n",
			saga:  []string{waits, "- **Strikes**: 0 / 3", "- **Status**: executing"},
			said:  []string{"the chapter waits for the limit to lift, and that is no strike."},
			never: []string{"chapter 1 failed"},
		},
		{
			name: "a repair that failed, and a wake", typed: "build the app /saga\nbuild the app /saga", gate: "two.txt",
			steps:    []enginetest.Step{says("write"), writes("one.txt"), says("done"), refused, writes("two.txt"), says("done"), says("title")},
			requests: 7, again: 4,
			files: " M SAGA.md\n", commit: "SAGA.md\ntwo.txt\n",
			saga: []string{"- **Strikes**: 0 / 3", "- **Status**: completed"},
			said: []string{"chapter 1 failed: saga: quality gates failed"},
		},
		{
			name: "a pause, and /resume", typed: "build the app /saga\n/resume",
			steps: []enginetest.Step{says("write"), writes("one.txt"), noCredit, writes("two.txt"), says("done")}, requests: 5,
			files: " M SAGA.md\n", commit: "SAGA.md\none.txt\ntwo.txt\n",
			saga:  []string{"- **Strikes**: 0 / 3", "- **Status**: completed", "- **Changes**: write\n"},
			said:  []string{"/resume goes on with it", "chapter 1 goes on: write\n", "wake complete at chapter 1"},
			never: []string{"taken back", "error: nothing"},
		},
		{
			name: "a pause, the person's own work, and /resume", typed: "build the app /saga\n$ echo mine > notes.txt; echo mine > user.txt; echo mine >> one.txt\n/resume",
			steps: []enginetest.Step{says("write"), writes("one.txt"), noCredit, writes("two.txt"), says("done")}, requests: 5,
			files: " M SAGA.md\n M user.txt\n?? notes.txt\n?? one.txt\n", commit: "SAGA.md\ntwo.txt\n",
			saga: []string{"- **Status**: completed"},
			said: []string{"you may have changed these while it waited, so they count as yours: one.txt\n"},
		},
		{
			name: "a pause that lifts by itself", typed: "build the app /saga\n$ echo mine > notes.txt\nwait",
			steps: []enginetest.Step{says("write"), writes("one.txt"), noCredit, writes("two.txt"), says("done")}, requests: 5,
			files: " M SAGA.md\n?? notes.txt\n", commit: "SAGA.md\none.txt\ntwo.txt\n",
			saga: []string{"- **Strikes**: 0 / 3", "- **Status**: completed"},
			said: []string{"chapter 1 goes on: write\n", "wake complete at chapter 1"},
		},
		{
			name: "a failure, another request, and /resume", typed: "build the app /saga\nhello\n/resume",
			steps: []enginetest.Step{says("write"), writes("one.txt"), refused, writes("two.txt"), says("done")}, requests: 5,
			files: " M SAGA.md\n", commit: "SAGA.md\none.txt\ntwo.txt\n",
			saga: []string{"- **Status**: completed"},
			said: []string{"an unfinished request is saved; /resume goes on with it"},
		},
		{
			name: "the person's own request, and /resume", typed: "write it\n/resume",
			steps: []enginetest.Step{writes("one.txt"), refused, writes("two.txt"), says("done")}, requests: 4,
			files: "?? one.txt\n?? two.txt\n", commit: "user.txt\n",
			never: []string{"saga"},
		},
		{
			name: "a failure, and /resume", typed: "build the app /saga\n/resume",
			steps: []enginetest.Step{says("write"), writes("one.txt"), refused, writes("two.txt"), says("done")}, requests: 5,
			files: " M SAGA.md\n", commit: "SAGA.md\none.txt\ntwo.txt\n",
			saga: []string{"- **Strikes**: 0 / 3", "- **Status**: completed"},
			said: []string{"/resume goes on with it", "wake complete at chapter 1"},
		},
		{
			name: "a failure each time, until the saga is blocked", typed: "build the app /saga\n/resume\n/resume\n/resume\nhello",
			steps: []enginetest.Step{says("write"), writes("one.txt"), refused, refused, refused, says("hello")}, requests: 7,
			files: "?? SAGA.md\n?? one.txt\n", commit: "user.txt\n",
			saga: []string{"- **Strikes**: 3 / 3", "- **Status**: blocked"},
			said: []string{"Nothing takes it back: this saga makes no other attempt", "nothing is paused"},
		},
		{
			name: "two pauses, and /resume each time", typed: "build the app /saga\n/resume\n/resume",
			steps: []enginetest.Step{says("write"), writes("one.txt"), noCredit, writes("two.txt"), noCredit, writes("three.txt"), says("done")}, requests: 7,
			files: " M SAGA.md\n", commit: "SAGA.md\none.txt\nthree.txt\ntwo.txt\n",
			saga: []string{"- **Strikes**: 0 / 3", "- **Status**: completed"},
		},
		{
			name: "a pause while the gates are repaired, and /resume", typed: "build the app /saga\n/resume", gate: "two.txt",
			steps: []enginetest.Step{says("write"), writes("one.txt"), says("done"), noCredit, writes("two.txt"), says("done"), says("title")}, requests: 7,
			files: " M SAGA.md\n", commit: "SAGA.md\none.txt\ntwo.txt\n",
			saga: []string{"- **Strikes**: 0 / 3", "- **Status**: completed", "- **Changes**: write\n"},
		},
		{
			name: "a repair that goes on and is no use", typed: "build the app /saga\n/resume", gate: "three.txt",
			steps: []enginetest.Step{says("write"), writes("one.txt"), says("done"), noCredit, writes("two.txt"), says("done"), says("title"), writes("three.txt")}, requests: 7,
			files: "?? SAGA.md\n", commit: "Makefile\nuser.txt\n",
			saga: []string{"- **Strikes**: 1 / 3", "- **Status**: failed"},
		},
		{
			name: "a repair that failed, and /resume", typed: "build the app /saga\n/resume\nhello", gate: "two.txt",
			steps: []enginetest.Step{says("write"), writes("one.txt"), says("done"), refused, says("hello"), says("title")}, requests: 6,
			files: "?? SAGA.md\n", commit: "Makefile\nuser.txt\n",
			saga: []string{"- **Strikes**: 1 / 3", "- **Status**: failed"},
			said: []string{"the saved request was for an attempt that this saga no longer waits for, so it is dropped. Its work stays in your files. Include /saga in your next request to go on with the saga"},
		},
		{
			name: "a pause, no saga any more, and /resume", typed: "build the app /saga\n$ rm SAGA.md\n/resume\nhello",
			steps: []enginetest.Step{says("write"), writes("one.txt"), noCredit, says("hello")}, requests: 5,
			files: "?? one.txt\n", commit: "user.txt\n",
			said: []string{"so it is dropped"},
		},
		{
			name: "a pause, a saga that is done, and /resume", typed: "build the app /saga\n$ sed -i.bak '1,/Status/s/^- [*][*]Status[*][*]: .*/- **Status**: completed/' SAGA.md; rm SAGA.md.bak\n/resume",
			steps: []enginetest.Step{says("write"), writes("one.txt"), noCredit}, requests: 3,
			files: "?? SAGA.md\n?? one.txt\n", commit: "user.txt\n",
			saga: []string{"- **Status**: completed"},
			said: []string{"so it is dropped"},
		},
		{
			name: "a pause, a merge, and /resume twice", typed: "build the app /saga\n$ git rev-parse HEAD > .git/MERGE_HEAD\n/resume\n$ rm .git/MERGE_HEAD\n/resume",
			steps: []enginetest.Step{says("write"), writes("one.txt"), noCredit, writes("two.txt"), says("done")}, requests: 5,
			files: " M SAGA.md\n", commit: "SAGA.md\none.txt\ntwo.txt\n",
			saga: []string{"- **Strikes**: 0 / 3", "- **Status**: completed"},
			said: []string{"a merge is under way"},
		},
		{
			name: "a pause, and too little money, and /resume", typed: "build the app /saga\n$ sed -i.bak 's/0.00 . .5.00 limit/9.00 \\/ $5.00 limit/' SAGA.md; rm SAGA.md.bak\n/resume\nhello",
			steps: []enginetest.Step{says("write"), writes("one.txt"), noCredit, says("hello")}, requests: 5,
			files: "?? SAGA.md\n?? one.txt\n", commit: "user.txt\n",
			saga: []string{"- **Status**: executing"},
		},
		{
			name: "the person's own request, that failed", typed: "write it\nbuild the app /saga",
			steps: []enginetest.Step{writes("one.txt"), refused}, requests: 2,
			files: "?? one.txt\n", commit: "user.txt\n",
			said: []string{"an unfinished request is saved; /resume goes on with it, and /resume discard drops it"},
		},
		{
			name: "the person's own request, that waits", typed: "write it\nbuild the app /saga",
			steps: []enginetest.Step{writes("one.txt"), noCredit}, requests: 2,
			files: "?? one.txt\n", commit: "user.txt\n",
			said: []string{"saga: paused: mock/model hit its account quota"},
		},
	} {
		isolateHome(t)
		root := t.TempDir()
		t.Chdir(root)
		sh := func(command string) string {
			out, err := exec.Command("sh", "-c", command).CombinedOutput()
			if err != nil {
				t.Fatalf("%s: %v: %s", command, err, out)
			}
			return string(out)
		}
		if c.gate != "" {
			if err := os.WriteFile("Makefile", []byte("test:\n\t@test -f "+c.gate+"\n"), 0o600); err != nil {
				t.Fatal(err)
			}
		}
		sh("git init -q . && git config user.name Test && git config user.email test@example.invalid && echo one > user.txt && git add . && git commit -qm one")
		srv := enginetest.New(c.steps...)
		out := said{complete: make(chan struct{})}
		a := &app{stdout: &out, stderr: &out}
		ag := engine.New(engine.Options{
			Client: provider.NewCompatibleClient(srv.URL), Model: "mock/model", Mode: engine.ModeCode, Root: root,
			Sess: session.New(t.TempDir(), "mock/model"), Permission: engine.PermissionFullAuto, Out: &out,
		})
		lifted := make(chan struct{})
		ag.ProbeLimit = func(context.Context, continuity.Pause) (bool, error) { return true, nil }
		ag.ResumeWait = func(ctx context.Context, _ time.Duration) error {
			select {
			case <-lifted:
				return nil
			case <-ctx.Done():
				return ctx.Err()
			}
		}
		a.in = bufio.NewReader(&typed{lines: strings.Split(c.typed+"\n/exit", "\n"), sh: sh, wait: func() {
			close(lifted)
			select {
			case <-out.complete:
			case <-time.After(30 * time.Second):
				t.Errorf("%s: kolk does not go on by itself", c.name)
			}
		}})
		if err := a.repl(context.Background(), ag); err != nil {
			t.Fatalf("%s: repl returned %v\n%s", c.name, err, out.String())
		}
		ag.Close()
		srv.Close()

		if got := len(srv.Requests); got != c.requests {
			t.Errorf("%s: the model was asked %d times, not %d\n%s", c.name, got, c.requests, out.String())
		}
		if got := sh("git status --porcelain -uall"); got != c.files {
			t.Errorf("%s: not committed is %q", c.name, got)
		}
		if got := sh("git show --format= --name-only"); got != c.commit {
			t.Errorf("%s: the last commit has %q", c.name, got)
		}
		body, err := os.ReadFile(filepath.Join(root, "SAGA.md"))
		if (err == nil) != (c.saga != nil) {
			t.Errorf("%s: the saga is %q, %v", c.name, body, err)
		}
		for _, want := range c.saga {
			if !strings.Contains(string(body), want) {
				t.Errorf("%s: %q is not in the saga\n%s", c.name, want, body)
			}
		}
		for _, want := range c.said {
			if !strings.Contains(out.String(), want) {
				t.Errorf("%s: it does not say %q\n%s", c.name, want, out.String())
			}
		}
		for _, not := range c.never {
			if strings.Contains(out.String(), not) {
				t.Errorf("%s: it says %q\n%s", c.name, not, out.String())
			}
		}
		if c.again > 0 {
			// The files are gone, so the model is not told to go on where it was.
			asked := srv.Requests[c.again]
			last := asked[len(asked)-1]
			if last.Role != "user" || !strings.HasPrefix(last.Content, "You are working one chapter") || !strings.Contains(last.Content, "An earlier attempt at this chapter did not succeed") {
				t.Errorf("%s: the second attempt begins with %s: %q", c.name, last.Role, last.Content)
			}
		}
	}
}
