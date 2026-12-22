package cli

import (
	"context"
	"errors"
	"fmt"

	"github.com/onembyte/kolkrabbi/internal/config"
	"github.com/onembyte/kolkrabbi/internal/keystore"
	"github.com/onembyte/kolkrabbi/internal/paths"
	"github.com/onembyte/kolkrabbi/internal/provider"
)

// credentialMissing marks the one guided refusal an interactive session can
// resolve from inside itself: no key is stored for this endpoint yet. Every
// other failure — a corrupt store, a credentialed URL — keeps aborting the
// run; only this one may open a not-ready session instead, because only this
// one has a command (/key) that works there. guided is the bounded exit a
// run without a terminal takes; banner is what the open session says instead
// — it has a session, so it points at /key here rather than at a restart.
type credentialMissing struct {
	guided error
	banner string
}

func (e *credentialMissing) Error() string { return e.guided.Error() }
func (e *credentialMissing) Unwrap() error { return e.guided }

// credentialMissingBanner reports the open-session wording when err is the
// missing-key refusal, and whether it is.
func credentialMissingBanner(err error) (string, bool) {
	var missing *credentialMissing
	if errors.As(err, &missing) {
		return missing.banner, true
	}
	return "", false
}

// endpoint is the address this session talks to: the one it opened on, or before
// that the one a session would open on.
func (a *app) endpoint(cfg *config.Config) config.ResolvedURL {
	if a.sessionEndpoint.URL != "" {
		return a.sessionEndpoint
	}
	return config.ResolveBaseURL(a.env, "", cfg)
}

// addressSource names the place a session's address was set in, or nothing when
// nobody set one.
func addressSource(endpoint config.ResolvedURL, dirs paths.Dirs) string {
	switch endpoint.From {
	case config.FromFlag:
		return "--base-url"
	case config.FromEnv:
		return "OPENROUTER_BASE_URL"
	case config.FromSettings:
		return "base_url in " + dirs.ConfigFile()
	default:
		return ""
	}
}

// refusedAddress is why kolk will not use a session's address, or nil. It says
// where the address was set, because the person reading it may not be the one
// who set it, or not remember.
func refusedAddress(endpoint config.ResolvedURL, dirs paths.Dirs) error {
	err := provider.RefuseCredentialedEndpoint(endpoint.URL)
	if err == nil {
		return nil
	}
	err = fmt.Errorf("%w.\nIt comes from %s", err, addressSource(endpoint, dirs))
	if endpoint.From == config.FromSettings {
		// /config needs a session, and no session opens on this address.
		err = fmt.Errorf("%w. To remove it, open a session with\n  kolk --base-url %s\nand run /config unset base_url there",
			err, provider.DefaultBaseURL)
	}
	return err
}

// endpointClient is the client for a session's address.
func (a *app) endpointClient(ctx context.Context, endpoint config.ResolvedURL, dirs paths.Dirs) (*provider.Client, error) {
	if err := refusedAddress(endpoint, dirs); err != nil {
		return nil, err
	}
	return providerClientForEndpoint(ctx, endpoint.URL, dirs.CredentialsFile(), a.env)
}

// providerClientForEndpoint resolves credential requirements from the endpoint
// before touching OpenRouter's credential store. Compatible endpoints are
// deliberately keyless; only canonical OpenRouter loads and receives its key.
// The environment is the caller's (a.env): the credential chain must see the
// same environment the rest of the app does, never half of it.
func providerClientForEndpoint(ctx context.Context, endpoint, credentialPath string, getenv func(string) string) (*provider.Client, error) {
	// Before the keyed/keyless decision: a URL carrying credentials is refused
	// whatever host it names (V34.1d.3).
	if err := provider.RefuseCredentialedEndpoint(endpoint); err != nil {
		return nil, err
	}
	// An owner-chosen vendor's documented API origin takes that vendor's key,
	// bound to that origin alone (V34.4c.1); any other non-gateway endpoint is
	// a compatible server and takes none.
	if vendor, ok := provider.KeyedVendorOrigin(endpoint); ok {
		apiKey, err := resolveVendorCredential(ctx, vendor, credentialPath, getenv)
		if err != nil {
			return nil, err
		}
		if apiKey.IsZero() {
			return nil, &credentialMissing{
				guided: guidedAction(fmt.Sprintf("kolk needs your %s API key before it can use %s.\n"+
					"No session was started. Run kolk — the session opens without a key — then use /key %s (it asks for the key, hidden).\n"+
					"Or export %s and retry", vendor, endpoint, vendor, provider.VendorKeyEnv(vendor)) + notItsKey(getenv, vendor)),
				banner: fmt.Sprintf("kolk has no %s API key yet, so %s cannot answer.\n"+
					"/key %s adds it here (it asks for the key, hidden).\n"+
					"Or restart with %s exported", vendor, endpoint, vendor, provider.VendorKeyEnv(vendor)) + notItsKey(getenv, vendor),
			}
		}
		return provider.NewVendorClient(vendor, apiKey.Reveal())
	}
	if !provider.IsOpenRouterEndpoint(endpoint) {
		return provider.NewCompatibleClient(endpoint), nil
	}

	apiKey, err := resolveOpenRouterCredential(ctx, credentialPath, getenv)
	if err != nil {
		return nil, err
	}
	if apiKey.IsZero() {
		return nil, &credentialMissing{
			guided: guidedAction("kolk needs an API key to use OpenRouter models.\n" +
				"No session was started. Run kolk — the session opens without a key — then use /key (it asks for the key, hidden).\n" +
				"Or export OPENROUTER_API_KEY and retry.\n" +
				"Or start locally, without a key: kolk -m ollama/qwen2.5-coder:7b" + notItsKey(getenv, "openrouter")),
			banner: "kolk has no OpenRouter API key yet, so cloud models cannot answer.\n" +
				"/key adds it here (it asks for the key, hidden).\n" +
				"Or restart with OPENROUTER_API_KEY exported, or start locally, without a key: kolk -m ollama/qwen2.5-coder:7b" + notItsKey(getenv, "openrouter"),
		}
	}
	return provider.NewOpenRouterClient(endpoint, apiKey.Reveal())
}

// notItsKey tells someone who did set KOLK_API_KEY why kolk has no key for a
// provider, as a last line, or nothing when that is not the reason.
func notItsKey(getenv func(string) string, providerName string) string {
	why := keystore.PassedOver(getenv, providerName)
	if why == "" {
		return ""
	}
	return "\nThe key in KOLK_API_KEY is not used here: it is " + why
}
