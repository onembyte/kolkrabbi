package cli

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/onembyte/kolkrabbi/internal/selfupdate"
)

func TestOutsideUpdateUsesUpdaterWithoutSessionOrCredentials(t *testing.T) {
	t.Parallel()
	a, out, errOut := newTestApp(t, "")
	calls := 0
	a.currentVersion = func() string { return "1.3.7" }
	a.update = func(context.Context) (selfupdate.Result, error) {
		calls++
		return selfupdate.Result{Current: "1.3.7", Latest: "1.3.7"}, nil
	}
	if code := a.main(context.Background(), []string{"update"}); code != ExitOK {
		t.Fatalf("exit=%d stdout=%q stderr=%q", code, out.String(), errOut.String())
	}
	if calls != 1 || !strings.Contains(out.String(), "Current version: 1.3.7") || !strings.Contains(out.String(), "Kolk is up to date (1.3.7)") {
		t.Fatalf("calls=%d stdout=%q", calls, out.String())
	}
	if a.main(context.Background(), []string{"update", "unexpected"}) == ExitOK || calls != 1 {
		t.Fatal("unexpected update arguments invoked the updater")
	}
	a.update = func(context.Context) (selfupdate.Result, error) { return selfupdate.Result{}, errors.New("offline") }
	if a.main(context.Background(), []string{"update"}) == ExitOK || !strings.Contains(errOut.String(), "offline") {
		t.Fatalf("updater failure was hidden: %s", errOut.String())
	}
}
