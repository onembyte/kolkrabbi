package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/onembyte/kolkrabbi/internal/provider"
	"github.com/onembyte/kolkrabbi/internal/tui"
)

// openrouter/auto is billed at the price of the model it picks, and OpenRouter
// lists it at -1. Every place a session says or uses "free" has to agree.
func TestASessionNeverTreatsTheAutoRouterAsFree(t *testing.T) {
	t.Parallel()
	dirs := storeFirstRunKey(t)
	listed := func(id, price string) provider.ModelInfo {
		m := provider.ModelInfo{ID: id, Name: id, Description: "coding", ContextLength: 131072, SupportedParameters: []string{"tools"}}
		m.Pricing.Prompt, m.Pricing.Completion = price, price
		return m
	}
	catalog := []provider.ModelInfo{
		listed("openrouter/auto", "-1"), listed("vendor/one:free", "0"), listed("vendor/two:free", "0"),
	}
	body, err := json.Marshal(provider.CatalogCache{Version: 1, CachedAt: time.Now(), Models: catalog})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Dir(dirs.CatalogFile()), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(dirs.CatalogFile(), body, 0o600); err != nil {
		t.Fatal(err)
	}
	a, _, _ := newTestApp(t, "")
	t.Cleanup(a.joinBackground)
	agent, err := a.newAgent(context.Background(), &options{})
	if err != nil {
		t.Fatal(err)
	}

	if want := []string{"vendor/one:free", "vendor/two:free"}; !slices.Equal(agent.FreeModels, want) {
		t.Errorf("a rate-limited free run can rotate through %v, want %v", agent.FreeModels, want)
	}
	rows := tuiModels(context.Background(), a, agent)
	if row, ok := rowByID(rows, "openrouter/auto"); !ok || row.Cost != tui.CostMetered {
		t.Errorf("the picker shows openrouter/auto as %q (listed: %v), want %q", row.Cost, ok, tui.CostMetered)
	}
	if row, ok := rowByID(rows, "vendor/one:free"); !ok || row.Cost != tui.CostFree {
		t.Errorf("the picker shows a free model as %q (listed: %v)", row.Cost, ok)
	}

	var out bytes.Buffer
	renderModelCatalog(&out, slices.Clone(catalog), "")
	lines := strings.Split(strings.TrimSpace(out.String()), "\n")
	last := lines[len(lines)-1]
	if !strings.HasPrefix(last, "openrouter/auto ") || !strings.Contains(last, "billed at the price of the model it picks") {
		t.Errorf("the model list ends with %q, want openrouter/auto after the free models, with how it is billed", last)
	}
}
