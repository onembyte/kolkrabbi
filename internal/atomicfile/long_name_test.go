package atomicfile

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"unicode/utf8"
)

// longNames are as long as a system takes: 255 bytes, or not quite where a letter is more
// than one.
var longNames = []string{
	strings.Repeat("n", 251) + ".txt",
	strings.Repeat("é", 125) + ".txt",
	strings.Repeat("語", 83) + ".txt",
	"a" + strings.Repeat("語", 83) + ".txt",
	"ab" + strings.Repeat("語", 82) + ".txt",
	"." + strings.Repeat("n.", 125),
}

// A file can have the longest name there is. The one that is written first and then takes
// its name has that as well, and something more.
func TestAFileWithTheLongestNameIsWritten(t *testing.T) {
	t.Parallel()
	for _, name := range longNames {
		for how, write := range map[string]func(root, path string, data []byte) error{
			"Write":        func(_, path string, data []byte) error { return Write(path, data, 0o600) },
			"WriteBeneath": func(root, path string, data []byte) error { return WriteBeneath(root, path, data, 0o600) },
		} {
			root := realTemp(t)
			path := filepath.Join(root, name)
			for _, text := range []string{"one", "two"} {
				if err := write(root, path, []byte(text)); err != nil {
					t.Fatalf("%s of %d bytes: %v", how, len(name), err)
				}
				if got, err := os.ReadFile(path); err != nil || string(got) != text {
					t.Errorf("%s: %q, %v", how, got, err)
				}
			}
			if entries, err := os.ReadDir(root); err != nil || len(entries) != 1 {
				t.Errorf("%s leaves %v, %v", how, entries, err)
			}
		}
	}
}

// What is left after a crash says whose it is, and some systems take no name that is cut
// inside a letter.
func TestATemporaryNameBeginsAsTheFileDoes(t *testing.T) {
	t.Parallel()
	for name, want := range map[string]string{
		"a.txt":                 "a.txt",
		strings.Repeat("n", 64): strings.Repeat("n", 64),
		longNames[0]:            strings.Repeat("n", 64),
		longNames[1]:            strings.Repeat("é", 32),
		longNames[2]:            strings.Repeat("語", 21),
		longNames[3]:            "a" + strings.Repeat("語", 21),
		longNames[4]:            "ab" + strings.Repeat("語", 20),
	} {
		if got := beginning(filepath.Join("folder", name)); got != want || !utf8.ValidString(got) {
			t.Errorf("%q, want %q", got, want)
		}
	}
}
