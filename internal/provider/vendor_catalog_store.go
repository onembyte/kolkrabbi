package provider

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/onembyte/kolkrabbi/internal/atomicfile"
	"github.com/onembyte/kolkrabbi/internal/lock"
)

// The vendor catalog file: what every vendor offered when it was last asked,
// and what the session has since learned by using it.
//
// Rebuildable, so it lives in Cache beside the gateway catalog. It is written
// at two moments — a discovery (start, login, refresh) replaces a vendor's
// rows; a turn promotes one row to verified or marks it gone — and read by
// every model command, which shows nothing it does not contain.

const vendorCatalogVersion = 1

// VendorCatalogs is the file's shape: one catalog per vendor.
type VendorCatalogs struct {
	Version int                      `json:"version"`
	Vendors map[string]VendorCatalog `json:"vendors"`
}

// LoadVendorCatalogs reads the file. A missing file is an empty store, not an
// error; a corrupt one is an error, because silently starting over would
// forget every verification a turn ever earned.
func LoadVendorCatalogs(path string) (VendorCatalogs, error) {
	store := VendorCatalogs{Version: vendorCatalogVersion, Vendors: map[string]VendorCatalog{}}
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return store, nil
	}
	if err != nil {
		return VendorCatalogs{}, fmt.Errorf("vendor catalog: read %s: %w", path, err)
	}
	if err := json.Unmarshal(data, &store); err != nil {
		return VendorCatalogs{}, fmt.Errorf("vendor catalog: parse %s: %w", path, err)
	}
	if store.Vendors == nil {
		store.Vendors = map[string]VendorCatalog{}
	}
	store.Version = vendorCatalogVersion
	return store, nil
}

// SaveVendorCatalogs writes the file atomically — and not at all when the file
// already says exactly this.
//
// Every turn that answers re-verifies the model it ran on, and almost every
// one of those is a row that was already verified with the same exact id: the
// same document, rewritten with an fsync, a rename and a fresh mtime, once per
// turn (OPTIMIZATION_PLAN.md O8). Comparing first costs one read of a small
// file, and the map keys encoding/json sorts make the comparison exact rather
// than a guess about iteration order.
func SaveVendorCatalogs(path string, store VendorCatalogs) error {
	if vendorCatalogsSaved(path, store) {
		return nil
	}
	data, err := encodeVendorCatalogs(store)
	if err != nil {
		return err
	}
	// The cache directory is created here rather than assumed: the first
	// thing that writes this file may be a turn on a fresh machine, before
	// anything else has made the cache.
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return fmt.Errorf("vendor catalog: create cache directory: %w", err)
	}
	return atomicfile.Write(path, data, 0o600)
}

func encodeVendorCatalogs(store VendorCatalogs) ([]byte, error) {
	store.Version = vendorCatalogVersion
	if store.Vendors == nil {
		store.Vendors = map[string]VendorCatalog{}
	}
	data, err := json.MarshalIndent(store, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("vendor catalog: encode: %w", err)
	}
	return append(data, '\n'), nil
}

// vendorCatalogsSaved reports that the file already says exactly this.
func vendorCatalogsSaved(path string, store VendorCatalogs) bool {
	data, err := encodeVendorCatalogs(store)
	if err != nil {
		return false
	}
	stored, err := os.ReadFile(path)
	return err == nil && bytes.Equal(stored, data)
}

// UpdateVendorCatalogs changes the file as it stands: read, changed and written
// under one lock, so what another turn, lookup or session wrote a moment ago is
// in what is written. change reports whether there is anything to write, and may
// be asked twice, so it does nothing but change the store it is given.
//
// It is asked first without the lock. Almost every answered turn proves what the
// file already says, and a lock costs a write and an fsync.
func UpdateVendorCatalogs(ctx context.Context, path string, change func(*VendorCatalogs) bool) error {
	store, err := LoadVendorCatalogs(path)
	if err != nil {
		return err
	}
	if !change(&store) || vendorCatalogsSaved(path, store) {
		return nil
	}
	held, err := lockVendorCatalogs(ctx, path)
	if err != nil {
		return err
	}
	defer func() { _ = held.Close() }()
	if store, err = LoadVendorCatalogs(path); err != nil {
		return err
	}
	if !change(&store) {
		return nil
	}
	return SaveVendorCatalogs(path, store)
}

// ReplaceVendorCatalogs writes what a round of discovery learned into the file
// as it stands, and names the vendors whose version changed since they were last
// asked: what a turn had verified under the old one is forgotten first. A file
// nobody can read is replaced, because discovery is the only thing that repairs it.
func ReplaceVendorCatalogs(ctx context.Context, path string, fresh []VendorCatalog) (renewed map[string]bool, err error) {
	held, err := lockVendorCatalogs(ctx, path)
	if err != nil {
		return nil, err
	}
	defer func() { _ = held.Close() }()
	store, err := LoadVendorCatalogs(path)
	if err != nil {
		store = VendorCatalogs{}
	}
	renewed = map[string]bool{}
	for _, catalog := range fresh {
		was, now := store.Vendors[catalog.Vendor].VendorVersion, catalog.VendorVersion
		if was != "" && now != "" && was != now {
			store.Forget(catalog.Vendor)
			renewed[catalog.Vendor] = true
		}
		store.Replace(catalog)
	}
	return renewed, SaveVendorCatalogs(path, store)
}

func lockVendorCatalogs(ctx context.Context, path string) (*lock.File, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return nil, fmt.Errorf("vendor catalog: create cache directory: %w", err)
	}
	return lock.Acquire(ctx, path+".lock")
}

// Replace installs a fresh discovery for one vendor, carrying forward what
// a turn had proved: a row the new listing still names keeps `verified` and
// its exact ids, because the vendor listing it again does not un-prove the
// turn; a row the new listing no longer names is kept as `gone`, so a person
// who configured it is told rather than left wondering where it went.
func (s *VendorCatalogs) Replace(fresh VendorCatalog) {
	if s.Vendors == nil {
		s.Vendors = map[string]VendorCatalog{}
	}
	previous, had := s.Vendors[fresh.Vendor]
	if had {
		for i := range fresh.Models {
			old, ok := previous.Find(fresh.Models[i].ID)
			if !ok {
				continue
			}
			if old.Status == StatusVerified {
				fresh.Models[i].Status = StatusVerified
				fresh.Models[i].ExactIDs = mergeExact(old.ExactIDs, fresh.Models[i].ExactIDs)
			}
		}
		for _, old := range previous.Models {
			if _, ok := fresh.Find(old.ID); ok {
				continue
			}
			old.Status = StatusGone
			fresh.Models = append(fresh.Models, old)
		}
	}
	s.Vendors[fresh.Vendor] = fresh
}

// Forget drops everything known about a vendor. Used when the vendor's own
// version changed: a model verified under one CLI is not proved under the
// next, and carrying the proof forward would be exactly the burned-in claim
// this store exists to replace.
func (s *VendorCatalogs) Forget(vendor string) {
	delete(s.Vendors, vendor)
}

// answeredSource marks a catalog no vendor was asked for: a turn was answered
// before any discovery had succeeded, and what it proved had to be kept.
const answeredSource = "verified by a turn"

// Listing returns a vendor's catalog when it is the vendor's own list, and
// reports whether it is. Only a list can say a model is missing. A catalog that
// answered turns alone have written holds what they proved and knows nothing of
// the rest: read as a list, one answer on haiku retired every other Claude model.
func (s VendorCatalogs) Listing(vendor string) (VendorCatalog, bool) {
	catalog, ok := s.Vendors[vendor]
	if !ok || catalog.Source == answeredSource {
		return VendorCatalog{}, false
	}
	return catalog, true
}

// Verify records that a turn on `vendor` asked for `id` and the vendor
// answered on `exact` (the resolved model the vendor reported, when it did).
// A row not yet in the catalog is created, so the first turn of a session
// that never previewed still leaves a record.
func (s *VendorCatalogs) Verify(vendor, id, exact string, at time.Time) {
	if s.Vendors == nil {
		s.Vendors = map[string]VendorCatalog{}
	}
	id = strings.TrimSpace(id)
	if id == "" {
		return
	}
	catalog := s.Vendors[vendor]
	catalog.Vendor = vendor
	if catalog.Source == "" {
		catalog.Source = answeredSource
	}
	found := false
	for i := range catalog.Models {
		if !strings.EqualFold(catalog.Models[i].ID, id) {
			continue
		}
		catalog.Models[i].Status = StatusVerified
		if exact != "" {
			catalog.Models[i].ExactIDs = mergeExact([]string{exact}, catalog.Models[i].ExactIDs)
		}
		found = true
	}
	if !found {
		row := DiscoveredModel{ID: id, Status: StatusVerified}
		if exact != "" {
			row.ExactIDs = []string{exact}
		}
		catalog.Models = append(catalog.Models, row)
	}
	if catalog.FetchedAt.IsZero() {
		catalog.FetchedAt = at
	}
	s.Vendors[vendor] = catalog
}

// Gone records that the vendor refused `id` by name. It is only ever set on a
// row that exists: a refusal of a name nobody listed is not information about
// the catalog.
func (s *VendorCatalogs) Gone(vendor, id string) bool {
	catalog, ok := s.Vendors[vendor]
	if !ok {
		return false
	}
	for i := range catalog.Models {
		if strings.EqualFold(catalog.Models[i].ID, strings.TrimSpace(id)) {
			catalog.Models[i].Status = StatusGone
			s.Vendors[vendor] = catalog
			return true
		}
	}
	return false
}

// mergeExact puts the ids in `first` ahead of `rest`, without duplicates.
func mergeExact(first, rest []string) []string {
	seen := map[string]bool{}
	out := make([]string, 0, len(first)+len(rest))
	for _, list := range [][]string{first, rest} {
		for _, id := range list {
			key := strings.ToLower(strings.TrimSpace(id))
			if key == "" || seen[key] {
				continue
			}
			seen[key] = true
			out = append(out, strings.TrimSpace(id))
		}
	}
	return out
}
