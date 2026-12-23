package tools

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// aCopy is a project and a copy of it for one subagent, whose work starts in sub.
type aCopy struct {
	project, tree string
	options       Options
	asked         *[]Request
}

func newCopy(t *testing.T) aCopy {
	t.Helper()
	project, tree := realPath(t.TempDir()), filepath.Join(realPath(t.TempDir()), "trees", "one")
	for _, dir := range []string{project, tree} {
		for name, body := range map[string]string{"top.txt": "top\n", "sub/a.txt": "a\n"} {
			write(t, filepath.Join(dir, name), body)
		}
	}
	var asked []Request
	return aCopy{project, tree, Options{
		Root: tree, Dir: filepath.Join(tree, "sub"), Project: project,
		Guard: func(r Request) bool { asked = append(asked, r); return !r.Outside },
	}, &asked}
}

func write(t *testing.T, path, body string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
}

func (c aCopy) run(t *testing.T, name string, args map[string]any) (string, error) {
	t.Helper()
	b, err := json.Marshal(args)
	if err != nil {
		t.Fatal(err)
	}
	return Execute(context.Background(), name, string(b), c.options)
}

func holds(t *testing.T, path, want string) {
	t.Helper()
	got, err := os.ReadFile(path)
	if want == "" && !os.IsNotExist(err) || want != "" && string(got) != want {
		t.Errorf("%s holds %q (%v), want %q", path, got, err, want)
	}
}

// A subagent with a copy of the project works in the copy, whatever it calls a file.
func TestAWriteLandsInTheCopy(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct{ says, lands string }{
		"relative":                   {"new.txt", "sub/new.txt"},
		"relative, in a folder":      {"deep/er/new.txt", "sub/deep/er/new.txt"},
		"up, and still inside":       {"../new.txt", "new.txt"},
		"by its name in the copy":    {"{tree}/other/new.txt", "other/new.txt"},
		"by its name in the project": {"{project}/other/new.txt", "other/new.txt"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			a := newCopy(t)
			says := strings.NewReplacer("{tree}", a.tree, "{project}", a.project).Replace(c.says)
			said, err := a.run(t, "write_file", map[string]any{"path": says, "content": "new\n"})
			if err != nil || !strings.HasSuffix(said, " to "+filepath.FromSlash(c.lands)) {
				t.Errorf("%q, %v", said, err)
			}
			holds(t, filepath.Join(a.tree, c.lands), "new\n")
			holds(t, filepath.Join(a.project, c.lands), "")
			// What is asked about is where the change ends up.
			r := (*a.asked)[0]
			if r.Path != filepath.Join(a.project, c.lands) || r.Display != filepath.FromSlash(c.lands) || r.Outside {
				t.Errorf("asked about %+v", r)
			}
		})
	}
}

func TestTheOtherFileToolsWorkInTheCopy(t *testing.T) {
	t.Parallel()
	a := newCopy(t)
	write(t, filepath.Join(a.project, "sub/a.txt"), "the person's\n")
	write(t, filepath.Join(a.project, "sub/theirs.txt"), "the person's\n")
	for _, name := range []string{"a.txt", filepath.Join(a.project, "sub/a.txt")} {
		if said, err := a.run(t, "read_file", map[string]any{"path": name}); err != nil || strings.Contains(said, "person") || !strings.Contains(said, "a") {
			t.Errorf("reading %s: %q, %v", name, said, err)
		}
	}
	for _, name := range []string{"", ".", filepath.Join(a.project, "sub")} {
		if said, err := a.run(t, "list_dir", map[string]any{"path": name}); err != nil || said != "file a.txt\n" {
			t.Errorf("listing %q: %q, %v", name, said, err)
		}
	}
	var hooked []string
	var reported ExecutionReport
	a.options.PostWrite = func(_, path string) { hooked = append(hooked, path) }
	a.options.Report = func(r ExecutionReport) { reported = r }
	// What is shown of a change is what it does to the copy.
	if said, err := a.run(t, "write_file", map[string]any{"path": "a.txt", "content": "a\nmore\n"}); err != nil {
		t.Errorf("writing: %q, %v", said, err)
	}
	shown := (*a.asked)[len(*a.asked)-1].Detail
	if strings.Contains(shown, "person") || !strings.Contains(shown, "more") || reported.Added != 1 || reported.Removed != 0 {
		t.Errorf("shown %q, reported %+v", shown, reported)
	}
	if len(hooked) != 1 || hooked[0] != filepath.Join(a.tree, "sub/a.txt") {
		t.Errorf("after writing, the hook was given %q", hooked)
	}
	write(t, filepath.Join(a.tree, "sub/a.txt"), "a\n")
	hooked = nil
	if said, err := a.run(t, "edit_file", map[string]any{"path": "a.txt", "old_str": "a", "new_str": "b"}); err != nil {
		t.Errorf("editing: %q, %v", said, err)
	}
	holds(t, filepath.Join(a.tree, "sub/a.txt"), "b\n")
	holds(t, filepath.Join(a.project, "sub/a.txt"), "the person's\n")
	// A hook formats the file that was written.
	if len(hooked) != 1 || hooked[0] != filepath.Join(a.tree, "sub/a.txt") {
		t.Errorf("the hook was given %q", hooked)
	}
}

func TestACopyDoesNotReachFurther(t *testing.T) {
	t.Parallel()
	a := newCopy(t)
	elsewhere := realPath(t.TempDir())
	if err := os.Symlink(elsewhere, filepath.Join(a.tree, "sub", "link")); err != nil {
		t.Skip("no symlinks here:", err)
	}
	for says, is := range map[string]string{
		filepath.Join(elsewhere, "x.txt"): filepath.Join(elsewhere, "x.txt"),
		"../../x.txt":                     filepath.Join(filepath.Dir(a.tree), "x.txt"),
		"link/x.txt":                      filepath.Join(elsewhere, "x.txt"),
		a.project + "-2/x.txt":            a.project + "-2" + string(filepath.Separator) + "x.txt",
	} {
		*a.asked = nil
		if said, err := a.run(t, "write_file", map[string]any{"path": says, "content": "x"}); err == nil {
			t.Errorf("%s: %q", says, said)
		}
		if r := (*a.asked)[0]; !r.Outside || r.Display != r.Path || r.Path != is {
			t.Errorf("%s: asked about %+v", says, r)
		}
	}
}

// A link that names the project by its full path is a link into the copy, there.
func TestALinkIntoTheProjectLeadsIntoTheCopy(t *testing.T) {
	t.Parallel()
	a := newCopy(t)
	if err := os.Symlink(filepath.Join(a.project, "sub"), filepath.Join(a.tree, "current")); err != nil {
		t.Skip("no symlinks here:", err)
	}
	if said, err := a.run(t, "write_file", map[string]any{"path": "../current/new.txt", "content": "new\n"}); err != nil {
		t.Errorf("%q, %v", said, err)
	}
	holds(t, filepath.Join(a.tree, "sub/new.txt"), "new\n")
	holds(t, filepath.Join(a.project, "sub/new.txt"), "")
}

// The two trees may be known by names that lead through a link.
func TestACopyKnownByAnotherName(t *testing.T) {
	t.Parallel()
	a := newCopy(t)
	links := realPath(t.TempDir())
	for name, to := range map[string]string{"project": a.project, "tree": a.tree} {
		if err := os.Symlink(to, filepath.Join(links, name)); err != nil {
			t.Skip("no symlinks here:", err)
		}
	}
	a.options.Root, a.options.Project = filepath.Join(links, "tree"), filepath.Join(links, "project")
	a.options.Dir = a.options.Root
	for _, says := range []string{"new.txt", filepath.Join(links, "project", "new.txt"), filepath.Join(a.project, "new.txt"), filepath.Join(links, "tree", "new.txt")} {
		*a.asked = nil
		if said, err := a.run(t, "write_file", map[string]any{"path": says, "content": "new\n"}); err != nil {
			t.Errorf("%s: %q, %v", says, said, err)
		}
		holds(t, filepath.Join(a.tree, "new.txt"), "new\n")
		holds(t, filepath.Join(a.project, "new.txt"), "")
		if r := (*a.asked)[0]; r.Path != filepath.Join(a.project, "new.txt") || r.Display != "new.txt" {
			t.Errorf("%s: asked about %+v", says, r)
		}
		_ = os.Remove(filepath.Join(a.tree, "new.txt"))
	}
}

// Somebody keeps their home folder in git, and the copies are in their home.
func TestACopyInsideTheProject(t *testing.T) {
	t.Parallel()
	project := realPath(t.TempDir())
	tree := filepath.Join(project, "data", "tree")
	write(t, filepath.Join(tree, "a.txt"), "a\n")
	var asked []Request
	a := aCopy{project, tree, Options{Root: tree, Dir: tree, Project: project, Guard: func(r Request) bool { asked = append(asked, r); return true }}, &asked}
	for _, says := range []string{"b.txt", filepath.Join(tree, "b.txt"), filepath.Join(project, "b.txt")} {
		if _, err := a.run(t, "write_file", map[string]any{"path": says, "content": "b\n"}); err != nil {
			t.Error(err)
		}
		holds(t, filepath.Join(tree, "b.txt"), "b\n")
		holds(t, filepath.Join(project, "b.txt"), "")
		_ = os.Remove(filepath.Join(tree, "b.txt"))
	}
	for _, r := range asked {
		if r.Path != filepath.Join(project, "b.txt") {
			t.Errorf("asked about %s", r.Path)
		}
	}
}

func TestACommandRunsInTheCopy(t *testing.T) {
	t.Parallel()
	a := newCopy(t)
	if said, err := a.run(t, "bash", map[string]any{"command": "echo new > made.txt"}); err != nil {
		t.Fatalf("%q, %v", said, err)
	}
	if b, err := os.ReadFile(filepath.Join(a.tree, "sub/made.txt")); err != nil || strings.TrimSpace(string(b)) != "new" {
		t.Errorf("made.txt: %q, %v", b, err)
	}
	// Git ignores the folder the person is in, so the copy does not have it.
	a.options.Dir = filepath.Join(a.tree, "build", "out")
	if said, err := a.run(t, "bash", map[string]any{"command": "echo new > made.txt"}); err != nil {
		t.Fatalf("%q, %v", said, err)
	}
	if _, err := os.Stat(filepath.Join(a.tree, "build/out/made.txt")); err != nil {
		t.Error(err)
	}
	if said, err := a.run(t, "list_dir", map[string]any{}); err != nil || said != "file made.txt\n" {
		t.Errorf("%q, %v", said, err)
	}
}

// The main session has no copy: it works where kolk was started.
func TestWithoutACopyPathsStartWhereKolkDid(t *testing.T) {
	t.Parallel()
	here, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	r, err := (Options{Root: filepath.Dir(here)}).fileRequest("read_file", "tools.go", "")
	if err != nil {
		t.Fatal(err)
	}
	if want := filepath.Join(realPath(here), "tools.go"); r.Path != want || r.file != want || r.Outside || r.Display != filepath.Join(filepath.Base(here), "tools.go") {
		t.Errorf("%+v", r)
	}
}
