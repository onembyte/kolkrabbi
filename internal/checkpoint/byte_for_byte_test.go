package checkpoint

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// conversions are the ways in which a project, or the person for all of theirs, can have
// git keep a file in another form than the one it has in the tree. Each has a text that
// does not survive that.
var conversions = map[string]struct{ attributes, settings, text string }{
	"none":                          {text: "one\r\ntwo\n"},
	"git finds the text":            {attributes: "* text=auto\n", text: "one\r\ntwo\r\n"},
	"with both endings":             {attributes: "* text=auto\n", text: "one\r\ntwo\nthree\r\n"},
	"with a lone return":            {attributes: "*.txt text\n", text: "one\rtwo\r\n"},
	"always as Unix has it":         {attributes: "*.txt text eol=lf\n", text: "one\r\ntwo\r\n"},
	"always as Windows has it":      {attributes: "*.txt text eol=crlf\n", text: "one\ntwo\n"},
	"the old name for it":           {attributes: "*.txt crlf\n", text: "one\r\ntwo\r\n"},
	"for every project":             {settings: "* text=auto eol=crlf\n", text: "one\ntwo\n"},
	"with the name of the version":  {attributes: "*.txt ident\n", text: "$Id: of another tool $\n"},
	"in another encoding":           {attributes: "*.txt working-tree-encoding=UTF-16LE\n", text: "\xff\xfeo\x00n\x00"},
	"in an encoding that it is not": {attributes: "*.txt working-tree-encoding=UTF-16\n", text: "one\n"},
	"through a filter":              {attributes: "*.txt filter=strip\n", text: "code\noutput 42\n"},
	"through one that fails":        {attributes: "*.txt filter=gone\n", text: "a large file\n"},
}

// convertingProject is a project with one of them, and a store for its snapshots. Not for
// a parallel test: git finds the settings through the environment.
func convertingProject(t *testing.T, name string) (*Store, string) {
	t.Helper()
	c, folder := conversions[name], t.TempDir()
	write(t, folder, "attributes", c.settings)
	// What git puts into each new repository of theirs, and so into the store.
	template := filepath.Join(folder, "template")
	if err := os.MkdirAll(filepath.Join(template, "info"), 0o700); err != nil {
		t.Fatal(err)
	}
	write(t, template, "info/attributes", "*.txt text eol=crlf\n")
	write(t, folder, "gitconfig", "[core]\nautocrlf = true\nattributesFile = "+filepath.Join(folder, "attributes")+"\n"+
		"[init]\ntemplateDir = "+template+"\n"+
		"[filter \"strip\"]\nclean = grep -v output\nsmudge = cat\n[filter \"gone\"]\nclean = false\nsmudge = false\nrequired = true\n")
	t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
	project := newProject(t)
	t.Setenv("GIT_CONFIG_GLOBAL", filepath.Join(folder, "gitconfig"))
	write(t, project, ".gitattributes", c.attributes)
	write(t, project, "a.txt", c.text)
	write(t, project, "same.txt", c.text)
	store, err := Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	store.UseShadow(context.Background(), project)
	return store, project
}

// Git keeps text with the endings of Unix, a notebook without its output, a large file
// somewhere else: what it takes for the same file is not the same file for the person. A
// snapshot is of the tree as it is, so that an undo gives back what was there.
func TestAnUndoGivesAFileBackByteForByte(t *testing.T) {
	gitOr(t, "git is required for the shadow store")
	for name, c := range conversions {
		for how, back := range map[string]func(*Store) ([]string, map[string]string, error){
			"undo": func(s *Store) ([]string, map[string]string, error) {
				restored, _, kept, err := s.UndoLastTurn(context.Background(), false)
				return restored, kept, err
			},
			"undo all": func(s *Store) ([]string, map[string]string, error) {
				restored, _, kept, err := s.UndoLastTurn(context.Background(), true)
				return restored, kept, err
			},
			"task": func(s *Store) ([]string, map[string]string, error) {
				took, err := s.RewindTask(context.Background(), 1)
				return took.Restored, took.Kept, err
			},
		} {
			t.Run(name+", "+how, func(t *testing.T) {
				store, project := convertingProject(t, name)
				ctx := context.Background()
				store.BeginTurn(ctx)
				task := store.BeginTask(ctx, "edit")
				write(t, project, "a.txt", "something else\n")
				store.EndTask(ctx, task)
				store.EndTurn(ctx)
				if store.Strategy() != StrategyShadow {
					t.Fatalf("no snapshots: %s", store.Notice())
				}
				restored, kept, err := back(store)
				if err != nil || !slices.Equal(restored, []string{"a.txt"}) || len(kept) > 0 {
					t.Errorf("restored %q, kept %q: %v", restored, kept, err)
				}
				for _, file := range []string{"a.txt", "same.txt"} {
					if got := read(t, project, file); got != c.text {
						t.Errorf("%s is %q and was %q", file, got, c.text)
					}
				}
			})
		}
	}
}

// A command that changes nothing but the endings, or an output that the filter takes out,
// changed the file.
func TestAChangeThatGitDoesNotSeeIsOne(t *testing.T) {
	gitOr(t, "git is required for the shadow store")
	for name, after := range map[string]string{
		"git finds the text":       "one\ntwo\n",
		"always as Windows has it": "one\r\ntwo\r\n",
		"through a filter":         "code\noutput 43\n",
	} {
		t.Run(name, func(t *testing.T) {
			store, project := convertingProject(t, name)
			ctx := context.Background()
			store.BeginTurn(ctx)
			write(t, project, "a.txt", after)
			listed(t, store, project, "1 edited a.txt")
			was, is := compare(t, store, since(t, store, project)["a.txt"])
			if was.Text != conversions[name].text || is.Text != after {
				t.Errorf("before %q, after %q", was.Text, is.Text)
			}
			if restored := rewind(t, store); !slices.Equal(restored, []string{"a.txt"}) || read(t, project, "a.txt") != conversions[name].text {
				t.Errorf("restored %q, and the file is %q", restored, read(t, project, "a.txt"))
			}
		})
	}
}

// The part that the turn has in a file which the person changed too is taken out of the
// file as it is, and the rest keeps its endings.
func TestAPartIsTakenOutOfTheTextAsItIs(t *testing.T) {
	gitOr(t, "git is required for the shadow store")
	store, project := convertingProject(t, "git finds the text")
	const lines = "1\r\n2\r\n3\r\n4\r\n5\r\n6\r\n7\r\n"
	write(t, project, "a.txt", lines)
	ctx := context.Background()
	store.BeginTurn(ctx)
	write(t, project, "a.txt", "ONE\r\n2\r\n3\r\n4\r\n5\r\n6\r\n7\r\n")
	store.EndTurn(ctx)
	write(t, project, "a.txt", "ONE\r\n2\r\n3\r\n4\r\n5\r\n6\r\nSEVEN\r\n")
	_, parted, kept, err := store.UndoLastTurn(ctx, false)
	if err != nil || !slices.Equal(parted, []string{"a.txt"}) {
		t.Fatalf("parted %q, kept %q: %v", parted, kept, err)
	}
	if got := read(t, project, "a.txt"); got != "1\r\n2\r\n3\r\n4\r\n5\r\n6\r\nSEVEN\r\n" {
		t.Errorf("the file is %q", got)
	}
}

// A store is written at each turn and read at an undo. Large files that git filters away,
// pictures and archives, do not get smaller, and compressing them took four times as long.
func TestTheStoreDoesNotCompress(t *testing.T) {
	gitOr(t, "git is required for the shadow store")
	store, project := convertingProject(t, "through one that fails")
	write(t, project, "a.txt", strings.Repeat("the same line\n", 10000))
	store.BeginTurn(context.Background())
	var kept int64
	err := filepath.WalkDir(filepath.Join(store.dir, "shadow.git", "objects"), func(_ string, d os.DirEntry, err error) error {
		if err == nil && !d.IsDir() {
			var info os.FileInfo
			if info, err = d.Info(); err == nil {
				kept += info.Size()
			}
		}
		return err
	})
	if err != nil || kept < 140000 {
		t.Errorf("the store has %d bytes: %v", kept, err)
	}
}

// The snapshots of a session that an earlier version began hold what git made of the
// files. They are read the way they were written.
func TestTheStoreOfAnEarlierVersionGoesOnAsItWas(t *testing.T) {
	gitOr(t, "git is required for the shadow store")
	store, project := convertingProject(t, "always as Windows has it")
	if err := os.Remove(filepath.Join(store.dir, "shadow.git", "info", "attributes")); err != nil {
		t.Fatal(err)
	}
	write(t, project, "a.txt", "one\r\ntwo\r\n")
	write(t, project, "b.md", "with no attribute\n")
	ctx := context.Background()
	store.BeginTurn(ctx)
	write(t, project, "a.txt", "three\r\n")
	write(t, project, "b.md", "changed\n")
	store.EndTurn(ctx)
	again, err := Open(store.dir)
	if err != nil {
		t.Fatal(err)
	}
	again.UseShadow(ctx, project)
	if was, is := compare(t, again, since(t, again, project)["a.txt"]); was.Text != "one\r\ntwo\r\n" || is.Text != "three\r\n" {
		t.Errorf("before %q, after %q", was.Text, is.Text)
	}
	restored := rewind(t, again)
	if a, b := read(t, project, "a.txt"), read(t, project, "b.md"); len(restored) != 2 || a != "one\r\ntwo\r\n" || b != "with no attribute\n" {
		t.Errorf("restored %q, and the files are %q and %q", restored, a, b)
	}
}
