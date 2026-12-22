package provider

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"time"

	"github.com/onembyte/kolkrabbi/internal/atomicfile"
	"github.com/onembyte/kolkrabbi/internal/lock"
)

const connectorManifestVersion = 1

// Connector records how kolk may invoke a provider-owned CLI. It deliberately
// contains no token, cookie, credential path, or refresh state.
type Connector struct {
	Provider   string `json:"provider"`
	Plan       string `json:"plan"`
	Name       string `json:"name"`
	Sandbox    bool   `json:"sandbox"`
	LoginOwner string `json:"login_owner"`
	Enabled    bool   `json:"enabled"`
	// Verified records that Kolkrabbi has seen this connector actually answer,
	// as opposed to merely seeing its CLI exit cleanly. Quitting a login without
	// signing in also exits cleanly, so the two states are not the same claim.
	Verified  bool      `json:"verified,omitempty"`
	UpdatedAt time.Time `json:"updated_at"`
}

type ConnectorManifest struct {
	Version    int         `json:"version"`
	Connectors []Connector `json:"connectors"`
}

func LoadConnectors(path string) (ConnectorManifest, error) {
	b, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return ConnectorManifest{Version: connectorManifestVersion}, nil
	}
	if err != nil {
		return ConnectorManifest{}, fmt.Errorf("reading connector manifest %s: %w", path, err)
	}
	var manifest ConnectorManifest
	if len(b) == 0 || json.Unmarshal(b, &manifest) != nil {
		return ConnectorManifest{}, fmt.Errorf("%s is not valid connector JSON", path)
	}
	if manifest.Version != connectorManifestVersion {
		return ConnectorManifest{}, fmt.Errorf("%s has unsupported connector manifest version %d", path, manifest.Version)
	}
	if manifest.Connectors == nil {
		manifest.Connectors = []Connector{}
	}
	return manifest, nil
}

// SaveConnector atomically upserts one non-secret connector record and locks
// the read-modify-write sequence for concurrent kolk processes. It is the
// person's own word about a sign-in, so it replaces what was recorded.
func SaveConnector(ctx context.Context, path string, connector Connector) error {
	return upsertConnector(ctx, path, connector, func(Connector) Connector { return connector })
}

// ConfirmConnector records that a connector answered. An answer proves the
// sign-in and nothing about which plan it is, so a record already there keeps
// its plan: the person said that when they signed in. Writing the answering
// model's plan over it turned Claude Max into Claude Pro after one turn on
// haiku, and refused opus from then on.
func ConfirmConnector(ctx context.Context, path string, connector Connector) error {
	connector.Enabled, connector.Verified = true, true
	return upsertConnector(ctx, path, connector, func(recorded Connector) Connector {
		recorded.Enabled, recorded.Verified = true, true
		recorded.UpdatedAt = time.Time{}
		return recorded
	})
}

// upsertConnector writes connector when its vendor has no record, and what
// merge makes of the record when it has one.
func upsertConnector(ctx context.Context, path string, connector Connector, merge func(recorded Connector) Connector) error {
	if err := validateConnector(connector); err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return fmt.Errorf("creating connector directory: %w", err)
	}
	held, err := lock.Acquire(ctx, path+".lock")
	if err != nil {
		return err
	}
	defer func() { _ = held.Close() }()

	manifest, err := LoadConnectors(path)
	if err != nil {
		return err
	}
	at := slices.IndexFunc(manifest.Connectors, func(recorded Connector) bool {
		return recorded.Provider == connector.Provider && recorded.Name == connector.Name
	})
	if at < 0 {
		at = len(manifest.Connectors)
		manifest.Connectors = append(manifest.Connectors, connector)
	} else {
		manifest.Connectors[at] = merge(manifest.Connectors[at])
	}
	// The manifest promises when each connector was last written. Callers that
	// do not care get the current instant; callers replaying a known write keep
	// theirs, so the field is never silently zero.
	written := &manifest.Connectors[at]
	if written.UpdatedAt.IsZero() {
		written.UpdatedAt = time.Now()
	}
	written.UpdatedAt = written.UpdatedAt.UTC()

	manifest.Version = connectorManifestVersion
	data, err := json.MarshalIndent(manifest, "", "  ")
	if err != nil {
		return fmt.Errorf("encoding connector manifest: %w", err)
	}
	return atomicfile.Write(path, append(data, '\n'), 0o600)
}

func validateConnector(c Connector) error {
	if c.Provider == "" || c.Plan == "" || c.Name == "" || c.LoginOwner == "" {
		return errors.New("connector metadata requires provider, plan, name, and login owner")
	}
	if c.LoginOwner != "provider-cli" {
		return fmt.Errorf("unsupported connector login owner %q", c.LoginOwner)
	}
	return nil
}
