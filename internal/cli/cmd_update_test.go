package cli

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/onembyte/kolkrabbi/internal/config"
	"github.com/onembyte/kolkrabbi/internal/engine"
	"github.com/onembyte/kolkrabbi/internal/selfupdate"
	"github.com/onembyte/kolkrabbi/internal/session"
)

// A restart is a process replacement, so the conditions under which it happens
// are worth pinning: only in a session, only after a real update, and only when
// the user asked for it.
func TestUpdateArmsARestartOnlyWhenConfigured(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name      string
		setting   *bool
		inSession bool
		updated   bool
		wantArmed bool
	}{
		{"off by default", nil, true, true, false},
		{"explicitly off", boolPtr(false), true, true, false},
		{"on, in session, updated", boolPtr(true), true, true, true},
		{"on but nothing was updated", boolPtr(true), true, false, false},
		{"on but not in a session", boolPtr(true), false, true, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dirs := storeFirstRunKey(t)
			if tc.setting != nil {
				if err := config.Save(dirs.ConfigFile(), &config.Config{AutoRestartAfterUpdate: tc.setting}); err != nil {
					t.Fatal(err)
				}
			}
			a, _, _ := newTestApp(t, "")
			a.currentVersion = func() string { return "1.0.0" }
			a.update = func(context.Context) (selfupdate.Result, error) {
				return selfupdate.Result{Current: "1.0.0", Latest: "1.1.0", Updated: tc.updated, Path: "/tmp/kolk"}, nil
			}
			if err := a.applyUpdate(context.Background(), tc.inSession); err != nil {
				t.Fatal(err)
			}
			if armed := a.restartInto != ""; armed != tc.wantArmed {
				t.Fatalf("armed = %v, want %v", armed, tc.wantArmed)
			}
		})
	}
}

// The restart has to land the user back where they were, or it is just an exit.
func TestRestartCarriesTheSessionModeEffortAndTier(t *testing.T) {
	t.Parallel()
	a, _, _ := newTestApp(t, "")
	a.restartInto = "1.1.0"
	a.executablePath = func() (string, error) { return "/usr/local/bin/kolk", nil }

	var gotPath string
	var gotArgs []string
	a.replaceSelf = func(path string, args []string, _ []string) error {
		gotPath, gotArgs = path, args
		return nil
	}

	agent := &engine.Agent{}
	agent.Mode, agent.Effort, agent.Permission = "agent", "high", engine.PermissionAutoApprove
	a.performRestart(agent)

	if gotPath != "/usr/local/bin/kolk" {
		t.Fatalf("path = %q", gotPath)
	}
	joined := strings.Join(gotArgs, " ")
	for _, want := range []string{"--mode agent", "--effort high", "--permission auto-approve"} {
		if !strings.Contains(joined, want) {
			t.Fatalf("restart args %q dropped %q", joined, want)
		}
	}
}

// A restart that cannot happen must say so: silently continuing on the old
// version while having announced the new one is the one unacceptable outcome.
func TestRestartFailureIsReported(t *testing.T) {
	t.Parallel()
	a, _, errOut := newTestApp(t, "")
	a.restartInto = "1.1.0"
	a.executablePath = func() (string, error) { return "/usr/local/bin/kolk", nil }
	a.replaceSelf = func(string, []string, []string) error { return errors.New("permission denied") }

	a.performRestart(&engine.Agent{})
	if !strings.Contains(errOut.String(), "could not restart") || !strings.Contains(errOut.String(), "Run kolk again") {
		t.Fatalf("silent restart failure: %q", errOut.String())
	}
}

func boolPtr(v bool) *bool { return &v }

// A session where `/update` was the first thing typed has no messages and was
// never written: sessions save after every step, and there was no step. A
// restart that names that id sends the new binary to a file that does not
// exist, which is exactly what the owner saw on 2026-09-06. The restart must
// start fresh instead, keeping the model the user had chosen.
func TestRestartDoesNotResumeASessionThatWasNeverSaved(t *testing.T) {
	t.Parallel()
	a, _, _ := newTestApp(t, "")
	a.restartInto = "1.1.0"
	a.executablePath = func() (string, error) { return "/usr/local/bin/kolk", nil }
	var gotArgs []string
	a.replaceSelf = func(_ string, args []string, _ []string) error {
		gotArgs = args
		return nil
	}

	d, err := a.resolve()
	if err != nil {
		t.Fatal(err)
	}
	if err := d.EnsureData(); err != nil {
		t.Fatal(err)
	}
	unsaved := session.New(d.Sessions(), "openrouter/some-model")
	agent := &engine.Agent{Options: engine.Options{Sess: unsaved}}
	agent.Mode = "chat"
	a.performRestart(agent)

	joined := strings.Join(gotArgs, " ")
	if strings.Contains(joined, "--session") {
		t.Fatalf("restart args %q resume a session that was never written", joined)
	}
	if !strings.Contains(joined, "--model openrouter/some-model") {
		t.Fatalf("restart args %q dropped the chosen model", joined)
	}

	// The same session, once saved, is resumed by id: the conversation is on
	// disk and the new binary can read it.
	if err := unsaved.Save(); err != nil {
		t.Fatal(err)
	}
	a.performRestart(agent)
	if joined := strings.Join(gotArgs, " "); !strings.Contains(joined, "--session "+unsaved.SessionID()) {
		t.Fatalf("restart args %q do not resume the saved session", joined)
	}
}
