package checkpoint

import (
	"context"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// The work of a subagent comes into the project in one go, and git writes it. The files
// are copied before that when no snapshot has them.

// lands is what git does with a subagent's work: every file is recorded, then it is done.
func (s session) lands(names, command string) {
	s.t.Helper()
	var paths []string
	for _, name := range strings.Fields(names) {
		paths = append(paths, filepath.Join(s.project, name))
	}
	if err := s.store.Record(context.Background(), "subagent", paths...); err != nil {
		s.t.Fatal(err)
	}
	does(s.t, s.project, command)
}

// anyWay runs a test in a turn that has begun: with a snapshot, after the snapshots have
// stopped, and outside a repository. What it is given ends the trouble that there is.
func anyWay(t *testing.T, before func(t *testing.T, project string), run func(t *testing.T, s session, over func())) {
	t.Helper()
	eachWay(t, func(t *testing.T, s session) {
		before(t, s.project)
		s.store.BeginTurn(context.Background())
		run(t, s, func() {})
	})
	t.Run("after the snapshots stopped", func(t *testing.T) {
		t.Parallel()
		gitOr(t, "git is required for the shadow store")
		store, project := freshProject(t)
		before(t, project)
		s := session{t, store, project}
		s.saw() // its snapshot has the files, and is not that of the next turn
		run(t, s, stopped(t, s))
	})
}

func TestWhatLandedInOneGoIsTakenBack(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct{ files, does string }{
		"an edit, a new file and one that is gone": {"bin/tool kept.txt new/a.txt sub/a.txt", "echo by a task > kept.txt; mkdir new; echo a > new/a.txt; rm sub/a.txt; echo x >> bin/tool"},
		"a file that is a folder now":              {"kept.txt kept.txt/a kept.txt/deep/b", "rm kept.txt; mkdir -p kept.txt/deep; echo a > kept.txt/a; echo b > kept.txt/deep/b"},
		"a folder that is a file now":              {"sub sub/a.txt sub/deep/b.txt", "rm -r sub; echo a file > sub"},
		"permissions":                              {"bin/tool kept.txt", "chmod 644 bin/tool; chmod 755 kept.txt"},
	} {
		for _, command := range everyRewind {
			t.Run(name+", "+command, func(t *testing.T) {
				t.Parallel()
				anyWay(t, func(t *testing.T, project string) {
					put(t, project, "sub/a.txt", "a\n")
					put(t, project, "sub/deep/b.txt", "b\n")
					put(t, project, "bin/tool", "#!/bin/sh\n")
					does(t, project, "chmod 755 bin/tool; chmod 644 kept.txt")
				}, func(t *testing.T, s session, over func()) {
					was := tree(t, s.project)
					s.lands(c.files, c.does)
					s.store.SawAll()
					s.store.EndTurn(context.Background())
					s.unseen(false, false, false)
					over()
					s.takesAny(command)
					if now := tree(t, s.project); !maps.Equal(now, was) {
						t.Errorf("now %v\nwant %v", now, was)
					}
					for file, mode := range map[string]os.FileMode{"bin/tool": 0o755, "kept.txt": 0o644} {
						if info, err := os.Stat(filepath.Join(s.project, file)); err != nil || info.Mode().Perm() != mode {
							t.Errorf("%s: %v, %v", file, info.Mode(), err)
						}
					}
				})
			})
		}
	}
}

// A copy is only made of what the snapshot does not have. That can be a file which is in
// git although the rules of the project ignore it.
func TestOnlyWhatNoSnapshotHasIsCopied(t *testing.T) {
	t.Parallel()
	gitOr(t, "git is required for the shadow store")
	store, project := freshProject(t)
	s := session{t, store, project}
	for _, name := range []string{"one.txt", "sub/two.txt", "clé.txt", "app.cfg"} {
		put(t, project, name, "mine\n")
	}
	store.BeginTurn(context.Background())
	const files = "app.cfg clé.txt kept.txt new.txt one.txt sub/two.txt"
	s.lands(files, "for f in "+files+"; do echo by a task > $f; done")
	store.EndTurn(context.Background())
	var copied []string
	for _, e := range store.entries {
		copied = append(copied, filepath.Base(e.Path))
	}
	if want := []string{"app.cfg", "new.txt"}; !slices.Equal(copied, want) {
		t.Errorf("copied %q, want %q", copied, want)
	}
	s.takes("undo", strings.Fields(files), nil)
	holds(t, project, map[string]string{"app.cfg": "mine\n", "clé.txt": "mine\n", "sub/two.txt": "mine\n", "new.txt": ""})
}

// Somebody has put a file of theirs into the folder that a task made of a file.
func TestAFolderWithTheirFileInItStays(t *testing.T) {
	t.Parallel()
	for _, command := range []string{"undo", "rewind"} {
		t.Run(command, func(t *testing.T) {
			t.Parallel()
			anyWay(t, func(*testing.T, string) {}, func(t *testing.T, s session, over func()) {
				s.lands("kept.txt kept.txt/a", "rm kept.txt; mkdir kept.txt; echo a > kept.txt/a")
				s.store.EndTurn(context.Background())
				over()
				put(t, s.project, "kept.txt/mine", "my own\n")
				s.takes(command, []string{"kept.txt/a"}, []string{"kept.txt"})
				holds(t, s.project, map[string]string{"kept.txt/mine": "my own\n", "kept.txt/a": ""})
				remove(t, s.project, "kept.txt/mine")
				s.takes(command+" all", []string{"kept.txt"}, nil)
				holds(t, s.project, map[string]string{"kept.txt": "one\n"})
			})
		})
	}
}

// Nothing may be written when one of the files cannot be copied, and then nothing is said
// to have been changed either.
func TestACopyThatCannotBeMadeLeavesNoRecord(t *testing.T) {
	t.Parallel()
	anyWay(t, func(t *testing.T, project string) {
		put(t, project, "a.cfg", "a\n")
		put(t, project, "b.cfg", "b\n")
		does(t, project, "chmod 000 b.cfg")
	}, func(t *testing.T, s session, over func()) {
		edit(t, s.store, s.project, ".env", "KEY=by a turn\n")
		var paths []string
		for _, name := range []string{"a.cfg", "b.cfg", "new.cfg"} {
			paths = append(paths, filepath.Join(s.project, name))
		}
		if err := s.store.Record(context.Background(), "subagent", paths...); err == nil {
			t.Fatal("a file that cannot be read was copied")
		}
		s.store.EndTurn(context.Background())
		over()
		changes, err := s.store.Changes(context.Background())
		if err != nil || len(changes) != 1 || filepath.Base(changes[0].Path) != ".env" {
			t.Errorf("%+v, %v", changes, err)
		}
		if len(s.again().store.entries) != 1 {
			t.Errorf("on disk: %+v", s.again().store.entries)
		}
	})
}

// What a landing deleted is listed as that, from a copy as from a snapshot.
func TestAFileThatACopyIsLeftOfIsListedAsDeleted(t *testing.T) {
	t.Parallel()
	anyWay(t, func(*testing.T, string) {}, func(t *testing.T, s session, over func()) {
		s.lands(".env kept.txt", "rm .env; echo by a task > kept.txt")
		s.store.EndTurn(context.Background())
		over()
		for what, list := range map[string]func(context.Context) ([]Change, error){"by turn": s.store.Changes, "of the session": s.store.SessionChanges} {
			changes, err := list(context.Background())
			kinds := map[string]string{}
			for _, c := range changes {
				kinds[filepath.Base(c.Path)] = c.Kind
			}
			if want := map[string]string{".env": Deleted, "kept.txt": Edited}; err != nil || !maps.Equal(kinds, want) {
				t.Errorf("%s: %v, %v, want %v", what, kinds, err, want)
			}
		}
	})
}
