package cli

import (
	"context"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/onembyte/kolkrabbi/internal/checkpoint"
	"github.com/onembyte/kolkrabbi/internal/commands"
	"github.com/onembyte/kolkrabbi/internal/engine"
	"github.com/onembyte/kolkrabbi/internal/provider"
	"github.com/onembyte/kolkrabbi/internal/session"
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
}

func words(list ...string) []tui.Choice { return []tui.Choice{{Words: list}} }

var slashCommandTable = []slashCommand{
	{"key", "[<provider>] | - | --why [<provider>] | --backend <keychain|file> [<provider>]", "add an API key (read hidden, never from the line); --why shows where it comes from; --backend moves it", []tui.Choice{{Words: []string{"-", "--why", "--backend"}}, {After: []string{"--backend"}, Words: []string{"keychain", "file"}}}},
	{"mode", "[chat|code|agent]", "pick or switch mode (agent = orchestrated; bare opens a picker)", words("chat", "code", "agent")},
	{"effort", "[low|medium|high|max|ultra]", "pick effort (bare opens a picker in a terminal) or set reasoning and tool-round allowance", words("low", "medium", "high", "max", "ultra")},
	{"model", "[id | alias] [effort]", "pick or switch this session's model (bare opens a picker in a terminal)", nil},
	{"models", "[--refresh] [filter]", "list model catalogs; --refresh asks the gateway and signed-in vendors again", words("--refresh")},
	{"plans", "[filter] | login <provider> <plan>", "list plans or start provider-owned login", words("login")},
	{"plogin", "[filter]", "search plans and start provider-owned login", nil},
	{"pmodels", "[filter]", "list models and effort levels exposed by plan connectors", nil},
	{"pmodels-refresh", "[filter]", "refresh signed-in provider catalogs and list plan models", nil},
	{"agents", "", "what the agents of this run, or the last one, did — model, effort, task and every step", nil},
	{"localia", "[setup | serve | stop | models [filter] | plan <model> | pull [--yes] <model> | add <name> <host:port> | rm <name> | list | use <name> [model] | direct [--yes] <command…>]", "local models: this machine's native setup, hardware and pulls, and endpoints on the LAN or at one address", []tui.Choice{{Words: []string{"setup", "serve", "stop", "models", "plan", "pull", "add", "rm", "list", "use", "direct"}}, {After: []string{"pull"}, Words: []string{"--yes"}}, {After: []string{"direct"}, Words: []string{"--yes"}}}},
	{"compact", "[undo]", "shrink the conversation now, or put back the last one", words("undo")},
	{"remember", "[--project] <note>", "add one line of standing guidance", words("--project")},
	{"config", "[get <k> | set <k> <v> | unset <k> | show]", "read and write saved settings", words("get", "set", "unset", "show")},
	{"update", "", "install the latest verified release", nil},
	{"stats", "[--json]", "100% local usage and rating dashboard", words("--json")},
	{"dash", "[--addr 127.0.0.1:0]", "open the local usage dashboard in a browser", words("--addr")},
	{"version", "[--json]", "print the running build", words("--json")},
	{"rate", "<1-5>", "rate the last turn for local stats", words("1", "2", "3", "4", "5")},
	{"permissions", "[ask|auto-approve|full-auto]", "choose permissions (bare opens a picker in a terminal)", words("ask", "auto-approve", "full-auto")},
	{"sandbox", "[on|off]", "choose OS sandbox (bare opens a picker in a terminal); off by default", words("on", "off")},
	{"ask", "", "confirm before changing a file or running a command", nil},
	{"auto-approve", "", "edit inside the project without asking; still ask before commands", nil},
	{"full-auto", "", "stop asking; the floor still refuses", nil},
	{"new", "", "start a fresh saved session", nil},
	{"clear", "", "alias for /new", nil},
	{"session", "", "show the current session id and file, and how to export it", nil},
	{"changes", "", "list files modified by this session", nil},
	{"diff", "[path]", "show what this session changed, as a diff", nil},
	{"plan", "[off]", "read-only: explore and propose, without writing or running anything", words("off")},
	{"saga", "inline marker", "mark this normal request for careful, checkpointed progression", nil},
	{"devices", "[revoke <id>]", "list paired devices, or revoke one without stopping the session", words("revoke")},
	{"undo", "[task <n>]", "take back the last turn, or one subagent's file changes alone", words("task")},
	{"rewind", "", "restore the last turn's files only, leaving the conversation", nil},
	{"commit", "", "draft a commit message from the staged diff, and stop", nil},
	{"pr", "", "draft a pull request title and body, and hand over `gh pr create`", nil},
	{"doctor", "", "check keys, directories, terminal and network", nil},
	{"theme", "[kolkrabbi|nord|quiet]", "pick a theme (bare opens a picker in a terminal); /config set theme keeps it", nil},
	{"mcp", "add <name> <command> [args…] | rm <name> | list | tools", "tool servers: their tools appear as <name>__<tool> and answer to `allow mcp(<name>__*)`", words("add", "rm", "list", "tools")},
	{"resume", "[discard]", "continue saved work; discard abandons the request and keeps files/history", words("discard")},
	{"continue", "[n]", "switch to the nth equivalent model the pause recommended and re-send the turn", nil},
	{"help", "", "show all slash commands", nil},
	{"exit", "", "quit Kolkrabbi", nil},
	{"quit", "", "alias for /exit", nil},
}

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

func (a *app) slash(ctx context.Context, ag *engine.Agent, line string) bool {
	fields := strings.Fields(line)
	cmd := fields[0]
	arg := strings.TrimSpace(strings.TrimPrefix(line, cmd))

	switch cmd {
	case "/exit", "/quit":
		return true
	case "/commit":
		a.runCommitDraft(ctx, ag)
	case "/pr":
		a.runPullRequestDraft(ctx, ag)
	case "/doctor":
		if err := a.runDoctor(ctx, nil); err != nil {
			fmt.Fprintln(a.stdout, err)
		}
	case "/mcp":
		if err := a.runMCP(ctx, ag, arg); err != nil {
			fmt.Fprintln(a.stdout, err)
		}
	case "/theme":
		if arg == "" {
			fmt.Fprintf(a.stdout, "theme: %s (%s)\n", tui.ActiveTheme(), strings.Join(tui.Themes(), "|"))
			break
		}
		if err := tui.SetTheme(arg); err != nil {
			fmt.Fprintln(a.stdout, err)
			break
		}
		fmt.Fprintf(a.stdout, "theme: %s for this session; `/config set theme %s` keeps it\n", tui.ActiveTheme(), tui.ActiveTheme())
	case "/resume":
		switch arg {
		case "":
			a.resumeNow(ctx, ag)
		case "discard":
			if ag.DiscardPending() {
				fmt.Fprintln(a.stdout, "◆ pending request abandoned; files, saved worktrees and history are retained")
			} else {
				fmt.Fprintln(a.stdout, "nothing is waiting to be abandoned")
			}
		default:
			fmt.Fprintln(a.stdout, "usage: /resume [discard]")
		}
	case "/continue":
		a.continueNow(ctx, ag, arg)
	case "/help":
		printSlashHelp(a.stdout)
		// Listed after the built-ins and marked, so a reader can tell what came
		// from this machine's files from what kolk ships.
		for _, command := range a.markdownCommands() {
			summary := command.Description
			if summary == "" {
				summary = "from " + command.Source
			}
			fmt.Fprintf(a.stdout, "%-42s %s\n", "/"+command.Name, summary)
		}
		fmt.Fprintln(a.stdout, "\nIn the TUI, bare commands with choices open a searchable picker; type to filter, ↑/↓ navigate, Enter choose, Esc cancel.")
		fmt.Fprintln(a.stdout, "Keys: ↑ last message · Shift+Enter newline · Ctrl+C clear input (twice exits)")
	case "/mode":
		if arg == "" {
			fmt.Fprintf(a.stdout, "mode: %s (chat|code|agent)\n", ag.Mode)
			break
		}
		// A provider CLI owns its own tool loop, so the tool set and the
		// permission mode it should run under are flags on its process — which
		// replays no argv. Mode is part of that contract, exactly like effort:
		// a change means a new process.
		//
		// Agent mode is no longer refused here. It used to be, for every plan
		// connector at once, on the grounds that the vendor schedules its own
		// subagents — but the vendor's scheduler is off (its Task tool is not
		// in the tool set), and kolk's agent mode spawns kolk's own children,
		// which kolk starts and can stop. Whether a given connector is ready
		// is the adapter's question, not this one's: both shipped plan
		// adapters accept agent mode, and any connector-specific startup
		// error surfaces from the restart below.
		if plan, ok := ag.SessionBackend().(*verifyingBackend); ok {
			if err := ag.SetMode(arg); err != nil {
				fmt.Fprintln(a.stdout, err)
				break
			}
			fmt.Fprintf(a.stdout, "mode: %s\n", ag.Mode)
			if plan.mode != ag.Mode {
				model, connector := plan.plan.Model, plan.plan.Connector
				label, err := a.switchModel(ctx, ag, model)
				if err != nil {
					fmt.Fprintf(a.stdout, "could not restart %s in %s mode: %v\n", connector, ag.Mode, err)
					fmt.Fprintf(a.stdout, "  re-run /model %s to retry\n", model)
					break
				}
				fmt.Fprintf(a.stdout, "%s restarted in %s mode (%s)\n", connector, ag.Mode, label)
			}
			a.reportAgentLane(ag)
			break
		}
		if err := ag.SetMode(arg); err != nil {
			fmt.Fprintln(a.stdout, err)
		} else {
			fmt.Fprintf(a.stdout, "mode: %s\n", ag.Mode)
			a.reportAgentLane(ag)
		}
	case "/effort":
		if arg == "" {
			fmt.Fprintf(a.stdout, "effort: %s (low|medium|high|max|ultra)\n", ag.Effort)
			break
		}
		if err := ag.SetEffort(arg); err != nil {
			fmt.Fprintln(a.stdout, err)
			break
		}
		if ag.Sess != nil {
			ag.Sess.SetEffort(ag.Effort)
		}
		m := ag.ModelForEffort(ag.Effort)
		fmt.Fprintf(a.stdout, "effort: %s → %s\n", ag.Effort, m)
		// A provider CLI is started with its effort and replays no argv, so a
		// new level means a new process. The restart is the dial's job, not a
		// second command the user has to remember.
		if plan, ok := ag.SessionBackend().(*verifyingBackend); ok {
			if plan.effort == ag.Effort {
				break
			}
			model, connector := plan.plan.Model, plan.plan.Connector
			label, err := a.switchModel(ctx, ag, model)
			if err != nil {
				fmt.Fprintf(a.stdout, "could not restart %s at %s effort: %v\n", connector, ag.Effort, err)
				fmt.Fprintf(a.stdout, "  re-run /model %s to retry\n", model)
				break
			}
			fmt.Fprintf(a.stdout, "%s restarted at %s effort (%s)\n", connector, ag.Effort, label)
		}
	case "/rate":
		n, err := strconv.Atoi(arg)
		if err != nil {
			fmt.Fprintln(a.stdout, "usage: /rate <1-5>")
			break
		}
		if err := ag.RateLast(n); err != nil {
			fmt.Fprintln(a.stdout, err)
		} else {
			// The one moment this machine's opinion of a model changes, so the
			// one moment the fold held for this process is wrong (O5).
			a.forgetRatings()
			fmt.Fprintf(a.stdout, "rated %d★ — see `/stats`\n", n)
		}
	case "/new", "/clear":
		sess := session.New(a.dirs.Sessions(), ag.SessionModel())
		// The backend stays, so the connector answering for its model stays:
		// a new session on a plan is still on that plan.
		if ag.Sess != nil {
			sess.SetConnector(ag.Sess.ConnectorName())
		}
		// A nil interface when the store will not open, never a nil *Store
		// inside one: "checkpointing is not enabled" tests the interface.
		var ckpt engine.Checkpointer
		if store, err := checkpoint.Open(sess.CkptDir()); err == nil {
			// A new session in the same project gets its own store. The notice
			// is not reprinted: whatever the answer is here, the session this
			// one replaced already said it.
			store.UseShadow(ctx, projectRoot())
			ckpt = store
		}
		// In place, through the engine: goroutines still hold this agent (the
		// pause monitor, background discovery, the status line), and a
		// whole-struct overwrite raced every one of them.
		ag.ReplaceSession(sess, ckpt)
		// Rules someone scoped to the session end with it: those added with
		// /permissions for this session, and those kept at a prompt. Plan mode
		// is a mode, and /new keeps the mode: its refusals stay with the
		// instruction they enforce. What is stored for good is read again.
		a.sessionRules = nil
		a.applyRules(ag)
		// The live marker follows the session this process now runs.
		if a.sessionHold != nil {
			_ = a.sessionHold.Close()
			a.sessionHold = nil
		}
		if held, err := session.Hold(a.dirs.Sessions(), sess.ID); err == nil {
			a.sessionHold = held
		}
		fmt.Fprintf(a.stdout, "new session: %s\n", sess.ID)
		if a.inPlanMode() {
			fmt.Fprintln(a.stdout, "\033[2mplan mode is still on · /plan off to act\033[0m")
		}
	case "/session":
		sessID := ""
		if ag.Sess != nil {
			sessID = ag.Sess.SessionID()
		}
		fmt.Fprintf(a.stdout, "id:    %s\nfile:  %s\n", sessID, a.dirs.Session(sessID))
		// Export is a command outside the session; this is where a person
		// looking for "this session" learns it exists.
		fmt.Fprintf(a.stdout, "export: kolk sessions export %s  (--json for the full record, compactions included)\n", sessID)
	case "/changes":
		if ag.Ckpt == nil {
			fmt.Fprintln(a.stdout, "checkpointing is not enabled.")
			break
		}
		ck, ok := ag.Ckpt.(*checkpoint.Store)
		if !ok {
			fmt.Fprintln(a.stdout, "checkpoint store not available.")
			break
		}
		ch := ck.Changes()
		if len(ch) == 0 {
			fmt.Fprintln(a.stdout, "no file changes recorded this session.")
			break
		}
		for _, e := range ch {
			verb := "edited"
			if !e.Existed {
				verb = "created"
			}
			fmt.Fprintf(a.stdout, "turn %-3d %-8s %s (%s)\n", e.Turn, verb, e.Path, e.Tool)
		}
	case "/plan":
		a.planMode(ag, arg)
	case "/diff":
		if ag.Ckpt == nil {
			fmt.Fprintln(a.stdout, "checkpointing is not enabled, so there is nothing to compare against.")
			break
		}
		store, ok := ag.Ckpt.(*checkpoint.Store)
		if !ok {
			fmt.Fprintln(a.stdout, "checkpoint store not available.")
			break
		}
		a.printSessionDiff(store, strings.TrimSpace(arg))
	case "/devices":
		// The same listing as `kolk devices`, from inside a session: noticing a
		// device you do not recognise should not mean stopping to deal with it.
		if err := a.runDevices(ctx, strings.Fields(arg)); err != nil {
			fmt.Fprintf(a.stderr, "devices: %v\n", err)
		}
	case "/undo":
		// `/undo task <n>` takes back one writing subagent and leaves the rest
		// of the turn standing (A33.8). The bare form is unchanged: the whole
		// turn, files and conversation together.
		if rest := strings.TrimSpace(arg); strings.HasPrefix(rest, "task") {
			a.undoTask(ctx, ag, strings.TrimSpace(strings.TrimPrefix(rest, "task")))
			break
		}
		result, err := ag.Undo(ctx)
		if err != nil {
			fmt.Fprintf(a.stderr, "undo failed: %v\n", err)
			if len(result.Files) > 0 {
				fmt.Fprintln(a.stderr, "some files were restored before it stopped; the conversation is unchanged.")
				for _, p := range result.Files {
					fmt.Fprintln(a.stderr, "  "+p)
				}
			}
			break
		}
		if result.Messages == 0 && len(result.Files) == 0 {
			fmt.Fprintln(a.stdout, "nothing to undo.")
			break
		}
		fmt.Fprintf(a.stdout, "undid the last turn: %d messages", result.Messages)
		if len(result.Files) == 0 {
			fmt.Fprintln(a.stdout, ", no file changes.")
			break
		}
		fmt.Fprintf(a.stdout, ", %d file(s) restored:\n", len(result.Files))
		for _, p := range result.Files {
			fmt.Fprintln(a.stdout, "  "+p)
		}
	case "/rewind":
		restored, err := ag.Rewind(ctx)
		if err != nil {
			fmt.Fprintf(a.stderr, "rewind failed: %v\n", err)
			break
		}
		if restored == nil {
			fmt.Fprintln(a.stdout, "nothing to rewind.")
			break
		}
		fmt.Fprintln(a.stdout, "restored:")
		for _, p := range restored {
			fmt.Fprintln(a.stdout, "  "+p)
		}
		fmt.Fprintln(a.stdout, "\033[2mnote: files only — the conversation still describes these edits. /undo takes back both.\033[0m")
	case "/permissions", "/permission":
		if strings.TrimSpace(arg) == "" {
			a.showPermissions(ag)
			break
		}
		if looksLikeRule(arg) {
			a.editRule(ag, arg)
			break
		}
		a.setPermission(ag, strings.TrimSpace(arg))
	case "/sandbox":
		a.setSandbox(ag, arg)
	case "/ask", "/auto-approve", "/full-auto":
		a.setPermission(ag, strings.TrimPrefix(cmd, "/"))
	case "/models":
		if err := a.runModels(ctx, strings.Fields(arg)); err != nil {
			fmt.Fprintf(a.stderr, "could not list models: %v\n", err)
		}
	case "/model":
		modelRef, selectedEffort := splitModelSelection(arg)
		if modelRef == "" {
			fmt.Fprintf(a.stdout, "current model: %s\n", ag.SessionModel())
			if err := a.printPlanModelChoices(); err != nil {
				fmt.Fprintf(a.stderr, "could not list subscription models: %v\n", err)
			}
			if err := a.printSessionModelCatalog(ctx, ag, ""); err != nil {
				fmt.Fprintf(a.stderr, "could not list models: %v\n", err)
			}
			fmt.Fprintln(a.stdout, "\nswitch: /model <id|alias>  (shortcuts: /model claude-pro, /model claude-max, /model gpt-plus, /model gpt-plus-terra, /model gpt-plus-luna, /model gpt-pro, /model gpt-pro-sol, /model gpt-pro-terra, /model gpt-pro-luna)")
		} else if planModel, err := a.namedPlanModel(modelRef); err != nil {
			// A plan model the user cannot use yet is a refusal with a reason,
			// never a catalog search that ends in an OpenRouter error.
			fmt.Fprintf(a.stdout, "%v\n", err)
		} else if planModel || strings.Contains(modelRef, "/") || provider.ResolveModelAlias(modelRef) != modelRef {
			previousEffort := ag.Effort
			previousSessionEffort := ""
			if ag.Sess != nil {
				previousSessionEffort = ag.Sess.SessionEffort()
			}
			if selectedEffort != "" {
				if err := ag.SetEffort(selectedEffort); err != nil {
					fmt.Fprintf(a.stdout, "%v\n", err)
					break
				}
				if ag.Sess != nil {
					ag.Sess.SetEffort(ag.Effort)
				}
			}
			label, err := a.switchModel(ctx, ag, modelRef)
			if err != nil {
				if selectedEffort != "" {
					_ = ag.SetEffort(previousEffort)
					if ag.Sess != nil {
						ag.Sess.SetEffort(previousSessionEffort)
					}
				}
				fmt.Fprintf(a.stdout, "%v\n", err)
				break
			}
			if selectedEffort != "" {
				fmt.Fprintf(a.stdout, "model set to %s at %s effort\n", label, selectedEffort)
			} else {
				fmt.Fprintf(a.stdout, "model set to %s\n", label)
			}
		} else {
			if err := a.printSessionModelCatalog(ctx, ag, modelRef); err != nil {
				fmt.Fprintf(a.stderr, "could not list models: %v\n", err)
			}
			fmt.Fprintf(a.stdout, "\nswitch: /model <id|alias>\n")
		}
	case "/plans":
		if err := a.runPlans(ctx, strings.Fields(arg)); err != nil {
			fmt.Fprintf(a.stderr, "plans error: %v\n", err)
		}
		if a.pendingLogin != nil {
			// End the session so the provider CLI gets a terminal nobody else
			// is reading; finishSession signs in and comes back.
			return true
		}
	case "/plogin":
		if err := a.runPlanLogin(ctx, strings.Fields(arg)); err != nil {
			fmt.Fprintf(a.stderr, "plan login error: %v\n", err)
		}
		if a.pendingLogin != nil {
			return true
		}
	case "/remember":
		if err := a.runRemember(strings.Fields(arg)); err != nil {
			fmt.Fprintf(a.stderr, "remember error: %v\n", err)
		}
	case "/compact":
		if strings.TrimSpace(arg) == "undo" {
			if ag.RestoreCompaction() {
				fmt.Fprintln(a.stdout, "restored the conversation replaced by the last compaction")
			} else {
				fmt.Fprintln(a.stdout, "no compaction to undo in this session")
			}
			break
		}
		target := int(float64(ag.ContextWindow) * 0.5)
		result, changed := ag.CompactNow(ctx, target)
		if !changed {
			fmt.Fprintln(a.stdout, "nothing to compact yet; the recent turns are kept as they are")
			break
		}
		fmt.Fprintf(a.stdout, "compacted %d messages (%s), freeing about %d tokens · undo with /compact undo\n",
			result.Replaced, result.Stage, result.FreedTokens)
	case "/agents":
		if a.agentReport == nil {
			fmt.Fprintln(a.stdout, "the agent record lives on the session screen; run this inside a session")
			break
		}
		fmt.Fprintln(a.stdout, a.agentReport())
	case "/localia":
		if err := a.runLocaliaWith(ctx, ag, strings.Fields(arg)); err != nil {
			fmt.Fprintf(a.stderr, "localia error: %v\n", err)
		}
	case "/pmodels":
		if err := a.runPlanModels(ctx, strings.Fields(arg)); err != nil {
			fmt.Fprintf(a.stderr, "pmodels error: %v\n", err)
		}
	case "/pmodels-refresh":
		if err := a.refreshPlanModels(ctx, strings.Fields(arg)); err != nil {
			fmt.Fprintf(a.stderr, "pmodels refresh error: %v\n", err)
		}
	case "/key":
		if err := a.runKey(ctx, ag, strings.Fields(arg)); err != nil {
			fmt.Fprintf(a.stderr, "key error: %v\n", err)
		}
	case "/config":
		if err := a.runConfig(ctx, strings.Fields(arg)); err != nil {
			fmt.Fprintf(a.stderr, "config error: %v\n", err)
		}
	case "/dash":
		addr, err := dashAddrFrom(strings.Fields(arg))
		if err == nil {
			err = a.startDashInSession(addr)
		}
		if err != nil {
			fmt.Fprintf(a.stderr, "dash error: %v\n", err)
		}
	case "/stats":
		if err := a.runStats(ctx, strings.Fields(arg)); err != nil {
			fmt.Fprintf(a.stderr, "stats error: %v\n", err)
		}
	case "/version":
		if err := a.runVersion(ctx, strings.Fields(arg)); err != nil {
			fmt.Fprintf(a.stderr, "version error: %v\n", err)
		}
	case "/update":
		if arg != "" {
			fmt.Fprintln(a.stdout, "usage: /update")
			break
		}
		if err := a.applyUpdate(ctx, true); err != nil {
			fmt.Fprintf(a.stderr, "update failed: %v\n", err)
		}
		if a.restartInto != "" {
			// End the session so the screen comes down and the terminal is
			// restored; tuiRepl performs the handover from there.
			return true
		}
	case "/saga":
		fmt.Fprintln(a.stdout, "use /saga inside your request, for example: build an ecommerce web app /saga")
	default:
		// A markdown command is not a built-in and cannot shadow one: this is
		// reached only after every built-in has been tried. It expands to a
		// prompt and runs as a user turn, so what the model then does is judged
		// exactly as if the person had typed it.
		if command, found := a.markdownCommand(strings.TrimPrefix(cmd, "/")); found {
			if err := ag.RunTurn(ctx, command.Prompt(arg)); err != nil {
				fmt.Fprintf(a.stderr, "error: %v\n", err)
				writeAdvice(a.stderr, err)
			}
			break
		}
		fmt.Fprintln(a.stdout, "unknown command, /help for a list")
	}
	return false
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

// commandWord is what a slash command's name looks like: a plain word, no
// path separators and no dots.
var commandWord = regexp.MustCompile(`^[a-zA-Z][a-zA-Z0-9-]*$`)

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
	return commandWord.MatchString(strings.TrimPrefix(fields[0], "/"))
}
