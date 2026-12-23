package checkpoint

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// When the ignore rules change, git sees files that it ignored when the turn began.
// They were there before it, so no undo removes them: not one of all either.
func TestNoUndoRemovesWhatTheIgnoreRulesHid(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct {
		during, after string
		back          []string
		all           []string // what an undo of all puts back as well
	}{
		"a rule is gone":        {during: "echo '*.cfg' > .gitignore", back: []string{".gitignore"}},
		"all rules are gone":    {during: "rm .gitignore", back: []string{".gitignore"}},
		"a rule further down":   {during: "rm in/.gitignore", back: []string{"in/.gitignore"}},
		"and a file is made":    {during: "rm .gitignore; echo x > made.txt; echo x > out/made", back: []string{".gitignore", "made.txt"}},
		"after the turn":        {during: "echo x > made.txt", after: "rm .gitignore", back: []string{"made.txt"}, all: []string{".gitignore"}},
		"put back by hand":      {during: "cp .gitignore ../rules; rm .gitignore; echo x > made.txt", after: "mv ../rules .gitignore", back: []string{"made.txt"}},
		"in the turn and after": {during: "echo '*.cfg' > .gitignore; echo x > made.txt", after: "rm .gitignore in/.gitignore", back: []string{".gitignore", "made.txt"}, all: []string{"in/.gitignore"}},
	} {
		for _, command := range everyRewind {
			all := strings.HasSuffix(command, " all")
			t.Run(name+", "+command, func(t *testing.T) {
				t.Parallel()
				gitOr(t, "git is required for the shadow store")
				store, project := freshProject(t)
				t.Cleanup(func() { _ = os.Remove(filepath.Join(project, "..", "rules")) })
				does(t, project, "mkdir -p out/deep in && echo x > out/a && echo x > out/deep/b && echo x > local.cfg && echo '*.key' > in/.gitignore && echo x > in/the.key && echo x > 'in/a name.key'")
				before := everything(t, project)
				store.BeginTurn(context.Background())
				does(t, project, c.during)
				store.EndTurn(context.Background())
				does(t, project, c.after)
				take := store.UndoLastTurn
				if strings.HasPrefix(command, "rewind") {
					take = store.RewindLastTurn
				}
				restored, _, _, err := take(context.Background(), all)
				if err != nil {
					t.Fatal(err)
				}
				want := slices.Clone(c.back)
				if all {
					want = append(want, c.all...)
				}
				slices.Sort(want)
				slices.Sort(restored)
				if !slices.Equal(restored, want) {
					t.Errorf("%q are back, want %q", restored, want)
				}
				after := everything(t, project)
				for _, path := range before {
					if !slices.Contains(after, path) && (all || c.after == "") {
						t.Errorf("%s is gone", path)
					}
				}
				holds(t, project, map[string]string{".env": "KEY=original\n", "out/a": "x\n", "out/deep/b": "x\n", "local.cfg": "x\n", "in/the.key": "x\n", "in/a name.key": "x\n"})
				if exists(project, "made.txt") {
					t.Error("made.txt is still there")
				}
			})
		}
	}
}

// Nor are they among what is in question when a turn did not say where it ended.
func TestWhatTheIgnoreRulesHidIsNotInQuestion(t *testing.T) {
	t.Parallel()
	gitOr(t, "git is required for the shadow store")
	store, project := freshProject(t)
	store.BeginTurn(context.Background())
	if err := os.Remove(filepath.Join(project, ".gitignore")); err != nil {
		t.Fatal(err)
	}
	s := session{t, store, project}.again()
	var unknown *UnknownEnd
	if _, _, _, err := s.store.UndoLastTurn(context.Background(), false); !errors.As(err, &unknown) || !slices.Equal(unknown.Files, []string{".gitignore"}) {
		t.Errorf("err %v, want a refusal for .gitignore alone", err)
	}
	s.takes("undo all", []string{".gitignore"}, nil)
	holds(t, project, map[string]string{".env": "KEY=original\n"})
}

// A rule that came after a file does not make git forget the file: the snapshot holds
// it, and an undo of all puts it back like any other.
func TestAFileOlderThanTheRuleThatIgnoresItIsPutBack(t *testing.T) {
	t.Parallel()
	gitOr(t, "git is required for the shadow store")
	for _, command := range everyRewind {
		store, project := freshProject(t)
		s := session{t, store, project}
		does(t, project, "echo one > notes.log")
		store.BeginTurn(context.Background())
		does(t, project, "echo two > kept.txt")
		store.EndTurn(context.Background())
		does(t, project, "echo '*.log' >> .gitignore")
		store.BeginTurn(context.Background())
		does(t, project, "echo two > notes.log")
		store.EndTurn(context.Background())
		s.takes(command, []string{"notes.log"}, nil)
		holds(t, project, map[string]string{"notes.log": "one\n", "kept.txt": "two\n"})
	}
}
