package settings

import (
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/onembyte/kolkrabbi/internal/config"
	"github.com/onembyte/kolkrabbi/internal/provider"
)

// A setting that can be read and not removed, or listed and not read, sends a
// person to edit the file by hand.
func TestEverySettingAnswersEveryVerb(t *testing.T) {
	t.Parallel()
	for _, one := range keys {
		if one.key.Get == nil || one.key.Set == nil || one.key.Unset == nil {
			t.Errorf("%s cannot be read, set and removed", one.name)
		}
		// None has an earlier one in its way.
		if found, err := Lookup(one.name); err != nil || reflect.ValueOf(found.Set).Pointer() != reflect.ValueOf(one.key.Set).Pointer() {
			t.Errorf("%s is not what its name leads to: %v", one.name, err)
		}
	}
	for _, row := range (&config.Config{}).Settings(provider.DefaultModel, "") {
		// The command line answers for this one: it belongs to a project.
		if row.Key == "local.ephemeral" {
			continue
		}
		if _, err := Lookup(row.Key); err != nil {
			t.Errorf("/config lists %s, and asking for it gives: %v", row.Key, err)
		}
	}
}

// The command line tells a mistyped value from a failure by the error's type,
// and saves whatever is left in the settings after a change.
func TestARefusedValueIsARefusalAndChangesNothing(t *testing.T) {
	t.Parallel()
	for key, value := range map[string]string{
		"mode": "plan", "effort": "huge", "auto_restart_after_update": "maybe", "max_run_cost_usd": "-1", "max_concurrent_tasks": "0",
		"mouse": "maybe", "isolation": "docker", "sandbox": "auto", "subagent_network": "maybe", "slot.nosuch": "m", "theme": "nosuch",
		"routing.on_subscription_limit": "maybe", "routing.on_free_exhausted": "maybe", "continuity.mode": "maybe", "continuity.select": "maybe",
		"continuity.order": "maybe", "continuity.resume": "maybe", "effort.bogus.model": "m", "tier.bogus": "m", "local.gpu_mode": "maybe",
	} {
		setting, err := Lookup(key)
		if err != nil {
			t.Fatal(err)
		}
		var cfg config.Config
		said, err := setting.Set(&cfg, key, value)
		var refused *Refusal
		if !errors.As(err, &refused) || said != "" {
			t.Errorf("%s took %q: said %q, error %T %v", key, value, said, err, err)
		}
		if !reflect.DeepEqual(cfg, config.Config{}) {
			t.Errorf("%s refused %q and kept some of it: %+v", key, value, cfg)
		}
	}
	for _, name := range []string{"nosuch", "", "nosuch.model", "Model", "tier", "slot", "local"} {
		var refused *Refusal
		if _, err := Lookup(name); !errors.As(err, &refused) || !strings.Contains(err.Error(), "/config lists every setting") {
			t.Errorf("Lookup(%q) = %v, want a refusal that says where the settings are", name, err)
		}
	}
}

// Not a mistyped value: the address is well formed, and the refusal is about
// what saving it would do.
func TestAnAddressWithAPasswordIsNeverStored(t *testing.T) {
	t.Parallel()
	var cfg config.Config
	err := SetBaseURL(&cfg, "https://someone:hunter2@api.example.com/v1")
	var refused *Refusal
	if err == nil || errors.As(err, &refused) || strings.Contains(err.Error(), "hunter2") {
		t.Errorf("SetBaseURL = %T %v", err, err)
	}
	if cfg.BaseURL != "" {
		t.Error("the address was stored")
	}
}
