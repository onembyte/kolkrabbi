package cli

import (
	"context"
	"strings"
	"testing"

	"github.com/onembyte/kolkrabbi/internal/config"
	"github.com/onembyte/kolkrabbi/internal/engine"
	"github.com/onembyte/kolkrabbi/internal/provider/agentcli"
	"github.com/onembyte/kolkrabbi/internal/session"
)

// /config lists mode and effort as settings, and startup did not read them:
// the list said high while every session started at medium.
func TestANewSessionStartsAtTheSavedEffortAndMode(t *testing.T) {
	t.Parallel()
	storeFirstRunKey(t)
	a, _, _ := newTestApp(t, "")
	for _, args := range [][]string{{"set", "effort", "high"}, {"set", "mode", "chat"}} {
		if err := a.runConfig(context.Background(), args); err != nil {
			t.Fatal(err)
		}
	}
	for _, tc := range []struct {
		name         string
		o            options
		effort, mode string
	}{
		{"saved", options{}, engine.EffortHigh, engine.ModeChat},
		{"a flag wins", options{effort: "low", mode: engine.ModeAgent}, engine.EffortLow, engine.ModeAgent},
	} {
		next, _, errOut := newTestApp(t, "")
		ag, err := next.newAgent(context.Background(), &tc.o)
		if err != nil {
			t.Fatal(err)
		}
		if ag.Effort != tc.effort || ag.Mode != tc.mode {
			t.Errorf("%s: started at %s effort in %s mode, want %s and %s", tc.name, ag.Effort, ag.Mode, tc.effort, tc.mode)
		}
		// Recorded, so a resume continues at them.
		if ag.Sess.SessionEffort() != tc.effort || ag.Sess.SessionMode() != tc.mode {
			t.Errorf("%s: the session records %s and %s", tc.name, ag.Sess.SessionEffort(), ag.Sess.SessionMode())
		}
		if strings.Contains(errOut.String(), "config:") {
			t.Errorf("%s: it warned about a good setting: %s", tc.name, errOut)
		}
	}
}

// What a session was left at is the more recent choice.
func TestAResumedSessionKeepsItsOwnEffortAndMode(t *testing.T) {
	t.Parallel()
	dirs := storeFirstRunKey(t)
	if err := dirs.EnsureData(); err != nil {
		t.Fatal(err)
	}
	stored := session.New(dirs.Sessions(), "vendor/model")
	stored.SetEffort(engine.EffortLow)
	stored.SetMode(engine.ModeCode)
	if err := stored.Save(); err != nil {
		t.Fatal(err)
	}
	if err := config.Save(dirs.ConfigFile(), &config.Config{Effort: engine.EffortMax, Mode: engine.ModeAgent}); err != nil {
		t.Fatal(err)
	}
	a, _, _ := newTestApp(t, "")
	ag, err := a.newAgent(context.Background(), &options{session: stored.ID})
	if err != nil {
		t.Fatal(err)
	}
	if ag.Effort != engine.EffortLow || ag.Mode != engine.ModeCode {
		t.Errorf("resumed at %s effort in %s mode, want what it was left at: low and code", ag.Effort, ag.Mode)
	}
}

// The file can be edited by hand. A word startup does not know is said once
// and passed over; a session never opens in a mode that does not exist.
func TestASavedDialStartupDoesNotKnowIsSaidAndPassedOver(t *testing.T) {
	t.Parallel()
	dirs := storeFirstRunKey(t)
	if err := config.Save(dirs.ConfigFile(), &config.Config{Effort: "hihg", Mode: "plan"}); err != nil {
		t.Fatal(err)
	}
	a, _, errOut := newTestApp(t, "")
	ag, err := a.newAgent(context.Background(), &options{})
	if err != nil {
		t.Fatal(err)
	}
	if ag.Effort != engine.EffortMedium || ag.Mode != engine.ModeCode {
		t.Errorf("started at %s effort in %s mode, want the defaults", ag.Effort, ag.Mode)
	}
	for _, want := range []string{
		`config: unknown effort "hihg" (low|medium|high|max|ultra); using medium`,
		`config: unknown mode "plan" (chat|code|agent); using code`,
	} {
		if strings.Count(errOut.String(), want) != 1 {
			t.Errorf("startup did not say once %q:\n%s", want, errOut)
		}
	}
}

// A vendor CLI has its own default effort, and an effort nobody chose is not
// kolk's to send. One that was saved is.
func TestAVendorCLIIsSentOnlyAnEffortSomebodyChose(t *testing.T) {
	t.Parallel()
	for saved, want := range map[string]string{"": "", "hihg": "", "high": "high"} {
		t.Run("saved "+saved, func(t *testing.T) {
			t.Parallel()
			dirs := storeFirstRunKey(t)
			enablePlanConnector(t, dirs)
			if err := config.Save(dirs.ConfigFile(), &config.Config{Effort: saved}); err != nil {
				t.Fatal(err)
			}
			a, _, _ := newTestApp(t, "")
			ag, err := a.newAgent(context.Background(), &options{model: "claude-opus"})
			if err != nil {
				t.Fatal(err)
			}
			backend, ok := ag.Backend.(*verifyingBackend)
			if !ok {
				t.Fatalf("backend = %T, want the subscription's", ag.Backend)
			}
			if inner, ok := backend.inner.(*agentcli.ClaudeBackend); !ok || inner.Effort != want {
				t.Errorf("the vendor is sent effort %q, want %q", inner.Effort, want)
			}
		})
	}
}
