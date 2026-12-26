package engine

import (
	"bytes"
	"context"
	"strings"
	"testing"

	"github.com/onembyte/kolkrabbi/internal/enginetest"
)

// stoppingCheckpointer has something to say from its turn number stops on.
type stoppingCheckpointer struct {
	enginetest.FakeCheckpointer
	stops int
}

const noSnapshots = "the snapshots have stopped"

func (c *stoppingCheckpointer) Notice() string {
	if c.Turns >= c.stops {
		return noSnapshots
	}
	return ""
}

// Whoever counts on an undo has to hear at once that there is less to put back, and once
// is enough. What was so when the session began has been said by then.
func TestATurnSaysThatTheSnapshotsStopped(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct {
		stops int
		want  []int // how often it is said, by turn
	}{
		"in the first turn":  {1, []int{1, 0, 0}},
		"in the second turn": {2, []int{0, 1, 0}},
		"before all of them": {0, []int{0, 0, 0}},
		"never":              {9, []int{0, 0, 0}},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			var out bytes.Buffer
			backend := &loggedBackend{log: &turnLog{}}
			a := New(Options{Mode: ModeCode, Model: "m", PinnedModel: true, Permission: PermissionFullAuto, Out: &out,
				Sess: enginetest.NewFakeSession("s_test", "m"), Ckpt: &stoppingCheckpointer{stops: c.stops}})
			a.SetSessionBackend(backend)
			for i, want := range c.want {
				out.Reset()
				before := 0
				backend.steps = []func() error{func() error { before = strings.Count(out.String(), noSnapshots); return nil }}
				if err := a.RunTurn(context.Background(), "go on"); err != nil {
					t.Fatal(err)
				}
				if n := strings.Count(out.String(), noSnapshots); n != want || before != want {
					t.Errorf("turn %d says it %d times, %d of them before the model is asked, and not %d:\n%s", i+1, n, before, want, &out)
				}
			}
		})
	}
}
