package provider_test

import (
	"slices"
	"testing"

	"github.com/onembyte/kolkrabbi/internal/provider"
)

func TestRankFreeModels(t *testing.T) {
	t.Parallel()
	models := []provider.ModelInfo{
		{
			ID:            "paid/super-coder",
			Name:          "Super Coder",
			ContextLength: 200000,
		},
		{
			ID:                  "generic/chat:free",
			Name:                "Generic Chat Free",
			Description:         "A general purpose conversational assistant",
			ContextLength:       32768,
			SupportedParameters: []string{"tools"},
		},
		{
			ID:                  "coding/expert:free",
			Name:                "Expert Code LLM Free",
			Description:         "Specialized in programming, software engineering and coding agents",
			ContextLength:       131072,
			SupportedParameters: []string{"tools"},
		},
		{
			ID:                  "openrouter/auto",
			Name:                "OpenRouter Auto",
			ContextLength:       128000,
			SupportedParameters: []string{"tools"},
		},
	}

	ranked := provider.RankFreeModels(models)

	// The coding model comes first. The paid one is absent, and so is
	// openrouter/auto, which is billed at the price of the model it picks.
	want := []string{"coding/expert:free", "generic/chat:free"}
	if !slices.Equal(ranked, want) {
		t.Fatalf("ranked = %v, want %v", ranked, want)
	}
}

// OpenRouter prices its routers at -1: the request is billed at the price of
// whatever model it was routed to. openrouter/free is the one that never bills.
func TestARouterThatBillsIsNotFree(t *testing.T) {
	t.Parallel()
	priced := func(id, price string) provider.ModelInfo {
		m := provider.ModelInfo{ID: id, ContextLength: 2_000_000, SupportedParameters: []string{"tools"}}
		m.Pricing.Prompt, m.Pricing.Completion = price, price
		return m
	}
	for _, tc := range []struct {
		model provider.ModelInfo
		free  bool
	}{
		{provider.ModelInfo{ID: "openrouter/auto"}, false}, // as the engine asks: a name and no price
		{priced("openrouter/auto", "-1"), false},
		{priced("openrouter/auto-code", "-1"), false},
		{provider.ModelInfo{ID: "openrouter/free"}, true},
		{provider.ModelInfo{ID: "vendor/model:free"}, true},
		{priced("ollama/local", "0"), true},
		{provider.ModelInfo{ID: "vendor/unpriced"}, false},
	} {
		if got := provider.ModelIsFree(tc.model); got != tc.free {
			t.Errorf("ModelIsFree(%s at %q) = %v, want %v", tc.model.ID, tc.model.Pricing.Prompt, got, tc.free)
		}
	}
	for _, id := range provider.RankFreeModels(provider.FallbackCatalogSeed()) {
		if id == "openrouter/auto" {
			t.Error("with no catalog, a free run can rotate to openrouter/auto, which bills")
		}
	}
}

// -1 is not an amount. Read as one it is the cheapest price there is.
func TestOnlyAnAmountIsAKnownPrice(t *testing.T) {
	t.Parallel()
	for value, want := range map[string]float64{"0": 0, "0.0000005": 0.0000005, "1e-7": 1e-7, "2": 2} {
		if got, known := provider.KnownPrice(value); !known || got != want {
			t.Errorf("KnownPrice(%q) = %v, %v; want %v", value, got, known, want)
		}
	}
	for _, value := range []string{"", "-1", "-0.5", "NaN", "Inf", "-Inf", "free"} {
		if got, known := provider.KnownPrice(value); known {
			t.Errorf("KnownPrice(%q) = %v, want no known price", value, got)
		}
	}
}

func TestRankFreeModelsAppliesCandidateGates(t *testing.T) {
	t.Parallel()
	models := []provider.ModelInfo{
		{ID: "paid/zero", ContextLength: 128000, SupportedParameters: []string{"tools"}},
		{ID: "free/no-tools:free", ContextLength: 128000},
		{ID: "free/short:free", ContextLength: 16000, SupportedParameters: []string{"tools"}},
		{ID: "free/priced", ContextLength: 128000, SupportedParameters: []string{"tools"},
			Pricing: struct {
				Prompt            string `json:"prompt"`
				Completion        string `json:"completion"`
				Request           string `json:"request"`
				InternalReasoning string `json:"internal_reasoning"`
			}{Prompt: "0.001", Completion: "0.002"}},
		{ID: "free/pricing-zero", ContextLength: 128000, SupportedParameters: []string{"tools"},
			Pricing: struct {
				Prompt            string `json:"prompt"`
				Completion        string `json:"completion"`
				Request           string `json:"request"`
				InternalReasoning string `json:"internal_reasoning"`
			}{Prompt: "0", Completion: "0"}},
	}

	got := provider.RankFreeModels(models)
	if len(got) != 1 || got[0] != "free/pricing-zero" {
		t.Fatalf("ranked candidates = %#v, want only zero-cost tool-capable 32k model", got)
	}
}

func TestFallbackCatalogSeedContainsRankableFreeModel(t *testing.T) {
	t.Parallel()
	if ranked := provider.RankFreeModels(provider.FallbackCatalogSeed()); len(ranked) == 0 {
		t.Fatal("fallback catalog seed must contain a rankable free model")
	}
}
