package shell

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// What a landing writes over can be all there is of somebody's work. So the files are
// named before that, all of them, and only when it is certain that they are written.
func TestALandingNamesItsFilesBeforeItWritesThem(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct {
		does          string
		files, others []string
	}{
		"nothing":          {"true", nil, nil},
		"three changes":    {"echo new > new.txt; echo changed > a.txt; rm sub/s.txt", []string{"a.txt", "new.txt", "sub/s.txt"}, nil},
		"a commit":         {"echo changed > a.txt; git commit -qam one; echo more >> a.txt", []string{"a.txt"}, nil},
		"another name":     {"mv sub/s.txt sub/t.txt", []string{"sub/s.txt", "sub/t.txt"}, nil},
		"permissions":      {"chmod 755 a.txt", []string{"a.txt"}, nil},
		"a strange name":   {"echo x > \"it's [odd] é\nand long.txt\"", []string{"it's [odd] é\nand long.txt"}, nil},
		"a file, a folder": {"rm a.txt; mkdir a.txt; echo x > a.txt/x", []string{"a.txt", "a.txt/x"}, nil},
		"links":            {"ln -s a.txt new; rm sub/s.txt; ln -s ../a.txt sub/s.txt", []string{"sub/s.txt"}, []string{"new"}},
		"what git ignores": {"echo x > .env; echo more > kept.log", []string{"kept.log"}, nil},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			o := newOwnTree(t)
			o.does(t, c.does)
			before, asked := filesOf(t, o.repo), 0
			var files []string
			got, err := o.iso.Land(context.Background(), o.repo, o.dir, func(names []string) error {
				asked++
				files = slices.Sorted(slices.Values(names))
				if !equalFiles(filesOf(t, o.repo), before) {
					t.Error("it is asked when the files are written")
				}
				return nil
			})
			if err != nil || !slices.Equal(files, c.files) || !slices.Equal(got.Unkept, c.others) || asked > 1 || asked == 1 && len(files) == 0 {
				t.Errorf("asked %d times for %q, others %q, %v; want %q and %q", asked, files, got.Unkept, err, c.files, c.others)
			}
		})
	}
}

// A link and a submodule have no text that could be kept.
func TestALandingNamesALinkAndASubmoduleApart(t *testing.T) {
	t.Parallel()
	o := newOwnTree(t)
	o.iso.Release(context.Background(), o.repo, o.dir)
	library, _ := testRepo(t)
	ownTree{dir: o.repo}.does(t, "git submodule --quiet add '"+library+"' lib; ln -s a.txt one; ln -s a.txt two; git add one two; git commit -qm lib -- lib .gitmodules one two")
	o.isolate(t)
	o.does(t, "git rm -q --cached lib; rmdir lib; rm one two; echo a file > two")
	got, err := o.iso.Land(context.Background(), o.repo, o.dir, func(names []string) error {
		t.Errorf("asked for %q", names)
		return nil
	})
	if want := []string{"lib", "one", "two"}; err != nil || !slices.Equal(slices.Sorted(slices.Values(got.Unkept)), want) {
		t.Errorf("others %q, %v, want %q", got.Unkept, err, want)
	}
	if read(t, filepath.Join(o.repo, "two")) != "a file\n" {
		t.Error("the work did not arrive")
	}
}

func TestALandingThatDoesNotFitNamesNoFiles(t *testing.T) {
	t.Parallel()
	o := newOwnTree(t)
	o.does(t, "echo theirs > a.txt; echo new > new.txt")
	write(t, filepath.Join(o.repo, "a.txt"), "changed meanwhile\n")
	_, err := o.iso.Land(context.Background(), o.repo, o.dir, func(names []string) error {
		t.Errorf("asked for %q", names)
		return nil
	})
	if err == nil || read(t, filepath.Join(o.repo, "new.txt")) != "<missing>" {
		t.Errorf("landed: %v", err)
	}
}

// When the old text cannot be kept the files stay as they are, and so does the work.
func TestALandingWritesNothingWhenTheFilesCannotBeKept(t *testing.T) {
	t.Parallel()
	o := newOwnTree(t)
	o.does(t, "echo theirs > a.txt; echo new > new.txt")
	before := filesOf(t, o.repo)
	full := errors.New("the disk is full")
	_, err := o.iso.Land(context.Background(), o.repo, o.dir, func([]string) error { return full })
	if !errors.Is(err, full) || !equalFiles(filesOf(t, o.repo), before) {
		t.Fatalf("%v; the person has %q, and had %q", err, filesOf(t, o.repo), before)
	}
	_, at, _ := strings.Cut(err.Error(), "the task's work is kept at ")
	patch, readErr := os.ReadFile(at)
	if readErr != nil {
		t.Fatalf("%v: %v", err, readErr)
	}
	if err := ApplyPatch(context.Background(), o.repo, patch); err != nil || read(t, filepath.Join(o.repo, "a.txt")) != "theirs\n" {
		t.Errorf("the patch that is kept: %v", err)
	}
}
