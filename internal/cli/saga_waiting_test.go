package cli

import (
	"bufio"
	"bytes"
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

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
		git := func(command string) string {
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
		git("git init -q . && git config user.name Test && git config user.email test@example.invalid && echo one > user.txt && git add . && git commit -qm one")
		srv := enginetest.New(c.steps...)
		var out bytes.Buffer
		a := &app{stdout: &out, stderr: &out, in: bufio.NewReader(strings.NewReader(c.typed + "\n/exit\n"))}
		ag := engine.New(engine.Options{
			Client: provider.NewCompatibleClient(srv.URL), Model: "mock/model", Mode: engine.ModeCode, Root: root,
			Sess: session.New(t.TempDir(), "mock/model"), Permission: engine.PermissionFullAuto, Out: &out,
		})
		if err := a.repl(context.Background(), ag); err != nil {
			t.Fatalf("%s: repl returned %v\n%s", c.name, err, out.String())
		}
		ag.Close()
		srv.Close()

		if got := len(srv.Requests); got != c.requests {
			t.Errorf("%s: the model was asked %d times, not %d\n%s", c.name, got, c.requests, out.String())
		}
		if got := git("git status --porcelain -uall"); got != c.files {
			t.Errorf("%s: not committed is %q", c.name, got)
		}
		if got := git("git show --format= --name-only"); got != c.commit {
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
