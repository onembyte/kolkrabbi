package cli

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/onembyte/kolkrabbi/internal/config"
	"github.com/onembyte/kolkrabbi/internal/engine"
	"github.com/onembyte/kolkrabbi/internal/provider"
	"github.com/onembyte/kolkrabbi/internal/shell"
	"github.com/onembyte/kolkrabbi/internal/tui"
)

// configKey is how /config reads, changes and removes one setting. Each
// function is given the key as it was typed, because one entry can answer for
// a family (slot.<name>). What set and unset return is announced once the
// change is on disk, so neither prints.
type configKey struct {
	get   func(cfg *config.Config, key string) (string, error)
	set   func(cfg *config.Config, key, val string) (said string, err error)
	unset func(cfg *config.Config, key string) (said string, err error)
	// removed runs once a removal is on disk, for a setting this process is
	// already using.
	removed func()
}

// configKeys holds every setting by name. A name that ends in a dot answers
// for every key that starts with it.
var configKeys = map[string]configKey{
	"model":                         modelKey,
	"model.default":                 modelKey,
	"mode":                          modeKey,
	"effort":                        effortKey,
	"base_url":                      baseURLKey,
	"auto_restart_after_update":     autoRestartKey,
	"max_run_cost_usd":              runCostKey,
	"max_concurrent_tasks":          concurrentTasksKey,
	"mouse":                         mouseKey,
	"isolation":                     isolationKey,
	"sandbox":                       sandboxKey,
	"subagent_network":              subagentNetworkKey,
	"slot.":                         slotKey,
	"routing.on_subscription_limit": subscriptionLimitKey,
	"routing.on_free_exhausted":     freeExhaustedKey,
	"theme":                         themeKey,
	"continuity.mode":               continuityKey,
	"continuity.select":             continuityKey,
	"continuity.preferred":          continuityKey,
	"continuity.order":              continuityKey,
	"continuity.resume":             resumeKey,
	"effort.":                       tierKey,
	"tier.":                         tierKey,
	"local.":                        localKey,
}

func lookupConfigKey(name string) (configKey, error) {
	if key, known := configKeys[name]; known {
		return key, nil
	}
	family, _, dotted := strings.Cut(name, ".")
	if key, known := configKeys[family+"."]; dotted && known {
		return key, nil
	}
	return configKey{}, unknownConfigKey(name)
}

func unknownConfigKey(name string) error {
	return usagef("unknown config key %q; /config lists every setting", name)
}

// orInherited is a saved value, or what stands in for one that is not set.
func orInherited(value, inherited string) string {
	if value == "" {
		return "(unset — " + inherited + ")"
	}
	return value
}

var modelKey = configKey{
	get: func(cfg *config.Config, _ string) (string, error) {
		return orInherited(cfg.Model, "inherits "+defaultModel), nil
	},
	set: func(cfg *config.Config, _, val string) (string, error) {
		cfg.Model = val
		return "model → " + val, nil
	},
	unset: func(cfg *config.Config, _ string) (string, error) {
		cfg.Model = ""
		return "removed model", nil
	},
}

// modeKey and effortKey are where a new session starts (openSession). They do
// not touch the session they are typed in, and say so.
var modeKey = configKey{
	get: func(cfg *config.Config, _ string) (string, error) {
		return orInherited(cfg.Mode, "inherits "+engine.ModeCode), nil
	},
	set: func(cfg *config.Config, _, val string) (string, error) {
		mode, err := parseMode(val)
		if err != nil {
			return "", usagef("%v", err)
		}
		cfg.Mode = mode
		return "mode → " + mode + " (new sessions start in it; /mode changes this one)", nil
	},
	unset: func(cfg *config.Config, _ string) (string, error) {
		cfg.Mode = ""
		return "removed mode; back to " + engine.ModeCode, nil
	},
}

var effortKey = configKey{
	get: func(cfg *config.Config, _ string) (string, error) {
		return orInherited(cfg.Effort, "inherits "+engine.EffortMedium), nil
	},
	set: func(cfg *config.Config, _, val string) (string, error) {
		effort, err := parseEffort(val)
		if err != nil {
			return "", usagef("%v", err)
		}
		cfg.Effort = effort
		return "effort → " + effort + " (new sessions start at it; /effort changes this one)", nil
	},
	unset: func(cfg *config.Config, _ string) (string, error) {
		cfg.Effort = ""
		return "removed effort; back to " + engine.EffortMedium, nil
	},
}

func parseMode(word string) (string, error) {
	mode := strings.ToLower(strings.TrimSpace(word))
	if !slices.Contains(engine.Modes, mode) {
		return "", fmt.Errorf("unknown mode %q (%s)", word, strings.Join(engine.Modes, "|"))
	}
	return mode, nil
}

func parseEffort(word string) (string, error) {
	effort, known := engine.NormalizeEffort(word)
	if !known {
		return "", fmt.Errorf("unknown effort %q (%s)", word, effortWords())
	}
	return effort, nil
}

var baseURLKey = configKey{
	get: func(cfg *config.Config, _ string) (string, error) {
		return orInherited(cfg.BaseURL, "inherits "+provider.DefaultBaseURL), nil
	},
	set: func(cfg *config.Config, _, val string) (string, error) {
		if err := setBaseURL(cfg, val); err != nil {
			return "", err
		}
		return "base_url → " + cfg.BaseURL + endpointKeyNote(cfg.BaseURL), nil
	},
	unset: func(cfg *config.Config, _ string) (string, error) {
		cfg.BaseURL = ""
		return "removed base_url", nil
	},
}

// setBaseURL is the one way an address reaches the settings, for both commands
// that save one: a password in it must never get as far as the file.
func setBaseURL(cfg *config.Config, address string) error {
	if err := provider.RefuseCredentialedEndpoint(address); err != nil {
		return err
	}
	cfg.BaseURL = strings.TrimRight(address, "/")
	return nil
}

// endpointKeyNote is the line that says which key an address is used with. It
// is said at the moment of choosing, because it is the one moment the user is
// thinking about this endpoint. The OpenRouter key is bound to openrouter.ai
// and is not sent anywhere else.
func endpointKeyNote(baseURL string) string {
	if provider.IsOpenRouterEndpoint(baseURL) {
		return ""
	}
	if vendor, keyed := provider.KeyedVendorOrigin(baseURL); keyed {
		return fmt.Sprintf("\nthis endpoint is used with your %s API key; /key %s adds it", vendor, vendor)
	}
	return "\nthis endpoint is used without a key; the OpenRouter key only ever goes to openrouter.ai"
}

var autoRestartKey = configKey{
	get: func(cfg *config.Config, _ string) (string, error) {
		if cfg.AutoRestartAfterUpdate == nil {
			return orInherited("", "inherits off"), nil
		}
		return map[bool]string{true: "on", false: "off"}[*cfg.AutoRestartAfterUpdate], nil
	},
	set: func(cfg *config.Config, _, val string) (string, error) {
		on, err := config.ParseOnOff(val)
		if err != nil {
			return "", usagef("auto_restart_after_update: %v", err)
		}
		cfg.AutoRestartAfterUpdate = &on
		return "auto_restart_after_update → " + val, nil
	},
	unset: func(cfg *config.Config, _ string) (string, error) {
		cfg.AutoRestartAfterUpdate = nil
		return "removed auto_restart_after_update; back to off", nil
	},
}

var runCostKey = configKey{
	get: func(cfg *config.Config, _ string) (string, error) {
		if cfg.MaxRunCostUSD > 0 {
			return fmt.Sprintf("%.2f", cfg.MaxRunCostUSD), nil
		}
		return orInherited("", "no ceiling"), nil
	},
	set: func(cfg *config.Config, _, val string) (string, error) {
		ceiling, err := strconv.ParseFloat(strings.TrimSpace(val), 64)
		if err != nil {
			return "", usagef("max_run_cost_usd: %q is not a number", val)
		}
		// Zero is meaningful — it is how the ceiling is expressed as "none"
		// in the config — but a negative one is a run that is over budget
		// before it starts.
		if ceiling < 0 {
			return "", usagef("max_run_cost_usd: %.2f is negative; use 0 for no ceiling", ceiling)
		}
		cfg.MaxRunCostUSD = ceiling
		return fmt.Sprintf("max_run_cost_usd → %.2f", ceiling), nil
	},
	unset: func(cfg *config.Config, _ string) (string, error) {
		cfg.MaxRunCostUSD = 0
		return "removed max_run_cost_usd; a run has no cost ceiling", nil
	},
}

var concurrentTasksKey = configKey{
	get: func(cfg *config.Config, _ string) (string, error) {
		if cfg.MaxConcurrentTasks > 0 {
			return strconv.Itoa(cfg.MaxConcurrentTasks), nil
		}
		return orInherited("", fmt.Sprintf("inherits %d", engine.DefaultConcurrentTasks)), nil
	},
	set: func(cfg *config.Config, _, val string) (string, error) {
		width, err := strconv.Atoi(strings.TrimSpace(val))
		if err != nil {
			return "", usagef("max_concurrent_tasks: %q is not a whole number", val)
		}
		// One is sequential, which is a choice. Zero is a run that never
		// starts a task, which is not.
		if width < 1 {
			return "", usagef("max_concurrent_tasks: %d would run nothing; one is the minimum", width)
		}
		cfg.MaxConcurrentTasks = width
		return fmt.Sprintf("max_concurrent_tasks → %d", width), nil
	},
	unset: func(cfg *config.Config, _ string) (string, error) {
		cfg.MaxConcurrentTasks = 0
		return fmt.Sprintf("removed max_concurrent_tasks; back to %d at a time", engine.DefaultConcurrentTasks), nil
	},
}

var mouseKey = configKey{
	get: func(cfg *config.Config, _ string) (string, error) {
		return orInherited(cfg.Mouse, "on: click in the composer to place the cursor"), nil
	},
	set: func(cfg *config.Config, _, val string) (string, error) {
		state := strings.ToLower(strings.TrimSpace(val))
		if state != "on" && state != "off" {
			return "", usagef("mouse: %q is not on or off", val)
		}
		cfg.Mouse = state
		return "mouse → " + state + " (takes effect in the next session)", nil
	},
	unset: func(cfg *config.Config, _ string) (string, error) {
		cfg.Mouse = ""
		return "removed mouse; back to on", nil
	},
}

var isolationKey = configKey{
	get: func(cfg *config.Config, _ string) (string, error) {
		return orInherited(cfg.Isolation, config.IsolationWorktree+": each writing subagent in its own git worktree"), nil
	},
	set: func(cfg *config.Config, _, val string) (string, error) {
		where := strings.ToLower(strings.TrimSpace(val))
		if where != config.IsolationWorktree && where != config.IsolationShared {
			return "", usagef("isolation: %q is not a place; use %s (each writer in its own git worktree) or %s (one tree, one writer at a time)", val, config.IsolationWorktree, config.IsolationShared)
		}
		cfg.Isolation = where
		return "isolation → " + where, nil
	},
	unset: func(cfg *config.Config, _ string) (string, error) {
		cfg.Isolation = ""
		return "removed isolation; back to " + config.IsolationWorktree + ", each writing subagent in its own git worktree", nil
	},
}

var sandboxKey = configKey{
	get: func(cfg *config.Config, _ string) (string, error) {
		return orInherited(cfg.Sandbox, "inherits off"), nil
	},
	set: func(cfg *config.Config, _, val string) (string, error) {
		state := strings.ToLower(strings.TrimSpace(val))
		if state != "on" && state != "off" {
			// No "auto": a sandbox that downgrades itself is one nobody notices.
			return "", usagef("sandbox: %q is not a setting; use on or off", val)
		}
		cfg.Sandbox = state
		said := "sandbox → " + state
		if state == "on" {
			if _, err := shell.Mechanism(); err != nil {
				said += fmt.Sprintf("\nnote: %v — sandboxed commands will refuse on this machine until /sandbox off", err)
			}
		}
		return said, nil
	},
	unset: func(cfg *config.Config, _ string) (string, error) {
		cfg.Sandbox = ""
		return "removed sandbox", nil
	},
}

var subagentNetworkKey = configKey{
	get: func(cfg *config.Config, _ string) (string, error) {
		return orInherited(cfg.SubagentNetwork, "inherits "+engine.SubagentNetworkAuto), nil
	},
	set: func(cfg *config.Config, _, val string) (string, error) {
		policy, ok := engine.NormalizeSubagentNetwork(val)
		if !ok {
			return "", usagef("subagent_network: %q is not a policy; use auto, on, or off", val)
		}
		cfg.SubagentNetwork = policy
		said := "subagent_network → " + policy
		if policy == engine.SubagentNetworkOff {
			said += "\nstrict: a claude child has no network switch and will be refused; codex children run with network off"
		}
		return said, nil
	},
	unset: func(cfg *config.Config, _ string) (string, error) {
		cfg.SubagentNetwork = ""
		return "removed subagent_network; back to " + engine.SubagentNetworkAuto, nil
	},
}

// slotKey answers for slot.<name>, the model a role runs on.
var slotKey = configKey{
	get: func(cfg *config.Config, key string) (string, error) {
		return orInherited(cfg.Slots[strings.TrimPrefix(key, "slot.")], "chosen from the catalogue"), nil
	},
	set: func(cfg *config.Config, key, val string) (string, error) {
		name := strings.TrimPrefix(key, "slot.")
		// Validated at the point of typing. The alternative is a warning at
		// the next session start, which on a setting nobody looks at twice
		// means paying for the wrong model until they happen to notice.
		if err := engine.ValidateSlots(map[string]string{name: val}); err != nil {
			return "", usagef("%v", err)
		}
		if cfg.Slots == nil {
			cfg.Slots = map[string]string{}
		}
		cfg.Slots[name] = val
		return "slot." + name + " → " + val, nil
	},
	unset: func(cfg *config.Config, key string) (string, error) {
		name := strings.TrimPrefix(key, "slot.")
		delete(cfg.Slots, name)
		// An emptied map is nilled so it leaves the file entirely: a
		// `"slots": {}` left behind reads as a decision someone made.
		if len(cfg.Slots) == 0 {
			cfg.Slots = nil
		}
		return "removed slot." + name, nil
	},
}

// The two routing knobs are deprecated aliases of continuity keys, so reading
// one also says what is in effect.
var subscriptionLimitKey = configKey{
	get: func(cfg *config.Config, _ string) (string, error) {
		return fmt.Sprintf("%s (deprecated: an alias of continuity.mode; effective mode is %s)",
			orInherited(cfg.Routing.OnSubscriptionLimit, "inherits ask"), cfg.EffectiveContinuity().Mode), nil
	},
	set: func(cfg *config.Config, _, val string) (string, error) {
		policy, err := engine.NormalizeSubscriptionLimit(val)
		if err != nil {
			return "", usagef("routing.on_subscription_limit: %v", err)
		}
		cfg.Routing.OnSubscriptionLimit = policy
		return "routing.on_subscription_limit → " + policy, nil
	},
	unset: func(cfg *config.Config, _ string) (string, error) {
		cfg.Routing.OnSubscriptionLimit = ""
		return "removed routing.on_subscription_limit; back to asking", nil
	},
}

var freeExhaustedKey = configKey{
	get: func(cfg *config.Config, _ string) (string, error) {
		return fmt.Sprintf("%s (deprecated: an alias of continuity.order; effective order is %s)",
			orInherited(cfg.Routing.OnFreeExhausted, "inherits free"), strings.Join(cfg.EffectiveContinuity().Order, ", ")), nil
	},
	set: func(cfg *config.Config, _, val string) (string, error) {
		policy, err := engine.NormalizeFreeExhausted(val)
		if err != nil {
			return "", usagef("routing.on_free_exhausted: %v", err)
		}
		cfg.Routing.OnFreeExhausted = policy
		return "routing.on_free_exhausted → " + policy, nil
	},
	unset: func(cfg *config.Config, _ string) (string, error) {
		cfg.Routing.OnFreeExhausted = ""
		return "removed routing.on_free_exhausted; back to staying free", nil
	},
}

var themeKey = configKey{
	get: func(cfg *config.Config, _ string) (string, error) {
		return orInherited(cfg.Theme, "kolkrabbi"), nil
	},
	set: func(cfg *config.Config, _, val string) (string, error) {
		if err := tui.SetTheme(val); err != nil {
			return "", usagef("theme: %v", err)
		}
		cfg.Theme = tui.ActiveTheme()
		return "theme → " + cfg.Theme, nil
	},
	unset: func(cfg *config.Config, _ string) (string, error) {
		cfg.Theme = ""
		return "removed theme; back to kolkrabbi", nil
	},
	removed: func() { _ = tui.SetTheme("") },
}

// continuityKey answers for the continuity settings that are read as they take
// effect, with the deprecated routing knobs folded in.
var continuityKey = configKey{
	get: func(cfg *config.Config, key string) (string, error) { return effectiveContinuity(cfg, key), nil },
	set: func(cfg *config.Config, key, val string) (string, error) {
		if err := setContinuityKey(cfg, key, val); err != nil {
			return "", usagef("%s: %v", key, err)
		}
		return effectiveContinuity(cfg, key), nil
	},
	unset: func(cfg *config.Config, key string) (string, error) {
		switch key {
		case "continuity.mode":
			cfg.Continuity.Mode = ""
		case "continuity.select":
			cfg.Continuity.Select = ""
		case "continuity.preferred":
			cfg.Continuity.Preferred = nil
		case "continuity.order":
			cfg.Continuity.Order = nil
		}
		return "removed " + key + "; back to its default", nil
	},
}

func effectiveContinuity(cfg *config.Config, key string) string {
	effective := cfg.EffectiveContinuity()
	switch key {
	case "continuity.mode":
		return effective.Mode
	case "continuity.select":
		return effective.Select
	case "continuity.preferred":
		if len(effective.Preferred) == 0 {
			return "(none — no free model joins a chain until one is listed here)"
		}
		return strings.Join(effective.Preferred, ", ")
	default:
		return strings.Join(effective.Order, ", ")
	}
}

// setContinuityKey validates and stores one continuity key.
func setContinuityKey(cfg *config.Config, key, val string) error {
	switch key {
	case "continuity.mode":
		mode, err := engine.NormalizeContinuityMode(val)
		if err != nil {
			return err
		}
		cfg.Continuity.Mode = mode
	case "continuity.select":
		selection, err := engine.NormalizeContinuitySelect(val)
		if err != nil {
			return err
		}
		cfg.Continuity.Select = selection
	case "continuity.preferred":
		var list []string
		for _, item := range strings.Split(val, ",") {
			if item = strings.TrimSpace(item); item != "" {
				list = append(list, item)
			}
		}
		cfg.Continuity.Preferred = list
	case "continuity.order":
		order, err := engine.NormalizeContinuityOrder(strings.Split(val, ","))
		if err != nil {
			return err
		}
		cfg.Continuity.Order = order
	}
	return nil
}

var resumeKey = configKey{
	get: func(cfg *config.Config, _ string) (string, error) {
		return orInherited(cfg.Continuity.Resume, "auto: comes back when the limit lifts"), nil
	},
	set: func(cfg *config.Config, _, val string) (string, error) {
		policy, err := engine.NormalizeResume(val)
		if err != nil {
			return "", usagef("continuity.resume: %v", err)
		}
		cfg.Continuity.Resume = policy
		return "continuity.resume → " + policy, nil
	},
	unset: func(cfg *config.Config, _ string) (string, error) {
		cfg.Continuity.Resume = ""
		return "removed continuity.resume; back to auto", nil
	},
}

// tierKey answers for effort.<level>.model and its older spelling tier.<level>.
var tierKey = configKey{
	get: func(cfg *config.Config, key string) (string, error) {
		canonical, err := parseEffortKey(key)
		if err != nil {
			return "", err
		}
		return orInherited(cfg.Tiers[canonical], "inherits model "+orDefault(cfg.Model, defaultModel)), nil
	},
	set: func(cfg *config.Config, key, val string) (string, error) {
		canonical, err := parseEffortKey(key)
		if err != nil {
			return "", err
		}
		setTier(cfg, canonical, val)
		return "effort." + canonical + ".model → " + val, nil
	},
	unset: func(cfg *config.Config, key string) (string, error) {
		canonical, err := parseEffortKey(key)
		if err != nil {
			return "", err
		}
		delete(cfg.Tiers, canonical)
		for _, leg := range []string{"quick", "standard", "deep", "ultra"} {
			if c, _ := engine.NormalizeEffort(leg); c == canonical {
				delete(cfg.Tiers, leg)
			}
		}
		return "removed effort." + canonical + ".model", nil
	},
}

func setTier(cfg *config.Config, effort, model string) {
	if cfg.Tiers == nil {
		cfg.Tiers = map[string]string{}
	}
	cfg.Tiers[effort] = model
}

// localKey answers for local.*, whose own keys and values config knows.
var localKey = configKey{
	get: func(cfg *config.Config, key string) (string, error) {
		value, known := config.GetLocal(cfg, key)
		if !known {
			return "", unknownConfigKey(key)
		}
		return orInherited(value, "Kolkrabbi computes it"), nil
	},
	set: func(cfg *config.Config, key, val string) (string, error) {
		if err := config.SetLocal(cfg, key, val); err != nil {
			return "", usagef("%s", err)
		}
		stored, _ := config.GetLocal(cfg, key)
		return key + " → " + stored, nil
	},
	unset: func(cfg *config.Config, key string) (string, error) {
		if err := config.UnsetLocal(cfg, key); err != nil {
			return "", usagef("%s", err)
		}
		return "removed " + key, nil
	},
}
