package saga

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/onembyte/kolkrabbi/internal/continuity"
	"github.com/onembyte/kolkrabbi/internal/engine"
	"github.com/onembyte/kolkrabbi/internal/enginetest"
	"github.com/onembyte/kolkrabbi/internal/provider"
)

func TestTheAgentWorkerChargesOnlyItsOwnTurn(t *testing.T) {
	t.Parallel()
	srv := enginetest.New(
		enginetest.Step{Text: "chapter one done", Cost: 0.30},
		enginetest.Step{Text: "chapter two done", Cost: 0.45},
	)
	defer srv.Close()

	agent := newTestAgent(srv)
	worker := AgentWorker{Agent: agent}

	first, err := worker.Work(context.Background(), Chapter{Number: 1, Title: "one"}, "the goal")
	if err != nil {
		t.Fatal(err)
	}
	second, err := worker.Work(context.Background(), Chapter{Number: 2, Title: "two"}, "the goal")
	if err != nil {
		t.Fatal(err)
	}

	// A chapter charged the session's running total would make every chapter
	// look more expensive than the last, and the budget guard would stop a
	// saga early for spending it had already counted.
	if first.CostUSD < 0.29 || first.CostUSD > 0.31 {
		t.Fatalf("first chapter cost %.4f, want 0.30", first.CostUSD)
	}
	if second.CostUSD < 0.44 || second.CostUSD > 0.46 {
		t.Fatalf("second chapter cost %.4f, want 0.45", second.CostUSD)
	}
}

func TestTheAgentWorkerTellsTheModelTheGoalAndTheChapter(t *testing.T) {
	t.Parallel()
	srv := enginetest.New(enginetest.Step{Text: "done"})
	defer srv.Close()

	agent := newTestAgent(srv)
	if _, err := (AgentWorker{Agent: agent}).Work(context.Background(),
		Chapter{Number: 2, Title: "wire the parser"}, "ship the compiler"); err != nil {
		t.Fatal(err)
	}

	var sent strings.Builder
	for _, message := range srv.Requests[0] {
		sent.WriteString(message.Content)
	}
	// A chapter without its goal is an instruction out of context; a goal
	// without the chapter is the whole project restated every turn.
	for _, want := range []string{"wire the parser", "ship the compiler"} {
		if !strings.Contains(sent.String(), want) {
			t.Fatalf("the turn did not mention %q", want)
		}
	}
}

func TestAFailedTurnIsAFailedChapter(t *testing.T) {
	t.Parallel()
	srv := enginetest.New(enginetest.Step{StatusCode: 400, ErrorBody: `{"error":{"message":"nope"}}`})
	defer srv.Close()

	agent := newTestAgent(srv)
	if _, err := (AgentWorker{Agent: agent}).Work(context.Background(), Chapter{Number: 1, Title: "c"}, "g"); err == nil {
		t.Fatal("a failed turn reported success")
	}
}

func TestAnAgentWorkerNeedsAnAgent(t *testing.T) {
	t.Parallel()
	if _, err := (AgentWorker{}).Work(context.Background(), Chapter{}, "g"); err == nil {
		t.Fatal("a worker with no agent reported success")
	}
}

// A session keeps a request that is not done. Only one of a chapter's, in this project, may
// be dropped for the next attempt, and nothing begins while the session waits.
func TestWhatIsInTheWayOfAChapter(t *testing.T) {
	t.Parallel()
	chapter := chapterPrompt(Chapter{Number: 1, Title: "one"}, "the goal", "")
	repair := repairPrompt(Chapter{Number: 1, Title: "one"}, "it failed")
	pause := &continuity.Pause{Kind: "account_quota", Model: "mock/model", PendingTurn: chapter, ResetAt: time.Now().Add(time.Hour)}
	for name, c := range map[string]struct {
		run   *continuity.Run
		pause *continuity.Pause
		says  string // "" when a chapter can begin
		again bool   // when /resume goes on with a chapter
	}{
		"nothing":                       {},
		"a chapter that is done":        {run: &continuity.Run{Input: chapter, Phase: "done"}},
		"a request that is stopped":     {run: &continuity.Run{Input: "write it", Phase: "stopped"}},
		"a chapter that failed":         {run: &continuity.Run{Input: chapter, Phase: "direct", Recovery: "error"}, again: true},
		"a chapter that waited":         {run: &continuity.Run{Input: chapter, Phase: "direct", LastPause: pause}, again: true},
		"a chapter that was killed":     {run: &continuity.Run{Input: chapter, Phase: "direct"}},
		"a repair that failed":          {run: &continuity.Run{Input: repair, Phase: "direct", Recovery: "error"}, again: true},
		"a chapter of another project":  {run: &continuity.Run{Input: chapter, Phase: "direct", Recovery: "error", Root: "/elsewhere"}, says: "saga: an unfinished request is saved"},
		"a request that failed":         {run: &continuity.Run{Input: "write it", Phase: "direct", Recovery: "error"}, says: "saga: an unfinished request is saved"},
		"a request that was killed":     {run: &continuity.Run{Input: "write it", Phase: "direct"}, says: "saga: saved work was interrupted"},
		"a chapter that waits":          {run: &continuity.Run{Input: chapter, Phase: "direct", LastPause: pause}, pause: pause, says: "saga: paused: mock/model"},
		"a request that waits":          {run: &continuity.Run{Input: "write it", Phase: "direct", LastPause: pause}, pause: pause, says: "saga: paused: mock/model"},
		"a pause from an older session": {pause: pause, says: "saga: paused: mock/model"},
	} {
		srv := enginetest.New(enginetest.Step{Text: "done"}, enginetest.Step{Text: "title"})
		agent := newTestAgent(srv)
		if c.run != nil {
			c.run.Version, c.run.ID = 1, "t_1"
			if c.run.Root == "" {
				c.run.Root = agent.Root + "/."
			}
			agent.Sess.SetRunState(c.run)
		}
		agent.Sess.SetPaused(c.pause)

		if c.run != nil {
			if run := GoingOn(context.Background(), agent, c.run.Input); (run != nil) != c.again {
				t.Errorf("%s: what goes on is %+v", name, run)
			}
			if run := GoingOn(context.Background(), agent, c.run.Input+" /saga"); run != nil {
				t.Errorf("%s: with other words %+v goes on", name, run)
			}
		}
		err := InTheWay(agent)
		if c.says == "" && err != nil || c.says != "" && (err == nil || !strings.HasPrefix(err.Error(), c.says)) {
			t.Errorf("%s: in the way is %v", name, err)
		}
		_, err = AgentWorker{Agent: agent}.Work(context.Background(), Chapter{Number: 1, Title: "one", Again: true}, "another goal")
		if (err == nil) != (c.says == "") || (len(srv.Requests) > 0) != (c.says == "") {
			t.Errorf("%s: the model was asked %d times, and the worker says %v", name, len(srv.Requests), err)
		}
		if run := agent.Sess.RunState(); c.says != "" && c.run != nil && (run == nil || run.Phase != "direct") {
			t.Errorf("%s: what was saved is %+v", name, run)
		}
		srv.Close()
	}
	if err := InTheWay(engine.New(engine.Options{Model: "mock/model"})); err != nil {
		t.Errorf("without a session: %v", err)
	}
}

// Only a model that has the attempt in its conversation is told of it.
func TestAFirstAttemptIsToldOfNoOther(t *testing.T) {
	t.Parallel()
	const told = "An earlier attempt at this chapter did not succeed"
	for _, again := range []bool{false, true} {
		if got := strings.Contains(chapterPrompt(Chapter{Number: 1, Again: again}, "g", "n"), told); got != again {
			t.Errorf("again %v: told %v", again, got)
		}
	}
}

var _ ChapterWorker = AgentWorker{}
var _ = provider.Message{}
