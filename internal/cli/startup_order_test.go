package cli

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/onembyte/kolkrabbi/internal/cli/startmodel"
	"github.com/onembyte/kolkrabbi/internal/config"
	"github.com/onembyte/kolkrabbi/internal/engine"
	"github.com/onembyte/kolkrabbi/internal/local"
	"github.com/onembyte/kolkrabbi/internal/provider"
	"github.com/onembyte/kolkrabbi/internal/shell"
)

// Startup is a sequence, and part of what it promises is the order: what a
// person reads top to bottom, and what exists on disk when a stage refuses.
// The stages are separate functions (O13.1); this holds the sequence.

// sessionFiles names what startup has put in the sessions directory, by the
// part of the name after the session id.
func sessionFiles(t *testing.T, dir string) string {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil && !os.IsNotExist(err) {
		t.Fatal(err)
	}
	var kinds []string
	for _, entry := range entries {
		_, kind, _ := strings.Cut(entry.Name(), ".")
		kinds = append(kinds, kind)
	}
	return strings.Join(kinds, " ")
}

func TestStartupSpeaksAndOpensThingsInOrder(t *testing.T) {
	dirs := storeFirstRunKey(t)
	// Outside a repository, so the snapshot stage has something to say.
	t.Chdir(t.TempDir())
	if err := config.Save(dirs.ConfigFile(), &config.Config{
		Model: startmodel.LegacyPreset,
		Slots: map[string]string{"plannr": "vendor/model"},
	}); err != nil {
		t.Fatal(err)
	}

	a, _, errOut := newTestApp(t, "")
	var stages []string
	a.discoverHost = func(context.Context) local.Host {
		stages = append(stages, "host")
		return local.Host{State: local.HostAbsent}
	}
	a.chooseDefault = func(catalog []provider.ModelInfo) startmodel.Choice {
		stages = append(stages, "model")
		if len(catalog) == 0 {
			t.Error("the model was chosen before the catalog was loaded")
		}
		if saved, err := config.Load(dirs.ConfigFile()); err != nil || saved.Model != "" {
			t.Errorf("the model was chosen before the migrated config was saved: %+v, %v", saved, err)
		}
		if got := sessionFiles(t, dirs.Sessions()); got != "" {
			t.Errorf("startup opened %q before it had a model", got)
		}
		return startmodel.Choice{Model: "free/model", Free: true, Warning: "about the model"}
	}

	ag, err := a.newAgent(context.Background(), &options{debug: true})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _, _ = a.releaseRun(ag) })

	// One discovery is shared by everything that needs the host.
	if got := strings.Join(stages, " "); got != "host model" {
		t.Errorf("stages ran as %q, want host then model, once each", got)
	}
	said := errOut.String()
	at := 0
	for _, want := range []string{
		"warning: " + startmodel.LegacyPreset + " is no longer guaranteed free",
		"warning: about the model",
		"is not a git repository",
		"config: unknown model slot plannr",
	} {
		i := strings.Index(said[at:], want)
		if i < 0 {
			t.Fatalf("startup did not say %q in its place; it said:\n%s", want, said)
		}
		at += i + len(want)
	}
	if lines := strings.Count(said, "\n"); lines != 4 {
		t.Errorf("startup said %d lines, want these 4:\n%s", lines, said)
	}
	opened := sessionFiles(t, dirs.Sessions())
	for _, want := range []string{"ckpt", "debug.log", "events.ndjson", "lock"} {
		if !strings.Contains(opened, want) {
			t.Errorf("startup opened %q, without %s", opened, want)
		}
	}
}

// A subagent works in the same place of the project as the person does.
func TestStartupKnowsWhereInTheProjectItIs(t *testing.T) {
	project := t.TempDir()
	for _, dir := range []string{".git", filepath.Join("sub", "deep")} {
		if err := os.MkdirAll(filepath.Join(project, dir), 0o750); err != nil {
			t.Fatal(err)
		}
	}
	link := filepath.Join(t.TempDir(), "link")
	if err := os.Symlink(filepath.Join(project, "sub"), link); err != nil {
		t.Skip("no symlinks here:", err)
	}
	for start, want := range map[string]string{
		project:                               "",
		filepath.Join(project, "sub", "deep"): filepath.Join("sub", "deep"),
	} {
		t.Chdir(start)
		a, _, _ := newTestApp(t, "")
		setEnv(t, "OPENROUTER_API_KEY", "sk-or-v1-test")
		ag, err := a.newAgent(context.Background(), &options{})
		if err != nil {
			t.Fatal(err)
		}
		if ag.Folder != want {
			t.Errorf("started in %s: folder %q, want %q", start, ag.Folder, want)
		}
		_, _ = a.releaseRun(ag)
	}
	// The folder has two names, and the project is known by the other one.
	t.Chdir(link)
	if root, err := shell.VerifiedDir("project", project); err != nil || folderIn(root) != "sub" {
		t.Errorf("through a link: folder %q (%v), want sub", folderIn(root), err)
	}
	t.Chdir(t.TempDir())
	if got := folderIn(project); got != "" {
		t.Errorf("outside the project: folder %q", got)
	}
}

// A refusal says why and leaves nothing of a session that never started.
func TestARefusedStartOpensNothing(t *testing.T) {
	t.Parallel()
	for name, tc := range map[string]struct {
		options options
		refuse  bool
		want    string
	}{
		"a mistyped permission": {options: options{permission: "yolo"}, want: "is not one of ask"},
		"a missing session":     {options: options{session: "s_missing"}, want: "s_missing"},
		"no model allowed":      {refuse: true, want: "routing.on_free_exhausted"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			dirs := storeFirstRunKey(t)
			if err := config.Save(dirs.ConfigFile(), &config.Config{
				Routing: config.RoutingSettings{OnFreeExhausted: engine.OnFreeExhaustedStop},
			}); err != nil {
				t.Fatal(err)
			}
			a, _, _ := newTestApp(t, "")
			a.chooseDefault = func([]provider.ModelInfo) startmodel.Choice {
				if !tc.refuse {
					t.Error("a refused start went on to choose a model")
				}
				return startmodel.Choice{Model: "vendor/paid"}
			}
			if _, err := a.newAgent(context.Background(), &tc.options); err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("newAgent = %v, want a refusal naming %q", err, tc.want)
			}
			if got := sessionFiles(t, dirs.Sessions()); got != "" {
				t.Errorf("a refused start left %q", got)
			}
			if a.sessionHold != nil || a.debugLog != nil {
				t.Error("a refused start holds a session")
			}
			if tc.options.permission != "" {
				if _, err := os.Stat(filepath.Join(dirs.Data, ".gitignore")); err == nil {
					t.Error("a mistyped flag was refused only after the profile was opened")
				}
			}
		})
	}
}
