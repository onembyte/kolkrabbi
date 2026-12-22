package keystore

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/onembyte/kolkrabbi/internal/secret"
)

type fakeStore struct {
	values map[string]secret.Secret
	err    error
}

func (f fakeStore) Name() Backend                                 { return BackendFile }
func (f fakeStore) Available(context.Context) error               { return nil }
func (f fakeStore) Set(context.Context, Ref, secret.Secret) error { return nil }
func (f fakeStore) Del(context.Context, Ref) error                { return nil }
func (f fakeStore) List(context.Context) ([]Entry, error)         { return nil, nil }
func (f fakeStore) Probe(_ context.Context, ref Ref) (Entry, error) {
	if _, ok := f.values[ref.String()]; ok {
		return Entry{Ref: ref, Backend: BackendFile, Mask: "…"}, nil
	}
	return Entry{}, ErrNotFound
}
func (f fakeStore) Get(_ context.Context, ref Ref) (secret.Secret, error) {
	if f.err != nil {
		return secret.Secret{}, f.err
	}
	if v, ok := f.values[ref.String()]; ok {
		return v, nil
	}
	return secret.Secret{}, ErrNotFound
}

func env(m map[string]string) func(string) string {
	return func(name string) string { return m[name] }
}

// Plan 05 §1 step B, the chain: KOLK_API_KEY first, the provider's own
// variable second, the store third; first hit wins and the search stops; a
// hit records its source and the trace says what each other link held, so
// `kolk key --why` can show what was shadowed.
func TestResolveWalksTheChainAndRecordsTheFirstHit(t *testing.T) {
	t.Parallel()
	ref := Ref{Provider: "openrouter", Profile: "default"}
	store := fakeStore{values: map[string]secret.Secret{"openrouter/default": secret.New("sk-or-v1-" + strings.Repeat("s", 20))}}

	got, err := Resolve(context.Background(), ref, env(map[string]string{"OPENROUTER_API_KEY": "sk-or-v1-" + strings.Repeat("e", 20)}), store)
	if err != nil {
		t.Fatal(err)
	}
	if got.Source != "OPENROUTER_API_KEY" || !strings.HasSuffix(got.Value.Reveal(), "eeee") {
		t.Fatalf("resolution = source %q value …%s, want the provider env", got.Source, got.Value.Reveal()[len(got.Value.Reveal())-4:])
	}
	if len(got.Trace) != 4 || got.Trace[0].Name != "flag" || got.Trace[1].Name != "KOLK_API_KEY" || got.Trace[2].Name != "OPENROUTER_API_KEY" || got.Trace[3].Name != "store" {
		t.Fatalf("trace = %+v", got.Trace)
	}
	if got.Trace[2].Outcome != "hit" || got.Trace[3].Outcome != "shadowed" || got.Trace[1].Outcome != "absent" || got.Trace[0].Outcome != "none" {
		t.Fatalf("outcomes = %+v", got.Trace)
	}

	got, err = Resolve(context.Background(), ref, env(nil), store)
	if err != nil || got.Source != "store (file)" || !strings.HasSuffix(got.Value.Reveal(), "ssss") {
		t.Fatalf("store hit = %+v, %v", got, err)
	}

	got, err = Resolve(context.Background(), ref, env(map[string]string{"KOLK_API_KEY": "sk-or-v1-" + strings.Repeat("k", 20)}), store)
	if err != nil || got.Source != "KOLK_API_KEY" {
		t.Fatalf("KOLK_API_KEY = %+v, %v; want it to win", got, err)
	}
}

// Three outcomes per link, never two: nothing found continues; a locked or
// unavailable backend stops with a named error and never falls through to
// "no credential"; nothing anywhere is ErrNotFound with the trace intact.
func TestResolveStopsOnALockedBackendAndContinuesPastNothing(t *testing.T) {
	t.Parallel()
	ref := Ref{Provider: "anthropic", Profile: "default"}
	_, err := Resolve(context.Background(), ref, env(nil), fakeStore{err: ErrLocked})
	if !errors.Is(err, ErrLocked) || !strings.Contains(err.Error(), "anthropic/default") {
		t.Fatalf("locked backend: err = %v, want ErrLocked naming the credential", err)
	}
	got, err := Resolve(context.Background(), ref, env(nil), fakeStore{})
	if !errors.Is(err, ErrNotFound) || len(got.Trace) != 4 {
		t.Fatalf("nothing anywhere: err = %v trace = %+v", err, got.Trace)
	}
}

// KOLK_API_KEY is one provider's key: the one KOLK_PROVIDER names, else the one
// its shape shows. It is sent to no other. A key of no known shape, with nobody
// named, is for whichever provider is asked.
func TestKolkAPIKeyIsOneProvidersKey(t *testing.T) {
	t.Parallel()
	gateway, xai, opaque := "sk-or-v1-"+strings.Repeat("g", 20), "xai-"+strings.Repeat("x", 24), strings.Repeat("o", 24)
	for name, tc := range map[string]struct {
		asked, key, named string
		source            string // of the credential, KOLK_API_KEY or the store
		detail            string // of the first link, when the key is passed over
		warns             string
	}{
		"its own, by shape":            {asked: "openrouter", key: gateway, source: "KOLK_API_KEY"},
		"another's, by shape":          {asked: "google", key: gateway, source: "store (file)", detail: "for openrouter, by its shape"},
		"another's, the other way":     {asked: "openrouter", key: xai, source: "store (file)", detail: "for xai, by its shape"},
		"no shape":                     {asked: "google", key: opaque, source: "KOLK_API_KEY"},
		"its own, by name":             {asked: "google", key: opaque, named: " Google ", source: "KOLK_API_KEY"},
		"another's, by name":           {asked: "openrouter", key: opaque, named: "google", source: "store (file)", detail: "for google, by KOLK_PROVIDER"},
		"named against its shape":      {asked: "google", key: gateway, named: "google", source: "KOLK_API_KEY", warns: "openrouter"},
		"a subscription token":         {asked: "openrouter", key: "sk-ant-oat01-" + strings.Repeat("a", 20), source: "store (file)", detail: "not an API key, by its shape"},
		"a subscription token, named":  {asked: "openrouter", key: "sk-ant-oat01-" + strings.Repeat("a", 20), named: "openrouter", source: "store (file)", detail: "not an API key, by its shape"},
		"a name nobody has, and shape": {asked: "openrouter", key: gateway, named: "openruoter", source: "store (file)", detail: "for openruoter, by KOLK_PROVIDER"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			saved := secret.New("saved-" + strings.Repeat("s", 20))
			store := fakeStore{values: map[string]secret.Secret{tc.asked + "/default": saved}}
			vars := env(map[string]string{"KOLK_API_KEY": tc.key, "KOLK_PROVIDER": tc.named})
			got, err := Resolve(context.Background(), Ref{Provider: tc.asked, Profile: "default"}, vars, store)
			if err != nil {
				t.Fatal(err)
			}
			value := tc.key
			if tc.source != "KOLK_API_KEY" {
				value = saved.Reveal()
			}
			if got.Source != tc.source || got.Value.Reveal() != value {
				t.Errorf("source %q, the right value %v, want %q", got.Source, got.Value.Reveal() == value, tc.source)
			}
			if link := got.Trace[1]; tc.detail != "" && (link.Outcome != "not used" || link.Detail != tc.detail) {
				t.Errorf("the trace says %q %q, want not used, %q", link.Outcome, link.Detail, tc.detail)
			}
			if (got.Warning != "") != (tc.warns != "") || !strings.Contains(got.Warning, tc.warns) {
				t.Errorf("warning %q, want one about %q", got.Warning, tc.warns)
			}
			if why := PassedOver(vars, tc.asked); why != tc.detail {
				t.Errorf("PassedOver = %q, want %q", why, tc.detail)
			}
			if len(got.Trace) != 4 {
				t.Errorf("trace = %+v, want every link", got.Trace)
			}
		})
	}
}

// The curated provider variables, and nothing derived from an id.
func TestProviderEnvIsACuratedList(t *testing.T) {
	t.Parallel()
	for provider, want := range map[string]string{"openrouter": "OPENROUTER_API_KEY", "anthropic": "ANTHROPIC_API_KEY", "openai": "OPENAI_API_KEY", "google": "GEMINI_API_KEY", "xai": "XAI_API_KEY", "groq": "GROQ_API_KEY", "mistral": "MISTRAL_API_KEY", "deepseek": "DEEPSEEK_API_KEY", "together": "TOGETHER_API_KEY", "perplexity": "PERPLEXITY_API_KEY", "some_new_thing": ""} {
		if got := ProviderEnv(provider); got != want {
			t.Fatalf("ProviderEnv(%s) = %q, want %q", provider, got, want)
		}
	}
}
