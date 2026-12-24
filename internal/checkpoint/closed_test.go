package checkpoint

import (
	"context"
	"maps"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"
)

// needsClosing skips a test where a file cannot be closed to the one who runs it, and has
// the project open again at the end, so that it can be removed.
func needsClosing(t *testing.T, project string) {
	t.Helper()
	if runtime.GOOS == "windows" || os.Getuid() == 0 {
		t.Skip("files that cannot be read")
	}
	t.Cleanup(func() { does(t, project, "chmod -R u+rwX .") })
}

// closedCase is what happens to a file or folder that kolk may not read. kept.txt has
// "one" in it before.
type closedCase struct {
	before, turn, after string            // commands: the last one is the person's
	back                []string          // beside what the turn did to open files
	kept                map[string]string // why something is left by an undo
	backAll             []string
	keptAll             map[string]string
	then, thenAll       map[string]string // what is there in the end; "" when it is not
}

const oldSecret = "echo s > secret && touch -t 202001010000 secret && chmod 0 secret"

var closedCases = map[string]closedCase{
	"a file, left alone": {
		before: oldSecret,
		then:   map[string]string{"secret": "s\n"},
	},
	"a new file, left alone": {
		before: "echo s > secret && chmod 0 secret",
		then:   map[string]string{"secret": "s\n"},
	},
	"a file that the turn opens": {
		before: "echo s > secret && chmod 0 secret", turn: "chmod 600 secret",
		then: map[string]string{"secret": "s\n"},
	},
	"a file that the turn opens and changes": {
		before: oldSecret, turn: "chmod 600 secret && echo t >> secret",
		kept: map[string]string{"secret": ClosedChanged}, keptAll: map[string]string{"secret": ClosedChanged},
		then: map[string]string{"secret": "s\nt\n"},
	},
	"a file that the turn deletes": {
		before: oldSecret, turn: "rm -f secret",
		kept: map[string]string{"secret": ClosedDeleted}, keptAll: map[string]string{"secret": ClosedDeleted},
		then: map[string]string{"secret": ""},
	},
	"a file that the turn moves": {
		before: oldSecret, turn: "mv secret other",
		back: []string{"secret"}, backAll: []string{"secret"},
		then: map[string]string{"secret": "s\n", "other": ""},
	},
	"a file that the person opens": {
		before: "echo s > secret && chmod 0 secret", after: "chmod 600 secret && echo p >> secret",
		then: map[string]string{"secret": "s\np\n"},
	},
	"a file that git ignores from then on": {
		before: "echo s > secret && chmod 0 secret", turn: "echo secret >> .gitignore",
		back: []string{".gitignore"}, backAll: []string{".gitignore"},
		then: map[string]string{"secret": "s\n"},
	},
	"two that git ignores, one new": {
		before: "echo s > old.cfg && touch -t 202001010000 old.cfg && chmod 0 old.cfg", turn: "rm -f old.cfg && echo n > new.cfg && chmod 0 new.cfg",
		kept: map[string]string{"old.cfg": IgnoredDeleted}, keptAll: map[string]string{"old.cfg": IgnoredDeleted},
		then: map[string]string{"old.cfg": "", "new.cfg": "n\n"},
	},
	"a file that the turn makes": {
		turn: "echo s > secret && chmod 0 secret",
		kept: map[string]string{"secret": Closed}, backAll: []string{"secret"},
		then: map[string]string{"secret": "s\n"}, thenAll: map[string]string{"secret": ""},
	},
	"a file that the turn makes and the person deletes": {
		turn: "echo s > secret && chmod 0 secret", after: "rm -f secret",
		then: map[string]string{"secret": ""},
	},
	"a file that the turn brings in": {
		turn: "cp kept.txt ../secret && echo x >> ../secret && touch -t 202001010000 ../secret && chmod 0 ../secret && mv ../secret .",
		kept: map[string]string{"secret": Closed}, keptAll: map[string]string{"secret": Elsewhere},
		then: map[string]string{"secret": "one\nx\n"},
	},
	"a file that the turn brings in, and another": {
		before: "echo s > old.cfg && echo c > closed && chmod 0 old.cfg closed",
		turn:   "echo l > logo && echo s > secret && touch -t 202001010000 logo secret && chmod 0 secret",
		kept:   map[string]string{"secret": Closed, "logo": Elsewhere}, keptAll: map[string]string{"secret": Elsewhere, "logo": Elsewhere},
		then: map[string]string{"secret": "s\n", "logo": "l\n", "closed": "c\n"},
	},
	"a file that the turn closes": {
		turn: "echo t > kept.txt && chmod 0 kept.txt",
		kept: map[string]string{"kept.txt": Closed}, backAll: []string{"kept.txt"},
		then: map[string]string{"kept.txt": "t\n"}, thenAll: map[string]string{"kept.txt": "one\n"},
	},
	"a file that the turn closes and the person deletes": {
		turn: "echo t > kept.txt && chmod 0 kept.txt", after: "rm -f kept.txt",
		back: []string{"kept.txt"}, backAll: []string{"kept.txt"},
		then: map[string]string{"kept.txt": "one\n"},
	},
	"a file that the turn closes and the person opens": {
		turn: "echo t > kept.txt && chmod 0 kept.txt", after: "chmod 600 kept.txt && echo p >> kept.txt",
		kept: map[string]string{"kept.txt": Closed}, backAll: []string{"kept.txt"},
		then: map[string]string{"kept.txt": "t\np\n"}, thenAll: map[string]string{"kept.txt": "one\n"},
	},
	"a file that the turn only closes and the person opens": {
		turn: "chmod 0 kept.txt", after: "chmod 600 kept.txt",
		then: map[string]string{"kept.txt": "one\n"},
	},
	"a file that the person closes": {
		turn: "echo t > kept.txt", after: "chmod 0 kept.txt",
		kept: map[string]string{"kept.txt": Closed}, backAll: []string{"kept.txt"},
		then: map[string]string{"kept.txt": "t\n"}, thenAll: map[string]string{"kept.txt": "one\n"},
	},
	"a folder, left alone": {
		before: "mkdir data && echo d > data/db && chmod 0 data",
		then:   map[string]string{"data/db": "d\n"},
	},
	"a folder that the turn opens": {
		before: "mkdir data && echo d > data/db && chmod 0 data", turn: "chmod 700 data && echo t >> data/db && echo n > data/new",
		then: map[string]string{"data/db": "d\nt\n", "data/new": "n\n"},
	},
	"a folder that the turn closes": {
		before: "mkdir data && echo d > data/db", turn: "echo t > data/db && echo n > data/new && chmod 0 data",
		kept: map[string]string{"data/db": Closed}, backAll: []string{"data/db", "data/new"},
		then: map[string]string{"data/db": "t\n", "data/new": "n\n"}, thenAll: map[string]string{"data/db": "d\n", "data/new": ""},
	},
	"a folder that the turn lets nobody enter": {
		before: "mkdir data && echo d > data/db", turn: "echo t > data/db && chmod 600 data",
		kept: map[string]string{"data/db": Closed}, backAll: []string{"data/db"},
		then: map[string]string{"data/db": "t\n"}, thenAll: map[string]string{"data/db": "d\n"},
	},
	"a folder further down": {
		before: "mkdir -p a/b/data && echo d > a/b/data/db && chmod 0 a/b/data", turn: "chmod 700 a/b/data",
		then: map[string]string{"a/b/data/db": "d\n"},
	},
	"a folder with files that git has": {
		before: "mkdir data && echo d > data/db && git add data && echo e > data/new && chmod 0 data", turn: "chmod 700 data && echo t >> data/db",
		then: map[string]string{"data/db": "d\nt\n", "data/new": "e\n"},
	},
	"a folder that can be listed and not entered": {
		before: "mkdir data && echo d > data/db && git add data && echo e > data/new && chmod 600 data", turn: "chmod 700 data",
		then: map[string]string{"data/db": "d\n", "data/new": "e\n"},
	},
	"a folder that can be entered and not listed": {
		before: "mkdir data && echo d > data/db && git add data && echo e > data/new && chmod 300 data", turn: "chmod 700 data",
		then: map[string]string{"data/db": "d\n", "data/new": "e\n"},
	},
	"a folder that the turn makes": {
		turn: "mkdir data && echo d > data/db && chmod 0 data",
		kept: map[string]string{"data/": ClosedFolder}, keptAll: map[string]string{"data/": ClosedFolder},
		then: map[string]string{"data/db": "d\n"},
	},
	"names that are hard to write down": {
		before: `n=$(printf 'a "b\\\n #\303\274') && echo s > "$n" && mkdir " d " && echo d > " d /db" && chmod 0 "$n" " d "`,
		turn:   `chmod 600 a* && chmod 700 " d "`,
		then:   map[string]string{"a \"b\\\n #\u00fc": "s\n", " d /db": "d\n"},
	},
	"a file, and a repository without a commit": {
		before: "echo s > secret && chmod 0 secret && mkdir nested && git init --quiet nested", turn: "chmod 600 secret",
		then: map[string]string{"secret": "s\n"},
	},
}

// What kolk may not read is in no snapshot. That stops no snapshot of the rest, an undo
// deletes none of it, and it names what the turn did to it.
func TestWhatKolkMayNotReadIsLeftAndTheRestIsPutBack(t *testing.T) {
	t.Parallel()
	gitOr(t, "git is required for the shadow store")
	for name, c := range closedCases {
		for _, all := range []bool{false, true} {
			for _, later := range []bool{false, true} {
				way := map[bool]string{false: ", undo", true: ", undo all"}[all] + map[bool]string{false: "", true: " on another day"}[later]
				t.Run(name+way, func(t *testing.T) {
					t.Parallel()
					store, project := freshProject(t)
					needsClosing(t, project)
					ctx := context.Background()
					put(t, project, "open.txt", "one\n")
					does(t, project, c.before+"\n:")
					store.BeginTurn(ctx)
					does(t, project, "echo t > open.txt && mkdir -p made && echo m > made/made.txt")
					does(t, project, c.turn+"\n:")
					store.EndTurn(ctx)
					if store.Notice() != "" || store.Strategy() != StrategyShadow {
						t.Fatalf("the snapshots stopped: %s", store.Notice())
					}
					does(t, project, c.after+"\n:")
					if later {
						again, err := Open(store.dir)
						if err != nil {
							t.Fatal(err)
						}
						again.UseShadow(ctx, project)
						store = again
					}
					back, kept, then := c.back, c.kept, c.then
					if all {
						back, kept = c.backAll, c.keptAll
						if c.thenAll != nil {
							then = c.thenAll
						}
					}
					restored, parted, left, err := store.UndoLastTurn(ctx, all)
					if err != nil {
						t.Fatal(err)
					}
					slices.Sort(restored)
					want := append([]string{"made/made.txt", "open.txt"}, back...)
					slices.Sort(want)
					if !slices.Equal(restored, want) || len(parted) > 0 {
						t.Errorf("restored %q and in part %q, want %q", restored, parted, want)
					}
					if !maps.Equal(left, kept) {
						t.Errorf("left %q, want %q", left, kept)
					}
					more := slices.Contains(slices.Collect(maps.Values(kept)), Closed)
					if !all && store.Unfinished() != more {
						t.Errorf("an undo of all can do more: %v, want %v", !more, more)
					}
					does(t, project, "chmod -R u+rwX .")
					for name, text := range then {
						if got := read(t, project, name); got != text {
							t.Errorf("%q is %q, want %q", name, got, text)
						}
					}
					if open, made := read(t, project, "open.txt"), isThere(filepath.Join(project, "made")); open != "one\n" || made {
						t.Errorf("open.txt is %q, and made is there: %v", open, made)
					}
				})
			}
		}
	}
}

// Opening a pipe waits for who writes into it, and a link that leads nowhere is no file
// that cannot be read.
func TestAPipeIsNotClosed(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	if runtime.GOOS == "windows" {
		t.Skip("pipes")
	}
	does(t, dir, "mkfifo pipe && ln -s nowhere link && echo f > file")
	for _, name := range []string{"pipe", "link", "file", "nothing", "file/in", "."} {
		if isClosed(filepath.Join(dir, name)) {
			t.Errorf("%s is closed", name)
		}
	}
}

// A name can have any byte but the one that ends it.
func TestTheNamesOfWhatIsClosedAreReadAsWritten(t *testing.T) {
	t.Parallel()
	names := closedNames{"a": true, "b c/": true, "\"\\\n\t#": true, " \xff\u00fc ": true, "began 5": true}
	message := snapshotMessage(1, time.Unix(0, 7)) + names.inMessage()
	if got := closedInMessage(message); !maps.Equal(got, names) {
		t.Errorf("%#v, want %#v", got, names)
	}
	if got := closedNames(nil).inMessage(); got != "" {
		t.Errorf("%q for none", got)
	}
}

// An undo of all after one that left a file puts that one back too.
func TestAnUndoOfAllFinishesWhatIsClosed(t *testing.T) {
	t.Parallel()
	gitOr(t, "git is required for the shadow store")
	store, project := freshProject(t)
	needsClosing(t, project)
	ctx := context.Background()
	store.BeginTurn(ctx)
	does(t, project, "echo t > kept.txt && chmod 0 kept.txt && echo s > secret && chmod 0 secret")
	store.EndTurn(ctx)
	if _, _, kept, err := store.UndoLastTurn(ctx, false); err != nil || len(kept) != 2 {
		t.Fatalf("left %q: %v", kept, err)
	}
	restored, _, kept, err := store.UndoLastTurn(ctx, true)
	slices.Sort(restored)
	if err != nil || !slices.Equal(restored, []string{"kept.txt", "secret"}) || len(kept) > 0 {
		t.Errorf("restored %q and left %q: %v", restored, kept, err)
	}
	if got := read(t, project, "kept.txt"); got != "one\n" || isThere(filepath.Join(project, "secret")) {
		t.Errorf("kept.txt is %q", got)
	}
}

// Each snapshot has its own: a file that was closed in the first turn and not in the
// second is no new file for an undo of the first.
func TestAFileThatWasClosedTwoTurnsAgoIsNotNew(t *testing.T) {
	t.Parallel()
	gitOr(t, "git is required for the shadow store")
	store, project := freshProject(t)
	needsClosing(t, project)
	ctx := context.Background()
	does(t, project, "echo s > secret && mkdir data && echo d > data/db && chmod 0 secret data")
	session{t, store, project}.turn("kept.txt")
	does(t, project, "chmod 700 data && chmod 600 secret")
	session{t, store, project}.turn("kept.txt", "secret")
	for range 2 {
		if _, _, kept, err := store.UndoLastTurn(ctx, true); err != nil || len(kept) > 0 {
			t.Fatalf("left %q: %v", kept, err)
		}
	}
	if a, b, c := read(t, project, "kept.txt"), read(t, project, "secret"), read(t, project, "data/db"); a != "one\n" || b != "s\n" || c != "d\n" {
		t.Errorf("kept.txt is %q, secret %q and data/db %q", a, b, c)
	}
}

// An earlier snapshot has files of a folder that was closed since. What the later one has
// of it is nothing, whichever way it was closed.
func TestAFolderThatWasClosedBetweenTwoTurns(t *testing.T) {
	t.Parallel()
	gitOr(t, "git is required for the shadow store")
	for _, mode := range []string{"0", "600", "300"} {
		t.Run(mode, func(t *testing.T) {
			t.Parallel()
			store, project := freshProject(t)
			needsClosing(t, project)
			ctx := context.Background()
			does(t, project, "mkdir -p data/sub && echo d > data/db && echo d > data/sub/db")
			session{t, store, project}.turn("kept.txt")
			does(t, project, "echo p > data/db && echo n > data/sub/new && chmod "+mode+" data")
			store.BeginTurn(ctx)
			does(t, project, "chmod 700 data && echo t > kept.txt")
			store.EndTurn(ctx)
			restored, _, kept, err := store.UndoLastTurn(ctx, true)
			if err != nil || !slices.Equal(restored, []string{"kept.txt"}) || len(kept) > 0 {
				t.Errorf("restored %q and left %q: %v", restored, kept, err)
			}
			if a, b, c := read(t, project, "data/db"), read(t, project, "data/sub/db"), read(t, project, "data/sub/new"); a != "p\n" || b != "d\n" || c != "n\n" {
				t.Errorf("data/db is %q, data/sub/db %q and data/sub/new %q", a, b, c)
			}
		})
	}
}

// Taking one subagent back is as careful.
func TestASubagentAndWhatIsClosed(t *testing.T) {
	t.Parallel()
	gitOr(t, "git is required for the shadow store")
	for _, ended := range []bool{false, true} {
		t.Run(map[bool]string{false: "in the turn", true: "after it"}[ended], func(t *testing.T) {
			t.Parallel()
			store, project := freshProject(t)
			needsClosing(t, project)
			ctx := context.Background()
			does(t, project, "echo s > secret && mkdir data && echo d > data/db && chmod 0 secret data && echo o > open.txt && echo b > both.txt")
			store.BeginTurn(ctx)
			task := store.BeginTask(ctx, "one")
			does(t, project, "chmod 700 data && chmod 600 secret && echo t > open.txt && echo t > both.txt && chmod 0 both.txt && echo n > new && chmod 0 new")
			store.EndTask(ctx, task)
			if ended {
				store.EndTurn(ctx)
				does(t, project, "chmod 600 both.txt && echo p >> both.txt")
			}
			result, err := store.RewindTask(ctx, 1)
			if err != nil || !slices.Equal(result.Restored, []string{"open.txt"}) || !maps.Equal(result.Kept, map[string]string{"both.txt": Closed, "new": Closed}) {
				t.Errorf("restored %q and left %q: %v", result.Restored, result.Kept, err)
			}
			if a, b := read(t, project, "secret"), read(t, project, "data/db"); a != "s\n" || b != "d\n" {
				t.Errorf("secret is %q and data/db %q", a, b)
			}
		})
	}
}

// What was closed when a turn began is not said to be made by it. What it closed is
// listed, and shown as what it is.
func TestTheChangesOfWhatIsClosed(t *testing.T) {
	t.Parallel()
	gitOr(t, "git is required for the shadow store")
	for _, ended := range []bool{false, true} {
		t.Run(map[bool]string{false: "in the turn", true: "after it"}[ended], func(t *testing.T) {
			t.Parallel()
			store, project := freshProject(t)
			needsClosing(t, project)
			ctx := context.Background()
			does(t, project, "echo s > secret && mkdir data d && echo d > data/db && echo i > d/in && chmod 0 secret data")
			store.BeginTurn(ctx)
			does(t, project, "chmod 700 data && chmod 600 secret && echo t > kept.txt && chmod 0 kept.txt d && echo n > new && chmod 0 new")
			if ended {
				store.EndTurn(ctx)
			}
			listed(t, store, project, "1 edited d/in", "1 edited kept.txt", "1 created new")
			before, after := compare(t, store, since(t, store, project)["kept.txt"])
			if before.Text != "one\n" || !after.There || after.Not != closedFile {
				t.Errorf("before %+v, after %+v", before, after)
			}
		})
	}
}

// What git does not add for another reason is missing in a snapshot, and an undo would
// delete it. That still stops the snapshots, also when something is closed as well. A name
// that is a pattern stands for no other file.
func TestASnapshotThatMissesMoreIsNone(t *testing.T) {
	t.Parallel()
	gitOr(t, "git is required for the shadow store")
	for name, before := range map[string]string{
		"nothing closed": ":",
		"a file closed":  "echo s > secret && chmod 0 secret",
		"a pattern":      "echo s > '*' && chmod 0 '*'",
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			store, project := freshProject(t)
			needsClosing(t, project)
			does(t, project, before)
			write(t, project, "git~1", "git takes this for its own folder\n")
			store.BeginTurn(context.Background())
			if store.Strategy() != StrategyCopy || !strings.Contains(store.Notice(), "git~1") {
				t.Errorf("%s: %q", store.Strategy(), store.Notice())
			}
		})
	}
}
