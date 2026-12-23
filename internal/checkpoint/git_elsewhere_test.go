package checkpoint

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

// Where .git is a file, it says where the repository is. The snapshots have to find
// its objects there: without them each session copies the whole project.
func TestSnapshotsShareTheObjectsOfARepositoryThatIsElsewhere(t *testing.T) {
	t.Parallel()
	gitOr(t, "git is required for the shadow store")
	const quiet = "git -c protocol.file.allow=always -c user.name=t -c user.email=t@example.invalid "
	for name, c := range map[string]struct {
		make   string // beside the project "main"
		copies bool   // there is nothing to share
	}{
		"a linked worktree":             {make: "git -C main worktree add --quiet ../it"},
		"one with relative paths":       {make: "git -C main worktree add --quiet ../it && echo 'gitdir: ../main/.git/worktrees/it' > it/.git"},
		"a submodule":                   {make: "git init --quiet over && cd over && " + quiet + "submodule --quiet add ../main it && mv it ../it && echo 'gitdir: ../over/.git/modules/it' > ../it/.git && git config --file .git/modules/it/config core.worktree ../../../../it"},
		"a git folder elsewhere":        {make: "git clone --quiet --separate-git-dir=\"$PWD/else where\" main it"},
		"a worktree without its parent": {make: "git -C main worktree add --quiet ../it && mv main gone", copies: true},
		"an ordinary one":               {make: "git clone --quiet main it"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			beside := t.TempDir()
			if err := os.Rename(newProject(t), filepath.Join(beside, "main")); err != nil {
				t.Fatal(err)
			}
			does(t, beside, c.make)
			project := filepath.Join(beside, "it")
			store, err := Open(t.TempDir())
			if err != nil {
				t.Fatal(err)
			}
			store.UseShadow(context.Background(), project)
			s := session{t, store, project}
			s.turn("kept.txt")
			if store.Notice() != "" {
				t.Fatalf("no snapshots: %s", store.Notice())
			}
			const one = "5626abf0f72e58d7a153368ba57db4c673c0e171" // "one\n", as it is committed
			if copied := exists(store.shadow.dir, "objects/"+one[:2]+"/"+one[2:]); copied != c.copies {
				t.Errorf("the store has a copy of what the repository has: %v, want %v", copied, c.copies)
			}
			s.takes("undo", []string{"kept.txt"}, nil)
			holds(t, project, map[string]string{"kept.txt": "one\n"})
		})
	}
}
