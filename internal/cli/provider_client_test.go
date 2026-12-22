package cli

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/onembyte/kolkrabbi/internal/config"
	"github.com/onembyte/kolkrabbi/internal/keystore"
	"github.com/onembyte/kolkrabbi/internal/provider"
	"github.com/onembyte/kolkrabbi/internal/secret"
)

func TestProviderClientConstructionFollowsEndpointPrecedence(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name    string
		flag    string
		env     string
		saved   string
		want    string
		wantKey bool
	}{
		{
			name:  "flag beats environment and saved config",
			flag:  "http://flag.invalid/v1",
			env:   "http://env.invalid/v1",
			saved: "http://saved.invalid/v1",
			want:  "http://flag.invalid/v1",
		},
		{
			name:  "environment beats saved config",
			env:   "http://env.invalid/v1",
			saved: "http://saved.invalid/v1",
			want:  "http://env.invalid/v1",
		},
		{
			name:  "saved config is used",
			saved: "http://saved.invalid/v1",
			want:  "http://saved.invalid/v1",
		},
		{
			name:    "default is authenticated OpenRouter",
			want:    provider.DefaultBaseURL,
			wantKey: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			d := storeFirstRunKey(t)
			setEnv(t, "OPENROUTER_BASE_URL", tt.env)
			cfg := &config.Config{BaseURL: tt.saved}
			endpoint := config.ResolveBaseURL(getenvOf(t), tt.flag, cfg).URL

			client, err := providerClientForEndpoint(context.Background(), endpoint, d.CredentialsFile(), getenvOf(t))
			if err != nil {
				t.Fatal(err)
			}
			if client.BaseURL != tt.want {
				t.Fatalf("client BaseURL = %q, want %q", client.BaseURL, tt.want)
			}
			if client.HasKey() != tt.wantKey {
				t.Fatalf("client HasKey = %v, want %v", client.HasKey(), tt.wantKey)
			}
			if tt.wantKey {
				if got := client.Key().Reveal(); got != firstRunStoredKey {
					t.Fatalf("OpenRouter key = %q, want stored credential", got)
				}
				if client.Origin != "" {
					t.Fatalf("OpenRouter client origin = %q", client.Origin)
				}
			} else if client.Origin != provider.CompatibleOrigin {
				t.Fatalf("compatible client origin = %q", client.Origin)
			}
		})
	}
}

// TestProviderClientEndpointMatrixDecidesKeyedOrKeyless is the startup half
// of the V34.1a matrix: for every endpoint shape a flag, environment variable,
// or saved config can supply, the client is either bound to canonical
// OpenRouter with the stored key, or credentialless — and a credentialless
// decision never opens the credential manifest at all. The keyless rows use a
// corrupt manifest so that any read would fail the construction.
func TestProviderClientEndpointMatrixDecidesKeyedOrKeyless(t *testing.T) {
	t.Parallel()
	keyed := []string{
		provider.DefaultBaseURL,
		provider.DefaultBaseURL + "/",
		"https://OPENROUTER.AI/api/v1",
		"HTTPS://openrouter.ai/api/v1",
		"https://openrouter.ai:443/api/v1",
		"https://openrouter.ai/api/v1?trace=1",
		"https://openrouter.ai/api/v1#ignored",
	}
	keyless := []string{
		"https://openrouter.ai.evil/api/v1",
		"https://evil-openrouter.ai/api/v1",
		"https://evil.invalid/openrouter.ai/api/v1",
		"https://evil.invalid/api/v1?next=https://openrouter.ai",
		"https://openrouter.ai./api/v1",
		"https://openrouter.aİ/api/v1", // U+0130 folds to ASCII i under ToLower
		"https://OPENROUTER.Aİ/api/v1",
		"http://openrouter.ai/api/v1",
		"http://openrouter.ai:443/api/v1",
		"https://openrouter.ai:8443/api/v1",
		"http://127.0.0.1:11434/v1",
		"http://localhost:4000/v1",
	}
	// Userinfo shapes were keyless rows until V34.1d.3: they never received the
	// credential, but they were still built and would have sent their own
	// userinfo as Basic auth. Now they are refused before either branch, with
	// the manifest never read (it is corrupt here, so a read would show).
	refused := []string{
		"https://openrouter.ai@evil.invalid/api/v1",
		"https://user:pass@openrouter.ai/api/v1",
		"https://sk-or-v1-userinfo-canary@openrouter.ai/api/v1",
	}

	for _, endpoint := range keyed {
		t.Run("keyed "+endpoint, func(t *testing.T) {
			d := storeFirstRunKey(t)
			client, err := providerClientForEndpoint(context.Background(), endpoint, d.CredentialsFile(), getenvOf(t))
			if err != nil {
				t.Fatal(err)
			}
			if !client.HasKey() || client.Key().Reveal() != firstRunStoredKey {
				t.Fatalf("canonical endpoint %q did not receive the stored credential", endpoint)
			}
			if client.Origin != "" {
				t.Fatalf("canonical endpoint %q origin = %q, want OpenRouter", endpoint, client.Origin)
			}
		})
	}

	for _, endpoint := range keyless {
		t.Run("keyless "+endpoint, func(t *testing.T) {
			d := isolateHome(t)
			writeCorruptCredentialManifest(t, d.CredentialsFile())
			client, err := providerClientForEndpoint(context.Background(), endpoint, d.CredentialsFile(), getenvOf(t))
			if err != nil {
				t.Fatalf("keyless endpoint %q read the credential manifest: %v", endpoint, err)
			}
			if client.HasKey() {
				t.Fatalf("replacement endpoint %q received a credential", endpoint)
			}
			if client.Origin != provider.CompatibleOrigin {
				t.Fatalf("replacement endpoint %q origin = %q, want compatible", endpoint, client.Origin)
			}
			if err := client.SetKey(secret.New("sk-or-v1-late-key")); !errors.Is(err, provider.ErrCredentialBinding) {
				t.Fatalf("late SetKey on %q = %v, want ErrCredentialBinding", endpoint, err)
			}
		})
	}

	for _, endpoint := range refused {
		t.Run("refused "+endpoint, func(t *testing.T) {
			d := isolateHome(t)
			writeCorruptCredentialManifest(t, d.CredentialsFile())
			_, err := providerClientForEndpoint(context.Background(), endpoint, d.CredentialsFile(), getenvOf(t))
			if err == nil || !strings.Contains(err.Error(), "carries a username or password") {
				t.Fatalf("credentialed endpoint %q was not refused as such: %v", endpoint, err)
			}
			if strings.Contains(err.Error(), "userinfo-canary") || strings.Contains(err.Error(), "user:pass") {
				t.Fatalf("the refusal echoes the credential: %v", err)
			}
		})
	}
}

func TestProviderClientCanonicalEndpointWithoutAKeyIsGuidedNotKeyless(t *testing.T) {
	t.Parallel()
	d := isolateHome(t)
	client, err := providerClientForEndpoint(context.Background(), provider.DefaultBaseURL, d.CredentialsFile(), getenvOf(t))
	if client != nil {
		t.Fatal("canonical OpenRouter without a credential produced a client")
	}
	if err == nil || !strings.Contains(err.Error(), "/key") {
		t.Fatalf("error = %v, want the guided `/key` action", err)
	}
}

func TestModelsUsesCustomEndpointWithoutReadingOpenRouterCredential(t *testing.T) {
	t.Parallel()
	d := isolateHome(t)
	writeCorruptCredentialManifest(t, d.CredentialsFile())

	var calls int
	var authorization string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		authorization = r.Header.Get("Authorization")
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"data":[{"id":"custom/catalog-model","context_length":64000}]}`)
	}))
	defer srv.Close()

	if err := config.Save(d.ConfigFile(), &config.Config{BaseURL: srv.URL}); err != nil {
		t.Fatal(err)
	}
	setEnv(t, "OPENROUTER_BASE_URL", srv.URL)
	a, out, _ := newTestApp(t, "")
	if err := a.runModels(context.Background(), nil); err != nil {
		t.Fatal(err)
	}
	if calls != 1 {
		t.Fatalf("custom catalog calls = %d, want 1", calls)
	}
	if authorization != "" {
		t.Fatalf("custom catalog received Authorization %q", authorization)
	}
	if !strings.Contains(out.String(), "custom/catalog-model") {
		t.Fatalf("custom model missing from output:\n%s", out)
	}
}

// V34.4c.1: a base URL that is an owner-chosen vendor's documented API origin
// gets a keyed vendor client — the key from the vendor's own env variable
// first, then the key store under the vendor's name — and, with neither, an
// answer that names the vendor's key rather than OpenRouter's.
func TestAVendorOriginGetsAKeyedVendorClient(t *testing.T) {
	t.Parallel()
	d := storeFirstRunKey(t)
	setEnv(t, "XAI_API_KEY", "xai-from-env-"+strings.Repeat("0", 20))
	client, err := providerClientForEndpoint(context.Background(), "https://api.x.ai/v1", d.CredentialsFile(), getenvOf(t))
	if err != nil {
		t.Fatal(err)
	}
	if client.Origin != "xai" || !client.HasKey() || client.BaseURL != "https://api.x.ai/v1" {
		t.Fatalf("xai client = origin %q key %v base %q", client.Origin, client.HasKey(), client.BaseURL)
	}

	setEnv(t, "XAI_API_KEY", "")
	_, err = providerClientForEndpoint(context.Background(), "https://api.x.ai/v1", d.CredentialsFile(), getenvOf(t))
	if err == nil || !strings.Contains(err.Error(), "/key xai") || !strings.Contains(err.Error(), "XAI_API_KEY") || strings.Contains(err.Error(), "OPENROUTER") {
		t.Fatalf("no xai key: err = %v; want /key xai and XAI_API_KEY named, not OpenRouter", err)
	}

	stored := secret.New("xai-from-store-" + strings.Repeat("1", 20))
	if err := keystore.NewFileStore(d.CredentialsFile()).Set(context.Background(), keystore.Ref{Provider: "xai"}, stored); err != nil {
		t.Fatal(err)
	}
	client, err = providerClientForEndpoint(context.Background(), "https://api.x.ai/v1", d.CredentialsFile(), getenvOf(t))
	if err != nil {
		t.Fatal(err)
	}
	if client.Key().Reveal() != stored.Reveal() {
		t.Fatal("the stored xai key was not used")
	}

	// A compatible endpoint nobody chose stays keyless, as before.
	plain, err := providerClientForEndpoint(context.Background(), "http://saved.invalid/v1", d.CredentialsFile(), getenvOf(t))
	if err != nil || plain.HasKey() || plain.Origin != provider.CompatibleOrigin {
		t.Fatalf("compatible endpoint = %+v, %v; want keyless", plain, err)
	}
}

// Found live on 2026-09-06: `kolk -m "Copilot Free/auto"` built the backend
// for the plan's bare model and then handed the vendor the qualified name,
// which it refused. Startup now settles on the plan's own model, as /model
// already did.
func TestStartupOnAPlanQualifiedModelSettlesOnThePlansBareModel(t *testing.T) {
	t.Parallel()
	dirs := isolateConnectorState(t)
	signInAs(t, dirs, "github", "Copilot Free", "copilot")
	a, _, _ := newTestApp(t, "")
	a.dirs = dirs
	ag, err := a.newAgent(context.Background(), &options{model: "Copilot Free/auto", mode: "chat"})
	if err != nil {
		t.Fatal(err)
	}
	if ag.Model != "auto" {
		t.Fatalf("agent model = %q, want the plan's bare model", ag.Model)
	}
}

// kolk says that the OpenRouter key only ever goes to openrouter.ai, and binds
// every key to one place. A key in KOLK_API_KEY went to whichever provider the
// session was on, so each of these left for a company it does not belong to.
func TestAKeyInTheEnvironmentGoesOnlyToItsProvider(t *testing.T) {
	t.Parallel()
	keys := map[string]string{
		"openrouter": "sk-or-v1-" + strings.Repeat("g", 24),
		"google":     "AIza" + strings.Repeat("a", 35),
		"xai":        "xai-" + strings.Repeat("x", 24),
	}
	places := map[string]string{
		"openrouter": provider.DefaultBaseURL,
		"google":     "https://generativelanguage.googleapis.com/v1beta/openai",
		"xai":        "https://api.x.ai/v1",
	}
	for owner, key := range keys {
		for place, endpoint := range places {
			t.Run(owner+" key at "+place, func(t *testing.T) {
				t.Parallel()
				d := isolateHome(t)
				setEnv(t, "KOLK_API_KEY", key)
				client, err := providerClientForEndpoint(context.Background(), endpoint, d.CredentialsFile(), getenvOf(t))
				if owner == place {
					if err != nil || client.Key().Reveal() != key {
						t.Fatalf("its own provider did not get it: %v", err)
					}
					return
				}
				if err == nil {
					t.Fatalf("the %s key is on its way to %s", owner, endpoint)
				}
				banner, missing := credentialMissingBanner(err)
				if !missing {
					t.Fatalf("err = %v, want the session to open without a key", err)
				}
				// Someone who did set a key is told why there is none.
				for _, said := range []string{err.Error(), banner} {
					if !strings.Contains(said, "KOLK_API_KEY") || !strings.Contains(said, "for "+owner+", by its shape") {
						t.Errorf("it does not say why the key it was given is not used: %s", said)
					}
					if strings.Contains(said, key) {
						t.Error("it repeats the key")
					}
				}
			})
		}
	}
	d := isolateHome(t)
	if _, err := providerClientForEndpoint(context.Background(), provider.DefaultBaseURL, d.CredentialsFile(), getenvOf(t)); err == nil || strings.Contains(err.Error(), "KOLK_API_KEY") {
		t.Errorf("with no key at all it speaks of KOLK_API_KEY: %v", err)
	}
}
