package shell

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// gitPlace is how git tells what it starts, a hook or an alias, which repository it is
// in, and which index the commit has that is being made. It is git's own list (git
// rev-parse --local-env-vars) without the settings that somebody gave for the run.
var gitPlace = []string{
	"GIT_ALTERNATE_OBJECT_DIRECTORIES", "GIT_COMMON_DIR", "GIT_CONFIG", "GIT_DIR", "GIT_GRAFT_FILE",
	"GIT_IMPLICIT_WORK_TREE", "GIT_INDEX_FILE", "GIT_INTERNAL_SUPER_PREFIX", "GIT_NO_REPLACE_OBJECTS",
	"GIT_OBJECT_DIRECTORY", "GIT_PREFIX", "GIT_REPLACE_REF_BASE", "GIT_SHALLOW_FILE", "GIT_WORK_TREE",
}

// withoutGitPlace leaves those out of an environment.
func withoutGitPlace(env []string) []string {
	return slices.DeleteFunc(env, func(entry string) bool {
		name, _, _ := strings.Cut(entry, "=")
		return slices.Contains(gitPlace, name)
	})
}

// inItsPlace is whether what git told kolk is about the repository that dir is in. A
// caller that names a repository in extra names all of it.
func inItsPlace(dir string, extra []string) bool {
	if slices.ContainsFunc(extra, func(entry string) bool { return strings.HasPrefix(entry, "GIT_DIR=") }) {
		return false
	}
	if dir == "" {
		return true
	}
	here, err := os.Getwd()
	if err != nil {
		return false
	}
	return os.SameFile(repositoryOf(here), repositoryOf(dir))
}

// repositoryOf is the folder of the repository, or of the worktree, that dir is in.
// Without one it is the top of the disk.
func repositoryOf(dir string) os.FileInfo {
	for {
		parent := filepath.Dir(dir)
		if _, err := os.Lstat(filepath.Join(dir, ".git")); err == nil || parent == dir {
			info, _ := os.Stat(dir)
			return info
		}
		dir = parent
	}
}
