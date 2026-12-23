package shell

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

func TestObjectDirIsWhereTheObjectsAre(t *testing.T) {
	t.Parallel()
	repo, _ := testRepo(t)
	linked := filepath.Join(t.TempDir(), "linked")
	if err := AddWorktree(context.Background(), repo, linked, nil); err != nil {
		t.Fatal(err)
	}
	want, err := os.Stat(filepath.Join(repo, ".git", "objects"))
	if err != nil {
		t.Fatal(err)
	}
	for _, dir := range []string{repo, linked} {
		objects, err := ObjectDir(context.Background(), dir)
		if err != nil {
			t.Fatalf("%s: %v", dir, err)
		}
		if got, err := os.Stat(objects); err != nil || !filepath.IsAbs(objects) || !os.SameFile(got, want) {
			t.Errorf("ObjectDir(%s) = %q, %v; want the objects of %s", dir, objects, err, repo)
		}
	}
	if objects, err := ObjectDir(context.Background(), t.TempDir()); err == nil {
		t.Errorf("a folder without a repository has its objects in %q", objects)
	}
}
