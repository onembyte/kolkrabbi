package cli

import (
	"context"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/onembyte/kolkrabbi/internal/local"
	"github.com/onembyte/kolkrabbi/internal/paths"
)

// The seam the isolation redesign runs on. Process env has no per-goroutine
// form, so a fixture that isolates through t.Setenv holds every test it
// touches serial; an app that reads its environment through a.environ can be
// pointed at a different one per app, and two of them can coexist in one
// process — which is what t.Parallel needs. These tests pin the seam itself.

// Two apps in one process hold two environments — keys, directories and model
// store — and neither reaches the other: the property parallel tests run on.
func TestTheAppsEnvironmentIsItsOwn(t *testing.T) {
	t.Parallel()
	for _, letter := range []string{"a", "b"} {
		t.Run(letter, func(t *testing.T) {
			t.Parallel()
			base := t.TempDir()
			key := "sk-or-v1-" + strings.Repeat(letter, 24)
			want := paths.Dirs{
				Config: filepath.Join(base, "config"),
				Data:   filepath.Join(base, "data"),
				Cache:  filepath.Join(base, "cache"),
			}
			store := filepath.Join(base, "models")
			a := newApp()
			a.environ = []string{
				"KOLK_API_KEY=" + key,
				paths.EnvConfigDir + "=" + want.Config,
				paths.EnvDataDir + "=" + want.Data,
				paths.EnvCacheDir + "=" + want.Cache,
				"OLLAMA_MODELS=" + store,
			}

			d, err := a.locate()
			if err != nil {
				t.Fatal(err)
			}
			if d != want {
				t.Errorf("located %+v, want this app's own %+v", d, want)
			}
			cred, err := resolveOpenRouterCredential(context.Background(), d.CredentialsFile(), a.env)
			if err != nil {
				t.Fatal(err)
			}
			if got := cred.Reveal(); got != key {
				t.Errorf("resolved %q, want this app's own KOLK_API_KEY", got)
			}
			if got := local.HostModelDir(a.environment()); got != store {
				t.Errorf("model store = %q, want this app's own %q", got, store)
			}
		})
	}
}

// An injected environment is the whole environment: a variable it omits is
// unset, never borrowed from the process. An empty one is still injected.
func TestAnInjectedEnvironmentIsNeverHalfTheProcessOne(t *testing.T) {
	t.Parallel()
	const everywhere = "PATH"
	if os.Getenv(everywhere) == "" {
		t.Skip("this process has no PATH to leak")
	}
	for name, environ := range map[string][]string{
		"empty": {},
		"other": {"HOME=/nowhere", "PATHOLOGY=1", "malformed"},
	} {
		a := newApp()
		a.environ = environ
		if got := a.env(everywhere); got != "" {
			t.Errorf("%s: a.env(%q) = %q leaked from the process", name, everywhere, got)
		}
		if got := len(a.environment()); got != len(environ) {
			t.Errorf("%s: environment() has %d entries, want the %d injected", name, got, len(environ))
		}
	}
}

// nil is the production default: an app nobody injected reads the process
// env, exactly what a real kolk does.
func TestANilAppEnvironmentIsTheProcessOne(t *testing.T) {
	t.Parallel()
	a := newApp()
	if a.environ != nil {
		t.Fatalf("newApp installed an environment (%d entries); nil is the production default", len(a.environ))
	}
	if got, want := a.env("PATH"), os.Getenv("PATH"); got != want {
		t.Errorf("a.env(PATH) = %q, want the process value %q", got, want)
	}
	if got, want := len(a.environment()), len(os.Environ()); got != want {
		t.Errorf("environment() has %d entries, want the process's %d", got, want)
	}
}

// One direct read is all it takes to put an isolated app back in the
// developer's real environment, and nothing at the call site looks wrong. The
// exceptions are named with their reason; anything else goes through a.env,
// a.environment or a.locate.
func TestNoCommandReadsTheProcessEnvironmentAroundTheSeam(t *testing.T) {
	t.Parallel()
	allowed := map[string]string{
		"env":         "the seam",
		"environment": "the seam",
		"locate":      "the seam",
		// Confined commands inherit the process environment (internal/shell),
		// so their caches are where the process's variables say.
		"toolchainCaches": "describes the environment child commands inherit",
	}
	readers := map[string]bool{
		"os.Getenv": true, "os.LookupEnv": true, "os.Environ": true, "os.ExpandEnv": true,
		"paths.Resolve": true,
	}
	files, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	checked := 0
	for _, file := range files {
		if strings.HasSuffix(file, "_test.go") {
			continue
		}
		checked++
		fset := token.NewFileSet()
		parsed, err := parser.ParseFile(fset, file, nil, parser.SkipObjectResolution)
		if err != nil {
			t.Fatal(err)
		}
		for _, decl := range parsed.Decls {
			if fn, ok := decl.(*ast.FuncDecl); ok && allowed[fn.Name.Name] != "" {
				continue
			}
			ast.Inspect(decl, func(n ast.Node) bool {
				sel, ok := n.(*ast.SelectorExpr)
				if !ok {
					return true
				}
				if pkg, ok := sel.X.(*ast.Ident); ok && readers[pkg.Name+"."+sel.Sel.Name] {
					t.Errorf("%s reads the process environment through %s.%s; use a.env, a.environment or a.locate",
						fset.Position(sel.Pos()), pkg.Name, sel.Sel.Name)
				}
				return true
			})
		}
	}
	if checked == 0 {
		t.Fatal("no production files were checked")
	}
}
