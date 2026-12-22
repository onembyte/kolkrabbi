package cli

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/onembyte/kolkrabbi/internal/config"
	"github.com/onembyte/kolkrabbi/internal/engine"
	"github.com/onembyte/kolkrabbi/internal/provider"
)

func catalogModel(id, name, description, prompt, completion string, tools bool) provider.ModelInfo {
	model := provider.ModelInfo{ID: id, Name: name, Description: description, ContextLength: 128_000}
	model.Pricing.Prompt = prompt
	model.Pricing.Completion = completion
	if tools {
		model.SupportedParameters = []string{"tools"}
	}
	return model
}

func TestChooseBestDefaultModelPrefersFreeCodingAndToolCapability(t *testing.T) {
	t.Parallel()
	models := []provider.ModelInfo{
		catalogModel(legacyFreePreset, "Former Free Alias", "best coding software engineering terminal coder", "0", "0", true),
		catalogModel("paid/frontier-code", "Frontier Code", "agentic software engineering", "0.000001", "0.000003", true),
		catalogModel("free/general:free", "General Free", "general reasoning assistant", "0", "0", true),
		catalogModel("free/no-tools-code:free", "Coder", "coding and terminal work", "0", "0", false),
		catalogModel("free/code:free", "North Code", "agentic coding and software engineering for terminal tasks", "0", "0", true),
	}

	choice, ok := chooseBestDefaultModel(models)
	if !ok {
		t.Fatal("catalog produced no default model")
	}
	if choice.Model != "free/code:free" || !choice.Free {
		t.Fatalf("default choice = %#v, want free/code:free", choice)
	}
}

func TestChooseBestDefaultModelFallsBackInSafeOrder(t *testing.T) {
	t.Parallel()
	t.Run("unknown tool metadata on free model still beats verified paid model", func(t *testing.T) {
		models := []provider.ModelInfo{
			catalogModel("paid/code", "Paid Coder", "coding specialist", "0.000001", "0.000002", true),
			catalogModel("free/unknown-tools:free", "Free Coder", "coding specialist", "0", "0", false),
		}
		models[1].SupportedParameters = nil
		choice, ok := chooseBestDefaultModel(models)
		if !ok || choice.Model != "free/unknown-tools:free" || !choice.Free {
			t.Fatalf("default choice = %#v, %v", choice, ok)
		}
	})

	t.Run("free tool model before paid coding", func(t *testing.T) {
		models := []provider.ModelInfo{
			catalogModel("paid/code", "Paid Coder", "coding specialist", "0.000001", "0.000002", true),
			catalogModel("free/general:free", "Free General", "general assistant", "0", "0", true),
		}
		choice, ok := chooseBestDefaultModel(models)
		if !ok || choice.Model != "free/general:free" || !choice.Free {
			t.Fatalf("default choice = %#v, %v", choice, ok)
		}
	})

	t.Run("cheapest paid tool model only when no free model exists", func(t *testing.T) {
		models := []provider.ModelInfo{
			catalogModel("paid/expensive", "Expensive Coder", "coding specialist", "0.00001", "0.00003", true),
			catalogModel("paid/cheap", "Cheap Coder", "coding specialist", "0.0000001", "0.0000002", true),
		}
		choice, ok := chooseBestDefaultModel(models)
		if !ok || choice.Model != "paid/cheap" || choice.Free {
			t.Fatalf("default choice = %#v, %v", choice, ok)
		}
	})
}

func TestChooseDefaultModelIsPureAndFallsBackToTheFreeRouter(t *testing.T) {
	t.Parallel()
	t.Run("free coding model from the catalog, no request made", func(t *testing.T) {
		catalog := []provider.ModelInfo{
			catalogModel("cohere/north-code:free", "North Code", "agentic coding and terminal tasks", "0", "0", true),
		}
		choice := chooseDefaultModel(catalog)
		if choice.Model != "cohere/north-code:free" || !choice.Free || choice.Warning != "" {
			t.Fatalf("choice = %#v", choice)
		}
	})

	t.Run("empty catalog stays free", func(t *testing.T) {
		choice := chooseDefaultModel(nil)
		if choice.Model != defaultModel || !choice.Free || !strings.Contains(choice.Warning, "free router") {
			t.Fatalf("outage fallback = %#v", choice)
		}
	})
}

// TestNewAgentNeverWaitsOnTheNetworkWhenACatalogCacheExists pins the fix for
// the ten-second blank prompt: with any catalog on disk, even an expired one,
// startup must serve it immediately and refresh behind the prompt.
func TestNewAgentNeverWaitsOnTheNetworkWhenACatalogCacheExists(t *testing.T) {
	dirs := storeFirstRunKey(t)

	stale := provider.CatalogCache{
		Version:  1,
		CachedAt: time.Now().Add(-48 * time.Hour),
		Models: []provider.ModelInfo{
			catalogModel("cached/coder:free", "Cached Coder", "agentic coding for terminal tasks", "0", "0", true),
		},
	}
	body, err := json.Marshal(stale)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Dir(dirs.CatalogFile()), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(dirs.CatalogFile(), body, 0o600); err != nil {
		t.Fatal(err)
	}

	// Keep the provider blocked until startup returns. A wall-clock speed
	// assertion confuses CPU contention with waiting on the network.
	release := make(chan struct{})
	var hits int32
	slow := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&hits, 1)
		select {
		case <-release:
		case <-r.Context().Done():
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"data":[{"id":"network/newer:free","context_length":128000,"supported_parameters":["tools"],"pricing":{"prompt":"0","completion":"0"}}]}`)
	}))
	defer slow.Close()
	defer close(release)

	a, _, _ := newTestApp(t, "")
	t.Cleanup(a.joinBackground)
	a.chooseDefault = chooseDefaultModel
	// Expire before the catalog's own timeout: a synchronous request that
	// silently falls back to cache after timing out must also fail this test.
	ctx, cancel := context.WithTimeout(context.Background(), firstRunCatalogTimeout/2)
	defer cancel()
	agent, err := a.newAgent(ctx, &options{baseURL: slow.URL})
	if err != nil {
		t.Fatal(err)
	}
	if agent.Model != "cached/coder:free" {
		t.Fatalf("model = %q, want the cached catalog's choice", agent.Model)
	}
	if ctx.Err() != nil {
		t.Fatal("startup waited on the blocked provider despite a catalog on disk")
	}
}

func TestNewAgentDiscoversOnlyWhenNoUserOrSessionModelExists(t *testing.T) {
	t.Parallel()
	t.Run("new session uses discovered free coding model", func(t *testing.T) {
		storeFirstRunKey(t)
		a, _, errOut := newTestApp(t, "")
		calls := 0
		a.chooseDefault = func([]provider.ModelInfo) defaultModelChoice {
			calls++
			return defaultModelChoice{Model: "free/best-code", Free: true}
		}
		agent, err := a.newAgent(context.Background(), &options{})
		if err != nil {
			t.Fatal(err)
		}
		if calls != 1 || agent.Model != "free/best-code" || agent.Sess.ModelName() != "free/best-code" || errOut.Len() != 0 {
			t.Fatalf("calls/model/session/stderr = %d/%q/%q/%q", calls, agent.Model, agent.Sess.ModelName(), errOut.String())
		}
	})

	t.Run("configured model bypasses discovery", func(t *testing.T) {
		dirs := storeFirstRunKey(t)
		if err := config.Save(dirs.ConfigFile(), &config.Config{Model: "user/chosen"}); err != nil {
			t.Fatal(err)
		}
		a, _, _ := newTestApp(t, "")
		calls := 0
		a.chooseDefault = func([]provider.ModelInfo) defaultModelChoice {
			calls++
			return defaultModelChoice{Model: "free/ignored", Free: true}
		}
		agent, err := a.newAgent(context.Background(), &options{})
		if err != nil {
			t.Fatal(err)
		}
		if calls != 0 || agent.Model != "user/chosen" {
			t.Fatalf("configured selection calls/model = %d/%q", calls, agent.Model)
		}
	})

	// B12.13 changed what this asserts. It used to prove the paid fallback
	// *warned*; the fallback itself is now the opt-in, so the default proves it
	// does not happen and the opt-in proves it still warns.
	t.Run("no free model does not mean a billed one by default", func(t *testing.T) {
		storeFirstRunKey(t)
		a, _, errOut := newTestApp(t, "")
		a.chooseDefault = func([]provider.ModelInfo) defaultModelChoice {
			return defaultModelChoice{Model: "paid/cheap", Warning: "no free model; charges may apply"}
		}
		agent, err := a.newAgent(context.Background(), &options{})
		if err != nil {
			t.Fatal(err)
		}
		if agent.Model == "paid/cheap" {
			t.Fatal("a first run started on a billed model with nothing configured")
		}
		if !strings.Contains(errOut.String(), "staying free") {
			t.Fatalf("the session did not say it passed over a billed model: %q", errOut.String())
		}
	})

	t.Run("the paid opt-in still says it will charge", func(t *testing.T) {
		dirs := storeFirstRunKey(t)
		if err := config.Save(dirs.ConfigFile(), &config.Config{
			Routing: config.RoutingSettings{OnFreeExhausted: engine.OnFreeExhaustedPaid},
		}); err != nil {
			t.Fatal(err)
		}
		a, _, errOut := newTestApp(t, "")
		a.chooseDefault = func([]provider.ModelInfo) defaultModelChoice {
			return defaultModelChoice{Model: "paid/cheap", Warning: "no free model; charges may apply"}
		}
		agent, err := a.newAgent(context.Background(), &options{})
		if err != nil {
			t.Fatal(err)
		}
		if agent.Model != "paid/cheap" {
			t.Fatalf("with the paid policy the session chose %q, want the billed model", agent.Model)
		}
		if !strings.Contains(errOut.String(), "charges may apply") {
			t.Fatalf("paid fallback warning = %q", errOut.String())
		}
	})

	t.Run("old documented free preset migrates but mixed custom tiers do not", func(t *testing.T) {
		dirs := storeFirstRunKey(t)
		legacyTiers := map[string]string{
			"quick": legacyFreePreset, "standard": legacyFreePreset,
			"deep": legacyFreePreset, "ultra": legacyFreePreset,
		}
		if err := config.Save(dirs.ConfigFile(), &config.Config{Model: legacyFreePreset, Tiers: legacyTiers}); err != nil {
			t.Fatal(err)
		}
		a, _, errOut := newTestApp(t, "")
		a.chooseDefault = func([]provider.ModelInfo) defaultModelChoice {
			return defaultModelChoice{Model: "free/current-code", Free: true}
		}
		agent, err := a.newAgent(context.Background(), &options{})
		if err != nil {
			t.Fatal(err)
		}
		if agent.Model != "free/current-code" || len(agent.Tiers) != 0 ||
			!strings.Contains(errOut.String(), "no longer guaranteed free") {
			t.Fatalf("legacy migration model/tiers/stderr = %q/%v/%q", agent.Model, agent.Tiers, errOut.String())
		}

		// Once. The migrated config is saved, so a second session neither
		// migrates again nor repeats the warning.
		saved, err := config.Load(dirs.ConfigFile())
		if err != nil {
			t.Fatal(err)
		}
		if saved.Model != "" || len(saved.Tiers) != 0 {
			t.Fatalf("migrated config was not saved: %#v", saved)
		}
		again, _, againErr := newTestApp(t, "")
		again.chooseDefault = func([]provider.ModelInfo) defaultModelChoice {
			return defaultModelChoice{Model: "free/current-code", Free: true}
		}
		if _, err := again.newAgent(context.Background(), &options{}); err != nil {
			t.Fatal(err)
		}
		if strings.Contains(againErr.String(), "no longer guaranteed free") {
			t.Fatalf("the migration warning repeated on the second run: %q", againErr.String())
		}

		mixed := &config.Config{Model: legacyFreePreset, Tiers: map[string]string{"quick": "user/custom"}}
		if retireLegacyFreeConfig(mixed) || mixed.Model != legacyFreePreset || mixed.Tiers["quick"] != "user/custom" {
			t.Fatalf("mixed custom routing was changed: %#v", mixed)
		}
	})
}
