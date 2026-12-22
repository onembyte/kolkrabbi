package config

import (
	"strings"

	"github.com/onembyte/kolkrabbi/internal/provider"
)

// ResolveBaseURL picks the endpoint for this run, most specific first:
// the --base-url flag, then OPENROUTER_BASE_URL, then the saved config, then
// OpenRouter itself. Every layer is optional, so pointing kolk at Ollama is one
// flag and pointing it back is deleting one.
//
// The environment arrives as a value rather than read from the process — the
// keystore.Resolve rule — so an app (and a test) can hold its own environment:
// process env has no per-goroutine form, and a value does. nil is the empty
// environment, never a silent read of the process.
func ResolveBaseURL(getenv func(string) string, flagVal string, cfg *Config) string {
	if getenv == nil {
		getenv = func(string) string { return "" }
	}
	if flagVal != "" {
		return strings.TrimRight(flagVal, "/")
	}
	if v := getenv("OPENROUTER_BASE_URL"); v != "" {
		return strings.TrimRight(v, "/")
	}
	if cfg != nil && cfg.BaseURL != "" {
		return strings.TrimRight(cfg.BaseURL, "/")
	}
	return provider.DefaultBaseURL
}
