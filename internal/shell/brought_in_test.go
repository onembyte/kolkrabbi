package shell

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"
)

// besideTree is a task's tree with a folder beside it in which everything was last
// written in 2020. In what the task does, that is "$DOWN", and the project is "$REPO".
func besideTree(t *testing.T) (o ownTree, does func(script string)) {
	t.Helper()
	down := t.TempDir()
	o = newOwnTree(t)
	does = func(script string) { o.does(t, "DOWN='"+down+"'; REPO='"+o.repo+"'; "+script) }
	does(`mkdir -p $DOWN/set/deep; for f in logo.png key model.bin set/one set/deep/two; do echo "from $f" > $DOWN/$f; done; ln -s logo.png $DOWN/link; find $DOWN -exec touch -h -t 202001010000 {} +`)
	return o, does
}

func writtenIn(t *testing.T, path string) int {
	t.Helper()
	info, err := os.Lstat(path)
	if err != nil {
		t.Fatal(err)
	}
	return info.ModTime().UTC().Year()
}

// A file that a task moved in from elsewhere is as old in the project as it was there.
// That is how an undo knows that the task did not write it, and leaves it.
func TestAFileATaskMovedInKeepsItsDate(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct {
		does string
		old  []string
	}{
		"alone":               {"mv $DOWN/logo.png .", []string{"logo.png"}},
		"over one":            {"mv $DOWN/logo.png a.txt", []string{"a.txt"}},
		"a folder":            {"mv $DOWN/set 'my set'", []string{"my set/one", "my set/deep/two"}},
		"committed":           {"mv $DOWN/logo.png .; git add logo.png; git commit -qm logo", []string{"logo.png"}},
		"beside what it made": {"mkdir in; mv $DOWN/logo.png in; echo new > in/new.txt; mv sub/s.txt in/s.txt; ln -s logo.png in/link; mv $DOWN/link in/theirs", []string{"in/logo.png"}},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			o, does := besideTree(t)
			does(c.does)
			got, err := o.iso.Land(context.Background(), o.repo, o.dir, nil)
			if err != nil || got.Tree != "" {
				t.Fatalf("%+v, %v", got, err)
			}
			for _, name := range c.old {
				if year := writtenIn(t, filepath.Join(o.repo, name)); year != 2020 {
					t.Errorf("%s is from %d", name, year)
				}
			}
			for _, name := range []string{"in/new.txt", "in/s.txt", "in/link", "kept.log"} {
				if path := filepath.Join(o.repo, name); there(path) && writtenIn(t, path) == 2020 {
					t.Errorf("%s is from 2020", name)
				}
			}
			// It is in the project now, so the tree has nothing that is nowhere else.
			if stays := o.iso.Release(context.Background(), o.repo, o.dir); len(stays) > 0 || there(o.dir) {
				t.Errorf("the tree stays for %q", stays)
			}
		})
	}
}

func there(path string) bool {
	_, err := os.Lstat(path)
	return err == nil
}

// What git ignores is not brought over, and goes with the tree. When the task moved it
// in, it is all there is of it, so the tree stays.
func TestATreeWithAnIgnoredFileFromElsewhereStays(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct {
		does    string
		ignored []string
		stays   string // the file that it stays for
	}{
		"a file":                      {"mv $DOWN/key .env", []string{".env"}, ".env"},
		"in a folder":                 {"mkdir build; echo b > build/b; mv $DOWN/model.bin build", []string{"build/"}, "build/model.bin"},
		"a folder":                    {"mv $DOWN/set build", []string{"build/"}, "build/deep/two"},
		"and one that is not ignored": {"mv $DOWN/key .env; mv $DOWN/logo.png .", []string{".env"}, ".env"},
		"one that it made":            {"echo KEY > .env", []string{".env"}, ""},
		"an ignored name beside":      {"mkdir builds; mv $DOWN/logo.png builds; mkdir build; echo b > build/b", []string{"build/"}, ""},
		"packages":                    {"mkdir -p build/node_modules/x; mv $DOWN/set build/node_modules/x", []string{"build/"}, ""},
		"a Python environment":        {"mkdir -p build/env/lib; echo home > build/env/pyvenv.cfg; mv $DOWN/set build/env/lib", []string{"build/"}, ""},
		"packages of Composer":        {"mkdir -p build/composer; echo {} > build/composer/installed.json; mv $DOWN/set build", []string{"build/"}, ""},
		"a link":                      {"mv $DOWN/link .env", []string{".env"}, ""},
		"a copy of the project's":     {"cp $DOWN/key $REPO/.env; touch -t 202001010000 $REPO/.env; cp -p $REPO/.env .env", []string{".env"}, ""},
		"another than the project's":  {"echo mine > $REPO/.env; mv $DOWN/key .env", []string{".env"}, ".env"},
		"another of that date":        {"echo mine > $REPO/.env; touch -t 202001010000 $REPO/.env; mv $DOWN/key .env", []string{".env"}, ".env"},
		"another of that size":        {"echo 'from kez' > $REPO/.env; mv $DOWN/key .env", []string{".env"}, ".env"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			o, does := besideTree(t)
			does(c.does)
			got, err := o.iso.Land(context.Background(), o.repo, o.dir, nil)
			if err != nil || !slices.Equal(got.Ignored, c.ignored) {
				t.Fatalf("%+v, %v", got, err)
			}
			if want := map[bool]string{true: o.dir}[c.stays != ""]; got.Tree != want {
				t.Errorf("the tree that stays is %q, want %q", got.Tree, want)
			}
			if c.stays != "" && !there(filepath.Join(o.dir, c.stays)) {
				t.Errorf("%s is not in it", c.stays)
			}
			if stays := o.iso.Release(context.Background(), o.repo, o.dir); (len(stays) > 0) != (c.stays != "") {
				t.Errorf("released, it stays for %q", stays)
			}
		})
	}
}

// The tree of a task that was stopped is removed without anything being brought over.
// What the task had moved in by then is the person's, not the task's.
func TestReleasingATreeLeavesWhatCameFromElsewhere(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct {
		does  string
		stays []string
	}{
		"nothing":                {"true", nil},
		"what it made":           {"echo new > new.txt; echo changed > a.txt; echo KEY > .env; mv sub/s.txt s.txt; cp -p s.txt t.txt", nil},
		"a file":                 {"echo new > new.txt; mv $DOWN/logo.png .", []string{"logo.png"}},
		"files that are ignored": {"mv $DOWN/key .env; mv $DOWN/set build", []string{".env", "build/deep/two", "build/one"}},
		"in a repository in it":  {"mkdir app; git init -q app; mv $DOWN/logo.png app", []string{"app/logo.png"}},
		"beside a locked folder": {"mkdir closed open; mv $DOWN/logo.png open; chmod 000 closed", []string{"open/logo.png"}},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			o, does := besideTree(t)
			does(c.does)
			t.Cleanup(func() { _ = os.Chmod(filepath.Join(o.dir, "closed"), 0o700) })
			if stays := o.iso.Release(context.Background(), o.repo, o.dir); !slices.Equal(stays, c.stays) {
				t.Errorf("it stays for %q, want %q", stays, c.stays)
			}
			if there(o.dir) != (len(c.stays) > 0) {
				t.Errorf("the tree is there: %v", there(o.dir))
			}
			for _, name := range c.stays {
				if !there(filepath.Join(o.dir, name)) {
					t.Errorf("%s is gone", name)
				}
			}
		})
	}
}

// A patch that does not fit leaves the task's work in a file of its own. What was moved
// in stays where it is as well.
func TestATreeStaysWhenWhatWasMovedInDidNotFit(t *testing.T) {
	t.Parallel()
	o, does := besideTree(t)
	does("mv $DOWN/logo.png .; echo changed > a.txt")
	write(t, filepath.Join(o.repo, "a.txt"), "changed by somebody else\n")
	if _, err := o.iso.Land(context.Background(), o.repo, o.dir, nil); err == nil {
		t.Fatal("it did fit")
	}
	if stays := o.iso.Release(context.Background(), o.repo, o.dir); !slices.Equal(stays, []string{"logo.png"}) || !there(filepath.Join(o.dir, "logo.png")) {
		t.Errorf("it stays for %q", stays)
	}
}

// A file that is the same as the one in the project changes nothing there, and that one
// keeps its date.
func TestAFileATaskMovedInThatIsTheSameChangesNothing(t *testing.T) {
	t.Parallel()
	o, does := besideTree(t)
	does("cp a.txt $DOWN/same; touch -t 202001010000 $DOWN/same; mv $DOWN/same a.txt")
	if _, err := o.iso.Land(context.Background(), o.repo, o.dir, nil); err != nil {
		t.Fatal(err)
	}
	if year := writtenIn(t, filepath.Join(o.repo, "a.txt")); year == 2020 {
		t.Error("a.txt was not changed, and is from 2020 now")
	}
}

// What a task moved in and changed is its work, with the date of that.
func TestAFileATaskMovedInAndChangedIsNew(t *testing.T) {
	t.Parallel()
	o, does := besideTree(t)
	does("mv $DOWN/logo.png .; echo more >> logo.png")
	if _, err := o.iso.Land(context.Background(), o.repo, o.dir, nil); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(filepath.Join(o.repo, "logo.png"))
	if err != nil || time.Since(info.ModTime()) > time.Hour {
		t.Errorf("%v, %v", info, err)
	}
}
