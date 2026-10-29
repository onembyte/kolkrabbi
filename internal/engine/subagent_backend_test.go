package engine

import (
	"context"
	"errors"
	"strings"
	"sync"
	"testing"

	"github.com/onembyte/kolkrabbi/internal/enginetest"
	"github.com/onembyte/kolkrabbi/internal/provider"
)

// openedBackend is a provider a test can watch: it records what it was opened
// for and whether it was closed.
type openedBackend struct {
	model  string
	mu     sync.Mutex
	closed bool
	inner  ChatBackend
}

func (b *openedBackend) StreamChat(ctx context.Context, model string, msgs []provider.Message,
	tools []provider.Tool, onToken func(string)) (provider.Message, provider.Meta, error) {
	return b.inner.StreamChat(ctx, model, msgs, tools, onToken)
}

func (b *openedBackend) Close() error {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.closed = true
	return nil
}

func (b *openedBackend) wasClosed() bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.closed
}

// A subagent that shares the parent's backend shares its vendor conversation
// and its mutex: several tasks would serialise on one process and write their
// briefings into one transcript. Each gets its own.
func TestEachSubagentTalksToItsOwnProvider(t *testing.T) {
	t.Parallel()
	srv := enginetest.New(
		enginetest.Step{Text: "one"}, enginetest.Step{Text: "two"},
		enginetest.Step{Text: "three"}, enginetest.Step{Text: "four"},
	)
	defer srv.Close()
	agent, _, _, _ := newTestAgentInternal(t, srv, ModeAgent)

	var mu sync.Mutex
	var opened []*openedBackend
	agent.Root = t.TempDir()
	agent.SubagentBackend = func(_ context.Context, model, _, _ string, _ SubagentCapabilities) (ChatBackend, error) {
		mu.Lock()
		defer mu.Unlock()
		backend := &openedBackend{model: model, inner: agent.sessionBackend()}
		opened = append(opened, backend)
		return backend, nil
	}

	_, err := agent.runTasks(context.Background(), "two things", []Task{
		{Title: "a", Kind: KindResearch}, {Title: "b", Kind: KindResearch},
	})
	if err != nil {
		t.Fatalf("runTasks: %v", err)
	}

	mu.Lock()
	defer mu.Unlock()
	if len(opened) != 2 {
		t.Fatalf("opened %d backends, want one per task", len(opened))
	}
	if opened[0] == opened[1] {
		t.Error("both subagents were handed the same provider")
	}
}

func TestCapabilityAwareSubagentBackendReceivesTheDeclaredEnvelope(t *testing.T) {
	t.Parallel()
	workspace := t.TempDir()
	additional := t.TempDir()
	var got SubagentCapabilities
	agent := &Agent{Options: Options{
		Root: workspace,
		SubagentCapabilities: SubagentCapabilities{
			AdditionalDirs: []string{additional},
		},
		SubagentNetwork: SubagentNetworkOn,
		SubagentBackend: func(_ context.Context, _ string, _ string, _ string, capabilities SubagentCapabilities) (ChatBackend, error) {
			got = capabilities
			return notACloser{}, nil
		},
	}}

	backend, release, err := agent.openSubagentBackend(context.Background(), "model", EffortMedium, KindEdit, "", "")
	if err != nil {
		t.Fatal(err)
	}
	release()
	if backend == nil {
		t.Fatal("capability-aware factory returned no backend")
	}
	if got.Workspace != workspace {
		t.Fatalf("workspace = %q, want %q", got.Workspace, workspace)
	}
	if len(got.AdditionalDirs) != 1 || got.AdditionalDirs[0] != additional {
		t.Fatalf("additional directories = %q, want %q", got.AdditionalDirs, additional)
	}
	if !got.NetworkAccess {
		t.Fatal("declared network capability was not passed to the child factory")
	}
}

func TestCapabilityAwareSubagentBackendRejectsAnUnverifiedWorkspace(t *testing.T) {
	t.Parallel()
	called := false
	// Deliberately no Root: this is the case the guard exists for.
	agent := &Agent{Options: Options{
		SubagentBackend: func(context.Context, string, string, string, SubagentCapabilities) (ChatBackend, error) {
			called = true
			return notACloser{}, nil
		},
	}}
	if _, release, err := agent.openSubagentBackend(context.Background(), "model", EffortMedium, KindEdit, "", ""); err == nil {
		release()
		t.Fatal("capability-aware factory ran without a verified workspace")
	}
	if called {
		t.Fatal("capability-aware factory was called before workspace validation")
	}
}

// A provider owns a child process, and nothing else will release it.
func TestASubagentBackendIsClosedOnEveryPathOutOfATask(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name string
		step enginetest.Step
	}{
		{"success", enginetest.Step{Text: "done"}},
		{"failure", enginetest.Step{StatusCode: 500, ErrorBody: "boom"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			srv := enginetest.New(tc.step)
			defer srv.Close()
			agent, _, _, _ := newTestAgentInternal(t, srv, ModeAgent)

			var opened *openedBackend
			agent.Root = t.TempDir()
			agent.SubagentBackend = func(_ context.Context, model, _, _ string, _ SubagentCapabilities) (ChatBackend, error) {
				opened = &openedBackend{model: model, inner: agent.sessionBackend()}
				return opened, nil
			}
			_, _ = agent.runTasks(context.Background(), "one thing", []Task{{Title: "a", Kind: KindResearch}})

			if opened == nil {
				t.Fatal("no backend was opened")
			}
			if !opened.wasClosed() {
				t.Error("the subagent's provider was left open; it owns a child process")
			}
		})
	}
}

// A subagent runs one supervised vendor call. It is never the session's own
// mode, because agent mode on a child would ask the vendor to orchestrate.
func TestASubagentIsAlwaysOpenedInCodeMode(t *testing.T) {
	t.Parallel()
	srv := enginetest.New(enginetest.Step{Text: "done"})
	defer srv.Close()
	agent, _, _, _ := newTestAgentInternal(t, srv, ModeAgent)

	var gotMode string
	agent.Root = t.TempDir()
	agent.SubagentBackend = func(_ context.Context, model, mode, _ string, _ SubagentCapabilities) (ChatBackend, error) {
		gotMode = mode
		return &openedBackend{model: model, inner: agent.sessionBackend()}, nil
	}
	_, _ = agent.runTasks(context.Background(), "one thing", []Task{{Title: "a", Kind: KindResearch}})

	if gotMode != ModeCode {
		t.Errorf("subagent opened in %q mode, want code", gotMode)
	}
}

// With no port configured, everything works exactly as it did: every task
// shares the session's backend.
func TestWithoutThePortEverySubagentSharesTheSessionBackend(t *testing.T) {
	t.Parallel()
	srv := enginetest.New(enginetest.Step{Text: "one"}, enginetest.Step{Text: "two"})
	defer srv.Close()
	agent, _, _, _ := newTestAgentInternal(t, srv, ModeAgent)
	agent.Root = t.TempDir()
	agent.SubagentBackend = nil

	outcomes, err := agent.runTasks(context.Background(), "two things", []Task{
		{Title: "a", Kind: KindResearch}, {Title: "b", Kind: KindResearch},
	})
	if err != nil {
		t.Fatalf("runTasks: %v", err)
	}
	if len(outcomes) != 2 {
		t.Fatalf("outcomes = %d, want 2", len(outcomes))
	}
}

// A provider that will not open must fail the task, not the run, and must not
// be reported as a success.
func TestATaskWhoseProviderWillNotOpenFails(t *testing.T) {
	t.Parallel()
	srv := enginetest.New(enginetest.Step{Text: "unused"})
	defer srv.Close()
	agent, _, _, _ := newTestAgentInternal(t, srv, ModeAgent)
	agent.Root = t.TempDir()
	agent.SubagentBackend = func(context.Context, string, string, string, SubagentCapabilities) (ChatBackend, error) {
		return nil, errors.New("no such provider")
	}
	outcomes, err := agent.runTasks(context.Background(), "one thing", []Task{{Title: "a", Kind: KindResearch}})
	if err != nil {
		t.Fatalf("one unopenable provider threw the whole run away: %v", err)
	}
	if len(outcomes) != 1 || outcomes[0].Status != statusFailed {
		t.Errorf("outcome = %+v, want a failure", outcomes)
	}
}

// The graft the judges asked for. streamChat rewrites `model` in its own loop —
// free-model rotation and the metered fallback both do — and a provider opened
// for one model must not be handed another. A claude process asked for a
// gateway id burns the turn to discover it.
func TestAPinnedProviderIsDroppedOnceTheModelMoves(t *testing.T) {
	t.Parallel()
	pinned := pinnedBackend{backend: &openedBackend{}, model: "claude-sonnet"}

	if got := pinned.forModel("claude-sonnet"); got == nil {
		t.Error("the provider was dropped for the model it was opened for")
	}
	for _, moved := range []string{"claude-haiku", "openrouter/free", ""} {
		if got := pinned.forModel(moved); got != nil {
			t.Errorf("a provider opened for claude-sonnet was handed %q", moved)
		}
	}
}

// An empty pin is what every non-subagent call passes, and it must never
// shadow the route.
func TestAnEmptyPinNeverShadowsTheRoute(t *testing.T) {
	t.Parallel()
	var empty pinnedBackend
	for _, model := range []string{"claude-sonnet", "", "anything"} {
		if got := empty.forModel(model); got != nil {
			t.Errorf("an empty pin answered for %q", model)
		}
	}
}

// Releasing is safe to call whatever happened, because the caller defers it
// before it can know which case it got.
func TestReleasingASubagentProviderIsAlwaysSafe(t *testing.T) {
	t.Parallel()
	agent := &Agent{}

	// No port at all.
	backend, release, err := agent.openSubagentBackend(context.Background(), "m", EffortMedium, KindEdit, "", "")
	if err != nil || backend != nil {
		t.Fatalf("no port gave backend=%v err=%v, want both nil", backend, err)
	}
	release()

	// A backend that is not a Closer.
	agent.Root = t.TempDir()
	agent.SubagentBackend = func(context.Context, string, string, string, SubagentCapabilities) (ChatBackend, error) {
		return notACloser{}, nil
	}
	if _, release, err = agent.openSubagentBackend(context.Background(), "m", EffortMedium, KindEdit, "", ""); err != nil {
		t.Fatalf("open: %v", err)
	}
	release()

	// A failed open.
	agent.SubagentBackend = func(context.Context, string, string, string, SubagentCapabilities) (ChatBackend, error) {
		return nil, errors.New("nope")
	}
	if _, release, err = agent.openSubagentBackend(context.Background(), "m", EffortMedium, KindEdit, "", ""); err == nil {
		t.Error("a failed open reported success")
	}
	release()
}

type notACloser struct{}

func (notACloser) StreamChat(context.Context, string, []provider.Message, []provider.Tool,
	func(string)) (provider.Message, provider.Meta, error) {
	return provider.Message{}, provider.Meta{}, nil
}

// One decision, three inputs. The briefing, the status line, and the vendor
// flag are all written from this answer, so it is the only place a child's
// network access is decided.
func TestSubagentNetworkFollowsPolicyKindAndVendorSwitch(t *testing.T) {
	t.Parallel()
	cases := []struct {
		policy string
		kind   Kind
		model  string
		want   bool
		why    string
	}{
		{"", KindEdit, "gpt-5.6-luna", false, "auto withholds network from an edit task on a switchable vendor"},
		{"", KindTest, "gpt-5.6-luna", false, "auto withholds network from a test task"},
		{"", KindExplain, "gpt-5.6-luna", false, "auto withholds network from an explain task"},
		{"", KindUnknown, "gpt-5.6-luna", false, "auto withholds network from an unlabelled task"},
		{"", KindResearch, "gpt-5.6-luna", true, "auto gives network to research"},
		{"", KindEdit, "claude-haiku", true, "auto declares network on a vendor with no switch"},
		{"", KindEdit, "anthropic/claude-sonnet-4", true, "the ladder recognises every spelling of the vendor"},
		{"", KindEdit, "mock/model", false, "an unranked model is treated as switchable"},
		{SubagentNetworkOn, KindEdit, "gpt-5.6-luna", true, "on is on"},
		{SubagentNetworkOff, KindResearch, "gpt-5.6-luna", false, "off is off, even for research"},
		{SubagentNetworkOff, KindResearch, "claude-haiku", false, "off is strict: the switchless vendor is asked for what it cannot do, and refuses downstream"},
		{"garbage", KindEdit, "gpt-5.6-luna", false, "an unknown policy falls back to auto"},
	}
	for _, tc := range cases {
		agent := &Agent{Options: Options{SubagentNetwork: tc.policy}}
		if got := agent.subagentNetwork(tc.kind, tc.model); got != tc.want {
			t.Errorf("policy %q kind %q model %q: network = %v, want %v (%s)", tc.policy, tc.kind, tc.model, got, tc.want, tc.why)
		}
	}
}

// The envelope the factory receives is the one the task's kind earned, and
// the summary written next to it agrees.
func TestBackgroundTaskKindsRunWithoutNetwork(t *testing.T) {
	t.Parallel()
	workspace := t.TempDir()
	var got []SubagentCapabilities
	agent := &Agent{Options: Options{
		Root: workspace,
		SubagentBackend: func(_ context.Context, _ string, _ string, _ string, capabilities SubagentCapabilities) (ChatBackend, error) {
			got = append(got, capabilities)
			return notACloser{}, nil
		},
	}}
	for _, kind := range []Kind{KindEdit, KindResearch} {
		_, release, err := agent.openSubagentBackend(context.Background(), "gpt-5.6-luna", EffortMedium, kind, "", "")
		if err != nil {
			t.Fatal(err)
		}
		release()
	}
	if len(got) != 2 || got[0].NetworkAccess || !got[1].NetworkAccess {
		t.Fatalf("envelopes = %+v, want edit without network and research with it", got)
	}
	if summary := subagentCapabilitySummary(got[0]); !strings.Contains(summary, "network=disabled") {
		t.Fatalf("edit summary = %q, want network=disabled", summary)
	}
	if summary := subagentCapabilitySummary(got[1]); !strings.Contains(summary, "network=enabled") {
		t.Fatalf("research summary = %q, want network=enabled", summary)
	}
}

// The envelope carries the agent's tier at open time, read from the agent —
// not declared by the host — so a child opened after /full-auto sees it and
// there is no second copy to drift. The host maps it onto the vendor's own
// bypass; what it must never do is invent the tier.
func TestSubagentEnvelopeCarriesTheAgentsPermissionTier(t *testing.T) {
	t.Parallel()
	agent := &Agent{Options: Options{Root: t.TempDir(), Permission: PermissionFullAuto}}
	if got := agent.subagentCapabilities(KindEdit, "claude-sonnet", "", "").Permission; got != PermissionFullAuto {
		t.Fatalf("envelope tier = %q, want the agent's %q", got, PermissionFullAuto)
	}
	agent.Permission = PermissionAsk
	if got := agent.subagentCapabilities(KindEdit, "claude-sonnet", "", "").Permission; got != PermissionAsk {
		t.Fatalf("envelope tier = %q after the tier changed, want %q", got, PermissionAsk)
	}
}
