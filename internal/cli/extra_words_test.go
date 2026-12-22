package cli

import (
	"context"
	"errors"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/onembyte/kolkrabbi/internal/config"
	"github.com/onembyte/kolkrabbi/internal/keystore"
	"github.com/onembyte/kolkrabbi/internal/provider"
	"github.com/onembyte/kolkrabbi/internal/secret"
	"github.com/onembyte/kolkrabbi/internal/session"
)

// everythingSaved is every file under the kolk directories, by path.
func everythingSaved(t *testing.T, roots ...string) map[string]string {
	t.Helper()
	saved := map[string]string{}
	for _, root := range roots {
		err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
			if err != nil || entry.IsDir() {
				return err
			}
			data, err := os.ReadFile(path)
			saved[path] = string(data)
			return err
		})
		if err != nil && !errors.Is(err, fs.ErrNotExist) {
			t.Fatal(err)
		}
	}
	return saved
}

// A request that was complete before its last words is one kolk did not
// understand, and guessing is not safe: `kolk sessions clear <id>` deleted every
// session there was. The words are named, how to ask is said, and nothing is done.
func TestACompleteRequestWithMoreWordsDoesNothing(t *testing.T) {
	t.Parallel()
	for line, command := range map[string]string{
		"kolk sessions clear ID":                  "kolk sessions clear",
		"kolk sessions clear work":                "kolk sessions clear",
		"kolk sessions rm ID OTHER":               "kolk sessions rm <id>",
		"kolk sessions fork ID now":               "kolk sessions fork <id>",
		"kolk sessions export ID --jsn":           "kolk sessions export <id> [--json]",
		"kolk sessions export ID --json out.json": "kolk sessions export <id> [--json]",
		"kolk serve 4096":                         "kolk serve [--addr <addr>] [--pair] [--stdio]",
		"/config unset theme base_url":            "/config unset <key>",
		"/config unset local.ephemeral now":       "/config unset <key>",
		"/config get theme base_url":              "/config get <key>",
		"/config get local.ephemeral now":         "/config get <key>",
		"/config show theme":                      "/config show",
		"/config set-base-url http://a.test/v1 b": "/config set-base-url <url>",
		"/config set-tier high some/model b":      "/config set-tier <low|medium|high|max|ultra> <model>",
		"/key --why google xai":                   "/key --why [<provider>]",
		"/key --backend keychain openrouter xai":  "/key --backend <keychain|file> [<provider>]",
		"/devices revoke DEVICE OTHERDEVICE":      "/devices revoke <id>",
		"/localia add new 127.0.0.1:9 box":        "/localia add <name> <host:port>",
		"/localia rm lan box":                     "/localia rm <name>",
		"/localia list all":                       "/localia list",
		"/localia plan qwen2.5-coder:7b now":      "/localia plan <model>",
		"/localia pull --yes qwen2.5-coder:7b b":  "/localia pull [--yes] <model>",
		"/mcp list all":                           "/mcp list",
		"/mcp tools files":                        "/mcp tools",
		"/stats --jsn":                            "/stats [--json]",
		"/stats --json week":                      "/stats [--json]",
		"/version --jsn":                          "/version [--json]",
		"/version --json now":                     "/version [--json]",
	} {
		t.Run(line, func(t *testing.T) {
			t.Parallel()
			d := storeFirstRunKey(t)
			a, out, errOut := newTestApp(t, "")
			a.keychainSpawner = &playSecurity{}
			_, ag, _ := replFixture(t, "")
			paired := pairedDevices(t, "phone", "tablet")
			ids := make([]string, 2)
			for i := range ids {
				sess := session.New(d.Sessions(), "mock/model")
				sess.SetMessages([]provider.Message{{Role: "user", Content: "hello"}})
				if err := sess.Save(); err != nil {
					t.Fatal(err)
				}
				ids[i] = sess.ID
			}
			cfg := &config.Config{Theme: "nord", BaseURL: "http://127.0.0.1:1/v1", MCP: map[string]config.MCPServer{"files": {Command: "files"}}}
			cfg.PutEndpoint(config.Endpoint{Name: "lan", Addr: "127.0.0.1:1", Kind: "ollama", Base: "http://127.0.0.1:1"})
			if err := config.Save(d.ConfigFile(), cfg); err != nil {
				t.Fatal(err)
			}
			if err := keystore.NewFileStore(d.CredentialsFile()).Set(context.Background(), keystore.Ref{Provider: "xai"}, secret.New("xai-"+strings.Repeat("0", 24))); err != nil {
				t.Fatal(err)
			}
			// Opening the directories is not what the request was refused for.
			if _, err := a.resolve(); err != nil {
				t.Fatal(err)
			}
			before := everythingSaved(t, d.Config, d.Data, d.Cache)

			typed := strings.NewReplacer("OTHERDEVICE", paired[1].ID, "DEVICE", paired[0].ID, "OTHER", ids[1], "ID", ids[0]).Replace(line)
			var err error
			if outside, is := strings.CutPrefix(typed, "kolk "); is {
				// Over before it starts, so that a server that does start stops.
				ctx, cancel := context.WithCancel(context.Background())
				cancel()
				err = a.dispatch(ctx, strings.Fields(outside))
				var usage *UsageError
				if !errors.As(err, &usage) {
					t.Fatalf("err = %v, want a command typed wrong", err)
				}
			} else {
				if a.slash(context.Background(), ag, typed) {
					t.Error("the session ended")
				}
				err = errors.New(errOut.String() + out.String())
			}
			if said := err.Error(); !strings.Contains(said, "so nothing was done. usage: "+command) || !strings.Contains(said, "does not take ") {
				t.Errorf("it says %q, want what it does not take and %q", said, command)
			}
			if after := everythingSaved(t, d.Config, d.Data, d.Cache); !maps.Equal(before, after) {
				for path := range after {
					if before[path] != after[path] {
						t.Errorf("%s was written: %.80s", path, after[path])
					}
				}
				t.Errorf("something was changed: %d files before, %d after", len(before), len(after))
			}
		})
	}
}

// A key typed where it does not belong is not repeated in the answer.
func TestWordsThatAreRefusedDoNotRepeatAKey(t *testing.T) {
	t.Parallel()
	key := "sk-or-v1-" + strings.Repeat("0a1b2c3d", 8)
	for _, line := range []string{"/key --why openrouter " + key, "/key --backend file openrouter " + key, "/doctor " + key} {
		a, ag, _ := replFixture(t, "")
		stdout, stderr, _ := answersOf(t, a, ag)(line)
		if said := stdout + stderr; !strings.Contains(said, "so nothing was done. usage: ") || strings.Contains(said, key) {
			t.Errorf("%.20s: it says %q", line, said)
		}
	}
}

// The two that delete still do, and only what they were asked to.
func TestDeletingSessionsDeletesWhatWasNamed(t *testing.T) {
	t.Parallel()
	d := isolateHome(t)
	a, out, _ := newTestApp(t, "")
	ids := make([]string, 3)
	for i := range ids {
		sess := session.New(d.Sessions(), "mock/model")
		sess.SetMessages([]provider.Message{{Role: "user", Content: "hello"}})
		if err := sess.Save(); err != nil {
			t.Fatal(err)
		}
		ids[i] = sess.ID
	}
	left := func() (left []string) {
		all, err := session.List(d.Sessions())
		if err != nil {
			t.Fatal(err)
		}
		for _, s := range all {
			left = append(left, s.ID)
		}
		slices.Sort(left)
		return left
	}
	if err := a.dispatch(context.Background(), []string{"sessions", "rm", ids[1]}); err != nil || out.String() != "deleted session "+ids[1]+"\n" {
		t.Fatalf("rm: %v, %q", err, out)
	}
	want := []string{ids[0], ids[2]}
	slices.Sort(want)
	if got := left(); !slices.Equal(got, want) {
		t.Fatalf("after rm %s: %v, want %v", ids[1], got, want)
	}
	if err := a.dispatch(context.Background(), []string{"sessions", "clear"}); err != nil {
		t.Fatal(err)
	}
	if got := left(); len(got) != 0 {
		t.Fatalf("after clear: %v", got)
	}
}
