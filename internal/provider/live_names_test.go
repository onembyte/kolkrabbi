package provider_test

import (
	"context"
	"os"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/onembyte/kolkrabbi/internal/provider"
)

// Vendors retire models, and a name written in the source does not notice.
// `make model-names` asks OpenRouter's public list, with no key and no charge.
// The ordinary suite never goes online.
func TestEveryShortcutIsStillListed(t *testing.T) {
	t.Parallel()
	if os.Getenv("KOLK_LIVE_MODEL_NAMES") == "" {
		t.Skip("asks OpenRouter; run `make model-names`")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	models, err := provider.NewCompatibleClient(provider.DefaultBaseURL).ListModels(ctx)
	if err != nil {
		t.Fatal(err)
	}
	for shortcut, id := range provider.StandardModelAliases {
		vendor, _, gateway := strings.Cut(id, "/")
		if !gateway || strings.HasPrefix(vendor, "ChatGPT ") {
			continue // a subscription's own model, which its CLI answers for
		}
		at := slices.IndexFunc(models, func(m provider.ModelInfo) bool { return m.ID == id })
		switch {
		case at < 0:
			t.Errorf("%s means %s, which OpenRouter no longer lists", shortcut, id)
		case !provider.SupportsTools(models[at]):
			t.Errorf("%s means %s, which cannot call tools", shortcut, id)
		}
	}
}
