package checkpoint

import (
	"context"
	"errors"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
)

// A file that the turn changed and somebody changed again holds two people's
// work. The turn's is taken out where the two do not touch.

const nine = "1\n2\n3\n4\n5\n6\n7\n8\n9\n"

func with(text string, changes ...string) string {
	return strings.NewReplacer(changes...).Replace(text)
}

func TestOnlyTheTurnsPartOfAFileIsTakenBack(t *testing.T) {
	t.Parallel()
	gitOr(t, "git is required for the shadow store")
	crlf := with(nine, "\n", "\r\n")
	for name, c := range map[string]struct {
		start, end, now, want string
		kept                  string
	}{
		"apart":                      {nine, with(nine, "2", "kolk"), with(nine, "2", "kolk", "8", "MINE"), with(nine, "8", "MINE"), ""},
		"lines added at both ends":   {nine, nine + "kolk\n", "MINE\n" + nine + "kolk\n", "MINE\n" + nine, ""},
		"lines the turn removed":     {nine, with(nine, "2\n3\n", ""), with(nine, "2\n3\n", "", "8", "MINE"), with(nine, "8", "MINE"), ""},
		"a part put back by hand":    {nine, with(nine, "2", "kolk", "8", "kolk"), with(nine, "8", "kolk", "5", "MINE"), with(nine, "5", "MINE"), ""},
		"all of it put back by hand": {nine, with(nine, "2", "kolk"), with(nine, "8", "MINE"), with(nine, "8", "MINE"), ""},
		"line ends of Windows":       {crlf, with(crlf, "2", "kolk"), with(crlf, "2", "kolk", "8", "MINE"), with(crlf, "8", "MINE"), ""},
		"no line end at the end":     {nine + "10", with(nine, "2", "kolk") + "10", with(nine, "2", "kolk") + "10 MINE", nine + "10 MINE", ""},
		"the same line":              {nine, with(nine, "2", "kolk"), with(nine, "2", "MINE"), with(nine, "2", "MINE"), samePlace},
		"the line after":             {nine, with(nine, "2", "kolk"), with(nine, "2", "kolk", "3", "MINE"), with(nine, "2", "kolk", "3", "MINE"), samePlace},
		"one place of two": {nine, with(nine, "2", "kolk", "8", "kolk"), with(nine, "2", "MINE", "8", "kolk"),
			with(nine, "2", "MINE", "8", "kolk"), samePlace},
		"not text":           {"\x00" + nine, "\x00" + with(nine, "2", "kolk"), "\x00" + with(nine, "2", "kolk", "8", "MINE"), "\x00" + with(nine, "2", "kolk", "8", "MINE"), changedLater},
		"text no more":       {nine, with(nine, "2", "kolk"), "\x00" + with(nine, "2", "kolk"), "\x00" + with(nine, "2", "kolk"), changedLater},
		"text again by hand": {nine, "\x00" + nine, with(nine, "8", "MINE"), with(nine, "8", "MINE"), changedLater},
		"text by hand":       {"\x00" + nine, "\x00" + with(nine, "2", "kolk"), with(nine, "8", "MINE"), with(nine, "8", "MINE"), changedLater},
		"text by the turn":   {"\x00" + nine, with(nine, "2", "kolk"), with(nine, "2", "kolk", "8", "MINE"), with(nine, "2", "kolk", "8", "MINE"), changedLater},
		"new":                {"", with(nine, "2", "kolk"), with(nine, "2", "kolk", "8", "MINE"), with(nine, "2", "kolk", "8", "MINE"), changedLater},
		"brought back":       {nine, "", with(nine, "8", "MINE"), with(nine, "8", "MINE"), changedLater},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			store, project := freshProject(t)
			state := func(text string) {
				if text == "" {
					_ = os.Remove(filepath.Join(project, "both.txt"))
				} else {
					put(t, project, "both.txt", text)
				}
			}
			state(c.start)
			store.BeginTurn(context.Background())
			state(c.end)
			put(t, project, "kept.txt", "by kolk\n")
			store.EndTurn(context.Background())
			state(c.now)
			if c.kept == "" {
				takesPart(t, store, []string{"kept.txt"}, []string{"both.txt"}, nil)
			} else {
				takesPart(t, store, []string{"kept.txt"}, nil, map[string]string{"both.txt": c.kept})
			}
			holds(t, project, map[string]string{"both.txt": c.want, "kept.txt": "one\n"})
			takesPart(t, store, nil, nil, nil)
			if left, _ := filepath.Glob(filepath.Join(store.shadow.dir, "merge-*")); len(left) != 0 {
				t.Errorf("left behind: %q", left)
			}
		})
	}
}

// takesPart rewinds the last turn and checks all that is said about it.
func takesPart(t *testing.T, store *Store, restored, parted []string, kept map[string]string) {
	t.Helper()
	gotRestored, gotParted, gotKept, err := store.RewindLastTurn(context.Background(), false)
	if err != nil {
		t.Fatalf("rewind: %v", err)
	}
	slices.Sort(gotRestored)
	if !slices.Equal(gotRestored, restored) || !slices.Equal(gotParted, parted) || !maps.Equal(gotKept, kept) {
		t.Errorf("restored %q, parted %q, kept %q\nwant     %q, %q, %q", gotRestored, gotParted, gotKept, restored, parted, kept)
	}
}

// Whether a file can be run is one more thing that either of them can have
// changed. Who may read it is not in a snapshot, and stays.
func TestTheTurnsPartOfAModeIsTakenBack(t *testing.T) {
	t.Parallel()
	if runtime.GOOS == "windows" {
		t.Skip("modes")
	}
	gitOr(t, "git is required for the shadow store")
	kolk, both := with(nine, "2", "kolk"), with(nine, "2", "kolk", "8", "MINE")
	for name, c := range map[string]struct {
		start, end, now, want os.FileMode
		text, back            string
	}{
		"by the turn":              {0o600, 0o700, 0o700, 0o600, both, with(nine, "8", "MINE")},
		"by hand":                  {0o644, 0o644, 0o755, 0o755, both, with(nine, "8", "MINE")},
		"by hand and nothing else": {0o600, 0o600, 0o700, 0o700, kolk, nine},
		"back by hand":             {0o644, 0o755, 0o644, 0o644, both, with(nine, "8", "MINE")},
		"taken away by the turn":   {0o750, 0o640, 0o640, 0o750, both, with(nine, "8", "MINE")},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			store, project := freshProject(t)
			state := func(text string, mode os.FileMode) {
				put(t, project, "run.sh", text)
				if err := os.Chmod(filepath.Join(project, "run.sh"), mode); err != nil {
					t.Fatal(err)
				}
			}
			state(nine, c.start)
			store.BeginTurn(context.Background())
			state(kolk, c.end)
			store.EndTurn(context.Background())
			state(c.text, c.now)
			takesPart(t, store, nil, []string{"run.sh"}, nil)
			holds(t, project, map[string]string{"run.sh": c.back})
			if info, err := os.Stat(filepath.Join(project, "run.sh")); err != nil || info.Mode().Perm() != c.want {
				t.Errorf("mode %v, %v, want %v", info.Mode().Perm(), err, c.want)
			}
		})
	}
}

// The turn only made the file one that can be run, and the text is by hand.
func TestAModeIsTakenBackFromUnderATextOfAnother(t *testing.T) {
	t.Parallel()
	if runtime.GOOS == "windows" {
		t.Skip("modes")
	}
	gitOr(t, "git is required for the shadow store")
	store, project := freshProject(t)
	store.BeginTurn(context.Background())
	if err := os.Chmod(filepath.Join(project, "kept.txt"), 0o755); err != nil {
		t.Fatal(err)
	}
	store.EndTurn(context.Background())
	put(t, project, "kept.txt", "MINE\n")
	takesPart(t, store, nil, []string{"kept.txt"}, nil)
	holds(t, project, map[string]string{"kept.txt": "MINE\n"})
	if info, err := os.Stat(filepath.Join(project, "kept.txt")); err != nil || info.Mode().Perm() != 0o644 {
		t.Errorf("mode %v, %v", info.Mode().Perm(), err)
	}
}

// A turn that waited did two things to the file, with work by hand in between.
func TestEveryPartOfATurnThatWaitedIsTakenOut(t *testing.T) {
	t.Parallel()
	gitOr(t, "git is required for the shadow store")
	for name, c := range map[string]struct {
		second     []string // what the turn changed after the wait
		want, kept string
	}{
		"apart":                    {[]string{"7", "kolk"}, with(nine, "4", "MINE", "9", "MINE"), ""},
		"the same place twice":     {[]string{"first", "second"}, with(nine, "4", "MINE", "9", "MINE"), ""},
		"over the work of another": {[]string{"MINE", "kolk"}, with(nine, "4", "MINE", "9", "MINE"), ""},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			ctx := context.Background()
			store, project := freshProject(t)
			put(t, project, "both.txt", nine)
			store.BeginTurn(ctx)
			text := with(nine, "1", "first")
			put(t, project, "both.txt", text)
			store.EndTurn(ctx)
			text = with(text, "4", "MINE")
			put(t, project, "both.txt", text)
			store.ResumeTurn(ctx)
			text = with(text, c.second...)
			put(t, project, "both.txt", text)
			store.EndTurn(ctx)
			put(t, project, "both.txt", with(text, "9", "MINE"))
			takesPart(t, store, nil, []string{"both.txt"}, nil)
			holds(t, project, map[string]string{"both.txt": c.want})
		})
	}
}

// Work by hand after each of two turns is still there when both are taken back.
func TestTurnAfterTurnIsTakenOutOfAFile(t *testing.T) {
	t.Parallel()
	gitOr(t, "git is required for the shadow store")
	ctx := context.Background()
	store, project := freshProject(t)
	text := nine
	for _, change := range []struct{ turn, hand string }{{"1", "3"}, {"5", "7"}} {
		put(t, project, "both.txt", text)
		store.BeginTurn(ctx)
		text = with(text, change.turn, "kolk")
		put(t, project, "both.txt", text)
		store.EndTurn(ctx)
		text = with(text, change.hand, "MINE")
		put(t, project, "both.txt", text)
	}
	takesPart(t, store, nil, []string{"both.txt"}, nil)
	holds(t, project, map[string]string{"both.txt": with(nine, "1", "kolk", "3", "MINE", "7", "MINE")})
	takesPart(t, store, nil, []string{"both.txt"}, nil)
	holds(t, project, map[string]string{"both.txt": with(nine, "3", "MINE", "7", "MINE")})
}

// A file that already is as it would be made is not written.
func TestAFileWithoutTheTurnsPartIsNotWritten(t *testing.T) {
	t.Parallel()
	gitOr(t, "git is required for the shadow store")
	store, project := freshProject(t)
	put(t, project, "both.txt", nine)
	store.BeginTurn(context.Background())
	put(t, project, "both.txt", with(nine, "2", "kolk"))
	store.EndTurn(context.Background())
	put(t, project, "both.txt", with(nine, "8", "MINE"))
	before, err := os.Stat(filepath.Join(project, "both.txt"))
	if err != nil {
		t.Fatal(err)
	}
	takesPart(t, store, nil, []string{"both.txt"}, nil)
	if after, err := os.Stat(filepath.Join(project, "both.txt")); err != nil || !os.SameFile(before, after) {
		t.Errorf("the file was written again: %v", err)
	}
}

// stopsAt has git fail when it is to give back one file, and returns what ends that.
func stopsAt(t *testing.T, store, name string) (again func()) {
	t.Helper()
	at := filepath.Join(store, "info", "attributes")
	had, err := os.ReadFile(at)
	if err != nil {
		t.Fatal(err)
	}
	for key, value := range map[string]string{"smudge": "false", "clean": "cat", "required": "true"} {
		if out, err := exec.Command("git", "--git-dir="+store, "config", "filter.broken."+key, value).CombinedOutput(); err != nil {
			t.Fatalf("%v: %s", err, out)
		}
	}
	write := func(text string) {
		if err := os.WriteFile(at, []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	write(string(had) + "\n" + name + " filter=broken\n")
	return func() { write(string(had)) }
}

// cutsOff cuts off an object, as a damaged disk does.
func cutsOff(t *testing.T, at string) {
	t.Helper()
	whole, err := os.ReadFile(at)
	if err == nil {
		err = errors.Join(os.Chmod(at, 0o600), os.WriteFile(at, whole[:len(whole)-6], 0o600))
	}
	if err != nil {
		t.Fatal(err)
	}
}

// An undo that stops half-way says so and can be run again: nothing is forgotten.
func TestAnUndoThatStoppedCanBeRunAgain(t *testing.T) {
	t.Parallel()
	gitOr(t, "git is required for the shadow store")
	store, project := freshProject(t)
	put(t, project, "a/both.txt", nine)
	other := with(nine, "5", "five")
	put(t, project, "b/both.txt", other)
	store.BeginTurn(context.Background())
	put(t, project, "a/both.txt", with(nine, "2", "kolk"))
	put(t, project, "b/both.txt", with(other, "2", "kolk"))
	store.EndTurn(context.Background())
	store.ResumeTurn(context.Background())
	put(t, project, "b/both.txt", with(other, "2", "kolk", "3", "again"))
	store.EndTurn(context.Background())
	put(t, project, "a/both.txt", with(nine, "2", "kolk", "8", "MINE"))
	put(t, project, "b/both.txt", with(other, "2", "kolk", "3", "again", "8", "MINE"))
	again := stopsAt(t, store.shadow.dir, "b/both.txt")
	_, parted, _, err := store.RewindLastTurn(context.Background(), false)
	if err == nil || !strings.Contains(err.Error(), "b/both.txt") || !slices.Equal(parted, []string{"a/both.txt"}) {
		t.Fatalf("parted %q, %v", parted, err)
	}
	again()
	takesPart(t, store, nil, []string{"a/both.txt", "b/both.txt"}, nil)
	holds(t, project, map[string]string{"a/both.txt": with(nine, "8", "MINE"), "b/both.txt": with(other, "8", "MINE")})
}
