package agentcli

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/onembyte/kolkrabbi/internal/provider"
)

// ClaudePreviewLister previews Claude Code's models from the gateway catalog.
//
// The CLI has no catalog command, and a valid name can only be confirmed by
// spending a turn (`--max-turns 0` still spends one; measured 2026-09-02).
// The owner's rule for a vendor like that: get the exact names from the
// gateway, show them with the vendor's efforts before the first prompt, and
// let the first prompt be the verification. The gateway lists Anthropic's
// exact ids — `anthropic/claude-fable-5`, `claude-opus-5`, `claude-sonnet-5`,
// `claude-haiku-4.5` — while the CLI takes a family alias (`fable`, `opus`,
// `sonnet`, `haiku`) and resolves it to the latest of that family. So a row is
// a family alias plus separate pinned-version rows. Aliases retain newest-first
// exact ids and the largest context; pinned rows carry only their own context.
// Gateway dotted versions are translated to the vendor's hyphenated full IDs.
//
// Only families the CLI's own help names are rows. A family the gateway
// carries and the CLI does not is not invented here; it is nothing until a
// turn proves the CLI takes it.
type ClaudePreviewLister struct {
	Gateway []provider.ModelInfo
	// Version is `claude --version`, recorded so a row says which CLI it was
	// previewed for. Empty when not asked.
	Version string
	Now     func() time.Time
}

// claudeFamilies is the order the vendor's own picker ranks them, strongest
// first — the same order as the engine's ladder. Rank 1 is the top.
var claudeFamilies = []string{"fable", "opus", "sonnet", "haiku"}

func (l ClaudePreviewLister) Discover(context.Context) (provider.VendorCatalog, error) {
	if len(l.Gateway) == 0 {
		return provider.VendorCatalog{}, fmt.Errorf("claude: no gateway catalog to preview from")
	}
	now := time.Now
	if l.Now != nil {
		now = l.Now
	}
	type member struct {
		id      string
		display string
		version float64
		context int
	}
	families := map[string][]member{}
	for _, model := range l.Gateway {
		id := strings.ToLower(strings.TrimSpace(model.ID))
		// Variants — `:batch`, `:thinking`, `-fast` — are the same model under
		// a different bill or speed, not something the CLI alias resolves to.
		// The family patterns end at the version, so they never match; that
		// is the guard, and the test asserts it.
		family, version, ok := claudeFamily(id)
		if !ok {
			continue
		}
		families[family] = append(families[family], member{id: model.ID, display: model.Name, version: version, context: model.ContextLength})
	}
	catalog := provider.VendorCatalog{
		Vendor:        "claude",
		Source:        "gateway preview of anthropic/claude-*, family aliases and pinned versions",
		VendorVersion: l.Version,
		FetchedAt:     now(),
	}
	for rank, family := range claudeFamilies {
		members := families[family]
		if len(members) == 0 {
			continue
		}
		sort.SliceStable(members, func(i, j int) bool { return members[i].version > members[j].version })
		row := provider.DiscoveredModel{
			ID:      "claude-" + family,
			Display: family,
			Efforts: ClaudeEfforts(),
			Rank:    rank + 1,
			Status:  provider.StatusUnverified,
		}
		for _, m := range members {
			row.ExactIDs = append(row.ExactIDs, m.id)
			if m.context > row.Context {
				row.Context = m.context
			}
		}
		catalog.Models = append(catalog.Models, row)
		seen := map[string]bool{}
		for _, m := range members {
			id := strings.ReplaceAll(strings.TrimPrefix(strings.ToLower(strings.TrimSpace(m.id)), "anthropic/"), ".", "-")
			if seen[id] {
				continue
			}
			seen[id] = true
			display := m.display
			if display == "" {
				display = id
			}
			// No cost/capability rank is inferred for pinned versions. The
			// vendor's next real turn, not catalog discovery, verifies access.
			catalog.Models = append(catalog.Models, provider.DiscoveredModel{
				ID: id, Display: display, ExactIDs: []string{m.id},
				Efforts: ClaudeEfforts(), Context: m.context, Status: provider.StatusUnverified,
			})
		}
	}
	if len(catalog.Models) == 0 {
		return provider.VendorCatalog{}, fmt.Errorf("claude: the gateway catalog carries no anthropic/claude-* family the CLI names")
	}
	return catalog, nil
}

// claudeFamily reads the family and the version out of a gateway id. Anthropic has
// used both spellings: `claude-<family>-<version>` today, and
// `claude-<version>-<family>` for the 3.x generation.
func claudeFamily(id string) (family string, version float64, ok bool) {
	name, _ := strings.CutPrefix(id, "anthropic/claude-")
	first, second, _ := strings.Cut(name, "-")
	if isVersion(first) {
		first, second = second, first
	}
	if name == id || !slices.Contains(claudeFamilies, first) || !isVersion(second) {
		return "", 0, false
	}
	return first, parseVersion(second), true
}

// isVersion reports whether text is digits and dots, and begins with a digit.
func isVersion(text string) bool {
	return text != "" && text[0] != '.' && strings.Trim(text, "0123456789.") == ""
}

// parseVersion orders `5`, `4.8`, `4.5`, `3.5` as numbers. A second dot
// (`4.5.1`) is dropped rather than refused: ordering is all this is for.
func parseVersion(raw string) float64 {
	parts := strings.SplitN(raw, ".", 3)
	if len(parts) > 2 {
		raw = parts[0] + "." + parts[1]
	}
	v, err := strconv.ParseFloat(raw, 64)
	if err != nil {
		return 0
	}
	return v
}

// IsModelRefusal reports whether a Claude turn failed because the vendor did
// not recognise the model it was asked for — the one failure that is
// information about the catalog rather than about the turn. It matches the
// vendor's own phrasing (`[claude-code:unrecognized_model]` on stderr; "There's
// an issue with the selected model … It may not exist" in the result), and
// nothing looser: a false positive would retire a model over a network error.
func IsModelRefusal(err error) bool {
	if err == nil {
		return false
	}
	text := strings.ToLower(err.Error())
	if strings.Contains(text, "unrecognized_model") {
		return true
	}
	return strings.Contains(text, "issue with the selected model") && strings.Contains(text, "may not exist")
}

// errModelRefused is exported for callers that want to construct the case in
// a test without reproducing vendor prose.
var errModelRefused = errors.New("[claude-code:unrecognized_model]")
