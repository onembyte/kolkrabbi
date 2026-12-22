package engine

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"sync"
	"testing"

	"github.com/onembyte/kolkrabbi/internal/engine/subagent"
	"github.com/onembyte/kolkrabbi/internal/enginetest"
	"github.com/onembyte/kolkrabbi/protocol"
)

// A cheaper rung that will not spawn must not lose the task. The work still
// needs doing, and the model the user selected can always do it.
func TestARungThatWillNotStartFallsBackToTheModelTheUserChose(t *testing.T) {
	t.Parallel()
	srv := enginetest.New(enginetest.Step{Text: "done"})
	defer srv.Close()
	agent, _, _, _ := newTestAgentInternal(t, srv, ModeAgent)
	agent.SetSessionModel("claude-sonnet")

	var opened []string
	agent.Root = t.TempDir()
	agent.SubagentBackend = func(_ context.Context, model, _, _ string, _ SubagentCapabilities) (ChatBackend, error) {
		opened = append(opened, model)
		if model == "claude-haiku" {
			return nil, errors.New("no such vendor process")
		}
		return &openedBackend{model: model, inner: agent.sessionBackend()}, nil
	}

	outcomes, err := agent.runTasks(context.Background(), "one thing",
		[]Task{{Title: "commit", Kind: KindResearch, Model: "claude-haiku"}})
	if err != nil {
		t.Fatalf("runTasks: %v", err)
	}
	if len(outcomes) != 1 || outcomes[0].Status == statusFailed {
		t.Errorf("the task failed instead of falling back: %+v", outcomes)
	}
	if len(opened) != 2 || opened[1] != "claude-sonnet" {
		t.Errorf("providers opened = %v, want the cheap rung then the ceiling", opened)
	}
}

// Silently running on a more expensive model is the exact surprise this whole
// feature exists to prevent — even when the direction is "up to what you
// already chose".
func TestTheFallbackToTheCeilingIsAnnouncedNotSilent(t *testing.T) {
	t.Parallel()
	srv := enginetest.New(enginetest.Step{Text: "done"})
	defer srv.Close()
	agent, out, _, _ := newTestAgentInternal(t, srv, ModeAgent)
	agent.SetSessionModel("claude-sonnet")
	agent.Root = t.TempDir()
	agent.SubagentBackend = func(_ context.Context, model, _, _ string, _ SubagentCapabilities) (ChatBackend, error) {
		if model == "claude-haiku" {
			return nil, errors.New("no such vendor process")
		}
		return &openedBackend{model: model, inner: agent.sessionBackend()}, nil
	}

	_, _ = agent.runTasks(context.Background(), "one thing",
		[]Task{{Title: "commit", Kind: KindResearch, Model: "claude-haiku"}})

	said := out.String()
	if !strings.Contains(said, "claude-haiku") || !strings.Contains(said, "claude-sonnet") {
		t.Errorf("the fallback did not name both models:\n%s", said)
	}
}

// Parallel workers must not write to the parent's transcript: even a one-line
// warning can race with scheduler milestones. Keep the warning with its child
// report; the live route callback still announces the transition immediately.
func TestParallelFallbackNoticeStaysInTheChildReport(t *testing.T) {
	t.Parallel()
	for _, live := range []bool{false, true} {
		name := "transcript"
		if live {
			name = "live"
		}
		t.Run(name, func(t *testing.T) {
			srv := enginetest.New(enginetest.Step{Text: "done"})
			defer srv.Close()
			a, parent, _, _ := newTestAgentInternal(t, srv, ModeAgent)
			a.SetSessionModel("claude-sonnet")
			a.MaxConcurrentTasks = 2
			a.Root = t.TempDir()
			var routes []subagent.Status
			if live {
				a.Subagents = func(status subagent.Status) { routes = append(routes, status) }
			}
			a.SubagentBackend = func(_ context.Context, model, _, _ string, _ SubagentCapabilities) (ChatBackend, error) {
				if model == "claude-haiku" {
					return nil, errors.New("no such vendor process")
				}
				return &openedBackend{model: model, inner: a.sessionBackend()}, nil
			}
			tasks := []Task{{Title: "inspect", Kind: KindResearch, Model: "claude-haiku"}}
			finished := make(chan taskRun, 1)
			a.runOneTask(context.Background(), finished, "inspect", tasks, make([]string, 1), 0, "child-test", &sync.Mutex{})
			report := <-finished
			if report.err != nil {
				t.Fatal(report.err)
			}
			if parent.Len() != 0 {
				t.Fatalf("worker bypassed private transcript buffer: %q", parent.String())
			}
			warning := "inspect could not start on claude-haiku; falling back to claude-sonnet"
			if strings.Count(report.output, warning) != 1 {
				t.Fatalf("child report lost or duplicated fallback warning: %q", report.output)
			}
			a.flushTaskReport(tasks, report)
			if !live {
				if strings.Count(parent.String(), warning) != 1 {
					t.Fatalf("flushed transcript lost or duplicated warning: %q", parent.String())
				}
				return
			}
			if parent.Len() != 0 {
				t.Fatalf("live surface unexpectedly flushed private transcript: %q", parent.String())
			}
			for _, route := range routes {
				if route.Model == "claude-sonnet" && route.Step == "falling back to claude-sonnet" {
					return
				}
			}
			t.Fatalf("live fallback transition missing: %+v", routes)
		})
	}
}

func TestFallbackUpdatesTheLiveSubagentRouteWhileItIsWorking(t *testing.T) {
	t.Parallel()
	srv := enginetest.New(enginetest.Step{Text: "done"})
	defer srv.Close()
	agent, _, _, _ := newTestAgentInternal(t, srv, ModeAgent)
	agent.SetSessionModel("claude-sonnet")
	agent.MaxConcurrentTasks = 1
	agent.Root = t.TempDir()
	agent.SubagentBackend = func(_ context.Context, model, _, _ string, _ SubagentCapabilities) (ChatBackend, error) {
		if model == "claude-haiku" {
			return nil, errors.New("no such vendor process")
		}
		return &openedBackend{model: model, inner: agent.sessionBackend()}, nil
	}
	var seen []subagent.Status
	agent.Subagents = func(status subagent.Status) { seen = append(seen, status) }

	_, _ = agent.runTasks(context.Background(), "one thing",
		[]Task{{Title: "inspect", Kind: KindResearch, Model: "claude-haiku"}})

	if len(seen) != 6 {
		t.Fatalf("lifecycle updates = %+v, want queued, started, both provider opens, fallback, and finish", seen)
	}
	if seen[0].Model != "claude-haiku" || seen[0].State != subagent.Queued {
		t.Fatalf("initial status = %+v, want the queued cheap route", seen[0])
	}
	if seen[1].Model != "claude-haiku" || seen[1].State != subagent.Working {
		t.Fatalf("started status = %+v, want the attempted cheap route", seen[1])
	}
	// The step carries the envelope summary now: one port, always declared.
	if seen[2].Model != "claude-haiku" || !strings.HasPrefix(seen[2].Step, "opening claude-haiku") {
		t.Fatalf("first provider status = %+v", seen[2])
	}
	if seen[3].Model != "claude-sonnet" || seen[3].State != subagent.Working ||
		seen[3].Step != "falling back to claude-sonnet" {
		t.Fatalf("fallback status = %+v, want the live row moved to the session model", seen[3])
	}
	if seen[4].Model != "claude-sonnet" || !strings.HasPrefix(seen[4].Step, "opening claude-sonnet") {
		t.Fatalf("fallback provider status = %+v", seen[4])
	}
	if seen[5].Model != "claude-sonnet" || seen[5].State != subagent.Done {
		t.Fatalf("finished status = %+v, want the route that actually completed", seen[5])
	}
}

// The live callback is not the recovery contract. A reconnecting surface must
// see the same route change and terminal model in the durable task ledger.
func TestFallbackPreservesOneMonotonicDurableTaskLedger(t *testing.T) {
	t.Parallel()
	srv := enginetest.New(enginetest.Step{Text: "done"})
	defer srv.Close()
	agent, _, _, _ := newTestAgentInternal(t, srv, ModeAgent)
	agent.SetSessionModel("claude-sonnet")
	agent.lastTurnID = "t_01ARYZ6S41TSV4RRFFQ69G5FAW"
	agent.Bus = newTestBus(t)
	agent.Root = t.TempDir()
	agent.SubagentBackend = func(_ context.Context, model, _, _ string, _ SubagentCapabilities) (ChatBackend, error) {
		if model == "claude-haiku" {
			return nil, errors.New("no such vendor process")
		}
		return &openedBackend{model: model, inner: agent.sessionBackend()}, nil
	}

	outcomes, err := agent.runTasks(context.Background(), "one thing", []Task{{
		Title: "inspect", Kind: KindResearch, Model: "claude-haiku",
	}})
	if err != nil || len(outcomes) != 1 || outcomes[0].Status == statusFailed {
		t.Fatalf("fallback run = %+v, %v", outcomes, err)
	}

	var updates []protocol.WorkUpdatedData
	for _, envelope := range workEvents(t, agent.Bus) {
		var update protocol.WorkUpdatedData
		if err := json.Unmarshal(envelope.Data, &update); err != nil {
			t.Fatal(err)
		}
		updates = append(updates, update)
	}
	if len(updates) != 6 {
		t.Fatalf("fallback durable updates = %+v, want queue/start/open/fallback/open/done", updates)
	}
	want := []struct {
		state protocol.WorkState
		phase protocol.WorkPhase
		step  string
		model string
	}{
		{protocol.WorkStateQueued, protocol.WorkPhaseSchedule, "queued", "claude-haiku"},
		{protocol.WorkStateWorking, protocol.WorkPhaseSchedule, "started", "claude-haiku"},
		{protocol.WorkStateWorking, protocol.WorkPhaseProvider, "opening claude-haiku", "claude-haiku"},
		{protocol.WorkStateWorking, protocol.WorkPhaseProvider, "falling back to claude-sonnet", "claude-sonnet"},
		{protocol.WorkStateWorking, protocol.WorkPhaseProvider, "opening claude-sonnet", "claude-sonnet"},
		{protocol.WorkStateDone, protocol.WorkPhaseComplete, "completed", "claude-sonnet"},
	}
	for index, update := range updates {
		// An "opening <model>" step carries the envelope summary after it —
		// one port, always declared — so the step is matched by prefix.
		if update.Role != protocol.WorkRoleSubagent || update.ID == "" || update.ChildTurn == "" ||
			update.Index != 1 || update.Total != 1 || update.Sequence != uint64(index+1) ||
			update.State != want[index].state || update.Phase != want[index].phase ||
			!strings.HasPrefix(update.Step, want[index].step) || update.Model != want[index].model {
			t.Fatalf("fallback durable update[%d] = %+v, want %+v", index, update, want[index])
		}
	}
}

// A ceiling that will not start either is a real failure. Climbing further is
// not possible and retrying forever is not a plan.
func TestASecondFailureOnTheCeilingFailsTheTask(t *testing.T) {
	t.Parallel()
	srv := enginetest.New(enginetest.Step{Text: "unused"})
	defer srv.Close()
	agent, _, _, _ := newTestAgentInternal(t, srv, ModeAgent)
	agent.SetSessionModel("claude-sonnet")

	attempts := 0
	agent.Root = t.TempDir()
	agent.SubagentBackend = func(context.Context, string, string, string, SubagentCapabilities) (ChatBackend, error) {
		attempts++
		return nil, errors.New("nothing will start")
	}

	outcomes, err := agent.runTasks(context.Background(), "one thing",
		[]Task{{Title: "commit", Kind: KindResearch, Model: "claude-haiku"}})
	if err != nil {
		t.Fatalf("one unstartable task threw the whole run away: %v", err)
	}
	if len(outcomes) != 1 || outcomes[0].Status != statusFailed {
		t.Errorf("outcome = %+v, want a failure", outcomes)
	}
	if attempts != 2 {
		t.Errorf("the provider was opened %d times, want the rung then the ceiling and no more", attempts)
	}
}

// A task already ON the ceiling has nowhere to fall back to, so it must not
// try the same model twice.
func TestATaskAlreadyOnTheCeilingIsNotRetried(t *testing.T) {
	t.Parallel()
	srv := enginetest.New(enginetest.Step{Text: "unused"})
	defer srv.Close()
	agent, _, _, _ := newTestAgentInternal(t, srv, ModeAgent)
	agent.SetSessionModel("claude-sonnet")

	attempts := 0
	agent.Root = t.TempDir()
	agent.SubagentBackend = func(context.Context, string, string, string, SubagentCapabilities) (ChatBackend, error) {
		attempts++
		return nil, errors.New("nothing will start")
	}
	_, _ = agent.runTasks(context.Background(), "one thing",
		[]Task{{Title: "x", Kind: KindResearch, Model: "claude-sonnet"}})

	if attempts != 1 {
		t.Errorf("a task already on the ceiling was opened %d times, want once", attempts)
	}
}

// Eight subagents meeting the same exhausted plan must ask the user once. The
// decision is about the session, not about whichever task happened to arrive
// first, and eight identical prompts is the failure people remember.
func TestEightSubagentsHittingTheLimitAskOnce(t *testing.T) {
	t.Parallel()
	chooser := &countingChooser{answer: "Continue on openrouter/metered"}
	agent := &Agent{Options: Options{
		Model:               "claude-sonnet",
		OnSubscriptionLimit: OnLimitAsk,
		MeteredModel:        func() string { return "openrouter/metered" },
		Ask:                 chooser,
	}}

	var wg sync.WaitGroup
	for range 8 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, _ = agent.resolveSubscriptionLimit(context.Background(), "claude-sonnet")
		}()
	}
	wg.Wait()

	if got := chooser.calls(); got != 1 {
		t.Errorf("the user was asked %d times about one exhausted plan, want once", got)
	}
}

// countingChooser answers the limit question and counts how often it was asked.
type countingChooser struct {
	mu     sync.Mutex
	answer string
	n      int
}

func (c *countingChooser) Choose(context.Context, Choice) (string, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.n++
	return c.answer, true
}

func (c *countingChooser) calls() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.n
}
