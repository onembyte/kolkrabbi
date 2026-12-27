package cli

import (
	"context"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"

	"github.com/onembyte/kolkrabbi/internal/config"
	"github.com/onembyte/kolkrabbi/internal/engine"
	"github.com/onembyte/kolkrabbi/internal/engine/subagent"
	"github.com/onembyte/kolkrabbi/internal/local"
	"github.com/onembyte/kolkrabbi/internal/paths"
	"github.com/onembyte/kolkrabbi/internal/projectfiles"
	"github.com/onembyte/kolkrabbi/internal/provider"
	"github.com/onembyte/kolkrabbi/internal/shell"
	"github.com/onembyte/kolkrabbi/internal/term"
	"github.com/onembyte/kolkrabbi/internal/tui"
	"github.com/onembyte/kolkrabbi/protocol"
)

// paletteTier maps the terminal's own colour declarations to the TUI's escape
// tiers. Truecolor and 256-color terminals get the full palette; a plain
// 16-color one gets its nearest equivalents rather than garbage or nothing.
func (a *app) paletteTier() string {
	colorTerm := strings.TrimSpace(strings.ToLower(a.env("COLORTERM")))
	if strings.Contains(colorTerm, "truecolor") || strings.Contains(colorTerm, "24bit") {
		return "truecolor"
	}
	termName := strings.TrimSpace(strings.ToLower(a.env("TERM")))
	if strings.Contains(termName, "256color") ||
		strings.Contains(termName, "kitty") ||
		strings.Contains(termName, "alacritty") ||
		strings.Contains(termName, "wezterm") ||
		strings.Contains(termName, "ghostty") {
		return "256"
	}
	return "16"
}

// idempotentRestore wraps the CLI's raw-mode restore so every exit path — the
// happy path, a panic, and the defers — collapses to one actual restore. The
// screen hands back the terminal once; a second restore on an already-restored
// fd is at best redundant and at worst races a shell already reading it.
func idempotentRestore(restore func() error, err error) (func() error, error) {
	if err != nil {
		return nil, err
	}
	var once sync.Once
	return func() error {
		var restoreErr error
		once.Do(func() { restoreErr = restore() })
		return restoreErr
	}, nil
}

func (a *app) canUseTUI() bool {
	return a.terminalInput != nil && a.terminalOutput != nil &&
		a.canAnimate != nil && a.canAnimate() &&
		a.enterRaw != nil && a.terminalSize != nil
}

// tuiRepl binds the pure TUI runtime to one live engine session. The legacy
// line REPL remains untouched for pipes, redirected output, TERM=dumb, and
// tests that do not provide real terminal files.
func (a *app) tuiRepl(ctx context.Context, ag *engine.Agent) error {
	restoreTerminal, err := idempotentRestore(a.enterRaw(a.terminalInput))
	if err != nil {
		return err
	}
	// Raw mode, the hidden cursor, and paste framing are process state the
	// happy path below restores — but a panic unwinds on some other stack
	// entirely, and a signal kills the process wherever it happens to be.
	// Every path out of this function has to give the terminal back, or the
	// user is left in a shell that echoes nothing until they type `reset`.
	defer func() {
		if r := recover(); r != nil {
			_ = restoreTerminal()
			panic(r)
		}
	}()
	defer func() { _ = restoreTerminal() }()

	// One capability probe, made once: the terminal's colour tier cannot
	// change while kolk is attached to it, and a NO_COLOR user who opted out
	// of colour should not find purple SGR on every frame.
	if term.Color() {
		tui.SetPalette(a.paletteTier())
		// The look from the setting; an unset or unknown theme is the default.
		if d, err := a.resolve(); err == nil {
			if cfg, err := config.Load(d.ConfigFile()); err == nil {
				_ = tui.SetTheme(cfg.Theme)
			}
		}
	} else {
		tui.SetPalette("none")
	}

	a.terminalOwned = func() bool { return true }
	defer func() { a.terminalOwned = nil }()

	models := tuiModels(ctx, a, ag)
	originalStdout, originalStderr := a.stdout, a.stderr
	folder := workingFolderLabel()
	// The screen follows the window for as long as this runtime owns it. Until
	// now the layout was probed once and a widened terminal kept an 80-column
	// prompt in its left third.
	var resize <-chan struct{}
	if a.resizeNotifier != nil {
		changes, stop := a.resizeNotifier(a.terminalOutput)
		defer stop()
		resize = changes
	}
	var screen *tui.Runtime
	stopResume := func() {}
	defer func() { stopResume() }()
	// The mouse setting, read once for this session: the frame asks the
	// terminal for button reports only when the user wants them, because
	// reporting takes the terminal's own drag-select away.
	mouseWanted := true
	if d, err := a.resolve(); err == nil {
		if cfg, err := config.Load(d.ConfigFile()); err == nil {
			mouseWanted = cfg.MouseEnabled()
		}
	}
	screen = tui.NewRuntime(tui.RuntimeOptions{
		Graphics: term.InlineImages(),
		Ready: func(readyCtx context.Context) {
			stopResume = a.armAutoResume(readyCtx, ag, func(resumeCtx context.Context, pending string) bool {
				return screen.SubmitWhenIdleContext(resumeCtx, pending)
			})
		},
		Input: a.terminalInput, Output: originalStdout,
		Width: func() int {
			width, _ := a.terminalSize(a.terminalOutput)
			return width
		},
		Height: func() int {
			_, height := a.terminalSize(a.terminalOutput)
			return height
		},
		Resize: resize,
		Status: a.tuiLocalStatus(ctx, ag, "ready", folder),
		WarningForModel: func(model string) string {
			return a.localPlacementWarning(ctx, model)
		},
		Commands: slashSuggestions(),
		Models:   models,
		Plans:    tuiPlans(),
		Settings: tuiSettings(a),
		// Listed once at startup: a walk per keystroke would be the completion
		// making the composer feel slow, which is the opposite of the point.
		Files: projectfiles.List(projectRoot(), mentionCandidates),
		// Shift+Tab walks the same three tiers /permissions lists, in the same
		// order, and lasts exactly as long as this session does.
		CyclePermission: func() string {
			ag.Permission = nextPermission(ag.Permission)
			return string(ag.Permission)
		},
		// Read on the spinner's tick: context and cost move during a turn, and a
		// footer that only updates between turns shows both frozen for exactly
		// as long as the user is watching them change.
		Meter: func() (string, string, []tui.PlanMeter) {
			return contextLabel(ag), sessionCostLabel(ag), planMeters(ag)
		},
		Mouse: mouseWanted,
		Turn: func(turnContext context.Context, prompt string) error {
			trimmedPrompt := strings.TrimSpace(prompt)
			// Inline SAGA must win over slash dispatch when the marker begins
			// the request. The shared boundary preserves the current agent and
			// the Runtime owns the cancellable turn context and final lifecycle.
			goal, markedSaga := inlineSagaPrompt(trimmedPrompt)
			sagaRequest := markedSaga && goal != ""
			if looksLikeSlashCommand(trimmedPrompt) && !sagaRequest {
				prompt = trimmedPrompt
				if picked, shown := tuiCommandPickerCommand(turnContext, screen.AskModel, ag, prompt); shown {
					if picked == "" {
						return nil
					}
					prompt = picked
				}
				// `/model` with no argument is the picker, not a catalog dump: the
				// screen can offer every model with an effort dial alongside, so
				// a plain list is the worse answer. The plain REPL keeps its
				// catalog view; it has no arrow keys to offer.
				if picked, shown := tuiModelPickerCommand(turnContext, screen, a, ag, prompt); shown {
					if picked == "" {
						return nil // dismissed
					}
					prompt = picked
				} else if tuiConfigPickerCommand(turnContext, screen, a, prompt) {
					// The picker either filled the composer's draft with a
					// chosen setting or was dismissed; either way there is
					// nothing here to run.
					return nil
				} else if tuiServePanelCommand(ctx, screen, a, prompt) {
					// The toggle consumed the command; a server started on
					// open runs on the session's context, not this turn's,
					// which dies the moment the prompt returns.
					return nil
				}
				shouldExit := a.slash(turnContext, ag, prompt)
				screen.SetStatus(a.tuiLocalStatus(turnContext, ag, "ready", folder))
				if shouldExit {
					return tui.ErrExit
				}
				return nil
			}
			// One boundary for every ordinary request, marked or not — the
			// marked case used to be a branch of its own above, with this same
			// status-and-error block copied under it.
			err := a.runInteractivePrompt(turnContext, ag, trimmedPrompt)
			screen.SetStatus(a.tuiLocalStatus(turnContext, ag, tuiTurnLifecycle(turnContext, err), folder))
			if err != nil && !errors.Is(err, context.Canceled) {
				_, _ = fmt.Fprintf(screen, "\nerror: %v\n", err)
				writeAdvice(screen, err)
			}
			return err
		},
	})

	msgCount := 0
	if ag.Sess != nil {
		msgCount = len(ag.Sess.GetMessages())
	}
	screen.Controller().AppendTranscript(tuiWelcome(msgCount))

	a.readHidden = func(ctx context.Context, prompt string) (string, bool) { return screen.ReadSecret(ctx, prompt) }
	defer func() { a.readHidden = nil }()
	a.stdout, a.stderr = screen, screen
	if a.localRuntime != nil {
		a.localRuntime.SetOutput(screen)
		defer a.localRuntime.SetOutput(originalStdout)
	}
	// A host-model session brings its own `ollama serve` up now, not at the
	// first turn's convenience, and its output is the side panel's to stream.
	a.startServePanel(ctx, screen, ag)
	// A first run with no key opens the session anyway; the banner says what
	// is missing and the way in, as part of the transcript so it stays put
	// through every repaint.
	if a.pendingCredential != "" {
		a.printPendingCredential(screen)
	}
	// `/agents` reads the screen's own record of the run (V40.4).
	previousReport := a.agentReport
	a.agentReport = screen.AgentReport
	defer func() { a.agentReport = previousReport }()
	ag.Out = screen
	ag.Activity = screen
	ag.Work = screen
	previousWorkLog := ag.WorkLog
	defer func() { ag.WorkLog = previousWorkLog }()
	ag.WorkLog = func(record engine.WorkRecord) {
		screen.LogWork(tui.WorkRecord{
			Agent: record.Agent, Name: record.Name, Arguments: record.Arguments,
			Output: record.Output, Error: record.Error, Path: record.Path, Diff: record.Diff,
			Added: record.Added, Removed: record.Removed, Changed: record.Changed,
			Created: record.Created, Failed: record.Failed, Provider: record.Provider,
			Pending: record.Pending, Warning: record.Warning,
		})
	}
	// Per-task lifecycle goes through Runtime rather than reaching into its
	// controller: subagents publish concurrently, while Runtime owns the lock
	// protecting rendering and snapshots.
	ag.Subagents = func(status subagent.Status) {
		screen.SetAgentStatus(tui.AgentStatus{
			ID: status.ID, Index: status.Index, Total: status.Total,
			Model: status.Model, Effort: status.Effort, Summary: status.Summary,
			State: string(status.State), Phase: string(status.Phase), Step: status.Step,
			Sequence: status.Sequence,
		})
	}
	ag.Decider = tuiDecider{runtime: screen}
	ag.Ask = tuiChooser{runtime: screen}

	// The login runs here, inside the session, on a terminal of its own. The
	// runtime parks the frame and forwards the keyboard; shell puts the child
	// on a pty. Restored on the way out so a later non-session command is not
	// left holding a screen that has gone.
	previousLogin := a.loginInSession
	a.loginInSession = func(ctx context.Context, executable string, args []string) error {
		return screen.RunAttached(ctx, func(in io.Reader, out io.Writer, width, height int) error {
			return shell.RunInSession(ctx, executable, args, in, out, width, height)
		})
	}
	defer func() { a.loginInSession = previousLogin }()
	runErr := screen.Run(ctx)
	stopResume()
	a.stdout, a.stderr = originalStdout, originalStderr
	restoreErr := restoreTerminal()
	// Only now: the renderer has released the screen and the terminal is out of
	// raw mode, so a failed exec leaves a usable shell rather than a dead one.
	if runErr == nil && restoreErr == nil {
		a.performRestart(ag)
	}
	return errors.Join(runErr, restoreErr)
}

// Fixed-choice commands share the model picker's searchable keyboard UI.
// Commands with typed arguments or side effects retain their existing paths.
func tuiCommandPickerCommand(ctx context.Context, ask func(context.Context, []tui.ModelPickEntry) (string, bool), ag *engine.Agent, prompt string) (string, bool) {
	prompt = strings.TrimSpace(prompt)
	var choices []string
	current := ""
	switch prompt {
	case "/mode":
		choices, current = engine.Modes, ag.Mode
	case "/effort":
		choices = engine.CanonicalEfforts
		current, _ = engine.NormalizeEffort(ag.Effort)
	case "/permissions":
		choices, current = []string{"ask", "auto-approve", "full-auto"}, string(ag.Permission)
	case "/sandbox":
		choices, current = []string{"off", "on"}, "off"
		if ag.Sandbox != nil {
			current = "on"
		}
	case "/theme":
		choices, current = tui.Themes(), tui.ActiveTheme()
	default:
		entries := tuiCommandMenu(prompt)
		if len(entries) == 0 {
			return "", false
		}
		answer, ok := ask(ctx, entries)
		if !ok {
			return "", true
		}
		return answer, true
	}
	entries := make([]tui.ModelPickEntry, 0, len(choices))
	for _, choice := range choices {
		name := ""
		if choice == current {
			name = "current"
		}
		entries = append(entries, tui.ModelPickEntry{ID: choice, Name: name, Command: prompt + " " + choice, PickerTitle: strings.TrimPrefix(prompt, "/"), Current: choice == current})
	}
	answer, ok := ask(ctx, entries)
	if !ok {
		return "", true
	}
	return answer, true
}

// Entries needing an argument insert a draft; selecting them never executes an
// incomplete or destructive command. Complete actions still use slash dispatch.
func tuiCommandMenu(prompt string) []tui.ModelPickEntry {
	type option struct{ id, description, command, draft string }
	var options []option
	switch prompt {
	case "/models":
		options = []option{{"list", "show the cached catalog", "/models", ""}, {"refresh", "fetch catalogs again", "/models --refresh", ""}, {"filter", "search by name", "", "/models "}}
	case "/pmodels":
		options = []option{{"list", "show plan models", "/pmodels", ""}, {"refresh", "refresh signed-in providers", "/pmodels-refresh", ""}, {"filter", "search plan models", "", "/pmodels "}}
	case "/plans":
		options = []option{{"list", "show provider plans", "/plans", ""}, {"login", "choose provider and plan", "", "/plans login "}, {"filter", "search plans", "", "/plans "}}
	case "/plogin":
		options = []option{{"login", "enter provider and plan", "", "/plogin "}}
	case "/localia":
		options = []option{{"status", "show local runtime", "/localia", ""}, {"models", "list local models", "/localia models", ""}, {"endpoints", "list endpoints", "/localia list", ""}, {"setup", "start or install the runtime (may download)", "/localia setup", ""}, {"stop", "stop the managed runtime", "/localia stop", ""}, {"plan", "enter a model", "", "/localia plan "}, {"pull", "enter a model to pull", "", "/localia pull "}, {"add", "enter a name and address", "", "/localia add "}, {"remove", "enter an endpoint name", "", "/localia rm "}, {"use", "enter an endpoint name", "", "/localia use "}, {"direct", "enter a runtime command", "", "/localia direct "}}
	case "/mcp":
		options = []option{{"list", "list servers", "/mcp list", ""}, {"tools", "list tools", "/mcp tools", ""}, {"add", "enter a server and command", "", "/mcp add "}, {"remove", "enter a server name", "", "/mcp rm "}}
	case "/devices":
		options = []option{{"list", "list paired devices", "/devices", ""}, {"revoke", "enter a device ID", "", "/devices revoke "}}
	case "/key":
		options = []option{{"add", "enter a key in the hidden prompt", "/key", ""}, {"provider", "choose a provider before hidden entry", "", "/key "}, {"why", "show where the key comes from", "/key --why", ""}, {"backend", "choose credential storage", "", "/key --backend "}}
	case "/stats", "/version":
		options = []option{{"show", "show the current information", prompt, ""}, {"json", "show JSON", prompt + " --json", ""}}
	case "/dash":
		options = []option{{"open", "open the local dashboard", "/dash", ""}, {"address", "enter a loopback address", "", "/dash --addr "}}
	case "/rate":
		for _, score := range []string{"1", "2", "3", "4", "5"} {
			options = append(options, option{score, "rate the last turn", "/rate " + score, ""})
		}
	case "/compact":
		options = []option{{"compact", "shrink the conversation", "/compact", ""}, {"undo", "restore the last compaction", "/compact undo", ""}}
	case "/plan":
		options = []option{{"on", "enter read-only plan mode", "/plan", ""}, {"off", "leave plan mode", "/plan off", ""}}
	case "/undo":
		options = []option{{"last", "undo the last turn", "/undo", ""}, {"all", "put everything back to where the turn began, your own changes too", "/undo all", ""}, {"task", "enter a task number", "", "/undo task "}}
	case "/resume":
		options = []option{{"resume", "resume saved work", "/resume", ""}, {"discard", "abandon the pending request", "/resume discard", ""}}
	case "/continue":
		options = []option{{"recommended", "continue with the recommended model", "/continue", ""}, {"number", "enter a recommendation number", "", "/continue "}}
	case "/remember":
		options = []option{{"personal", "enter a standing note", "", "/remember "}, {"project", "enter a project note", "", "/remember --project "}}
	case "/diff":
		options = []option{{"all", "show all session changes", "/diff", ""}, {"path", "enter a path", "", "/diff "}}
	default:
		return nil
	}
	entries := make([]tui.ModelPickEntry, 0, len(options))
	for _, opt := range options {
		entries = append(entries, tui.ModelPickEntry{ID: opt.id, Name: opt.description, Command: opt.command, Draft: opt.draft, PickerTitle: strings.TrimPrefix(prompt, "/")})
	}
	return entries
}

// tuiModels feeds the picker from the snapshot startup already loaded. It used
// to re-read the catalog here, which on a stale cache meant a second network
// wait before the first prompt could be drawn.
func tuiModels(ctx context.Context, a *app, ag *engine.Agent) []tui.ModelSpec {
	// Every model the user can actually reach, in one list, each labelled by
	// what choosing it costs. Ordered so the ones that bill nothing extra come
	// first: a subscription already paid for, then free, then the user's own
	// hardware, and only then metered API rows.
	out := make([]tui.ModelSpec, 0, len(a.catalog)+16)

	// Subscriptions, but only where the provider's CLI is actually installed:
	// offering Claude Max on a machine with no claude binary is an instruction
	// that cannot be followed.
	//
	// Installed is not the same as signed in, and the row has to say which,
	// because selecting one that is merely installed is refused with "needs the
	// claude connector". A label that promises what selecting it cannot deliver
	// is worse than no label.
	var manifest provider.ConnectorManifest
	if d, err := a.locate(); err == nil {
		manifest, _ = provider.LoadConnectors(d.ConnectorsFile())
	}
	pulled := map[string]bool{}
	if a.pulledNames != nil {
		pulled = a.pulledNames()
	}
	vendorModels := a.vendorCatalogs()
	for _, group := range tuiSubscriptionModelGroups(a) {
		plan, signedIn := preferredTUISubscriptionPlan(a, group, manifest)
		display := ""
		if catalog, found := vendorModels.Vendors[plan.Connector]; found {
			if row, found := catalog.Find(plan.Model); found && row.Display != "" {
				display = row.Display + " · "
			}
		}
		if signedIn {
			name := display + "via your " + plan.Connector + " login"
			// A previewed row is a name the gateway published, not one this
			// login has been shown to accept. Saying so in the picker is the
			// difference between offering a model and promising one.
			if note := statusNote(plan.Status); note != "" {
				name += " (" + note + ")"
			}
			out = append(out, tui.ModelSpec{
				ID: plan.Model, Name: name,
				Efforts: append([]string(nil), plan.Efforts...),
				Cost:    tui.CostSubscription, Rank: tui.ModelRank(tui.CostSubscription),
			})
			continue
		}
		out = append(out, tui.ModelSpec{
			ID: plan.Model, Name: display + "sign in first:  " + subscriptionLoginCommand(plan),
			Efforts: append([]string(nil), plan.Efforts...),
			Cost:    tui.CostSubscriptionLogin, Rank: tui.ModelRank(tui.CostSubscriptionLogin),
		})
	}

	// Local models (E9, a34.6). A running Ollama is the truth: what it serves,
	// under the ids the router understands. An installed, idle one is read
	// from its manifest tree — the only record of what a pull left behind —
	// so the picker draws the same way without starting a server; picking one
	// starts it (E3b). Catalogued models not pulled carry the exact command
	// that would change that, under the same ids, so picking one gets the
	// host's own "no such model" and its pull advice rather than a gateway 404.
	out = append(out, a.hostModelRows(ctx, manifest, pulled)...)

	models := a.catalog
	if len(models) == 0 && ag.Client != nil {
		models = provider.FallbackCatalogSeed()
	}
	for _, model := range models {
		cost := tui.CostMetered
		if provider.ModelIsFree(model) {
			cost = tui.CostFree
		}
		out = append(out, tui.ModelSpec{
			ID: model.ID, Name: model.Name, Cost: cost, Rank: tui.ModelRank(cost),
		})
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Rank < out[j].Rank })
	return out
}

// tuiSubscriptionModelGroups collapses subscription tiers that expose the
// same provider model through the same CLI. Plans still matter to login and
// dispatch, but they are limits/account metadata rather than distinct models.
func tuiSubscriptionModelGroups(a *app) [][]provider.PlanModel {
	var manifest provider.ConnectorManifest
	if dirs, err := a.locate(); err == nil {
		manifest, _ = provider.LoadConnectors(dirs.ConnectorsFile())
	}
	catalog := a.subscriptionModelChoices(manifest)
	groups := make([][]provider.PlanModel, 0, len(catalog))
	indices := make(map[string]int)
	for _, plan := range catalog {
		if plan.Access != "provider CLI" || !a.connectorInstalled(plan.Connector) {
			continue
		}
		key := strings.ToLower(plan.Provider + "\x00" + plan.Connector + "\x00" + plan.Model)
		if index, ok := indices[key]; ok {
			groups[index] = append(groups[index], plan)
			continue
		}
		indices[key] = len(groups)
		groups = append(groups, []provider.PlanModel{plan})
	}
	return groups
}

// preferredTUISubscriptionPlan chooses the route metadata carried by one
// canonical row: connector status, effort ladder, and a signed-out login
// instruction. The last usable candidate selects the exact/higher tier when a
// higher-tier login can also use a lower-tier catalog row. With no usable
// connector, the first row supplies a stable, least-tier login instruction.
func preferredTUISubscriptionPlan(a *app, plans []provider.PlanModel, manifest provider.ConnectorManifest) (provider.PlanModel, bool) {
	selected := plans[0]
	usable := false
	for _, plan := range plans {
		if _, err := a.resolvePlanModel(plan.Plan+"/"+plan.Model, manifest); err != nil {
			continue
		}
		selected = plan
		usable = true
	}
	return selected, usable
}

// tuiConfigPickerCommand opens the /config overlay for a bare `/config`,
// the searchable list rather than the plain-text dump `kolk config` prints.
// Unlike the model picker's answer, resolving a row is never itself a
// command to run — a setting still needs its value typed — so the overlay
// fills the composer's draft internally (Controller.resolveConfigPicker) and
// there is nothing here for the caller to submit. `/config get|set|unset`
// with arguments never reaches this function: shown is false and the CLI's
// existing command runs exactly as it does today.
func tuiConfigPickerCommand(ctx context.Context, screen *tui.Runtime, a *app, prompt string) bool {
	if strings.TrimSpace(prompt) != "/config" {
		return false
	}
	screen.AskConfig(ctx, tuiSettings(a))
	return true
}

// tuiModelPickerCommand turns a bare `/model` into the picker's command. It
// returns the picked command (and shown=true) only on this screen and only
// when the argument was bare; a command with arguments, a screen that cannot
// show the picker, or a dismissal falls through with shown=false or picked="".
func tuiModelPickerCommand(ctx context.Context, screen *tui.Runtime, a *app, ag *engine.Agent, prompt string) (string, bool) {
	if strings.TrimSpace(prompt) != "/model" {
		return "", false
	}
	entries := tuiModelPickEntries(ctx, a, ag)
	picked, ok := screen.AskModel(ctx, entries)
	if !ok {
		return "", false
	}
	return picked, true
}

// tuiModelPickEntries is the /model suggestion list, one row per model with
// the effort dial of its plan where the plan offers one. The dial starts at
// the level the session already runs at — mapped down onto whatever the plan
// actually offers.
func tuiModelPickEntries(ctx context.Context, a *app, ag *engine.Agent) []tui.ModelPickEntry {
	specs := tuiModels(ctx, a, ag)
	current, _ := engine.NormalizeEffort(ag.Effort)
	out := make([]tui.ModelPickEntry, 0, len(specs))
	for _, spec := range specs {
		entry := tui.ModelPickEntry{ID: spec.ID, Name: spec.Name, Efforts: append([]string(nil), spec.Efforts...)}
		if resolved, _ := provider.EffortForPlan(current, spec.Efforts); resolved != "" {
			for index, effort := range spec.Efforts {
				if strings.EqualFold(effort, resolved) {
					entry.Effort = index
					break
				}
			}
		}
		out = append(out, entry)
	}
	return out
}

func tuiPlans() []tui.PlanSpec {
	plans := provider.Plans("")
	out := make([]tui.PlanSpec, 0, len(plans))
	for _, plan := range plans {
		out = append(out, tui.PlanSpec{Provider: plan.Provider, Name: plan.Name, Auth: plan.Auth})
	}
	return out
}

func tuiWelcome(messageCount int) string {
	var welcome strings.Builder
	welcome.WriteString("Type a request or /help. Up arrow recalls history; Esc stops a running turn; idle, Ctrl+C clears input, twice exits.\n")
	if messageCount > 1 {
		_, _ = fmt.Fprintf(&welcome, "Resumed with %d messages.\n", messageCount-1)
		return welcome.String()
	}
	// Only on a new session. The status line already shows which mode, effort
	// and model this session is on; what it cannot show is that they are
	// changeable mid-conversation, which is the thing a first-time user has no
	// way to discover and the thing that makes the three dials worth having.
	// A resumed session has met them already, and repeating it every time is
	// how an orientation becomes noise.
	welcome.WriteString("Switch anytime with /mode, /effort or /model. Bare commands with choices open searchable pickers.\n")
	return welcome.String()
}

func tuiStatus(ag *engine.Agent, lifecycle, folder string) tui.Status {
	// The status line carries the tier verbatim: a session that will not stop
	// to ask should say so where the user is already looking.
	approval := string(ag.Permission)
	if approval == "" {
		approval = string(engine.DefaultPermission)
	}
	model := ag.ModelForEffort(ag.Effort)
	sessID, sessTitle := "", ""
	if ag.Sess != nil {
		sessID = ag.Sess.SessionID()
		sessTitle = ag.Sess.SessionTitle()
	}
	return tui.Status{
		Model: model, Mode: ag.Mode, Effort: ag.Effort,
		Session: sessID, SessionName: sessTitle, Folder: folder,
		Approval: approval, Sandbox: sandboxStatus(ag), Cooling: ag.CoolingNotice(), Paused: pausedNotice(ag), Lifecycle: lifecycle,
		Context: contextLabel(ag), Cost: sessionCostLabel(ag), Limits: planMeters(ag),
	}
}

func (a *app) tuiLocalStatus(ctx context.Context, ag *engine.Agent, lifecycle, folder string) tui.Status {
	status := tuiStatus(ag, lifecycle, folder)
	status.LocalWarningAcknowledged = a.localCPUChosen()
	status.LocalWarning = a.localPlacementWarning(ctx, status.Model)
	return status
}

// A placement estimate is read when the TUI starts and after each turn. It
// never pulls a model or changes the GPU setting; /config is the durable choice.
func (a *app) localPlacementWarning(ctx context.Context, model string) string {
	name, localModel := strings.CutPrefix(model, local.HostPrefix)
	if !localModel || local.IsCloudModelName(name) {
		return ""
	}
	dirs, err := a.locate()
	if err != nil {
		return ""
	}
	cfg, err := config.Load(dirs.ConfigFile())
	if err != nil {
		return ""
	}
	mode := strings.ToLower(strings.TrimSpace(cfg.Local.GPUMode))
	if mode == "cpu" {
		return ""
	}
	// The turn may have ended by cancellation. Placement is session state;
	// using that canceled context would make a real GPU probe look absent.
	ctx = context.WithoutCancel(ctx)
	hardware := usableOn(a.hardware(ctx, existingAncestor(local.HostModelDir(a.environment()))), a.glanceLocalHost(ctx))
	// Disk room and RAM admission decide whether a pull can proceed; this
	// footer asks only where the automatic choice would place the model.
	hardware.DiskFree = local.Capacity{Bytes: math.MaxUint64, Known: true}
	hardware.SystemRAM = local.Capacity{Bytes: math.MaxUint64, Known: true}
	if entry, err := local.LookupModel(name); err == nil {
		fit := localRuntimeConfig(cfg)
		fit.GPUMode = "auto"
		plan, err := local.PlanFit(hardware, fit, entry.Requirement())
		if err == nil && plan.Placement == local.PlacementGPU {
			return ""
		}
	} else if len(hardware.Accelerators) > 0 {
		// Custom model size is unknown: a usable card does not prove the
		// weights fit. Warn without claiming that Ollama actually chose CPU.
		return "warning: CPU possible in automatic local placement; model size unknown; choose /config set local.gpu_mode cpu to accept this"
	}
	return "warning: CPU fallback under automatic local placement; choose /config set local.gpu_mode cpu to accept this"
}

// tuiTurnLifecycle mirrors Runtime's terminal classification at the CLI
// boundary. The bridge may refresh model/session metadata after a turn, but it
// must not briefly relabel an already cancelled or failed SAGA wake as working.
func tuiTurnLifecycle(ctx context.Context, err error) string {
	if errors.Is(err, context.Canceled) || errors.Is(ctx.Err(), context.Canceled) {
		return "interrupted"
	}
	if err != nil {
		return "failed"
	}
	return "ready"
}

// contextLabel is how full the window is, or nothing before the first turn.
// "context 0%" would be a measurement nobody made.
func contextLabel(ag *engine.Agent) string {
	usage := ag.Context()
	if !usage.Measured {
		return ""
	}
	return fmt.Sprintf("%d%%", int(usage.Fraction()*100))
}

// sessionCostLabel is what this session has cost, once it has cost anything.
func sessionCostLabel(ag *engine.Agent) string {
	return costLabel(ag.SessionCostUSD(), ag.SessionBilling())
}

// costLabel is the status line's cost: the figure where one is known, and
// where none is, the billing mode in a word — a metered session is never
// blank as if it were free, a subscription session says so, and a local or
// unknown one says nothing. A priced session that also ran metered turns
// says both, since the figure alone would understate it.
func costLabel(total float64, billing string) string {
	switch {
	case billing == provider.BillingSubscription:
		// Not billed by the dollar, whatever the vendor's stream priced the
		// turn at; the plan's windows are the measure (V38.2).
		return "subscription"
	case total > 0 && billing == "mixed":
		return fmt.Sprintf("$%.2f · +metered", total)
	case total > 0:
		return fmt.Sprintf("$%.2f", total)
	case billing == provider.BillingAPIMetered:
		return "metered"
	}
	return ""
}

// planMeters is where the plan stands, labelled for the status meters.
func planMeters(ag *engine.Agent) []tui.PlanMeter {
	limits := ag.PlanLimits()
	if len(limits) == 0 {
		return nil
	}
	meters := make([]tui.PlanMeter, 0, len(limits))
	for _, limit := range limits {
		meters = append(meters, tui.PlanMeter{Label: planWindowLabel(limit.Window), Used: limit.Used})
	}
	return meters
}

// planWindowLabel is the vendor's window name as a short label: the two
// rolling windows by their length, a model's own window by the model.
func planWindowLabel(window string) string {
	switch window {
	case "five_hour":
		return "5h"
	case "seven_day":
		return "7d"
	}
	for _, prefix := range []string{"seven_day_", "five_hour_"} {
		if strings.HasPrefix(window, prefix) && len(window) > len(prefix) {
			return strings.TrimPrefix(window, prefix)
		}
	}
	return strings.ReplaceAll(window, "_", " ")
}

func workingFolderLabel() string {
	cwd, err := os.Getwd()
	if err != nil {
		return "unknown"
	}
	home, _ := paths.UserHomeDir()
	return compactWorkingFolder(cwd, home)
}

func compactWorkingFolder(cwd, home string) string {
	cwd = filepath.Clean(cwd)
	if home == "" {
		return cwd
	}
	relative, err := filepath.Rel(filepath.Clean(home), cwd)
	if err != nil || relative == ".." || strings.HasPrefix(relative, ".."+string(filepath.Separator)) {
		return cwd
	}
	if relative == "." {
		return "~"
	}
	return filepath.Join("~", relative)
}

// mentionCandidates bounds the completion list. Past a few hundred entries a
// filtered menu is not helping anyone find a file.
const mentionCandidates = 400

// tuiChooser adapts the engine's question to the screen's picker. The engine
// does not know what a terminal is and the screen does not know what a model
// is, so the translation lives here, next to the other port adapters.
type tuiChooser struct{ runtime *tui.Runtime }

func (c tuiChooser) Choose(ctx context.Context, choice engine.Choice) (string, bool) {
	return c.runtime.Ask(ctx, tui.Question{Prompt: choice.Question, Options: choice.Options})
}

type tuiDecider struct{ runtime *tui.Runtime }

func (d tuiDecider) Confirm(ctx context.Context, confirmation engine.Confirmation) bool {
	decision := d.Decide(ctx, confirmation)
	return decision == protocol.PermissionDecisionAllow || decision == protocol.PermissionDecisionAllowSession
}

// Decide carries the TUI's three answers through to the engine. Without it the
// overlay's "always" would arrive as a plain yes and the rule the user read
// before agreeing to it would be dropped on the way.
func (d tuiDecider) Decide(ctx context.Context, confirmation engine.Confirmation) protocol.PermissionDecision {
	switch d.runtime.Decide(ctx, tui.Approval{
		Action: confirmation.Action,
		Detail: confirmation.Detail,
		Rule:   confirmation.Rule,
	}) {
	case tui.DecisionAllow:
		return protocol.PermissionDecisionAllow
	case tui.DecisionAllowAlways:
		return protocol.PermissionDecisionAllowSession
	default:
		return protocol.PermissionDecisionDeny
	}
}

// permissionCycle is the order Shift+Tab walks: least to most autonomous, then
// back to asking. Wrapping to `ask` rather than stopping at `full-auto` means
// the key can always undo itself without the user reaching for a command.
var permissionCycle = [...]engine.Permission{
	engine.PermissionAsk,
	engine.PermissionAutoApprove,
	engine.PermissionFullAuto,
}

func nextPermission(current engine.Permission) engine.Permission {
	for index, tier := range permissionCycle {
		if tier == current {
			return permissionCycle[(index+1)%len(permissionCycle)]
		}
	}
	// An unset or unrecognised tier is treated as the default, so the first
	// press moves somewhere predictable instead of somewhere arbitrary.
	return permissionCycle[1]
}

// tuiSettings feeds the /config picker. Values are the ones in effect, so the
// list answers "what is kolk doing" without leaving the session.
func tuiSettings(a *app) []tui.SettingSpec {
	d, err := a.locate()
	if err != nil {
		return nil
	}
	cfg, err := config.Load(d.ConfigFile())
	if err != nil {
		return nil
	}
	rows := cfg.Settings(defaultModel, provider.DefaultBaseURL)
	out := make([]tui.SettingSpec, 0, len(rows))
	for _, row := range rows {
		out = append(out, tui.SettingSpec{
			Key: row.Key, Value: row.Value, Summary: row.Summary, Default: row.Default,
		})
	}
	return out
}

// hostModelRows lists the host's models for the picker, by the best record
// there is. A running Ollama answers for itself, and its rows carry what the
// machine will run them on and whether they can take tools. An installed, idle
// one is read from its manifest tree, without starting anything; picking one
// starts it. Catalogued models not pulled carry the exact command that would
// pull them. Cloud models bill against the Ollama plan, so their row is the
// plan's — subscription when the connector is verified, sign-in-first when not.
// Without a runtime, cached models offer native setup on selection; unpulled
// models keep their explicit pull command. Listing starts nothing.
func (a *app) hostModelRows(ctx context.Context, manifest provider.ConnectorManifest, pulled map[string]bool) []tui.ModelSpec {
	if a.discoverHost == nil || a.listHostModels == nil {
		return nil
	}
	host := a.localHost(ctx)
	var models []local.HostModel
	unknownPlacement := make(map[string]bool)
	fromManifest := host.State != local.HostRunning
	cache := ""
	if d, err := a.locate(); err == nil {
		cache = d.HostCatalogFile()
	}
	if host.State == local.HostRunning {
		listed, err := a.listHostModels(ctx, host.Addr, cache)
		models = listed
		// A server that answered the probe but not /api/tags still has a
		// manifest tree; falling back to it keeps every pulled model a row.
		fromManifest = err != nil
		models = mergeHostModels(models, a.cloudHostModels(ctx, host, cache))
	}
	if fromManifest {
		// No server to ask, so the manifest tree says what is pulled; what
		// each model can do is unknown until one runs.
		var names []string
		for name, present := range pulled {
			if present {
				names = append(names, name)
			}
		}
		sort.Strings(names)
		for _, name := range names {
			m := local.HostModel{Name: name}
			if entry, err := local.LookupModel(name); err == nil {
				m.Parameters, m.Quantization = entry.Parameters, entry.Quantization
			} else {
				unknownPlacement[name] = true
			}
			models = append(models, m)
		}
	}
	models = mergeHostModels(models)
	listed := map[string]bool{}
	for _, m := range models {
		listed[m.Name] = true
	}
	for _, entry := range local.Catalog("") {
		if listed[entry.Name] || local.PulledName(pulled, entry.Name) {
			continue
		}
		models = append(models, local.HostModel{Name: entry.Name, Parameters: entry.Parameters, Quantization: entry.Quantization, NotPulled: true})
	}

	cloudEnabled, cloudVerified, plan := false, false, "Ollama Pro"
	for _, connector := range manifest.Connectors {
		if connector.Provider == "ollama" && connector.Name == local.SidecarName && connector.Enabled {
			cloudEnabled = true
			if connector.Verified || !cloudVerified {
				if connector.Plan != "" {
					plan = connector.Plan
				}
			}
			cloudVerified = cloudVerified || connector.Verified
		}
	}
	// The same bounded probe `kolk localia` uses; 112 µs on the owner's
	// machine, and a process exec where nvidia-smi exists.
	cpuOnly := len(a.usableHardware(ctx, existingAncestor(local.HostModelDir(a.environment()))).Accelerators) == 0

	rows := make([]tui.ModelSpec, 0, len(models))
	for _, m := range models {
		id := local.HostPrefix + m.Name
		if m.Cloud {
			label := sizeLabel(m)
			if m.NotPulled {
				label += "not pulled: /localia pull " + m.Name + " · "
			}
			if cloudVerified {
				rows = append(rows, tui.ModelSpec{
					ID: id, Cost: tui.CostSubscription, Rank: tui.ModelRank(tui.CostSubscription),
					Name: label + "cloud via ollama.com · " + plan,
				})
				continue
			}
			rows = append(rows, tui.ModelSpec{
				ID: id, Cost: tui.CostSubscriptionLogin, Rank: tui.ModelRank(tui.CostSubscriptionLogin),
				Name: fmt.Sprintf("%scloud via ollama.com · sign in first:  /plans login ollama %q", label, plan),
			})
			continue
		}
		if m.NotPulled {
			rows = append(rows, tui.ModelSpec{ID: id, Cost: tui.CostLocal, Rank: tui.ModelRank(tui.CostLocal),
				Name: sizeLabel(m) + "not pulled: /localia pull " + m.Name + a.pickSuffix(host)})
			continue
		}
		cost := tui.CostLocal
		name := sizeLabel(m) + "runs on this machine"
		if unknownPlacement[m.Name] {
			cost = "?"
			name = "cached model · execution location unknown until Ollama answers"
		}
		name += a.pickSuffix(host)
		if cpuOnly && !unknownPlacement[m.Name] {
			name += " · CPU only"
		}
		switch {
		case !m.CapabilitiesKnown:
			name += " · capabilities unknown"
		case !m.Tools:
			name += " · chat only, no tools"
		}
		rows = append(rows, tui.ModelSpec{ID: id, Cost: cost, Rank: tui.ModelRank(cost), Name: name})
	}
	// Catalog rows that the local server has not confirmed remain selectable,
	// with their status explicit. They use Ollama's cloud selector, never the
	// gateway route; proven host rows above remain authoritative and win dedup.
	if cloudEnabled {
		seen := make(map[string]bool, len(rows))
		for _, row := range rows {
			seen[row.ID] = true
		}
		if catalog, ok := a.vendorCatalogs().Vendors[local.SidecarName]; ok {
			for _, entry := range catalog.Visible() {
				name := local.CloudModelAlias(entry.ID)
				id := local.HostPrefix + name
				if seen[id] || validateLocalModelName(name) != nil {
					continue
				}
				seen[id] = true
				cost := tui.CostSubscription
				label := "cloud catalog · host availability unverified · " + plan
				if !cloudVerified {
					cost = tui.CostSubscriptionLogin
					label += " · sign in not yet verified: /plans login ollama " + strconv.Quote(plan)
				}
				rows = append(rows, tui.ModelSpec{ID: id, Cost: cost, Rank: tui.ModelRank(cost), Name: label})
			}
		}
	}
	return rows
}

func sizeLabel(m local.HostModel) string {
	parts := make([]string, 0, 2)
	if m.Parameters != "" {
		parts = append(parts, m.Parameters)
	}
	if m.Quantization != "" {
		parts = append(parts, m.Quantization)
	}
	if len(parts) == 0 {
		return ""
	}
	return strings.Join(parts, " ") + " · "
}

// sandboxStatus is the one word the status line carries: "off", the enforcer's
// name when a policy is on and something can enforce it, or an honest "on,
// unenforced" when a policy is set where nothing can -- the state in which
// every command refuses, which the user should see rather than discover.
func sandboxStatus(ag *engine.Agent) string {
	if ag.Sandbox == nil {
		return "off"
	}
	name, err := shell.Mechanism()
	if err != nil {
		return "on, unenforced"
	}
	return name
}

// pausedNotice is the status line's word on the session's own pause: the
// pause's notice while there is one, empty otherwise.
func pausedNotice(ag *engine.Agent) string {
	if ag.Sess == nil {
		return ""
	}
	if p := ag.Sess.Paused(); p != nil {
		return p.Notice()
	}
	return ""
}

// pickSuffix says what picking a local row does to the runtime. Picking a
// model starts, sets up or completes the runtime, so a pick is consent to it,
// and every local row, pulled or not, says which.
func (a *app) pickSuffix(host local.Host) string {
	canSetUp := a.installLocalRuntime != nil && a.managedSetupSupported != nil && a.managedSetupSupported()
	switch host.State {
	case local.HostInstalled:
		switch {
		case a.waitsOnStalled(host):
			// The project's one runtime; a pick waits on it, never beside it.
			return " · Kolk's runtime is not answering; a pick fails until it does"
		case host.Managed && host.MissingCompanion != "" && canSetUp && host.CompanionFailure == "":
			return " · downloads Ollama again with its " + host.MissingCompanion + " when picked"
		case host.Managed && host.MissingCompanion != "" && canSetUp:
			// That release is skipped; a newer one is tried, and downloaded.
			return " · starts ollama when picked; a new Ollama release downloads it again with its " + host.MissingCompanion
		}
		return " · starts ollama when picked"
	case local.HostAbsent:
		switch {
		case !canSetUp:
			return " · needs Ollama installed first: " + host.InstallHint()
		case host.MissingCompanion != "":
			return " · sets up Localia with its " + host.MissingCompanion + " when picked"
		}
		return " · sets up Localia when picked"
	}
	return ""
}
