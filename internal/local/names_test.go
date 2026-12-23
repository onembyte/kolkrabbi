package local

import (
	"regexp"
	"strings"
	"testing"
)

// The program reads these without package regexp, which was 240 KB of
// it. The patterns say what the plain code has to do.
func TestNamesAreReadAsThePatternsSay(t *testing.T) {
	t.Parallel()
	card := regexp.MustCompile(`^card[0-9]+$`)
	for _, start := range []string{"card", "Card", "car", "xcard", "", "\ncard"} {
		for _, rest := range everyText(4, "0", "9", "a", "-", "/", ":", "\n", "٣", "card", "\xff") {
			if got, want := isCard(start+rest), card.MatchString(start+rest); got != want {
				t.Fatalf("isCard(%q) = %v", start+rest, got)
			}
		}
	}

	endpoint := regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,23}$`)
	for _, start := range []string{"", "x", strings.Repeat("a", 21), strings.Repeat("7-", 11)} {
		for _, rest := range everyText(4, "a", "z", "0", "9", "-", "A", "`", "{", "/", ":", "é", "\n", "\xff") {
			if got, want := ValidEndpointName(start+rest) == nil, endpoint.MatchString(start+rest); got != want {
				t.Fatalf("ValidEndpointName(%q) accepted: %v", start+rest, got)
			}
		}
	}

	release := regexp.MustCompile(`\bR([0-9]+)\b`)
	for _, text := range everyText(6, "R", "3", "0", "x", "_", " ", ",", "é", "\n") {
		want := ""
		if m := release.FindStringSubmatch(text); m != nil {
			want = m[1]
		}
		if got := l4tRelease(text); got != want {
			t.Fatalf("l4tRelease(%q) = %q, want %q", text, got, want)
		}
	}
	if got := l4tRelease("# R36 (release), REVISION: 4.3, GCID: 38968081, BOARD: generic"); got != "36" {
		t.Errorf("the release of a real file is read as %q", got)
	}
}

// everyText is each text of up to n of the pieces, in every order.
func everyText(n int, pieces ...string) []string {
	texts, last := []string{""}, []string{""}
	for range n {
		var longer []string
		for _, text := range last {
			for _, piece := range pieces {
				longer = append(longer, text+piece)
			}
		}
		texts, last = append(texts, longer...), longer
	}
	return texts
}
