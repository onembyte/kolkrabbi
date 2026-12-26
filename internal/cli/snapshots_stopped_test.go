package cli

import (
	"bytes"
	"context"
	"path/filepath"
	"strings"
	"testing"

	"github.com/onembyte/kolkrabbi/internal/enginetest"
	"github.com/onembyte/kolkrabbi/internal/provider"
)

// From then on an undo has nothing of what a command does, so the person has to know.
func TestASessionSaysThatItsSnapshotsStopped(t *testing.T) {
	t.Parallel()
	_, store, project, ag := repositoryAgent(t)
	steps := make([]enginetest.Step, 9) // the session is named by the model as well
	for i := range steps {
		steps[i].Text = "done"
	}
	srv := enginetest.New(steps...)
	t.Cleanup(srv.Close)
	ag.SetSessionBackend(provider.NewCompatibleClient(srv.URL))
	var out bytes.Buffer
	ag.Out = &out
	says := func() bool {
		out.Reset()
		if err := ag.RunTurn(context.Background(), "go on"); err != nil {
			t.Fatal(err)
		}
		return strings.Contains(out.String(), store.Notice()) && strings.Contains(out.String(), "index.lock")
	}
	if says() {
		t.Fatalf("nothing is wrong yet:\n%s", &out)
	}
	put(t, filepath.Join(storeBeside(project), "shadow.git"), "index.lock", "")
	if !says() {
		t.Errorf("it does not say that the snapshots stopped, which they did for this: %q\n%s", store.Notice(), &out)
	}
	if says() {
		t.Errorf("it says so again:\n%s", &out)
	}
}
