package checkpoint

import (
	"context"
	"maps"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"testing"
)

// What changed while no turn ran is the person's, or another program's. A list
// of what the session changed does not have it.

// differs checks what the session is said to have changed: for each file its
// kind, what it held before, what it holds now, and who else changed it.
func differs(t *testing.T, store *Store, project string, want map[string][4]string) {
	t.Helper()
	got := map[string][4]string{}
	for name, c := range since(t, store, project) {
		before, after := compare(t, store, c)
		got[name] = [4]string{c.Kind, before.Text, after.Text, c.Also}
	}
	if !maps.Equal(got, want) {
		t.Errorf("differs %q\nwant    %q", got, want)
	}
}

func TestWhatChangedBetweenTurnsIsNotTheSessions(t *testing.T) {
	t.Parallel()
	gitOr(t, "git is required for the shadow store")
	ctx := context.Background()
	store, project := freshProject(t)
	write(t, project, "both.txt", "one\n")
	write(t, project, "later.txt", "one\n")
	write(t, project, "mine.txt", "one\n")
	write(t, project, "gone.txt", "one\n")

	store.BeginTurn(ctx)
	write(t, project, "both.txt", "two\n")
	write(t, project, "kept.txt", "two\n")
	store.EndTurn(ctx)
	write(t, project, "both.txt", "three\n")
	write(t, project, "later.txt", "by hand\n")
	write(t, project, "mine.txt", "by hand\n")
	write(t, project, "made.txt", "by hand\n")
	remove(t, project, "gone.txt")
	store.BeginTurn(ctx)
	write(t, project, "later.txt", "by the turn\n")
	write(t, project, "new.txt", "by the turn\n")
	listed(t, store, project, "1 edited both.txt", "1 edited kept.txt", "2 edited later.txt", "2 created new.txt")
	store.EndTurn(ctx)
	write(t, project, "new.txt", "by hand\n")
	write(t, project, "mine.txt", "by hand again\n")

	lists := []string{"1 edited both.txt", "1 edited kept.txt", "2 edited later.txt", "2 created new.txt"}
	want := map[string][4]string{
		"both.txt":  {Edited, "one\n", "three\n", ByAnother},
		"kept.txt":  {Edited, "one\n", "two\n", ""},
		"later.txt": {Edited, "by hand\n", "by the turn\n", ""},
		"new.txt":   {Created, "", "by hand\n", ByAnother},
	}
	listed(t, store, project, lists...)
	differs(t, store, project, want)

	// The session is opened again a week later.
	again, err := Open(store.dir)
	if err != nil {
		t.Fatal(err)
	}
	again.UseShadow(ctx, project)
	listed(t, again, project, lists...)
	differs(t, again, project, want)
	for _, c := range since(t, again, project) {
		if c.Unended != 0 {
			t.Errorf("%s: turn %d did end", c.Path, c.Unended)
		}
	}
}

// What a turn did stays in its list. What is left of it is what a diff shows.
func TestWhatIsAsItWasIsNoDifference(t *testing.T) {
	t.Parallel()
	gitOr(t, "git is required for the shadow store")
	ctx := context.Background()
	store, project := freshProject(t)
	for _, name := range []string{"by-hand.txt", "by-turn.txt", "removed.txt", "again.txt"} {
		write(t, project, name, "one\n")
	}
	store.BeginTurn(ctx)
	for _, name := range []string{"by-hand.txt", "by-turn.txt", "again.txt"} {
		write(t, project, name, "two\n")
	}
	write(t, project, "made.txt", "x\n")
	write(t, project, "short.txt", "x\n")
	remove(t, project, "removed.txt")
	store.EndTurn(ctx)
	write(t, project, "removed.txt", "one\n") // brought back by hand, and still there after another turn
	store.BeginTurn(ctx)
	write(t, project, "by-turn.txt", "one\n")
	remove(t, project, "short.txt")
	store.EndTurn(ctx)
	write(t, project, "by-hand.txt", "one\n")
	write(t, project, "again.txt", "three\n")
	remove(t, project, "made.txt")

	listed(t, store, project,
		"1 edited again.txt", "1 edited by-hand.txt", "1 edited by-turn.txt", "1 created made.txt", "1 deleted removed.txt", "1 created short.txt",
		"2 edited by-turn.txt", "2 deleted short.txt")
	differs(t, store, project, map[string][4]string{"again.txt": {Edited, "one\n", "three\n", ByAnother}})

	// Made again by a turn, it is new: it was not there when the session came to it.
	store.BeginTurn(ctx)
	write(t, project, "made.txt", "y\n")
	remove(t, project, "again.txt")
	store.EndTurn(ctx)
	differs(t, store, project, map[string][4]string{
		"again.txt": {Deleted, "one\n", "", ByAnother},
		"made.txt":  {Created, "", "y\n", ByAnother},
	})
}

func TestWhetherAFileCanBeRunIsPartOfIt(t *testing.T) {
	t.Parallel()
	if runtime.GOOS == "windows" {
		t.Skip("modes")
	}
	gitOr(t, "git is required for the shadow store")
	ctx := context.Background()
	store, project := freshProject(t)
	mode := func(name string, mode os.FileMode) {
		if err := os.Chmod(filepath.Join(project, name), mode); err != nil {
			t.Fatal(err)
		}
	}
	write(t, project, "run.sh", "true\n")
	write(t, project, "back.sh", "true\n")
	store.BeginTurn(ctx)
	mode("run.sh", 0o755)
	mode("back.sh", 0o755)
	store.EndTurn(ctx)
	store.BeginTurn(ctx)
	mode("back.sh", 0o644)
	store.EndTurn(ctx)
	listed(t, store, project, "1 edited back.sh", "1 edited run.sh", "2 edited back.sh")
	differs(t, store, project, map[string][4]string{"run.sh": {Edited, "true\n", "true\n", ""}})
}

// A turn that waited for a limit ran twice. The time between is the person's.
func TestATurnThatWaitedListsOnlyItsOwn(t *testing.T) {
	t.Parallel()
	gitOr(t, "git is required for the shadow store")
	ctx := context.Background()
	store, project := freshProject(t)
	write(t, project, "back.txt", "one\n")
	store.BeginTurn(ctx)
	write(t, project, "kept.txt", "two\n")
	write(t, project, "back.txt", "two\n")
	write(t, project, "brief.txt", "x\n")
	write(t, project, "early.txt", "x\n")
	store.EndTurn(ctx)
	write(t, project, "mine.txt", "by hand\n")
	write(t, project, "z.txt", "by hand\n")
	store.ResumeTurn(ctx)
	write(t, project, "kept.txt", "three\n")
	write(t, project, "back.txt", "one\n")
	write(t, project, "z.txt", "by the turn\n")
	remove(t, project, "brief.txt")
	write(t, project, "a.txt", "x\n")
	store.EndTurn(ctx)
	listed(t, store, project, "1 created a.txt", "1 created early.txt", "1 edited kept.txt", "1 edited z.txt")
	differs(t, store, project, map[string][4]string{
		"a.txt":     {Created, "", "x\n", ""},
		"early.txt": {Created, "", "x\n", ""},
		"kept.txt":  {Edited, "one\n", "three\n", ""},
		"z.txt":     {Edited, "by hand\n", "by the turn\n", ""},
	})
}

// Taking a subagent's work back is part of the turn, so nothing of it is left to
// list.
func TestATaskTakenBackIsNotListed(t *testing.T) {
	t.Parallel()
	gitOr(t, "git is required for the shadow store")
	ctx := context.Background()
	store, project := freshProject(t)
	store.BeginTurn(ctx)
	write(t, project, "a.txt", "x\n")
	task := store.BeginTask(ctx, "edit it")
	write(t, project, "kept.txt", "two\n")
	store.EndTask(ctx, task)
	store.EndTurn(ctx)
	if _, err := store.RewindTask(ctx, 1); err != nil {
		t.Fatal(err)
	}
	listed(t, store, project, "1 created a.txt")
	differs(t, store, project, map[string][4]string{"a.txt": {Created, "", "x\n", ""}})
}

// kolk was killed in the turn, or the session is older than the record of when
// turns end. What came after cannot be told apart, so it is listed and marked.
func TestATurnWithoutAnEndIsMarked(t *testing.T) {
	t.Parallel()
	gitOr(t, "git is required for the shadow store")
	ctx := context.Background()
	for name, forget := range map[string]func(*Store){
		"killed":          func(*Store) {},
		"an old session":  func(s *Store) { s.spans = map[int][]Span{} },
		"an unsaved end":  func(s *Store) { s.EndTurn(ctx); s.spans[1][0].To = "" },
		"an unsaved wait": func(s *Store) { s.EndTurn(ctx); s.ResumeTurn(ctx); s.EndTurn(ctx); s.spans[1][1].From = "" },
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			first, project := freshProject(t)
			first.BeginTurn(ctx)
			write(t, project, "kept.txt", "two\n")
			forget(first)
			if err := first.saveManifest(); err != nil {
				t.Fatal(err)
			}
			store, err := Open(first.dir)
			if err != nil {
				t.Fatal(err)
			}
			store.UseShadow(ctx, project)
			if name == "an unsaved wait" {
				// The turn went on at a time nobody wrote down, and ended.
				listed(t, store, project, "1 edited kept.txt")
				return
			}
			write(t, project, "mine.txt", "by hand\n")
			for range 2 { // now, and when another turn has begun
				listed(t, store, project, "1 edited kept.txt", "1 created mine.txt")
				for _, changes := range [][]Change{must(t, store.Changes), must(t, store.SessionChanges)} {
					for _, c := range changes {
						if c.Unended != 1 {
							t.Errorf("%s: unended %d, want 1", c.Path, c.Unended)
						}
					}
				}
				store.BeginTurn(ctx)
			}
			write(t, project, "new.txt", "x\n")
			if c := since(t, store, project)["new.txt"]; c.Unended != 0 {
				t.Errorf("the turn that is running now is said to have ended at an unknown time: %+v", c)
			}
		})
	}
}

// The wait of a turn is the person's time, unless nobody knows when it was over.
func TestAWaitWithoutAnEndIsMarked(t *testing.T) {
	t.Parallel()
	gitOr(t, "git is required for the shadow store")
	ctx := context.Background()
	store, project := freshProject(t)
	store.BeginTurn(ctx)
	write(t, project, "kept.txt", "two\n")
	store.EndTurn(ctx)
	write(t, project, "mine.txt", "by hand\n")
	store.ResumeTurn(ctx)
	write(t, project, "more.txt", "x\n")
	store.spans[1][1].From = ""
	for range 2 { // while it runs, and when it has ended
		marked := map[string]int{}
		for _, c := range must(t, store.Changes) {
			marked[filepath.Base(c.Path)] = c.Unended
		}
		if want := map[string]int{"kept.txt": 0, "mine.txt": 1, "more.txt": 1}; !maps.Equal(marked, want) {
			t.Errorf("marked %v, want %v", marked, want)
		}
		store.EndTurn(ctx)
	}
}

func must(t *testing.T, list func(context.Context) ([]Change, error)) []Change {
	t.Helper()
	changes, err := list(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	return changes
}

// A file the snapshots do not hold is known from its copies, and from how each
// turn left it.
func TestACopySaysThatSomethingElseChangedTheFile(t *testing.T) {
	t.Parallel()
	gitOr(t, "git is required for the shadow store")
	ctx := context.Background()
	for _, inRepository := range []bool{true, false} {
		store, project := freshProject(t)
		if !inRepository {
			store.shadow = nil
		}
		names := []string{"after.cfg", "between.cfg", "never.cfg", "waited.cfg"}
		for _, name := range names {
			write(t, project, name, "one\n")
		}
		store.BeginTurn(ctx)
		for _, name := range names {
			edit(t, store, project, name, "two\n")
		}
		store.EndTurn(ctx)
		write(t, project, "waited.cfg", "by hand\n")
		store.ResumeTurn(ctx)
		store.EndTurn(ctx)
		write(t, project, "waited.cfg", "two\n")
		write(t, project, "between.cfg", "by hand\n")
		store.BeginTurn(ctx)
		for _, name := range []string{"between.cfg", "never.cfg"} {
			edit(t, store, project, name, "three\n")
		}
		want := map[string][4]string{
			"after.cfg":   {Edited, "one\n", "two\n", ""},
			"between.cfg": {Edited, "one\n", "three\n", BySomethingElse},
			"never.cfg":   {Edited, "one\n", "three\n", ""},
			"waited.cfg":  {Edited, "one\n", "two\n", BySomethingElse},
		}
		differs(t, store, project, want)
		store.EndTurn(ctx)
		write(t, project, "after.cfg", "by hand\n")
		want["after.cfg"] = [4]string{Edited, "one\n", "by hand\n", BySomethingElse}
		differs(t, store, project, want)
	}
}

func TestACopyOfATurnWithoutAnEndIsMarked(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	store, err := Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	project := t.TempDir()
	write(t, project, "a.txt", "one\n")
	store.BeginTurn(ctx)
	edit(t, store, project, "a.txt", "two\n")
	if c := must(t, store.SessionChanges)[0]; c.Unended != 0 || c.Also != "" {
		t.Errorf("while the turn runs: %+v", c)
	}
	again, err := Open(store.dir)
	if err != nil {
		t.Fatal(err)
	}
	if c := must(t, again.SessionChanges)[0]; c.Unended != 1 || c.Also != "" {
		t.Errorf("after it was killed: %+v", c)
	}
}

// Snapshots can stop in the middle of a session. What kolk edited after that is
// known from copies, and is not called somebody else's.
func TestAnEditWithoutASnapshotIsNotSomebodyElses(t *testing.T) {
	t.Parallel()
	gitOr(t, "git is required for the shadow store")
	ctx := context.Background()
	store, project := freshProject(t)
	store.BeginTurn(ctx)
	write(t, project, "kept.txt", "two\n")
	store.EndTurn(ctx)
	shadow := store.shadow
	store.shadow = nil
	store.BeginTurn(ctx)
	edit(t, store, project, "kept.txt", "three\n")
	store.EndTurn(ctx)
	store.shadow = shadow
	listed(t, store, project, "1 edited kept.txt", "2 edited kept.txt write_file")
	differs(t, store, project, map[string][4]string{"kept.txt": {Edited, "one\n", "three\n", ""}})
}

// The ignore rules can change in a session. A file that was copied while it was
// ignored is older than what the snapshots know of it.
func TestTheCopyOfAFileThatWasIgnoredIsOlder(t *testing.T) {
	t.Parallel()
	gitOr(t, "git is required for the shadow store")
	ctx := context.Background()
	store, project := freshProject(t)
	store.BeginTurn(ctx)
	edit(t, store, project, ".env", "KEY=second\n")
	store.EndTurn(ctx)
	store.BeginTurn(ctx)
	write(t, project, ".gitignore", "out/\n")
	store.EndTurn(ctx)
	found := since(t, store, project)
	if names := slices.Sorted(maps.Keys(found)); !slices.Equal(names, []string{".env", ".gitignore"}) {
		t.Fatalf("changed %q", names)
	}
	if before, _ := compare(t, store, found[".env"]); before.Text != "KEY=original\n" {
		t.Errorf("before %+v", before)
	}
}

// A turn that takes a rule out of .gitignore lets git see files that were there
// before. They are not new, and the turn did not write them.
func TestAFileThatWasIgnoredIsNotCreated(t *testing.T) {
	t.Parallel()
	gitOr(t, "git is required for the shadow store")
	ctx := context.Background()
	store, project := freshProject(t)
	write(t, project, "mine.cfg", "by hand\n")
	store.BeginTurn(ctx)
	write(t, project, ".gitignore", ".env\nout/\n")
	write(t, project, "made.txt", "x\n")
	store.EndTurn(ctx)
	listed(t, store, project, "1 edited .gitignore", "1 created made.txt")
	store.BeginTurn(ctx)
	write(t, project, "mine.cfg", "by the turn\n")
	listed(t, store, project, "1 edited .gitignore", "1 created made.txt", "2 edited mine.cfg")
	differs(t, store, project, map[string][4]string{
		".gitignore": {Edited, ".env\n*.cfg\nout/\n", ".env\nout/\n", ""},
		"made.txt":   {Created, "", "x\n", ""},
		"mine.cfg":   {Edited, "by hand\n", "by the turn\n", ""},
	})
}

// kolk copied the file, because the snapshot does not hold what a command of the
// same turn had just made. That does not make a later change by hand kolk's.
func TestACopyDoesNotHideAnotherHand(t *testing.T) {
	t.Parallel()
	gitOr(t, "git is required for the shadow store")
	ctx := context.Background()
	store, project := freshProject(t)
	store.BeginTurn(ctx)
	write(t, project, "made.txt", "by a command\n")
	edit(t, store, project, "made.txt", "by kolk\n")
	store.EndTurn(ctx)
	write(t, project, "made.txt", "by hand\n")
	differs(t, store, project, map[string][4]string{"made.txt": {Created, "", "by hand\n", ByAnother}})
}

func TestACopiedFileThatWasRemovedInBetween(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	store, err := Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	project := t.TempDir()
	write(t, project, "a.txt", "one\n")
	store.BeginTurn(ctx)
	edit(t, store, project, "a.txt", "two\n")
	store.EndTurn(ctx)
	remove(t, project, "a.txt")
	store.BeginTurn(ctx)
	edit(t, store, project, "a.txt", "three\n")
	store.EndTurn(ctx)
	differs(t, store, project, map[string][4]string{"a.txt": {Edited, "one\n", "three\n", BySomethingElse}})
}

// kolk was killed in the turn, and the turn went on when it was started again.
// What changed in between is not known to be anybody's.
func TestACopyOfATurnThatWentOnAfterAKillIsMarked(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	first, err := Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	project := t.TempDir()
	write(t, project, "a.txt", "one\n")
	first.BeginTurn(ctx)
	edit(t, first, project, "a.txt", "two\n")
	store, err := Open(first.dir)
	if err != nil {
		t.Fatal(err)
	}
	store.ResumeTurn(ctx)
	store.EndTurn(ctx)
	if c := must(t, store.SessionChanges)[0]; c.Unended != 1 || c.Also != "" {
		t.Errorf("%+v", c)
	}
}

// The end of a turn's first part was not recorded, and the turn runs again. Only
// the part that runs now is sure to be its own.
func TestAnEarlierPartWithoutAnEndIsMarkedWhileTheTurnRuns(t *testing.T) {
	t.Parallel()
	gitOr(t, "git is required for the shadow store")
	ctx := context.Background()
	store, project := freshProject(t)
	store.BeginTurn(ctx)
	write(t, project, "kept.txt", "two\n")
	store.EndTurn(ctx)
	store.spans[1][0].To = ""
	write(t, project, "mine.txt", "by hand\n")
	store.ResumeTurn(ctx)
	write(t, project, "more.txt", "x\n")
	marked := map[string]int{}
	for _, c := range must(t, store.Changes) {
		marked[filepath.Base(c.Path)] = c.Unended
	}
	if want := map[string]int{"kept.txt": 1, "mine.txt": 1, "more.txt": 0}; !maps.Equal(marked, want) {
		t.Errorf("marked %v, want %v", marked, want)
	}
}

func TestTheIgnoreRulesOfAFolderCountToo(t *testing.T) {
	t.Parallel()
	gitOr(t, "git is required for the shadow store")
	ctx := context.Background()
	store, project := freshProject(t)
	if err := os.Mkdir(filepath.Join(project, "sub"), 0o755); err != nil {
		t.Fatal(err)
	}
	write(t, project, "sub/.gitignore", "*.log\n")
	write(t, project, "sub/mine.log", "by hand\n")
	store.BeginTurn(ctx)
	write(t, project, "sub/.gitignore", "\n")
	store.EndTurn(ctx)
	listed(t, store, project, "1 edited sub/.gitignore")
}
