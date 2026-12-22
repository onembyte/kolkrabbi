package cli

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

// A message that tells a person what to run names something they can run. Most
// commands moved into the session in 2026-09, and what was said about them stayed
// behind: `kolk key` for `/key`, in the messages about a key that cannot be read.
func TestEveryCommandAMessageNamesExists(t *testing.T) {
	t.Parallel()
	inSession := map[string]bool{}
	for _, row := range slashCommandTable {
		inSession[row.name] = true
	}
	outside := regexp.MustCompile(`\bkolk ([a-z][a-z-]*)`)
	inside := regexp.MustCompile("(?:`|usage: |run )/([a-z][a-z-]*)")
	messages := 0
	err := filepath.WalkDir(filepath.Join("..", ".."), func(path string, entry fs.DirEntry, err error) error {
		switch {
		case err != nil:
			return err
		case entry.IsDir() && (strings.HasPrefix(entry.Name(), ".git") || entry.Name() == "testdata" || entry.Name() == "dist"):
			return filepath.SkipDir
		case entry.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go"):
			return nil
		}
		files := token.NewFileSet()
		file, err := parser.ParseFile(files, path, nil, parser.SkipObjectResolution)
		if err != nil {
			return err
		}
		ast.Inspect(file, func(node ast.Node) bool {
			literal, ok := node.(*ast.BasicLit)
			if !ok || literal.Kind != token.STRING {
				return true
			}
			text, err := strconv.Unquote(literal.Value)
			if err != nil {
				t.Errorf("%s: %v", files.Position(literal.Pos()), err)
			}
			for _, name := range outside.FindAllStringSubmatch(text, -1) {
				messages++
				// Any other word after kolk is a sentence about it.
				if inSession[name[1]] && lookupCommand(name[1]) == nil {
					t.Errorf("%s: `kolk %s` is /%s now: %q", files.Position(literal.Pos()), name[1], name[1], text)
				}
			}
			for _, name := range inside.FindAllStringSubmatch(text, -1) {
				messages++
				if !inSession[name[1]] {
					t.Errorf("%s: there is no /%s: %q", files.Position(literal.Pos()), name[1], text)
				}
			}
			return true
		})
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if messages < 100 {
		t.Errorf("only %d mentions of a command were looked at; the pattern no longer finds them", messages)
	}
}
