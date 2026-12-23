package checkpoint

import (
	"context"
	"errors"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// besideProject is a project with a folder beside it, down, which has a picture and a
// note, and in it a file and a folder, out, that git ignores.
func besideProject(t *testing.T) (store *Store, project string) {
	t.Helper()
	gitOr(t, "git is required for the shadow store")
	project = filepath.Join(t.TempDir(), "project")
	if err := os.Mkdir(project, 0o755); err != nil {
		t.Fatal(err)
	}
	does(t, project, `git init --quiet .
printf '.env\nout/\n' > .gitignore
echo one > kept.txt
mkdir src out ../down
echo a > src/a.txt
echo b > src/b.txt
echo x > out/x
echo PICTURE > ../down/logo.png
echo NOTE > ../down/note.txt`)
	store, err := Open(filepath.Join(t.TempDir(), "session"))
	if err != nil {
		t.Fatal(err)
	}
	store.UseShadow(context.Background(), project)
	return store, project
}

// A command can move a file into the project. The turn did not write it, and what is
// there is all there is of it, so no undo removes it.
func TestNoUndoRemovesAFileThatCameFromElsewhere(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct {
		during, after string
		left          map[string]string // what stays, with its text
		only          string            // the one kind of undo it is about
	}{
		"a file":                    {during: "mv ../down/logo.png .", left: map[string]string{"logo.png": "PICTURE\n"}},
		"with others":               {during: "mkdir assets; mv ../down/logo.png assets; echo x > assets/made; echo x > made", left: map[string]string{"assets/logo.png": "PICTURE\n"}},
		"a folder":                  {during: "mv ../down lib; echo x > lib/made", left: map[string]string{"lib/logo.png": "PICTURE\n", "lib/note.txt": "NOTE\n"}},
		"from an ignored folder":    {during: "mv out/x x.txt", left: map[string]string{"x.txt": "x\n"}},
		"a name with signs":         {during: `mv ../down/logo.png 'a "b" \c [d]*'; mv ../down/note.txt "$(printf 'e\nf')"; echo x > 'a b'`, left: map[string]string{`a "b" \c [d]*`: "PICTURE\n", "e\nf": "NOTE\n"}},
		"where a folder was":        {during: "rm -r src; mv ../down/logo.png src", left: map[string]string{"src": "PICTURE\n"}, only: "undo"},
		"under a rule of the turn":  {during: "mv ../down/logo.png .; echo '*.log' >> .gitignore; echo x > made.log", left: map[string]string{"logo.png": "PICTURE\n"}, only: "undo all"},
		"that the turn has ignored": {during: "echo '*.png' >> .gitignore; mv ../down/logo.png .; echo x > made.png; mkdir -p deep/er; echo x > deep/er/made.png", left: map[string]string{"logo.png": "PICTURE\n"}, only: "undo all"},
		"beside one of its size":    {during: "mv out/x x.txt; echo y > out/y; mv out/y out/x", left: map[string]string{"x.txt": "x\n"}, only: "undo"},
		"brought in after the turn": {during: "echo x > made", after: "mv ../down/logo.png .", left: map[string]string{"logo.png": "PICTURE\n"}},
	} {
		for _, command := range everyRewind {
			if c.only != "" && command != c.only {
				continue
			}
			t.Run(name+", "+command, func(t *testing.T) {
				t.Parallel()
				store, project := besideProject(t)
				before := texts(t, project)
				store.BeginTurn(context.Background())
				does(t, project, c.during)
				store.EndTurn(context.Background())
				does(t, project, c.after)
				s := session{t, store, project}.again() // the record outlives the process
				restored, kept := s.takesAny(command)
				for left, text := range c.left {
					holds(t, project, map[string]string{left: text})
					if kept[left] != Elsewhere && (c.after == "" || strings.HasSuffix(command, " all")) {
						t.Errorf("of %q it says %q", left, kept[left])
					}
					if slices.Contains(restored, left) {
						t.Errorf("%q is said to be back", left)
					}
					if err := os.Remove(filepath.Join(project, left)); err != nil {
						t.Fatal(err)
					}
				}
				if s.store.left != nil && name != "where a folder was" {
					t.Error("something is left to finish")
				}
				if c.only == "undo" {
					return
				}
				does(t, project, "rmdir assets lib 2> /dev/null; mkdir -p out; [ -e out/x ] || echo x > out/x")
				sameTexts(t, withoutModes(texts(t, project)), withoutModes(before))
			})
		}
	}
}

func withoutModes(all map[string]string) map[string]string {
	for name, text := range all {
		if _, after, cut := strings.Cut(text, " "); cut {
			all[name] = after
		}
	}
	return all
}

// What the project had when the turn began is no such file, whatever its new name and
// however old it is.
func TestAFileOfTheProjectWithAnotherNameIsTheTurns(t *testing.T) {
	t.Parallel()
	for name, during := range map[string]string{
		"a new name":       "mv kept.txt moved.txt",
		"a copy":           "cp -p kept.txt copy.txt",
		"a folder":         "mv src lib",
		"with others":      "mv kept.txt moved.txt; mkdir new; mv src new/src; cp -p new/src/a.txt a.txt",
		"over another":     "mv src/a.txt src/b.txt",
		"a link":           "ln -s kept.txt link; mv link other",
		"one that it made": "echo x > made; mv made other",
	} {
		for _, command := range everyRewind {
			t.Run(name+", "+command, func(t *testing.T) {
				t.Parallel()
				store, project := besideProject(t)
				does(t, project, "touch -t 202001010000 kept.txt src/a.txt; ln -s kept.txt old; touch -h -t 202001010000 old")
				before := texts(t, project)
				store.BeginTurn(context.Background())
				does(t, project, during+"; mv old older")
				store.EndTurn(context.Background())
				if _, kept := (session{t, store, project}).takesAny(command); len(kept) > 0 {
					t.Errorf("%q are left", kept)
				}
				sameTexts(t, withoutModes(texts(t, project)), withoutModes(before))
			})
		}
	}
}

// One that was moved over a file of the project stays too, until an undo of all is asked
// for: only one of the two can have the name.
func TestAFileFromElsewhereOverOneOfTheProject(t *testing.T) {
	t.Parallel()
	for _, command := range []string{"undo", "rewind"} {
		store, project := besideProject(t)
		store.BeginTurn(context.Background())
		does(t, project, "mv ../down/logo.png kept.txt; echo x > made")
		store.EndTurn(context.Background())
		s := session{t, store, project}
		if _, kept := s.takesAny(command); !maps.Equal(kept, map[string]string{"kept.txt": ElsewhereOver}) {
			t.Errorf("%s: %q are left", command, kept)
		}
		holds(t, project, map[string]string{"kept.txt": "PICTURE\n"})
		if exists(project, "made") {
			t.Errorf("%s: made is still there", command)
		}
		s.again().takes(command+" all", []string{"kept.txt"}, nil)
		holds(t, project, map[string]string{"kept.txt": "one\n"})
	}
}

// The command line of git has a limit, and a folder can have many files.
func TestAFolderOfManyFilesFromElsewhere(t *testing.T) {
	t.Parallel()
	for _, command := range []string{"undo", "undo all"} {
		store, project := besideProject(t)
		does(t, project, "cd ../down; for i in $(seq 1000 3500); do echo $i > a-name-that-is-long-enough-for-many-of-them-to-be-too-much-$i.txt; done")
		store.BeginTurn(context.Background())
		does(t, project, "mv ../down lib; echo x > lib/made")
		store.EndTurn(context.Background())
		if _, kept := (session{t, store, project}).takesAny(command); len(kept) != 2503 {
			t.Errorf("%s: %d are left", command, len(kept))
		}
		if names, err := os.ReadDir(filepath.Join(project, "lib")); err != nil || len(names) != 2503 {
			t.Errorf("%s: %d are there (%v)", command, len(names), err)
		}
	}
}

// When kolk was killed in the turn its end is not known, but its beginning is.
func TestAFileFromElsewhereInATurnWithoutAnEnd(t *testing.T) {
	t.Parallel()
	store, project := besideProject(t)
	store.BeginTurn(context.Background())
	does(t, project, "mv ../down/logo.png .; echo x > made")
	s := session{t, store, project}.again()
	var unknown *UnknownEnd
	if _, _, _, err := s.store.UndoLastTurn(context.Background(), false); !errors.As(err, &unknown) {
		t.Fatalf("err %v", err)
	}
	s.takes("undo all", []string{"made"}, []string{"logo.png"})
	holds(t, project, map[string]string{"logo.png": "PICTURE\n"})
}

// A file can be written while a turn waits for a limit, and moved in when it goes on.
func TestAFileFromElsewhereThatIsNewerThanTheTurn(t *testing.T) {
	t.Parallel()
	store, project := besideProject(t)
	store.BeginTurn(context.Background())
	does(t, project, "echo x > made")
	store.EndTurn(context.Background())
	does(t, project, "echo NEW > ../down/new.png")
	store.ResumeTurn(context.Background())
	does(t, project, "mv ../down/new.png .; mv made other")
	store.EndTurn(context.Background())
	session{t, store, project}.takes("undo", []string{"other"}, []string{"new.png"})
	holds(t, project, map[string]string{"new.png": "NEW\n"})

	// The same, over a file that the turn made before it waited.
	store, project = besideProject(t)
	store.BeginTurn(context.Background())
	does(t, project, "echo x > made")
	store.EndTurn(context.Background())
	does(t, project, "echo NEW > ../down/new.png")
	store.ResumeTurn(context.Background())
	does(t, project, "mv ../down/new.png made")
	store.EndTurn(context.Background())
	session{t, store, project}.takes("undo", nil, []string{"made"})
	holds(t, project, map[string]string{"made": "NEW\n"})
}

// A link is no copy of the file it leads to, and a file is none of a link. The texts of
// the links are as long as those of the files here, so that their sizes are the same.
func TestALinkIsNoCopy(t *testing.T) {
	t.Parallel()
	for during, stays := range map[string]string{
		"mv ../down/logo.png .; ln -s logo.png .env": "logo.png",
		"echo PICTURE > .env; mv ../down/logo.png .; ln -s logo.png ../down/pic; touch -h -t 202001010000 ../down/pic; mv ../down/pic .": "pic",
	} {
		for _, command := range everyRewind {
			store, project := besideProject(t)
			store.BeginTurn(context.Background())
			does(t, project, during)
			store.EndTurn(context.Background())
			if _, kept := (session{t, store, project}).takesAny(command); !maps.Equal(kept, map[string]string{stays: Elsewhere}) {
				t.Errorf("%s, %s: %q are left", during, command, kept)
			}
			if _, err := os.Lstat(filepath.Join(project, stays)); err != nil {
				t.Errorf("%s, %s: %v", during, command, err)
			}
		}
	}
}

func TestTakingATaskBackLeavesAFileFromElsewhere(t *testing.T) {
	t.Parallel()
	for _, during := range []bool{true, false} {
		store, project := besideProject(t)
		store.BeginTurn(context.Background())
		does(t, project, "echo x > by-the-turn")
		task := store.BeginTask(context.Background(), "tidy up")
		does(t, project, "mv ../down/logo.png .; mv ../down/note.txt kept.txt; mv by-the-turn moved; echo x > made")
		store.EndTask(context.Background(), task)
		if !during {
			store.EndTurn(context.Background())
			store = session{t, store, project}.again().store
		}
		result, err := store.RewindTask(context.Background(), 1)
		if err != nil {
			t.Fatal(err)
		}
		if want := map[string]string{"logo.png": Elsewhere, "kept.txt": ElsewhereOver}; !maps.Equal(result.Kept, want) {
			t.Errorf("%q are left, want %q", result.Kept, want)
		}
		if want := []string{"by-the-turn", "made", "moved"}; !slices.Equal(result.Restored, want) {
			t.Errorf("%q are back, want %q", result.Restored, want)
		}
		holds(t, project, map[string]string{"logo.png": "PICTURE\n", "kept.txt": "NOTE\n", "by-the-turn": "x\n"})
	}
}

// Where a folder of the project has to be again, or a file, there is no room for it. An
// undo of all puts the project back, and does not say that the other is still there.
func TestAFileFromElsewhereInTheWayOfTheProject(t *testing.T) {
	t.Parallel()
	for during, name := range map[string]string{
		"rm -r src; mv ../down/logo.png src":         "src",
		"rm kept.txt; mv ../down kept.txt":           "kept.txt/logo.png",
		"rm -r src; mkdir src; mv ../down src/a.txt": "src/a.txt/logo.png",
	} {
		store, project := besideProject(t)
		before := texts(t, project)
		store.BeginTurn(context.Background())
		does(t, project, during)
		store.EndTurn(context.Background())
		restored, kept := (session{t, store, project}).takesAny("undo all")
		if len(kept) > 0 || !slices.Contains(restored, name) {
			t.Errorf("%s: %q are back and %q are left", during, restored, kept)
		}
		sameTexts(t, withoutModes(texts(t, project)), withoutModes(before))
	}
}

// Of what the undo says that it stays, the text is still there.
func TestWhatIsSaidToStayIsThere(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct{ during, after, stays string }{
		"moved over one of the project, then edited": {"mv .env kept.txt", "echo more >> kept.txt", "kept.txt"},
		"moved, then edited":                         {"mv .env old", "echo more >> old", "old"},
		"moved into a new folder, then edited":       {"mkdir new; mv .env new/old", "echo more >> new/old", "new/old"},
	} {
		for _, command := range everyRewind {
			store, project := besideProject(t)
			does(t, project, "echo KEY > .env")
			store.BeginTurn(context.Background())
			does(t, project, c.during)
			store.EndTurn(context.Background())
			does(t, project, c.after)
			now := texts(t, project)[c.stays]
			_, kept := (session{t, store, project}).takesAny(command)
			if is := texts(t, project)[c.stays]; kept[c.stays] != "" && is != now {
				t.Errorf("%s, %s: it is said to stay (%s) and is %q, not %q", name, command, kept[c.stays], is, now)
			}
		}
	}
}

// What was brought in can be something else by the time of the undo, and can be a
// repository. Neither is looked into.
func TestWhatWasBroughtInIsAFolderOrALinkNow(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct {
		during, after string
		left          map[string]string
	}{
		"a link to where it is now": {"mv ../down lib", "mv lib ../lib; ln -s ../lib lib", nil},
		"a repository":              {"mv ../inner .", "", map[string]string{"inner": RepositoryInside}},
	} {
		for _, command := range everyRewind {
			store, project := besideProject(t)
			does(t, project, "git init --quiet ../inner; echo x > ../inner/x")
			store.BeginTurn(context.Background())
			does(t, project, c.during)
			store.EndTurn(context.Background())
			does(t, project, c.after)
			_, kept := (session{t, store, project}).takesAny(command)
			if !maps.Equal(kept, c.left) {
				t.Errorf("%s, %s: %q are left, want %q", name, command, kept, c.left)
			}
			if c.after != "" && !exists(filepath.Dir(project), "lib/logo.png") {
				t.Errorf("%s, %s: the picture is gone", name, command)
			}
		}
	}
}

// A file that the turn deleted and had ignored can be there again. It is one file.
func TestAFileThatIsIgnoredNowIsNamedOnce(t *testing.T) {
	t.Parallel()
	store, project := besideProject(t)
	store.BeginTurn(context.Background())
	does(t, project, "rm kept.txt; echo kept.txt >> .gitignore")
	store.EndTurn(context.Background())
	does(t, project, "echo mine > kept.txt")
	session{t, store, project}.takes("undo all", []string{".gitignore", "kept.txt"}, nil)
	holds(t, project, map[string]string{"kept.txt": "one\n"})
}
