package engine

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"path/filepath"
	"slices"
	"strconv"
	"sync"
	"testing"
	"time"

	"github.com/onembyte/kolkrabbi/internal/bus"
	"github.com/onembyte/kolkrabbi/internal/continuity"
	"github.com/onembyte/kolkrabbi/internal/engine/subagent"
	"github.com/onembyte/kolkrabbi/internal/enginetest"
	"github.com/onembyte/kolkrabbi/internal/provider"
	"github.com/onembyte/kolkrabbi/protocol"
)

// subagentEvents drains a bus and returns the subagent lifecycle events in order.
func subagentEvents(t *testing.T, b *bus.Bus) []protocol.Envelope {
	t.Helper()
	sub, err := b.Subscribe(0)
	if err != nil {
		t.Fatal(err)
	}
	defer sub.Close()

	var found []protocol.Envelope
	for _, envelope := range sub.Replay() {
		switch envelope.Type {
		case protocol.EventSubagentStarted, protocol.EventSubagentFinished:
			found = append(found, envelope)
		}
	}
	return found
}

func workEvents(t *testing.T, b *bus.Bus) []protocol.Envelope {
	t.Helper()
	sub, err := b.Subscribe(0)
	if err != nil {
		t.Fatal(err)
	}
	defer sub.Close()
	var found []protocol.Envelope
	for _, envelope := range sub.Replay() {
		if envelope.Type == protocol.EventWorkUpdated {
			found = append(found, envelope)
		}
	}
	return found
}

func TestSubagentLifecyclePublishesEveryStatusAsOrderedWork(t *testing.T) {
	t.Parallel()
	b := newTestBus(t)
	a := &Agent{Options: Options{Bus: b, Mode: ModeAgent}}
	a.lastTurnID = "t_01ARYZ6S41TSV4RRFFQ69G5FAW"
	tasks := []Task{{Title: "inspect the runtime", Kind: KindResearch}}
	child := "t_01ARYZ6S41TSV4RRFFQ69G5FAX"

	a.publishSubagentStarted(tasks, 0, child, "gpt-5.6-luna", EffortLow)
	a.updateSubagentStatusRoute(0, "gpt-5.6-sol", EffortMedium)
	a.publishSubagentFinished(child, 0, true, "gpt-5.6-sol", EffortMedium)

	events := workEvents(t, b)
	if len(events) != 3 {
		t.Fatalf("published %d work updates, want start, fallback and finish", len(events))
	}
	for index, envelope := range events {
		var data protocol.WorkUpdatedData
		if err := json.Unmarshal(envelope.Data, &data); err != nil {
			t.Fatal(err)
		}
		if data.Sequence != uint64(index+1) {
			t.Fatalf("work sequence[%d] = %d, want %d", index, data.Sequence, index+1)
		}
		if data.ChildTurn != child || data.Index != 1 || data.Total != 1 {
			t.Fatalf("work correlation[%d] = %+v", index, data)
		}
	}
	var terminal protocol.WorkUpdatedData
	if err := json.Unmarshal(events[2].Data, &terminal); err != nil {
		t.Fatal(err)
	}
	if terminal.State != protocol.WorkStateDone || terminal.Phase != protocol.WorkPhaseComplete {
		t.Fatalf("terminal work = %+v", terminal)
	}
}

func TestConcurrentSubagentWorkUpdatesStayGloballyOrdered(t *testing.T) {
	t.Parallel()
	const count = 24
	b := newTestBus(t)
	a := &Agent{Options: Options{Bus: b, Mode: ModeAgent}}
	a.lastTurnID = "t_01ARYZ6S41TSV4RRFFQ69G5FAW"
	tasks := make([]Task, count)
	for index := range tasks {
		tasks[index] = Task{Title: "task " + strconv.Itoa(index+1), Kind: KindResearch}
	}

	var wg sync.WaitGroup
	for index := range tasks {
		wg.Add(1)
		go func(index int) {
			defer wg.Done()
			a.publishSubagentStarted(tasks, index, "t_01ARYZ6S41TSV4RRFFQ69G5FAX", "gpt-5.6-luna", EffortLow)
		}(index)
	}
	wg.Wait()

	events := workEvents(t, b)
	if len(events) != count {
		t.Fatalf("published %d work updates, want %d", len(events), count)
	}
	seen := make(map[string]bool, count)
	var previous uint64
	for _, envelope := range events {
		if envelope.Seq <= previous {
			t.Fatalf("global journal sequence moved backward: %d after %d", envelope.Seq, previous)
		}
		previous = envelope.Seq
		var data protocol.WorkUpdatedData
		if err := json.Unmarshal(envelope.Data, &data); err != nil {
			t.Fatal(err)
		}
		if data.Sequence != 1 {
			t.Fatalf("first task update sequence = %d, want 1", data.Sequence)
		}
		if seen[data.ID] {
			t.Fatalf("duplicate task id %s", data.ID)
		}
		seen[data.ID] = true
	}
}

func TestWorkUpdatesRecoverFromTheDurableJournal(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "session.events.ndjson")
	b, err := bus.New("s_01ARYZ6S41TSV4RRFFQ69G5FAV", bus.Options{SpillPath: path})
	if err != nil {
		t.Fatal(err)
	}
	a := &Agent{Options: Options{Bus: b, Mode: ModeAgent}}
	a.lastTurnID = "t_01ARYZ6S41TSV4RRFFQ69G5FAW"
	child := "t_01ARYZ6S41TSV4RRFFQ69G5FAX"
	a.publishSubagentStarted([]Task{{Title: "durable task", Kind: KindResearch}}, 0, child,
		"gpt-5.6-luna", EffortMedium)
	a.publishSubagentFinished(child, 0, true, "gpt-5.6-luna", EffortMedium)
	if err := b.Close(); err != nil {
		t.Fatal(err)
	}

	recovered, err := bus.New("s_01ARYZ6S41TSV4RRFFQ69G5FAV", bus.Options{SpillPath: path})
	if err != nil {
		t.Fatal(err)
	}
	defer recovered.Close()
	events := workEvents(t, recovered)
	if len(events) != 2 {
		t.Fatalf("recovered %d work updates, want start and finish", len(events))
	}
	if events[0].Seq >= events[1].Seq {
		t.Fatalf("recovered sequence = %d then %d", events[0].Seq, events[1].Seq)
	}
}

// A work ledger is useful only if a consumer can reconnect after a busy,
// concurrent run. Keep just one event in memory so this exercises the spilled
// journal, and leave a live reader unread so a future blocking fan-out cannot
// hide behind a unit test that always drains promptly.
func TestConcurrentTaskWorkSurvivesSpillReopenAndSlowSubscriber(t *testing.T) {
	t.Parallel()
	const session = "s_01ARYZ6S41TSV4RRFFQ69G5FAV"
	path := filepath.Join(t.TempDir(), "session.events.ndjson")
	b, err := bus.New(session, bus.Options{
		MaxEvents:        1,
		SubscriberBuffer: 1,
		SpillPath:        path,
	})
	if err != nil {
		t.Fatal(err)
	}

	// This subscriber intentionally never reads while work is published. The
	// journal must disconnect it rather than make either concurrent task wait.
	slow, err := b.Subscribe(0)
	if err != nil {
		t.Fatal(err)
	}

	a := &Agent{Options: Options{
		Mode: ModeAgent, Out: io.Discard, Permission: PermissionFullAuto, Bus: b,
		Root: t.TempDir(),
		SubagentBackend: func(_ context.Context, model, _ string, _ string, _ SubagentCapabilities) (ChatBackend, error) {
			return observedWorkBackend{events: []provider.ProgressEvent{{
				Kind: provider.ProgressMessage, Detail: "thinking",
			}}, text: model + " done"}, nil
		},
	}}
	a.lastTurnID = "t_01ARYZ6S41TSV4RRFFQ69G5FAW"
	a.MaxConcurrentTasks = 2

	completed := make(chan error, 1)
	go func() {
		_, runErr := a.runTasks(context.Background(), "inspect both", []Task{
			{Title: "first", Kind: KindResearch, Model: "provider/first"},
			{Title: "second", Kind: KindResearch, Model: "provider/second"},
		})
		completed <- runErr
	}()
	select {
	case err := <-completed:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("concurrent work publication blocked behind an unread subscriber")
	}

	// Drain after publication only. The one buffered envelope is not enough for
	// this run, so a healthy bus closes the subscriber with its replay cursor.
	for range slow.Events() {
	}
	if !errors.Is(slow.Err(), bus.ErrSlowSubscriber) {
		t.Fatalf("slow subscriber error = %v, want %v", slow.Err(), bus.ErrSlowSubscriber)
	}
	if err := b.Close(); err != nil {
		t.Fatal(err)
	}

	recovered, err := bus.New(session, bus.Options{MaxEvents: 1, SpillPath: path})
	if err != nil {
		t.Fatal(err)
	}
	defer recovered.Close()

	byTask := make(map[string][]protocol.WorkUpdatedData)
	var previousEnvelope uint64
	for _, envelope := range workEvents(t, recovered) {
		if envelope.Seq <= previousEnvelope {
			t.Fatalf("recovered journal sequence moved backward: %d after %d", envelope.Seq, previousEnvelope)
		}
		previousEnvelope = envelope.Seq
		var work protocol.WorkUpdatedData
		if err := json.Unmarshal(envelope.Data, &work); err != nil {
			t.Fatal(err)
		}
		byTask[work.ID] = append(byTask[work.ID], work)
	}
	if len(byTask) != 2 {
		t.Fatalf("recovered work ledgers = %+v, want two task identities", byTask)
	}
	for id, updates := range byTask {
		if len(updates) != 5 {
			t.Fatalf("task %s recovered %d updates, want queue/start/open/provider/done: %+v", id, len(updates), updates)
		}
		first := updates[0]
		for index, update := range updates {
			if update.Role != protocol.WorkRoleSubagent || update.ID != first.ID ||
				update.ChildTurn != first.ChildTurn || update.Index != first.Index || update.Total != 2 ||
				update.Sequence != uint64(index+1) {
				t.Fatalf("task %s recovered corrupt update[%d]: %+v", id, index, update)
			}
		}
		last := updates[len(updates)-1]
		if last.State != protocol.WorkStateDone || last.Phase != protocol.WorkPhaseComplete {
			t.Fatalf("task %s terminal recovery = %+v", id, last)
		}
	}
}

// The protocol has defined subagent.started and subagent.finished since A7, and
// nothing has ever published them: the count of running agents cannot leave the
// engine, so nothing can show it. This is that publisher.
func TestAnOrchestratedRunPublishesOneStartAndOneFinishPerTask(t *testing.T) {
	t.Parallel()
	tasks := []Task{
		{Title: "read the config", Kind: KindResearch},
		{Title: "explain it", Kind: KindExplain},
	}
	b := newTestBus(t)
	a := &Agent{Options: Options{Bus: b, Mode: ModeAgent}}
	a.lastTurnID = "t_01ARYZ6S41TSV4RRFFQ69G5FAW"

	a.publishSubagentStarted(tasks, 0, "t_01ARYZ6S41TSV4RRFFQ69G5FAX", "", EffortMedium)
	a.publishSubagentFinished("t_01ARYZ6S41TSV4RRFFQ69G5FAX", 0, true, "", EffortMedium)

	events := subagentEvents(t, b)
	if len(events) != 2 {
		t.Fatalf("published %d subagent events, want a start and a finish", len(events))
	}
	if events[0].Type != protocol.EventSubagentStarted || events[1].Type != protocol.EventSubagentFinished {
		t.Fatalf("events out of order: %v then %v", events[0].Type, events[1].Type)
	}

	var started protocol.SubagentStartedData
	if err := json.Unmarshal(events[0].Data, &started); err != nil {
		t.Fatal(err)
	}
	if started.Task != "read the config" {
		t.Errorf("task = %q, want the planner's title", started.Task)
	}
	if started.Index != 1 || started.Total != 2 {
		t.Errorf("index/total = %d/%d, want 1/2 — one-based, as the contract requires", started.Index, started.Total)
	}
	if started.Mode == "" {
		t.Error("mode is empty, which the contract refuses")
	}
}

// The two events must correlate, or a reader cannot pair them and a count never
// comes back down.
func TestAStartAndItsFinishShareIdentifiers(t *testing.T) {
	t.Parallel()
	b := newTestBus(t)
	a := &Agent{Options: Options{Bus: b, Mode: ModeAgent}}
	a.lastTurnID = "t_01ARYZ6S41TSV4RRFFQ69G5FAW"
	tasks := []Task{{Title: "one", Kind: KindEdit}}

	a.publishSubagentStarted(tasks, 0, "t_01ARYZ6S41TSV4RRFFQ69G5FAX", "", EffortMedium)
	a.publishSubagentFinished("t_01ARYZ6S41TSV4RRFFQ69G5FAX", 0, false, "", EffortMedium)

	events := subagentEvents(t, b)
	if len(events) != 2 {
		t.Fatalf("published %d events, want two", len(events))
	}
	var started protocol.SubagentStartedData
	var finished protocol.SubagentFinishedData
	if err := json.Unmarshal(events[0].Data, &started); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(events[1].Data, &finished); err != nil {
		t.Fatal(err)
	}
	if started.ID != finished.ID {
		t.Errorf("ids differ: %q started, %q finished", started.ID, finished.ID)
	}
	if started.ChildTurn != finished.ChildTurn {
		t.Errorf("child turns differ: %q then %q", started.ChildTurn, finished.ChildTurn)
	}
	if finished.OK {
		t.Error("a failed task reported ok")
	}
}

// The same task index must yield the same task id across both events, and two
// tasks must not collide.
func TestTaskIdentifiersAreStableAndDistinct(t *testing.T) {
	t.Parallel()
	b := newTestBus(t)
	a := &Agent{Options: Options{Bus: b, Mode: ModeAgent}}
	a.lastTurnID = "t_01ARYZ6S41TSV4RRFFQ69G5FAW"

	first := a.subagentTaskID(0)
	if first != a.subagentTaskID(0) {
		t.Error("the same task index produced two different ids, so a reader cannot pair the events")
	}
	if first == a.subagentTaskID(1) {
		t.Error("two tasks share one id")
	}
}

// A run with no bus attached must behave exactly as before.
func TestPublishingIsSilentWithoutABus(t *testing.T) {
	t.Parallel()
	a := &Agent{Options: Options{Mode: ModeAgent}}
	a.publishSubagentStarted([]Task{{Title: "one"}}, 0, "t_01ARYZ6S41TSV4RRFFQ69G5FAX", "", EffortMedium)
	a.publishSubagentFinished("t_01ARYZ6S41TSV4RRFFQ69G5FAX", 0, true, "", EffortMedium)
}

func newTestBus(t *testing.T) *bus.Bus {
	t.Helper()
	b, err := bus.New("s_01ARYZ6S41TSV4RRFFQ69G5FAV", bus.Options{})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = b.Close() })
	return b
}

// The publisher above is only worth having if the orchestrator calls it. This
// drives a real orchestrated run against the mock and reads the events off the
// bus, which is the difference between a function that works and a feature that
// exists.
func TestARealOrchestratedRunEmitsThePairs(t *testing.T) {
	t.Parallel()
	srv := enginetest.New(
		enginetest.Step{Text: `{"tasks":[{"title":"read the config","kind":"research"},{"title":"explain it","kind":"explain"}]}`},
		enginetest.Step{Text: "config read"},
		enginetest.Step{Text: "explained"},
		enginetest.Step{Text: "done"},
	)
	defer srv.Close()

	ag, _, _, _ := newTestAgentInternal(t, srv, ModeAgent)
	b := newTestBus(t)
	ag.Bus = b

	_ = ag.RunTurn(context.Background(), "do two things")

	var started, finished int
	for _, envelope := range subagentEvents(t, b) {
		switch envelope.Type {
		case protocol.EventSubagentStarted:
			started++
		case protocol.EventSubagentFinished:
			finished++
		}
	}
	if started == 0 {
		t.Fatal("an orchestrated run published no subagent.started, so nothing can count agents")
	}
	if started != finished {
		t.Errorf("%d started and %d finished: a count built on this would not return to zero",
			started, finished)
	}
}

// The pairing above passes even if the finish is only published on success,
// because every task in that fixture succeeds — the property was vacuously
// covered. This is the run where a subagent fails: the provider has no step
// left for it, so its turn errors.
//
// A count built on events that only fire on success would stick at one forever.
func TestAFailedSubagentStillPublishesItsFinish(t *testing.T) {
	t.Parallel()
	srv := enginetest.New(
		enginetest.Step{Text: `{"tasks":[{"title":"first","kind":"research"},{"title":"second","kind":"research"}]}`},
		enginetest.Step{Text: "the only subagent answer there is"},
	)
	defer srv.Close()

	ag, _, _, _ := newTestAgentInternal(t, srv, ModeAgent)
	b := newTestBus(t)
	ag.Bus = b

	_ = ag.RunTurn(context.Background(), "two tasks, one answer")

	var started, finished, failed int
	for _, envelope := range subagentEvents(t, b) {
		switch envelope.Type {
		case protocol.EventSubagentStarted:
			started++
		case protocol.EventSubagentFinished:
			finished++
			var data protocol.SubagentFinishedData
			if err := json.Unmarshal(envelope.Data, &data); err == nil && !data.OK {
				failed++
			}
		}
	}
	if started < 2 {
		t.Fatalf("started %d subagents, want the two the planner asked for", started)
	}
	if started != finished {
		t.Fatalf("%d started and %d finished — a failing task did not publish its finish", started, finished)
	}
	if failed == 0 {
		t.Error("no subagent reported failure, so this fixture is not exercising the failure path")
	}
}

func TestSubagentObserverReceivesTheWholeLifecycle(t *testing.T) {
	t.Parallel()
	var seen []subagent.Status
	a := &Agent{Options: Options{
		Mode:   ModeAgent,
		Effort: EffortHigh,
		Subagents: func(status subagent.Status) {
			seen = append(seen, status)
		},
	}}
	a.lastTurnID = "t_01ARYZ6S41TSV4RRFFQ69G5FAW"
	tasks := []Task{{
		Title: "Review the runtime\nand report the important defects",
		Kind:  KindResearch,
		Level: LevelHard,
		Model: "gpt-5.6-luna",
	}}
	child := "t_01ARYZ6S41TSV4RRFFQ69G5FAX"

	a.publishSubagentStarted(tasks, 0, child, "gpt-5.6-luna", EffortMax)
	a.publishSubagentFinished(child, 0, false, "gpt-5.6-luna", EffortMax)

	if len(seen) != 2 {
		t.Fatalf("observer received %d updates, want start and finish", len(seen))
	}
	started, finished := seen[0], seen[1]
	if started.ID == "" || started.ID != finished.ID {
		t.Fatalf("lifecycle ids = %q then %q, want one stable id", started.ID, finished.ID)
	}
	if started.Index != 1 || started.Total != 1 || started.Model != "gpt-5.6-luna" ||
		started.Effort != EffortMax || started.Summary != tasks[0].Title || started.State != subagent.Working ||
		started.Phase != subagent.PhaseSchedule || started.Step != "started" || started.Sequence != 1 {
		t.Fatalf("started status = %+v", started)
	}
	if finished.Index != 1 || finished.Total != 1 || finished.Model != "gpt-5.6-luna" ||
		finished.Effort != EffortMax || finished.Summary != tasks[0].Title || finished.State != subagent.Failed ||
		finished.Phase != subagent.PhaseComplete || finished.Step != "failed" || finished.Sequence != 2 {
		t.Fatalf("finished status = %+v", finished)
	}
}

func TestARealTaskReportsItsComputedEffortAndModel(t *testing.T) {
	t.Parallel()
	srv := enginetest.New(enginetest.Step{Text: "done"})
	defer srv.Close()
	agent, _, _, _ := newTestAgentInternal(t, srv, ModeAgent)
	agent.Effort = EffortHigh
	agent.MaxConcurrentTasks = 1

	var mu sync.Mutex
	var seen []subagent.Status
	agent.Subagents = func(status subagent.Status) {
		mu.Lock()
		defer mu.Unlock()
		seen = append(seen, status)
	}
	tasks := []Task{{
		Title: "mechanical check", Kind: KindResearch,
		Level: LevelTrivial, Model: "gpt-5.6-luna",
	}}
	if _, err := agent.runTasks(context.Background(), "check it", tasks); err != nil {
		t.Fatalf("runTasks: %v", err)
	}

	mu.Lock()
	defer mu.Unlock()
	if len(seen) != 4 {
		t.Fatalf("observer received %d updates, want queued, started, provider and done: %+v", len(seen), seen)
	}
	for _, status := range seen {
		if status.Model != "gpt-5.6-luna" || status.Effort != EffortLow {
			t.Fatalf("runtime status = %+v, want task model and computed low effort", status)
		}
	}
	if seen[0].State != subagent.Queued || seen[1].State != subagent.Working ||
		seen[2].Phase != subagent.PhaseProvider || seen[3].State != subagent.Done {
		t.Fatalf("statuses = %+v; want queued, started, provider, done", seen)
	}
}

// A continued run shows its finished tasks as they ended, and only the
// unfinished ones as still to do.
func TestASavedTaskIsQueuedAsItWasLeft(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		saved continuity.Task
		state subagent.State
		phase subagent.Phase
		step  string
	}{
		{continuity.Task{}, subagent.Queued, subagent.PhaseSchedule, "queued"},
		{continuity.Task{Sequence: 4}, subagent.Waiting, subagent.PhaseSchedule, "continuing saved task"},
		{continuity.Task{Status: statusDone.String()}, subagent.Done, subagent.PhaseComplete, "saved: " + statusDone.String()},
		{continuity.Task{Status: statusFailed.String()}, subagent.Failed, subagent.PhaseComplete, "saved: " + statusFailed.String()},
		{continuity.Task{Status: statusIncomplete.String()}, subagent.Failed, subagent.PhaseComplete, "saved: " + statusIncomplete.String()},
		{continuity.Task{Status: statusBlocked.String()}, subagent.Blocked, subagent.PhaseComplete, "saved: " + statusBlocked.String()},
		{continuity.Task{Status: statusOverBudget.String()}, subagent.Blocked, subagent.PhaseComplete, "saved: " + statusOverBudget.String()},
	} {
		t.Run(tc.step, func(t *testing.T) {
			t.Parallel()
			tc.saved.ID = "k_saved"
			a := &Agent{execution: &continuity.Run{Tasks: []continuity.Task{tc.saved}}, lastTurnID: "t_1"}
			got := a.queueSubagentStatus([]Task{{}}, 0, "t_child", "m", EffortLow)
			want := subagent.Status{ID: "k_saved", ChildTurn: "t_child", Index: 1, Total: 1, Model: "m", Effort: EffortLow, Summary: "task 1",
				State: tc.state, Phase: tc.phase, Step: tc.step, Sequence: tc.saved.Sequence + 1}
			if got != want {
				t.Errorf("queued as\n %+v, want\n %+v", got, want)
			}
		})
	}
}

// Every path out of a task publishes a finish, so one can arrive for a task
// that never said it started.
func TestAFinishWithoutAStartStillSaysHowItEnded(t *testing.T) {
	t.Parallel()
	for ok, want := range map[bool]subagent.State{true: subagent.Done, false: subagent.Failed} {
		var seen []subagent.Status
		a := &Agent{lastTurnID: "t_1", Options: Options{Subagents: func(s subagent.Status) { seen = append(seen, s) }}}
		a.publishSubagentFinished("t_child", 2, ok, "m", EffortHigh)
		if len(seen) != 1 || seen[0].State != want || seen[0].Index != 3 || seen[0].Model != "m" || seen[0].ID == "" {
			t.Errorf("finish(%v) said %+v, want one %s for task 3", ok, seen, want)
		}
		if a.RunningSubagents() != 0 {
			t.Errorf("%d running after a finish without a start", a.RunningSubagents())
		}
	}
}

// A provider repeats itself; a reader is told only what changed.
func TestARepeatedStepIsSaidOnce(t *testing.T) {
	t.Parallel()
	var seen []string
	a := &Agent{lastTurnID: "t_1", Options: Options{Subagents: func(s subagent.Status) { seen = append(seen, s.Step) }}}
	a.publishSubagentStarted([]Task{{Title: "one"}}, 0, "t_child", "m", EffortLow)
	for _, step := range []string{"reading", "reading", "  reading\n", "writing", "reading"} {
		a.updateSubagentStatus(0, subagent.Working, subagent.PhaseTool, step)
	}
	if want := []string{"started", "reading", "writing", "reading"}; !slices.Equal(seen, want) {
		t.Errorf("observers were told %q, want %q", seen, want)
	}
}

func TestATaskThatEndedDoesNotChange(t *testing.T) {
	t.Parallel()
	var seen []subagent.Status
	a := &Agent{lastTurnID: "t_1", Options: Options{Subagents: func(s subagent.Status) { seen = append(seen, s) }}}
	a.publishSubagentStarted([]Task{{Title: "one"}}, 0, "t_child", "m", EffortLow)
	a.blockSubagentStatus(0, "not from working")
	a.publishSubagentFinished("t_child", 0, true, "m", EffortLow)
	a.publishSubagentFinished("t_child", 0, false, "m", EffortLow)
	if a.updateSubagentStatus(0, subagent.Working, subagent.PhaseTool, "one more") || a.updateSubagentStatus(7, subagent.Working, subagent.PhaseTool, "nobody") {
		t.Error("an ended task, or one that does not exist, took an update")
	}
	if len(seen) != 2 || seen[1].State != subagent.Done || seen[1].Sequence != 2 {
		t.Errorf("observers saw %+v, want the start and one finish", seen)
	}
}
