package cli

import (
	"context"
	"path/filepath"
	"strings"
	"testing"

	"github.com/onembyte/kolkrabbi/internal/paths"
	"github.com/onembyte/kolkrabbi/internal/provider"
)

func TestPlansListsAndFiltersProviderPlans(t *testing.T) {
	t.Parallel()
	a, out, errOut := newTestApp(t, "")
	if code := runRetiredVerb(t, a, "plans", "gemini"); code != ExitOK {
		t.Fatalf("plans exit = %d, stderr = %q", code, errOut.String())
	}

	got := out.String()
	if !strings.Contains(got, "Google AI Pro") || strings.Contains(got, "Claude Max") {
		t.Fatalf("filtered plans output = %q", got)
	}
}

func TestSlashPlansListsAndFiltersProviderPlans(t *testing.T) {
	t.Parallel()
	a, ag, out := replFixture(t, "")
	if a.slash(context.Background(), ag, "/plans pro") {
		t.Fatal("/plans must not exit the REPL")
	}
	if got := out.String(); !strings.Contains(got, "Google AI Pro") ||
		!strings.Contains(got, "ChatGPT Pro") {
		t.Fatalf("slash plans output = %q", got)
	}
}

func TestPlansShowsEnabledConnectorStatus(t *testing.T) {
	t.Parallel()
	dirs := isolateHome(t)
	if err := dirs.EnsureData(); err != nil {
		t.Fatal(err)
	}
	if err := provider.SaveConnector(context.Background(), dirs.ConnectorsFile(), provider.Connector{
		Provider: "google", Plan: "Google AI Pro", Name: "gemini",
		LoginOwner: "provider-cli", Enabled: true, Verified: true,
	}); err != nil {
		t.Fatal(err)
	}
	a, out, errOut := newTestApp(t, "")
	if code := runRetiredVerb(t, a, "plans", "gemini"); code != ExitOK {
		t.Fatalf("plans exit = %d, stderr = %q", code, errOut.String())
	}
	if !strings.Contains(out.String(), "enabled") {
		t.Fatalf("plans output does not show enabled connector: %q", out.String())
	}
}

func TestPlansLoginUsesHandoverAndPersistsMetadata(t *testing.T) {
	t.Parallel()
	a, out, errOut := newTestApp(t, "")
	var gotExecutable string
	var gotArgs []string
	a.handover = func(_ context.Context, executable string, args []string, dir string) error {
		gotExecutable = executable
		gotArgs = args
		// The rule is that kolk hands over no credential input, not that it
		// hands over no arguments: it must name the login subcommand, or the
		// bare executable opens the provider's whole application instead.
		for _, arg := range args {
			if strings.ContainsAny(arg, "=/\\") || len(arg) > 16 {
				t.Fatalf("handover arg %q looks like a credential or a path", arg)
			}
		}
		if dir != "" {
			t.Fatalf("handover dir=%q, want the user's own working directory", dir)
		}
		return nil
	}
	if code := runRetiredVerb(t, a, "plans", "login", "anthropic", "Claude", "Max"); code != ExitOK {
		t.Fatalf("plans login exit = %d, stderr = %q", code, errOut.String())
	}
	if gotExecutable != "claude" || !strings.Contains(out.String(), "Claude Max recorded") {
		t.Fatalf("handover/output = %q, executable=%q", out.String(), gotExecutable)
	}
	// `claude` alone opens Claude Code. The login has to be the subcommand that
	// signs in and exits, which is the whole point of this hand-off.
	if strings.Join(gotArgs, " ") != "auth login" {
		t.Fatalf("handover args = %v, want the login subcommand", gotArgs)
	}
	dirs, err := a.locate()
	if err != nil {
		t.Fatal(err)
	}
	manifest, err := provider.LoadConnectors(dirs.ConnectorsFile())
	if err != nil || len(manifest.Connectors) != 1 || !manifest.Connectors[0].Enabled {
		t.Fatalf("saved connector = %+v, err=%v", manifest.Connectors, err)
	}
}

// isolateConnectorState keeps every plan test off the developer's real
// connector manifest. Without it a login test writes a fake enabled connector
// into the machine running the suite.
//
// Each call starts over with an empty profile, unlike isolateHome: a test that
// walks several cases, or compares a used profile with a new one, asks again.
func isolateConnectorState(t *testing.T) paths.Dirs {
	t.Helper()
	base := t.TempDir()
	setEnv(t, paths.EnvDataDir, filepath.Join(base, "data"))
	setEnv(t, paths.EnvConfigDir, filepath.Join(base, "config"))
	setEnv(t, paths.EnvCacheDir, filepath.Join(base, "cache"))
	return isolateHome(t)
}

// A provider CLI that exits 0 has not proved anything: the user may have quit
// the login without signing in. Kolkrabbi records what it saw, not what it
// hopes happened.
func TestPlansLoginRecordsAnUnverifiedConnector(t *testing.T) {
	t.Parallel()
	dirs := isolateConnectorState(t)
	a, out, errOut := newTestApp(t, "")
	a.handover = func(context.Context, string, []string, string) error { return nil }

	if code := runRetiredVerb(t, a, "plans", "login", "anthropic", "Claude", "Max"); code != ExitOK {
		t.Fatalf("plans login exit = %d, stderr = %q", code, errOut.String())
	}

	manifest, err := provider.LoadConnectors(dirs.ConnectorsFile())
	if err != nil || len(manifest.Connectors) != 1 {
		t.Fatalf("manifest = %+v, err = %v", manifest, err)
	}
	connector := manifest.Connectors[0]
	if !connector.Enabled {
		t.Fatal("a clean login must record the connector")
	}
	if connector.Verified {
		t.Fatal("a clean exit was recorded as a verified login")
	}
	if !strings.Contains(out.String(), "not proof") {
		t.Fatalf("output = %q, want it to say what a clean exit does and does not prove", out.String())
	}
}

func TestPlansMarksAnUnverifiedConnectorAsSuch(t *testing.T) {
	t.Parallel()
	dirs := isolateConnectorState(t)
	if err := provider.SaveConnector(context.Background(), dirs.ConnectorsFile(), provider.Connector{
		Provider: "anthropic", Plan: "Claude Max", Name: "claude",
		LoginOwner: "provider-cli", Enabled: true,
	}); err != nil {
		t.Fatal(err)
	}
	a, out, errOut := newTestApp(t, "")

	if code := runRetiredVerb(t, a, "plans", "claude"); code != ExitOK {
		t.Fatalf("plans exit = %d, stderr = %q", code, errOut.String())
	}
	got := out.String()
	if !strings.Contains(got, "unverified") {
		t.Fatalf("plans output = %q, want the unverified state", got)
	}
	if !strings.Contains(got, "answers a turn") {
		t.Fatalf("plans output = %q, want an explanation of what unverified means", got)
	}
}

// V34.4c.1b.ii: the keyed vendor rows say whether kolk holds their key, and
// Google has a keyed row beside its unsupported subscription rows, since the
// documented path to Gemini is an API key on the OpenAI-compatible endpoint.
func TestPlansShowsWhetherAKeyedVendorHasItsKey(t *testing.T) {
	t.Parallel()
	d := isolateHome(t)
	setEnv(t, "XAI_API_KEY", "")
	a, out, _ := newTestApp(t, "")
	if code := runRetiredVerb(t, a, "plans"); code != ExitOK {
		t.Fatalf("plans exit = %d", code)
	}
	got := out.String()
	xai := lineWith(got, "xai")
	if !strings.Contains(xai, "no key") {
		t.Fatalf("xai row without a key = %q, want 'no key'", xai)
	}
	gemini := lineWith(got, "gemini-api")
	if gemini == "" || !strings.Contains(gemini, "API key") || !strings.Contains(gemini, "no key") {
		t.Fatalf("google keyed row = %q, want an API-key row saying 'no key'", gemini)
	}

	setEnv(t, "XAI_API_KEY", "xai-"+strings.Repeat("0", 24))
	a, out, _ = newTestApp(t, "")
	if code := runRetiredVerb(t, a, "plans", "xai"); code != ExitOK {
		t.Fatalf("plans exit = %d", code)
	}
	if xai := lineWith(out.String(), "xai"); !strings.Contains(xai, "key set") {
		t.Fatalf("xai row with a key = %q, want 'key set'", xai)
	}
	_ = d
}

func lineWith(text, needle string) string {
	for _, line := range strings.Split(text, "\n") {
		if strings.Contains(line, needle) {
			return line
		}
	}
	return ""
}
