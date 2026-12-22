package cli

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/onembyte/kolkrabbi/internal/paths"
	"github.com/onembyte/kolkrabbi/internal/provider"
)

// TestMain is the net under every test's own isolation. Tests isolate one app
// at a time (testenv_test.go), and an app somebody forgot to isolate reads the
// process environment — which, without this, is the developer's: their
// sessions, their settings, their key. Here the process itself points at a
// profile that exists only for the run, and anything found in it afterwards
// was written by an app with no environment of its own.
func TestMain(m *testing.M) { os.Exit(runWithThrowawayProfile(m)) }

func runWithThrowawayProfile(m *testing.M) int {
	base, err := os.MkdirTemp("", "kolk-cli-unisolated-")
	if err != nil {
		fmt.Fprintln(os.Stderr, "cli tests need a throwaway profile:", err)
		return 1
	}
	defer func() { _ = os.RemoveAll(base) }()

	process := map[string]string{
		paths.EnvConfigDir:    filepath.Join(base, "config"),
		paths.EnvDataDir:      filepath.Join(base, "data"),
		paths.EnvCacheDir:     filepath.Join(base, "cache"),
		"OPENROUTER_BASE_URL": unroutableBaseURL,
		"OPENROUTER_API_KEY":  "",
		"KOLK_API_KEY":        "",
		"KOLK_AUTH_TOKEN":     "",
	}
	for _, vendor := range provider.KeyedVendors() {
		process[provider.VendorKeyEnv(vendor)] = ""
	}
	for key, value := range process {
		if err := os.Setenv(key, value); err != nil {
			fmt.Fprintln(os.Stderr, "cli tests need a throwaway profile:", err)
			return 1
		}
	}

	code := m.Run()

	// Uninstall is a command here, and `go test` hides what it takes: the
	// binary it runs is temporary, so nobody misses it.
	if self, err := os.Executable(); err != nil {
		fmt.Fprintln(os.Stderr, "locating the test binary:", err)
		return 1
	} else if _, err := os.Stat(self); err != nil {
		fmt.Fprintln(os.Stderr, "FAIL: a test deleted the binary it runs from, which other tests execute:", err)
		return 1
	}

	leaked, err := filesUnder(base)
	if err != nil {
		fmt.Fprintln(os.Stderr, "reading the throwaway profile:", err)
		return 1
	}
	if len(leaked) > 0 {
		fmt.Fprintf(os.Stderr, "FAIL: a test ran an app with no environment of its own; it would have written\n"+
			"to the developer's real profile. Give it one with isolateApp. Written:\n  %s\n", strings.Join(leaked, "\n  "))
		return 1
	}
	return code
}

func filesUnder(base string) ([]string, error) {
	var found []string
	err := filepath.WalkDir(base, func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		rel, err := filepath.Rel(base, path)
		found = append(found, rel)
		return err
	})
	return found, err
}

// t.Setenv makes a test serial and changes every app in the process, so it is
// only for what kolk itself does not read: variables a child process inherits,
// or that the shell package looks up. Everything a command reads is set for
// one test with setEnv.
func TestTestsSetOnlyWhatTheProcessMustCarry(t *testing.T) {
	t.Parallel()
	allowed := map[string]string{
		`"PATH"`:                 "shell.LookPath finds vendor CLIs there",
		`"KOLK_LANDLOCK_CHILD"`:  "read by internal/shell before an app exists",
		`"KOLK_LANDLOCK_POLICY"`: "read by internal/shell before an app exists",
		`"OLLAMA_HOST"`:          "inherited by the login child under test",
		`"KOLK_TEST_LOGIN_OUT"`:  "inherited by the login child under test",
	}
	files, err := filepath.Glob("*_test.go")
	if err != nil {
		t.Fatal(err)
	}
	for _, file := range files {
		fset := token.NewFileSet()
		parsed, err := parser.ParseFile(fset, file, nil, parser.SkipObjectResolution)
		if err != nil {
			t.Fatal(err)
		}
		ast.Inspect(parsed, func(n ast.Node) bool {
			call, ok := n.(*ast.CallExpr)
			if !ok || len(call.Args) != 2 {
				return true
			}
			sel, ok := call.Fun.(*ast.SelectorExpr)
			if !ok || sel.Sel.Name != "Setenv" {
				return true
			}
			if pkg, ok := sel.X.(*ast.Ident); ok && pkg.Name == "os" && file == "main_test.go" {
				return true
			}
			key := "a computed name"
			if lit, ok := call.Args[0].(*ast.BasicLit); ok {
				key = lit.Value
			}
			if allowed[key] == "" {
				t.Errorf("%s sets %s for the whole process; use setEnv", fset.Position(call.Pos()), key)
			}
			return true
		})
	}
}
