package provider

import (
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"
)

// PlanModel describes a model and the effort levels exposed by a provider
// subscription CLI. It is metadata only; availability is not authentication.
type PlanModel struct {
	Provider  string
	Plan      string
	Connector string
	Model     string
	Efforts   []string
	Access    string
	// Status is how kolk knows the row: what the vendor listed, what a turn
	// verified, a seed nothing has confirmed, or a name the vendor no longer
	// lists. Empty on the bare seed catalog; DerivePlanModels fills it.
	Status ModelStatus
	// Context is the vendor's context window when discovery reported one.
	Context int
}

var planModelCatalog = []PlanModel{
	// The four Claude rungs. Verified 2026-09-02 against claude 2.1.258 by
	// fire-and-check (docs/plan/04 §model): `--model haiku` and `--model
	// fable` each completed a one-turn `-p` call on a signed-in login, while
	// an invented model returned `[claude-code:unrecognized_model]` with
	// api_error_status 404 and total_cost_usd 0. The CLI's own help lists
	// `--effort (low, medium, high, xhigh, max)`; xhigh is the vendor's
	// spelling of max and is folded, not advertised. Haiku is advertised on
	// Pro — a Max login reaches it through planSupportsModel — and fable on
	// Max, where the vendor sells it.
	{Provider: "anthropic", Plan: "Claude Pro", Connector: "claude", Model: "claude-haiku", Efforts: []string{"low", "medium", "high"}, Access: "provider CLI"},
	{Provider: "anthropic", Plan: "Claude Pro", Connector: "claude", Model: "claude-sonnet", Efforts: []string{"low", "medium", "high"}, Access: "provider CLI"},
	{Provider: "anthropic", Plan: "Claude Max", Connector: "claude", Model: "claude-opus", Efforts: []string{"low", "medium", "high", "max"}, Access: "provider CLI"},
	{Provider: "anthropic", Plan: "Claude Max", Connector: "claude", Model: "claude-fable", Efforts: []string{"low", "medium", "high", "max"}, Access: "provider CLI"},
	// The Codex rows carry the model ids the vendor exposes to ChatGPT plan
	// logins (verified against codex-cli 0.149.1). OpenAI documents the current
	// family as Sol (flagship), Terra (balanced), and Luna (cost-efficient); Plus
	// and Pro can choose all three. The existing Pro-only row is retained as the
	// higher Pro tier. `max` is deliberately not advertised here until the local
	// CLI's accepted effort set is verified separately; the adapter currently
	// accepts low, medium, high, and xhigh.
	{Provider: "openai", Plan: "ChatGPT Plus", Connector: "codex", Model: "gpt-5.6-sol", Efforts: []string{"low", "medium", "high", "xhigh"}, Access: "provider CLI"},
	{Provider: "openai", Plan: "ChatGPT Plus", Connector: "codex", Model: "gpt-5.6-terra", Efforts: []string{"low", "medium", "high", "xhigh"}, Access: "provider CLI"},
	{Provider: "openai", Plan: "ChatGPT Plus", Connector: "codex", Model: "gpt-5.6-luna", Efforts: []string{"low", "medium", "high", "xhigh"}, Access: "provider CLI"},
	{Provider: "openai", Plan: "ChatGPT Pro", Connector: "codex", Model: "gpt-5.6-pro", Efforts: []string{"low", "medium", "high", "xhigh"}, Access: "provider CLI"},
	{Provider: "openai", Plan: "ChatGPT Pro", Connector: "codex", Model: "gpt-5.6-sol", Efforts: []string{"low", "medium", "high", "xhigh"}, Access: "provider CLI"},
	{Provider: "openai", Plan: "ChatGPT Pro", Connector: "codex", Model: "gpt-5.6-terra", Efforts: []string{"low", "medium", "high", "xhigh"}, Access: "provider CLI"},
	{Provider: "openai", Plan: "ChatGPT Pro", Connector: "codex", Model: "gpt-5.6-luna", Efforts: []string{"low", "medium", "high", "xhigh"}, Access: "provider CLI"},
	// Copilot: the vendor picks the model (`auto`) and, on the Free plan,
	// refuses a named one — observed live 2026-09-06 (gpt-5.6-luna and
	// mai-code-1.1-flash were the choices seen). The paid plans carry the same
	// row as a seed until a login on one of them says more. No effort dial on
	// `auto`: the vendor refuses one.
	{Provider: "github", Plan: "Copilot Free", Connector: "copilot", Model: "auto", Access: "provider CLI"},
	{Provider: "github", Plan: "Copilot Pro", Connector: "copilot", Model: "auto", Access: "provider CLI"},
	{Provider: "github", Plan: "Copilot Pro+", Connector: "copilot", Model: "auto", Access: "provider CLI"},
	{Provider: "github", Plan: "Copilot Business", Connector: "copilot", Model: "auto", Access: "provider CLI"},
	{Provider: "github", Plan: "Copilot Enterprise", Connector: "copilot", Model: "auto", Access: "provider CLI"},
	{Provider: "google", Plan: "Google AI Pro", Connector: "gemini", Model: "gemini-2.5-pro", Efforts: []string{"low", "medium", "high"}, Access: "unsupported subscription"},
	{Provider: "google", Plan: "Google AI Pro", Connector: "gemini", Model: "gemini-2.5-flash", Efforts: []string{"low", "medium", "high"}, Access: "unsupported subscription"},
	{Provider: "google", Plan: "Google AI Ultra", Connector: "gemini", Model: "gemini-2.5-pro", Efforts: []string{"low", "medium", "high", "max"}, Access: "unsupported subscription"},
}

// ErrNotAPlanModel distinguishes "the user named an ordinary model" from "the
// user named a plan model that cannot be used yet". Only the second is worth
// stopping a session over.
var ErrNotAPlanModel = errors.New("not a plan model")

// A plan model is usable only when its plan is reachable through a provider
// CLI and the user has already signed into that connector in a terminal
// Kolkrabbi does not own. Resolution always reads the derived catalog
// (ResolvePlanModelFrom); there is no seed-only entry point, because a seed
// row presented as resolvable is the burned-in claim this file exists to end.
func resolvePlanModel(catalog []PlanModel, ref string, manifest ConnectorManifest) (PlanModel, error) {
	wanted := strings.ToLower(strings.TrimSpace(ref))
	if target, ok := subscriptionModelAliases[wanted]; ok {
		wanted = strings.ToLower(target)
	}
	if wanted == "" {
		return PlanModel{}, fmt.Errorf("name a plan model; `/pmodels` lists them")
	}
	qualifier, model := "", wanted
	if plan, rest, ok := strings.Cut(wanted, "/"); ok {
		qualifier, model = plan, rest
	}

	matches := make([]PlanModel, 0, 2)
	for _, candidate := range catalog {
		if strings.ToLower(candidate.Model) != model {
			continue
		}
		// A slash-qualified plan is intentionally different from an ordinary
		// provider/model gateway id such as `openai/gpt-5.6-luna`. Only the
		// human plan name qualifies a subscription row; provider prefixes remain
		// ordinary model references.
		if qualifier != "" && strings.ToLower(candidate.Plan) != qualifier {
			continue
		}
		matches = append(matches, candidate)
	}

	var selected PlanModel
	switch len(matches) {
	case 0:
		return PlanModel{}, fmt.Errorf("%w: no plan model matches %q; `/pmodels` lists them", ErrNotAPlanModel, ref)
	case 1:
		selected = matches[0]
	default:
		// Prefer the exact enabled plan. Overlapping records from one known tier
		// family are resolved below; unrelated products retain their ambiguity.
		enabled := make([]PlanModel, 0, len(matches))
		exact := make([]PlanModel, 0, len(matches))
		for _, candidate := range matches {
			if candidate.Access != "provider CLI" || !connectorEnabledFor(candidate, manifest) {
				continue
			}
			enabled = append(enabled, candidate)
			if connectorExactFor(candidate, manifest) {
				exact = append(exact, candidate)
			}
		}
		if len(exact) == 1 {
			selected = exact[0]
			break
		}
		if preferred, ok := highestKnownSubscriptionTier(exact); ok {
			selected = preferred
			break
		}
		if len(enabled) == 1 {
			selected = enabled[0]
			break
		}
		if preferred, ok := highestKnownSubscriptionTier(enabled); ok {
			selected = preferred
			break
		}
		// Asking someone to choose between plans that are all unusable wastes a
		// round trip. Give the reason now.
		if access, ok := sharedUnusableAccess(matches); ok {
			return PlanModel{}, fmt.Errorf("%s is %s on every plan that offers it, so Kolkrabbi cannot use it",
				matches[0].Model, access)
		}
		qualified := make([]string, 0, len(matches))
		for _, candidate := range matches {
			qualified = append(qualified, candidate.Plan+"/"+candidate.Model)
		}
		return PlanModel{}, fmt.Errorf("%q is offered by more than one plan; name one of %s",
			ref, strings.Join(qualified, ", "))
	}

	if selected.Access != "provider CLI" {
		return PlanModel{}, fmt.Errorf("%s on %s is %s, so Kolkrabbi cannot use it",
			selected.Model, selected.Plan, selected.Access)
	}
	if plan, ok := signedInPlanFor(selected, manifest); ok {
		// The row's plan is where the model is advertised. What is shown and
		// recorded from here on is the plan the person has.
		selected.Plan = plan
		return selected, nil
	}
	return PlanModel{}, fmt.Errorf("%s needs the %s connector; sign in with: /plans login %s %q",
		selected.Model, selected.Connector, selected.Provider, selected.Plan)
}

// highestKnownSubscriptionTier resolves overlapping records only when they
// are tiers of the same provider model through the same connector. This makes
// stale Plus+Pro manifests deterministic without guessing between unrelated
// products that happen to use the same model ID. Every candidate must belong
// to a tier hierarchy we know; otherwise the caller retains the ambiguity.
func highestKnownSubscriptionTier(candidates []PlanModel) (PlanModel, bool) {
	if len(candidates) < 2 {
		return PlanModel{}, false
	}
	first := candidates[0]
	selected := first
	highest := -1
	for _, candidate := range candidates {
		if !strings.EqualFold(candidate.Provider, first.Provider) ||
			!strings.EqualFold(candidate.Connector, first.Connector) ||
			!strings.EqualFold(candidate.Model, first.Model) {
			return PlanModel{}, false
		}
		rank, ok := subscriptionTierRank(candidate.Provider, candidate.Plan)
		if !ok {
			return PlanModel{}, false
		}
		if rank > highest {
			selected = candidate
			highest = rank
		}
	}
	return selected, true
}

// Runs reports whether this connector's sign-in can open a row: kolk has a way
// in, the vendor still lists the model, and the plan covers the row's tier.
func (c Connector) Runs(row PlanModel) bool {
	return c.covers(row) && row.Access == "provider CLI" && row.Status != StatusGone
}

func (c Connector) covers(row PlanModel) bool {
	return c.Enabled && c.Provider == row.Provider && c.Name == row.Connector &&
		planSupportsModel(c.Plan, row.Plan, row.Provider)
}

func connectorEnabledFor(model PlanModel, manifest ConnectorManifest) bool {
	_, ok := signedInPlanFor(model, manifest)
	return ok
}

// signedInPlanFor names the signed-in plan that serves a row: the row's own
// when the person has it, otherwise the first that covers it.
func signedInPlanFor(model PlanModel, manifest ConnectorManifest) (string, bool) {
	if connectorExactFor(model, manifest) {
		return model.Plan, true
	}
	for _, connector := range manifest.Connectors {
		if connector.covers(model) {
			return connector.Plan, true
		}
	}
	return "", false
}

func connectorExactFor(model PlanModel, manifest ConnectorManifest) bool {
	for _, connector := range manifest.Connectors {
		if connector.Provider == model.Provider && connector.Plan == model.Plan &&
			connector.Name == model.Connector && connector.Enabled {
			return true
		}
	}
	return false
}

// planSupportsModel keeps the plan matrix honest without pretending that a
// higher subscription tier cannot use a model offered on a lower tier. The
// connector stores the tier the user actually signed into; the catalog row
// stores the tier under which a model is advertised.
func planSupportsModel(connectorPlan, modelPlan, provider string) bool {
	if strings.EqualFold(connectorPlan, modelPlan) {
		return true
	}
	connectorRank, ok := subscriptionTierRank(provider, connectorPlan)
	if !ok {
		return false
	}
	modelRank, ok := subscriptionTierRank(provider, modelPlan)
	return ok && connectorRank >= modelRank
}

func subscriptionTierRank(provider, plan string) (int, bool) {
	provider = strings.ToLower(strings.TrimSpace(provider))
	plan = strings.ToLower(strings.TrimSpace(plan))
	switch provider {
	case "anthropic":
		switch plan {
		case "claude pro":
			return 1, true
		case "claude max":
			return 2, true
		}
	case "openai":
		switch plan {
		case "chatgpt plus":
			return 1, true
		case "chatgpt pro":
			return 2, true
		}
	}
	return 0, false
}

// sharedUnusableAccess reports the one reason every candidate is unusable, when
// they all share it.
func sharedUnusableAccess(matches []PlanModel) (string, bool) {
	access := matches[0].Access
	for _, candidate := range matches {
		if candidate.Access != access || candidate.Access == "provider CLI" {
			return "", false
		}
	}
	return access, true
}

// planEffortOrder is the canonical effort ladder, cheapest first. It mirrors
// the engine's levels without importing them: a plan catalog is domain data and
// cannot depend on the engine that consumes it.
var planEffortOrder = []string{"low", "medium", "high", "max", "ultra"}

// EffortForPlan maps a session's effort onto the closest level a plan actually
// offers and reports whether it had to move. A plan that advertises nothing is
// left alone, and the result is never more expensive than what was asked for:
// when nothing at or below the request is offered, the cheapest level wins
// rather than the nearest one.
func EffortForPlan(effort string, offered []string) (string, bool) {
	if effort == "" || len(offered) == 0 {
		return effort, false
	}
	rank := func(level string) int {
		// Codex calls the shared maximum capability xhigh. It is a provider
		// spelling, not a fifth rung: translating between it and max must not
		// be reported as a downgrade.
		if strings.EqualFold(strings.TrimSpace(level), "xhigh") {
			level = "max"
		}
		for i, name := range planEffortOrder {
			if strings.EqualFold(name, strings.TrimSpace(level)) {
				return i
			}
		}
		return -1
	}
	// An exact spelling the vendor offers wins before any folding. Claude
	// lists xhigh and max as two levels; folding both to the same rank and
	// returning the first one offered moved a user's `max` to `xhigh` the
	// moment discovery filled the catalog (F7.3 found it; F3.2 had only been
	// proven at the adapter, below this call).
	for _, level := range offered {
		if strings.EqualFold(strings.TrimSpace(level), strings.TrimSpace(effort)) {
			return level, false
		}
	}
	wanted := rank(effort)
	best, bestRank := "", -1
	lowest, lowestRank := "", len(planEffortOrder)
	for _, level := range offered {
		at := rank(level)
		if at < 0 {
			continue
		}
		if wanted >= 0 && at == wanted {
			return level, false
		}
		if at < lowestRank {
			lowest, lowestRank = level, at
		}
		if wanted >= 0 && at <= wanted && at > bestRank {
			best, bestRank = level, at
		}
	}
	if best != "" {
		return best, true
	}
	if lowest != "" {
		return lowest, true
	}
	return effort, false
}

// DerivePlanModels is the plan catalog as the vendors describe it: the seed
// rows above, corrected by what each vendor's catalog said when it was last
// asked. No row here is true because it is in the source.
//
// For a vendor that was asked: a seed row the vendor lists keeps its tiers
// and takes the vendor's efforts, context, and status; a seed row the vendor
// no longer lists becomes `gone`; a model the vendor lists and the seed never
// heard of carries no tier, so it is added on every tier the seed uses for
// that connector only once a turn has verified it (V34.4a, the owner's
// conservative default) — until then it is reachable by name on the plan the
// signed-in connector has (ResolvePlanModelFrom) and is a row nowhere. For a
// vendor nobody has asked, the seed rows stand, marked `unverified` except
// where a turn has already proved one.
func DerivePlanModels(store VendorCatalogs) []PlanModel {
	out := make([]PlanModel, 0, len(planModelCatalog)+8)
	tiers := map[string][]string{}
	tierSeen := map[string]bool{}
	for _, seed := range planModelCatalog {
		key := seed.Connector + "\x00" + seed.Plan
		if !tierSeen[key] {
			tierSeen[key] = true
			tiers[seed.Connector] = append(tiers[seed.Connector], seed.Plan)
		}
	}
	listed := map[string]bool{}
	for _, seed := range planModelCatalog {
		row := seed
		row.Status = StatusUnverified
		if discovered, ok := store.Vendors[seed.Connector].Find(seed.Model); ok {
			row.Status = discovered.Status
			if len(discovered.Efforts) > 0 {
				row.Efforts = append([]string(nil), discovered.Efforts...)
			}
			row.Context = discovered.Context
			listed[seed.Connector+"\x00"+strings.ToLower(seed.Model)] = true
		} else if _, asked := store.Listing(seed.Connector); asked && seed.Access == "provider CLI" {
			row.Status = StatusGone
		}
		out = append(out, row)
	}
	// Sorted, because startup takes the first row a plan can open: map order
	// would start the same machine on a different vendor from run to run.
	for _, connector := range slices.Sorted(maps.Keys(store.Vendors)) {
		catalog, plans := store.Vendors[connector], tiers[connector]
		if len(plans) == 0 {
			continue
		}
		providerName := ""
		for _, seed := range planModelCatalog {
			if seed.Connector == connector {
				providerName = seed.Provider
				break
			}
		}
		for _, discovered := range catalog.Visible() {
			if listed[connector+"\x00"+strings.ToLower(discovered.ID)] {
				continue
			}
			// The vendor named it; nobody has seen it answer. A tier row would be
			// a claim about plans the catalog knows nothing of.
			if discovered.Status != StatusVerified {
				continue
			}
			for _, plan := range plans {
				out = append(out, PlanModel{
					Provider: providerName, Plan: plan, Connector: connector, Model: discovered.ID,
					Efforts: append([]string(nil), discovered.Efforts...), Access: "provider CLI",
					Status: discovered.Status, Context: discovered.Context,
				})
			}
		}
	}
	return out
}

// PlanModelsFrom is PlanModels over the derived catalog.
func PlanModelsFrom(store VendorCatalogs, filter string) []PlanModel {
	return filterPlanModels(DerivePlanModels(store), filter)
}

func filterPlanModels(catalog []PlanModel, filter string) []PlanModel {
	filter = strings.ToLower(strings.TrimSpace(filter))
	out := make([]PlanModel, 0, len(catalog))
	for _, model := range catalog {
		if filter != "" &&
			!strings.Contains(strings.ToLower(model.Provider), filter) &&
			!strings.Contains(strings.ToLower(model.Plan), filter) &&
			!strings.Contains(strings.ToLower(model.Connector), filter) &&
			!strings.Contains(strings.ToLower(model.Model), filter) &&
			!strings.Contains(strings.ToLower(model.Access), filter) {
			continue
		}
		out = append(out, model)
	}
	return out
}

// ErrModelGone is wrapped when a reference names a model the vendor no longer
// lists. It is not ErrNotAPlanModel: the user named something kolk knew, and
// the answer is what happened to it, not "use the gateway".
var ErrModelGone = errors.New("the vendor no longer lists this model")

// ResolvePlanModelFrom is ResolvePlanModel over the derived catalog. A
// reference whose every match is `gone` is refused with the vendor named,
// so the user learns the model was retired rather than that it never existed.
func ResolvePlanModelFrom(store VendorCatalogs, ref string, manifest ConnectorManifest) (PlanModel, error) {
	derived := DerivePlanModels(store)
	live := make([]PlanModel, 0, len(derived))
	var gone []PlanModel
	for _, model := range derived {
		if model.Status == StatusGone {
			gone = append(gone, model)
			continue
		}
		live = append(live, model)
	}
	resolved, err := resolvePlanModel(live, ref, manifest)
	if err == nil || !errors.Is(err, ErrNotAPlanModel) {
		return resolved, err
	}
	wanted := strings.ToLower(strings.TrimSpace(ref))
	if _, rest, ok := strings.Cut(wanted, "/"); ok {
		wanted = rest
	}
	if row, handled, err := resolveDiscoveredByName(store, wanted, manifest); handled {
		return row, err
	}
	for _, model := range gone {
		if strings.ToLower(model.Model) != wanted {
			continue
		}
		version := ""
		if catalog, ok := store.Vendors[model.Connector]; ok && catalog.VendorVersion != "" {
			version = " " + catalog.VendorVersion
		}
		return PlanModel{}, fmt.Errorf("%w: %s%s does not list %s; `/models` shows what it does",
			ErrModelGone, model.Connector, version, model.Model)
	}
	return resolved, err
}

// resolveDiscoveredByName is how a discovered model with no tier row is
// reached before a turn verifies it: by name, on the plan the vendor's enabled
// connector is signed into — the one plan known to see the vendor's catalog.
// Not signed in, the answer names the connector; it is never a keyed model.
// handled is false when no known vendor lists the name.
func resolveDiscoveredByName(store VendorCatalogs, wanted string, manifest ConnectorManifest) (PlanModel, bool, error) {
	for connector, catalog := range store.Vendors {
		discovered, ok := catalog.Find(wanted)
		if !ok || discovered.Hidden || discovered.Status == StatusGone {
			continue
		}
		providerName := ""
		for _, seed := range planModelCatalog {
			if seed.Connector == connector {
				providerName = seed.Provider
				break
			}
		}
		if providerName == "" {
			continue
		}
		for _, signedIn := range manifest.Connectors {
			if signedIn.Provider != providerName || signedIn.Name != connector || !signedIn.Enabled {
				continue
			}
			return PlanModel{
				Provider: providerName, Plan: signedIn.Plan, Connector: connector, Model: discovered.ID,
				Efforts: append([]string(nil), discovered.Efforts...), Access: "provider CLI",
				Status: discovered.Status, Context: discovered.Context,
			}, true, nil
		}
		return PlanModel{}, true, fmt.Errorf("%s needs the %s connector; sign in with: /plans login %s",
			discovered.ID, connector, providerName)
	}
	return PlanModel{}, false, nil
}
