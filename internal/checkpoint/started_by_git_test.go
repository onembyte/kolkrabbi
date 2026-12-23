package checkpoint

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

// A hook runs with the index of the commit that is being made. The snapshot of a turn
// went into that index: every file of the project was staged, those that were never
// added too, and as their content was in kolk's store, git could not make the commit.
// Not parallel: git says it in the environment.
func TestASnapshotLeavesTheCommitBeingMadeAlone(t *testing.T) {
	gitOr(t, "git is required for the shadow store")
	for name, variables := range map[string]func(project string) map[string]string{
		"a hook": func(string) map[string]string { return map[string]string{"GIT_INDEX_FILE": ".git/index"} },
		"a hook of commit --all": func(project string) map[string]string {
			return map[string]string{"GIT_INDEX_FILE": filepath.Join(project, ".git", "index"), "GIT_DIR": filepath.Join(project, ".git")}
		},
		"a hook of a push": func(project string) map[string]string {
			return map[string]string{"GIT_OBJECT_DIRECTORY": filepath.Join(project, "objects"), "GIT_ALTERNATE_OBJECT_DIRECTORIES": filepath.Join(project, ".git", "objects")}
		},
		"settings elsewhere": func(project string) map[string]string {
			return map[string]string{"GIT_CONFIG": filepath.Join(project, "settings")}
		},
	} {
		t.Run(name, func(t *testing.T) {
			project := newProject(t)
			write := func(file, text string) {
				t.Helper()
				if err := os.WriteFile(filepath.Join(project, file), []byte(text), 0o600); err != nil {
					t.Fatal(err)
				}
			}
			write("staged.txt", "staged\n")
			gitOut(t, project, "add", "staged.txt")
			write("secret.txt", "never added\n")
			before := gitOut(t, project, "status", "--porcelain")
			t.Run("run", func(t *testing.T) {
				t.Chdir(project)
				for variable, value := range variables(project) {
					t.Setenv(variable, value)
				}
				ctx := context.Background()
				// In the same repository as the project, as for one that is a whole home.
				shadow, err := OpenShadow(ctx, filepath.Join(project, ".git", "kolk"), project)
				if err != nil {
					t.Fatal(err)
				}
				first, err := shadow.Snapshot(ctx, 1)
				if err != nil {
					t.Fatal(err)
				}
				write("kept.txt", "two\n")
				second, err := shadow.Snapshot(ctx, 2)
				if err != nil {
					t.Fatal(err)
				}
				changed, err := shadow.between(ctx, []string{first, second})
				if err != nil || len(changed) != 1 || len(changed[0]) != 1 {
					t.Errorf("between the snapshots: %v, %v", changed, err)
				}
				write("kept.txt", "one\n")
			})
			if now := gitOut(t, project, "status", "--porcelain"); now != before {
				t.Errorf("the person's status was %q and is %q", before, now)
			}
			if _, err := os.Stat(filepath.Join(project, "objects")); err == nil {
				t.Error("the store was made in the project")
			}
		})
	}
}
