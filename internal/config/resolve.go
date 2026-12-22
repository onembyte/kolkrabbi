package config

import (
	"strings"

	"github.com/onembyte/kolkrabbi/internal/provider"
)

// URLSource is the layer an endpoint's address was set in.
type URLSource int

const (
	FromDefault URLSource = iota
	FromSettings
	FromEnv
	FromFlag
)

// ResolvedURL is the address a session talks to, and where it was set: an
// address kolk refuses has to be found before it can be fixed.
type ResolvedURL struct {
	URL  string
	From URLSource
}

// ResolveBaseURL picks the endpoint for this run, most specific first:
// the --base-url flag, then OPENROUTER_BASE_URL, then the saved config, then
// OpenRouter itself. Every layer is optional, so pointing kolk at Ollama is one
// flag and pointing it back is deleting one.
//
// The environment arrives as a value rather than read from the process — the
// keystore.Resolve rule — so an app (and a test) can hold its own environment:
// process env has no per-goroutine form, and a value does. nil is the empty
// environment, never a silent read of the process.
func ResolveBaseURL(getenv func(string) string, flagVal string, cfg *Config) ResolvedURL {
	if getenv == nil {
		getenv = func(string) string { return "" }
	}
	if flagVal != "" {
		return ResolvedURL{strings.TrimRight(flagVal, "/"), FromFlag}
	}
	if v := getenv("OPENROUTER_BASE_URL"); v != "" {
		return ResolvedURL{strings.TrimRight(v, "/"), FromEnv}
	}
	if cfg != nil && cfg.BaseURL != "" {
		return ResolvedURL{strings.TrimRight(cfg.BaseURL, "/"), FromSettings}
	}
	return ResolvedURL{provider.DefaultBaseURL, FromDefault}
}
