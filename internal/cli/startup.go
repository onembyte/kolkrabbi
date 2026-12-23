package cli

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"strings"

	"github.com/onembyte/kolkrabbi/internal/buildinfo"
	"github.com/onembyte/kolkrabbi/internal/bus"
	"github.com/onembyte/kolkrabbi/internal/checkpoint"
	"github.com/onembyte/kolkrabbi/internal/cli/settings"
	"github.com/onembyte/kolkrabbi/internal/cli/startmodel"
	"github.com/onembyte/kolkrabbi/internal/config"
	"github.com/onembyte/kolkrabbi/internal/continuity"
	"github.com/onembyte/kolkrabbi/internal/engine"
	"github.com/onembyte/kolkrabbi/internal/local"
	"github.com/onembyte/kolkrabbi/internal/paths"
	"github.com/onembyte/kolkrabbi/internal/provider"
	"github.com/onembyte/kolkrabbi/internal/session"
	"github.com/onembyte/kolkrabbi/internal/stats"
)

// startup is what one run settles on its way to an agent. newAgent takes it
// through the stages below, in the order they appear here; each reads what
// the ones before it settled.
type startup struct {
	o          *options
	permission engine.Permission

	// loadStartupConfig
	dirs paths.Dirs
	root string
	cfg  *config.Config

	// resolveEndpointAndKey. A nil client is a local-only session, one on a
	// server of the person's own, or an interactive one opened before any key
	// exists.
	localOnly bool
	client    *provider.Client

	// openSession
	sess         *session.Session
	catalog      []provider.ModelInfo
	host         local.Host
	effort, mode string

	// pickModel. meteredFallback is the gateway model a run can continue on
	// when the subscription it started on runs out. Empty means there is none,
	// and a limit ends the run rather than quietly starting to bill.
	model           string
	meteredFallback string

	// openSessionStores. Either is nil when it could not be opened.
	ckpt *checkpoint.Store
	bus  *bus.Bus

	// openBackend. Nil means the client answers.
	backend engine.ChatBackend
}

func requestedPermission(o *options) (engine.Permission, error) {
	if o.permission == "" {
		return engine.DefaultPermission, nil
	}
	resolved, ok := engine.NormalizePermission(o.permission)
	if !ok {
		return "", usagef("permission %q is not one of ask, auto-approve or full-auto", o.permission)
	}
	return resolved, nil
}

// loadStartupConfig finds the profile, the project and the settings.
func (a *app) loadStartupConfig(s *startup) (err error) {
	if s.dirs, err = a.locate(); err != nil {
		return err
	}
	if s.root, err = verifiedProjectRoot(); err != nil {
		return err
	}
	if s.cfg, err = config.Load(s.dirs.ConfigFile()); err != nil {
		return err
	}
	a.bindLocalRuntime(s.cfg, s.dirs, s.root)
	if startmodel.RetireLegacyPreset(s.cfg) {
		fmt.Fprintf(a.stderr,
			"warning: %s is no longer guaranteed free; replacing the old free preset with live free-model discovery\n",
			startmodel.LegacyPreset,
		)
		// Persisted, so the migration and its warning happen once. Rewriting the
		// config only in memory made this line the first thing every session said.
		if err := config.Save(s.dirs.ConfigFile(), s.cfg); err != nil {
			fmt.Fprintf(a.stderr, "warning: could not save the migrated config: %v\n", err)
		}
	}
	return nil
}

// resolveEndpointAndKey decides who answers over HTTP, and with which key. It
// reads and opens nothing, so a run it refuses leaves nothing behind.
func (a *app) resolveEndpointAndKey(ctx context.Context, s *startup) error {
	a.sessionEndpoint = config.ResolveBaseURL(a.env, s.o.baseURL, s.cfg)
	model, err := startupModel(s.o, s.cfg, s.dirs)
	if err != nil {
		return err
	}
	if name, ok := strings.CutPrefix(model, local.HostPrefix); ok {
		s.localOnly = true
		return validateLocalModelName(name)
	}
	client, err := a.endpointClient(ctx, a.sessionEndpoint, s.dirs)
	banner, keyMissing := credentialMissingBanner(err)
	if err != nil && !keyMissing {
		return err
	}
	switch {
	case !keyMissing:
		s.client = client
	case onOwnServer(s.cfg, model):
		// Nothing goes to the gateway, so its key is not missed.
	case a.runIsInteractive(s.o):
		// The one refusal an interactive session can resolve from inside
		// itself: a first run with no key yet. The session opens not-ready —
		// /key works there, turns refuse bounded until one does — instead of
		// exiting before the /key it tells the person to run. Single-shot and
		// piped runs keep the refusal: they have no session to run /key in.
		a.pendingCredential = banner
	default:
		return err
	}
	return a.planRefusal(s, model)
}

// onOwnServer reports whether a model is on a server the person configured
// (plan 37), which is reached by its name.
func onOwnServer(cfg *config.Config, model string) bool {
	name, _, named := strings.Cut(model, "/")
	return named && endpointRoutes(cfg)[name] != nil
}

// planRefusal is why the subscription's model a run names cannot run, or nil.
// openBackend would say the same, after the session's files exist.
func (a *app) planRefusal(s *startup, model string) error {
	manifest, err := provider.LoadConnectors(s.dirs.ConnectorsFile())
	if err != nil || model == "" {
		return err
	}
	if _, err := a.resolvePlanModel(model, manifest); !errors.Is(err, provider.ErrNotAPlanModel) {
		return err
	}
	return nil
}

// openSession opens the profile and the session, and reads what the session
// left set: its effort and its mode.
func (a *app) openSession(ctx context.Context, s *startup) (err error) {
	if s.dirs, err = a.resolve(); err != nil {
		return err
	}

	if s.sess, err = a.resolveSession(s.o); err != nil {
		return err
	}
	// One catalog load for the whole startup, and it never waits on the network
	// while any cache exists: a fresh cache is used, a stale one is used and
	// refreshed behind the prompt, and only a first run with no cache at all
	// fetches, bounded so a slow network cannot hold the prompt hostage. 1.2.2
	// made two catalog requests here, one of them uncached and unbounded, and
	// the blank screen it produced was timed at ten seconds.
	if s.client != nil {
		s.catalog = a.loadCatalog(ctx, s.client, s.dirs.CatalogFile())
	}
	// Effort follows the model's shape (pickModel): -e flag > the resumed
	// session's dial, so a session continues at the width of work it was left
	// running at > config. It stays empty when none of them says, which is
	// not the same as medium: a vendor CLI is then left at its own default.
	s.effort = s.o.effort
	if s.effort == "" {
		s.effort = s.sess.Effort
	}
	if s.effort == "" {
		s.effort = a.savedDial(s.cfg.Effort, settings.ParseEffort, engine.EffortMedium)
	}
	// One discovery per startup, shared by the connector refresh and the
	// route below. 230 µs, measured.
	if a.discoverHost != nil {
		s.host = a.localHost(ctx)
	}
	// Mode follows effort's shape: --mode flag > the resumed session's mode >
	// config > code. The plan backend needs the same resolved value, because
	// mode is part of its spawn contract.
	s.mode = s.o.mode
	if s.mode == "" {
		s.mode = s.sess.SessionMode()
	}
	if s.mode == "" {
		s.mode = a.savedDial(s.cfg.Mode, settings.ParseMode, engine.ModeCode)
	}
	if s.mode == "" {
		s.mode = engine.ModeCode
	}
	return nil
}

// savedDial is where the settings file leaves a dial, or nothing. The file can
// be edited by hand, so a word the dial does not have is said, with what the
// session gets instead, and passed over.
func (a *app) savedDial(saved string, parse func(string) (string, error), instead string) string {
	if saved == "" {
		return ""
	}
	value, err := parse(saved)
	if err != nil {
		fmt.Fprintf(a.stderr, "config: %v; using %s\n", err, instead)
		return ""
	}
	return value
}

// pickModel settles the model. Precedence: -m flag > the resumed session's
// model > config > the live zero-cost coding choice. Explicit user choices
// never cause a catalog request and a resumed session never changes models
// behind the user's back.
func (a *app) pickModel(ctx context.Context, s *startup) error {
	s.model = s.o.model
	if s.model == "" {
		s.model = s.sess.Model
	}
	if s.model == "" {
		s.model = s.cfg.Model
	}
	if s.model == "" {
		choice := startmodel.Choice{Model: defaultModel, Free: true}
		if a.chooseDefault != nil {
			choice = a.chooseDefault(s.catalog)
		}
		// A first run must not start on a billed model because the catalogue
		// happened to list no free coding one (B12.13). The policy governs the
		// substitution, never the preference: free is preferred either way.
		choice = startmodel.ApplyFreeExhausted(choice, s.cfg.Routing.OnFreeExhausted)
		// A subscription that is signed in and has answered before outranks any
		// gateway model: it is already paid for, and billing metered credit
		// while it sits idle is the plainest waste there is (A33.6). Only a
		// connector that is enabled *and* verified counts — "listed" is a row
		// in the matrix, not a capability.
		// The Ollama connector's "verified" is re-read from the server first
		// (E6): a sign-in can lapse, and a claim recorded last month must not
		// pick this session's default. One POST, only when a server runs.
		a.refreshOllamaConnector(ctx, s.dirs.ConnectorsFile(), s.host)
		if connectors, err := provider.LoadConnectors(s.dirs.ConnectorsFile()); err == nil {
			gateway := choice.Model
			choice = startmodel.PreferSubscription(a.planModels(""), choice, connectors)
			// Remember what the gateway would have answered with. When the
			// subscription runs out mid-run, that is the model there is to fall
			// back to — and it is only a fallback if a subscription was
			// actually chosen over it (A33.7), and the gateway can answer.
			if choice.Model != gateway && s.client != nil {
				s.meteredFallback = gateway
			}
		}
		s.model = choice.Model
		if s.model == "" {
			// `stop` returns no model on purpose. Falling back to the router
			// here would substitute exactly what the policy refused, which is
			// how a setting becomes decoration.
			if choice.Refused {
				return fmt.Errorf("%s", choice.Warning)
			}
			s.model = defaultModel
		}
		if choice.Warning != "" {
			fmt.Fprintf(a.stderr, "warning: %s\n", choice.Warning)
		}
	}
	s.sess.Model = s.model
	return nil
}

// openSessionStores opens what the session writes beside its transcript. None
// of it is a precondition for a turn, so nothing here refuses to start.
func (a *app) openSessionStores(ctx context.Context, s *startup) {
	ckpt, err := checkpoint.Open(s.sess.CkptDir())
	if err != nil {
		// Checkpointing is a convenience, never a precondition for a turn.
		fmt.Fprintf(a.stderr, "warning: checkpoints disabled: %v\n", err)
		ckpt = nil
	}
	s.ckpt = ckpt
	if s.ckpt != nil {
		// The same root the file tools are confined to, so the snapshot and the
		// path jail cannot disagree about what the project is.
		s.ckpt.UseShadow(ctx, s.root)
		if notice := s.ckpt.Notice(); notice != "" {
			fmt.Fprintf(a.stderr, "%s\n", notice)
		}
	}

	// Marks the session live for as long as this process runs it. Advisory,
	// and deliberately not fatal: a platform without file locks still runs
	// sessions, it just cannot report which are running.
	if held, err := session.Hold(s.dirs.Sessions(), s.sess.ID); err == nil {
		a.sessionHold = held
	}

	if s.o.debug {
		a.openSessionDebugLog(s)
	}

	if b, err := bus.New(s.sess.ID, bus.Options{
		SpillPath: filepath.Join(s.dirs.Sessions(), s.sess.ID+".events.ndjson"),
		// One event per streamed token, and the journal used to fsync every one
		// of them: a long answer spent seconds on the disk instead of the
		// screen. The turn boundary and the permission prompts are the places a
		// reconnecting client must not be asked the same question twice, so
		// those still reach the platter, and so does Close. Everything the
		// person actually reads is in the session file either way. Rollback for
		// a suspected loss of durability is one word here: bus.SyncEvery.
		SyncPolicy: bus.SyncOnTurnBoundary,
	}); err == nil {
		s.bus = b
	}
}

func (a *app) openSessionDebugLog(s *startup) {
	path := filepath.Join(s.dirs.Sessions(), s.sess.ID+".debug.log")
	if log, err := openDebugLog(path); err == nil {
		a.debugLog = log
		// The header is the half of a bug report people forget to include.
		// Everything here is a fact about this machine and this run; the
		// scrubber runs over it like every other line.
		info := buildinfo.Get()
		a.debugLog.Printf("kolk %s (%s) %s/%s, go %s", info.Version, info.Commit, info.OS, info.Arch, info.Go)
		if s.client != nil {
			a.debugLog.Printf("base url %s", s.client.BaseURL)
		}
	} else {
		fmt.Fprintf(a.stderr, "warning: --debug could not open %s: %v\n", path, err)
	}
}

// openBackend finds who answers for the model when the client does not: a
// subscription's CLI, or nobody in a local-only session. current is the agent
// once it exists.
func (a *app) openBackend(s *startup, current func() *engine.Agent) (err error) {
	// The vendor conversation handle is noted the moment the backend owns
	// one, and the engine's next save writes it to disk; a failed save only
	// costs the resume, never the turn.
	s.backend, s.model, err = a.planBackend(s.model, s.mode, s.effort, s.sess.ProviderStateName(),
		noteOnCurrentSession(s.sess, current), s.permission)
	if err != nil {
		return err
	}

	// A misspelled slot is silently ignored otherwise, which means paying for
	// the wrong model for as long as it takes someone to notice — on a setting
	// nobody looks at twice, indefinitely.
	if err := engine.ValidateSlots(s.cfg.Slots); err != nil {
		fmt.Fprintf(a.stderr, "config: %v\n", err)
	}
	if s.localOnly && s.backend == nil {
		s.backend = localOnlyBackend{}
	}
	return nil
}

// engineOptions is everything the stages settled, in the engine's words.
// ConnectorName reads the agent's session as it is when asked: /new and /clear
// replace the session (ReplaceSession), so a session captured here would
// answer for one that is gone.
func (a *app) engineOptions(ctx context.Context, s *startup, current func() *engine.Agent) engine.Options {
	freeModels := provider.RankFreeModels(s.catalog)
	if len(freeModels) == 0 {
		freeModels = provider.RankFreeModels(provider.FallbackCatalogSeed())
	}
	return engine.Options{
		Client:     s.client,
		Backend:    s.backend,
		Model:      s.model,
		Mode:       s.mode,
		Effort:     s.effort,
		Permission: s.permission,
		Root:       s.root,
		Folder:     folderIn(s.root),
		// Off unless the saved config says on. The session switch is /sandbox.
		Sandbox: sandboxFromConfig(s.cfg.Sandbox, s.root, s.dirs),
		SubagentCapabilities: engine.SubagentCapabilities{
			Workspace: s.root,
		},
		// Network for each child is decided per task from this policy, not
		// declared here: a research task may reach the web, an edit task may
		// not, and a vendor with no switch is said to have it rather than
		// pretended not to.
		SubagentNetwork: s.cfg.SubagentNetwork,
		Sess:            s.sess,
		Ckpt:            s.ckpt,
		Isolator:        isolatorFor(s.cfg, s.dirs),
		Cooldowns:       engine.OpenCooldowns(s.sess.CooldownsFile(), s.dirs.CooldownsFile()),
		In:              a.in,
		Out:             a.stdout,
		Recorder:        stats.NewStore(s.dirs.Data),
		Tiers:           s.cfg.Tiers,
		Slots:           s.cfg.Slots,
		// Each orchestrated task gets its own vendor process rather than
		// sharing the session's: one backend means one conversation and one
		// mutex, so subagents would serialise and write their briefings into a
		// single transcript.
		SubagentBackend: a.subagentBackend(),
		// What the run may climb down to: a cheaper rung of a vendor the user
		// has actually signed into through kolk.
		RungAvailable: a.rungAvailable(),
		AgentRoster:   a.agentRoster,
		// What to do when the plan behind the session runs out: ask (the
		// default), switch to the metered model below, or stop (A33.7).
		OnSubscriptionLimit: s.cfg.Routing.OnSubscriptionLimit,
		// And what to do when no free model will answer (B12.13).
		OnFreeExhausted: s.cfg.Routing.OnFreeExhausted,
		// A session paused on a limit comes back on its own unless told to wait
		// for /resume; the monitor confirms the lift without spending tokens,
		// and a handover's check is the sign-in it already has (V35.2b).
		ResumePolicy: s.cfg.Continuity.Resume,
		// Tool servers, started on first need (plan 16 §3).
		ExtraTools: extraTools(a.newMCPPool(s.cfg)),
		// The continuity block, aliases folded in (plan 35 §2.4, §2.6).
		ContinuityMode: s.cfg.EffectiveContinuity().Mode,
		Select:         s.cfg.EffectiveContinuity().Select,
		Preferred:      s.cfg.EffectiveContinuity().Preferred,
		Order:          s.cfg.EffectiveContinuity().Order,
		// What could continue the work when the model stops (plan 35 §2.3).
		Candidates:       func() []continuity.Candidate { return a.continuityCandidates(ctx) },
		HandoverSignedIn: a.connectorSignedIn,
		// Which connector a model runs through: the key a limit on it cools,
		// and the sign-in a pause on it is probed through.
		ConnectorName: func(model string) string { return a.connectorIn(current().Session(), model) },
		MeteredModel:  func() string { return s.meteredFallback },
		// The catalogue the session already fetched, so an unset slot can be
		// resolved by what each role needs instead of collapsing to the effort
		// model (A33.4). Already in memory: this costs nothing to pass.
		Catalog: s.catalog,
		// This machine's own opinion of each model, folded once per process
		// and shared with the continuity candidates above: Aggregate decodes
		// the whole usage log, measured at 102 ms on a 20k-record one, so it
		// must never be on a per-plan path.
		ModelRatings:       modelRatings(a.ratingsByModel(s.dirs.Data)),
		MaxRunCostUSD:      s.cfg.MaxRunCostUSD,
		MaxConcurrentTasks: s.cfg.MaxConcurrentTasks,
		Bus:                s.bus,
		PinnedModel:        s.o.model != "",
		FreeModels:         freeModels,
		ContextWindow:      a.contextWindowFor(s.model),
		UserMemoryFile:     s.dirs.MemoryFile(),
	}
}

// wireAgent gives the agent what needs the agent to exist.
func (a *app) wireAgent(s *startup, ag *engine.Agent) {
	// How the session moves to one of the candidates when asked (plan 35
	// §2.5): the surface owns the backends, so it performs the switch.
	ag.Switch = func(ctx context.Context, c continuity.Candidate) (string, error) {
		return a.switchModel(ctx, ag, c.Ref())
	}
	// The user's own Ollama, when one is running, answers for ollama/<model>
	// through the router (E2, E5). Adopted read-only: this session never
	// stops a server it did not start. Discovery costs 230 µs, measured.
	// No discovery seam means no discovery, never a panic: an app built
	// without one simply has no host route.
	// Every configured local endpoint answers for its own name, which is
	// the model-id prefix (plan 37); this machine's Ollama keeps the name
	// it has always had.
	ag.Routes = endpointRoutes(s.cfg)
	if a.localRuntime != nil && (s.host.State != local.HostAbsent || a.localRuntime.Provision != nil) {
		// The same owner supplies chat, pulls, model discovery and status.
		// Closing this route stops only a session-owned runtime.
		ag.Routes[local.SidecarName] = local.NewLazyHostBackend(a.localRuntime)
	}
	// Rules the user already wrote down apply from the first turn. A stored
	// permission that only takes effect after someone opens /permissions is a
	// permission that was not actually stored.
	a.applyRules(ag)

	// What this run actually runs at is what the session remembers: the dial
	// level, and the connector that answers for it — the same state /effort
	// and /model keep current as the run goes on.
	s.sess.SetEffort(ag.Effort)
	s.sess.SetMode(ag.Mode)
	if wrapped, ok := s.backend.(*verifyingBackend); ok {
		s.sess.SetConnector(wrapped.plan.Connector)
	} else {
		s.sess.SetConnector("")
	}
}
