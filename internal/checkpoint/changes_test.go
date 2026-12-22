package checkpoint

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
)

// freshProject is a repository that ignores some files, and a session in it that
// has not had a turn yet.
func freshProject(t *testing.T) (*Store, string) {
	t.Helper()
	project := newProject(t)
	write(t, project, ".gitignore", ".env\n*.cfg\nout/\n")
	write(t, project, ".env", "KEY=original\n")
	store, err := Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	store.UseShadow(context.Background(), project)
	if store.Strategy() != StrategyShadow {
		t.Fatalf("no snapshots here: %s", store.Notice())
	}
	return store, project
}

// told is a list of changes the way /changes tells them, named from project.
func told(changes []Change, project string) []string {
	var lines []string
	for _, c := range changes {
		name, err := filepath.Rel(project, c.Path)
		if err != nil {
			name = c.Path
		}
		line := fmt.Sprintf("%d %s %s", c.Turn, c.Kind, filepath.ToSlash(name))
		if c.Tool != "" {
			line += " " + c.Tool
		}
		lines = append(lines, line)
	}
	return lines
}

func listed(t *testing.T, store *Store, project string, want ...string) {
	t.Helper()
	changes, err := store.Changes(context.Background())
	if err != nil {
		t.Fatalf("Changes: %v", err)
	}
	if got := told(changes, project); !slices.Equal(got, want) {
		t.Errorf("changes %q\nwant    %q", got, want)
	}
}

// since is what differs from the start of the session, by name.
func since(t *testing.T, store *Store, project string) map[string]Change {
	t.Helper()
	changes, err := store.SessionChanges(context.Background())
	if err != nil {
		t.Fatalf("SessionChanges: %v", err)
	}
	found := map[string]Change{}
	for _, c := range changes {
		name, _ := filepath.Rel(project, c.Path)
		if _, twice := found[filepath.ToSlash(name)]; twice {
			t.Errorf("%s is listed twice", name)
		}
		found[filepath.ToSlash(name)] = c
	}
	return found
}

func compare(t *testing.T, store *Store, c Change) (before, after Version) {
	t.Helper()
	before, after, err := store.Compare(context.Background(), c)
	if err != nil {
		t.Fatalf("Compare %s: %v", c.Path, err)
	}
	return before, after
}

func remove(t *testing.T, dir, name string) {
	t.Helper()
	if err := os.Remove(filepath.Join(dir, name)); err != nil {
		t.Fatal(err)
	}
}

func TestEachTurnListsWhatChangedInIt(t *testing.T) {
	t.Parallel()
	gitOr(t, "git is required for the shadow store")
	store, project := freshProject(t)

	store.BeginTurn(context.Background())
	edit(t, store, project, "kept.txt", "by kolk\n")
	write(t, project, "made.txt", "by a command\n")
	edit(t, store, project, ".env", "KEY=first\n")
	store.BeginTurn(context.Background()) // a question and an answer
	store.BeginTurn(context.Background())
	write(t, project, "made.txt", "again\n")
	remove(t, project, "kept.txt")
	edit(t, store, project, "made.cfg", "new\n")

	want := []string{
		"1 edited kept.txt", "1 created made.txt", "1 edited .env write_file",
		"3 deleted kept.txt", "3 edited made.txt", "3 created made.cfg write_file",
	}
	listed(t, store, project, want...)

	// The list belongs to the session, not to the process that made it.
	again, err := Open(store.dir)
	if err != nil {
		t.Fatal(err)
	}
	again.UseShadow(context.Background(), project)
	listed(t, again, project, want...)

	rewind(t, store)
	listed(t, store, project, want[:3]...)
	rewind(t, store)
	rewind(t, store)
	listed(t, store, project)
}

func TestTheSessionIsComparedWithHowItBegan(t *testing.T) {
	t.Parallel()
	gitOr(t, "git is required for the shadow store")
	store, project := freshProject(t)
	write(t, project, "back.txt", "as it was\n")
	write(t, project, "gone.txt", "last words\n")

	store.BeginTurn(context.Background())
	edit(t, store, project, "kept.txt", "two\n")
	edit(t, store, project, ".env", "KEY=second\n")
	write(t, project, "back.txt", "changed\n")
	store.BeginTurn(context.Background())
	edit(t, store, project, "kept.txt", "three\n")
	edit(t, store, project, ".env", "KEY=third\n")
	write(t, project, "back.txt", "as it was\n")
	write(t, project, "made.txt", "by a command\n")
	remove(t, project, "gone.txt")

	found := since(t, store, project)
	if len(found) != 4 {
		t.Errorf("found %d changes: %+v", len(found), found)
	}
	for name, want := range map[string][3]string{
		"kept.txt": {Edited, "one\n", "three\n"},
		".env":     {Edited, "KEY=original\n", "KEY=third\n"},
		"made.txt": {Created, "", "by a command\n"},
		"gone.txt": {Deleted, "last words\n", ""},
	} {
		c := found[name]
		before, after := compare(t, store, c)
		if got := [3]string{c.Kind, before.Text, after.Text}; got != want {
			t.Errorf("%s: %q, want %q", name, got, want)
		}
		if before.There != (c.Kind != Created) || after.There != (c.Kind != Deleted) || before.Not+after.Not != "" {
			t.Errorf("%s: before %+v, after %+v", name, before, after)
		}
	}
}

// A file a command made and kolk then edited was copied as the command left it.
// It is new all the same: it was not there when the turn began.
func TestAFileMadeByACommandAndEditedIsNew(t *testing.T) {
	t.Parallel()
	gitOr(t, "git is required for the shadow store")
	store, project := freshProject(t)
	store.BeginTurn(context.Background())
	write(t, project, "package.json", "{}\n")
	edit(t, store, project, "package.json", "{\"private\": true}\n")
	listed(t, store, project, "1 created package.json")
	before, after := compare(t, store, since(t, store, project)["package.json"])
	if before.There || after.Text != "{\"private\": true}\n" {
		t.Errorf("before %+v, after %+v", before, after)
	}
}

// A subagent's own snapshot stands between the start of a turn and now. A file
// that was gone in it and is there again has not been deleted.
func TestAFileThatCameBackIsNotDeleted(t *testing.T) {
	t.Parallel()
	gitOr(t, "git is required for the shadow store")
	store, project := freshProject(t)
	store.BeginTurn(context.Background())
	remove(t, project, "kept.txt")
	store.BeginTask(context.Background(), "write it again")
	write(t, project, "kept.txt", "two\n")
	listed(t, store, project, "1 edited kept.txt")
	before, after := compare(t, store, since(t, store, project)["kept.txt"])
	if before.Text != "one\n" || after.Text != "two\n" {
		t.Errorf("before %+v, after %+v", before, after)
	}
}

func TestChangesNameEveryFileAsItIsCalled(t *testing.T) {
	t.Parallel()
	gitOr(t, "git is required for the shadow store")
	store, project := awkwardProject(t)
	store.BeginTurn(context.Background())
	for _, name := range awkwardNames {
		write(t, project, name, "changed\n")
	}
	store.BeginTurn(context.Background()) // between two snapshots, not only against the tree
	found := since(t, store, project)
	changes, err := store.Changes(context.Background())
	if err != nil || len(changes) != len(awkwardNames) {
		t.Errorf("%d changes, %v: %q", len(changes), err, told(changes, project))
	}
	for _, name := range awkwardNames {
		if !slices.ContainsFunc(changes, func(c Change) bool { return c.Path == filepath.Join(project, name) }) {
			t.Errorf("%q is not listed", name)
		}
		if before, after := compare(t, store, found[name]); before.Text != "original\n" || after.Text != "changed\n" {
			t.Errorf("%q: before %+v, after %+v", name, before, after)
		}
	}
}

// What a file holds is not always lines a person can read, and a link is never
// followed: it may lead out of the project, or to something without an end.
func TestAVersionSaysWhyItIsNotShown(t *testing.T) {
	t.Parallel()
	if runtime.GOOS == "windows" {
		t.Skip("links and modes")
	}
	gitOr(t, "git is required for the shadow store")
	store, project := freshProject(t)
	write(t, project, "logo.png", "\x89PNG\x00one")
	write(t, project, "big.txt", strings.Repeat("a", maxVersion+1))
	write(t, project, "full.txt", strings.Repeat("a", maxVersion))
	write(t, project, "run.sh", "true\n")
	if err := os.Symlink("kept.txt", filepath.Join(project, "link")); err != nil {
		t.Fatal(err)
	}
	store.BeginTurn(context.Background())
	write(t, project, "logo.png", "\x89PNG\x00two")
	write(t, project, "big.txt", "small now\n")
	write(t, project, "full.txt", strings.Repeat("b", maxVersion+1))
	if err := os.Chmod(filepath.Join(project, "run.sh"), 0o755); err != nil {
		t.Fatal(err)
	}
	remove(t, project, "link")
	if err := os.Symlink("/dev/zero", filepath.Join(project, "link")); err != nil {
		t.Fatal(err)
	}
	remove(t, project, "kept.txt")
	if err := os.Symlink("/etc/hosts", filepath.Join(project, "kept.txt")); err != nil {
		t.Fatal(err)
	}
	nested := filepath.Join(project, "nested")
	if err := os.MkdirAll(nested, 0o755); err != nil {
		t.Fatal(err)
	}
	if out, err := exec.Command("git", "init", "--quiet", nested).CombinedOutput(); err != nil {
		t.Fatalf("%v: %s", err, out)
	}
	write(t, nested, "inside.txt", "x\n")

	found := since(t, store, project)
	for name, want := range map[string][2]string{
		"logo.png": {"a binary file", "a binary file"},
		"big.txt":  {"larger than 2 MB", ""},
		"full.txt": {"", "larger than 2 MB"},
		"link":     {"a link", "a link"},
		"kept.txt": {"", "a link"},
		"nested":   {"", "a folder with a repository of its own"},
		"run.sh":   {"", ""},
	} {
		c, there := found[name]
		if !there {
			t.Errorf("%s is not listed: %+v", name, found)
			continue
		}
		before, after := compare(t, store, c)
		if got := [2]string{before.Not, after.Not}; got != want {
			t.Errorf("%s: %q, want %q", name, got, want)
		}
	}
	if before, after := compare(t, store, found["link"]); before.Text != "kept.txt" || after.Text != "/dev/zero" {
		t.Errorf("the link: before %+v, after %+v", before, after)
	}
	if before, after := compare(t, store, found["run.sh"]); before.Executable || !after.Executable || before.Text != after.Text {
		t.Errorf("run.sh: before %+v, after %+v", before, after)
	}
	if before, _ := compare(t, store, found["full.txt"]); len(before.Text) != maxVersion {
		t.Errorf("a file at the limit is cut to %d bytes", len(before.Text))
	}
}

// The same answers without a repository, from the copies.
func TestWithoutARepositoryTheCopiesAnswer(t *testing.T) {
	t.Parallel()
	store, work := storeWith(t)
	write(t, work, "a.txt", "one\n")
	write(t, work, "logo.png", "\x89PNG\x00one")
	write(t, work, "gone.txt", "last words\n")
	if err := os.Chmod(filepath.Join(work, "logo.png"), 0o700); err != nil {
		t.Fatal(err)
	}
	store.BeginTurn(context.Background())
	edit(t, store, work, "a.txt", "two\n")
	edit(t, store, work, "logo.png", "\x89PNG\x00two")
	edit(t, store, work, "made.txt", "new\n")
	store.BeginTurn(context.Background())
	edit(t, store, work, "a.txt", "three\n")
	edit(t, store, work, "gone.txt", "x\n")
	remove(t, work, "gone.txt")

	listed(t, store, work, "1 edited a.txt write_file", "1 edited logo.png write_file", "1 created made.txt write_file",
		"2 edited a.txt write_file", "2 edited gone.txt write_file")
	found := since(t, store, work)
	if before, after := compare(t, store, found["a.txt"]); before.Text != "one\n" || after.Text != "three\n" {
		t.Errorf("a.txt: before %+v, after %+v", before, after)
	}
	if before, after := compare(t, store, found["gone.txt"]); before.Text != "last words\n" || after.There {
		t.Errorf("gone.txt: before %+v, after %+v", before, after)
	}
	if before, after := compare(t, store, found["made.txt"]); before.There || after.Text != "new\n" {
		t.Errorf("made.txt: before %+v, after %+v", before, after)
	}
	if before, _ := compare(t, store, found["logo.png"]); before.Not != "a binary file" || !before.Executable && runtime.GOOS != "windows" {
		t.Errorf("logo.png: before %+v", before)
	}
	remove(t, store.dir, "000001.bak")
	if _, _, err := store.Compare(context.Background(), found["a.txt"]); err == nil || !strings.Contains(err.Error(), "a.txt") {
		t.Errorf("err = %v, want one that names the file whose copy is missing", err)
	}
}

// A session can gain a repository half-way. What a turn before that changed is
// known from its copies, and that is the older state.
func TestTheOldestStateWins(t *testing.T) {
	t.Parallel()
	gitOr(t, "git is required for the shadow store")
	store, err := Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	project := newProject(t)
	store.BeginTurn(context.Background())
	edit(t, store, project, "kept.txt", "two\n")
	edit(t, store, project, "made.txt", "new\n")
	edit(t, store, project, "still.txt", "new\n")
	store.UseShadow(context.Background(), project)
	store.BeginTurn(context.Background())
	write(t, project, "kept.txt", "three\n")
	write(t, project, "made.txt", "newer\n")

	listed(t, store, project, "1 edited kept.txt write_file", "1 created made.txt write_file", "1 created still.txt write_file",
		"2 edited kept.txt", "2 edited made.txt")
	found := since(t, store, project)
	if before, after := compare(t, store, found["kept.txt"]); before.Text != "one\n" || after.Text != "three\n" {
		t.Errorf("kept.txt: before %+v, after %+v", before, after)
	}
	for name, now := range map[string]string{"made.txt": "newer\n", "still.txt": "new\n"} {
		if before, after := compare(t, store, found[name]); found[name].Kind != Created || before.There || after.Text != now {
			t.Errorf("%s: %+v, before %+v, after %+v", name, found[name], before, after)
		}
	}
}

// A list that cannot be read is not an empty list.
func TestSnapshotsThatCannotBeReadAreNotSilence(t *testing.T) {
	t.Parallel()
	gitOr(t, "git is required for the shadow store")
	store, project := freshProject(t)
	store.BeginTurn(context.Background())
	write(t, project, "kept.txt", "two\n")
	edit(t, store, project, ".env", "KEY=second\n")

	again, err := Open(store.dir)
	if err != nil {
		t.Fatal(err)
	}
	for name, list := range map[string]func(context.Context) ([]Change, error){"Changes": again.Changes, "SessionChanges": again.SessionChanges} {
		changes, err := list(context.Background())
		if err == nil || !strings.Contains(err.Error(), "snapshot") {
			t.Errorf("%s: err = %v, want one about the snapshots", name, err)
		}
		if got := told(changes, project); !slices.Equal(got, []string{"1 edited .env write_file"}) {
			t.Errorf("%s: %q, want what the copies know", name, got)
		}
	}

	if err := os.RemoveAll(filepath.Join(store.dir, "shadow.git", "objects")); err != nil {
		t.Fatal(err)
	}
	if changes, err := store.Changes(context.Background()); err == nil || len(changes) != 1 {
		t.Errorf("with the objects gone: %q, %v", told(changes, project), err)
	}
}

// Nor is a file whose old contents cannot be read a new one.
func TestAnOldVersionThatIsLostIsAnError(t *testing.T) {
	t.Parallel()
	gitOr(t, "git is required for the shadow store")
	store, project := freshProject(t)
	write(t, project, "mine.txt", "never committed\n")
	store.BeginTurn(context.Background())
	write(t, project, "mine.txt", "two\n")
	c := since(t, store, project)["mine.txt"]
	if err := os.RemoveAll(filepath.Join(store.dir, "shadow.git", "objects")); err != nil {
		t.Fatal(err)
	}
	if before, _, err := store.Compare(context.Background(), c); err == nil || !strings.Contains(err.Error(), "mine.txt") {
		t.Errorf("before %+v, err %v; want an error that names the file", before, err)
	}
}

// A repository inside the project is one entry, and moving it on is a change.
func TestARepositoryInsideTheProjectIsOneEntry(t *testing.T) {
	t.Parallel()
	gitOr(t, "git is required for the shadow store")
	store, project := freshProject(t)
	nested := filepath.Join(project, "nested")
	commit := func(text string) {
		write(t, nested, "inside.txt", text)
		gitOut(t, nested, "add", "-A")
		gitOut(t, nested, "-c", "user.name=t", "-c", "user.email=t@example.invalid", "commit", "--quiet", "-m", text)
	}
	if err := os.Mkdir(nested, 0o755); err != nil {
		t.Fatal(err)
	}
	gitOut(t, nested, "init", "--quiet")
	commit("one")
	gitOut(t, project, "--git-dir", filepath.Join(store.dir, "shadow.git"), "config", "diff.ignoreSubmodules", "all")
	store.BeginTurn(context.Background())
	commit("two")
	listed(t, store, project, "1 edited nested")
	if before, after := compare(t, store, since(t, store, project)["nested"]); before.Not != repository || after.Not != repository {
		t.Errorf("before %+v, after %+v", before, after)
	}
}

// What git says about a folder it may not read is not the name of a file.
func TestAWarningIsNotAFile(t *testing.T) {
	t.Parallel()
	if runtime.GOOS == "windows" || os.Geteuid() == 0 {
		t.Skip("permissions")
	}
	gitOr(t, "git is required for the shadow store")
	store, project := freshProject(t)
	store.BeginTurn(context.Background())
	write(t, project, "kept.txt", "two\n")
	closed := filepath.Join(project, "closed")
	if err := os.Mkdir(closed, 0o000); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(closed, 0o755) })
	listed(t, store, project, "1 edited kept.txt")
}

// Looking is not a change: the project's own git state, the snapshots and what
// /undo takes back are the same afterwards.
func TestLookingChangesNothing(t *testing.T) {
	t.Parallel()
	gitOr(t, "git is required for the shadow store")
	store, project := freshProject(t)
	store.BeginTurn(context.Background())
	write(t, project, "kept.txt", "two\n")
	write(t, project, "made.txt", "new\n")
	before := gitOut(t, project, "status", "--porcelain")
	for range 2 {
		for _, c := range since(t, store, project) {
			compare(t, store, c)
		}
		listed(t, store, project, "1 edited kept.txt", "1 created made.txt")
	}
	if after := gitOut(t, project, "status", "--porcelain"); after != before {
		t.Errorf("git status was %q and is %q", before, after)
	}
	if restored := rewind(t, store); !slices.Equal(restored, []string{"kept.txt", "made.txt"}) {
		t.Errorf("restored %q", restored)
	}
}

// Git keeps some files in another form than the one they have in the tree. A
// comparison is with the file as it was, not with what git keeps of it.
func TestTheOldVersionIsAsItWasInTheTree(t *testing.T) {
	t.Parallel()
	gitOr(t, "git is required for the shadow store")
	store, project := freshProject(t)
	write(t, project, ".gitattributes", "*.bat text eol=crlf\n")
	write(t, project, "it's a run.bat", "one\r\ntwo\r\n")
	store.BeginTurn(context.Background())
	write(t, project, "it's a run.bat", "one\r\nthree\r\n")
	before, after := compare(t, store, since(t, store, project)["it's a run.bat"])
	if before.Text != "one\r\ntwo\r\n" || after.Text != "one\r\nthree\r\n" {
		t.Errorf("before %q, after %q", before.Text, after.Text)
	}
}

// The person's own git settings can fold a move into one line, and leave out a
// repository inside the project. Neither is for kolk to repeat.
func TestTheListDoesNotDependOnGitSettings(t *testing.T) {
	t.Parallel()
	gitOr(t, "git is required for the shadow store")
	store, project := freshProject(t)
	gitOut(t, project, "--git-dir", filepath.Join(store.dir, "shadow.git"), "config", "diff.renames", "copies")
	gitOut(t, project, "--git-dir", filepath.Join(store.dir, "shadow.git"), "config", "diff.noprefix", "true")
	store.BeginTurn(context.Background())
	if err := os.Rename(filepath.Join(project, "kept.txt"), filepath.Join(project, "moved.txt")); err != nil {
		t.Fatal(err)
	}
	store.BeginTask(context.Background(), "git has seen both names")
	listed(t, store, project, "1 deleted kept.txt", "1 created moved.txt")
	store.BeginTurn(context.Background())
	listed(t, store, project, "1 deleted kept.txt", "1 created moved.txt")
}

// An edit through a link in the project is an edit of the file behind it, as
// long as the link still leads there.
func TestAnEditThroughALinkIsCompared(t *testing.T) {
	t.Parallel()
	if runtime.GOOS == "windows" {
		t.Skip("links")
	}
	store, work := storeWith(t)
	write(t, work, "real.txt", "one\n")
	link := filepath.Join(work, "link.txt")
	if err := os.Symlink("real.txt", link); err != nil {
		t.Fatal(err)
	}
	store.BeginTurn(context.Background())
	edit(t, store, work, "link.txt", "two\n")
	if before, after := compare(t, store, since(t, store, work)["link.txt"]); before.Text != "one\n" || after.Text != "two\n" {
		t.Errorf("before %+v, after %+v", before, after)
	}
	remove(t, work, "link.txt")
	if err := os.Symlink("/etc/hosts", link); err != nil {
		t.Fatal(err)
	}
	if _, after := compare(t, store, since(t, store, work)["link.txt"]); after.Not != "a link" || after.Text != "/etc/hosts" {
		t.Errorf("after %+v, want the link and not what it leads to", after)
	}
}
