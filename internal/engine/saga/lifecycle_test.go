package saga_test

import (
	"context"
	"testing"

	"github.com/onembyte/kolkrabbi/internal/engine/saga"
)

// recordingRunner answers commands from a table and remembers the order.
// It outlived saga_checkpoint_test.go, which was deleted when the ad-hoc
// verification path was replaced by the ports design.
type recordingRunner struct {
	commands []string
	results  map[string]saga.CommandResult
	errs     map[string]error
}

func (r *recordingRunner) Run(_ context.Context, command, _ string) (saga.CommandResult, error) {
	r.commands = append(r.commands, command)
	if err := r.errs[command]; err != nil {
		return saga.CommandResult{}, err
	}
	return r.results[command], nil
}

func (r *recordingRunner) Answer(ctx context.Context, command, dir string) (saga.CommandResult, error) {
	return r.Run(ctx, command, dir)
}

// fixedGates is the detector a lifecycle test injects so the gates under test
// are the ones it named, not whatever markers a temp directory happens to have.
type fixedGates []saga.QualityGate

func (g fixedGates) Detect(string) []saga.QualityGate { return []saga.QualityGate(g) }

// verifierOver assembles the ports a lifecycle test needs around one runner.
func verifierOver(runner saga.CommandRunner, gates fixedGates) *saga.ChapterVerifier {
	ctx := context.Background()
	return &saga.ChapterVerifier{
		Detector:     gates,
		Runner:       saga.NewCommandGateRunner(ctx, runner),
		Checkpointer: saga.NewCommandCheckpointer(ctx, runner),
	}
}

func TestVerifyChapterCompletesAndResetsStrikes(t *testing.T) {
	t.Parallel()
	runner := &recordingRunner{
		results: map[string]saga.CommandResult{
			"git status --porcelain": {Output: " M main.go\n"},
			"go test ./...":          {},
			"git add -A && git commit -m 'saga(chapter 1): first chapter'": {},
			"git rev-parse --short HEAD":                                   {Output: "def456\n"},
		},
		errs: map[string]error{},
	}
	state := &saga.SagaState{
		Strikes:  2,
		Chapters: []saga.Chapter{{Number: 1, Title: "first chapter", Status: saga.StatusExecuting, Mark: &saga.ChapterMark{}}},
	}
	if err := saga.VerifyChapter(context.Background(), verifierOver(runner, fixedGates{{Name: "test", Command: "go test ./..."}}), t.TempDir(), state, 0); err != nil {
		t.Fatalf("VerifyChapter() error = %v", err)
	}
	chapter := state.Chapters[0]
	if chapter.Status != saga.StatusDone || state.Strikes != 0 {
		t.Fatalf("chapter/state = %q/%d, want completed/0", chapter.Status, state.Strikes)
	}
	if chapter.Verification != "quality gates passed" {
		t.Fatalf("verification = %q", chapter.Verification)
	}
	if chapter.Commit != "def456" {
		t.Fatalf("commit = %q, want def456", chapter.Commit)
	}
}

func TestVerifyChapterMarksFailureAndBlocksAtLimit(t *testing.T) {
	t.Parallel()
	runner := &recordingRunner{
		results: map[string]saga.CommandResult{
			"git status --porcelain": {Output: " M main.go\n"},
			"go test ./...":          {ExitCode: 1, Failure: "tests failed"},
			"git checkout -- .":      {},
		},
		errs: map[string]error{},
	}
	state := &saga.SagaState{
		Strikes:    2,
		MaxStrikes: 3,
		Chapters:   []saga.Chapter{{Number: 1, Title: "broken chapter", Status: saga.StatusVerifying}},
	}
	if err := saga.VerifyChapter(context.Background(), verifierOver(runner, fixedGates{{Name: "test", Command: "go test ./..."}}), t.TempDir(), state, 0); err == nil {
		t.Fatal("VerifyChapter() error = nil, want gate failure")
	}
	if state.Chapters[0].Status != saga.StatusFailed || state.Status != "blocked" || state.Strikes != 3 {
		t.Fatalf("state = %+v, want failed chapter and blocked saga at strike 3", state)
	}
}

func TestVerifyChapterRejectsInvalidChapter(t *testing.T) {
	t.Parallel()
	state := &saga.SagaState{
		Chapters: []saga.Chapter{{Number: 1, Status: saga.StatusDone}},
	}

	err := saga.VerifyChapter(context.Background(), verifierOver(&recordingRunner{}, fixedGates{}), t.TempDir(), state, 0)
	if err == nil {
		t.Fatal("VerifyChapter() error = nil, want invalid-status error")
	}
}
