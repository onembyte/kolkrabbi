package engine

import (
	"context"
	"strings"
	"testing"

	"github.com/onembyte/kolkrabbi/internal/session"
)

// A session can open before any provider is attached — the fresh interactive
// start that has no key yet. Its turns must be a bounded refusal that names
// the way in, not a call into a backend that is not there.

func TestTurnWithoutAProviderRefusesWithTheWayIn(t *testing.T) {
	t.Parallel()
	agent := New(Options{Model: "mock/model", Sess: session.New(t.TempDir(), "mock/model")})
	err := agent.RunTurn(context.Background(), "hello")
	if err == nil {
		t.Fatal("a turn without a provider answered")
	}
	if !strings.Contains(err.Error(), "/key") {
		t.Fatalf("the refusal does not name the way in: %v", err)
	}
	if !strings.Contains(err.Error(), "/model") {
		t.Fatalf("the refusal does not point at what can answer: %v", err)
	}
}
