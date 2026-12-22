package cli

import (
	"bytes"
	"context"
	"errors"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/onembyte/kolkrabbi/internal/engine"
	"github.com/onembyte/kolkrabbi/internal/provider"
	"github.com/onembyte/kolkrabbi/internal/session"
	"github.com/onembyte/kolkrabbi/internal/tui"
)

type recordingCloudRoute struct{ models []string }

func (r *recordingCloudRoute) StreamChat(_ context.Context, model string, _ []provider.Message, _ []provider.Tool, _ func(string)) (provider.Message, provider.Meta, error) {
	r.models = append(r.models, model)
	return provider.Message{Role: "assistant", Content: "local fixture reply"}, provider.Meta{}, nil
}

func (*recordingCloudRoute) Warm(context.Context, string) {}

func TestPlanModelsRefreshListsNewOllamaCloudCatalog(t *testing.T) {
	t.Parallel()
	dirs := isolateConnectorState(t)
	signInAs(t, dirs, "ollama", "Ollama Pro", "ollama")
	a, out, errOut := newTestApp(t, "")
	a.dirs = dirs
	var store provider.VendorCatalogs
	store.Replace(provider.VendorCatalog{Vendor: "ollama", FetchedAt: time.Now(), Models: []provider.DiscoveredModel{{ID: "old-cloud", Status: provider.StatusListed}}})
	if err := provider.SaveVendorCatalogs(dirs.VendorCatalogFile(), store); err != nil {
		t.Fatal(err)
	}
	calls := 0
	a.modelLister = func(vendor string, _ []provider.ModelInfo) provider.ModelLister {
		if vendor != "ollama" {
			t.Fatalf("unexpected vendor: %s", vendor)
		}
		return fakeVendorLister{calls: &calls, catalog: provider.VendorCatalog{Vendor: vendor, Source: "test cloud", Models: []provider.DiscoveredModel{{ID: "new-cloud", Status: provider.StatusListed}}}}
	}
	ag := engine.New(engine.Options{Model: "mock/model", Mode: "code", Effort: "medium", Sess: session.New(t.TempDir(), "mock/model")})
	before := ag.Sess.GetMessages()
	if a.slash(context.Background(), ag, "/pmodels-refresh ollama") {
		t.Fatal("refresh exited")
	}
	if calls != 1 || !strings.Contains(out.String(), "new-cloud") || strings.Contains(out.String(), "old-cloud") || errOut.Len() != 0 {
		t.Fatalf("refresh: calls=%d stdout=%q stderr=%q", calls, out.String(), errOut.String())
	}
	out.Reset()
	a.slash(context.Background(), ag, "/pmodels ollama")
	if !strings.Contains(out.String(), "new-cloud") {
		t.Fatalf("pmodels omitted discovered cloud model: %s", out.String())
	}
	if ag.SessionModel() != "mock/model" || ag.Effort != "medium" || !reflect.DeepEqual(before, ag.Sess.GetMessages()) {
		t.Fatal("refresh changed session")
	}
}

func TestPlanModelsRefreshFailureKeepsCachedCatalog(t *testing.T) {
	t.Parallel()
	dirs := isolateConnectorState(t)
	signInAs(t, dirs, "ollama", "Ollama Pro", "ollama")
	a, out, errOut := newTestApp(t, "")
	a.dirs = dirs
	var store provider.VendorCatalogs
	store.Replace(provider.VendorCatalog{Vendor: "ollama", FetchedAt: time.Now(), Models: []provider.DiscoveredModel{{ID: "cached-cloud", Status: provider.StatusListed}}})
	if err := provider.SaveVendorCatalogs(dirs.VendorCatalogFile(), store); err != nil {
		t.Fatal(err)
	}
	calls := 0
	a.modelLister = func(string, []provider.ModelInfo) provider.ModelLister {
		return fakeVendorLister{calls: &calls, err: errors.New("catalog offline")}
	}
	ag := engine.New(engine.Options{Model: "mock/model"})
	a.slash(context.Background(), ag, "/pmodels-refresh ollama")
	if calls != 1 || !strings.Contains(errOut.String(), "catalog offline") || !strings.Contains(out.String(), "cached-cloud") {
		t.Fatalf("refresh failure: calls=%d stdout=%q stderr=%q", calls, out.String(), errOut.String())
	}
}

func TestPlanModelsRefreshIsDiscoverable(t *testing.T) {
	t.Parallel()
	var help strings.Builder
	printSlashHelp(&help)
	if !strings.Contains(help.String(), "/pmodels-refresh [filter]") {
		t.Fatal("missing refresh help")
	}
	for _, spec := range slashSuggestions() {
		if spec.Name == "pmodels-refresh" {
			return
		}
	}
	t.Fatal("missing refresh completion")
}

func TestOllamaCatalogModelsCanBeSelectedInPicker(t *testing.T) {
	t.Parallel()
	verified := true
	a, ag := hostPickerApp(t, &verified, 0)
	dirs, err := a.resolve()
	if err != nil {
		t.Fatal(err)
	}
	var store provider.VendorCatalogs
	store.Replace(provider.VendorCatalog{Vendor: "ollama", Source: "public catalog", FetchedAt: time.Now(), Models: []provider.DiscoveredModel{
		{ID: "glm-5.1", Status: provider.StatusListed},
		{ID: "gpt-oss:120b", Status: provider.StatusListed},
	}})
	if err := provider.SaveVendorCatalogs(dirs.VendorCatalogFile(), store); err != nil {
		t.Fatal(err)
	}
	rows := tuiModels(context.Background(), a, ag)
	row, found := rowByID(rows, "ollama/glm-5.1:cloud")
	if !found || !strings.Contains(row.Name, "unverified") {
		t.Fatalf("missing selectable unverified cloud row: %+v", rows)
	}
	if countRowsByID(rows, "ollama/gpt-oss:120b-cloud") != 1 {
		t.Fatal("duplicate cloud row")
	}
	wrongProvider := provider.ConnectorManifest{Connectors: []provider.Connector{{Provider: "other", Name: "ollama", Enabled: true, Verified: true}}}
	if _, ok := rowByID(a.hostModelRows(context.Background(), wrongProvider, nil), row.ID); ok {
		t.Fatal("a different provider's connector unlocked Ollama catalog rows")
	}
	route := &recordingCloudRoute{}
	ag.Routes["ollama"] = route
	warmed := 0
	a.warmHost = func(context.Context, modelWarmer, string) { warmed++ }
	var output bytes.Buffer
	a.stdout = &output
	if a.slash(context.Background(), ag, "/model "+row.ID) {
		t.Fatal("model selection exited")
	}
	if ag.SessionModel() != row.ID {
		t.Fatalf("selection = %q, output=%q", ag.SessionModel(), output.String())
	}
	if warmed != 0 {
		t.Fatal("selecting cloud metadata started an inference request")
	}
	if err := ag.RunTurn(context.Background(), "hello"); err != nil {
		t.Fatal(err)
	}
	if len(route.models) != 1 || route.models[0] != "glm-5.1:cloud" {
		t.Fatalf("turn did not use Ollama's cloud selector: %v", route.models)
	}
}

func TestOllamaUnverifiedLoginStillShowsCloudChoices(t *testing.T) {
	t.Parallel()
	verified := false
	a, ag := hostPickerApp(t, &verified, 0)
	dirs, err := a.resolve()
	if err != nil {
		t.Fatal(err)
	}
	var store provider.VendorCatalogs
	store.Replace(provider.VendorCatalog{Vendor: "ollama", Source: "public catalog", Models: []provider.DiscoveredModel{{ID: "fresh-model", Status: provider.StatusListed}}})
	if err := provider.SaveVendorCatalogs(dirs.VendorCatalogFile(), store); err != nil {
		t.Fatal(err)
	}
	row, ok := rowByID(tuiModels(context.Background(), a, ag), "ollama/fresh-model:cloud")
	if !ok || row.Cost != tui.CostSubscriptionLogin || !strings.Contains(row.Name, "sign in") || !strings.Contains(row.Name, "unverified") {
		t.Fatalf("unverified connector choice = %+v, found=%v", row, ok)
	}
}

// Independent review (2026-10-27, non-author). The unverified edge's label is
// advice, not a lock: a sign-in-needed row stays pickable, and picking it
// routes the turn to Ollama's cloud selector exactly as a verified one does.
// Whether the server answers is the server's own sign-in state, which the
// turn reports honestly — execution under an unverified login stays unknown,
// never blocked.
func TestOllamaUnverifiedCloudSelectionStillRoutesAndNeverWarms(t *testing.T) {
	t.Parallel()
	verified := false
	a, ag := hostPickerApp(t, &verified, 0)
	dirs, err := a.resolve()
	if err != nil {
		t.Fatal(err)
	}
	var store provider.VendorCatalogs
	store.Replace(provider.VendorCatalog{Vendor: "ollama", Source: "public catalog", Models: []provider.DiscoveredModel{{ID: "fresh-model", Status: provider.StatusListed}}})
	if err := provider.SaveVendorCatalogs(dirs.VendorCatalogFile(), store); err != nil {
		t.Fatal(err)
	}
	row, ok := rowByID(tuiModels(context.Background(), a, ag), "ollama/fresh-model:cloud")
	if !ok {
		t.Fatalf("unverified catalog row is missing: %+v", row)
	}
	route := &recordingCloudRoute{}
	ag.Routes["ollama"] = route
	warmed := 0
	a.warmHost = func(context.Context, modelWarmer, string) { warmed++ }
	var output bytes.Buffer
	a.stdout = &output
	if a.slash(context.Background(), ag, "/model "+row.ID) {
		t.Fatal("unverified selection exited")
	}
	if ag.SessionModel() != row.ID {
		t.Fatalf("unverified selection = %q, output=%q", ag.SessionModel(), output.String())
	}
	if warmed != 0 {
		t.Fatal("selecting an unverified cloud row started an inference request")
	}
	if err := ag.RunTurn(context.Background(), "hello"); err != nil {
		t.Fatal(err)
	}
	if len(route.models) != 1 || route.models[0] != "fresh-model:cloud" {
		t.Fatalf("unverified turn did not use Ollama's cloud selector: %v", route.models)
	}
}

// Enabled is the gate on catalog rows; Verified only picks the label. A
// connector recorded but disabled must not unlock Ollama's catalog, even
// verified — its rows would promise ollama.com through a login that is off.
func TestOllamaDisabledConnectorHidesCloudCatalogRows(t *testing.T) {
	t.Parallel()
	a, _ := hostPickerApp(t, nil, 0)
	dirs, err := a.resolve()
	if err != nil {
		t.Fatal(err)
	}
	var store provider.VendorCatalogs
	store.Replace(provider.VendorCatalog{Vendor: "ollama", Source: "public catalog", Models: []provider.DiscoveredModel{{ID: "fresh-model", Status: provider.StatusListed}}})
	if err := provider.SaveVendorCatalogs(dirs.VendorCatalogFile(), store); err != nil {
		t.Fatal(err)
	}
	disabled := provider.ConnectorManifest{Connectors: []provider.Connector{{Provider: "ollama", Name: "ollama", Plan: "Ollama Pro", Enabled: false, Verified: true}}}
	rows := a.hostModelRows(context.Background(), disabled, nil)
	if _, ok := rowByID(rows, "ollama/fresh-model:cloud"); ok {
		t.Fatal("a disabled connector unlocked Ollama catalog rows")
	}
	enabled := provider.ConnectorManifest{Connectors: []provider.Connector{{Provider: "ollama", Name: "ollama", Plan: "Ollama Pro", Enabled: true, Verified: true}}}
	rows = a.hostModelRows(context.Background(), enabled, nil)
	if _, ok := rowByID(rows, "ollama/fresh-model:cloud"); !ok {
		t.Fatal("an enabled connector did not list Ollama catalog rows")
	}
}
