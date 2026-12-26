package engine

import (
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/onembyte/kolkrabbi/internal/enginetest"
	"github.com/onembyte/kolkrabbi/internal/provider"
	"github.com/onembyte/kolkrabbi/internal/shell"
)

// aProject is a repository with one commit: sub/a.txt, and a rule that ignores build.
func aProject(t *testing.T) string {
	t.Helper()
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git is required for a worktree")
	}
	project, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	for name, body := range map[string]string{"sub/a.txt": "a\n", ".gitignore": "build/\n"} {
		if err := os.MkdirAll(filepath.Dir(filepath.Join(project, name)), 0o750); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(project, name), []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	for _, args := range [][]string{{"init", "-q"}, {"add", "-A"}, {"-c", "user.name=t", "-c", "user.email=t@t", "commit", "-q", "-m", "one"}} {
		if out, err := exec.Command("git", append([]string{"-C", project}, args...)...).CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	return project
}

// watched is the real isolator. It looks at both trees when the work is brought over.
type watched struct {
	shell.WorktreeIsolator
	atLanding func(root, dir string)
}

func (w watched) Land(ctx context.Context, root, dir string, keep func([]string) error) (shell.Landing, error) {
	w.atLanding(root, dir)
	return w.WorktreeIsolator.Land(ctx, root, dir, keep)
}

func calls(name string, args map[string]string) enginetest.Step {
	b, _ := json.Marshal(args)
	return enginetest.Step{ToolCalls: []provider.ToolCall{{ID: "c1", Type: "function", Function: provider.FunctionCall{Name: name, Arguments: string(b)}}}}
}

func there(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

// A subagent that uses kolk's own tools works in the tree it was given. The
// person's tree has its work when that is brought over, and not before.
func TestASubagentsToolsWorkInItsOwnTree(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct {
		permission Permission
		call       func(project string) enginetest.Step
		folder     string
		lands      string
	}{
		"a file": {PermissionFullAuto, func(string) enginetest.Step {
			return calls("write_file", map[string]string{"path": "new.txt", "content": "new\n"})
		}, "", "new.txt"},
		"a file, where nobody can be asked": {PermissionAutoApprove, func(string) enginetest.Step {
			return calls("write_file", map[string]string{"path": "new.txt", "content": "new\n"})
		}, "", "new.txt"},
		"a file, by its full name": {PermissionAutoApprove, func(project string) enginetest.Step {
			return calls("write_file", map[string]string{"path": filepath.Join(project, "sub", "new.txt"), "content": "new\n"})
		}, "", "sub/new.txt"},
		"a file, from a folder of the project": {PermissionAutoApprove, func(string) enginetest.Step {
			return calls("write_file", map[string]string{"path": "new.txt", "content": "new\n"})
		}, "sub", "sub/new.txt"},
		"a command": {PermissionFullAuto, func(string) enginetest.Step {
			return calls("bash", map[string]string{"command": "echo new > new.txt"})
		}, "", "new.txt"},
		"a command, from a folder of the project": {PermissionFullAuto, func(string) enginetest.Step {
			return calls("bash", map[string]string{"command": "echo new > new.txt"})
		}, "sub", "sub/new.txt"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			project := aProject(t)
			srv := enginetest.New(c.call(project), enginetest.Step{Text: "done"})
			defer srv.Close()
			a, out, _, _ := newTestAgentInternal(t, srv, ModeAgent)
			a.Root, a.Folder, a.Permission = project, c.folder, c.permission
			landed := false
			a.Isolator = watched{shell.NewWorktreeIsolator(filepath.Join(t.TempDir(), "trees")), func(root, dir string) {
				landed = true
				if there(filepath.Join(root, c.lands)) || !there(filepath.Join(dir, c.lands)) {
					t.Errorf("before the work is brought over it is in the person's tree: %v, in its own: %v", there(filepath.Join(root, c.lands)), there(filepath.Join(dir, c.lands)))
				}
			}}
			outcomes, err := a.runTasks(context.Background(), "one file", twoEdits()[:1])
			if err != nil || outcomes[0].Status != statusDone || !landed {
				t.Fatalf("%+v, %v, landed %v\n%s", outcomes, err, landed, out)
			}
			if !there(filepath.Join(project, c.lands)) {
				t.Errorf("%s did not arrive\n%s", c.lands, out)
			}
			where := strings.SplitN(srv.Requests[0][0].Content, "working directory ", 2)[1]
			where = where[:strings.Index(where, ";")]
			if strings.HasPrefix(where, project) || !strings.HasSuffix(where, filepath.FromSlash(c.folder)) {
				t.Errorf("it was told it works in %s", where)
			}
		})
	}
}

// A vendor's own program starts at the top of the tree, and is told so.
func TestAVendorsProgramIsToldTheTopOfItsTree(t *testing.T) {
	t.Parallel()
	srv := enginetest.New()
	defer srv.Close()
	a, _, _, _ := newTestAgentInternal(t, srv, ModeAgent)
	a.Root, a.Folder, a.Isolator = "/project", "sub", &fakeIsolator{}
	var opened, told string
	a.SubagentBackend = func(_ context.Context, _, _, _ string, c SubagentCapabilities) (ChatBackend, error) {
		opened = c.Workspace
		return vendorChild{closed: true, record: func(msgs []provider.Message) { told = msgs[0].Content }}, nil
	}
	if _, err := a.runTasks(context.Background(), "one", twoEdits()[:1]); err != nil {
		t.Fatal(err)
	}
	if opened == "" || !strings.Contains(told, "working directory "+opened+";") || !strings.Contains(told, "a copy of the project") {
		t.Errorf("it was opened in %q and told %q", opened, told)
	}
}

// A rule that names a file in the project is about the subagent's version of it.
func TestARuleHoldsInASubagentsOwnTree(t *testing.T) {
	t.Parallel()
	project := aProject(t)
	for _, pattern := range []string{"sub/*", filepath.ToSlash(project) + "/sub/*"} {
		rule, err := ParseRule("deny write(" + pattern + ")")
		if err != nil {
			t.Fatal(err)
		}
		srv := enginetest.New(calls("write_file", map[string]string{"path": "sub/new.txt", "content": "new\n"}), enginetest.Step{Text: "done"})
		defer srv.Close()
		a, _, _, _ := newTestAgentInternal(t, srv, ModeAgent)
		a.Root, a.Rules = project, Rules{rule}
		a.Isolator = shell.NewWorktreeIsolator(filepath.Join(t.TempDir(), "trees"))
		if _, err := a.runTasks(context.Background(), "one file", twoEdits()[:1]); err != nil {
			t.Fatal(err)
		}
		if there(filepath.Join(project, "sub", "new.txt")) {
			t.Errorf("%s: the file was written", pattern)
		}
		if answer := srv.Requests[1][len(srv.Requests[1])-1].Content; !strings.Contains(answer, "not allowed") {
			t.Errorf("%s: the tool said %q", pattern, answer)
		}
	}
}

// The sandbox lets a command write in one tree, and that is the one it works in.
func TestTheSandboxGoesWithTheTree(t *testing.T) {
	t.Parallel()
	a := &Agent{Options: Options{Root: "/project", Folder: "sub", Sandbox: &shell.Sandbox{Root: "/project", Temp: "/tmp", Network: shell.NetworkDeny}}}
	own := a.toolOptions("/trees/one")
	if own.Root != "/trees/one" || own.Dir != filepath.Join("/trees/one", "sub") || own.Project != "/project" ||
		own.Sandbox.Root != "/trees/one" || own.Sandbox.Temp != "/tmp" || own.Sandbox.Network != shell.NetworkDeny {
		t.Errorf("in its own tree: %+v, sandbox %+v", own, own.Sandbox)
	}
	if shared := a.toolOptions("/project"); shared.Root != "/project" || shared.Dir != "" || shared.Project != "" || shared.Sandbox != a.Sandbox || a.Sandbox.Root != "/project" {
		t.Errorf("in the person's tree: %+v, sandbox %+v", shared, shared.Sandbox)
	}
	a.Sandbox = nil
	if own := a.toolOptions("/trees/one"); own.Sandbox != nil {
		t.Errorf("a sandbox nobody turned on: %+v", own.Sandbox)
	}
}

// What a subagent is told about where it works is so.
func TestASubagentIsToldWhereItWorks(t *testing.T) {
	t.Parallel()
	const copied = "a copy of the project"
	for name, c := range map[string]struct {
		isolator Isolator
		kind     Kind
		copied   bool
		where    string
	}{
		"in the person's tree": {nil, KindEdit, false, filepath.Join("/project", "sub")},
		"to read":              {&fakeIsolator{}, KindResearch, false, filepath.Join("/project", "sub")},
		"in its own":           {&fakeIsolator{}, KindEdit, true, filepath.Join("/project", ".worktrees")},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			srv := enginetest.New(enginetest.Step{Text: "done"})
			defer srv.Close()
			a, _, _, _ := newTestAgentInternal(t, srv, ModeAgent)
			a.Root, a.Folder, a.Isolator = "/project", "sub", c.isolator
			if _, err := a.runTasks(context.Background(), "one", []Task{{Title: "one", Kind: c.kind, Model: "mock/model"}}); err != nil {
				t.Fatal(err)
			}
			told := srv.Requests[0][0].Content
			if !strings.Contains(told, "working directory "+c.where) || strings.Contains(told, copied) != c.copied || strings.Contains(told, "ignores") != c.copied {
				t.Errorf("it was told %q", told)
			}
		})
	}
}
