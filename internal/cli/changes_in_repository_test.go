package cli

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/onembyte/kolkrabbi/internal/checkpoint"
	"github.com/onembyte/kolkrabbi/internal/engine"
)

// repositorySession is a session in a git repository, where a turn is known from
// a snapshot of the whole tree. In a folder that is none the copies answer, and a
// test there says nothing about this.
func repositorySession(t *testing.T) (run func(string) (string, string, bool), store *checkpoint.Store, project string) {
	t.Helper()
	run, store, project, _ = repositoryAgent(t)
	return run, store, project
}

// repositoryAgent is that session with the agent that runs it.
func repositoryAgent(t *testing.T) (run func(string) (string, string, bool), store *checkpoint.Store, project string, ag *engine.Agent) {
	t.Helper()
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git is required for the snapshots")
	}
	project = t.TempDir()
	if out, err := exec.Command("git", "init", "--quiet", project).CombinedOutput(); err != nil {
		t.Fatalf("%v: %s", err, out)
	}
	for name, text := range map[string]string{
		".gitignore": ".env\n", ".env": "DATABASE_PASSWORD=hunter2correcthorsebattery\n",
		"kept.txt": "one\n", "gone.txt": "last words\n", "logo.png": "\x89PNG\x00one", "run.sh": "true\n",
	} {
		put(t, project, name, text)
	}
	a, ag, _ := replFixture(t, "")
	store, err := checkpoint.Open(storeBeside(project))
	if err != nil {
		t.Fatal(err)
	}
	store.UseShadow(context.Background(), project)
	if store.Strategy() != checkpoint.StrategyShadow {
		t.Fatalf("no snapshots here: %s", store.Notice())
	}
	ag.Ckpt = store
	return answersOf(t, a, ag), store, project, ag
}

// storeBeside is where that session keeps its snapshots.
func storeBeside(project string) string { return project + "-ckpt" }

func put(t *testing.T, project, name, text string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(project, name), []byte(text), 0o600); err != nil {
		t.Fatal(err)
	}
}

// kolkEdits is an edit by one of kolk's own file tools.
func kolkEdits(t *testing.T, store *checkpoint.Store, project, name, text string) {
	t.Helper()
	if err := store.Record(context.Background(), "write_file", filepath.Join(project, name)); err != nil {
		t.Fatal(err)
	}
	put(t, project, name, text)
}

func TestChangesInARepository(t *testing.T) {
	t.Parallel()
	run, store, project := repositorySession(t)
	at := func(name string) string { return filepath.Join(project, name) }
	if stdout, stderr, _ := run("/changes"); stdout != "no file changes recorded this session.\n" || stderr != "" {
		t.Errorf("before the first turn: %q, stderr %q", stdout, stderr)
	}
	store.BeginTurn(context.Background())
	if stdout, _, _ := run("/changes"); stdout != "no file changes recorded this session.\n" {
		t.Errorf("in a turn that changed nothing: %q", stdout)
	}
	kolkEdits(t, store, project, "kept.txt", "two\n")
	kolkEdits(t, store, project, ".env", "DATABASE_PASSWORD=other\n")
	store.BeginTurn(context.Background())
	put(t, project, "made.txt", "by a command\n")
	if err := os.Remove(at("gone.txt")); err != nil {
		t.Fatal(err)
	}

	stdout, stderr, _ := run("/changes")
	want := "turn 1   edited   " + at("kept.txt") + "\n" +
		"turn 1   edited   " + at(".env") + " (write_file)\n" +
		"turn 2   deleted  " + at("gone.txt") + "\n" +
		"turn 2   created  " + at("made.txt") + "\n"
	if stdout != want || stderr != "" {
		t.Errorf("/changes = %q\nwant       %q\nstderr %q", stdout, want, stderr)
	}
	store.EndTurn(context.Background())
	run("/rewind")
	if stdout, _, _ := run("/changes"); strings.Contains(stdout, "turn 2") || !strings.Contains(stdout, "turn 1") {
		t.Errorf("after a rewind: %q", stdout)
	}
}

func TestDiffInARepository(t *testing.T) {
	t.Parallel()
	run, store, project := repositorySession(t)
	at := func(name string) string { return filepath.Join(project, name) }
	if stdout, stderr, _ := run("/diff"); stdout != "no file changes recorded this session.\n" || stderr != "" {
		t.Errorf("before the first turn: %q, stderr %q", stdout, stderr)
	}
	store.BeginTurn(context.Background())
	kolkEdits(t, store, project, "kept.txt", "two\n")
	kolkEdits(t, store, project, ".env", "DATABASE_PASSWORD=newpasswordalsolongenough99\n")
	put(t, project, "made.txt", "by a command\n")
	put(t, project, "logo.png", "\x89PNG\x00two")
	put(t, project, "new.png", "\x89PNG\x00new")
	if err := os.Chmod(at("run.sh"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(at("gone.txt")); err != nil {
		t.Fatal(err)
	}
	store.BeginTurn(context.Background())
	put(t, project, "kept.txt", "three\n")

	stdout, stderr, _ := run("/diff")
	for _, want := range []string{
		"\n" + at("kept.txt") + "\n@@ -1,1 +1,1 @@\n-one\n+three\n",
		"\n" + at("made.txt") + " — new file\n+by a command\n",
		"\n" + at("gone.txt") + " — deleted\n-last words\n",
		"\n" + at("logo.png") + " — changed, not shown: a binary file\n",
		"\n" + at("new.png") + " — new file, not shown: a binary file\n",
		"\n" + at("run.sh") + " — executable now\n",
		"\n" + at(".env") + "\n@@ -1,1 +1,1 @@\n-DATABASE_PASSWORD=",
	} {
		if !strings.Contains(stdout, want) {
			t.Errorf("/diff is without %q:\n%s", want, stdout)
		}
	}
	if strings.Contains(stdout, "hunter2") || strings.Contains(stdout, "newpassword") || strings.Contains(stdout, "PNG\x00") || stderr != "" {
		t.Errorf("/diff = %q, stderr %q", stdout, stderr)
	}

	if stdout, _, _ := run("/diff gone.txt"); !strings.Contains(stdout, "-last words\n") || strings.Contains(stdout, "kept.txt") {
		t.Errorf("/diff gone.txt = %q", stdout)
	}
	if stdout, _, _ := run("/diff .gitignore"); stdout != ".gitignore was not changed by this session.\n" {
		t.Errorf("/diff .gitignore = %q", stdout)
	}
	if err := os.Chmod(at("run.sh"), 0o644); err != nil {
		t.Fatal(err)
	}
	if stdout, _, _ := run("/diff run.sh"); stdout != "run.sh was not changed by this session.\n" {
		t.Errorf("/diff run.sh, put back = %q", stdout)
	}
}

// What the person changed when no turn ran is not listed. In a file that kolk
// changed as well it cannot be left out of the diff, so the diff says so.
func TestOwnChangesAreNotCalledTheSessions(t *testing.T) {
	t.Parallel()
	run, store, project := repositorySession(t)
	at := func(name string) string { return filepath.Join(project, name) }
	ctx := context.Background()
	store.BeginTurn(ctx)
	kolkEdits(t, store, project, "kept.txt", "two\n")
	kolkEdits(t, store, project, ".env", "NAME=two\n")
	put(t, project, "made.txt", "by a command\n")
	put(t, project, "logo.png", "\x89PNG\x00two")
	store.EndTurn(ctx)
	put(t, project, "mine.txt", "by hand\n")

	list := "turn 1   edited   " + at("kept.txt") + "\n" +
		"turn 1   edited   " + at("logo.png") + "\n" +
		"turn 1   created  " + at("made.txt") + "\n" +
		"turn 1   edited   " + at(".env") + " (write_file)\n"
	if stdout, _, _ := run("/changes"); stdout != list {
		t.Errorf("/changes = %q\nwant       %q", stdout, list)
	}
	stdout, _, _ := run("/diff")
	if strings.Contains(stdout, "mine.txt") || strings.Contains(stdout, "changed by") || strings.Contains(stdout, "not known") {
		t.Errorf("/diff = %s", stdout)
	}
	if stdout, _, _ := run("/diff mine.txt"); stdout != "mine.txt was not changed by this session.\n" {
		t.Errorf("/diff mine.txt = %q", stdout)
	}

	put(t, project, "kept.txt", "three\n")
	put(t, project, ".env", "NAME=three\n")
	put(t, project, "made.txt", "by hand\n")
	put(t, project, "logo.png", "\x89PNG\x00three")
	if stdout, _, _ := run("/changes"); stdout != list {
		t.Errorf("/changes, after more of them = %q\nwant %q", stdout, list)
	}
	stdout, _, _ = run("/diff")
	for _, want := range []string{
		"\n" + at("kept.txt") + " — also changed by you or another program\n@@ -1,1 +1,1 @@\n-one\n+three\n",
		"\n" + at("made.txt") + " — new file; also changed by you or another program\n+by hand\n",
		"\n" + at("logo.png") + " — changed, not shown: a binary file; also changed by you or another program\n",
		"\n" + at(".env") + " — also changed by something other than kolk's own edits\n@@ -1,1 +1,1 @@\n",
	} {
		if !strings.Contains(stdout, want) {
			t.Errorf("/diff is without %q:\n%s", want, stdout)
		}
	}
}

// Of a turn that kolk did not see the end of, the lists have more than it did.
func TestATurnWithoutAnEndIsSaid(t *testing.T) {
	t.Parallel()
	run, store, project := repositorySession(t)
	ctx := context.Background()
	stopped := func(turns string) {
		t.Helper()
		want := "It is not known when " + turns + " is included.\n"
		if stdout, _, _ := run("/changes"); !strings.HasSuffix(stdout, "\n"+want) {
			t.Errorf("/changes = %q\nwithout %q", stdout, want)
		}
		if stdout, _, _ := run("/diff"); !strings.HasSuffix(stdout, "\n\n"+want) {
			t.Errorf("/diff = %q\nwithout %q", stdout, want)
		}
	}
	reopened := func() {
		t.Helper()
		again, err := checkpoint.Open(storeBeside(project))
		if err != nil {
			t.Fatal(err)
		}
		again.UseShadow(ctx, project)
		*store = *again
	}
	store.BeginTurn(ctx)
	put(t, project, "made.txt", "x\n")
	put(t, project, "more.txt", "x\n")
	reopened()
	stopped("turn 1 ended, so what you or another program changed after it")
	store.BeginTurn(ctx)
	put(t, project, "kept.txt", "two\n")
	stopped("turn 1 ended, so what you or another program changed after it")
	reopened()
	stopped("some of the turns ended, so what you or another program changed after them")
	if stdout, _, _ := run("/diff kept.txt"); !strings.HasSuffix(stdout, "\nIt is not known when turn 2 ended, so what you or another program changed after it is included.\n") {
		t.Errorf("/diff kept.txt = %q", stdout)
	}
}

// A command can make thousands of files. The answer is still one a person reads,
// and it says what it left out.
func TestALongListIsCutAndSaysSo(t *testing.T) {
	t.Parallel()
	run, store, project := repositorySession(t)
	store.BeginTurn(context.Background())
	for i := range changesPerTurn + 7 {
		put(t, project, fmt.Sprintf("made-%03d.txt", i), "x\n")
	}
	stdout, _, _ := run("/changes")
	if got := strings.Count(stdout, "created"); got != changesPerTurn || !strings.Contains(stdout, "turn 1   and 7 more files\n") {
		t.Errorf("%d files are listed:\n%s", got, stdout)
	}
	stdout, _, _ = run("/diff")
	left := changesPerTurn + 7 - diffFiles
	if got := strings.Count(stdout, " — new file\n"); got != diffFiles || !strings.Contains(stdout, fmt.Sprintf("\n%d more files changed. /diff <file> shows one of them.\n", left)) {
		t.Errorf("%d files are shown:\n%s", got, stdout)
	}
	if stdout, _, _ := run(fmt.Sprintf("/diff made-%03d.txt", changesPerTurn+6)); !strings.Contains(stdout, " — new file\n+x\n") {
		t.Errorf("one that was left out: %q", stdout)
	}
}

// "No file changes" is only said when that is known.
func TestSnapshotsThatCannotBeReadAreSaid(t *testing.T) {
	t.Parallel()
	run, store, project := repositorySession(t)
	store.BeginTurn(context.Background())
	put(t, project, "kept.txt", "two\n")
	if err := os.RemoveAll(filepath.Join(storeBeside(project), "shadow.git", "objects")); err != nil {
		t.Fatal(err)
	}
	for _, line := range []string{"/changes", "/diff"} {
		stdout, stderr, _ := run(line)
		if strings.Contains(stdout, "no file changes") || !strings.Contains(stderr, "snapshot") {
			t.Errorf("%s = %q, stderr %q", line, stdout, stderr)
		}
	}
	kolkEdits(t, store, project, ".env", "DATABASE_PASSWORD=other\n")
	for _, line := range []string{"/changes", "/diff"} {
		stdout, stderr, _ := run(line)
		if !strings.Contains(stdout, ".env") || !strings.Contains(stderr, "snapshot") {
			t.Errorf("%s with one copy = %q, stderr %q", line, stdout, stderr)
		}
	}
	if stdout, stderr, _ := run("/diff kept.txt"); strings.Contains(stdout, "not changed") || !strings.Contains(stderr, "snapshot") {
		t.Errorf("/diff kept.txt = %q, stderr %q; whether it changed is not known", stdout, stderr)
	}
}

// A name can hold anything but a slash and a zero. What would move the cursor or
// start a new line is written out instead.
func TestANameCannotDrawOnTheTerminal(t *testing.T) {
	t.Parallel()
	run, store, project := repositorySession(t)
	store.BeginTurn(context.Background())
	put(t, project, "a\x1b[2Jb\nc.txt", "x\n")
	put(t, project, "clé.txt", "x\n")
	store.EndTurn(context.Background())
	for _, line := range []string{"/changes", "/diff", "/undo"} {
		stdout, _, _ := run(line)
		if strings.Contains(stdout, "\x1b") || strings.Contains(stdout, "b\nc.txt") || !strings.Contains(stdout, `a\x1b[2Jb\nc.txt`) || !strings.Contains(stdout, "clé.txt") {
			t.Errorf("%s = %q", line, stdout)
		}
	}
}

// What changed is at the end of each line, where nobody sees it: the lines would be shown
// twice, and read the same.
func TestADiffSaysThatOnlyTheLineEndingsChanged(t *testing.T) {
	t.Parallel()
	for what, c := range map[string][2]string{
		"CRLF before, LF now":        {"one\r\ntwo\r\n", "one\ntwo\n"},
		"LF before, CRLF now":        {"one\ntwo\n", "one\r\ntwo\r\n"},
		"mixed before, LF now":       {"one\r\ntwo\n", "one\ntwo\n"},
		"mixed before, mixed now":    {"one\r\ntwo\n", "one\ntwo\r\n"},
		"CRLF before, mixed now":     {"one\r\ntwo\r\n", "one\r\ntwo\n"},
		"":                           {"one\r\ntwo\r\n", "one\nthree\n"},
		"CRLF before, no ending now": {"one\r\n", "one"},
	} {
		run, store, project := repositorySession(t)
		put(t, project, ".gitattributes", "* text=auto\n")
		put(t, project, "ends.txt", c[0])
		store.BeginTurn(context.Background())
		put(t, project, "ends.txt", c[1])
		store.EndTurn(context.Background())
		if out, _, _ := run("/changes"); !strings.Contains(out, "ends.txt") {
			t.Errorf("%s: /changes says %q", what, out)
		}
		out, _, _ := run("/diff")
		said, lines := strings.Contains(out, "only the line endings changed: "+what+"\n"), strings.Contains(out, "-one")
		if want := what != "" && what != "CRLF before, no ending now"; said != want || lines == want {
			t.Errorf("%s: /diff says %q", what, out)
		}
	}
}
