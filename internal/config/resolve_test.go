package config

import (
	"testing"

	"github.com/onembyte/kolkrabbi/internal/provider"
)

func TestResolveBaseURL(t *testing.T) {
	cases := []struct {
		name string
		flag string
		env  string
		cfg  *Config
		want string
	}{
		{name: "nothing set falls back to OpenRouter", cfg: &Config{}, want: provider.DefaultBaseURL},
		{name: "nil config is not a crash", cfg: nil, want: provider.DefaultBaseURL},
		{name: "config is used", cfg: &Config{BaseURL: "http://cfg"}, want: "http://cfg"},
		{name: "env beats config", env: "http://env", cfg: &Config{BaseURL: "http://cfg"}, want: "http://env"},
		{name: "flag beats env", flag: "http://flag", env: "http://env", cfg: &Config{BaseURL: "http://cfg"}, want: "http://flag"},
		{name: "trailing slashes are trimmed", flag: "http://flag//", cfg: &Config{}, want: "http://flag"},
		{name: "empty env is ignored", env: "", cfg: &Config{BaseURL: "http://cfg"}, want: "http://cfg"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			// The environment arrives as a value, not through the process:
			// precedence is the function's contract, and a value keeps the
			// cases independent of each other and of the machine.
			if got := ResolveBaseURL(func(string) string { return c.env }, c.flag, c.cfg); got != c.want {
				t.Errorf("ResolveBaseURL(%q, %+v) = %q, want %q", c.flag, c.cfg, got, c.want)
			}
		})
	}
}

// A nil environment is the empty one, the keystore.Resolve rule: a caller that
// hands over nothing gets no env override, never a silent read of the process.
func TestResolveBaseURLWithNoEnvironmentFallsToConfig(t *testing.T) {
	t.Parallel()
	if got := ResolveBaseURL(nil, "", &Config{BaseURL: "http://cfg"}); got != "http://cfg" {
		t.Errorf("ResolveBaseURL(nil) = %q, want the saved config", got)
	}
	if got := ResolveBaseURL(nil, "http://flag", nil); got != "http://flag" {
		t.Errorf("ResolveBaseURL(nil, flag) = %q, want the flag", got)
	}
}
