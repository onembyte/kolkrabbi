package cli

import (
	"context"
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/onembyte/kolkrabbi/internal/commands"
	"github.com/onembyte/kolkrabbi/internal/engine"
	"github.com/onembyte/kolkrabbi/internal/provider"
	"github.com/onembyte/kolkrabbi/internal/redact"
	"github.com/onembyte/kolkrabbi/internal/tui"
)

type slashCommand struct {
	name    string
	args    string
	summary string
	// choices is the command's fixed vocabulary for completion, by
	// position; see tui.Choice. What the args text says may be typed, the
	// composer finishes — a test derives one from the other.
	choices []tui.Choice
	run     slashRun
}

func words(list ...string) []tui.Choice { return []tui.Choice{{Words: list}} }

// slashCommandTable is every command a session answers: what /help and the
// composer say about it, and what runs it. It is filled in init because some
// of what it runs prints the table, which a plain initializer cannot refer to.
var slashCommandTable []slashCommand

func init() {
	slashCommandTable = []slashCommand{
		{"key", "[<provider>] | - | --why [<provider>] | --backend <keychain|file> [<provider>]", "add an API key (read hidden, never from the line); --why shows where it comes from; --backend moves it", []tui.Choice{{Words: []string{"-", "--why", "--backend"}}, {After: []string{"--backend"}, Words: []string{"keychain", "file"}}}, stays((*app).slashKey)},
		{"mode", "[chat|code|agent]", "pick or switch mode (agent = orchestrated; bare opens a picker)", words("chat", "code", "agent"), stays((*app).slashMode)},
		{"effort", "[low|medium|high|max|ultra]", "pick effort (bare opens a picker in a terminal) or set reasoning and tool-round allowance", words("low", "medium", "high", "max", "ultra"), stays((*app).slashEffort)},
		{"model", "[id | alias] [effort]", "pick or switch this session's model (bare opens a picker in a terminal)", nil, stays((*app).slashModel)},
		{"models", "[--refresh] [filter]", "list model catalogs; --refresh asks the gateway and signed-in vendors again", words("--refresh"), reports("could not list models", (*app).runModels)},
		{"plans", "[filter] | login <provider> <plan>", "list plans or start provider-owned login", words("login"), thenSignIn(reports("plans error", (*app).runPlans))},
		{"plogin", "[filter]", "search plans and start provider-owned login", nil, thenSignIn(reports("plan login error", (*app).runPlanLogin))},
		{"pmodels", "[filter]", "list models and effort levels exposed by plan connectors", nil, reports("pmodels error", (*app).runPlanModels)},
		{"pmodels-refresh", "[filter]", "refresh signed-in provider catalogs and list plan models", nil, reports("pmodels refresh error", (*app).refreshPlanModels)},
		{"agents", "", "what the agents of this run, or the last one, did — model, effort, task and every step", nil, stays((*app).slashAgents)},
		{"localia", "[setup | serve | stop | models [filter] | plan <model> | pull [--yes] <model> | add <name> <host:port> | rm <name> | list | use <name> [model] | direct [--yes] <command…>]", "local models: this machine's native setup, hardware and pulls, and endpoints on the LAN or at one address", []tui.Choice{{Words: []string{"setup", "serve", "stop", "models", "plan", "pull", "add", "rm", "list", "use", "direct"}}, {After: []string{"pull"}, Words: []string{"--yes"}}, {After: []string{"direct"}, Words: []string{"--yes"}}}, stays((*app).slashLocalia)},
		{"compact", "[undo]", "shrink the conversation now, or put back the last one", words("undo"), stays((*app).slashCompact)},
		{"remember", "[--project] <note>", "add one line of standing guidance", words("--project"), stays((*app).slashRemember)},
		{"config", "[get <k> | set <k> <v> | unset <k> | show]", "read and write saved settings", words("get", "set", "unset", "show"), reports("config error", (*app).runConfig)},
		{"update", "", "install the latest verified release", nil, (*app).slashUpdate},
		{"stats", "[--json]", "100% local usage and rating dashboard", words("--json"), reports("stats error", (*app).runStats)},
		{"dash", "[--addr 127.0.0.1:0]", "open the local usage dashboard in a browser", words("--addr"), stays((*app).slashDash)},
		{"version", "[--json]", "print the running build", words("--json"), reports("version error", (*app).runVersion)},
		{"rate", "<1-5>", "rate the last turn for local stats", words("1", "2", "3", "4", "5"), stays((*app).slashRate)},
		{"permissions", "[ask|auto-approve|full-auto]", "choose permissions (bare opens a picker in a terminal)", words("ask", "auto-approve", "full-auto"), stays((*app).slashPermissions)},
		{"sandbox", "[on|off]", "choose OS sandbox (bare opens a picker in a terminal); off by default", words("on", "off"), stays((*app).slashSandbox)},
		{"ask", "", "confirm before changing a file or running a command", nil, setsTier("ask")},
		{"auto-approve", "", "edit inside the project without asking; still ask before commands", nil, setsTier("auto-approve")},
		{"full-auto", "", "stop asking; the floor still refuses", nil, setsTier("full-auto")},
		{"new", "", "start a fresh saved session", nil, stays((*app).slashNew)},
		{"clear", "", "alias for /new", nil, stays((*app).slashNew)},
		{"session", "", "show the current session id and file, and how to export it", nil, stays((*app).slashSession)},
		{"changes", "", "list files modified by this session", nil, stays((*app).slashChanges)},
		{"diff", "[path]", "show what this session changed, as a diff", nil, stays((*app).slashDiff)},
		{"plan", "[off]", "read-only: explore and propose, without writing or running anything", words("off"), stays((*app).slashPlan)},
		{"saga", "inline marker", "mark this normal request for careful, checkpointed progression", nil, stays((*app).slashSaga)},
		{"devices", "[revoke <id>]", "list paired devices, or revoke one without stopping the session", words("revoke"), reports("devices", (*app).runDevices)},
		{"undo", "[task <n> | all]", "take back the last turn and keep what you changed since; task: one subagent's file changes; all: your changes too", words("task", "all"), stays((*app).slashUndo)},
		{"rewind", "[all]", "restore the files of the last turn that changed any, not the conversation; all: what you changed since too", words("all"), stays((*app).slashRewind)},
		{"commit", "", "draft a commit message from the staged diff, and stop", nil, stays((*app).slashCommit)},
		{"pr", "", "draft a pull request title and body, and hand over `gh pr create`", nil, stays((*app).slashPullRequest)},
		{"doctor", "", "check keys, directories, terminal and network", nil, stays((*app).slashDoctor)},
		{"theme", "[kolkrabbi|nord|quiet]", "pick a theme (bare opens a picker in a terminal); /config set theme keeps it", nil, stays((*app).slashTheme)},
		{"mcp", "add <name> <command> [args…] | rm <name> | list | tools", "tool servers: their tools appear as <name>__<tool> and answer to `allow mcp(<name>__*)`", words("add", "rm", "list", "tools"), stays((*app).slashMCP)},
		{"resume", "[discard]", "continue saved work; discard abandons the request and keeps files/history", words("discard"), stays((*app).slashResume)},
		{"continue", "[n]", "switch to the nth equivalent model the pause recommended and re-send the turn", nil, stays((*app).continueNow)},
		{"help", "", "show all slash commands", nil, stays((*app).slashHelp)},
		{"exit", "", "quit Kolkrabbi", nil, slashExit},
		{"quit", "", "alias for /exit", nil, slashExit},
	}
}

// slashAliases are other spellings a session accepts. They are left out of the
// table so that /help stays one row per command.
var slashAliases = map[string]string{"permission": "permissions"}

func slashSuggestions() []tui.CommandSpec {
	commands := make([]tui.CommandSpec, 0, len(slashCommandTable))
	for _, command := range slashCommandTable {
		usage := "/" + command.name
		if command.args != "" {
			usage += " " + command.args
		}
		choices := append([]tui.Choice(nil), command.choices...)
		// Vocabularies that live elsewhere ride along: the themes the TUI
		// knows, and the providers a key may belong to.
		switch command.name {
		case "theme":
			choices = append(choices, tui.Choice{Words: tui.Themes()})
		case "key":
			providers := append([]string{"openrouter"}, provider.KeyedVendors()...)
			choices = append(choices, tui.Choice{Words: providers}, tui.Choice{After: []string{"--why"}, Words: providers})
		}
		commands = append(commands, tui.CommandSpec{
			Name: command.name, Usage: usage, Summary: command.summary, Choices: choices,
		})
	}
	return commands
}

func printSlashHelp(out interface{ Write([]byte) (int, error) }) {
	writeSlashTable(out, "")
}

// slashColumn is where a command's summary starts, in /help and kolk help
// alike. Aligning to the widest usage instead put every summary about 170
// columns in, off the edge of any ordinary terminal, once /localia's grammar
// grew; a usage too long for the column now takes a row of its own, with its
// summary at the column on the next.
const slashColumn = 42

func writeSlashTable(out interface{ Write([]byte) (int, error) }, indent string) {
	for _, command := range slashCommandTable {
		usage := "/" + command.name
		if command.args != "" {
			usage += " " + command.args
		}
		if utf8.RuneCountInString(usage) < slashColumn {
			_, _ = fmt.Fprintf(out, "%s%-*s %s\n", indent, slashColumn, usage, command.summary)
			continue
		}
		_, _ = fmt.Fprintf(out, "%s%s\n%s%*s %s\n", indent, usage, indent, slashColumn, "", command.summary)
	}
}

// splitModelSelection separates the optional effort emitted by the model
// picker from the model reference. Model ids are single command arguments in
// every catalog, while the picker appends one effort word for plan-backed rows.
// Keeping this at the slash boundary means both typed commands and picker
// commands use exactly the same switching path.
func splitModelSelection(arg string) (string, string) {
	cleaned := strings.TrimSpace(arg)
	fields := strings.Fields(cleaned)
	if len(fields) < 2 {
		return cleaned, ""
	}
	last := fields[len(fields)-1]
	effort, ok := engine.NormalizeEffort(last)
	if !ok {
		return cleaned, ""
	}
	return strings.TrimSpace(cleaned[:len(cleaned)-len(last)]), effort
}

// reportAgentLane says what an orchestrated run may spend on.
//
// The roster is printed on entering agent mode, before it can cost anything.
// A limit nobody can see is one people meet by being surprised, and this one is
// worth seeing twice: it names the ceiling, and it names what is below it, so
// the difference between "I picked a cheap model" and "cheap work will run
// cheaply" is visible rather than assumed.
func (a *app) reportAgentLane(ag *engine.Agent) {
	if ag.Mode != engine.ModeAgent {
		return
	}
	roster := ag.Roster(a.rungAvailable())
	if roster.Discovered {
		models := make([]string, 0, len(roster.Rungs))
		for _, rung := range roster.Rungs {
			models = append(models, rung.Model)
		}
		fmt.Fprintf(a.stdout, "agent lane: %s\n", strings.Join(models, " → "))
		if roster.LoginModel != "" {
			fmt.Fprintf(a.stdout, "  /plans login can unlock %s for simple tasks\n", roster.LoginModel)
		} else if len(roster.Rungs) == 1 {
			fmt.Fprintln(a.stdout, "  no lower model is ranked and available; tasks use your selection")
		} else {
			fmt.Fprintln(a.stdout, "  hard → selected · routine → next lower · trivial → lowest")
		}
		if len(roster.Blocked) > 0 {
			fmt.Fprintf(a.stdout, "  capped at %s — %s out of reach\n", ag.SessionModel(), strings.Join(roster.Blocked, ", "))
		}
		return
	}
	// Only rungs the vendor still lists are worth naming as refused: telling
	// someone gpt-5.6-pro is out of reach when the vendor no longer offers it
	// is a limit on nothing.
	store := a.vendorCatalogs()
	var blocked []string
	for _, rung := range engine.ModelsAboveCeiling(ag.SessionModel()) {
		vendor, _, _ := strings.Cut(rung, "-")
		if vendor == "gpt" {
			vendor = "codex"
		}
		if _, known := store.Vendors[vendor]; !known || a.vendorKnowsModel(store, vendor, rung) {
			blocked = append(blocked, rung)
		}
	}
	if len(roster.Rungs) < 2 && len(blocked) == 0 {
		// On no ranked ladder, or at the top of one with nothing cheaper
		// signed in. The first is not worth a line: it would be a claim kolk
		// cannot make. The second used to be silent too — "says nothing the
		// user did not just choose" — but a Fable session that could run its
		// commits on Haiku, and does not because no connector is signed in,
		// is a saving the user did not know was on the table. Say what a
		// sign-in would change, and only that.
		if below := engine.ModelsBelowCeiling(ag.SessionModel()); len(below) > 0 {
			fmt.Fprintf(a.stdout, "agent lane: %s only — nothing cheaper is signed in; `/plans login` lets trivial work run on %s\n",
				ag.SessionModel(), below[len(below)-1])
		}
		return
	}

	models := make([]string, 0, len(roster.Rungs))
	for _, rung := range roster.Rungs {
		models = append(models, rung.Model)
	}
	fmt.Fprintf(a.stdout, "agent lane: %s\n", strings.Join(models, " → "))
	if len(blocked) > 0 {
		fmt.Fprintf(a.stdout, "  capped at %s — %s out of reach\n",
			ag.SessionModel(), strings.Join(blocked, " and "))
	}
	if len(roster.Rungs) == 1 && len(blocked) > 0 {
		// Being told what is refused without being told what is available is
		// half an answer, and this is the half people act on.
		fmt.Fprintln(a.stdout, "  nothing cheaper is signed in, so every task runs on your model")
	}
}

// lookupSlash finds the command a line's first word names, slash included.
func lookupSlash(word string) (slashCommand, bool) {
	name, slashed := strings.CutPrefix(word, "/")
	if !slashed {
		return slashCommand{}, false
	}
	if listed, isAlias := slashAliases[name]; isAlias {
		name = listed
	}
	for _, command := range slashCommandTable {
		if command.name == name {
			return command, true
		}
	}
	return slashCommand{}, false
}

// slash runs one command line and reports whether it ends the session.
func (a *app) slash(ctx context.Context, ag *engine.Agent, line string) bool {
	cmd := strings.Fields(line)[0]
	arg := strings.TrimSpace(strings.TrimPrefix(line, cmd))
	if command, known := lookupSlash(cmd); known {
		// /help answers whatever comes with it: it is for someone who does not
		// know the commands yet.
		if command.args == "" && arg != "" && command.name != "help" {
			a.refuseWords(command.name, arg)
			return false
		}
		return command.run(a, ctx, ag, arg)
	}
	a.slashMarkdown(ctx, ag, strings.TrimPrefix(cmd, "/"), arg)
	return false
}

// refuseWords answers a command whose words it does not know. It has not run:
// `/undo tsk 2` is a slip, and taking back the whole turn is not what it asked.
func (a *app) refuseWords(name, words string) {
	fmt.Fprintf(a.stdout, "/%s does not take %q, so nothing was done. %s\n", name, redact.Scrub(words), sessionUsageLine(name))
}

// markdownCommand looks one up by name.
//
// The directories are read on demand rather than cached, and the measurement
// says that is fine: a lookup costs one ReadDir of a directory that usually
// does not exist. Caching would mean a file added mid-session did not work
// until the session restarted, which is the wrong trade for something a person
// edits while using it.
func (a *app) markdownCommand(name string) (commands.Command, bool) {
	for _, command := range a.markdownCommands() {
		if command.Name == name {
			return command, true
		}
	}
	return commands.Command{}, false
}

func (a *app) markdownCommands() []commands.Command {
	d, err := a.resolve()
	if err != nil {
		return nil
	}
	return commands.Load(projectRoot(), d.Config)
}

// permissionTiers is the whole permission model, in the order a person should
// read it: safest first.
var permissionTiers = []struct {
	tier    engine.Permission
	summary string
}{
	{engine.PermissionAsk, "asks before changing a file or running a command"},
	{engine.PermissionAutoApprove, "edits inside the project without asking; still asks before running a command or leaving the project"},
	{engine.PermissionFullAuto, "stops asking; still refuses the floor and logs every step outside the project"},
}

// showPermissions lists the tiers and marks the active one.
func (a *app) showPermissions(ag *engine.Agent) {
	fmt.Fprintln(a.stdout, "permission tiers — choose with /permissions <tier>, or /ask, /auto-approve, /full-auto")
	for _, entry := range permissionTiers {
		marker := "  "
		if ag.Permission == entry.tier {
			marker = "→ "
		}
		fmt.Fprintf(a.stdout, "%s%-13s %s\n", marker, entry.tier, entry.summary)
	}
	fmt.Fprintln(a.stdout, "\nno tier removes the floor: credential files, system directories, sudo,")
	fmt.Fprintln(a.stdout, "piping a download into a shell and unrecoverable deletes are refused in all three.")
	a.printRules(ag)
}

// setPermission moves the session to one tier and says what that now means.
func (a *app) setPermission(ag *engine.Agent, name string) {
	tier, ok := engine.NormalizePermission(name)
	if !ok {
		fmt.Fprintf(a.stdout, "%q is not a tier.\n", name)
		a.showPermissions(ag)
		return
	}
	ag.Permission = tier
	for _, entry := range permissionTiers {
		if entry.tier == tier {
			fmt.Fprintf(a.stdout, "permission: %s — %s\n", tier, entry.summary)
		}
	}
	if tier == engine.PermissionFullAuto {
		// The moment to say it is not unlimited is the moment someone asks for
		// the most permissive tier.
		fmt.Fprintln(a.stdout, "Kolkrabbi still refuses credential files, system directories, sudo, downloads piped into a shell and unrecoverable deletes.")
		// Default-off weakens plan 13's "--yolo inside a sandbox" pairing. The
		// mitigation is one suggestion, once per session, and never a switch
		// thrown on the user's behalf.
		if ag.Sandbox == nil && !a.sandboxNudged {
			a.sandboxNudged = true
			fmt.Fprintln(a.stdout, "full-auto runs unconfined; consider /sandbox on to confine writes to the project (network stays allowed).")
		}
	}
	fmt.Fprintln(a.stdout, "this process only; start another with `kolk --permission "+string(tier)+"`")
}

// isCommandWord reports whether text looks like a slash command's name: a plain
// word that begins with a letter, no path separators and no dots.
func isCommandWord(text string) bool {
	const letters = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ"
	return text != "" && strings.Trim(text[:1], letters) == "" && strings.Trim(text, letters+"0123456789-") == ""
}

// looksLikeSlashCommand reports whether a line should be dispatched as a
// command rather than sent as a request.
//
// The rule used to be "it begins with a slash", which threw away every
// request that began with an absolute path: the owner pasted a screenshot's
// path on 2026-09-09 and the whole message became "unknown command". A
// command's first word is a plain word, and no command spans lines, so a
// path and a multi-line paste are requests — which is what they were.
func looksLikeSlashCommand(input string) bool {
	if strings.ContainsAny(input, "\n\r") {
		return false
	}
	trimmed := strings.TrimSpace(input)
	if !strings.HasPrefix(trimmed, "/") {
		return false
	}
	fields := strings.Fields(trimmed)
	if len(fields) == 0 {
		return false
	}
	return isCommandWord(strings.TrimPrefix(fields[0], "/"))
}
