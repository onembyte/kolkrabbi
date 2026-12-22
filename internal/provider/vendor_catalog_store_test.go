package provider

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/onembyte/kolkrabbi/internal/lock"
)

func TestVendorCatalogStoreRoundTripsAndStartsEmpty(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "vendor-models.json")
	store, err := LoadVendorCatalogs(path)
	if err != nil || len(store.Vendors) != 0 {
		t.Fatalf("missing file = %+v, %v; want an empty store", store, err)
	}
	store.Replace(VendorCatalog{Vendor: "codex", Source: "codex debug models", Models: []DiscoveredModel{{ID: "gpt-5.6-sol", Rank: 1, Status: StatusListed}}})
	if err := SaveVendorCatalogs(path, store); err != nil {
		t.Fatal(err)
	}
	again, err := LoadVendorCatalogs(path)
	if err != nil {
		t.Fatal(err)
	}
	if sol, ok := again.Vendors["codex"].Find("gpt-5.6-sol"); !ok || sol.Rank != 1 || sol.Status != StatusListed {
		t.Fatalf("reloaded = %+v", again.Vendors["codex"])
	}
	if err := os.WriteFile(path, []byte("{not json"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadVendorCatalogs(path); err == nil {
		t.Fatal("a corrupt catalog file loaded as empty; it would forget every verification")
	}
}

// A turn is the proof. Verify promotes the row the turn asked for and records
// the exact id the vendor answered on; a row nobody listed is created; a
// refusal by name marks a listed row gone and says nothing about unknown names.
func TestATurnPromotesAndARefusalRetires(t *testing.T) {
	t.Parallel()
	at := time.Date(2026, 9, 2, 12, 0, 0, 0, time.UTC)
	var store VendorCatalogs
	store.Replace(VendorCatalog{Vendor: "claude", Source: "gateway preview", Models: []DiscoveredModel{
		{ID: "claude-fable", ExactIDs: []string{"anthropic/claude-fable-5"}, Status: StatusUnverified},
		{ID: "claude-haiku", Status: StatusUnverified},
	}})

	store.Verify("claude", "claude-fable", "claude-fable-5-20260801", at)
	fable, _ := store.Vendors["claude"].Find("claude-fable")
	if fable.Status != StatusVerified || strings.Join(fable.ExactIDs, ",") != "claude-fable-5-20260801,anthropic/claude-fable-5" {
		t.Fatalf("after a turn: %+v, want verified with the vendor's resolved id first", fable)
	}
	if haiku, _ := store.Vendors["claude"].Find("claude-haiku"); haiku.Status != StatusUnverified {
		t.Fatalf("a turn on fable changed haiku: %+v", haiku)
	}

	store.Verify("codex", "gpt-5.6-luna", "", at)
	if luna, ok := store.Vendors["codex"].Find("gpt-5.6-luna"); !ok || luna.Status != StatusVerified || !store.Vendors["codex"].FetchedAt.Equal(at) {
		t.Fatalf("a turn on a vendor never previewed left no record: %+v", store.Vendors["codex"])
	}

	if !store.Gone("claude", "claude-haiku") {
		t.Fatal("a refusal of a listed name was not recorded")
	}
	if haiku, _ := store.Vendors["claude"].Find("claude-haiku"); haiku.Status != StatusGone {
		t.Fatalf("refused row = %+v, want gone", haiku)
	}
	if store.Gone("claude", "claude-nope") || store.Gone("gemini", "x") {
		t.Fatal("a refusal of a name nobody listed was recorded as catalog information")
	}
}

// A new discovery replaces a vendor's rows but never un-proves a turn: a row
// the listing still names keeps verified and its exact ids; a row the listing
// dropped is kept as gone so its user is told, not left wondering.
func TestReplaceCarriesVerificationForwardAndRetiresTheDropped(t *testing.T) {
	t.Parallel()
	var store VendorCatalogs
	store.Replace(VendorCatalog{Vendor: "codex", Models: []DiscoveredModel{
		{ID: "gpt-5.6-sol", Status: StatusListed}, {ID: "gpt-5.6-pro", Status: StatusListed},
	}})
	store.Verify("codex", "gpt-5.6-sol", "gpt-5.6-sol", time.Now())
	store.Verify("codex", "gpt-5.6-pro", "", time.Now())

	store.Replace(VendorCatalog{Vendor: "codex", Models: []DiscoveredModel{
		{ID: "gpt-5.6-sol", Rank: 1, Status: StatusListed}, {ID: "gpt-5.7", Rank: 0, Status: StatusListed},
	}})
	sol, _ := store.Vendors["codex"].Find("gpt-5.6-sol")
	if sol.Status != StatusVerified || sol.Rank != 1 || strings.Join(sol.ExactIDs, ",") != "gpt-5.6-sol" {
		t.Fatalf("sol after re-discovery = %+v, want still verified with the new rank", sol)
	}
	pro, ok := store.Vendors["codex"].Find("gpt-5.6-pro")
	if !ok || pro.Status != StatusGone {
		t.Fatalf("a model the vendor stopped listing = %+v, %v; want kept as gone", pro, ok)
	}
	if new, ok := store.Vendors["codex"].Find("gpt-5.7"); !ok || new.Status != StatusListed {
		t.Fatalf("new row = %+v", new)
	}
	var visible []string
	for _, model := range store.Vendors["codex"].Visible() {
		visible = append(visible, model.ID)
	}
	if got := strings.Join(visible, ","); got != "gpt-5.6-sol,gpt-5.7" {
		t.Fatalf("visible = %s, want the gone row out of sight", got)
	}
}

// One answer proves one model. It is not the vendor saying what it has, so it
// retires nothing: opus was refused with "claude does not list claude-opus" by a
// file holding a single answer on haiku and no list at all.
func TestAnAnswerIsNotAList(t *testing.T) {
	t.Parallel()
	max := ConnectorManifest{Connectors: []Connector{{Provider: "anthropic", Plan: "Claude Max", Name: "claude", Enabled: true}}}
	var answered VendorCatalogs
	answered.Verify("claude", "claude-haiku", "claude-haiku-5-5", time.Now())
	// The file such a machine already has, written before this was fixed.
	path := filepath.Join(t.TempDir(), "vendor-models.json")
	if err := os.WriteFile(path, []byte(`{"version":1,"vendors":{"claude":{"vendor":"claude","source":"verified by a turn",
		"fetched_at":"2026-12-22T10:00:00Z","models":[{"id":"claude-haiku","exact_ids":["claude-haiku-5-5"],"status":"verified"}]}}}`), 0o600); err != nil {
		t.Fatal(err)
	}
	onDisk, err := LoadVendorCatalogs(path)
	if err != nil {
		t.Fatal(err)
	}
	for name, store := range map[string]VendorCatalogs{"fresh": answered, "already on disk": onDisk} {
		if _, asked := store.Listing("claude"); asked {
			t.Errorf("%s: one answer reads as the vendor's list", name)
		}
		want := map[string]ModelStatus{"claude-haiku": StatusVerified, "claude-sonnet": StatusUnverified, "claude-opus": StatusUnverified, "claude-fable": StatusUnverified}
		for _, row := range PlanModelsFrom(store, "claude") {
			if row.Status != want[row.Model] || len(row.Efforts) == 0 {
				t.Errorf("%s: %s is %q with efforts %v, want %q", name, row.Model, row.Status, row.Efforts, want[row.Model])
			}
		}
		if _, err := ResolvePlanModelFrom(store, "claude-opus", max); err != nil {
			t.Errorf("%s: opus is refused: %v", name, err)
		}
		// The list, when it comes, is believed, and the answer is kept.
		store.Replace(VendorCatalog{Vendor: "claude", Source: "gateway preview", Models: []DiscoveredModel{
			{ID: "claude-haiku", Status: StatusUnverified}, {ID: "claude-sonnet", Status: StatusUnverified},
		}})
		listing, asked := store.Listing("claude")
		if haiku, _ := listing.Find("claude-haiku"); !asked || haiku.Status != StatusVerified {
			t.Errorf("%s: after the list arrived: asked %t, haiku %+v", name, asked, haiku)
		}
		if _, err := ResolvePlanModelFrom(store, "claude-opus", max); !errors.Is(err, ErrModelGone) {
			t.Errorf("%s: opus is not on the list and resolving it says %v", name, err)
		}
		// A turn on a listed vendor leaves it listed.
		store.Verify("claude", "claude-sonnet", "", time.Now())
		if _, asked := store.Listing("claude"); !asked {
			t.Errorf("%s: a later answer turned the list back into an answer", name)
		}
	}
	if _, asked := (VendorCatalogs{}).Listing("claude"); asked {
		t.Error("a vendor nobody has heard from reads as listed")
	}
}

// Everything that changes the file changes it as it stands. Two sessions, or a
// turn and a lookup, that each read it and wrote their own copy back lost what
// the other had learned.
func TestChangesToTheVendorCatalogDoNotOverwriteEachOther(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "cache", "vendor-models.json")
	const each = 12
	var all sync.WaitGroup
	for i := range each {
		all.Go(func() {
			if err := UpdateVendorCatalogs(context.Background(), path, func(store *VendorCatalogs) bool {
				store.Verify("claude", fmt.Sprintf("model-%d", i), "", time.Now())
				return true
			}); err != nil {
				t.Error(err)
			}
		})
		all.Go(func() {
			vendor := fmt.Sprintf("vendor-%d", i)
			if _, err := ReplaceVendorCatalogs(context.Background(), path, []VendorCatalog{{Vendor: vendor, Source: "its own list", Models: []DiscoveredModel{{ID: "m", Status: StatusListed}}}}); err != nil {
				t.Error(err)
			}
		})
	}
	all.Wait()
	store, err := LoadVendorCatalogs(path)
	if err != nil {
		t.Fatal(err)
	}
	if answered := len(store.Vendors["claude"].Models); answered != each || len(store.Vendors) != each+1 {
		t.Fatalf("%d of %d answers and %d of %d lists were kept", answered, each, len(store.Vendors)-1, each)
	}
}

// A change that is not worth writing writes nothing, not even an empty file; a
// file nobody can read is a turn's to leave and a lookup's to repair; and a file
// somebody else holds is waited for no longer than the caller allows.
func TestAChangeToTheVendorCatalogThatIsNotMade(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "vendor-models.json")
	verify := func(store *VendorCatalogs) bool { store.Verify("claude", "claude-haiku", "", time.Now()); return true }
	list := []VendorCatalog{{Vendor: "claude", Source: "its own list", Models: []DiscoveredModel{{ID: "claude-haiku", Status: StatusListed}}}}

	if err := UpdateVendorCatalogs(context.Background(), path, func(*VendorCatalogs) bool { return false }); err != nil {
		t.Fatal(err)
	}
	// Worth writing when it was first looked at, and not once the lock was held:
	// another session got there first.
	asked := 0
	if err := UpdateVendorCatalogs(context.Background(), path, func(store *VendorCatalogs) bool {
		asked++
		return verify(store) && asked == 1
	}); err != nil || asked != 2 {
		t.Fatalf("asked %d times, %v; want once without the lock and once with it", asked, err)
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatalf("a change not worth writing wrote the file: %v", err)
	}

	if err := os.WriteFile(path, []byte("{half"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := UpdateVendorCatalogs(context.Background(), path, verify); err == nil {
		t.Error("a turn wrote over a file it could not read")
	}
	if left, _ := os.ReadFile(path); string(left) != "{half" {
		t.Errorf("a turn changed a file it could not read to %q", left)
	}
	held, err := lock.Try(path + ".lock")
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()
	if _, err := ReplaceVendorCatalogs(ctx, path, list); !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("a lookup, with the file held by somebody else: %v", err)
	}
	if err := held.Close(); err != nil {
		t.Fatal(err)
	}
	if _, err := ReplaceVendorCatalogs(context.Background(), path, list); err != nil {
		t.Fatalf("a lookup did not repair the file: %v", err)
	}
	if store, err := LoadVendorCatalogs(path); err != nil || len(store.Vendors["claude"].Models) != 1 {
		t.Fatalf("after the repair: %+v, %v", store, err)
	}
}

// Almost every answered turn proves what the file already says. It takes no lock
// for that: taking one is a write and an fsync, once per turn, for nothing.
func TestAnAnswerThatTeachesNothingTakesNoLock(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "vendor-models.json")
	answered := func(exact string) error {
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
		defer cancel()
		return UpdateVendorCatalogs(ctx, path, func(store *VendorCatalogs) bool {
			store.Verify("claude", "claude-haiku", exact, time.Now())
			return true
		})
	}
	if err := UpdateVendorCatalogs(context.Background(), path, func(store *VendorCatalogs) bool {
		store.Verify("claude", "claude-haiku", "claude-haiku-5-5", time.Now())
		return true
	}); err != nil {
		t.Fatal(err)
	}
	held, err := lock.Try(path + ".lock")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = held.Close() }()
	if err := answered("claude-haiku-5-5"); err != nil {
		t.Errorf("the same answer again: %v", err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()
	if err := UpdateVendorCatalogs(ctx, path, func(store *VendorCatalogs) bool {
		store.Verify("claude", "claude-opus", "", time.Now())
		return false
	}); err != nil {
		t.Errorf("a change not worth writing: %v", err)
	}
	if err := answered("claude-haiku-5-6"); !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("an answer on another model went round the lock: %v", err)
	}
}

// Only a version that is known to differ says a turn's proof is out of date. A
// lookup that could not tell the version leaves the proof alone.
func TestOnlyANewVersionForgetsWhatATurnProved(t *testing.T) {
	t.Parallel()
	for name, tc := range map[string]struct {
		was, now string
		renewed  bool
	}{
		"the same":      {"1.0", "1.0", false},
		"a new one":     {"1.0", "1.1", true},
		"not told now":  {"1.0", "", false},
		"not told then": {"", "1.1", false},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			path := filepath.Join(t.TempDir(), "vendor-models.json")
			list := func(version string) []VendorCatalog {
				return []VendorCatalog{{Vendor: "codex", Source: "its own list", VendorVersion: version, Models: []DiscoveredModel{{ID: "m", Status: StatusListed}}}}
			}
			if _, err := ReplaceVendorCatalogs(context.Background(), path, list(tc.was)); err != nil {
				t.Fatal(err)
			}
			if err := UpdateVendorCatalogs(context.Background(), path, func(store *VendorCatalogs) bool {
				store.Verify("codex", "m", "m-1", time.Now())
				return true
			}); err != nil {
				t.Fatal(err)
			}
			renewed, err := ReplaceVendorCatalogs(context.Background(), path, list(tc.now))
			if err != nil || renewed["codex"] != tc.renewed {
				t.Fatalf("renewed %v, %v; want %v", renewed, err, tc.renewed)
			}
			store, err := LoadVendorCatalogs(path)
			if err != nil {
				t.Fatal(err)
			}
			if row, _ := store.Vendors["codex"].Find("m"); (row.Status == StatusVerified) == tc.renewed {
				t.Errorf("the row is %q", row.Status)
			}
		})
	}
}
