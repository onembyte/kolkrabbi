package saga_test

import (
	"testing"

	"github.com/onembyte/kolkrabbi/internal/engine/saga"
)

func TestRecordGateFailureBlocksAtDefaultLimit(t *testing.T) {
	t.Parallel()
	state := &saga.SagaState{}
	for i := 1; i <= saga.DefaultMaxStrikes; i++ {
		if err := saga.RecordGateFailure(state); err != nil {
			t.Fatalf("failure %d: %v", i, err)
		}
		if state.Strikes != i {
			t.Fatalf("strikes = %d, want %d", state.Strikes, i)
		}
	}
	if state.Status != "blocked" {
		t.Fatalf("status = %q, want blocked", state.Status)
	}
}

func TestRecordChapterSuccessResetsConsecutiveFailures(t *testing.T) {
	t.Parallel()
	state := &saga.SagaState{Strikes: 2, MaxStrikes: 3, Status: "in-progress"}
	if err := saga.RecordChapterSuccess(state); err != nil {
		t.Fatal(err)
	}
	if state.Strikes != 0 {
		t.Fatalf("strikes = %d, want 0", state.Strikes)
	}
	if state.Status != "in-progress" {
		t.Fatalf("status = %q, want in-progress", state.Status)
	}
}

func TestRecordGateFailureHonorsConfiguredLimit(t *testing.T) {
	t.Parallel()
	state := &saga.SagaState{MaxStrikes: 2}
	if err := saga.RecordGateFailure(state); err != nil {
		t.Fatal(err)
	}
	if state.Status == "blocked" {
		t.Fatal("status blocked before configured limit")
	}
	if err := saga.RecordGateFailure(state); err != nil {
		t.Fatal(err)
	}
	if state.Status != "blocked" {
		t.Fatalf("status = %q, want blocked", state.Status)
	}
}
