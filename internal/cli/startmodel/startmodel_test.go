package startmodel

import (
	"strings"
	"testing"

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

func TestTheCatalogChoicePrefersFreeCodingAndToolCapability(t *testing.T) {
	t.Parallel()
	models := []provider.ModelInfo{
		catalogModel(LegacyPreset, "Former Free Alias", "best coding software engineering terminal coder", "0", "0", true),
		catalogModel("paid/frontier-code", "Frontier Code", "agentic software engineering", "0.000001", "0.000003", true),
		catalogModel("free/general:free", "General Free", "general reasoning assistant", "0", "0", true),
		catalogModel("free/no-tools-code:free", "Coder", "coding and terminal work", "0", "0", false),
		catalogModel("free/code:free", "North Code", "agentic coding and software engineering for terminal tasks", "0", "0", true),
	}

	choice := FromCatalog(models)
	if choice.Model != "free/code:free" || !choice.Free {
		t.Fatalf("default choice = %#v, want free/code:free", choice)
	}
}

func TestTheCatalogChoiceFallsBackInSafeOrder(t *testing.T) {
	t.Parallel()
	t.Run("unknown tool metadata on free model still beats verified paid model", func(t *testing.T) {
		models := []provider.ModelInfo{
			catalogModel("paid/code", "Paid Coder", "coding specialist", "0.000001", "0.000002", true),
			catalogModel("free/unknown-tools:free", "Free Coder", "coding specialist", "0", "0", false),
		}
		models[1].SupportedParameters = nil
		choice := FromCatalog(models)
		if choice.Model != "free/unknown-tools:free" || !choice.Free {
			t.Fatalf("default choice = %#v", choice)
		}
	})

	t.Run("free tool model before paid coding", func(t *testing.T) {
		models := []provider.ModelInfo{
			catalogModel("paid/code", "Paid Coder", "coding specialist", "0.000001", "0.000002", true),
			catalogModel("free/general:free", "Free General", "general assistant", "0", "0", true),
		}
		choice := FromCatalog(models)
		if choice.Model != "free/general:free" || !choice.Free {
			t.Fatalf("default choice = %#v", choice)
		}
	})

	t.Run("cheapest paid tool model only when no free model exists", func(t *testing.T) {
		models := []provider.ModelInfo{
			catalogModel("paid/expensive", "Expensive Coder", "coding specialist", "0.00001", "0.00003", true),
			catalogModel("paid/cheap", "Cheap Coder", "coding specialist", "0.0000001", "0.0000002", true),
		}
		choice := FromCatalog(models)
		if choice.Model != "paid/cheap" || choice.Free {
			t.Fatalf("default choice = %#v", choice)
		}
	})
}

func TestTheCatalogChoiceIsPureAndFallsBackToTheFreeRouter(t *testing.T) {
	t.Parallel()
	t.Run("free coding model from the catalog, no request made", func(t *testing.T) {
		catalog := []provider.ModelInfo{
			catalogModel("cohere/north-code:free", "North Code", "agentic coding and terminal tasks", "0", "0", true),
		}
		choice := FromCatalog(catalog)
		if choice.Model != "cohere/north-code:free" || !choice.Free || choice.Warning != "" {
			t.Fatalf("choice = %#v", choice)
		}
	})

	t.Run("empty catalog stays free", func(t *testing.T) {
		choice := FromCatalog(nil)
		if choice.Model != provider.DefaultModel || !choice.Free || !strings.Contains(choice.Warning, "free router") {
			t.Fatalf("outage fallback = %#v", choice)
		}
	})
}

// Only the preset the README once printed is retired. A tier map with anything
// else in it is somebody's own routing.
func TestAMixedPresetIsLeftAlone(t *testing.T) {
	t.Parallel()
	mixed := &config.Config{Model: LegacyPreset, Tiers: map[string]string{"quick": "user/custom"}}
	if RetireLegacyPreset(mixed) || mixed.Model != LegacyPreset || mixed.Tiers["quick"] != "user/custom" {
		t.Fatalf("mixed custom routing was changed: %#v", mixed)
	}
	whole := &config.Config{Model: LegacyPreset, Tiers: map[string]string{"quick": LegacyPreset}}
	if !RetireLegacyPreset(whole) || whole.Model != "" || len(whole.Tiers) != 0 {
		t.Fatalf("the documented preset was kept: %#v", whole)
	}
}

// A price of zero is not a promise. Only the free router and an explicit :free
// variant count as free here, because an alias priced at zero has resolved to a
// billed model before.
func TestAZeroPriceAloneIsNotFree(t *testing.T) {
	t.Parallel()
	choice := FromCatalog([]provider.ModelInfo{
		catalogModel("vendor/zero-today", "Zero", "coding", "0", "0", true),
	})
	if choice.Free || choice.Model != "vendor/zero-today" || !strings.Contains(choice.Warning, "charges may apply") {
		t.Fatalf("a model priced at zero was taken for free: %#v", choice)
	}
}

// OpenRouter lists its routers at -1, meaning "whatever the routed model
// charges". Read as a number that is the cheapest price there is.
func TestARouterPricedAtMinusOneIsNotTheCheapest(t *testing.T) {
	t.Parallel()
	choice := FromCatalog([]provider.ModelInfo{
		catalogModel("openrouter/auto", "Auto Router", "coding", "-1", "-1", true),
		catalogModel("vendor/priced", "Priced", "chat", "0.00001", "0.00003", true),
	})
	if choice.Free || choice.Model != "vendor/priced" {
		t.Fatalf("choice = %#v, want the model whose price is known", choice)
	}
}

// The README's old preset resolves to a billed model now, so it is never picked
// from the catalog, not even when nothing else in it is free or cheaper.
func TestTheOldPresetIsNeverChosen(t *testing.T) {
	t.Parallel()
	old := catalogModel(LegacyPreset, "Former Free Alias", "coding", "0", "0", true)
	choice := FromCatalog([]provider.ModelInfo{old, catalogModel("vendor/paid", "Paid", "chat", "0.00001", "0.00003", true)})
	if choice.Model != "vendor/paid" || choice.Free {
		t.Fatalf("choice = %#v, want the listed paid model", choice)
	}
	if only := FromCatalog([]provider.ModelInfo{old}); only.Model != provider.DefaultModel || !only.Free {
		t.Fatalf("a catalog of only the old preset chose %#v, want the free router", only)
	}
}

// With no catalog a session starts on the free router, which the README
// promises and which cannot be retired under a name written here.
func TestWithNoCatalogASessionStartsOnTheFreeRouter(t *testing.T) {
	t.Parallel()
	for _, policy := range []string{engine.OnFreeExhaustedFree, engine.OnFreeExhaustedPaid, engine.OnFreeExhaustedStop} {
		choice := ApplyFreeExhausted(FromCatalog(provider.FallbackCatalogSeed()), policy)
		if choice.Model != provider.DefaultModel || !choice.Free {
			t.Errorf("under %s the offline list starts a session on %#v, want %s", policy, choice, provider.DefaultModel)
		}
	}
}
