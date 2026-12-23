package agentcli

import (
	"regexp"
	"testing"
)

// The program reads an id without package regexp, which was 240 KB of
// it. The patterns say what the plain code has to do.
func TestAClaudeIDIsReadAsThePatternsSay(t *testing.T) {
	t.Parallel()
	modern := regexp.MustCompile(`^anthropic/claude-(fable|opus|sonnet|haiku)-([0-9][0-9.]*)$`)
	legacy := regexp.MustCompile(`^anthropic/claude-([0-9][0-9.]*)-(fable|opus|sonnet|haiku)$`)
	pieces := []string{"fable", "opus", "sonnet", "haiku", "-", "4", ".", "x", "\n", "٣"}
	for _, start := range []string{"anthropic/claude-", "", "claude-", "~anthropic/claude-", "anthropic/claude"} {
		for _, rest := range everyText(5, pieces...) {
			id := start + rest
			family, version, ok := claudeFamily(id)
			wantFamily, wantVersion, want := "", "0", false
			if m := modern.FindStringSubmatch(id); m != nil {
				wantFamily, wantVersion, want = m[1], m[2], true
			} else if m := legacy.FindStringSubmatch(id); m != nil {
				wantFamily, wantVersion, want = m[2], m[1], true
			}
			if family != wantFamily || version != parseVersion(wantVersion) || ok != want {
				t.Fatalf("claudeFamily(%q) = %q, %v, %v; want %q, %s, %v", id, family, version, ok, wantFamily, wantVersion, want)
			}
		}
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
