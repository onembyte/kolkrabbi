package checkpoint

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// An undo writes some files itself: one that it has a copy of, and one that both the turn
// and the person changed. Their names can be as long as a name can be.
func TestAnUndoWritesFilesWithTheLongestNames(t *testing.T) {
	t.Parallel()
	gitOr(t, "git is required for the shadow store")
	long := strings.Repeat("n", 250)
	for _, command := range everyRewind {
		t.Run(command, func(t *testing.T) {
			t.Parallel()
			store, project := freshProject(t)
			both, ignored, deleted := "a"+long+".txt", "b"+long+".env", "c"+long+".txt"
			put(t, project, ".gitignore", "*.env\n")
			put(t, project, both, nine)
			put(t, project, ignored, "key\n")
			put(t, project, deleted, "text\n")
			store.BeginTurn(context.Background())
			if err := store.Record(context.Background(), "write_file", filepath.Join(project, ignored)); err != nil {
				t.Fatal(err)
			}
			put(t, project, ignored, "by kolk\n")
			put(t, project, both, with(nine, "2", "kolk"))
			if err := os.Remove(filepath.Join(project, deleted)); err != nil {
				t.Fatal(err)
			}
			store.EndTurn(context.Background())
			put(t, project, both, with(nine, "2", "kolk", "8", "MINE"))

			take, all := store.UndoLastTurn, strings.HasSuffix(command, " all")
			if strings.HasPrefix(command, "rewind") {
				take = store.RewindLastTurn
			}
			restored, parted, kept, err := take(context.Background(), all)
			if err != nil || len(kept) > 0 {
				t.Fatalf("%v, kept %v", err, kept)
			}
			back := with(nine, "8", "MINE")
			if all {
				back = nine
			}
			holds(t, project, map[string]string{both: back, ignored: "key\n", deleted: "text\n"})
			if done := slices.Sorted(slices.Values(append(restored, parted...))); !slices.Equal(done, []string{both, ignored, deleted}) {
				t.Errorf("it says %q", done)
			}
		})
	}
}
