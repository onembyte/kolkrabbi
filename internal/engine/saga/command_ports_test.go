package saga

import (
	"context"
	"errors"
	"strings"
	"testing"
)

// scriptedRunner answers commands from a table and records what it was asked.
type scriptedRunner struct {
	replies map[string]CommandResult
	fail    map[string]error
	asked   []string
}

func (r *scriptedRunner) Run(_ context.Context, command, _ string) (CommandResult, error) {
	r.asked = append(r.asked, command)
	if err := r.fail[command]; err != nil {
		return CommandResult{}, err
	}
	if reply, ok := r.replies[command]; ok {
		return reply, nil
	}
	return CommandResult{}, nil
}

func (r *scriptedRunner) Answer(ctx context.Context, command, dir string) (CommandResult, error) {
	return r.Run(ctx, command, dir)
}

func TestGateRunnerReportsEachGateSeparately(t *testing.T) {
	t.Parallel()
	runner := &scriptedRunner{replies: map[string]CommandResult{
		"go test ./...": {ExitCode: 1, Output: "FAIL", Failure: "exit 1"},
	}}
	gates := []QualityGate{{Name: "vet", Command: "go vet ./..."}, {Name: "test", Command: "go test ./..."}}

	results := NewCommandGateRunner(context.Background(), runner).RunGates("/repo", gates)

	if len(results) != 2 {
		t.Fatalf("got %d results, want one per gate", len(results))
	}
	if !results[0].Passed {
		t.Fatalf("vet reported failed: %+v", results[0])
	}
	// A run that stops at the first failure hides the rest, and the whole
	// point of naming gates separately is knowing which ones are broken.
	if results[1].Passed {
		t.Fatalf("a failing gate reported passed: %+v", results[1])
	}
	if !strings.Contains(results[1].Output, "FAIL") {
		t.Fatalf("the gate output was lost: %+v", results[1])
	}
}

func TestAGateThatCannotRunIsAFailedGateNotAPass(t *testing.T) {
	t.Parallel()
	runner := &scriptedRunner{fail: map[string]error{"go vet ./...": errors.New("no shell")}}

	results := NewCommandGateRunner(context.Background(), runner).RunGates("/repo", []QualityGate{{Name: "vet", Command: "go vet ./..."}})

	if results[0].Passed {
		t.Fatal("a gate that could not run was treated as passing")
	}
	if !strings.Contains(results[0].Output, "no shell") {
		t.Fatalf("the reason was lost: %+v", results[0])
	}
}

func TestGatesStopWhenTheContextIsCancelled(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	runner := &scriptedRunner{}

	results := NewCommandGateRunner(ctx, runner).RunGates("/repo", []QualityGate{
		{Name: "a", Command: "one"}, {Name: "b", Command: "two"},
	})

	// `kolk saga stop` has to mean something while a gate is running.
	if len(runner.asked) != 0 {
		t.Fatalf("ran %v after cancellation", runner.asked)
	}
	if results[0].Passed {
		t.Fatal("a cancelled gate reported passing")
	}
}

func TestCommitReturnsTheShortHash(t *testing.T) {
	t.Parallel()
	runner := &scriptedRunner{replies: map[string]CommandResult{
		"git rev-parse --short HEAD": {Output: "abc1234\n"},
	}}

	commit, err := NewCommandCheckpointer(context.Background(), runner).CommitChapter("/repo", 3, "add the parser", &ChapterMark{})
	if err != nil {
		t.Fatal(err)
	}
	if commit != "abc1234" {
		t.Fatalf("commit = %q", commit)
	}
	joined := strings.Join(runner.asked, " | ")
	if !strings.Contains(joined, "saga(chapter 3): add the parser") {
		t.Fatalf("the commit message did not name the chapter: %s", joined)
	}
}

func TestACommitMessageCannotEscapeItsQuotes(t *testing.T) {
	t.Parallel()
	runner := &scriptedRunner{replies: map[string]CommandResult{
		"git rev-parse --short HEAD": {Output: "abc1234"},
	}}

	// A chapter title is model-written text on a shell command line.
	_, err := NewCommandCheckpointer(context.Background(), runner).CommitChapter("/repo", 1, "it's done'; rm -rf /; echo '", &ChapterMark{})
	if err != nil {
		t.Fatal(err)
	}
	for _, asked := range runner.asked {
		if strings.Contains(asked, "; rm -rf /") && !strings.Contains(asked, `'\''`) {
			t.Fatalf("a title broke out of its quoting: %s", asked)
		}
	}
}

func TestAnEmptyCommitHashIsAnError(t *testing.T) {
	t.Parallel()
	runner := &scriptedRunner{replies: map[string]CommandResult{
		"git rev-parse --short HEAD": {Output: "   "},
	}}

	// Reporting a chapter as committed at revision "" is worse than failing.
	if _, err := NewCommandCheckpointer(context.Background(), runner).CommitChapter("/repo", 1, "t", &ChapterMark{}); err == nil {
		t.Fatal("an empty hash was accepted")
	}
}

func TestHasChangesReadsThePorcelain(t *testing.T) {
	t.Parallel()
	dirty := &scriptedRunner{replies: map[string]CommandResult{
		"git status --porcelain": {Output: " M internal/engine/agent.go\n"},
	}}
	clean := &scriptedRunner{replies: map[string]CommandResult{
		"git status --porcelain": {Output: "\n"},
	}}

	if changed, err := NewCommandCheckpointer(context.Background(), dirty).HasChanges("/repo", nil); err != nil || !changed {
		t.Fatalf("dirty tree: %v %v", changed, err)
	}
	if changed, err := NewCommandCheckpointer(context.Background(), clean).HasChanges("/repo", nil); err != nil || changed {
		t.Fatalf("clean tree: %v %v", changed, err)
	}
}

// A person has to know what stopped a commit. How it ended says nothing.
func TestAFailureIsInTheWordsOfTheCommand(t *testing.T) {
	t.Parallel()
	for hook, want := range map[string]string{
		"echo no tabs, please >&2; exit 1": "saga: commit failed: no tabs, please",
		"echo on the other one; exit 1":    "saga: commit failed: on the other one",
		"exit 1":                           "saga: commit failed: exit status 1",
	} {
		dir := gitRepo(t)
		checkpointer := NewCommandCheckpointer(context.Background(), realRunner{})
		mark, err := checkpointer.MarkChapter(dir)
		if err != nil {
			t.Fatal(err)
		}
		runs(t, dir, "echo by > made.txt; printf '#!/bin/sh\\n"+hook+"\\n' > .git/hooks/pre-commit; chmod +x .git/hooks/pre-commit")
		if _, err := checkpointer.CommitChapter(dir, 1, "one", &mark); err == nil || err.Error() != want {
			t.Errorf("%s: it says %q", hook, err)
		}
	}
	// It goes into SAGA.md, and to the model.
	long := CommandResult{ExitCode: 1, Failure: "exit status 1", Said: "first\n" + strings.Repeat("é a line of many\n", 1000)}
	if why := long.why(); !strings.HasPrefix(why, "first\n") || !strings.HasSuffix(why, " a line of many\n...") || len(why) > 700 {
		t.Errorf("a long one is %d bytes, and is %q", len(why), why)
	}
	if why := (CommandResult{Failure: "cannot run", Said: " \n"}).why(); why != "cannot run" {
		t.Errorf("one that says nothing is %q", why)
	}
}
