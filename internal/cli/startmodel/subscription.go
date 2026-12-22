package startmodel

import (
	"fmt"

	"github.com/onembyte/kolkrabbi/internal/provider"
)

// PreferSubscription picks the session's model, reaching for a subscription
// before the gateway.
//
// A subscription is already paid for. Spending API credit while it sits idle is
// the plainest waste this project can produce, and until now nothing in model
// selection knew connectors existed: a machine with a signed-in Claude plan
// still started on a free gateway model and billed metered ones when it needed
// something stronger.
//
// **Enabled and verified, never merely listed.** `kolk plans` shows every plan
// in the matrix, and v1.2.3 made the difference honest: `listed` means it is in
// the matrix with nothing configured here. Routing must not undo that by
// treating a plan nobody signed into as a usable one — a connector that has
// never answered a turn is a promise, not a capability.
//
// It takes the choice already made rather than re-deriving it: startup injects
// its own chooser, and calling the real one again from here would ignore that
// seam — which is exactly how this first broke two existing tests.
//
// A subscription whose every model the vendor has retired is passed over, and
// that is said: the person is paying for it and the session is not on it.
func PreferSubscription(catalog []provider.PlanModel, fallback Choice, manifest provider.ConnectorManifest) Choice {
	row, plan, ok := firstOpenRow(catalog, manifest)
	if ok {
		return Choice{
			Model: row.Model,
			Free:  true, // to the user: already paid for, so this turn costs nothing new
			Warning: fmt.Sprintf("using your %s subscription (%s); `/model` picks a gateway model instead",
				plan, row.Model),
		}
	}
	if plan != "" {
		note := fmt.Sprintf("your %s subscription no longer lists a model kolk can start on; `/models` shows what it has", plan)
		if fallback.Warning != "" {
			note += "; " + fallback.Warning
		}
		fallback.Warning = note
	}
	return fallback
}

// firstOpenRow returns the first row a verified connector can open and the plan
// the person signed in to. With no such row, plan names a subscription whose
// rows were all retired, or is empty.
//
// The order is the plan catalogue's, so the answer is stable: two runs on one
// machine choose the same model, and a session nobody can predict is a session
// nobody trusts.
func firstOpenRow(catalog []provider.PlanModel, manifest provider.ConnectorManifest) (row provider.PlanModel, plan string, ok bool) {
	for _, row := range catalog {
		for _, connector := range manifest.Connectors {
			if !connector.Verified {
				continue
			}
			if connector.Runs(row) {
				return row, connector.Plan, true
			}
			if row.Status == provider.StatusGone && connector.Enabled && connector.Name == row.Connector {
				plan = connector.Plan
			}
		}
	}
	return provider.PlanModel{}, plan, false
}
