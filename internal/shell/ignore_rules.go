package shell

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
)

// IgnoreRules are what the person has git ignore in the project at dir, beside what its
// .gitignore files name: their rules for all projects, and after them those for this one,
// which count more. A file that is not there has none, and neither has one that cannot
// be read.
func IgnoreRules(ctx context.Context, dir string) []byte {
	var rules []byte
	for _, path := range []string{excludesFile(ctx, dir), excludeOf(ctx, dir)} {
		if text, err := os.ReadFile(path); err == nil {
			rules = append(append(rules, bytes.TrimPrefix(text, []byte("\ufeff"))...), '\n')
		}
	}
	return rules
}

// excludesFile is the file with the rules for all projects. Git has a place for it when
// the person has set none.
func excludesFile(ctx context.Context, dir string) string {
	usual := "~/.config/git/ignore"
	if config := os.Getenv("XDG_CONFIG_HOME"); config != "" {
		usual = config + "/git/ignore"
	}
	out, _ := git(ctx, dir, nil, nil, "config", "--type=path", "--default", usual, "--get", "core.excludesFile")
	path := strings.TrimSuffix(string(out), "\n")
	if path != "" && !filepath.IsAbs(path) {
		path = filepath.Join(dir, path)
	}
	return path
}

func excludeOf(ctx context.Context, dir string) string {
	path, _ := gitPath(ctx, dir, "info/exclude")
	return path
}
