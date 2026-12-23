package checkpoint

import (
	"context"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// saysOfIgnored takes the last turn back and checks what is said of the files that
// were not put back. The turn has changed kept.txt as well.
func (s session) saysOfIgnored(command string, want map[string]string) {
	s.t.Helper()
	take := s.store.UndoLastTurn
	if strings.HasPrefix(command, "rewind") {
		take = s.store.RewindLastTurn
	}
	_, _, kept, err := take(context.Background(), strings.HasSuffix(command, " all"))
	if err != nil {
		s.t.Fatalf("%s: %v", command, err)
	}
	if !maps.Equal(kept, want) {
		s.t.Errorf("%s says %q, want %q", command, kept, want)
	}
	holds(s.t, s.project, map[string]string{"kept.txt": "one\n"})
	if s.store.left != nil {
		s.t.Errorf("%s left something to finish", command)
	}
}

func TestAnUndoNamesTheIgnoredFilesItCannotPutBack(t *testing.T) {
	t.Parallel()
	const big = "head -c 100000 /dev/zero > big.cfg"
	for name, c := range map[string]struct {
		before, during, after string
		want                  map[string]string
	}{
		"deleted":                {during: "rm .env", want: map[string]string{".env": IgnoredDeleted}},
		"changed":                {during: "echo KEY=other > .env", want: map[string]string{".env": IgnoredChanged}},
		"written the same":       {during: "echo KEY=original > .env"},
		"made":                   {during: "echo x > made.cfg"},
		"nothing":                {during: "true"},
		"a name with a newline":  {before: "echo x > 'a\nb.cfg'", during: "rm 'a\nb.cfg'", want: map[string]string{"a\nb.cfg": IgnoredDeleted}},
		"further down":           {before: "mkdir -p in/side && echo x > in/side/a.cfg && echo x > in/side/b.txt", during: "rm in/side/a.cfg", want: map[string]string{"in/side/a.cfg": IgnoredDeleted}},
		"a large one":            {before: big, during: "echo x >> big.cfg", want: map[string]string{"big.cfg": IgnoredChanged}},
		"a large one, left":      {before: big, during: "cat big.cfg"},
		"a folder":               {before: "mkdir out && echo x > out/a", during: "rm -r out", want: map[string]string{"out/": IgnoredDeleted}},
		"a folder, emptied":      {before: "mkdir out && echo x > out/a", during: "rm out/a", want: map[string]string{"out/": IgnoredDeleted}},
		"a folder, made again":   {before: "mkdir out && echo x > out/a", during: "rm -r out && mkdir out && echo x > out/b"},
		"an empty folder":        {before: "mkdir out", during: "rmdir out"},
		"a folder of them":       {before: "mkdir only && echo x > only/a.cfg && echo x > only/b.cfg", during: "rm -r only", want: map[string]string{"only/": IgnoredDeleted}},
		"one in a folder":        {before: "mkdir only && echo x > only/a.cfg && echo x > only/b.cfg", during: "echo y > only/a.cfg", want: map[string]string{"only/a.cfg": IgnoredChanged}},
		"not ignored any more":   {during: "rm .env && echo '*.cfg' > .gitignore", want: map[string]string{".env": IgnoredDeleted}},
		"put back by hand":       {during: "rm .env", after: "echo KEY=mine > .env"},
		"changed after the turn": {during: "true", after: "echo KEY=mine > .env"},
	} {
		for _, command := range everyRewind {
			t.Run(name+", "+command, func(t *testing.T) {
				t.Parallel()
				if runtime.GOOS == "windows" && strings.Contains(c.before, "\n") {
					t.Skip("names")
				}
				gitOr(t, "git is required for the shadow store")
				store, project := freshProject(t)
				s := session{t, store, project}
				does(t, project, c.before)
				store.BeginTurn(context.Background())
				put(t, project, "kept.txt", "by a command\n")
				does(t, project, c.during)
				store.EndTurn(context.Background())
				does(t, project, c.after)
				s.again().saysOfIgnored(command, c.want)
			})
		}
	}
}

// Of its own edit kolk has a copy, so that is put back and not named, whatever a
// command did to the file after it. What a command did before it is in the copy.
func TestAnUndoNamesNoIgnoredFileThatKolkEdited(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct {
		before, after string
		want          map[string]string
		text          string
	}{
		"alone":            {text: "KEY=original\n"},
		"deleted after it": {after: "rm .env", text: "KEY=original\n"},
		"changed after it": {after: "echo KEY=other > .env", text: "KEY=original\n"},
		"changed first":    {before: "echo KEY=other > .env", want: map[string]string{".env": IgnoredEarlier}, text: "KEY=other\n"},
		"deleted first":    {before: "rm .env", want: map[string]string{".env": IgnoredDeleted}, text: ""},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			gitOr(t, "git is required for the shadow store")
			store, project := freshProject(t)
			store.BeginTurn(context.Background())
			put(t, project, "kept.txt", "by a command\n")
			does(t, project, c.before)
			for range 2 {
				edit(t, store, project, ".env", "KEY=kolk\n")
			}
			does(t, project, c.after)
			store.EndTurn(context.Background())
			session{t, store, project}.saysOfIgnored("undo", c.want)
			if got, _ := os.ReadFile(filepath.Join(project, ".env")); string(got) != c.text {
				t.Errorf(".env is %q, want %q", got, c.text)
			}
		})
	}
}

// While a turn waits it is not the turn that changes files.
func TestAnUndoNamesNoIgnoredFileThatChangedWhileTheTurnWaited(t *testing.T) {
	t.Parallel()
	gitOr(t, "git is required for the shadow store")
	store, project := freshProject(t)
	does(t, project, "echo a > first.cfg; echo a > waiting.cfg; echo a > second.cfg")
	store.BeginTurn(context.Background())
	put(t, project, "kept.txt", "by a command\n")
	does(t, project, "rm first.cfg")
	store.EndTurn(context.Background())
	does(t, project, "rm waiting.cfg")
	store.ResumeTurn(context.Background())
	does(t, project, "echo b > second.cfg")
	store.EndTurn(context.Background())
	session{t, store, project}.again().saysOfIgnored("undo", map[string]string{"first.cfg": IgnoredDeleted, "second.cfg": IgnoredChanged})
}

// The oldest copy of a turn is the one that is put back, so what happens between two
// edits of kolk's is not lost.
func TestAnUndoNamesNoIgnoredFileThatChangedBetweenTwoEdits(t *testing.T) {
	t.Parallel()
	gitOr(t, "git is required for the shadow store")
	store, project := freshProject(t)
	store.BeginTurn(context.Background())
	put(t, project, "kept.txt", "by a command\n")
	edit(t, store, project, ".env", "KEY=kolk\n")
	store.EndTurn(context.Background())
	store.ResumeTurn(context.Background())
	does(t, project, "echo KEY=other > .env")
	edit(t, store, project, ".env", "KEY=kolk again\n")
	store.EndTurn(context.Background())
	session{t, store, project}.saysOfIgnored("undo", nil)
	holds(t, project, map[string]string{".env": "KEY=original\n"})
}

// kolk's copy is of one turn. In another one there is none.
func TestAnUndoNamesAnIgnoredFileThatKolkEditedInAnEarlierTurn(t *testing.T) {
	t.Parallel()
	gitOr(t, "git is required for the shadow store")
	store, project := freshProject(t)
	s := session{t, store, project}
	s.turn(".env")
	store.BeginTurn(context.Background())
	put(t, project, "kept.txt", "by a command\n")
	does(t, project, "rm .env")
	store.EndTurn(context.Background())
	s.saysOfIgnored("undo", map[string]string{".env": IgnoredDeleted})
}

// A file that was left as it is has kolk's edit in it still, so it is not said that the
// edit is out.
func TestAnIgnoredFileThatIsLeftIsNotSaidToBeRidOfKolksEdit(t *testing.T) {
	t.Parallel()
	gitOr(t, "git is required for the shadow store")
	store, project := freshProject(t)
	store.BeginTurn(context.Background())
	does(t, project, "echo KEY=other > .env")
	edit(t, store, project, ".env", "KEY=kolk\n")
	store.EndTurn(context.Background())
	does(t, project, "echo MINE=1 >> .env")
	takesBack(t, store, nil, map[string]string{".env": changedLater})
	holds(t, project, map[string]string{".env": "KEY=kolk\nMINE=1\n"})
}

// A build can change thousands of them, and what is noted is written with every turn.
// Those that are gone matter most.
func TestOnlySoManyIgnoredFilesAreNoted(t *testing.T) {
	t.Parallel()
	gitOr(t, "git is required for the shadow store")
	store, project := freshProject(t)
	for i := range 3 * MaxIgnored {
		put(t, project, fmt.Sprintf("%04d.cfg", i), "x\n")
	}
	put(t, project, "z.cfg", "x\n")
	store.BeginTurn(context.Background())
	for i := range 3 * MaxIgnored {
		put(t, project, fmt.Sprintf("%04d.cfg", i), "y\n")
	}
	does(t, project, "rm z.cfg .env")
	store.EndTurn(context.Background())
	_, _, kept, err := store.UndoLastTurn(context.Background(), false)
	if err != nil || len(kept) != MaxIgnored || kept["z.cfg"] != IgnoredDeleted || kept[".env"] != IgnoredDeleted || kept["0000.cfg"] != IgnoredChanged {
		t.Errorf("%d named, err %v; z.cfg %q, .env %q, 0000.cfg %q", len(kept), err, kept["z.cfg"], kept[".env"], kept["0000.cfg"])
	}
}

// A turn that changed only such files has nothing for /rewind, which passes it over
// and drops its record: so what it says is about that turn too.
func TestARewindNamesTheIgnoredFilesOfTheTurnsItPassesOver(t *testing.T) {
	t.Parallel()
	gitOr(t, "git is required for the shadow store")
	store, project := freshProject(t)
	s := session{t, store, project}
	s.turn("kept.txt")
	store.BeginTurn(context.Background())
	does(t, project, "rm .env")
	store.EndTurn(context.Background())
	s.saysOfIgnored("rewind", map[string]string{".env": IgnoredDeleted})
}
