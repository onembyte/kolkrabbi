package engine

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"slices"
	"strings"
	"testing"

	"github.com/onembyte/kolkrabbi/internal/engine/subagent"
	"github.com/onembyte/kolkrabbi/internal/provider"
)

const startsOllama = "waiting for Ollama to start"

// slowRoute has to wait for its server before it can ask the model.
type slowRoute struct{ then func() }

func (r slowRoute) StreamChat(context.Context, string, []provider.Message, []provider.Tool, func(string)) (provider.Message, provider.Meta, error) {
	return provider.Message{}, provider.Meta{}, fmt.Errorf("the engine did not ask to be told of the wait")
}

func (r slowRoute) StreamChatObserved(_ context.Context, model string, _ []provider.Message, _ []provider.Tool, onToken func(string), observe func(provider.ProgressEvent)) (provider.Message, provider.Meta, error) {
	observe(provider.ProgressEvent{Kind: provider.ProgressWaiting, Detail: startsOllama})
	observe(provider.ProgressEvent{Kind: provider.ProgressWaiting})
	if r.then != nil {
		r.then()
	}
	onToken("the answer")
	return provider.Message{Role: "assistant", Content: "the answer"}, provider.Meta{Model: model}, nil
}

// While a message waits for Ollama, the activity line says so. When that is over it does not say it
// any more: from then on the model has the message.
func TestTheActivityLineSaysWhatAMessageWaitsFor(t *testing.T) {
	t.Parallel()
	for _, mode := range []string{ModeChat, ModeCode} {
		work, out := &detailWork{}, &bytes.Buffer{}
		var before []string
		route := slowRoute{then: func() { before = slices.Clone(work.steps) }}
		a := New(Options{Routes: map[string]ChatBackend{"ollama": route}, Model: "ollama/qwen", Mode: mode, Work: work, Out: out, Root: t.TempDir()})
		if err := a.RunTurn(context.Background(), "hello"); err != nil {
			t.Fatal(err)
		}
		if !slices.Equal(before, []string{startsOllama, ""}) {
			t.Errorf("%s: the line said %q before the answer", mode, before)
		}
		if strings.Contains(out.String(), "waiting") {
			t.Errorf("%s: it is in the conversation as well: %q", mode, out)
		}
	}
}

// A plain session and a one-line run have no such line. They say it once, above the answer.
func TestWithoutAnActivityLineTheWaitIsSaidAboveTheAnswer(t *testing.T) {
	t.Parallel()
	out := &bytes.Buffer{}
	a := New(Options{Routes: map[string]ChatBackend{"ollama": slowRoute{}}, Model: "ollama/qwen", Mode: ModeCode, Out: out, Root: t.TempDir()})
	if err := a.RunTurn(context.Background(), "hello"); err != nil {
		t.Fatal(err)
	}
	wait, answer := strings.Index(out.String(), startsOllama+"\n"), strings.Index(out.String(), "the answer")
	if wait != 0 || answer < wait || strings.Count(out.String(), "waiting") != 1 {
		t.Errorf("said %q", out)
	}
}

// Planning and joining the answers are asked in the same way, and the run's record has it too.
func TestAPlannerThatWaitsSaysSo(t *testing.T) {
	t.Parallel()
	b, work := newTestBus(t), &detailWork{}
	a := &Agent{Options: Options{Routes: map[string]ChatBackend{"ollama": slowRoute{}}, Mode: ModeAgent, Bus: b, Work: work, Out: io.Discard}}
	a.lastTurnID = "t_01ARYZ6S41TSV4RRFFQ69G5FAW"
	a.resetMainWork()
	if _, _, err := a.streamChatObserved(context.Background(), activityPlanning, "ollama/qwen", nil, nil, func(string) {}, a.mainProviderProgress("ollama/qwen", EffortHigh)); err != nil {
		t.Fatal(err)
	}
	if n := len(work.steps); n == 0 || work.steps[0] != startsOllama || work.steps[n-1] != "" {
		t.Errorf("the line said %q", work.steps)
	}
	var steps []string
	for _, event := range mainWorkEvents(t, b) {
		steps = append(steps, event.Step)
	}
	if !slices.Equal(steps, []string{startsOllama, "waiting for the model"}) {
		t.Errorf("the record has %q", steps)
	}
	out := &bytes.Buffer{}
	plain := &Agent{Options: Options{Routes: a.Routes, Mode: ModeAgent, Out: out}}
	if _, _, err := plain.streamChatObserved(context.Background(), activityPlanning, "ollama/qwen", nil, nil, func(string) {}, plain.mainProviderProgress("ollama/qwen", EffortHigh)); err != nil || out.String() != startsOllama+"\n" {
		t.Errorf("a plain session said %q, %v", out, err)
	}
}

// A subagent has a row of its own.
func TestASubagentThatWaitsSaysSo(t *testing.T) {
	t.Parallel()
	a := &Agent{Options: Options{Mode: ModeAgent, Out: io.Discard, Permission: PermissionFullAuto, Root: t.TempDir(),
		SubagentBackend: func(context.Context, string, string, string, SubagentCapabilities) (ChatBackend, error) {
			return slowRoute{}, nil
		}}}
	a.lastTurnID = "t_01ARYZ6S41TSV4RRFFQ69G5FAW"
	var seen statusRecorder
	a.Subagents = seen.record
	if _, err := a.runTasks(context.Background(), "inspect", []Task{{Title: "first", Kind: KindResearch, Model: "ollama/qwen"}}); err != nil {
		t.Fatal(err)
	}
	assertStatusStep(t, seen.task(1), subagent.Working, startsOllama)
	assertStatusStep(t, seen.task(1), subagent.Working, "waiting for the model")
}
