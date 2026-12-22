package cli

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/onembyte/kolkrabbi/internal/local"
	"github.com/onembyte/kolkrabbi/internal/provider"
	"github.com/onembyte/kolkrabbi/internal/provider/agentcli"
)

// The port contract, enforced: a connector without a lister cannot exist.
// Every plan kolk can name resolves to a lister, and every lister either
// answers or says why it cannot — never nil, never an empty success.
func TestEveryConnectorCanListItsModels(t *testing.T) {
	t.Parallel()
	gateway := []provider.ModelInfo{
		{ID: "anthropic/claude-fable-5", Name: "Claude Fable 5", ContextLength: 1000000},
		{ID: "google/gemini-2.5-pro", Name: "Gemini 2.5 Pro", ContextLength: 1000000},
		{ID: "x-ai/grok-5", Name: "Grok 5", ContextLength: 256000},
		{ID: "perplexity/sonar-pro", Name: "Sonar Pro", ContextLength: 200000},
		{ID: "mistralai/mistral-large", Name: "Mistral Large", ContextLength: 128000},
		{ID: "deepseek/deepseek-r1", Name: "DeepSeek R1", ContextLength: 128000},
		{ID: "qwen/qwen3-coder", Name: "Qwen3 Coder", ContextLength: 256000},
		{ID: "cohere/command-a", Name: "Command A", ContextLength: 256000},
	}
	seen := map[string]bool{}
	for _, plan := range provider.Plans("") {
		if seen[plan.Connector] {
			continue
		}
		seen[plan.Connector] = true
		lister := modelListerFor(plan.Connector, gateway)
		if lister == nil {
			t.Errorf("connector %q (%s) has no model lister; a vendor without one cannot be registered", plan.Connector, plan.Name)
			continue
		}
		switch l := lister.(type) {
		case provider.NotListable:
			if l.Reason == "" {
				t.Errorf("connector %q is NotListable without a reason", plan.Connector)
			}
		case provider.GatewayPreviewLister, agentcli.ClaudePreviewLister:
			catalog, err := l.Discover(context.Background())
			if err != nil {
				t.Errorf("connector %q gateway preview: %v", plan.Connector, err)
				continue
			}
			for _, model := range catalog.Models {
				if model.Status != provider.StatusUnverified {
					t.Errorf("connector %q previewed %s as %q, want unverified before any turn", plan.Connector, model.ID, model.Status)
				}
			}
		}
	}
	if modelListerFor("no-such-vendor", gateway) != nil {
		t.Fatal("an unknown connector produced a lister")
	}
}

func TestClaudePreviewCarriesTheVendorEffortSet(t *testing.T) {
	t.Parallel()
	gateway := []provider.ModelInfo{{ID: "anthropic/claude-sonnet-5", Name: "Claude Sonnet 5", ContextLength: 1000000}}
	catalog, err := modelListerFor("claude", gateway).Discover(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(catalog.Models) != 2 || catalog.Models[0].ID != "claude-sonnet" || strings.Join(catalog.Models[0].Efforts, ",") != "low,medium,high,xhigh,max" || catalog.Models[0].ExactIDs[0] != "anthropic/claude-sonnet-5" {
		t.Fatalf("claude preview = %+v, want the family row with the CLI's five efforts and the exact gateway id", catalog.Models)
	}
	if exact, ok := catalog.Find("claude-sonnet-5"); !ok || exact.Status != provider.StatusUnverified {
		t.Fatalf("pinned version not previewed separately: %+v", catalog.Models)
	}
}

func TestOllamaListerAsksTheCloudCatalogAndReportsFailure(t *testing.T) {
	t.Parallel()
	lister := ollamaCloudLister{list: func(context.Context) ([]local.CloudCatalogModel, error) {
		return []local.CloudCatalogModel{{Name: "qwen3-coder:480b-cloud", Parameters: "480B"}}, nil
	}}
	catalog, err := lister.Discover(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(catalog.Models) != 1 || catalog.Models[0].ID != "qwen3-coder:480b-cloud" || catalog.Models[0].Status != provider.StatusListed {
		t.Fatalf("ollama catalog = %+v", catalog.Models)
	}
	down := ollamaCloudLister{list: func(context.Context) ([]local.CloudCatalogModel, error) { return nil, errors.New("dial tcp: timeout") }}
	if _, err := down.Discover(context.Background()); err == nil || !strings.Contains(err.Error(), "timeout") {
		t.Fatalf("unreachable cloud catalog = %v, want the reason", err)
	}
}

type fakeVendorLister struct {
	catalog provider.VendorCatalog
	err     error
	calls   *int
}

func (f fakeVendorLister) Discover(context.Context) (provider.VendorCatalog, error) {
	if f.calls != nil {
		*f.calls++
	}
	return f.catalog, f.err
}

type listerFunc func(context.Context) (provider.VendorCatalog, error)

func (f listerFunc) Discover(ctx context.Context) (provider.VendorCatalog, error) { return f(ctx) }

func fakeRegistry(calls map[string]*int, catalogs map[string]provider.VendorCatalog, errs map[string]error) func(string, []provider.ModelInfo) provider.ModelLister {
	return func(connector string, _ []provider.ModelInfo) provider.ModelLister {
		if calls[connector] == nil {
			calls[connector] = new(int)
		}
		return fakeVendorLister{catalog: catalogs[connector], err: errs[connector], calls: calls[connector]}
	}
}

// Every start maps every signed-in vendor, behind the prompt, and the model
// commands read the result. A vendor not signed in is not asked — and neither
// is one that answered inside the freshness window, which is what makes a warm
// start spawn no vendor process at all (OPTIMIZATION_PLAN.md O8).
func TestStartupDiscoversEveryEnabledConnectorOnceUntilStale(t *testing.T) {
	t.Parallel()
	dirs := isolateConnectorState(t)
	signInAs(t, dirs, "anthropic", "Claude Max", "claude")
	signInAs(t, dirs, "openai", "ChatGPT Plus", "codex")
	// Recorded but disabled: signed out, or never confirmed. Not asked.
	if err := provider.SaveConnector(context.Background(), dirs.ConnectorsFile(), provider.Connector{
		Provider: "google", Plan: "Google AI Pro", Name: "gemini", LoginOwner: "provider-cli", Enabled: false,
	}); err != nil {
		t.Fatal(err)
	}
	a, _, _ := newTestApp(t, "")
	a.dirs = dirs
	calls := map[string]*int{}
	a.modelLister = fakeRegistry(calls, map[string]provider.VendorCatalog{
		"claude": {Vendor: "claude", Source: "gateway preview", VendorVersion: "2.1.258", Models: []provider.DiscoveredModel{{ID: "claude-fable", Rank: 1, Status: provider.StatusUnverified}}},
		"codex":  {Vendor: "codex", Source: "codex debug models", VendorVersion: "0.149.1", Models: []provider.DiscoveredModel{{ID: "gpt-5.6-sol", Rank: 1, Status: provider.StatusListed}}},
	}, nil)

	a.refreshVendorCatalogsInBackground(context.Background(), nil, nil)
	a.background.Wait()

	store, err := provider.LoadVendorCatalogs(dirs.VendorCatalogFile())
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := store.Vendors["codex"].Find("gpt-5.6-sol"); !ok {
		t.Fatalf("codex was not mapped at startup: %+v", store.Vendors)
	}
	if _, ok := store.Vendors["claude"].Find("claude-fable"); !ok {
		t.Fatalf("claude was not mapped at startup: %+v", store.Vendors)
	}
	if calls["gemini"] != nil || calls["ollama"] != nil {
		t.Fatalf("a vendor not signed in was asked: %v", calls)
	}
	if *calls["codex"] != 1 || *calls["claude"] != 1 {
		t.Fatalf("each vendor is asked once per start: %v", calls)
	}

	// The next start, inside the window: nothing is spawned, and the file is
	// not even touched.
	before, err := os.Stat(dirs.VendorCatalogFile())
	if err != nil {
		t.Fatal(err)
	}
	a.refreshVendorCatalogsInBackground(context.Background(), nil, nil)
	a.background.Wait()
	if *calls["codex"] != 1 || *calls["claude"] != 1 {
		t.Fatalf("a warm start spawned a vendor process: %v", calls)
	}
	after, err := os.Stat(dirs.VendorCatalogFile())
	if err != nil {
		t.Fatal(err)
	}
	if !after.ModTime().Equal(before.ModTime()) {
		t.Fatalf("vendor-models.json was rewritten by a warm start: %v → %v", before.ModTime(), after.ModTime())
	}

	// And once the window has passed, every vendor is asked again.
	a.now = func() time.Time { return time.Now().Add(vendorCatalogTTL + time.Minute) }
	a.refreshVendorCatalogsInBackground(context.Background(), nil, nil)
	a.background.Wait()
	if *calls["codex"] != 2 || *calls["claude"] != 2 {
		t.Fatalf("a stale catalog was not refreshed: %v", calls)
	}
}

// A login, and `kolk models --refresh`, ask whatever the window says: they are
// a person saying "now".
func TestALoginAsksTheVendorEvenInsideTheFreshnessWindow(t *testing.T) {
	t.Parallel()
	dirs := isolateConnectorState(t)
	signInAs(t, dirs, "openai", "ChatGPT Plus", "codex")
	a, _, _ := newTestApp(t, "")
	a.dirs = dirs
	calls := map[string]*int{}
	a.modelLister = fakeRegistry(calls, map[string]provider.VendorCatalog{
		"codex": {Vendor: "codex", Source: "codex debug models", VendorVersion: "0.149.1", Models: []provider.DiscoveredModel{{ID: "gpt-5.6-sol", Rank: 1, Status: provider.StatusListed}}},
	}, nil)

	a.refreshVendorCatalogsInBackground(context.Background(), nil, nil)
	a.background.Wait()
	a.reportVendorDiscovery(context.Background(), "codex")

	if *calls["codex"] != 2 {
		t.Fatalf("codex was asked %d times; a login must not be skipped by the window", *calls["codex"])
	}
}

// A vendor catalog that did not change is not rewritten. Before O8 every turn
// that re-verified its own model rewrote this file.
func TestAnUnchangedVendorCatalogIsNotRewritten(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	path := filepath.Join(dir, "vendor-models.json")
	store := provider.VendorCatalogs{Vendors: map[string]provider.VendorCatalog{
		"codex": {Vendor: "codex", Source: "codex debug models", FetchedAt: time.Now(),
			Models: []provider.DiscoveredModel{{ID: "gpt-5.6-sol", Status: provider.StatusVerified}}},
	}}
	if err := provider.SaveVendorCatalogs(path, store); err != nil {
		t.Fatal(err)
	}
	before, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := provider.SaveVendorCatalogs(path, store); err != nil {
		t.Fatal(err)
	}
	after, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if !after.ModTime().Equal(before.ModTime()) {
		t.Fatalf("an identical catalog was rewritten: %v → %v", before.ModTime(), after.ModTime())
	}

	// A real change still lands.
	store.Verify("codex", "gpt-5.7", "gpt-5.7-exact", time.Now())
	if err := provider.SaveVendorCatalogs(path, store); err != nil {
		t.Fatal(err)
	}
	reloaded, err := provider.LoadVendorCatalogs(path)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := reloaded.Vendors["codex"].Find("gpt-5.7"); !ok {
		t.Fatal("a changed catalog was not written")
	}
}

// Discovery stands aside while a turn is streaming: the person is waiting on
// tokens, and a vendor process is felt.
func TestDiscoveryWaitsWhileATurnIsStreaming(t *testing.T) {
	dirs := isolateConnectorState(t)
	signInAs(t, dirs, "openai", "ChatGPT Plus", "codex")
	a, _, _ := newTestApp(t, "")
	a.dirs = dirs
	calls := map[string]*int{}
	a.modelLister = fakeRegistry(calls, map[string]provider.VendorCatalog{
		"codex": {Vendor: "codex", Source: "codex debug models", Models: []provider.DiscoveredModel{{ID: "gpt-5.6-sol", Status: provider.StatusListed}}},
	}, nil)

	var streaming atomic.Bool
	streaming.Store(true)
	a.refreshVendorCatalogsInBackground(context.Background(), nil, streaming.Load)

	// While the turn holds the machine, nothing is spawned.
	time.Sleep(3 * vendorDiscoveryYieldPoll)
	if calls["codex"] != nil && *calls["codex"] != 0 {
		t.Fatalf("a vendor was spawned during a turn: %v", calls)
	}
	streaming.Store(false)
	a.background.Wait()
	if calls["codex"] == nil || *calls["codex"] != 1 {
		t.Fatalf("discovery never ran after the turn ended: %v", calls)
	}
}

// A run that ends while a turn is still streaming abandons the discovery
// rather than holding exit open for it.
func TestDiscoveryWaitingOnATurnStopsWhenTheRunEnds(t *testing.T) {
	t.Parallel()
	dirs := isolateConnectorState(t)
	signInAs(t, dirs, "openai", "ChatGPT Plus", "codex")
	a, _, _ := newTestApp(t, "")
	a.dirs = dirs
	calls := map[string]*int{}
	a.modelLister = fakeRegistry(calls, map[string]provider.VendorCatalog{
		"codex": {Vendor: "codex", Source: "codex debug models", Models: []provider.DiscoveredModel{{ID: "gpt-5.6-sol", Status: provider.StatusListed}}},
	}, nil)

	a.refreshVendorCatalogsInBackground(context.Background(), nil, func() bool { return true })
	done := make(chan struct{})
	go func() {
		a.joinBackground()
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("exit waited on a discovery that was waiting on a turn")
	}
	if calls["codex"] != nil && *calls["codex"] != 0 {
		t.Fatalf("a vendor was spawned after the run ended: %v", calls)
	}
}

// Every login maps that connector in front of the user and says what it
// found; a vendor that will not answer is reported with the reason and keeps
// its last catalog.
func TestLoginDiscoversThatConnectorAndSaysWhatItFound(t *testing.T) {
	t.Parallel()
	dirs := isolateConnectorState(t)
	signInAs(t, dirs, "openai", "ChatGPT Plus", "codex")
	signInAs(t, dirs, "anthropic", "Claude Max", "claude")
	a, out, _ := newTestApp(t, "")
	a.dirs = dirs
	calls := map[string]*int{}
	a.modelLister = fakeRegistry(calls, map[string]provider.VendorCatalog{
		"codex": {Vendor: "codex", Source: "codex debug models", VendorVersion: "0.149.1", Models: []provider.DiscoveredModel{
			{ID: "gpt-5.6-sol", Rank: 1, Status: provider.StatusListed}, {ID: "gpt-5.4", Rank: 16, Hidden: true, Status: provider.StatusListed},
		}},
	}, nil)

	a.reportVendorDiscovery(context.Background(), "codex")
	got := out.String()
	for _, want := range []string{"codex 0.149.1", "1 models listed by codex debug models", "gpt-5.6-sol", "`/models`"} {
		if !strings.Contains(got, want) {
			t.Fatalf("login report = %q, want %q", got, want)
		}
	}
	if strings.Contains(got, "gpt-5.4") {
		t.Fatalf("login report named a hidden model: %q", got)
	}
	if calls["claude"] != nil {
		t.Fatal("a login for codex asked claude")
	}

	out.Reset()
	a.modelLister = fakeRegistry(calls, nil, map[string]error{"codex": errors.New("`codex debug models` failed: not logged in")})
	a.reportVendorDiscovery(context.Background(), "codex")
	if !strings.Contains(out.String(), "could not be listed") || !strings.Contains(out.String(), "not logged in") {
		t.Fatalf("a failing vendor was not reported with its reason: %q", out.String())
	}
	store, _ := provider.LoadVendorCatalogs(dirs.VendorCatalogFile())
	if _, ok := store.Vendors["codex"].Find("gpt-5.6-sol"); !ok {
		t.Fatal("a failed discovery blanked the last catalog")
	}
}

// A model verified under one vendor version is not proved under the next.
func TestAVendorVersionChangeForgetsWhatATurnHadVerified(t *testing.T) {
	t.Parallel()
	dirs := isolateConnectorState(t)
	signInAs(t, dirs, "openai", "ChatGPT Plus", "codex")
	a, out, _ := newTestApp(t, "")
	a.dirs = dirs
	var store provider.VendorCatalogs
	store.Replace(provider.VendorCatalog{Vendor: "codex", VendorVersion: "0.149.1", Models: []provider.DiscoveredModel{{ID: "gpt-5.6-sol", Status: provider.StatusListed}}})
	store.Verify("codex", "gpt-5.6-sol", "gpt-5.6-sol", time.Now())
	if err := provider.SaveVendorCatalogs(dirs.VendorCatalogFile(), store); err != nil {
		t.Fatal(err)
	}

	a.modelLister = fakeRegistry(map[string]*int{}, map[string]provider.VendorCatalog{
		"codex": {Vendor: "codex", Source: "codex debug models", VendorVersion: "0.150.0", Models: []provider.DiscoveredModel{{ID: "gpt-5.6-sol", Rank: 1, Status: provider.StatusListed}}},
	}, nil)
	a.reportVendorDiscovery(context.Background(), "codex")
	if !strings.Contains(out.String(), "version changed") {
		t.Fatalf("report = %q, want the version change named", out.String())
	}
	store, _ = provider.LoadVendorCatalogs(dirs.VendorCatalogFile())
	sol, _ := store.Vendors["codex"].Find("gpt-5.6-sol")
	if sol.Status != provider.StatusListed {
		t.Fatalf("after a version change: %+v, want listed, not still verified", sol)
	}

	// Same version: the turn's proof carries forward.
	a.modelLister = fakeRegistry(map[string]*int{}, map[string]provider.VendorCatalog{
		"codex": {Vendor: "codex", VendorVersion: "0.150.0", Models: []provider.DiscoveredModel{{ID: "gpt-5.6-sol", Status: provider.StatusListed}}},
	}, nil)
	store.Verify("codex", "gpt-5.6-sol", "", time.Now())
	_ = provider.SaveVendorCatalogs(dirs.VendorCatalogFile(), store)
	a.reportVendorDiscovery(context.Background(), "codex")
	store, _ = provider.LoadVendorCatalogs(dirs.VendorCatalogFile())
	if sol, _ := store.Vendors["codex"].Find("gpt-5.6-sol"); sol.Status != provider.StatusVerified {
		t.Fatalf("same version re-discovery lost the turn's proof: %+v", sol)
	}
}

// The login path itself: after the connector is recorded, the vendor is
// mapped before the command returns, and the user sees what it found.
func TestPlanLoginRunsTheVendorMappingBeforeReturning(t *testing.T) {
	t.Parallel()
	dirs := isolateConnectorState(t)
	a, out, _ := newTestApp(t, "")
	a.dirs = dirs
	a.modelLister = fakeRegistry(map[string]*int{}, map[string]provider.VendorCatalog{
		"codex": {Vendor: "codex", Source: "codex debug models", VendorVersion: "0.149.1", Models: []provider.DiscoveredModel{{ID: "gpt-5.6-sol", Rank: 1, Status: provider.StatusListed}}},
	}, nil)
	selected := provider.Plan{Provider: "openai", Name: "ChatGPT Plus", Connector: "codex", Auth: "provider CLI", Billing: "subscription", Sandbox: true}
	noLogin := func(context.Context, string, []string) error { return nil }

	if err := a.runConnectorLoginWith(context.Background(), dirs.ConnectorsFile(), selected, noLogin); err != nil {
		t.Fatal(err)
	}
	got := out.String()
	if !strings.Contains(got, "ChatGPT Plus recorded") {
		t.Fatalf("login output = %q", got)
	}
	if !strings.Contains(got, "codex 0.149.1: 1 models listed by codex debug models: gpt-5.6-sol") {
		t.Fatalf("login did not map the vendor before returning:\n%s", got)
	}
	store, err := provider.LoadVendorCatalogs(dirs.VendorCatalogFile())
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := store.Vendors["codex"].Find("gpt-5.6-sol"); !ok {
		t.Fatalf("login left no vendor catalog: %+v", store.Vendors)
	}
}

// Availability as the vendor states it. Once codex has been asked, the ladder's
// gpt-5.6-pro is not a rung the roster may descend to, and the vendor's
// gpt-5.5 is spawnable although kolk's seed never heard of it; a vendor not
// yet asked answers from the seed.
func TestRungAvailabilityFollowsTheVendorCatalog(t *testing.T) {
	t.Parallel()
	dirs := isolateConnectorState(t)
	signInAs(t, dirs, "openai", "ChatGPT Plus", "codex")
	signInAs(t, dirs, "anthropic", "Claude Max", "claude")
	a, _, _ := newTestApp(t, "")
	a.dirs = dirs

	before := a.rungAvailable()
	if !before("codex", "gpt-5.6-pro") || before("codex", "gpt-5.5") {
		t.Fatal("before discovery the seed must answer: gpt-5.6-pro yes, gpt-5.5 no")
	}

	var store provider.VendorCatalogs
	store.Replace(provider.VendorCatalog{Vendor: "codex", VendorVersion: "0.149.1", Models: []provider.DiscoveredModel{
		{ID: "gpt-5.6-sol", Rank: 1, Status: provider.StatusListed}, {ID: "gpt-5.5", Rank: 7, Status: provider.StatusListed},
	}})
	if err := provider.SaveVendorCatalogs(dirs.VendorCatalogFile(), store); err != nil {
		t.Fatal(err)
	}
	after := a.rungAvailable()
	if after("codex", "gpt-5.6-pro") {
		t.Fatal("gpt-5.6-pro is still a rung after the vendor stopped listing it")
	}
	if !after("codex", "gpt-5.5") || !after("codex", "gpt-5.6-sol") {
		t.Fatal("a model the vendor lists is not available")
	}
	if !after("claude", "claude-haiku") {
		t.Fatal("a vendor not yet asked stopped answering from its seed")
	}

	// A gone model named at the prompt is refused with what happened to it.
	manifest, _ := provider.LoadConnectors(dirs.ConnectorsFile())
	_, err := a.resolvePlanModel("gpt-5.6-pro", manifest)
	if !errors.Is(err, provider.ErrModelGone) {
		t.Fatalf("selecting a gone model = %v, want ErrModelGone", err)
	}
	if got, err := a.resolvePlanModel("gpt-5.5", manifest); err != nil || got.Model != "gpt-5.5" {
		t.Fatalf("selecting a discovered model = %+v, %v", got, err)
	}
	// V34.4a: a discovered model carries no tier, so /pmodels lists it on the
	// connector's tiers only once a turn has verified it; before that it is
	// reachable by name (above) and a row nowhere.
	if strings.Contains(fmt.Sprint(a.planModels("gpt-5.5")), "gpt-5.5") {
		t.Fatal("pmodels lists a discovered model on tiers before any turn verified it")
	}
	store.Verify("codex", "gpt-5.5", "gpt-5.5", time.Now())
	if err := provider.SaveVendorCatalogs(dirs.VendorCatalogFile(), store); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(fmt.Sprint(a.planModels("gpt-5.5")), "gpt-5.5") {
		t.Fatal("pmodels does not carry the discovered model once a turn verified it")
	}
}

// A vendor verifies only models it lists. Live on 2026-09-02 a gateway model
// was routed to the session's Claude child, which answered on the model it
// was spawned with, and the outcome recorder wrote it into the Claude catalog
// as verified with another model's exact id. The recorder now refuses the
// row and says so once; a listed rung still verifies.
func TestAVendorVerifiesOnlyModelsItLists(t *testing.T) {
	t.Parallel()
	dirs := isolateConnectorState(t)
	a, _, errOut := newTestApp(t, "")
	a.dirs = dirs
	store := provider.VendorCatalogs{Vendors: map[string]provider.VendorCatalog{"claude": {Vendor: "claude", Models: []provider.DiscoveredModel{
		{ID: "claude-fable", Status: provider.StatusUnverified},
	}}}}
	if err := provider.SaveVendorCatalogs(dirs.VendorCatalogFile(), store); err != nil {
		t.Fatal(err)
	}
	a.recordVendorModelOutcome(context.Background(), "claude", "cohere/north-mini-code:free", provider.Meta{Model: "claude-fable-5-1"}, nil)
	a.recordVendorModelOutcome(context.Background(), "claude", "cohere/north-mini-code:free", provider.Meta{Model: "claude-fable-5-1"}, nil)
	a.recordVendorModelOutcome(context.Background(), "claude", "claude-fable", provider.Meta{Model: "claude-fable-5-1"}, nil)
	after, err := provider.LoadVendorCatalogs(dirs.VendorCatalogFile())
	if err != nil {
		t.Fatal(err)
	}
	if _, found := after.Vendors["claude"].Find("cohere/north-mini-code:free"); found {
		t.Fatalf("a model claude does not list was recorded as a claude model:\n%+v", after.Vendors["claude"].Models)
	}
	if row, found := after.Vendors["claude"].Find("claude-fable"); !found || row.Status != provider.StatusVerified {
		t.Fatalf("the listed rung was not verified: found=%v row=%+v", found, row)
	}
	if n := strings.Count(errOut.String(), "which it does not list"); n != 1 {
		t.Fatalf("the note was said %d times, want once:\n%s", n, errOut.String())
	}
}

// Copilot names its model only inside the turn: kolk asks for `auto`, the
// vendor's own routing word, and the vendor answers on the model it chose.
// That answer verifies `auto` with the chosen model as its exact id — and is
// never recorded as a named model, since the Free plan refuses those by
// name (observed 2026-09-06).
func TestCopilotsAutoIsVerifiedWithTheModelTheVendorChose(t *testing.T) {
	t.Parallel()
	dirs := isolateConnectorState(t)
	a, _, errOut := newTestApp(t, "")
	a.dirs = dirs
	a.recordVendorModelOutcome(context.Background(), "copilot", "auto", provider.Meta{Model: "gpt-5.6-luna"}, nil)
	after, err := provider.LoadVendorCatalogs(dirs.VendorCatalogFile())
	if err != nil {
		t.Fatal(err)
	}
	row, found := after.Vendors["copilot"].Find("auto")
	if !found || row.Status != provider.StatusVerified || len(row.ExactIDs) != 1 || row.ExactIDs[0] != "gpt-5.6-luna" {
		t.Fatalf("auto after a turn = found %v %+v; want verified with the chosen model as exact id", found, row)
	}
	if _, found := after.Vendors["copilot"].Find("gpt-5.6-luna"); found {
		t.Fatal("the model auto chose was recorded as a named copilot model, which the Free plan refuses")
	}
	if strings.Contains(errOut.String(), "does not list") {
		t.Fatalf("auto was treated as unknown:\n%s", errOut.String())
	}
}

// A Claude sign-in with no OpenRouter list behind it: Claude is previewed from
// that list, so the lookup fails every time, and one answer on haiku used to
// be all kolk believed Claude had.
func TestOneAnswerDoesNotRetireTheVendorsOtherModels(t *testing.T) {
	t.Parallel()
	dirs := storeFirstRunKey(t)
	signInAs(t, dirs, "anthropic", "Claude Max", "claude")
	a, _, _ := newTestApp(t, "")
	asked := 0
	var list []provider.DiscoveredModel
	a.modelLister = func(string, []provider.ModelInfo) provider.ModelLister {
		lister := fakeVendorLister{calls: &asked, catalog: provider.VendorCatalog{Vendor: "claude", Source: "gateway preview", Models: list}}
		if list == nil {
			lister.err = errors.New("no gateway catalog to preview from")
		}
		return lister
	}
	manifest, err := provider.LoadConnectors(dirs.ConnectorsFile())
	if err != nil {
		t.Fatal(err)
	}
	picker := func() string {
		var ids []string
		for _, row := range a.subscriptionModelChoices(manifest) {
			if row.Connector == "claude" {
				ids = append(ids, row.Model)
			}
		}
		return strings.Join(ids, ",")
	}
	offered, roster := picker(), a.agentRoster("claude-haiku", "claude")

	for _, when := range []string{"after the answer", "after a lookup that failed"} {
		a.recordVendorModelOutcome(context.Background(), "claude", "claude-haiku", provider.Meta{Model: "claude-haiku-5-5"}, nil)
		if got := picker(); got != offered {
			t.Errorf("%s the picker offers %s, and before it %s", when, got, offered)
		}
		if got := a.agentRoster("claude-haiku", "claude"); !reflect.DeepEqual(got, roster) {
			t.Errorf("%s subagents have %+v, and before it %+v", when, got, roster)
		}
		for _, model := range []string{"claude-haiku", "claude-sonnet", "claude-opus", "claude-fable"} {
			if _, err := a.resolvePlanModel(model, manifest); err != nil || !a.rungAvailable()("claude", model) {
				t.Errorf("%s %s is out of reach: %v", when, model, err)
			}
		}
		if a.rungAvailable()("claude", "gpt-5.6-sol") {
			t.Errorf("%s claude is said to have a model of another vendor", when)
		}
		// Nobody has asked the vendor yet, so the next start does.
		before := asked
		a.discoverVendorModels(context.Background(), nil, discoveryRequest{})
		if asked != before+1 {
			t.Errorf("%s a start did not ask the vendor for its list", when)
		}
	}

	// Once it answers, its word stands, and it is not asked again.
	list = []provider.DiscoveredModel{{ID: "claude-haiku", Rank: 4, Status: provider.StatusUnverified}}
	a.discoverVendorModels(context.Background(), nil, discoveryRequest{})
	if a.rungAvailable()("claude", "claude-opus") {
		t.Error("a model missing from the vendor's own list is still offered")
	}
	before := asked
	a.discoverVendorModels(context.Background(), nil, discoveryRequest{})
	if asked != before {
		t.Error("a vendor that has just answered was asked again")
	}
	// A model it drops later stays on file as gone, which is not on offer.
	list = []provider.DiscoveredModel{{ID: "claude-sonnet", Rank: 3, Status: provider.StatusUnverified}}
	a.discoverVendorModels(context.Background(), nil, discoveryRequest{force: true})
	if row, kept := a.vendorCatalogs().Vendors["claude"].Find("claude-haiku"); !kept || row.Status != provider.StatusGone || a.rungAvailable()("claude", "claude-haiku") {
		t.Errorf("a dropped model is on file as %+v (%t) and still offered: %t", row, kept, a.rungAvailable()("claude", "claude-haiku"))
	}
}

// A lookup waits for a streaming turn and for the vendor, and whatever was
// learned in the meantime is in the file by the time it writes: what a turn
// proved or was refused, and what another kolk was told. It used to write back
// the copy it had read before waiting, and all of that was gone.
func TestALookupKeepsWhatWasLearnedWhileItRan(t *testing.T) {
	t.Parallel()
	dirs := isolateConnectorState(t)
	signInAs(t, dirs, "openai", "ChatGPT Plus", "codex")
	a, _, _ := newTestApp(t, "")
	a.dirs = dirs
	rows := func(ids ...string) (models []provider.DiscoveredModel) {
		for _, id := range ids {
			models = append(models, provider.DiscoveredModel{ID: id, Status: provider.StatusListed})
		}
		return models
	}
	var before provider.VendorCatalogs
	before.Replace(provider.VendorCatalog{Vendor: "codex", Source: "codex debug models", VendorVersion: "0.149.1", Models: rows("gpt-5.6-sol", "gpt-5.6-luna")})
	before.Replace(provider.VendorCatalog{Vendor: "claude", Source: "previewed", Models: rows("claude-haiku", "claude-opus")})
	if err := provider.SaveVendorCatalogs(dirs.VendorCatalogFile(), before); err != nil {
		t.Fatal(err)
	}
	ctx, endRun := context.WithCancel(context.Background())
	defer endRun()
	a.modelLister = func(string, []provider.ModelInfo) provider.ModelLister {
		return listerFunc(func(ctx context.Context) (provider.VendorCatalog, error) {
			// The run ends here: what it learned is still written down.
			endRun()
			a.recordVendorModelOutcome(ctx, "codex", "gpt-5.6-sol", provider.Meta{Model: "gpt-5.6-sol-20261201"}, nil)
			a.recordVendorModelOutcome(ctx, "claude", "claude-haiku", provider.Meta{Model: "claude-haiku-5-5"}, nil)
			a.recordVendorModelOutcome(ctx, "claude", "claude-opus", provider.Meta{}, errors.New("claude exited unsuccessfully: [claude-code:unrecognized_model]"))
			other, err := provider.LoadVendorCatalogs(dirs.VendorCatalogFile())
			if err != nil {
				return provider.VendorCatalog{}, err
			}
			other.Replace(provider.VendorCatalog{Vendor: "gemini", Source: "another session", Models: rows("gemini-pro")})
			if err := provider.SaveVendorCatalogs(dirs.VendorCatalogFile(), other); err != nil {
				return provider.VendorCatalog{}, err
			}
			return provider.VendorCatalog{Vendor: "codex", Source: "codex debug models", VendorVersion: "0.149.1", Models: rows("gpt-5.6-sol", "gpt-5.7")}, nil
		})
	}
	for _, result := range a.discoverVendorModels(ctx, nil, discoveryRequest{force: true}) {
		if result.Err != nil || result.VersionChanged {
			t.Fatalf("the lookup: %+v", result)
		}
	}
	after, err := provider.LoadVendorCatalogs(dirs.VendorCatalogFile())
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []struct {
		vendor, model string
		status        provider.ModelStatus
		exact         string
	}{
		{"codex", "gpt-5.6-sol", provider.StatusVerified, "gpt-5.6-sol-20261201"},
		{"codex", "gpt-5.7", provider.StatusListed, ""},
		{"codex", "gpt-5.6-luna", provider.StatusGone, ""},
		{"claude", "claude-haiku", provider.StatusVerified, "claude-haiku-5-5"},
		{"claude", "claude-opus", provider.StatusGone, ""},
		{"gemini", "gemini-pro", provider.StatusListed, ""},
	} {
		row, _ := after.Vendors[want.vendor].Find(want.model)
		if row.Status != want.status || strings.Join(row.ExactIDs, " ") != want.exact {
			t.Errorf("%s %s is %q %v, want %q %q", want.vendor, want.model, row.Status, row.ExactIDs, want.status, want.exact)
		}
	}
}
