package cli

import (
	"context"
	"errors"
	"os"
	"reflect"
	"testing"

	"github.com/onembyte/kolkrabbi/internal/config"
	"github.com/onembyte/kolkrabbi/internal/tui"
)

// configLife is one setting from unset, to set, and back.
type configLife struct {
	key, value string
	unset      string // what get says before it is set, and after it is removed
	set, get   string
	removed    string
}

func (life configLife) run(t *testing.T) {
	t.Helper()
	a, out, errOut := newTestApp(t, "")
	d, err := a.resolve()
	if err != nil {
		t.Fatal(err)
	}
	say := func(args ...string) string {
		t.Helper()
		out.Reset()
		if err := a.runConfig(context.Background(), args); err != nil {
			t.Fatalf("/config %q: %v", args, err)
		}
		return out.String()
	}
	saved := func() *config.Config {
		t.Helper()
		cfg, err := config.Load(d.ConfigFile())
		if err != nil {
			t.Fatal(err)
		}
		return cfg
	}
	for _, step := range []struct {
		args []string
		want string
		// stored is whether the file holds the setting after this step.
		stored bool
	}{
		{args: []string{"get", life.key}, want: life.unset},
		{args: []string{"set", life.key, life.value}, want: life.set, stored: true},
		{args: []string{"get", life.key}, want: life.get, stored: true},
		{args: []string{"unset", life.key}, want: life.removed},
		{args: []string{"get", life.key}, want: life.unset},
	} {
		if got := say(step.args...); got != step.want+"\n" {
			t.Errorf("/config %q said\n %q, want\n %q", step.args, got, step.want+"\n")
		}
		if stored := !reflect.DeepEqual(saved(), &config.Config{}); stored != step.stored {
			t.Errorf("after /config %q the file holds a setting: %v, want %v", step.args, stored, step.stored)
		}
	}
	if errOut.Len() != 0 {
		t.Errorf("stderr = %q", errOut)
	}
}

func TestEverySettingIsReadSetAndRemovedInItsOwnWords(t *testing.T) {
	t.Parallel()
	const onLimit = " (deprecated: an alias of continuity.mode; effective mode is "
	const onFree = " (deprecated: an alias of continuity.order; effective order is "
	for _, life := range []configLife{
		{"model", "vendor/model", "(unset — inherits openrouter/free)", "model → vendor/model", "vendor/model", "removed model"},
		{"model.default", "vendor/model", "(unset — inherits openrouter/free)", "model → vendor/model", "vendor/model", "removed model"},
		{"base_url", "https://api.example.com/v1/", "(unset — inherits https://openrouter.ai/api/v1)", "base_url → https://api.example.com/v1\nthis endpoint is used without a key; the OpenRouter key only ever goes to openrouter.ai", "https://api.example.com/v1", "removed base_url"},
		{"base_url", "https://api.x.ai/v1", "(unset — inherits https://openrouter.ai/api/v1)", "base_url → https://api.x.ai/v1\nthis endpoint is used with your xai API key; /key xai adds it", "https://api.x.ai/v1", "removed base_url"},
		{"base_url", "https://openrouter.ai/api/v1/", "(unset — inherits https://openrouter.ai/api/v1)", "base_url → https://openrouter.ai/api/v1", "https://openrouter.ai/api/v1", "removed base_url"},
		{"mode", "Agent", "(unset — inherits code)", "mode → agent (new sessions start in it; /mode changes this one)", "agent", "removed mode; back to code"},
		{"effort", "3", "(unset — inherits medium)", "effort → high (new sessions start at it; /effort changes this one)", "high", "removed effort; back to medium"},
		{"auto_restart_after_update", "on", "(unset — inherits off)", "auto_restart_after_update → on", "on", "removed auto_restart_after_update; back to off"},
		{"max_run_cost_usd", "2.5", "(unset — no ceiling)", "max_run_cost_usd → 2.50", "2.50", "removed max_run_cost_usd; a run has no cost ceiling"},
		{"max_concurrent_tasks", "7", "(unset — inherits 3)", "max_concurrent_tasks → 7", "7", "removed max_concurrent_tasks; back to 3 at a time"},
		{"mouse", "OFF", "(unset — on: click in the composer to place the cursor)", "mouse → off (takes effect in the next session)", "off", "removed mouse; back to on"},
		{"isolation", "Shared", "(unset — worktree: each writing subagent in its own git worktree)", "isolation → shared", "shared", "removed isolation; back to worktree, each writing subagent in its own git worktree"},
		{"sandbox", "off", "(unset — inherits off)", "sandbox → off", "off", "removed sandbox"},
		{"subagent_network", "on", "(unset — inherits auto)", "subagent_network → on", "on", "removed subagent_network; back to auto"},
		{"subagent_network", "off", "(unset — inherits auto)", "subagent_network → off\nstrict: a claude child has no network switch and will be refused; codex children run with network off", "off", "removed subagent_network; back to auto"},
		{"slot.worker", "vendor/model", "(unset — chosen from the catalogue)", "slot.worker → vendor/model", "vendor/model", "removed slot.worker"},
		{"routing.on_subscription_limit", "stop", "(unset — inherits ask)" + onLimit + "off)", "routing.on_subscription_limit → stop", "stop" + onLimit + "off)", "removed routing.on_subscription_limit; back to asking"},
		{"routing.on_free_exhausted", "stop", "(unset — inherits free)" + onFree + "subscription, paid, free)", "routing.on_free_exhausted → stop", "stop" + onFree + "subscription, paid, free)", "removed routing.on_free_exhausted; back to staying free"},
		{"continuity.mode", "ON", "off", "on", "on", "removed continuity.mode; back to its default"},
		{"continuity.select", "preferred", "auto", "preferred", "preferred", "removed continuity.select; back to its default"},
		{"continuity.preferred", "a/b, c/d", "(none — no free model joins a chain until one is listed here)", "a/b, c/d", "a/b, c/d", "removed continuity.preferred; back to its default"},
		{"continuity.order", "free,paid,subscription", "subscription, paid, free", "free, paid, subscription", "free, paid, subscription", "removed continuity.order; back to its default"},
		{"continuity.resume", "manual", "(unset — auto: comes back when the limit lifts)", "continuity.resume → manual", "manual", "removed continuity.resume; back to auto"},
		{"effort.high.model", "vendor/deep", "(unset — inherits model openrouter/free)", "effort.high.model → vendor/deep", "vendor/deep", "removed effort.high.model"},
		{"tier.quick", "vendor/quick", "(unset — inherits model openrouter/free)", "effort.low.model → vendor/quick", "vendor/quick", "removed effort.low.model"},
		{"local.reserved_ram_bytes", "2GiB", "(unset — Kolkrabbi computes it)", "local.reserved_ram_bytes → 2147483648", "2147483648", "removed local.reserved_ram_bytes"},
	} {
		t.Run(life.key+" "+life.value, func(t *testing.T) {
			t.Parallel()
			life.run(t)
		})
	}
}

// Setting the theme changes the theme the process draws in, so this one is not
// parallel. A removal that could not be saved must not change it either.
func TestTheThemeSettingFollowsWhatIsSaved(t *testing.T) {
	t.Cleanup(func() { _ = tui.SetTheme("") })
	configLife{"theme", "nord", "(unset — kolkrabbi)", "theme → nord", "nord", "removed theme; back to kolkrabbi"}.run(t)
	if got := tui.ActiveTheme(); got != "kolkrabbi" {
		t.Errorf("theme after removal = %q", got)
	}

	a, _, _ := newTestApp(t, "")
	if err := a.runConfig(context.Background(), []string{"set", "theme", "nord"}); err != nil {
		t.Fatal(err)
	}
	refuseWrites(t, a)
	if err := a.runConfig(context.Background(), []string{"unset", "theme"}); err == nil {
		t.Fatal("a removal that could not be saved reported success")
	}
	if got := tui.ActiveTheme(); got != "nord" {
		t.Errorf("theme after a removal that was not saved = %q, want nord", got)
	}
}

// A setting that can be read and not removed, or listed and not read, sends a
// person to edit the file by hand.
func TestEverySettingAnswersEveryVerb(t *testing.T) {
	t.Parallel()
	for name, key := range configKeys {
		if key.get == nil || key.set == nil || key.unset == nil {
			t.Errorf("%s cannot be read, set and removed", name)
		}
	}
	for _, row := range (&config.Config{}).Settings(defaultModel, "") {
		// configLocalLifetime answers for this one before the table is asked.
		if row.Key == "local.ephemeral" {
			continue
		}
		if _, err := lookupConfigKey(row.Key); err != nil {
			t.Errorf("/config lists %s, and asking for it gives: %v", row.Key, err)
		}
	}
}

// refuseWrites makes the saved settings readable and not writable.
func refuseWrites(t *testing.T, a *app) {
	t.Helper()
	if os.Geteuid() == 0 {
		t.Skip("root can write anywhere")
	}
	d, err := a.resolve()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(d.Config, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(d.Config, 0o500); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(d.Config, 0o700) })
}

func TestAChangeThatCannotBeSavedIsNotAnnounced(t *testing.T) {
	t.Parallel()
	for _, args := range [][]string{
		{"set", "model", "vendor/model"}, {"unset", "model"}, {"set", "continuity.mode", "on"},
		{"set-model", "vendor/model"}, {"set-base-url", "https://api.example.com/v1"}, {"set-tier", "high", "vendor/model"},
	} {
		t.Run(args[0]+" "+args[1], func(t *testing.T) {
			t.Parallel()
			a, out, errOut := newTestApp(t, "")
			refuseWrites(t, a)
			if err := a.runConfig(context.Background(), args); err == nil {
				t.Error("it reported success")
			}
			if out.Len()+errOut.Len() != 0 {
				t.Errorf("it said %q, stderr %q", out, errOut)
			}
		})
	}
}

func TestConfigRefusalsSayWhyAndSaveNothing(t *testing.T) {
	t.Parallel()
	const shape = "usage: /config [get <k> | set <k> <v> | unset <k> | show]"
	const unknown = "; /config lists every setting"
	const efforts = " (low|medium|high|max|ultra)"
	for _, tc := range []struct {
		args []string
		want string
	}{
		{[]string{"zzz"}, shape},
		{[]string{"path"}, shape},
		{[]string{"zzz", "model"}, shape},
		{[]string{"set-key", "x"}, "`/config set-key` was replaced; use `/key` (it asks for the key, hidden)"},
		{[]string{"get"}, "usage: /config get <key>"},
		{[]string{"set", "model"}, "usage: /config set <key> <value>"},
		{[]string{"unset"}, "usage: /config unset <key>"},
		{[]string{"set-model"}, shape},
		{[]string{"set-base-url"}, shape},
		{[]string{"set-tier", "high"}, "usage: /config set-tier <low|medium|high|max|ultra> <model>"},
		{[]string{"set-tier", "bogus", "m"}, `unknown effort "bogus"` + efforts},
		{[]string{"get", "nosuch"}, `unknown config key "nosuch"` + unknown},
		{[]string{"unset", "nosuch"}, `unknown config key "nosuch"` + unknown},
		{[]string{"get", "local.nosuch"}, `unknown config key "local.nosuch"` + unknown},
		{[]string{"get", "effort.bogus"}, `unknown effort "bogus"` + efforts},
		{[]string{"set", "effort.high.x", "m"}, `invalid effort config key "effort.high.x" (expected effort.<level>.model)`},
		{[]string{"set", "max_run_cost_usd", "lots"}, `max_run_cost_usd: "lots" is not a number`},
		{[]string{"set", "max_run_cost_usd", "-2.5"}, "max_run_cost_usd: -2.50 is negative; use 0 for no ceiling"},
		{[]string{"set", "max_concurrent_tasks", "2.5"}, `max_concurrent_tasks: "2.5" is not a whole number`},
		{[]string{"set", "max_concurrent_tasks", "0"}, "max_concurrent_tasks: 0 would run nothing; one is the minimum"},
		{[]string{"set", "mouse", "maybe"}, `mouse: "maybe" is not on or off`},
		{[]string{"set", "isolation", "docker"}, `isolation: "docker" is not a place; use worktree (each writer in its own git worktree) or shared (one tree, one writer at a time)`},
		{[]string{"set", "sandbox", "auto"}, `sandbox: "auto" is not a setting; use on or off`},
		{[]string{"set", "subagent_network", "maybe"}, `subagent_network: "maybe" is not a policy; use auto, on, or off`},
		{[]string{"set", "mode", "plan"}, `unknown mode "plan" (chat|code|agent)`},
		{[]string{"set", "effort", "huge"}, `unknown effort "huge"` + efforts},
		{[]string{"set", "slot.nosuch", "m"}, "unknown model slot nosuch (the slots are orchestrator, worker, explore, fast)"},
	} {
		t.Run(tc.args[0]+" "+tc.args[len(tc.args)-1], func(t *testing.T) {
			t.Parallel()
			a, out, _ := newTestApp(t, "")
			d, err := a.resolve()
			if err != nil {
				t.Fatal(err)
			}
			var usage *UsageError
			if err := a.runConfig(context.Background(), tc.args); !errors.As(err, &usage) || err.Error() != tc.want {
				t.Errorf("/config %q refused with\n %q, want the usage error\n %q", tc.args, err, tc.want)
			}
			if out.Len() != 0 {
				t.Errorf("it also said %q", out)
			}
			if _, err := os.Stat(d.ConfigFile()); !os.IsNotExist(err) {
				t.Errorf("a refusal left a settings file: %v", err)
			}
		})
	}
}
