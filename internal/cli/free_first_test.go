package cli

import (
	"context"
	"strings"
	"testing"

	"github.com/onembyte/kolkrabbi/internal/cli/startmodel"
	"github.com/onembyte/kolkrabbi/internal/config"
	"github.com/onembyte/kolkrabbi/internal/engine"
	"github.com/onembyte/kolkrabbi/internal/provider"
)

// B12.13b/c. The order end to end: free first, a subscription only once one is
// actually available, and free again when there is not. These run through
// newAgent rather than the choice function, because that is where an earlier
// version of this quietly undid itself.
func TestTheStartingOrderHoldsEndToEnd(t *testing.T) {
	t.Parallel()
	t.Run("no subscription leaves the session free", func(t *testing.T) {
		storeFirstRunKey(t)
		a, _, _ := newTestApp(t, "")
		a.chooseDefault = func([]provider.ModelInfo) startmodel.Choice {
			return startmodel.Choice{Model: "vendor/free:free", Free: true}
		}
		agent, err := a.newAgent(context.Background(), &options{})
		if err != nil {
			t.Fatal(err)
		}
		if agent.Model != "vendor/free:free" {
			t.Fatalf("with no subscription the session chose %q, want the free model", agent.Model)
		}
	})

	t.Run("a subscription that has answered comes first, and the free model waits behind it", func(t *testing.T) {
		dirs := storeFirstRunKey(t)
		if err := provider.SaveConnector(context.Background(), dirs.ConnectorsFile(), provider.Connector{
			Provider: "anthropic", Plan: "Claude Max", Name: "claude",
			LoginOwner: "provider-cli", Enabled: true, Verified: true,
		}); err != nil {
			t.Fatal(err)
		}
		a, _, errOut := newTestApp(t, "")
		a.chooseDefault = func([]provider.ModelInfo) startmodel.Choice {
			return startmodel.Choice{Model: "vendor/free:free", Free: true}
		}
		agent, err := a.newAgent(context.Background(), &options{})
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(agent.Model, "claude") {
			t.Fatalf("with a verified subscription the session chose %q", agent.Model)
		}
		if !strings.Contains(errOut.String(), "subscription ("+agent.Model+")") {
			t.Errorf("the session did not say it is on the subscription: %q", errOut.String())
		}
		if got := agent.MeteredModel(); got != "vendor/free:free" {
			t.Errorf("when the subscription runs out the run falls back to %q, want the gateway's choice", got)
		}
	})

	t.Run("stop actually stops rather than substituting the router", func(t *testing.T) {
		dirs := storeFirstRunKey(t)
		if err := config.Save(dirs.ConfigFile(), &config.Config{
			Routing: config.RoutingSettings{OnFreeExhausted: engine.OnFreeExhaustedStop},
		}); err != nil {
			t.Fatal(err)
		}
		a, _, _ := newTestApp(t, "")
		a.chooseDefault = func([]provider.ModelInfo) startmodel.Choice {
			return startmodel.Choice{Model: "paid/cheap"}
		}
		_, err := a.newAgent(context.Background(), &options{})
		if err == nil {
			t.Fatal("`stop` started a session anyway; a policy that silently substitutes is not a policy")
		}
		if !strings.Contains(err.Error(), "routing.on_free_exhausted") {
			t.Errorf("refusal %q does not name the setting that changes it", err)
		}
	})
}
