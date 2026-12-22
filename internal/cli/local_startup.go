package cli

import (
	"context"
	"fmt"
	"os"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/onembyte/kolkrabbi/internal/config"
	"github.com/onembyte/kolkrabbi/internal/engine"
	"github.com/onembyte/kolkrabbi/internal/paths"
	"github.com/onembyte/kolkrabbi/internal/provider"
	"github.com/onembyte/kolkrabbi/internal/session"
)

// startupModel is the model this run names, by pickModel's precedence, or
// nothing when nobody named one. It is read before any credential: a local model
// must work without an unrelated API key. This peek is read-only, so a first run
// that is refused leaves nothing behind.
func startupModel(o *options, cfg *config.Config, dirs paths.Dirs) (string, error) {
	if o.model != "" {
		return o.model, nil
	}
	var saved *session.Session
	var err error
	if o.session != "" {
		saved, err = session.Load(dirs.Sessions(), o.session)
	} else if o.resume {
		cwd, _ := os.Getwd()
		saved, err = session.LatestForDir(dirs.Sessions(), cwd)
	}
	if err != nil {
		return "", err
	}
	if saved != nil && saved.Model != "" {
		return saved.Model, nil
	}
	return cfg.Model, nil
}

func validateLocalModelName(name string) error {
	if name == "" || len(name) > 512 || !utf8.ValidString(name) || strings.HasPrefix(name, ":") || strings.HasSuffix(name, ":") || strings.HasPrefix(name, "/") || strings.HasSuffix(name, "/") {
		return fmt.Errorf("local model needs a complete name: /model ollama/<model[:tag]>")
	}
	for _, r := range name {
		if unicode.IsSpace(r) || unicode.IsControl(r) {
			return fmt.Errorf("local model name contains whitespace or a control character")
		}
	}
	return nil
}

// A local-only session has no implicit remote fallback. Explicitly switching
// to a remote model resolves its configured credentials at selection time.
type localOnlyBackend struct{}

func (localOnlyBackend) StreamChat(context.Context, string, []provider.Message, []provider.Tool, func(string)) (provider.Message, provider.Meta, error) {
	return provider.Message{}, provider.Meta{}, fmt.Errorf("this session has no remote provider configured; choose a local model with /model")
}

func (a *app) printSessionModelCatalog(ctx context.Context, ag *engine.Agent, filter string) error {
	dirs, err := a.locate()
	if err != nil {
		return err
	}
	client := ag.Client
	if active, ok := ag.SessionBackend().(*provider.Client); ok {
		client = active
	}
	var catalogErr error
	if client != nil {
		if err := a.printModelCatalog(ctx, client, dirs.CatalogFile(), false, filter); err != nil {
			catalogErr = err
		}
	}
	a.printHostModels(ctx, dirs.HostCatalogFile(), filter)
	return catalogErr
}
