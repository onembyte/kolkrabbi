package startmodel

import (
	"strings"
	"testing"

	"github.com/onembyte/kolkrabbi/internal/provider"
)

func verifiedManifest() provider.ConnectorManifest {
	return provider.ConnectorManifest{Version: 1, Connectors: []provider.Connector{
		{Provider: "anthropic", Plan: "Claude Pro", Name: "claude", Enabled: true, Verified: true},
	}}
}

// A subscription is already paid for. Spending API credit while it sits idle is
// the plainest waste this project can produce, so a session that names no model
// should reach for it first.
func TestAVerifiedSubscriptionIsPreferredOverTheGateway(t *testing.T) {
	t.Parallel()
	choice := PreferSubscription(provider.PlanModelsFrom(provider.VendorCatalogs{}, ""), FromCatalog(sampleCatalog()), verifiedManifest())
	if !strings.Contains(strings.ToLower(choice.Model), "claude") {
		t.Errorf("session chose %q with a verified Claude subscription available", choice.Model)
	}
	if choice.Warning == "" {
		t.Error("the session did not say it had reached for a subscription")
	}
}

// "Listed" is not "enabled", and enabled is not "verified". v1.2.3 made that
// distinction honest in `kolk plans`; routing must not quietly undo it by
// treating a plan nobody signed into as a usable one.
func TestAnUnverifiedConnectorIsNotUsed(t *testing.T) {
	t.Parallel()
	for _, connector := range []provider.Connector{
		{Provider: "anthropic", Plan: "Claude Pro", Name: "claude", Enabled: true, Verified: false},
		{Provider: "anthropic", Plan: "Claude Pro", Name: "claude", Enabled: false, Verified: true},
		{Provider: "anthropic", Plan: "Claude Pro", Name: "claude"},
	} {
		manifest := provider.ConnectorManifest{Version: 1, Connectors: []provider.Connector{connector}}
		choice := PreferSubscription(provider.PlanModelsFrom(provider.VendorCatalogs{}, ""), FromCatalog(sampleCatalog()), manifest)
		if strings.Contains(strings.ToLower(choice.Model), "claude") {
			t.Errorf("a connector that is enabled=%v verified=%v was used anyway",
				connector.Enabled, connector.Verified)
		}
	}
}

// The message names the plan the person pays for, and the model is one that plan
// can open: startup resolves it straight after.
func TestTheSubscriptionNamedIsTheOneSignedInTo(t *testing.T) {
	t.Parallel()
	rows := provider.PlanModelsFrom(provider.VendorCatalogs{}, "")
	seen := map[string]bool{}
	for _, row := range rows {
		if row.Access != "provider CLI" || seen[row.Plan] {
			continue
		}
		seen[row.Plan] = true
		manifest := provider.ConnectorManifest{Version: 1, Connectors: []provider.Connector{
			{Provider: row.Provider, Plan: row.Plan, Name: row.Connector, Enabled: true, Verified: true},
		}}
		choice := PreferSubscription(rows, FromCatalog(sampleCatalog()), manifest)
		if !strings.Contains(choice.Warning, "your "+row.Plan+" subscription ("+choice.Model+")") {
			t.Errorf("signed in to %s, the session says %q", row.Plan, choice.Warning)
		}
		if got, err := provider.ResolvePlanModelFrom(provider.VendorCatalogs{}, choice.Model, manifest); err != nil || got.Plan != row.Plan {
			t.Errorf("%s starts on %s, which resolves to %q (%v)", row.Plan, choice.Model, got.Plan, err)
		}
	}
	if len(seen) < 9 {
		t.Fatalf("only %d plans were tried: %v", len(seen), seen)
	}
}

// A vendor retires models too. A row it no longer lists cannot open a session,
// and a plan's row is not every plan's.
func TestASessionStartsOnlyOnARowItsPlanCanOpen(t *testing.T) {
	t.Parallel()
	signedIn := func(providerName, plan, name string) provider.ConnectorManifest {
		return provider.ConnectorManifest{Version: 1, Connectors: []provider.Connector{
			{Provider: providerName, Plan: plan, Name: name, Enabled: true, Verified: true},
		}}
	}
	codexLists := func(status provider.ModelStatus) []provider.PlanModel {
		return provider.PlanModelsFrom(provider.VendorCatalogs{Vendors: map[string]provider.VendorCatalog{
			"codex": {Vendor: "codex", Models: []provider.DiscoveredModel{{ID: "gpt-6.1-sol", Status: status}}},
		}}, "")
	}
	gateway := FromCatalog(sampleCatalog())
	for name, tc := range map[string]struct {
		rows     []provider.PlanModel
		manifest provider.ConnectorManifest
		want     string
	}{
		"a retired row is passed over":      {codexLists(provider.StatusVerified), signedIn("openai", "ChatGPT Plus", "codex"), "gpt-6.1-sol"},
		"nothing left has answered":         {codexLists(provider.StatusListed), signedIn("openai", "ChatGPT Plus", "codex"), gateway.Model},
		"a dearer plan's row is not theirs": {[]provider.PlanModel{{Provider: "anthropic", Plan: "Claude Max", Connector: "claude", Model: "claude-opus", Access: "provider CLI"}}, signedIn("anthropic", "Claude Pro", "claude"), gateway.Model},
		"a plan kolk has no way into":       {provider.PlanModelsFrom(provider.VendorCatalogs{}, "gemini"), signedIn("google", "Google AI Pro", "gemini"), gateway.Model},
	} {
		if got := PreferSubscription(tc.rows, gateway, tc.manifest); got.Model != tc.want {
			t.Errorf("%s: the session starts on %q, want %q", name, got.Model, tc.want)
		}
	}
	// Paying for a plan and not being on it is worth a sentence, in front of
	// whatever the gateway's choice had to say.
	gateway.Warning = "charges may apply"
	got := PreferSubscription(codexLists(provider.StatusListed), gateway, signedIn("openai", "ChatGPT Plus", "codex"))
	if !strings.HasPrefix(got.Warning, "your ChatGPT Plus subscription no longer lists") || !strings.HasSuffix(got.Warning, "; charges may apply") {
		t.Errorf("the session says %q", got.Warning)
	}
	// A sign-in with no rows here at all, such as Ollama's, is not that case.
	if got := PreferSubscription(provider.PlanModelsFrom(provider.VendorCatalogs{}, ""), gateway, signedIn("ollama", "Ollama Pro", "ollama")); got != gateway {
		t.Errorf("an Ollama sign-in changed the choice to %+v", got)
	}
}

// With no subscription at all, nothing changes: the free-first discovery that
// already exists is still the right answer.
func TestNoSubscriptionLeavesTheChoiceAlone(t *testing.T) {
	t.Parallel()
	withNone := PreferSubscription(provider.PlanModelsFrom(provider.VendorCatalogs{}, ""), FromCatalog(sampleCatalog()), provider.ConnectorManifest{Version: 1})
	direct := FromCatalog(sampleCatalog())
	if withNone.Model != direct.Model {
		t.Errorf("with no connector the session chose %q, want the usual default %q",
			withNone.Model, direct.Model)
	}
}

func sampleCatalog() []provider.ModelInfo {
	m := provider.ModelInfo{ID: "vendor/free:free", Name: "free", ContextLength: 131072,
		SupportedParameters: []string{"tools"}, Description: "coding model"}
	m.Pricing.Prompt, m.Pricing.Completion = "0", "0"
	return []provider.ModelInfo{m}
}
