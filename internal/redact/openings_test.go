package redact

import (
	"bytes"
	"encoding/json"
	"math/rand"
	"strings"
	"testing"
)

// scrubEveryPosition is Scrub without the gate: it asks every matcher at every
// byte. It is slow and it cannot miss what a matcher would find, which is what
// the gate is measured against.
func scrubEveryPosition(text string) string {
	known.RLock()
	defer known.RUnlock()
	var output strings.Builder
	last := 0
	for at := 0; at < len(text); {
		start, end, replacement, ok := scrubMatch(text, at)
		if !ok {
			at++
			continue
		}
		output.WriteString(text[last:start])
		output.WriteString(replacement)
		last, at = end, end
	}
	output.WriteString(text[last:])
	return scrubURLCredentials(scrubAssignments(output.String()))
}

// oddLiterals are registered keys that begin like nothing in the shape table.
var oddLiterals = []string{
	"#hash-first-credential-01", "::colon-first-credential", "é-accent-first-credential",
	"\xff\xfe-not-text-credential", "zz-plain-letters-credential", "\"quote-first-credential",
}

// scrubFragments are the pieces secrets and near misses are made of. It registers
// the odd literals first: a test that compares two scrubs must not have another
// test register one in between.
func scrubFragments() []string {
	for _, literal := range oddLiterals {
		Register(literal)
	}
	body := "aB3dE5gH7jK9mN1pQ3sT5vW7yZ9bC2dF4gH6"
	fragments := []string{
		" ", "\n", "\t", "=", ":", ": ", " = ", "\"", "'", "\\", ",", "-", "--", "_", ".", "é", "\u017f", "\u212a", "\xff", "\x00",
		"b", "e", "s", "x", "a", "word", "the ", "export ", body, body[:11], body[:12], body[:15], body[:16], body[:30],
		"Bearer ", "bEARER\t", "bearer", "eyJhbGciOiJIUzI1NiJ9.e30." + body, "eyJ", "ey",
		"-----BEGIN RSA PRIVATE KEY-----\n", "-----END RSA PRIVATE KEY-----", "-----BEGIN CERTIFICATE-----",
		"postgres://user:hunter2@host", "://", "@", "EXAMPLE", "MY_TOKEN", "DATABASE_PASSWORD",
	}
	for _, rule := range keyShapes.Infer {
		fragments = append(fragments, rule.Prefix, rule.Prefix+body, rule.Prefix[:len(rule.Prefix)-1])
	}
	for _, rule := range keyShapes.Deny {
		fragments = append(fragments, rule.Prefix, rule.Prefix+body)
	}
	for _, bucket := range keywordGate {
		for _, keyword := range bucket {
			fragments = append(fragments, keyword, strings.ToUpper(keyword), strings.ToUpper(keyword[:1])+keyword[1:], keyword[:1]+strings.ToUpper(keyword[1:])+"="+body)
		}
	}
	return append(fragments, oddLiterals...)
}

// The gate only decides where to look. What it lets through and what it skips
// must add up to exactly what looking everywhere finds.
func TestTheGateHidesNoMatch(t *testing.T) {
	t.Parallel()
	fragments := scrubFragments()
	random := rand.New(rand.NewSource(16))
	redacted := 0
	for range 30_000 {
		var text strings.Builder
		for range 1 + random.Intn(7) {
			text.WriteString(fragments[random.Intn(len(fragments))])
		}
		input := text.String()
		got, want := Scrub(input), scrubEveryPosition(input)
		if got != want {
			t.Fatalf("Scrub(%q)\n got %q\nwant %q", input, got, want)
		}
		if want != input {
			redacted++
		}
	}
	// A corpus with nothing to find would agree with anything.
	if redacted < 5_000 {
		t.Errorf("only %d inputs held a secret", redacted)
	}
	for _, literal := range oddLiterals {
		if out := Scrub("a" + literal + "b"); strings.Contains(out, literal) {
			t.Errorf("a registered key survived: %q", out)
		}
	}
}

// A gate that lets everything through is correct and useless.
func TestTheGateSkipsOrdinaryText(t *testing.T) {
	t.Parallel()
	text := "The parser reads one line at a time, so a trailing comma is not an error until the next row arrives."
	openings := buildOpenings()
	stops := 0
	for at := 0; at+1 < len(text); at++ {
		if openings.has(text[at], text[at+1]) {
			stops++
		}
	}
	if stops > len(text)/10 {
		t.Errorf("the gate stops %d times in %d ordinary bytes", stops, len(text))
	}
}

// scrubJSONDecodingAll is ScrubJSON with every string decoded by encoding/json,
// whatever is in it.
func scrubJSONDecodingAll(t *testing.T, data []byte) []byte {
	t.Helper()
	var out bytes.Buffer
	for rest := data; len(rest) > 0; {
		quote := bytes.IndexByte(rest, '"')
		if quote < 0 {
			out.Write(rest)
			break
		}
		out.Write(rest[:quote])
		rest = rest[quote:]
		end := 1
		for rest[end] != '"' {
			if rest[end] == '\\' {
				end++
			}
			end++
		}
		token := rest[:end+1]
		rest = rest[end+1:]
		var decoded string
		if err := json.Unmarshal(token, &decoded); err != nil {
			t.Fatal(err)
		}
		if scrubbed := Scrub(decoded); scrubbed != decoded {
			token, _ = json.Marshal(scrubbed)
		}
		out.Write(token)
	}
	return out.Bytes()
}

// A string with nothing to decode is read as it stands. That must be the same
// string encoding/json would have read, broken UTF-8 included.
func TestScrubJSONReadsPlainStringsAsTheyStand(t *testing.T) {
	t.Parallel()
	fragments := scrubFragments()
	random := rand.New(rand.NewSource(17))
	for range 10_000 {
		var text strings.Builder
		for range 1 + random.Intn(5) {
			text.WriteString(fragments[random.Intn(len(fragments))])
		}
		value, err := json.Marshal(text.String())
		if err != nil {
			t.Fatal(err)
		}
		if random.Intn(4) == 0 {
			// json.Marshal repairs UTF-8; a program that wrote its own JSON may not.
			value = append(append(value[:len(value)-1:len(value)-1], "\xffsk-or-v1-aB3dE5gH7jK9mN1pQ3sT5"...), '"')
		}
		data := []byte(`{"n": 1, "text" : ` + string(value) + `, "more":[true,"é"]}`)
		got, err := ScrubJSON(data)
		if err != nil {
			t.Fatalf("ScrubJSON(%q): %v", data, err)
		}
		if want := scrubJSONDecodingAll(t, data); !bytes.Equal(got, want) {
			t.Fatalf("ScrubJSON(%q)\n got %q\nwant %q", data, got, want)
		}
	}
}

// One token of an answer is one event, so what this does for a clean string is
// done thousands of times a turn: one copy of each string to look at and one of
// the event to return. Not parallel, because the count is the whole process's.
func TestScrubbingACleanEventDecodesNothing(t *testing.T) {
	data := []byte(`{"text":" because the parser reads one line at a time"}`)
	if allocations := testing.AllocsPerRun(200, func() { _, _ = ScrubJSON(data) }); allocations > 3 {
		t.Errorf("%.0f allocations for a clean event", allocations)
	}
}

func FuzzTheGateHidesNoMatch(f *testing.F) {
	for _, seed := range scrubFragments() {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, input string) {
		if got, want := Scrub(input), scrubEveryPosition(input); got != want {
			t.Fatalf("Scrub(%q)\n got %q\nwant %q", input, got, want)
		}
	})
}
