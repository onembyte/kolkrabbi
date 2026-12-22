package cli

import (
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"testing"

	"github.com/onembyte/kolkrabbi/internal/paths"
)

// testEnv is the environment of one test: its own profile, no credentials and
// a provider address nothing listens on. It is a value held by the test, not
// process env, so two tests can hold two of them at once.
//
// That is what lets cli's tests open with t.Parallel. Three kinds stay serial:
// those that set PATH or change directory (t.Setenv and t.Chdir refuse to run
// in parallel); those that run the full TUI or read or set the theme, which
// package tui keeps once per process; and those that hold a short deadline or a
// fixed wait, which a loaded pool would turn into a flake.
type testEnv struct {
	mu     sync.Mutex
	values map[string]string
	apps   []*app
}

// testEnvs finds a test's environment by its name, so isolateHome, setEnv and
// newTestApp agree on one without every helper having to pass it along.
var testEnvs sync.Map

// envOf returns t's environment, making it on first use. A subtest shares its
// parent's when the parent has one: an app a parent prepared a profile for
// must find it.
func envOf(t *testing.T) *testEnv {
	t.Helper()
	for name := t.Name(); ; {
		if found, ok := testEnvs.Load(name); ok {
			return found.(*testEnv)
		}
		cut := strings.LastIndex(name, "/")
		if cut < 0 {
			break
		}
		name = name[:cut]
	}
	base := t.TempDir()
	return keepEnv(t, map[string]string{
		paths.EnvConfigDir:    filepath.Join(base, "config"),
		paths.EnvDataDir:      filepath.Join(base, "data"),
		paths.EnvCacheDir:     filepath.Join(base, "cache"),
		"HOME":                filepath.Join(base, "home"),
		"USERPROFILE":         filepath.Join(base, "home"),
		"PATH":                os.Getenv("PATH"),
		"OPENROUTER_BASE_URL": unroutableBaseURL,
	})
}

func keepEnv(t *testing.T, values map[string]string) *testEnv {
	t.Helper()
	env := &testEnv{values: values}
	testEnvs.Store(t.Name(), env)
	t.Cleanup(func() { testEnvs.Delete(t.Name()) })
	return env
}

// setEnv sets one variable for this test's apps, those already built and those
// to come. In a subtest it changes a copy, as t.Setenv would be undone at the
// subtest's end; an app the parent built keeps the parent's environment.
func setEnv(t *testing.T, key, value string) {
	t.Helper()
	env := envOf(t)
	if own, ok := testEnvs.Load(t.Name()); !ok || own.(*testEnv) != env {
		env.mu.Lock()
		values := make(map[string]string, len(env.values)+1)
		for k, v := range env.values {
			values[k] = v
		}
		env.mu.Unlock()
		env = keepEnv(t, values)
	}
	env.mu.Lock()
	defer env.mu.Unlock()
	env.values[key] = value
	for _, a := range env.apps {
		a.environ = env.list()
	}
}

// isolateApp gives an app this test's environment. Every app a test builds
// needs one: without it the app reads the process's (see TestMain).
func isolateApp(t *testing.T, a *app) *app {
	t.Helper()
	env := envOf(t)
	env.mu.Lock()
	defer env.mu.Unlock()
	env.apps = append(env.apps, a)
	a.environ = env.list()
	return a
}

// getenvOf is this test's environment as a lookup, for the functions that take
// one rather than an app.
func getenvOf(t *testing.T) func(string) string {
	t.Helper()
	return isolateApp(t, &app{}).env
}

// isolateHome returns the directories this test's apps keep their state in.
// Calling it is only needed to prepare or inspect them: newTestApp and
// replFixture isolate on their own.
func isolateHome(t *testing.T) paths.Dirs {
	t.Helper()
	d, err := isolateApp(t, &app{}).locate()
	if err != nil {
		t.Fatal(err)
	}
	return d
}

func (e *testEnv) list() []string {
	list := make([]string, 0, len(e.values))
	for key, value := range e.values {
		list = append(list, key+"="+value)
	}
	sort.Strings(list)
	return list
}

// Two tests hold two profiles in one process, a second look finds the same
// one, and a subtest's change stays in the subtest.
func TestEachTestHoldsItsOwnEnvironment(t *testing.T) {
	t.Parallel()
	var mu sync.Mutex
	seen := map[string]string{}
	t.Run("apart", func(t *testing.T) {
		for _, name := range []string{"one", "two"} {
			t.Run(name, func(t *testing.T) {
				t.Parallel()
				d := isolateHome(t)
				a, _, _ := newTestApp(t, "")
				if got, err := a.locate(); err != nil || got != d {
					t.Errorf("the app located %+v (%v), want the profile isolateHome named %+v", got, err, d)
				}
				mu.Lock()
				defer mu.Unlock()
				seen[d.Data] = name
			})
		}
	})
	if len(seen) != 2 {
		t.Fatalf("two tests shared a profile: %v", seen)
	}

	first, again := isolateConnectorState(t), isolateHome(t)
	if again != first {
		t.Errorf("isolateHome moved the profile from %+v to %+v", first, again)
	}
	if fresh := isolateConnectorState(t); fresh == first {
		t.Errorf("isolateConnectorState returned a used profile %+v", fresh)
	}

	parent, _, _ := newTestApp(t, "")
	setEnv(t, "KOLK_ENV_PROBE", "parent")
	t.Run("subtest", func(t *testing.T) {
		setEnv(t, "KOLK_ENV_PROBE", "child")
		child, _, _ := newTestApp(t, "")
		if got := child.env("KOLK_ENV_PROBE"); got != "child" {
			t.Errorf("the subtest's app reads %q", got)
		}
		if child.env(paths.EnvDataDir) != parent.env(paths.EnvDataDir) {
			t.Error("the subtest lost its parent's profile")
		}
	})
	if got := parent.env("KOLK_ENV_PROBE"); got != "parent" {
		t.Errorf("a subtest's change reached its parent: %q", got)
	}
	if got := os.Getenv("KOLK_ENV_PROBE"); got != "" {
		t.Errorf("setEnv wrote %q to the process", got)
	}
}

// pastTheSnapshotNotice is what was said without the one line that depends on
// where the tests run. The tests' project is the folder kolk's source is in, and
// when that is not a git checkout, such as an unpacked archive, a session opens by
// saying that its snapshots cover less.
func pastTheSnapshotNotice(said string) string {
	notice, rest, _ := strings.Cut(said, "\n")
	if strings.HasPrefix(notice, "Snapshots cover kolk's own edits only: ") {
		return rest
	}
	return said
}
