package cli

import (
	"context"
	"os"
	"strings"
	"testing"

	"github.com/onembyte/kolkrabbi/internal/config"
	"github.com/onembyte/kolkrabbi/internal/paths"
	"github.com/onembyte/kolkrabbi/internal/provider"
)

// A base URL of the form https://token@host is how a credential ends up in
// shell history, in ps, in config in clear, and -- because net/http sends
// userinfo as Basic auth -- on the wire to whatever host the URL names. kolk
// refuses it wherever a base URL can arrive, and says why and what to do.
func TestABaseURLCarryingCredentialsIsRefusedBeforeAnyClientExists(t *testing.T) {
	t.Parallel()
	d := storeFirstRunKey(t)
	for _, endpoint := range []string{
		"http://sk-token-here@host.invalid/v1",
		"https://user:password@host.invalid/v1",
		"https://user:password@openrouter.ai/api/v1",
	} {
		client, err := providerClientForEndpoint(context.Background(), endpoint, d.CredentialsFile(), getenvOf(t))
		if err == nil {
			t.Fatalf("%s was accepted; client BaseURL=%q", endpoint, client.BaseURL)
		}
		if strings.Contains(err.Error(), "password") && strings.Contains(err.Error(), "user:password") {
			t.Fatalf("the refusal echoes the credential: %v", err)
		}
		if !strings.Contains(err.Error(), "/key") {
			t.Fatalf("the refusal does not say where a credential belongs: %v", err)
		}
	}
}

// The saved setting is the durable one: refused at the moment of saving, so a
// credential never lands in config.toml at all.
func TestConfigSetBaseURLRefusesACredentialedURL(t *testing.T) {
	t.Parallel()
	d := isolateHome(t)
	a, _, errOut := newTestApp(t, "")
	if code := runRetiredVerb(t, a, "config", "set-base-url", "https://sk-token-here@host.invalid/v1"); code == ExitOK {
		t.Fatal("a base URL carrying a credential was saved")
	}
	if !strings.Contains(errOut.String(), "/key") {
		t.Fatalf("the refusal does not say where a credential belongs: %s", errOut)
	}
	if body, err := os.ReadFile(d.ConfigFile()); err == nil && strings.Contains(string(body), "sk-token-here") {
		t.Fatalf("the credential reached the config file: %s", body)
	}
}

// /doctor reads OPENROUTER_BASE_URL straight from the environment; with a
// credential in it, the report must refuse rather than print the URL.
func TestDoctorRefusesACredentialedBaseURLInsteadOfPrintingIt(t *testing.T) {
	t.Parallel()
	isolateHome(t)
	setEnv(t, "OPENROUTER_BASE_URL", "https://sk-token-here@host.invalid/v1")
	a, out, _ := newTestApp(t, "")
	a.doctorNetwork(context.Background())
	if strings.Contains(out.String(), "sk-token-here") {
		t.Fatalf("/doctor printed the credential:\n%s", out)
	}
	if !strings.Contains(out.String(), "refus") {
		t.Fatalf("/doctor did not say it refused the URL:\n%s", out)
	}
}

// There are two ways to save the address, and one of them used to skip the
// check: the password reached the file, and the next start refused it.
func TestNeitherWayOfSavingABaseURLKeepsAPassword(t *testing.T) {
	t.Parallel()
	for _, args := range [][]string{{"set", "base_url"}, {"set-base-url"}} {
		for _, endpoint := range []string{"https://user:hunter2@host.invalid/v1", "https://user:hunt#er2@host.invalid/v1"} {
			t.Run(args[0]+" "+endpoint, func(t *testing.T) {
				t.Parallel()
				d := isolateHome(t)
				a, out, _ := newTestApp(t, "")
				err := a.runConfig(context.Background(), append(args, endpoint))
				if err == nil || !strings.Contains(err.Error(), "/key") {
					t.Errorf("err = %v, want a refusal that says where a key belongs", err)
				}
				if out.Len() != 0 {
					t.Errorf("it also said %q", out)
				}
				if body, err := os.ReadFile(d.ConfigFile()); err == nil {
					t.Errorf("a refusal wrote the settings: %s", body)
				}
			})
		}
	}
}

func TestDoctorDoesNotPrintAPasswordItCannotParse(t *testing.T) {
	t.Parallel()
	setEnv(t, "OPENROUTER_BASE_URL", "https://user:hunt%er2@host.invalid/v1")
	a, out, _ := newTestApp(t, "")
	a.doctorNetwork(context.Background())
	if strings.Contains(out.String(), "er2") || !strings.Contains(out.String(), "refus") {
		t.Fatalf("/doctor said:\n%s", out)
	}
}

const savedWithPassword = "https://user:hunter2@host.invalid/v1"

// saveWithPassword leaves the settings as v1.3.7 could: its /config set took an
// address with a password in it.
func saveWithPassword(t *testing.T) paths.Dirs {
	t.Helper()
	d := isolateHome(t)
	if err := config.Save(d.ConfigFile(), &config.Config{BaseURL: savedWithPassword}); err != nil {
		t.Fatal(err)
	}
	return d
}

func TestAPasswordAlreadySavedIsNeverShown(t *testing.T) {
	t.Parallel()
	for _, args := range [][]string{{}, {"show"}, {"base_url"}, {"get", "base_url"}} {
		t.Run(strings.Join(args, " "), func(t *testing.T) {
			t.Parallel()
			saveWithPassword(t)
			a, out, _ := newTestApp(t, "")
			if err := a.runConfig(context.Background(), args); err != nil {
				t.Fatal(err)
			}
			if strings.Contains(out.String(), "hunter2") {
				t.Errorf("the password is on the screen:\n%s", out)
			}
			// What is wrong, with which host, and what to do about it.
			for _, want := range []string{"…@host.invalid/v1", "username or password", "/config unset base_url"} {
				if !strings.Contains(out.String(), want) {
					t.Errorf("it does not say %q:\n%s", want, out)
				}
			}
		})
	}
	t.Run("the settings picker", func(t *testing.T) {
		t.Parallel()
		saveWithPassword(t)
		a, _, _ := newTestApp(t, "")
		for _, row := range tuiSettings(a) {
			if strings.Contains(row.Value, "hunter2") {
				t.Errorf("the picker shows %s as %s", row.Key, row.Value)
			}
		}
	})
	t.Run("a search for it", func(t *testing.T) {
		t.Parallel()
		saveWithPassword(t)
		a, out, _ := newTestApp(t, "")
		if err := a.runConfig(context.Background(), []string{"hunter2"}); err == nil {
			t.Errorf("the search confirms the password:\n%s", out)
		}
	})
}

// The refusal used to say what is wrong with the address and not where it is. A
// person who never typed it had nothing to look for.
func TestARefusedAddressSaysWhereItIsSet(t *testing.T) {
	t.Parallel()
	const elsewhere = "https://user:hunter2@elsewhere.invalid/v1"
	for name, tc := range map[string]struct {
		flag, env string
		want      func(paths.Dirs) string
	}{
		"the flag":     {elsewhere, elsewhere, func(paths.Dirs) string { return "--base-url" }},
		"the variable": {"", elsewhere, func(paths.Dirs) string { return "OPENROUTER_BASE_URL" }},
		"the settings": {"", "", func(d paths.Dirs) string { return "base_url in " + d.ConfigFile() }},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			d := saveWithPassword(t)
			setEnv(t, "OPENROUTER_BASE_URL", tc.env)
			a, _, _ := newTestApp(t, "")
			_, err := a.newAgent(context.Background(), &options{baseURL: tc.flag})
			if err == nil || !strings.Contains(err.Error(), "It comes from "+tc.want(d)) {
				t.Fatalf("err = %v, want it to name %s", err, tc.want(d))
			}
			if strings.Contains(err.Error(), "hunter2") {
				t.Errorf("the refusal repeats the password: %v", err)
			}
			// The settings hold one too, but clearing them would not help here.
			if name != "the settings" && strings.Contains(err.Error(), "/config unset") {
				t.Errorf("the refusal says to change the settings: %v", err)
			}
		})
	}
	t.Run("the settings, from inside a session on a local model", func(t *testing.T) {
		t.Parallel()
		d := saveWithPassword(t)
		setEnv(t, "OPENROUTER_BASE_URL", "")
		a, _, _ := newTestApp(t, "")
		if err := a.runModels(context.Background(), nil); err == nil || !strings.Contains(err.Error(), d.ConfigFile()) {
			t.Errorf("/models: err = %v, want it to name %s", err, d.ConfigFile())
		}
		ag, err := a.newAgent(context.Background(), &options{model: "ollama/custom:tiny"})
		if err != nil {
			t.Fatal(err)
		}
		defer ag.Close()
		if _, err := a.switchModel(context.Background(), ag, "vendor/model"); err == nil || !strings.Contains(err.Error(), d.ConfigFile()) {
			t.Errorf("/model: err = %v, want it to name %s", err, d.ConfigFile())
		}
	})
}

// /config only works in a session, and kolk opens none on such an address. The
// refusal gives the way around it, and the way around it works.
func TestTheWayOutOfASavedPasswordWorks(t *testing.T) {
	t.Parallel()
	d := storeFirstRunKey(t)
	seedFirstRunCatalog(t, d) // so that nothing is fetched
	saveWithPassword(t)
	setEnv(t, "OPENROUTER_BASE_URL", "")
	start := func(o options) (*app, error) {
		a, _, _ := newTestApp(t, "")
		_, err := a.newAgent(context.Background(), &o)
		return a, err
	}
	_, err := start(options{})
	if err == nil {
		t.Fatal("a session opened on an address with a password in it")
	}
	for _, step := range []string{"kolk --base-url " + provider.DefaultBaseURL, "/config unset base_url"} {
		if !strings.Contains(err.Error(), step) {
			t.Errorf("the refusal does not give the step %q: %v", step, err)
		}
	}
	a, err := start(options{baseURL: provider.DefaultBaseURL})
	if err != nil {
		t.Fatalf("the first step does not open a session: %v", err)
	}
	if err := a.runConfig(context.Background(), []string{"unset", "base_url"}); err != nil {
		t.Fatal(err)
	}
	if body, err := os.ReadFile(d.ConfigFile()); err != nil || strings.Contains(string(body), "hunter2") {
		t.Errorf("the settings are now %s, %v", body, err)
	}
	if _, err := start(options{}); err != nil {
		t.Errorf("kolk still does not start: %v", err)
	}
}
