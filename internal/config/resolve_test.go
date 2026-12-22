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
		from URLSource
	}{
		{name: "nothing set falls back to OpenRouter", cfg: &Config{}, want: provider.DefaultBaseURL, from: FromDefault},
		{name: "nil config is not a crash", cfg: nil, want: provider.DefaultBaseURL, from: FromDefault},
		{name: "config is used", cfg: &Config{BaseURL: "http://cfg"}, want: "http://cfg", from: FromSettings},
		{name: "env beats config", env: "http://env", cfg: &Config{BaseURL: "http://cfg"}, want: "http://env", from: FromEnv},
		{name: "flag beats env", flag: "http://flag", env: "http://env", cfg: &Config{BaseURL: "http://cfg"}, want: "http://flag", from: FromFlag},
		{name: "trailing slashes are trimmed", flag: "http://flag//", cfg: &Config{}, want: "http://flag", from: FromFlag},
		{name: "empty env is ignored", env: "", cfg: &Config{BaseURL: "http://cfg"}, want: "http://cfg", from: FromSettings},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			// The environment arrives as a value, not through the process:
			// precedence is the function's contract, and a value keeps the
			// cases independent of each other and of the machine.
			want := ResolvedURL{URL: c.want, From: c.from}
			if got := ResolveBaseURL(func(string) string { return c.env }, c.flag, c.cfg); got != want {
				t.Errorf("ResolveBaseURL(%q, %+v) = %+v, want %+v", c.flag, c.cfg, got, want)
			}
		})
	}
}

// A nil environment is the empty one, the keystore.Resolve rule: a caller that
// hands over nothing gets no env override, never a silent read of the process.
func TestResolveBaseURLWithNoEnvironmentFallsToConfig(t *testing.T) {
	t.Parallel()
	if got := ResolveBaseURL(nil, "", &Config{BaseURL: "http://cfg"}); got.URL != "http://cfg" {
		t.Errorf("ResolveBaseURL(nil) = %+v, want the saved config", got)
	}
	if got := ResolveBaseURL(nil, "http://flag", nil); got.URL != "http://flag" {
		t.Errorf("ResolveBaseURL(nil, flag) = %+v, want the flag", got)
	}
}
