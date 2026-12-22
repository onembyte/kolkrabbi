package cli

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os/exec"
	"regexp"
	"strings"
	"testing"

	"github.com/onembyte/kolkrabbi/internal/config"
	"github.com/onembyte/kolkrabbi/internal/keystore"
	"github.com/onembyte/kolkrabbi/internal/local"
	"github.com/onembyte/kolkrabbi/internal/provider"
	"github.com/onembyte/kolkrabbi/internal/redact"
	"github.com/onembyte/kolkrabbi/internal/secret"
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

// The network check is about the address the session uses, wherever that was
// set. It used to ask OpenRouter for everyone who had not set the variable, and
// told a person whose own server was down that the network was fine.
func TestDoctorChecksTheAddressTheSessionUses(t *testing.T) {
	t.Parallel()
	const unused = "http://127.0.0.1:1/unused"
	for name, tc := range map[string]struct {
		flag, env, saved string
		want             string
	}{
		"the flag":     {"HERE", unused, unused, "--base-url"},
		"the variable": {"", "HERE", unused, "OPENROUTER_BASE_URL"},
		"the settings": {"", "", "HERE", "base_url in "},
	} {
		for state, status := range map[string]string{"up": "answered HTTP 200", "down": "unreachable"} {
			t.Run(name+", "+state, func(t *testing.T) {
				t.Parallel()
				server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
					_, _ = w.Write([]byte(`{"data":[{"id":"tiny"}]}`))
				}))
				defer server.Close()
				here := func(address string) string { return strings.Replace(address, "HERE", server.URL+"/v1", 1) }
				d := isolateHome(t)
				if err := config.Save(d.ConfigFile(), &config.Config{BaseURL: here(tc.saved)}); err != nil {
					t.Fatal(err)
				}
				setEnv(t, "OPENROUTER_BASE_URL", here(tc.env))
				a, out, _ := newTestApp(t, "")
				if _, err := a.newAgent(context.Background(), &options{baseURL: here(tc.flag)}); err != nil {
					t.Fatal(err)
				}
				if state == "down" {
					server.Close()
				}
				out.Reset()
				a.doctorNetwork(context.Background())
				want := tc.want
				if want == "base_url in " {
					want += d.ConfigFile()
				}
				for _, say := range []string{server.URL + "/v1 " + status, want} {
					if !strings.Contains(out.String(), say) {
						t.Errorf("/doctor does not say %q:\n%s", say, out)
					}
				}
			})
		}
	}
}

func TestDoctorSaysNothingOfAnAddressNobodySet(t *testing.T) {
	t.Parallel()
	setEnv(t, "OPENROUTER_BASE_URL", "")
	a, out, _ := newTestApp(t, "")
	ctx, cancel := context.WithCancel(context.Background())
	cancel() // so that nothing is asked
	a.doctorNetwork(ctx)
	if !strings.Contains(out.String(), provider.DefaultBaseURL+" unreachable") || strings.Contains(out.String(), "comes from") {
		t.Errorf("/doctor said:\n%s", out)
	}
}

// A session on a local model opens beside an address kolk refuses. /doctor is
// where the person finds out, and where it is set.
func TestDoctorSaysWhereARefusedAddressIsSet(t *testing.T) {
	t.Parallel()
	d := saveWithPassword(t)
	setEnv(t, "OPENROUTER_BASE_URL", "")
	a, out, _ := newTestApp(t, "")
	a.doctorNetwork(context.Background())
	for _, want := range []string{"refused", d.ConfigFile(), "/config unset base_url"} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("/doctor does not say %q:\n%s", want, out)
		}
	}
	if strings.Contains(out.String(), "hunter2") {
		t.Errorf("/doctor printed the password:\n%s", out)
	}
	for _, line := range strings.Split(strings.TrimRight(out.String(), "\n"), "\n") {
		if !strings.HasPrefix(line, "  ") {
			t.Errorf("a line of the report is not indented: %q", line)
		}
	}
}

// What /doctor says of the keys is what kolk would use: the same places, in the
// same order. It had a lookup of its own, which read vendor keys from a file
// nothing writes and could not read the keychain.
func TestDoctorListsTheKeysKolkWouldUse(t *testing.T) {
	t.Parallel()
	const (
		gatewayKey = "sk-or-v1-mmmmmmmmmmmmmmmmmmmmgate"
		vendorKey  = "AIzaSyDoctorListsTheKeysKolkWouldsave"
		otherKey   = "AIzaSyDoctorListsTheKeysKolkWouldvars"
	)
	for name, tc := range map[string]struct {
		saved    map[string]string // provider to key
		keychain bool              // moved there with /key --backend
		broken   bool              // and the keychain then stops answering
		env      map[string]string
		want     []string // one per line about a key, in order
	}{
		"nothing": {want: []string{"✗ openrouter no key found"}},
		"saved": {
			saved: map[string]string{"openrouter": gatewayKey, "google": vendorKey},
			want:  []string{"✓ openrouter " + redact.Mask(gatewayKey) + " from store (file)", "✓ google " + redact.Mask(vendorKey) + " from store (file)"},
		},
		"in the keychain": {
			saved: map[string]string{"openrouter": gatewayKey, "google": vendorKey}, keychain: true,
			want: []string{"✓ openrouter " + redact.Mask(gatewayKey) + " from store (keychain)", "✓ google " + redact.Mask(vendorKey) + " from store (keychain)"},
		},
		"in a keychain that does not answer": {
			saved: map[string]string{"openrouter": gatewayKey, "google": vendorKey}, keychain: true, broken: true,
			want: []string{"✗ openrouter", "✗ google"},
		},
		"the vendor's variable before a saved key": {
			saved: map[string]string{"google": vendorKey}, env: map[string]string{"GEMINI_API_KEY": otherKey},
			want: []string{"✗ openrouter no key found", "✓ google " + redact.Mask(otherKey) + " from GEMINI_API_KEY"},
		},
		"KOLK_API_KEY before everything": {
			saved: map[string]string{"google": vendorKey}, env: map[string]string{"GEMINI_API_KEY": otherKey, "KOLK_API_KEY": gatewayKey},
			want: []string{"✓ openrouter " + redact.Mask(gatewayKey) + " from KOLK_API_KEY", "✓ google " + redact.Mask(gatewayKey) + " from KOLK_API_KEY", "✓ xai " + redact.Mask(gatewayKey) + " from KOLK_API_KEY"},
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			d := isolateHome(t)
			for key, value := range tc.env {
				setEnv(t, key, value)
			}
			a, out, _ := newTestApp(t, "")
			play := &playSecurity{}
			a.keychainSpawner = play
			for vendor, key := range tc.saved {
				if err := keystore.NewFileStore(d.CredentialsFile()).Set(context.Background(), keystore.Ref{Provider: vendor}, secret.New(key)); err != nil {
					t.Fatal(err)
				}
				if tc.keychain {
					if err := a.runKey(context.Background(), nil, []string{"--backend", "keychain", vendor}); err != nil {
						t.Fatal(err)
					}
				}
			}
			if tc.broken {
				a.keychainSpawner = silentKeychain{play}
			}
			out.Reset()
			a.doctorKeys(context.Background())
			var said []string
			for _, line := range strings.Split(out.String(), "\n") {
				if line = strings.Join(strings.Fields(line), " "); strings.HasPrefix(line, "✓") || strings.HasPrefix(line, "✗") {
					said = append(said, line)
				}
			}
			for i, want := range tc.want {
				if i >= len(said) || !strings.HasPrefix(said[i], want) {
					t.Errorf("line %d is not %q:\n%s", i+1, want, out)
				}
			}
			if len(said) > len(tc.want) {
				t.Errorf("it says more than %q:\n%s", tc.want, out)
			}
			for _, remedy := range []string{"`/key openrouter`", "`/key google`"} {
				if tc.broken && !strings.Contains(out.String(), remedy) {
					t.Errorf("a keychain that does not answer comes without its remedy %s:\n%s", remedy, out)
				}
			}
			for _, key := range []string{gatewayKey, vendorKey, otherKey} {
				if strings.Contains(out.String(), key) {
					t.Errorf("a whole key is on the screen:\n%s", out)
				}
			}
		})
	}
}

// silentKeychain is a keychain whose program is not there any more.
type silentKeychain struct{ *playSecurity }

func (silentKeychain) LookPath(string) (string, error) { return "", exec.ErrNotFound }
