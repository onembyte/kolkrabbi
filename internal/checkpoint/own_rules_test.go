package checkpoint

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"testing"
)

// ownRules are the places beside .gitignore where a person says what git ignores: for one
// project, or for all of theirs.
var ownRules = map[string]func(t *testing.T, project, rules string) (file string){
	"of the repository": func(t *testing.T, project, rules string) string {
		writeDeep(t, project, ".git/info/exclude", rules)
		return filepath.Join(project, ".git", "info", "exclude")
	},
	"in a file that the repository names": func(t *testing.T, project, rules string) string {
		write(t, project, ".git/mine", rules)
		gitOut(t, project, "config", "core.excludesFile", ".git/mine")
		return filepath.Join(project, ".git", "mine")
	},
	"of all their projects": func(t *testing.T, project, rules string) string {
		folder := t.TempDir()
		write(t, folder, "ignore", rules)
		write(t, folder, "gitconfig", "[core]\nexcludesFile = ~/ignore\n")
		t.Setenv("HOME", folder)
		t.Setenv("GIT_CONFIG_GLOBAL", filepath.Join(folder, "gitconfig"))
		return filepath.Join(folder, "ignore")
	},
	"where git looks for them": func(t *testing.T, project, rules string) string {
		folder := t.TempDir()
		writeDeep(t, folder, "git/ignore", rules)
		t.Setenv("XDG_CONFIG_HOME", folder)
		return filepath.Join(folder, "git", "ignore")
	},
	"at home": func(t *testing.T, project, rules string) string {
		folder := t.TempDir()
		writeDeep(t, folder, ".config/git/ignore", rules)
		t.Setenv("XDG_CONFIG_HOME", "")
		t.Setenv("HOME", folder)
		return filepath.Join(folder, ".config", "git", "ignore")
	},
}

// writeDeep is write for a file in a folder that may not be there.
func writeDeep(t *testing.T, dir, name, text string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(filepath.Join(dir, name)), 0o700); err != nil {
		t.Fatal(err)
	}
	write(t, dir, name, text)
}

// privateProject has a file and a folder that only the person has git ignore.
func privateProject(t *testing.T, where string) (store *Store, project, rules string) {
	t.Helper()
	t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
	project = newProject(t)
	rules = ownRules[where](t, project, "private.txt\nout/\n")
	write(t, project, "private.txt", "a password\n")
	writeDeep(t, project, "out/built", "built before\n")
	return openStore(t, project), project, rules
}

func openStore(t *testing.T, project string) *Store {
	t.Helper()
	store, err := Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	store.UseShadow(context.Background(), project)
	if store.Strategy() != StrategyShadow {
		t.Fatalf("no snapshots: %s", store.Notice())
	}
	return store
}

// What a person has git ignore is for no snapshot, wherever they say so: it can be a
// password, or very large. A command writes its output there, and an undo leaves it, as it
// leaves what .gitignore names.
func TestWhatOnlyThePersonIgnoresIsInNoSnapshot(t *testing.T) {
	gitOr(t, "git is required for the shadow store")
	for where := range ownRules {
		for _, all := range []bool{false, true} {
			t.Run(where+map[bool]string{false: "", true: ", undo all"}[all], func(t *testing.T) {
				store, project, _ := privateProject(t, where)
				ctx := context.Background()
				store.BeginTurn(ctx)
				for _, name := range []string{"private.txt", "out/built"} {
					if store.shadow.holds(ctx, store.snapshots[store.turn], name) {
						t.Errorf("the snapshot has %s", name)
					}
				}
				write(t, project, "out/new", "built now\n")
				write(t, project, "made.txt", "made\n")
				listed(t, store, project, "1 created made.txt")
				store.EndTurn(ctx)
				restored, _, _, err := store.UndoLastTurn(ctx, all)
				if err != nil || !slices.Equal(restored, []string{"made.txt"}) {
					t.Errorf("restored %q: %v", restored, err)
				}
				if a, b := read(t, project, "out/new"), read(t, project, "private.txt"); a != "built now\n" || b != "a password\n" {
					t.Errorf("out/new is %q and private.txt is %q", a, b)
				}
			})
		}
	}
}

// A rule that is gone does not make an old file a new one, which an undo would delete.
func TestARuleOfThePersonThatIsGoneDeletesNothing(t *testing.T) {
	gitOr(t, "git is required for the shadow store")
	for where := range ownRules {
		t.Run(where, func(t *testing.T) {
			store, project, rules := privateProject(t, where)
			ctx := context.Background()
			store.BeginTurn(ctx)
			write(t, project, "out/built", "built again\n")
			if err := os.WriteFile(rules, nil, 0o600); err != nil {
				t.Fatal(err)
			}
			store.EndTurn(ctx)
			again, err := Open(store.dir) // the session goes on another day
			if err != nil {
				t.Fatal(err)
			}
			again.UseShadow(ctx, project)
			if _, _, _, err := again.UndoLastTurn(ctx, true); err != nil {
				t.Fatal(err)
			}
			if a, b := read(t, project, "out/built"), read(t, project, "private.txt"); a != "built again\n" || b != "a password\n" {
				t.Errorf("out/built is %q and private.txt is %q", a, b)
			}
		})
	}
}

// The rules of one project count more than those of all, and each file is read as git
// reads it: without a line end after the last rule, and with a mark before the first.
func TestTheRulesOfOneProjectCountMore(t *testing.T) {
	gitOr(t, "git is required for the shadow store")
	t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
	project := newProject(t)
	ownRules["of all their projects"](t, project, "\ufeff*.log\n*.tmp")
	ownRules["of the repository"](t, project, "\ufeff!kept.log\n*.bak")
	names := []string{"kept.log", "a.log", "a.tmp", "a.bak", "a.txt"}
	for _, name := range names {
		write(t, project, name, "text\n")
	}
	store := openStore(t, project)
	store.BeginTurn(context.Background())
	for _, name := range names {
		if holds := store.shadow.holds(context.Background(), store.snapshots[1], name); holds != (name == "kept.log" || name == "a.txt") {
			t.Errorf("the snapshot has %s: %v", name, holds)
		}
	}
}

// A worktree has the rules of the repository that it belongs to.
func TestAWorktreeHasTheRulesOfItsRepository(t *testing.T) {
	gitOr(t, "git is required for the shadow store")
	t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
	project := newProject(t)
	ownRules["of the repository"](t, project, "private.txt\n")
	gitOut(t, project, "add", "-A")
	if out, err := exec.Command("git", "-C", project, "-c", "user.name=t", "-c", "user.email=t@t", "commit", "-qm", "one", "--allow-empty").CombinedOutput(); err != nil {
		t.Fatalf("%v: %s", err, out)
	}
	tree := filepath.Join(t.TempDir(), "tree")
	gitOut(t, project, "worktree", "add", "-q", "--detach", tree)
	write(t, tree, "private.txt", "a password\n")
	store := openStore(t, tree)
	store.BeginTurn(context.Background())
	if store.shadow.holds(context.Background(), store.snapshots[1], "private.txt") {
		t.Error("the snapshot has private.txt")
	}
}

// Git adds nothing when the file for the rules is a folder. That is no reason for a
// session to be without snapshots.
func TestRulesThatCannotBeReadStopNoSnapshot(t *testing.T) {
	gitOr(t, "git is required for the shadow store")
	project := newProject(t)
	gitOut(t, project, "config", "core.excludesFile", t.TempDir())
	folder := t.TempDir()
	write(t, folder, "gitconfig", "[core]\nexcludesFile = "+folder+"\n")
	t.Setenv("GIT_CONFIG_GLOBAL", filepath.Join(folder, "gitconfig"))
	store := openStore(t, project)
	store.BeginTurn(context.Background())
	if store.Strategy() != StrategyShadow {
		t.Errorf("no snapshots: %s", store.Notice())
	}
}

// The snapshots that an earlier version took have the files. By other rules those would be
// gone from the next one, as if they had been deleted.
func TestTheStoreOfAnEarlierVersionKeepsItsRules(t *testing.T) {
	gitOr(t, "git is required for the shadow store")
	t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
	project := newProject(t)
	write(t, project, "private.txt", "a password\n")
	store := openStore(t, project)
	store.BeginTurn(context.Background())
	store.EndTurn(context.Background())
	ownRules["of the repository"](t, project, "private.txt\n")
	again, err := Open(store.dir)
	if err != nil {
		t.Fatal(err)
	}
	again.UseShadow(context.Background(), project)
	again.BeginTurn(context.Background())
	write(t, project, "private.txt", "changed\n")
	listed(t, again, project, "2 edited private.txt")
	if restored := rewind(t, again); !slices.Equal(restored, []string{"private.txt"}) || read(t, project, "private.txt") != "a password\n" {
		t.Errorf("restored %q, and the file is %q", restored, read(t, project, "private.txt"))
	}
}
