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

// texts is every file of a project with what is in it, its permissions and, for a
// link, where it leads.
func texts(t *testing.T, project string) map[string]string {
	t.Helper()
	all := map[string]string{}
	for _, path := range everything(t, project) {
		info, err := os.Lstat(path)
		if err != nil {
			t.Fatal(err)
		}
		name, _ := filepath.Rel(project, path)
		switch {
		case info.IsDir():
			all[name+"/"] = ""
		case info.Mode().IsRegular():
			text, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			all[name] = info.Mode().Perm().String() + " " + string(text)
		default:
			all[name], _ = os.Readlink(path)
		}
	}
	return all
}

func sameTexts(t *testing.T, got, want map[string]string) {
	t.Helper()
	for _, name := range slices.Sorted(maps.Keys(want)) {
		if text, there := got[name]; !there {
			t.Errorf("%s is gone", name)
		} else if text != want[name] {
			t.Errorf("%s is %.60q, want %.60q", name, text, want[name])
		}
	}
	for _, name := range slices.Sorted(maps.Keys(got)) {
		if _, wanted := want[name]; !wanted {
			t.Errorf("%s is there", name)
		}
	}
}

func (s session) takesAny(command string) (restored []string, kept map[string]string) {
	s.t.Helper()
	take := s.store.UndoLastTurn
	if strings.HasPrefix(command, "rewind") {
		take = s.store.RewindLastTurn
	}
	restored, parted, kept, err := take(context.Background(), strings.HasSuffix(command, " all"))
	if err != nil {
		s.t.Fatalf("%s: %v", command, err)
	}
	if len(parted) > 0 {
		s.t.Errorf("%s: the turn's part is out of %q", command, parted)
	}
	return restored, kept
}

const largeFile = "head -c 200000 /dev/urandom > big.cfg"

// Git ignores a file, so no snapshot has it. When a command moves it, what the undo
// would remove, because the turn made it, is all there is of that file.
func TestAnUndoGivesAMovedFileItsNameBack(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct {
		before, during, after string
		back                  []string
	}{
		"a new name":                       {during: "mv .env .env.old", back: []string{".env"}},
		"a new folder":                     {during: "mkdir -p b/c; mv .env b/c/env", back: []string{".env"}},
		"a name with signs":                {during: "mv .env 'a [b]* !c'", back: []string{".env"}},
		"a copy, then deleted":             {during: "cp .env env.bak; rm .env", back: []string{".env"}},
		"two copies":                       {during: "cp .env a; cp .env b; rm .env", back: []string{".env", "b"}},
		"a copy, then changed":             {during: "cp .env env.bak; echo KEY=other > .env", back: []string{".env"}},
		"over another file":                {during: "mv .env kept.txt", back: []string{".env", "kept.txt"}},
		"private":                          {before: "chmod 600 .env", during: "mv .env kept.txt", back: []string{".env", "kept.txt"}},
		"large":                            {before: largeFile, during: "mv big.cfg big.bak", back: []string{"big.cfg"}},
		"large, copied":                    {before: largeFile, during: "cp -p big.cfg big.bak; rm big.cfg", back: []string{"big.cfg"}},
		"large, alike":                     {before: "for f in a b; do head -c 200000 /dev/urandom > $f.cfg; touch -t 202001010000 $f.cfg; done", during: "mv a.cfg b.txt; mv b.cfg a.txt", back: []string{"a.cfg", "b.cfg"}},
		"alike":                            {before: "touch a.cfg b.cfg; chmod 644 a.cfg; chmod 600 b.cfg", during: "mv a.cfg b.txt; mv b.cfg a.txt", back: []string{"a.cfg", "b.cfg"}},
		"alike, copied":                    {before: "touch a.cfg b.cfg", during: "cp a.cfg a.txt; cp b.cfg b.txt; rm a.cfg b.cfg", back: []string{"a.cfg", "b.cfg"}},
		"a link":                           {before: "ln -s kept.txt link.cfg", during: "mv link.cfg link", back: []string{"link.cfg"}},
		"from a folder that goes":          {before: "mkdir in; echo x > in/a.cfg", during: "mv in/a.cfg a; rm -r in", back: []string{"in/a.cfg"}},
		"put back by hand":                 {during: "mv .env .env.old", after: "mv .env.old .env"},
		"copied back by hand":              {during: "mv .env .env.old", after: "cp .env.old .env", back: []string{".env.old"}},
		"a name that is ignored":           {before: "echo x > .gitignore.cfg", during: "mv .env env.cfg", back: []string{".env"}},
		"a log that starts again":          {before: "echo old > log.cfg", during: "mv log.cfg log.1.cfg; echo new > log.cfg", back: []string{"log.cfg"}},
		"a folder, to one that is ignored": {before: "mkdir out; echo x > out/a", during: "mkdir in; mv out in/out", back: []string{"out/"}},
		"private, written out":             {before: "chmod 600 .env", during: "umask 022; cat .env > env.txt; rm .env", back: []string{".env"}},
		"with other changes":               {during: "mv .env .env.old; echo x > made; echo two > kept.txt", back: []string{".env", "kept.txt", "made"}},
		"a folder":                         {before: "mkdir -p out/deep; echo x > out/a; echo x > out/b.cfg; echo x > out/deep/a", during: "mv out kept-out", back: []string{"out/"}},
		"a folder, further down":           {before: "mkdir out; echo x > out/a", during: "mkdir in; mv out in/kept", back: []string{"out/"}},
		"a folder over another":            {before: "mkdir out src; echo x > out/a; echo x > out/new; echo y > src/a; echo y > src/b", during: "rm -r src; mv out src", back: []string{"out/", "src/a", "src/b"}},
		"a folder, and one less":           {before: "mkdir out; echo x > out/a; echo x > out/b", during: "mv out kept-out; mv kept-out/a a; mv kept-out/b b; mv b kept-out/b; mv a kept-out/a", back: []string{"out/"}},
		"a folder, copied":                 {before: "mkdir out; echo x > out/a", during: "cp -pR out one; cp -pR out two; rm -r out", back: []string{"out/", "two/a"}},
		"a folder, made again":             {before: "mkdir out; echo x > out/a", during: "mv out kept-out; mkdir out", back: []string{"out/"}},
	} {
		for _, command := range everyRewind {
			t.Run(name+", "+command, func(t *testing.T) {
				t.Parallel()
				gitOr(t, "git is required for the shadow store")
				store, project := freshProject(t)
				does(t, project, c.before)
				before := texts(t, project)
				store.BeginTurn(context.Background())
				does(t, project, c.during)
				store.EndTurn(context.Background())
				does(t, project, c.after)
				s := session{t, store, project}.again() // the record outlives the process
				restored, kept := s.takesAny(command)
				slices.Sort(restored)
				if !slices.Equal(restored, c.back) {
					t.Errorf("%q are back, want %q", restored, c.back)
				}
				if len(kept) > 0 {
					t.Errorf("%q are left", kept)
				}
				sameTexts(t, texts(t, project), before)
			})
		}
	}
}

// When its name is taken, or the file has changed since, what was moved stays where it
// is and is named: it is the only one there is.
func TestAMovedFileThatCannotGoBackStays(t *testing.T) {
	t.Parallel()
	const folder = "mkdir out; echo x > out/a"
	for name, c := range map[string]struct {
		before, during, after string
		undo, all             map[string]string // what is left, by an undo and by one of all
		then                  string            // what makes the tree of before of the one an undo leaves
		thenAll               string
	}{
		"another file has its name": {
			during: "mv .env .env.old; echo x > made", after: "echo KEY=new > .env",
			undo: map[string]string{".env.old": "what .env was before the turn"}, then: "mv .env.old .env",
		},
		"the changed one changed again": {
			during: "cp .env env.bak; echo KEY=other > .env", after: "echo KEY=new > .env",
			undo: map[string]string{"env.bak": "what .env was before the turn", ".env": IgnoredChanged}, then: "mv env.bak .env",
		},
		"it changed since": {
			during: "mv .env .env.old; echo x > made", after: "echo KEY=new > .env.old",
			undo: map[string]string{".env.old": "what .env was before the turn", ".env": IgnoredDeleted}, then: "rm .env.old; umask 077; echo KEY=original > .env",
			all: map[string]string{".env.old": "what .env was before the turn", ".env": IgnoredDeleted}, thenAll: "rm .env.old; umask 077; echo KEY=original > .env",
		},
		"a folder has its name": {
			during: "mv .env 'a [b]*'; echo x > 'a b'", after: "mkdir .env d; echo x > .env/a; echo x > 'd/a [b]*'; echo x > 'd/a b'",
			undo: map[string]string{"a [b]*": "what .env was before the turn"}, then: "rm -r .env d; mv 'a [b]*' .env",
			all: map[string]string{"a [b]*": "what .env was before the turn"}, thenAll: "rm -r .env; mv 'a [b]*' .env",
		},
		"another folder has its name": {
			before: folder, during: "mkdir in; mv out in/kept; echo x > in/made; mkdir out; echo y > out/b",
			undo: map[string]string{"in/kept/": "what out/ was before the turn, and there is another one now"}, then: "rm -r out; mv in/kept out; rmdir in",
			all: map[string]string{"in/kept/": "what out/ was before the turn, and there is another one now"}, thenAll: "rm -r out; mv in/kept out; rmdir in",
		},
		"something in the folder changed": {
			before: folder, during: "mv out kept-out; echo x > made", after: "echo mine > kept-out/mine",
			undo: map[string]string{"kept-out/": "what out/ was before the turn", "out/": IgnoredDeleted}, then: "mv kept-out out; rm out/mine",
			thenAll: "rm out/mine",
		},
	} {
		for _, command := range everyRewind {
			t.Run(name+", "+command, func(t *testing.T) {
				t.Parallel()
				gitOr(t, "git is required for the shadow store")
				store, project := freshProject(t)
				does(t, project, c.before)
				before := texts(t, project)
				store.BeginTurn(context.Background())
				does(t, project, c.during)
				store.EndTurn(context.Background())
				does(t, project, c.after)
				s := session{t, store, project}.again()
				want, then := c.undo, c.then
				if strings.HasSuffix(command, " all") {
					want, then = c.all, c.thenAll
				}
				if _, kept := s.takesAny(command); !maps.Equal(kept, want) {
					t.Errorf("%q are left, want %q", kept, want)
				}
				if !strings.HasSuffix(command, " all") && len(c.all) == 0 {
					// What it left is still known to the undo of all that finishes it.
					if s = s.again(); s.store.left == nil {
						t.Fatal("nothing is left to finish")
					}
					s.takesAny(command + " all")
					then = c.thenAll
				}
				does(t, project, then)
				sameTexts(t, texts(t, project), before)
			})
		}
	}
}

// An ignored file that was there before is not what another one became, however alike
// they are. One that another was moved over is gone.
func TestAnIgnoredFileThatWasThereIsNotAMovedOne(t *testing.T) {
	t.Parallel()
	gitOr(t, "git is required for the shadow store")
	for _, command := range everyRewind {
		store, project := freshProject(t)
		does(t, project, "cp .env alike.cfg; echo x > other.cfg; echo y > gone.cfg")
		store.BeginTurn(context.Background())
		does(t, project, "rm .env; mv other.cfg gone.cfg")
		store.EndTurn(context.Background())
		if _, kept := (session{t, store, project}).takesAny(command); !maps.Equal(kept, map[string]string{".env": IgnoredDeleted, "gone.cfg": IgnoredDeleted}) {
			t.Errorf("%s: %q are left", command, kept)
		}
		holds(t, project, map[string]string{"alike.cfg": "KEY=original\n", "other.cfg": "x\n"})
		if exists(project, "gone.cfg") {
			t.Errorf("%s: gone.cfg is there", command)
		}
	}
}

// Some of what was in a folder can go after it was moved. The rest is still the folder.
func TestAMovedFolderIsKnownByWhatIsLeftInIt(t *testing.T) {
	t.Parallel()
	for _, gone := range []string{"a", "b", "c"} {
		gitOr(t, "git is required for the shadow store")
		store, project := freshProject(t)
		does(t, project, "mkdir out; echo x > out/a; echo x > out/b; echo x > out/c")
		store.BeginTurn(context.Background())
		does(t, project, "mv out kept-out; rm kept-out/"+gone)
		store.EndTurn(context.Background())
		session{t, store, project}.takes("undo", []string{"out/"}, nil)
		for _, name := range []string{"a", "b", "c"} {
			if exists(project, "out/"+name) == (name == gone) {
				t.Errorf("without %s: %s is there: %v", gone, name, name == gone)
			}
		}
	}
}

// Two undos can leave a file each, and one of all finishes both.
func TestAnUndoOfAllFinishesTheMovesOfMoreThanOneTurn(t *testing.T) {
	t.Parallel()
	gitOr(t, "git is required for the shadow store")
	store, project := freshProject(t)
	does(t, project, "echo x > local.cfg")
	before := texts(t, project)
	for _, name := range []string{".env", "local.cfg"} {
		store.BeginTurn(context.Background())
		does(t, project, "mv "+name+" was"+name+".txt")
		store.EndTurn(context.Background())
		does(t, project, "echo new > "+name)
	}
	s := session{t, store, project}
	s.takes("undo", nil, []string{"waslocal.cfg.txt"})
	s.takes("undo", nil, []string{"was.env.txt"})
	s.again().takes("undo all", []string{".env", "local.cfg"}, nil)
	sameTexts(t, texts(t, project), before)
}

// A turn that waits and goes on can use a name twice. The last file that had it is the
// one that is there.
func TestTheLastOneThatHadANameIsTheOneThatGoesBack(t *testing.T) {
	t.Parallel()
	gitOr(t, "git is required for the shadow store")
	for _, command := range everyRewind {
		store, project := freshProject(t)
		does(t, project, "echo x > local.cfg")
		store.BeginTurn(context.Background())
		does(t, project, "mv .env old")
		store.EndTurn(context.Background())
		store.ResumeTurn(context.Background())
		does(t, project, "rm old; mv local.cfg old")
		store.EndTurn(context.Background())
		restored, kept := session{t, store, project}.takesAny(command)
		if !slices.Equal(restored, []string{"local.cfg"}) || !maps.Equal(kept, map[string]string{".env": IgnoredDeleted}) {
			t.Errorf("%s: %q are back and %q left", command, restored, kept)
		}
		holds(t, project, map[string]string{"local.cfg": "x\n"})
	}
	store, project := freshProject(t)
	does(t, project, "echo x > local.cfg")
	for i, command := range []string{"mv .env old", "rm old; mv local.cfg old"} {
		if i == 0 {
			store.BeginTurn(context.Background())
		} else {
			store.ResumeTurn(context.Background())
		}
		does(t, project, command)
		store.EndTurn(context.Background())
	}
	does(t, project, "echo mine > old")
	if _, kept := (session{t, store, project}).takesAny("undo"); kept["old"] != "what local.cfg was before the turn" {
		t.Errorf("%q are left", kept)
	}
}

// Nothing is left to finish when an undo of all can do no more about it either.
func TestAFolderWhoseNameIsTakenLeavesNothingToFinish(t *testing.T) {
	t.Parallel()
	gitOr(t, "git is required for the shadow store")
	store, project := freshProject(t)
	does(t, project, "mkdir out; echo x > out/a")
	store.BeginTurn(context.Background())
	does(t, project, "mv out kept-out; mkdir out; echo y > out/b")
	store.EndTurn(context.Background())
	session{t, store, project}.takesAny("undo")
	if store.left != nil {
		t.Errorf("%+v is left to finish", store.left)
	}
}

// What only looks like a move is removed like anything else that the turn made.
func TestWhatIsNotAMovedFileIsRemoved(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct {
		before, during string
		left           map[string]string
	}{
		"another text":                           {during: "rm .env; echo KEY=originaL > made", left: map[string]string{".env": IgnoredDeleted}},
		"another folder":                         {before: "mkdir out; echo x > out/a", during: "rm -r out; mkdir made; echo x > made/a", left: map[string]string{"out/": IgnoredDeleted}},
		"large":                                  {before: largeFile, during: "rm big.cfg; head -c 200000 /dev/urandom > made", left: map[string]string{"big.cfg": IgnoredDeleted}},
		"another size":                           {before: "mkdir out; echo x > out/a; touch -t 202001010000 out/a", during: "rm -r out; mkdir made; echo longer > made/a; touch -t 202001010000 made/a", left: map[string]string{"out/": IgnoredDeleted, "made/a": Elsewhere}},
		"nothing of it":                          {before: "mkdir out; echo x > out/a", during: "mv out made; rm made/a; echo y > made/b", left: map[string]string{"out/": IgnoredDeleted}},
		"still there":                            {during: "cp .env made"},
		"a copy of a folder that is still there": {before: "mkdir out; echo x > out/a", during: "cp -pR out made"},
	} {
		for _, command := range everyRewind {
			t.Run(name+", "+command, func(t *testing.T) {
				t.Parallel()
				gitOr(t, "git is required for the shadow store")
				store, project := freshProject(t)
				does(t, project, c.before)
				store.BeginTurn(context.Background())
				does(t, project, c.during)
				store.EndTurn(context.Background())
				if _, kept := (session{t, store, project}).takesAny(command); !maps.Equal(kept, c.left) {
					t.Errorf("%q are left, want %q", kept, c.left)
				}
				if exists(project, "made") != (c.left["made/a"] != "") {
					t.Error("made is there, or is not")
				}
			})
		}
	}
}

// An undo of all takes back what the person did since, and a file they moved is no more
// lost by it than one the turn did.
func TestAnUndoOfAllGivesAFileThePersonMovedItsNameBack(t *testing.T) {
	t.Parallel()
	gitOr(t, "git is required for the shadow store")
	store, project := freshProject(t)
	before := texts(t, project)
	store.BeginTurn(context.Background())
	does(t, project, "echo x > made")
	store.EndTurn(context.Background())
	does(t, project, "mv .env .env.old")
	session{t, store, project}.takesAny("undo all")
	sameTexts(t, texts(t, project), before)
}

// kolk's own edit is taken out of a file in a folder that was moved after it, and of a
// file whose text from before a command had copied.
func TestAMovedFileAndKolksOwnEdit(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct{ file, first, then string }{
		"in a folder that moved": {file: "out/a", then: "mv out kept-out"},
		"a copy, then changed":   {file: ".env", first: "cp .env env.bak; echo KEY=other > .env"},
		"a copy":                 {file: ".env", first: "cp .env env.bak"},
		"moved after the edit":   {file: ".env", then: "mv .env env.bak"},
	} {
		for _, command := range everyRewind {
			t.Run(name+", "+command, func(t *testing.T) {
				t.Parallel()
				gitOr(t, "git is required for the shadow store")
				store, project := freshProject(t)
				does(t, project, "mkdir out; echo x > out/a; echo x > out/b")
				before := texts(t, project)
				store.BeginTurn(context.Background())
				does(t, project, c.first)
				edit(t, store, project, c.file, "by kolk\n")
				does(t, project, c.then)
				store.EndTurn(context.Background())
				if _, kept := (session{t, store, project}).takesAny(command); len(kept) > 0 {
					t.Errorf("%q are left", kept)
				}
				sameTexts(t, texts(t, project), before)
			})
		}
	}
}

// The same when one subagent is taken back, in the turn and after it, and the undo of
// that turn has nothing more to do with the file.
func TestTakingATaskBackGivesAMovedFileItsNameBack(t *testing.T) {
	t.Parallel()
	for _, during := range []bool{true, false} {
		gitOr(t, "git is required for the shadow store")
		store, project := freshProject(t)
		does(t, project, "mkdir out; echo x > out/a")
		before := texts(t, project)
		store.BeginTurn(context.Background())
		task := store.BeginTask(context.Background(), "tidy up")
		does(t, project, "mv .env .env.old; mv out kept-out; echo x > made")
		store.EndTask(context.Background(), task)
		if !during {
			store.EndTurn(context.Background())
			store = session{t, store, project}.again().store
		}
		result, err := store.RewindTask(context.Background(), 1)
		if err != nil {
			t.Fatal(err)
		}
		if want := []string{".env", "made", "out/"}; !slices.Equal(result.Restored, want) || len(result.Kept) > 0 {
			t.Errorf("%q are back and %q left, want %q", result.Restored, result.Kept, want)
		}
		sameTexts(t, texts(t, project), before)
		if during {
			store.EndTurn(context.Background())
		}
		if _, kept := (session{t, store, project}).takesAny("undo"); len(kept) > 0 {
			t.Errorf("%q are left by the undo after it", kept)
		}
		sameTexts(t, texts(t, project), before)
	}
}

func TestATaskThatMovedAFileWhoseNameIsTaken(t *testing.T) {
	t.Parallel()
	gitOr(t, "git is required for the shadow store")
	store, project := freshProject(t)
	store.BeginTurn(context.Background())
	task := store.BeginTask(context.Background(), "tidy up")
	does(t, project, "mv .env .env.old")
	store.EndTask(context.Background(), task)
	does(t, project, "echo KEY=new > .env")
	result, err := store.RewindTask(context.Background(), 1)
	if want := map[string]string{".env.old": "what .env was before the turn"}; err != nil || !maps.Equal(result.Kept, want) {
		t.Errorf("%q are left, want %q (%v)", result.Kept, want, err)
	}
	holds(t, project, map[string]string{".env": "KEY=new\n", ".env.old": "KEY=original\n"})
}
