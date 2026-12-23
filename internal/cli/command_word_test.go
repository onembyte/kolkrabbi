package cli

import (
	"regexp"
	"testing"
)

// The program reads a command without package regexp, which was 240 KB of
// it. The pattern says what the plain code has to do.
func TestACommandWordIsReadAsThePatternSays(t *testing.T) {
	t.Parallel()
	word := regexp.MustCompile(`^[a-zA-Z][a-zA-Z0-9-]*$`)
	texts, last := []string{""}, []string{""}
	for range 4 {
		var longer []string
		for _, text := range last {
			for _, piece := range []string{"a", "z", "A", "Z", "0", "9", "-", "_", ".", "/", ":", "@", "[", "`", "{", "é", "\xff"} {
				longer = append(longer, text+piece)
			}
		}
		texts, last = append(texts, longer...), longer
	}
	for _, text := range texts {
		if got, want := isCommandWord(text), word.MatchString(text); got != want {
			t.Fatalf("isCommandWord(%q) = %v", text, got)
		}
	}
}
