package cli

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/onembyte/kolkrabbi/internal/config"
	"github.com/onembyte/kolkrabbi/internal/paths"
	"github.com/onembyte/kolkrabbi/internal/provider"
	"github.com/onembyte/kolkrabbi/internal/session"
)

// A run on a server of the person's own sends nothing to the gateway, so it must
// not ask for the gateway's key. A run on a subscription still does: whether it
// should is the owner's to decide (B12.13).

// keylessApp is an app with no key anywhere, and what it writes to stderr.
func keylessApp(t *testing.T) (*app, paths.Dirs, func() string) {
	t.Helper()
	dirs := isolateHome(t)
	openRouterEndpointShape(t)
	a, _, errOut := newTestApp(t, "")
	a.isStdinPiped = func() bool { return false }
	return a, dirs, errOut.String
}

func signInToCodex(t *testing.T, dirs paths.Dirs) {
	t.Helper()
	if err := provider.SaveConnector(context.Background(), dirs.ConnectorsFile(), provider.Connector{
		Provider: "openai", Plan: "ChatGPT Plus", Name: "codex",
		Sandbox: true, LoginOwner: "provider-cli", Enabled: true, Verified: true,
	}); err != nil {
		t.Fatal(err)
	}
}

func saveConfig(t *testing.T, dirs paths.Dirs, cfg *config.Config) {
	t.Helper()
	if err := config.Save(dirs.ConfigFile(), cfg); err != nil {
		t.Fatal(err)
	}
}

// leaveSession saves a session in this folder, left on a model.
func leaveSession(t *testing.T, dirs paths.Dirs, model string) string {
	t.Helper()
	sess := session.New(dirs.Sessions(), model)
	if err := sess.Save(); err != nil {
		t.Fatal(err)
	}
	return sess.ID
}

func deskEndpoint(base string) config.LocalSettings {
	return config.LocalSettings{Endpoints: []config.Endpoint{{Name: "desk", Kind: "openai", Base: base}}}
}

func TestARunOnAServerOfOnesOwnIsNotAskedForAKey(t *testing.T) {
	t.Parallel()
	const gateway, desk = "openai/gpt-5.6-luna", "desk/qwen"
	for name, test := range map[string]struct {
		options options
		saved   string // the model in the settings
		left    string // the model a session was left on
	}{
		"named for this run":           {options: options{model: desk}, saved: gateway},
		"in the settings":              {saved: desk},
		"a session left on it":         {saved: gateway, left: desk},
		"the last session, left on it": {options: options{resume: true}, saved: gateway, left: desk},
		"over what the session was on": {options: options{model: desk, resume: true}, left: gateway},
	} {
		for _, prompt := range []string{"", "hello"} {
			t.Run(fmt.Sprintf("%s, prompt %q", name, prompt), func(t *testing.T) {
				t.Parallel()
				a, dirs, said := keylessApp(t)
				saveConfig(t, dirs, &config.Config{Model: test.saved, Local: deskEndpoint("http://127.0.0.1:1/v1")})
				o := test.options
				o.prompt = prompt
				if test.left != "" {
					if id := leaveSession(t, dirs, test.left); !o.resume {
						o.session = id
					}
				}
				ag, err := a.newAgent(context.Background(), &o)
				if err != nil {
					t.Fatalf("the start was refused: %v", err)
				}
				t.Cleanup(func() { _, _ = a.releaseRun(ag) })
				if ag.SessionModel() != desk {
					t.Fatalf("the session is on %q", ag.SessionModel())
				}
				if a.pendingCredential != "" || strings.Contains(said(), "API key") {
					t.Fatalf("the run was asked for a key: %q, %q", a.pendingCredential, said())
				}
			})
		}
	}
}

// A one-line run on the person's own server, from the command to the answer.
func TestAOneLineRunOnAServerOfOnesOwnAnswersWithoutAKey(t *testing.T) {
	t.Parallel()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "" {
			t.Error("a server of the person's own was sent a key")
		}
		w.Header().Set("Content-Type", "text/event-stream")
		fmt.Fprint(w, "data: {\"choices\":[{\"delta\":{\"content\":\"the desk answers\"},\"finish_reason\":\"stop\"}]}\n\ndata: [DONE]\n\n")
	}))
	defer server.Close()
	dirs := isolateHome(t)
	openRouterEndpointShape(t)
	saveConfig(t, dirs, &config.Config{Local: deskEndpoint(server.URL + "/v1")})
	a, out, errOut := newTestApp(t, "")
	if err := a.runDefault(context.Background(), []string{"-m", "desk/qwen", "-p", "hello"}); err != nil {
		t.Fatalf("the run failed: %v\n%s", err, errOut)
	}
	if !strings.Contains(out.String(), "the desk answers") {
		t.Fatalf("the answer is missing:\n%s", out)
	}
}

// Everything else needs the key, and without it a one-line run ends there: with
// that reason alone, and with nothing opened.
func TestAnyOtherOneLineRunStillNeedsTheKey(t *testing.T) {
	t.Parallel()
	const gateway, desk = "openai/gpt-5.6-luna", "desk/qwen"
	for name, test := range map[string]struct {
		model, saved, left string
	}{
		"nothing is named":                    {},
		"a gateway model":                     {model: gateway, saved: desk},
		"a gateway model in the settings":     {saved: gateway},
		"a session left on a gateway model":   {saved: desk, left: gateway},
		"a server nobody configured":          {model: "attic/qwen", saved: desk},
		"a model named like one's own server": {model: "desk", saved: desk},
		"a subscription":                      {model: "gpt-plus", saved: desk},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			a, dirs, said := keylessApp(t)
			signInToCodex(t, dirs)
			saveConfig(t, dirs, &config.Config{Model: test.saved, Local: deskEndpoint("http://127.0.0.1:1/v1")})
			o := options{model: test.model, prompt: "hello"}
			if test.left != "" {
				o.session = leaveSession(t, dirs, test.left)
			}
			before := sessionFiles(t, dirs.Sessions())
			_, err := a.newAgent(context.Background(), &o)
			var guided *GuidedError
			if !errors.As(err, &guided) || !strings.Contains(err.Error(), "needs an API key") {
				t.Fatalf("newAgent = %v, want the key to be asked for", err)
			}
			if said() != "" {
				t.Errorf("a refused start also said %q", said())
			}
			if got := sessionFiles(t, dirs.Sessions()); got != before {
				t.Errorf("a refused start left %q, where there was %q", got, before)
			}
		})
	}
}

// A model of a plan nobody signed in to is refused before anything is opened,
// and so is any start when the sign-ins cannot be read.
func TestAPlanThatCannotRunIsRefusedBeforeAnythingIsOpened(t *testing.T) {
	t.Parallel()
	for name, test := range map[string]struct {
		options    options
		keyed      bool
		unreadable bool
	}{
		"with a key":                       {options: options{model: "gpt-plus"}, keyed: true},
		"with a key and a prompt":          {options: options{model: "gpt-plus", prompt: "hello"}, keyed: true},
		"in an open session without a key": {options: options{model: "gpt-plus"}},
		"unreadable, with a model":         {options: options{model: "gpt-plus"}, keyed: true, unreadable: true},
		"unreadable, without one":          {keyed: true, unreadable: true},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			a, dirs, _ := keylessApp(t)
			if test.keyed {
				dirs = storeFirstRunKey(t)
			}
			want := "/plans login"
			if test.unreadable {
				want = dirs.ConnectorsFile()
				if err := os.MkdirAll(dirs.Data, 0o700); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(want, []byte("{"), 0o600); err != nil {
					t.Fatal(err)
				}
			}
			_, err := a.newAgent(context.Background(), &test.options)
			if err == nil || !strings.Contains(err.Error(), want) {
				t.Fatalf("newAgent = %v, want %q named", err, want)
			}
			if got := sessionFiles(t, dirs.Sessions()); got != "" {
				t.Errorf("a refused start left %q", got)
			}
			if _, err := os.Stat(dirs.Data); !test.keyed && !os.IsNotExist(err) {
				t.Errorf("a refused start made the data folder: %v", err)
			}
		})
	}
}

// A subscription that runs out has a paid model to go on with only where the
// gateway can answer.
func TestWithoutAKeyThereIsNoPaidModelToMoveTo(t *testing.T) {
	t.Parallel()
	a, dirs, _ := keylessApp(t)
	signInToCodex(t, dirs)
	ag, err := a.newAgent(context.Background(), &options{})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _, _ = a.releaseRun(ag) })
	if ag.SessionBackend() == nil {
		t.Fatal("the subscription does not answer for the session")
	}
	if got := ag.MeteredModel(); got != "" {
		t.Fatalf("the session would move to %q, and nothing can answer for it", got)
	}
}
