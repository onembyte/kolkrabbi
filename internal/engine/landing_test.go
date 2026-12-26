package engine

import (
	"context"
	"path/filepath"
	"strings"
	"testing"

	"github.com/onembyte/kolkrabbi/internal/enginetest"
	"github.com/onembyte/kolkrabbi/internal/shell"
)

// What a subagent commits in its own tree is in the person's files, and nobody is told
// that the commit is in their history.
func TestWhatASubagentCommitsArrives(t *testing.T) {
	t.Parallel()
	project := aProject(t)
	srv := enginetest.New(calls("bash", map[string]string{"command": "echo new > new.txt; echo KEY=1 > .env; mkdir build; echo b > build/b; git add new.txt; git -c user.name=t -c user.email=t@t commit -qm mine"}), enginetest.Step{Text: "committed it"})
	defer srv.Close()
	a, out, _, _ := newTestAgentInternal(t, srv, ModeAgent)
	a.Root, a.Isolator = project, shell.NewWorktreeIsolator(filepath.Join(t.TempDir(), "trees"))
	outcomes, err := a.runTasks(context.Background(), "one file", twoEdits()[:1])
	if err != nil || outcomes[0].Status != statusDone {
		t.Fatalf("%+v, %v", outcomes, err)
	}
	if !there(filepath.Join(project, "new.txt")) {
		t.Error("new.txt did not arrive")
	}
	for where, said := range map[string]string{"the result": outcomes[0].Result, "the person": out.String()} {
		if !strings.Contains(said, "its commit is not in your history") || !strings.Contains(said, "git ignores: build/") {
			t.Errorf("%s: %q", where, said)
		}
	}
	if !strings.HasPrefix(outcomes[0].Result, "committed it\n") {
		t.Errorf("the result is now %q", outcomes[0].Result)
	}
	if told := srv.Requests[0][0].Content; !strings.Contains(told, "not committed") {
		t.Errorf("the subagent was told %q", told)
	}
}

// A tree that holds work which is nowhere else is not removed.
func TestATreeWithWorkInItStays(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct {
		command string
		status  status
	}{
		"a repository in it": {"echo new > new.txt; mkdir app; git init -q app; echo code > app/main.go", statusDone},
		"cannot be read":     {"echo new > new.txt; rm .git", statusFailed},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			srv := enginetest.New(calls("bash", map[string]string{"command": c.command}), enginetest.Step{Text: "done"})
			defer srv.Close()
			a, out, _, _ := newTestAgentInternal(t, srv, ModeAgent)
			trees := filepath.Join(t.TempDir(), "trees")
			a.Root, a.Isolator = aProject(t), shell.NewWorktreeIsolator(trees)
			outcomes, err := a.runTasks(context.Background(), "one file", twoEdits()[:1])
			if err != nil || outcomes[0].Status != c.status {
				t.Fatalf("%+v, %v", outcomes, err)
			}
			kept, _ := filepath.Glob(filepath.Join(trees, "*", "new.txt"))
			if len(kept) != 1 || !strings.Contains(out.String(), filepath.Dir(kept[0])) {
				t.Errorf("kept %q, and the person was told %q", kept, out)
			}
		})
	}
}

func TestWhatIsSaidOfALanding(t *testing.T) {
	t.Parallel()
	for want, l := range map[string]shell.Landing{
		"": {},
		"its commit is not in your history: what it changed is in your files, not committed":       {Commits: 1},
		"its 3 commits are not in your history: what they changed is in your files, not committed": {Commits: 3},
		"not brought over, because git ignores: .env, z.log, build/":                               {Ignored: []string{".env", "build/", "z.log"}},
		"not brought over, because git ignores: 1, 2, 3, 4, 5 and 2 more":                          {Ignored: []string{"1", "2", "3", "4", "5", "6", "7"}},
		"not brought over, because git ignores: 1, 2, 3, 4, 5, 6":                                  {Ignored: []string{"1", "2", "3", "4", "5", "6"}},
		`not brought over, because git ignores: "a\x1b[2Jb", clé`:                                  {Ignored: []string{"a\x1b[2Jb", "clé"}},
		"not brought over, because git ignores: .env (still in /t)":                                {Ignored: []string{".env"}, Tree: "/t"},
		"not brought over, because git takes it for another repository: app (it is still in /t)":   {Nested: []string{"app"}, Tree: "/t"},
		"not looked into, because kolk may not open it: data/ (it is still in /t)":                 {Closed: []string{"data/"}, Tree: "/t"},
		"its commit is not in your history: what it changed is in your files, not committed; " +
			"not brought over, because git takes it for another repository: app (it is still in /t); not brought over, because git ignores: .env (still in /t)": {
			Commits: 1, Nested: []string{"app"}, Tree: "/t", Ignored: []string{".env"}},
	} {
		if got := notBroughtOver(l); got != want {
			t.Errorf("%+v\n got %q\nwant %q", l, got, want)
		}
	}
}

// stopped is an isolator whose run is cancelled while the work is brought over.
type stopped struct {
	*fakeIsolator
	cancel context.CancelFunc
}

func (s stopped) Land(ctx context.Context, root, dir string, keep func([]string) error) (shell.Landing, error) {
	s.cancel()
	return shell.Landing{Tree: dir}, ctx.Err()
}

// Nobody wants the work of a run that was cancelled, so its tree does not stay either.
func TestACancelledLandingLeavesNoTree(t *testing.T) {
	t.Parallel()
	srv := enginetest.New(enginetest.Step{Text: "done"})
	defer srv.Close()
	a, _, _, _ := newTestAgentInternal(t, srv, ModeAgent)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	iso := &fakeIsolator{}
	a.Isolator = stopped{iso, cancel}
	if _, err := a.runTasks(ctx, "one", twoEdits()[:1]); err == nil {
		t.Error("the run was not cancelled")
	}
	if isolated, _, released := iso.counts(); isolated != 1 || released != 1 {
		t.Errorf("%d trees made, %d removed", isolated, released)
	}
}
