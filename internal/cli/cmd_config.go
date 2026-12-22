package cli

import (
	"context"
	"fmt"
	"strings"

	"github.com/onembyte/kolkrabbi/internal/config"
	"github.com/onembyte/kolkrabbi/internal/engine"
	"github.com/onembyte/kolkrabbi/internal/provider"
)

func (a *app) runConfig(ctx context.Context, args []string) error {
	// Keep the old spelling as a hard, side-effect-free redirect. Delegating
	// would leave two supported key commands forever and would bypass the one
	// provider-agnostic command's CI and shape guidance.
	if len(args) > 0 && args[0] == "set-key" {
		return usagef("`/config set-key` was replaced; use `/key` (it asks for the key, hidden)")
	}

	d, err := a.resolve()
	if err != nil {
		return err
	}
	if configWriteCommand(args) {
		if err := a.migrateLegacyCredential(ctx, d); err != nil {
			return err
		}
	}
	cfg, err := config.Load(d.ConfigFile())
	if err != nil {
		return err
	}
	if len(args) >= 2 && args[1] == "local.ephemeral" {
		return a.configLocalLifetime(ctx, cfg, d.ConfigFile(), args)
	}
	if len(args) == 0 {
		a.printSettings(cfg, "")
		return nil
	}
	// `kolk config <text>` is a search — but only when it finds something. A
	// word that matches no setting is far likelier to be a mistyped subcommand
	// than a search for nothing, and answering "no matches" to `config
	// set-everythign` would hide the typo instead of reporting it.
	if len(args) == 1 && !configVerbs[args[0]] {
		if a.printSettings(cfg, args[0]) {
			return nil
		}
		return usagef("%s", usageLine("config"))
	}

	run, known := configCommands[args[0]]
	if !known {
		return usagef("%s", usageLine("config"))
	}
	return run(a, savedSettings{path: d.ConfigFile(), cfg: cfg}, args[1:])
}

// savedSettings is the settings file and what was read from it.
type savedSettings struct {
	path string
	cfg  *config.Config
}

// save writes the settings back. Nothing is announced before it succeeds.
func (s savedSettings) save() error { return config.Save(s.path, s.cfg) }

// configCommands are the words /config acts on. args is what follows the word.
var configCommands = map[string]func(a *app, saved savedSettings, args []string) error{
	"get":          (*app).configGet,
	"set":          (*app).configSet,
	"unset":        (*app).configUnset,
	"show":         (*app).configShow,
	"set-model":    (*app).configSetModel,
	"set-base-url": (*app).configSetBaseURL,
	"set-tier":     (*app).configSetTier,
}

func (a *app) configGet(saved savedSettings, args []string) error {
	if len(args) < 1 {
		return usagef("usage: /config get <key>")
	}
	key, err := lookupConfigKey(args[0])
	if err != nil {
		return err
	}
	value, err := key.get(saved.cfg, args[0])
	if err != nil {
		return err
	}
	fmt.Fprintln(a.stdout, value)
	return nil
}

func (a *app) configSet(saved savedSettings, args []string) error {
	if len(args) < 2 {
		return usagef("usage: /config set <key> <value>")
	}
	key, err := lookupConfigKey(args[0])
	if err != nil {
		return err
	}
	said, err := key.set(saved.cfg, args[0], strings.Join(args[1:], " "))
	if err != nil {
		return err
	}
	if err := saved.save(); err != nil {
		return err
	}
	fmt.Fprintln(a.stdout, said)
	return nil
}

func (a *app) configUnset(saved savedSettings, args []string) error {
	if len(args) < 1 {
		return usagef("usage: /config unset <key>")
	}
	key, err := lookupConfigKey(args[0])
	if err != nil {
		return err
	}
	if key.unset == nil {
		return unknownConfigKey(args[0])
	}
	said, err := key.unset(saved.cfg, args[0])
	if err != nil {
		return err
	}
	if err := saved.save(); err != nil {
		return err
	}
	if key.removed != nil {
		key.removed()
	}
	fmt.Fprintln(a.stdout, said)
	return nil
}

// configShow prints the whole table, as bare /config does: /help offers this
// word for reading the settings, and it used to print three of them.
func (a *app) configShow(saved savedSettings, _ []string) error {
	a.printSettings(saved.cfg, "")
	if len(saved.cfg.Tiers) == 0 {
		fmt.Fprintln(a.stdout, "no effort tiers: every effort uses the session model; /config set effort.<level> <model> adds one")
	}
	return nil
}

func (a *app) configSetModel(saved savedSettings, args []string) error {
	if len(args) < 1 {
		return usagef("usage: /config set-model <model>")
	}
	saved.cfg.Model = strings.Join(args, " ")
	if err := saved.save(); err != nil {
		return err
	}
	fmt.Fprintf(a.stdout, "default model set to %s\n", saved.cfg.Model)
	return nil
}

func (a *app) configSetBaseURL(saved savedSettings, args []string) error {
	if len(args) < 1 {
		return usagef("usage: /config set-base-url <url>")
	}
	if err := provider.RefuseCredentialedEndpoint(args[0]); err != nil {
		return err
	}
	saved.cfg.BaseURL = strings.TrimRight(args[0], "/")
	if err := saved.save(); err != nil {
		return err
	}
	fmt.Fprintf(a.stdout, "base URL set to %s\n", saved.cfg.BaseURL)
	if !provider.IsOpenRouterEndpoint(saved.cfg.BaseURL) {
		// Said at the moment of choosing, because it is the one moment the
		// user is thinking about this endpoint: the OpenRouter key is bound
		// to openrouter.ai and will not be sent here.
		fmt.Fprintln(a.stdout, "this endpoint is used without a key; the OpenRouter key only ever goes to openrouter.ai")
	}
	return nil
}

func (a *app) configSetTier(saved savedSettings, args []string) error {
	if len(args) < 2 {
		return usagef("usage: /config set-tier <%s> <model>", effortWords())
	}
	canonical, ok := engine.NormalizeEffort(args[0])
	if !ok {
		return usagef("unknown effort %q (%s)", args[0], effortWords())
	}
	setTier(saved.cfg, canonical, args[1])
	if err := saved.save(); err != nil {
		return err
	}
	fmt.Fprintf(a.stdout, "tier %s → %s\n", canonical, args[1])
	return nil
}

func configWriteCommand(args []string) bool {
	if len(args) == 0 {
		return false
	}
	switch args[0] {
	case "set-model", "set-base-url":
		return len(args) >= 2
	case "set-tier":
		return len(args) >= 3 && validEffort(args[1])
	case "set":
		return len(args) >= 3
	case "unset":
		return len(args) >= 2
	default:
		return false
	}
}

func parseEffortKey(key string) (string, error) {
	parts := strings.Split(key, ".")
	var level string
	if len(parts) == 3 && parts[0] == "effort" && parts[2] == "model" {
		level = parts[1]
	} else if len(parts) == 2 && (parts[0] == "tier" || parts[0] == "effort") {
		level = parts[1]
	} else {
		return "", usagef("invalid effort config key %q (expected effort.<level>.model)", key)
	}
	canonical, ok := engine.NormalizeEffort(level)
	if !ok {
		return "", usagef("unknown effort %q (%s)", level, effortWords())
	}
	return canonical, nil
}

// effortWords is the effort ladder as usage and error text spell it, from the
// engine's own list so the two cannot drift apart.
func effortWords() string { return strings.Join(engine.CanonicalEfforts, "|") }

func validEffort(s string) bool {
	_, ok := engine.NormalizeEffort(s)
	return ok
}

// configVerbs are the words that are commands rather than search text, so
// `kolk config get` cannot be read as a search for "get".
var configVerbs = map[string]bool{
	"get": true, "set": true, "unset": true, "path": true, "edit": true, "show": true, "list": true,
}

// printSettings renders the settings table, optionally filtered. Every row
// shows the value in effect, with unset rows marked, because the question a
// person opens this to answer is "what is kolk doing", not "what did I type".
func (a *app) printSettings(cfg *config.Config, filter string) bool {
	view := *cfg
	if root, err := verifiedProjectRoot(); err == nil {
		view.Local = cfg.LocalForProject(root)
	}
	rows := view.Settings(defaultModel, provider.DefaultBaseURL)
	filter = strings.ToLower(strings.TrimSpace(filter))
	if filter != "" {
		kept := rows[:0]
		for _, row := range rows {
			if strings.Contains(strings.ToLower(row.Key), filter) ||
				strings.Contains(strings.ToLower(row.Summary), filter) ||
				strings.Contains(strings.ToLower(row.Value), filter) {
				kept = append(kept, row)
			}
		}
		rows = kept
	}
	if len(rows) == 0 {
		return false
	}
	width := 0
	for _, row := range rows {
		if n := len(row.Key); n > width {
			width = n
		}
	}
	for _, row := range rows {
		value := row.Value
		if row.Default {
			value += "  (default)"
		}
		fmt.Fprintf(a.stdout, "%-*s  %s\n", width, row.Key, value)
	}
	fmt.Fprintf(a.stdout, "\n%d settings · /config <text> to search · /config set <key> <value>\n", len(rows))
	return true
}
