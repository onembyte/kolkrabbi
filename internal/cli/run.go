package cli

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"time"

	"github.com/onembyte/kolkrabbi/internal/config"
	"github.com/onembyte/kolkrabbi/internal/engine"
	"github.com/onembyte/kolkrabbi/internal/hooks"
	"github.com/onembyte/kolkrabbi/internal/local"
	"github.com/onembyte/kolkrabbi/internal/mcp"
	"github.com/onembyte/kolkrabbi/internal/paths"
	"github.com/onembyte/kolkrabbi/internal/provider"
	"github.com/onembyte/kolkrabbi/internal/provider/agentcli"
	"github.com/onembyte/kolkrabbi/internal/session"
	"github.com/onembyte/kolkrabbi/internal/shell"
	"github.com/onembyte/kolkrabbi/internal/stats"
)

// runDefault is `kolk` with no verb: build an agent, then either run one turn
// (a prompt was given) or hand it to the REPL.
func (a *app) runDefault(ctx context.Context, args []string) (err error) {
	o, err := parseFlags(args)
	if err != nil {
		return err
	}

	// Reserve stdout before setup, resume notices, or runtime construction can
	// print. All human diagnostics use stderr for the entire streaming command.
	streamOutput := a.stdout
	if o.outputFormat == "stream-json" {
		a.stdout = a.stderr
		defer func() { a.stdout = streamOutput }()
	}

	ag, err := a.newAgent(ctx, o)
	if err != nil {
		return err
	}
	// Agent mode has a spending lane before the first prompt or turn, just as it
	// does after an in-session mode change. Report it once the session is fully
	// resolved, so plan-backed and gateway-backed startup share the same contract.
	a.reportAgentLane(ag)
	// The engine touches no OS, so the host supplies the look. Measured at
	// 6.7 ms on a 215 MiB repository with 544 files, which is nothing against a
	// turn — but it is per turn, so it was measured rather than assumed.
	ag.DirtyFiles = uncommittedFiles(projectRoot())
	// The user's own hooks, confirmed once per command. Project hooks are
	// G16.3's: a .kolk/hooks.json in a cloned repository is a shell command a
	// stranger wrote, and cloning must not be enough to execute anything.
	if runner := a.newHookRunner(ag.Sess.SessionID(), ag.Effort); runner != nil {
		ag.PostWrite = func(tool, path string) {
			event := hooks.PostWrite
			if tool == "edit_file" {
				event = hooks.PostEdit
			}
			for _, result := range runner.Run(ctx, event, path) {
				if result.Failure != "" {
					fmt.Fprintf(a.stderr, "hook %q: %s\n", result.Command, result.Failure)
				}
			}
		}
	}
	// Written here rather than beside the rest of the header, because these are
	// the values the run *resolved* — a flag left unset reads as empty, and a
	// diagnostic that reports "mode " has recorded the one thing it must not
	// get wrong.
	a.debugLog.Printf("session %s, model %s, mode %s, effort %s, permission %s",
		ag.Sess.SessionID(), ag.SessionModel(), ag.Mode, ag.Effort, ag.Permission)
	defer func() {
		backendErr, runtimeErr := a.releaseRun(ag)
		if backendErr != nil {
			if err == nil {
				err = backendErr
			} else {
				fmt.Fprintf(a.stderr, "warning: backend close failed: %v\n", backendErr)
			}
		}
		if runtimeErr != nil {
			if err == nil {
				err = runtimeErr
			} else {
				fmt.Fprintf(a.stderr, "warning: local runtime close failed: %v\n", runtimeErr)
			}
		}
	}()

	if a.isStdinPiped != nil && a.isStdinPiped() && a.in != nil {
		piped, err := io.ReadAll(a.in)
		if err == nil && len(bytes.TrimSpace(piped)) > 0 {
			trimmed := string(bytes.TrimSpace(piped))
			if o.prompt != "" {
				o.prompt = o.prompt + "\n\n" + trimmed
			} else {
				o.prompt = trimmed
			}
		}
	}

	if o.prompt != "" {
		// Single-shot: Ctrl+C aborts the run, so the signal context is the
		// whole command's lifetime.
		tctx, stop := signal.NotifyContext(ctx, os.Interrupt)
		defer stop()

		if o.outputFormat == "stream-json" {
			if a.localRuntime != nil {
				a.localRuntime.SetOutput(a.stderr)
			}
			return streamTurn(tctx, ag, o.prompt, streamOutput)
		}

		return ag.RunTurn(tctx, o.prompt)
	}
	if o.outputFormat == "stream-json" {
		return usagef("stream-json requires a prompt or piped input")
	}
	// The not-ready session's banner. On the TUI path the screen owns the
	// transcript and renders the note itself; everywhere else it prints above
	// the prompt.
	if a.pendingCredential != "" && !a.canUseTUI() {
		a.printPendingCredential(a.stderr)
	}
	if a.canUseTUI() {
		return a.tuiRepl(ctx, ag)
	}
	a.attachInteractiveActivity(ag, true)
	replErr := a.repl(ctx, ag)
	if replErr == nil {
		a.finishSession(ctx, ag)
	}
	return replErr
}

func (a *app) attachInteractiveActivity(ag *engine.Agent, repl bool) {
	if !repl || a.canAnimate == nil || !a.canAnimate() || a.newActivity == nil {
		return
	}
	ag.Activity = a.newActivity(a.stdout)
}

// runIsInteractive reports a run with no prompt to answer — a session the
// person will type into, where /key can run. Piped stdin is a single-shot run
// in disguise: its prompt arrives on the pipe, so it must keep the bounded
// refusal.
func (a *app) runIsInteractive(o *options) bool {
	if o.prompt != "" {
		return false
	}
	return a.isStdinPiped == nil || !a.isStdinPiped() || a.in == nil
}

// printPendingCredential says what a not-ready session is missing, the way in,
// and that the session is open anyway — the banner of a first run.
func (a *app) printPendingCredential(w io.Writer) {
	fmt.Fprintln(w, a.pendingCredential)
	fmt.Fprintln(w, "this session is open anyway: /help lists what works meanwhile, /exit quits")
}

// newAgent resolves config, key, session and model into a ready engine. The
// stages are in startup.go; their order is part of what startup promises, and
// startup_order_test.go holds it.
func (a *app) newAgent(ctx context.Context, o *options) (*engine.Agent, error) {
	// Before anything else: a mistyped flag should be a mistyped flag, not a
	// message about a missing API key.
	permission, err := requestedPermission(o)
	if err != nil {
		return nil, err
	}
	s := &startup{o: o, permission: permission}
	if err := a.loadStartupConfig(s); err != nil {
		return nil, err
	}
	if err := a.resolveEndpointAndKey(ctx, s); err != nil {
		return nil, err
	}
	// Before the first turn, what the vendor's terms say about this key.
	printVendorNotice(a.stderr, s.client)
	if err := a.openSession(ctx, s); err != nil {
		return nil, err
	}
	if err := a.pickModel(ctx, s); err != nil {
		return nil, err
	}
	a.openSessionStores(ctx, s)
	// Kept in memory so a later /model switch and the TUI's model picker
	// resolve against the snapshot startup used, with no further read or request.
	a.catalog = s.catalog

	// Declared first: what is built below reads the agent as it is when asked.
	var ag *engine.Agent
	current := func() *engine.Agent { return ag }
	if err := a.openBackend(s, current); err != nil {
		return nil, err
	}
	ag = engine.New(a.engineOptions(ctx, s, current))
	a.wireAgent(s, ag)

	// Last, and only once the agent exists: every start maps what every
	// signed-in vendor offers, so the model commands show what the vendor
	// said rather than what kolk wrote down. It runs behind the prompt, skips
	// a vendor that answered inside the freshness window, and stands aside
	// while a turn is streaming — which is what the agent's flag is for
	// (OPTIMIZATION_PLAN.md O8). Started here rather than half way up this
	// function so that flag is never read before it exists.
	a.refreshVendorCatalogsInBackground(ctx, s.catalog, ag.TurnActive)
	return ag, nil
}

// firstRunCatalogTimeout bounds the only catalog request startup may wait on:
// the one a machine with no cache at all has to make. Every later start reads
// the cache and refreshes it off the critical path.
const (
	firstRunCatalogTimeout = 4 * time.Second
	// catalogRefreshTimeout bounds the background refresh of a stale cache.
	catalogRefreshTimeout = 30 * time.Second
)

// loadCatalog returns the catalog startup will use and never blocks on the
// network while any cache exists. A stale cache is refreshed in the background;
// a failed first fetch falls back to the built-in seed, silently, because the
// model chooser already reports what it fell back to and a second warning for
// the same fact is noise.
func (a *app) loadCatalog(ctx context.Context, client *provider.Client, path string) []provider.ModelInfo {
	snapCtx, cancel := context.WithTimeout(ctx, firstRunCatalogTimeout)
	defer cancel()
	catalog, stale, err := client.CatalogSnapshot(snapCtx, path, provider.DefaultCatalogTTL)
	if err != nil || len(catalog) == 0 {
		return provider.FallbackCatalogSeed()
	}
	if stale {
		a.startBackground(ctx, func(ctx context.Context) {
			refreshCtx, cancel := context.WithTimeout(ctx, catalogRefreshTimeout)
			defer cancel()
			_ = client.RefreshCatalog(refreshCtx, path)
		})
	}
	return catalog
}

// planBackend selects a provider-owned CLI backend when the session's model
// belongs to a subscription plan the user has already signed into. State is the
// provider-side state carried from the session file (for Claude, the vendor
// conversation handle: empty starts one fresh, non-empty resumes it), and note
// receives new state as the backend learns it. An ordinary
// model keeps the default provider client, and a plan model the user cannot use
// yet stops the session with the reason rather than quietly answering from a
// different provider than the one they asked for.
// planBackend is planBackendFor with the model the session should carry:
// the plan's own model when a plan answered, the reference as typed when
// none did. A plan-qualified reference must never reach a vendor as a model
// name — it did once, and the vendor refused it.
func (a *app) planBackend(model, mode, effort, state string, note func(string), permission engine.Permission) (engine.ChatBackend, string, error) {
	backend, planModel, err := a.planBackendFor(model, mode, effort, state, note, permission)
	if err != nil || backend == nil {
		return backend, model, err
	}
	return backend, planModel.Model, nil
}

// noteOnCurrentSession records a vendor conversation handle on the session
// the agent is on when the handle is noted, not the one the backend was built
// for: /new keeps the backend and moves the agent to a new session, whose file
// must learn the new session's conversation (and leave the old one's alone).
// Until the agent exists, the startup session is the current one.
func noteOnCurrentSession(startup engine.SessionPort, agent func() *engine.Agent) func(string) {
	return func(state string) {
		if ag := agent(); ag != nil {
			if current := ag.Session(); current != nil {
				current.SetProviderStateName(state)
				return
			}
		}
		startup.SetProviderStateName(state)
	}
}

// planBackendFor reports the provider that must answer for one model. A nil
// backend with a nil error means "an ordinary model, use the default client".
func (a *app) planBackendFor(model, mode, effort, state string, note func(string), permission engine.Permission) (engine.ChatBackend, provider.PlanModel, error) {
	d, err := a.resolve()
	if err != nil {
		return nil, provider.PlanModel{}, err
	}
	manifest, err := provider.LoadConnectors(d.ConnectorsFile())
	if err != nil {
		return nil, provider.PlanModel{}, err
	}
	planModel, err := a.resolvePlanModel(model, manifest)
	if errors.Is(err, provider.ErrNotAPlanModel) {
		return nil, provider.PlanModel{}, nil
	}
	if err != nil {
		return nil, provider.PlanModel{}, err
	}
	switch planModel.Connector {
	case "claude":
		// Wrapped so the first answered turn confirms the connector the user
		// signed into in another terminal. A stored handle resumes the vendor
		// conversation the session left off in; the vendor replays no argv on
		// resume, so model and effort ride along every time.
		resolved := a.planEffort(effort, planModel)
		bypass := permission == engine.PermissionFullAuto
		inner, err := agentcli.NewClaudeBackendFromHandleWithOptions(planModel.Model, mode, resolved, state, state != "",
			agentcli.ExecutionOptions{BypassPermissions: bypass})
		if err != nil {
			return nil, provider.PlanModel{}, err
		}
		if bypass && mode != engine.ModeChat {
			a.noteClaudeBypassOnce()
		}
		return a.verifyingBackend(inner, planModel, mode, resolved, note), planModel, nil
	case "codex":
		// One-shot per turn, one process per turn, the vendor's own thread
		// resumed through `exec resume`: same handle plumbing, no persistent
		// process to keep. The sandbox is the vendor's own, chosen by kolk's
		// session mode.
		resolved := a.planEffort(effort, planModel)
		// The vendor's own effort set for this model, when discovery has
		// one, so a level the vendor lists today is accepted today.
		inner, err := agentcli.NewCodexBackendFromHandleWithOptions(planModel.Model, mode, resolved, state, state != "",
			agentcli.ExecutionOptions{Efforts: planModel.Efforts})
		if err != nil {
			return nil, provider.PlanModel{}, err
		}
		return a.verifyingBackend(inner, planModel, mode, resolved, note), planModel, nil
	case "copilot":
		// The vendor keeps the conversation (--resume) the way it keeps the
		// login; the rung reaches it only on a named model, since `auto`
		// refuses one; every tool is allowed only under full-auto (V34.4c.2).
		resolved := a.planEffort(effort, planModel)
		inner, err := agentcli.NewCopilotBackendWithOptions(planModel.Model, mode, resolved, state,
			agentcli.ExecutionOptions{BypassPermissions: permission == engine.PermissionFullAuto, Efforts: planModel.Efforts})
		if err != nil {
			return nil, provider.PlanModel{}, err
		}
		return a.verifyingBackend(inner, planModel, mode, resolved, note), planModel, nil
	default:
		return nil, provider.PlanModel{}, fmt.Errorf("the %s connector is enabled but Kolkrabbi has no adapter for it yet, so %s cannot run a session",
			planModel.Connector, planModel.Model)
	}
}

// namedPlanModel reports whether a reference names a subscription plan model,
// and surfaces the reason when it names one the user cannot use.
func (a *app) namedPlanModel(ref string) (bool, error) {
	d, err := a.resolve()
	if err != nil {
		return false, err
	}
	manifest, err := provider.LoadConnectors(d.ConnectorsFile())
	if err != nil {
		return false, err
	}
	if _, err := a.resolvePlanModel(ref, manifest); err != nil {
		if errors.Is(err, provider.ErrNotAPlanModel) {
			return false, nil
		}
		return true, err
	}
	return true, nil
}

// planEffort maps the session's effort onto a level the plan actually offers.
// The dial is a preference, so an unavailable level steps down rather than
// refusing to start a session — but never silently: the substitution is the
// kind of thing a user must be told, or the effort they set means something
// they did not choose.
func (a *app) planEffort(effort string, plan provider.PlanModel) string {
	if canonical, ok := engine.NormalizeEffort(effort); ok {
		effort = canonical
	}
	resolved, changed := provider.EffortForPlan(effort, plan.Efforts)
	if changed {
		fmt.Fprintf(a.stderr, "%s does not offer %s effort; using %s\n", plan.Model, effort, resolved)
	}
	return resolved
}

// projectRoot is what file tools are confined to: the repository the user is
// working in, or the directory Kolkrabbi was started in when there is none.
//
// The repository root rather than the working directory, because a coding agent
// asked to fix a test in one package routinely needs a file in another, and a
// jail that fires constantly is one people switch off.
func projectRoot() string {
	cwd, err := os.Getwd()
	if err != nil {
		return ""
	}
	for dir := cwd; ; {
		if _, err := os.Stat(filepath.Join(dir, ".git")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return cwd
		}
		dir = parent
	}
}

// verifiedProjectRoot resolves the host directory once before a provider
// child can be opened. A child receives this canonical absolute path through
// its capability envelope; it never inherits an incidental parent cwd.
func verifiedProjectRoot() (string, error) {
	root := projectRoot()
	if root == "" {
		return "", fmt.Errorf("project workspace is not an absolute directory")
	}
	// One implementation of the four checks, in internal/shell (F6.1).
	return shell.VerifiedDir("project workspace", root)
}

// folderIn is where in the project kolk was started, and empty at its top.
func folderIn(root string) string {
	cwd, err := os.Getwd()
	if err != nil {
		return ""
	}
	if cwd, err = shell.VerifiedDir("working directory", cwd); err != nil {
		return ""
	}
	folder, err := filepath.Rel(root, cwd)
	if err != nil || folder == "." || !filepath.IsLocal(folder) {
		return ""
	}
	return folder
}

// contextWindowFor reports the advertised context size of one model, or zero
// when the catalog does not describe it. Zero means unknown, and the engine
// treats unknown as "never compact" rather than as a small window.
func (a *app) contextWindowFor(model string) int {
	for _, entry := range a.catalog {
		if entry.ID == model {
			return entry.ContextLength
		}
	}
	return 0
}

// switchModel points a live session at a model and, when that model belongs to
// a subscription plan, at the provider that can actually answer it. Without
// this the status line names one model while a different provider replies.
func (a *app) switchModel(ctx context.Context, ag *engine.Agent, ref string) (string, error) {
	// An explicit local selection earns setup. Do it before changing the model
	// so failed downloads leave the previous selection and conversation intact.
	if name, ok := strings.CutPrefix(ref, local.HostPrefix); ok {
		if err := validateLocalModelName(name); err != nil {
			return "", err
		}
		if a.localRuntime != nil {
			if _, err := a.localRuntime.Ensure(ctx); err != nil {
				return "", err
			}
		}
	}
	// A model that cannot take tools is refused for a mode that sends them,
	// here, with the sentence plan 06 wrote — rather than as a 400 in the
	// middle of a turn, because the engine sends tool schemas by mode and
	// never by model (E9).
	if err := a.refuseToollessHostModel(ctx, ag, ref); err != nil {
		return "", err
	}
	// The vendor conversation continues across a model switch: the stored
	// handle (from this run or a previous one) resumes the same conversation on
	// the model the user just chose, and new provider state lands back in the
	// session file the same way it does at startup.
	state, note := "", func(string) {}
	if current := ag.Session(); current != nil {
		state = current.ProviderStateName()
		note = noteOnCurrentSession(current, func() *engine.Agent { return ag })
	}
	backend, planModel, err := a.planBackendFor(ref, ag.Mode, ag.Effort, state, note, ag.Permission)
	if err != nil {
		return "", err
	}
	var remote *provider.Client
	prefix, _, _ := strings.Cut(ref, "/")
	if backend == nil && ag.Client == nil && ag.Routes[prefix] == nil {
		dirs, err := a.resolve()
		if err != nil {
			return "", err
		}
		cfg, err := config.Load(dirs.ConfigFile())
		if err != nil {
			return "", err
		}
		remote, err = a.endpointClient(ctx, a.endpoint(cfg), dirs)
		if err != nil {
			return "", err
		}
		printVendorNotice(a.stderr, remote)
	}

	previous := ag.SessionBackend()
	resolved, label := provider.ResolveModelAlias(ref), ""
	// Through the setters, not the fields: a turn may be in flight, and in an
	// orchestrated one every subagent is reading the model on its way to a
	// spawn. The engine owns the lock; this package must not write behind it.
	if backend != nil {
		resolved = planModel.Model
		label = fmt.Sprintf(" (%s, via the %s CLI)", planModel.Plan, planModel.Connector)
		ag.SetSessionBackend(backend)
	} else if ag.Client != nil {
		ag.SetSessionBackend(ag.Client)
	} else if remote != nil {
		ag.SetSessionBackend(remote)
	}
	// The retired provider owns a child process; nothing else will release it.
	if current := ag.SessionBackend(); previous != nil && previous != current {
		if closer, ok := previous.(io.Closer); ok {
			_ = closer.Close()
		}
	}

	// Options is embedded in Agent, so these are the session's own fields and a
	// later /new inherits the provider it is running on.
	ag.SetSessionModel(resolved)
	// A provider CLI's window is not in the catalog, so a plan model reports
	// unknown rather than borrowing the previous model's limit. A host model's
	// comes from its route, which the engine asks when this is zero (E8).
	ag.ContextWindow = a.contextWindowFor(resolved)
	a.warmHostModel(ctx, ag, resolved)
	ag.PinnedModel = true
	if ag.Sess != nil {
		// The connector the session runs on now is session state too, so the
		// card and a later resume say the same thing the run does. One write,
		// so no reader sees the new model beside the old connector.
		connector := ""
		if wrapped, ok := backend.(*verifyingBackend); ok {
			connector = wrapped.plan.Connector
		}
		ag.Sess.SetRoute(resolved, connector)
	}
	return resolved + label, nil
}

// resolveSession picks the session this run continues: an explicit id, the most
// recent one, or a fresh one.
func (a *app) resolveSession(o *options) (*session.Session, error) {
	d, err := a.resolve()
	if err != nil {
		return nil, err
	}
	if err := d.EnsureData(); err != nil {
		return nil, err
	}
	sdir := d.Sessions()
	var sess *session.Session
	switch {
	case o.session != "":
		sess, err = session.Load(sdir, o.session)
		if err != nil {
			return nil, fmt.Errorf("cannot load session %s: %w (try `kolk sessions`)", o.session, err)
		}
	case o.resume:
		cwd, _ := os.Getwd()
		sess, err = session.LatestForDir(sdir, cwd)
		if err != nil {
			return nil, err
		}
		if sess == nil {
			fmt.Fprintln(a.stdout, "no previous session found, starting a new one.")
		} else if sess.CWD != "" && cwd != "" && filepath.Clean(sess.CWD) != filepath.Clean(cwd) {
			// Resuming something started elsewhere is legitimate but surprising,
			// so it is stated rather than discovered from the transcript.
			fmt.Fprintf(a.stdout, "resuming a session started in %s\n", sess.CWD)
		}
	}
	if sess == nil {
		sess = session.New(sdir, "")
	}
	return sess, nil
}

// ratingsByModel is this machine's own opinion of each model, folded once per
// process.
//
// Two startup readers wanted it — the engine's slot selection and the
// continuity candidates — and each folded the whole usage log for itself
// (OPTIMIZATION_PLAN.md O5). One fold, held here, is what they share; the log
// only changes under a running kolk when somebody types /rate, and that drops
// this so the next reader folds again.
//
// A log that cannot be read costs the opinion, never the session.
func (a *app) ratingsByModel(dataDir string) map[string]stats.ModelRating {
	if a.ratingsFolded {
		return a.ratings
	}
	folded, err := stats.RatingsByModel(dataDir)
	if err != nil {
		folded = nil
	}
	a.ratings, a.ratingsFolded = folded, true
	return folded
}

// forgetRatings drops the fold after a rating is given, so the next reader
// sees it. The fold on disk is dropped by the same /rate (stats.Append).
func (a *app) forgetRatings() {
	a.ratings, a.ratingsFolded = nil, false
}

// modelRatings converts a fold for the engine's slot selection.
//
// The conversion exists because the engine may not import internal/stats — it
// sits a layer below the adapters — so the host reads the log and hands over
// plain values, the same shape as DirtyFiles and the hook runner.
func modelRatings(folded map[string]stats.ModelRating) map[string]engine.ModelRating {
	if len(folded) == 0 {
		return nil
	}
	ratings := make(map[string]engine.ModelRating, len(folded))
	for model, rating := range folded {
		ratings[model] = engine.ModelRating{Average: rating.Average, Count: rating.Count}
	}
	return ratings
}

// refreshOllamaConnector brings a recorded Ollama connector in line with what
// the running server says about its sign-in — in both directions, saved only
// on a change. A connector that is not recorded is left alone: kolk never
// invents one from a sign-in nobody asked it to use.
func (a *app) refreshOllamaConnector(ctx context.Context, connectorsFile string, host local.Host) {
	if host.State != local.HostRunning || a.signIn == nil {
		return
	}
	manifest, err := provider.LoadConnectors(connectorsFile)
	if err != nil {
		return
	}
	for _, connector := range manifest.Connectors {
		if connector.Name != local.SidecarName || !connector.Enabled {
			continue
		}
		state := a.signIn(ctx, host.Addr)
		if !state.Known || state.SignedIn == connector.Verified {
			return
		}
		connector.Verified = state.SignedIn
		_ = provider.SaveConnector(ctx, connectorsFile, connector)
		return
	}
}

// modelWarmer is what a host route implements to load a model ahead of its
// first turn.
type modelWarmer interface {
	Warm(context.Context, string)
}

// warmHostModel loads a just-selected host model in the background, so the
// first turn is not a cold load — seconds for a 7B, minutes on a CPU — and the
// server's effective window is known before the first prompt is built. Off
// the turn path and bounded: a warm that fails costs nothing but the warmth.
func (a *app) warmHostModel(ctx context.Context, ag *engine.Agent, model string) {
	prefix, wire, ok := strings.Cut(model, "/")
	if !ok {
		return
	}
	// Cloud selection is metadata only: warming it would start a remote
	// generation before the user submits a request.
	if prefix == local.SidecarName && local.IsCloudModelName(wire) {
		return
	}
	warmer, ok := ag.Routes[prefix].(modelWarmer)
	if !ok {
		return
	}
	warm := a.warmHost
	if warm == nil {
		warm = func(ctx context.Context, w modelWarmer, model string) {
			// Off the turn path, but not off the session: a warm that
			// outlived the session would load a model for nobody.
			a.startBackground(ctx, func(ctx context.Context) {
				ctx, cancel := context.WithTimeout(ctx, 2*time.Minute)
				defer cancel()
				w.Warm(ctx, model)
			})
		}
	}
	warm(ctx, warmer, wire)
}

// refuseToollessHostModel is the selection-time check for a host model the
// server says has no tool capability. Chat mode sends no tools and is fine;
// code and agent mode would 400 on the first turn.
func (a *app) refuseToollessHostModel(ctx context.Context, ag *engine.Agent, ref string) error {
	name, ok := strings.CutPrefix(ref, local.HostPrefix)
	if !ok || ag.Mode == engine.ModeChat || a.discoverHost == nil || a.listHostModels == nil {
		return nil
	}
	host := a.localHost(ctx)
	if host.State != local.HostRunning {
		return nil
	}
	cache := ""
	if d, err := a.locate(); err == nil {
		cache = d.HostCatalogFile()
	}
	// A listing that fails must not block a selection: the worst case is the
	// 400 this check exists to pre-empt, which is where things stood before.
	models, _ := a.listHostModels(ctx, host.Addr, cache)
	for _, m := range models {
		if m.Name == name && m.CapabilitiesKnown && !m.Tools {
			return fmt.Errorf("%s is unavailable in %s mode: no tool support. `/mode chat` can use it; code and agent mode need a tool-capable model (`/model` marks them)", ref, ag.Mode)
		}
	}
	return nil
}

// extraTools keeps a nil pool from becoming a non-nil interface.
func extraTools(pool *mcp.Pool) engine.ExtraTools {
	if pool == nil {
		return nil
	}
	return pool
}

// isolatorFor is the Isolator the setting asks for: a worktree per writing
// subagent unless the owner chose the shared tree, in which case nil, which
// is the scheduler's own one-writer-at-a-time rule.
func isolatorFor(cfg *config.Config, d paths.Dirs) engine.Isolator {
	if cfg.EffectiveIsolation() == config.IsolationShared {
		return nil
	}
	return shell.NewWorktreeIsolator(d.Worktrees())
}
