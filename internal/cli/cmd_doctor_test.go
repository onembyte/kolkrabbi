package cli

import (
	"github.com/onembyte/kolkrabbi/internal/local"

	"context"
	"regexp"
	"strings"
	"testing"
)

func TestDoctorReportsEverySection(t *testing.T) {
	t.Parallel()
	a, stdout, _ := newTestApp(t, "")
	if err := a.runDoctor(context.Background(), nil); err != nil {
		t.Fatalf("runDoctor: %v", err)
	}
	out := stdout.String()
	for _, section := range []string{"keys", "directories", "terminal", "network", "local models", "sandbox"} {
		if !strings.Contains(strings.ToLower(out), section) {
			t.Errorf("doctor never mentions %s:\n%s", section, out)
		}
	}
}

// The whole point of a diagnostic is that a person can paste it into an issue.
// It prints what it found, never what it found with.
func TestDoctorNeverPrintsKeyMaterial(t *testing.T) {
	t.Parallel()
	const key = "sk-or-v1-0123456789abcdef0123456789abcdef0123"
	a, stdout, _ := newTestApp(t, "")
	// After newTestApp, which clears it as part of isolating the environment.
	setEnv(t, "OPENROUTER_API_KEY", key)
	if err := a.runDoctor(context.Background(), nil); err != nil {
		t.Fatalf("runDoctor: %v", err)
	}
	out := stdout.String()

	if strings.Contains(out, key) {
		t.Fatal("doctor printed the API key in full")
	}
	// Not even a long prefix: the last four are what `kolk key` shows, and more
	// than that is a substring somebody can search a leaked log for.
	if strings.Contains(out, key[:20]) {
		t.Fatal("doctor printed a searchable prefix of the API key")
	}
	if !strings.Contains(out, key[len(key)-4:]) {
		t.Errorf("doctor does not identify which key is configured:\n%s", out)
	}
	if !strings.Contains(out, "OPENROUTER_API_KEY") {
		t.Errorf("doctor does not say where the key came from:\n%s", out)
	}
}

func TestDoctorSaysWhenNoKeyIsConfigured(t *testing.T) {
	t.Parallel()
	a, stdout, _ := newTestApp(t, "")
	if err := a.runDoctor(context.Background(), nil); err != nil {
		t.Fatalf("runDoctor: %v", err)
	}
	out := stdout.String()
	if !strings.Contains(out, "/key") {
		t.Errorf("a machine with no key is not told how to get one:\n%s", out)
	}
}

// Offline is the normal case for a diagnostic — someone runs it *because*
// something is not working. It must report the failure and finish, not hang and
// not error out of the command.
func TestDoctorFinishesWithNoNetwork(t *testing.T) {
	t.Parallel()
	a, stdout, _ := newTestApp(t, "")
	setEnv(t, "OPENROUTER_BASE_URL", unroutableBaseURL)

	if err := a.runDoctor(context.Background(), nil); err != nil {
		t.Fatalf("doctor failed the command because the network was down: %v", err)
	}
	out := stdout.String()
	if !strings.Contains(out, "✗") && !strings.Contains(strings.ToLower(out), "unreachable") {
		t.Errorf("doctor did not report the network as unreachable:\n%s", out)
	}
	if !strings.Contains(strings.ToLower(out), "terminal") {
		t.Errorf("doctor stopped at the failing check instead of finishing:\n%s", out)
	}
}

// Every line is going into a bug report, so none of them may contain an
// absolute home path that names the person who ran it.
func TestDoctorDoesNotLeakTheUsersName(t *testing.T) {
	t.Parallel()
	a, stdout, _ := newTestApp(t, "")
	if err := a.runDoctor(context.Background(), nil); err != nil {
		t.Fatalf("runDoctor: %v", err)
	}
	if regexp.MustCompile(`/(home|Users)/[a-z]`).MatchString(stdout.String()) {
		t.Errorf("doctor printed an absolute home path:\n%s", stdout.String())
	}
}

// Tool schemas are sent on every request of every turn — the one cost paid per
// turn forever — so a diagnostic that lists what this machine is spending
// should say what they cost.
func TestDoctorReportsWhatSchemasCost(t *testing.T) {
	t.Parallel()
	a, stdout, _ := newTestApp(t, "")
	if err := a.runDoctor(context.Background(), nil); err != nil {
		t.Fatalf("runDoctor: %v", err)
	}
	out := stdout.String()
	if !strings.Contains(out, "of schema on every request") {
		t.Errorf("doctor does not report the schema cost:\n%s", out)
	}
	if !strings.Contains(out, "6 tools") {
		t.Errorf("doctor does not say how many tools are sent:\n%s", out)
	}
}

// E3a. The doctor is where someone finds out why no local model is listed.
// Each state has to be told apart, and the absent case has to name the
// install line without running it — "no effort" still hides one effort.
func TestDoctorTellsTheThreeOllamaStatesApart(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		host local.Host
		want []string
	}{
		{local.Host{State: local.HostRunning, Addr: "127.0.0.1:11434", Version: "0.33.1"}, []string{"0.33.1", "127.0.0.1:11434", "never stops"}},
		{local.Host{State: local.HostInstalled, Binary: "/opt/ollama"}, []string{"/opt/ollama", "not running"}},
		{local.Host{State: local.HostAbsent}, []string{"not installed", "ollama.com", "install it with"}},
	} {
		a, stdout, _ := newTestApp(t, "")
		a.discoverHost = func(context.Context) local.Host { return tc.host }
		if err := a.runDoctor(context.Background(), nil); err != nil {
			t.Fatal(err)
		}
		for _, want := range tc.want {
			if !strings.Contains(stdout.String(), want) {
				t.Errorf("state %s: doctor output lacks %q:\n%s", tc.host.State, want, stdout.String())
			}
		}
	}
	// And the absent case must not run anything: the hint is text.
	a, stdout, _ := newTestApp(t, "")
	_ = a.runDoctor(context.Background(), nil)
	if strings.Contains(stdout.String(), "installing") || strings.Contains(stdout.String(), "installed ollama") {
		t.Fatalf("doctor claims to have installed something:\n%s", stdout.String())
	}
}

// The sandbox section says what would enforce a policy here and whether a
// network deny could be kept -- machine facts, so a pasted /doctor explains
// why /sandbox on did or did not take.
func TestDoctorReportsTheSandboxMechanism(t *testing.T) {
	t.Parallel()
	a, stdout, _ := newTestApp(t, "")
	if err := a.runDoctor(context.Background(), nil); err != nil {
		t.Fatal(err)
	}
	out := stdout.String()
	i := strings.Index(out, "\nsandbox\n")
	if i < 0 {
		t.Fatalf("no sandbox section:\n%s", out)
	}
	section := out[i:]
	if !strings.Contains(section, "network deny") {
		t.Fatalf("sandbox section must say whether a network deny is enforceable:\n%s", section)
	}
	if !strings.Contains(section, "seatbelt") && !strings.Contains(section, "landlock") && !strings.Contains(section, "no sandbox mechanism") {
		t.Fatalf("sandbox section must name the mechanism or its absence:\n%s", section)
	}
}
