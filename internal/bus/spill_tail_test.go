package bus

import (
	"crypto/sha256"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/onembyte/kolkrabbi/protocol"
)

// The O7 tail scan, per docs/spill-index-design.md with the owner's accepted
// recommendation: open hashes the whole file against the index's digests
// (26 ms at the cap) and decodes only the retained window, falling back to
// the full decode whenever the index is absent or disagrees; replay seeks to
// the cursor through the index and verifies every served frame's digest and
// session. The tests that assert failures are the design's boundary: whatever
// is not verified is refused, never silently served or skipped.

// attestSpillRecord rewrites record i's digest to match the bytes currently in
// the spill file, the way a colluding writer of both files would. It is the
// probe for what the fast path trusts: the design scopes collusion out (the
// sessions directory is 0600 and whoever can rewrite it can rewrite the
// journal), and these tests document exactly where that boundary sits.
func attestSpillRecord(t *testing.T, idxPath, spillPath string, i int) {
	t.Helper()
	records := parseSpillIndex(t, idxPath, testSession)
	raw, err := os.ReadFile(spillPath)
	if err != nil {
		t.Fatal(err)
	}
	if int(records[i].offset+uint64(records[i].length)) > len(raw) {
		t.Fatalf("record %d outruns the %d-byte file", i, len(raw))
	}
	frame := raw[records[i].offset : records[i].offset+uint64(records[i].length)]
	digest := sha256.Sum256(frame)

	index, err := os.ReadFile(idxPath)
	if err != nil {
		t.Fatal(err)
	}
	base := 7 + len(testSession) + i*52
	copy(index[base+20:base+52], digest[:])
	if err := os.WriteFile(idxPath, index, 0o600); err != nil {
		t.Fatal(err)
	}
}

// A prefix the index proves wrong still refuses the open: the digest check
// fails, the fallback decodes, the decode fails. Today's guarantee, kept.
func TestSpillOpenRefusesAPrefixTheIndexProvesWrong(t *testing.T) {
	t.Parallel()
	spillPath := filepath.Join(t.TempDir(), "events.ndjson")
	b, err := New(testSession, Options{MaxEvents: 4, SpillPath: spillPath, Clock: fixedClock()})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	for i := 0; i < 10; i++ {
		publishText(t, b, "message")
	}
	if err := b.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}

	raw, err := os.ReadFile(spillPath)
	if err != nil {
		t.Fatal(err)
	}
	records := parseSpillIndex(t, spillIndexPath(spillPath), testSession)
	first := int(records[0].length)
	copy(raw[2:12], []byte("}}}}}}}}}}"))
	if _, err := protocol.Decode(raw[:first-1]); err == nil {
		t.Fatal("the corrupted first frame still decodes, so the test broke itself")
	}
	if err := os.WriteFile(spillPath, raw, 0o600); err != nil {
		t.Fatal(err)
	}
	// The index still attests the original bytes, so the corruption is proven
	// wrong, not believed.
	if _, err := New(testSession, Options{MaxEvents: 4, SpillPath: spillPath, Clock: fixedClock()}); err == nil {
		t.Fatal("a proven-wrong prefix opened as if nothing was wrong")
	}
}

// The fast path itself: with the index trusted and the whole file digest-
// checked, open decodes only the window and never parses the prefix — this is
// the leaf's payoff. The probe is the collusion case the design scopes out: a
// prefix frame corrupted beyond JSON and re-attested to the index. Open takes
// the fast path and succeeds where the full decode would have refused; the
// corrupted frame is still never served, because replay decodes what it
// delivers.
func TestSpillOpenSkipsThePrefixDecodeBehindATrustedIndex(t *testing.T) {
	t.Parallel()
	const (
		prefixFrames = 40
		window       = 4
	)
	spillPath := filepath.Join(t.TempDir(), "events.ndjson")
	b, err := New(testSession, Options{MaxEvents: window, SpillPath: spillPath, Clock: fixedClock()})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	for i := 0; i < prefixFrames+window; i++ {
		publishText(t, b, "message")
	}
	if err := b.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}

	raw, err := os.ReadFile(spillPath)
	if err != nil {
		t.Fatal(err)
	}
	records := parseSpillIndex(t, spillIndexPath(spillPath), testSession)
	first := int(records[0].length)
	copy(raw[2:12], []byte("}}}}}}}}}}"))
	if _, err := protocol.Decode(raw[:first-1]); err == nil {
		t.Fatal("the corrupted first frame still decodes, so the test broke itself")
	}
	if err := os.WriteFile(spillPath, raw, 0o600); err != nil {
		t.Fatal(err)
	}
	attestSpillRecord(t, spillIndexPath(spillPath), spillPath, 0)

	// The open succeeds — the prefix is digest-checked, not decoded — and the
	// session continues from the end of the file.
	resumed, err := New(testSession, Options{MaxEvents: window, SpillPath: spillPath, Clock: fixedClock()})
	if err != nil {
		t.Fatalf("open with a trusted index refused: %v", err)
	}
	defer resumed.Close()
	if next := publishText(t, resumed, "after"); next.Seq != prefixFrames+window+1 {
		t.Fatalf("sequence after the fast open = %d, want %d", next.Seq, prefixFrames+window+1)
	}

	// The replay past the cursor is served whole — including the evicted
	// frame 40, which only the disk path can produce — and the live frame
	// follows it without a hole.
	sub, err := resumed.Subscribe(prefixFrames - 1)
	if err != nil {
		t.Fatalf("Subscribe(%d): %v", prefixFrames-1, err)
	}
	assertSequences(t, sub.Replay(), prefixFrames, prefixFrames+1, prefixFrames+2, prefixFrames+3, prefixFrames+4, prefixFrames+window+1)

	// The corrupted prefix frame is still refused where it would be decoded:
	// even a colluding index cannot make replay deliver a broken frame.
	if _, err := resumed.Subscribe(0); err == nil {
		t.Fatal("a replay served the prefix including a frame that cannot decode")
	}
}

// Every served frame is digest-verified: a frame edited after the index was
// built — bitrot or tampering, the hash cannot tell — is refused loudly, not
// silently delivered. Today's replay serves whatever decodes.
func TestSpillReplayVerifiesEveryServedFrame(t *testing.T) {
	t.Parallel()
	spillPath := filepath.Join(t.TempDir(), "events.ndjson")
	b, err := New(testSession, Options{MaxEvents: 1, SpillPath: spillPath, Clock: fixedClock()})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	for i := 0; i < 6; i++ {
		publishText(t, b, "message")
	}
	if err := b.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}

	resumed, err := New(testSession, Options{MaxEvents: 1, SpillPath: spillPath, Clock: fixedClock()})
	if err != nil {
		t.Fatalf("reopen: %v", err)
	}
	defer resumed.Close()

	// Edit a served frame in place after the index was built: same length,
	// still valid JSON, so only the digest can catch it. The first occurrence
	// of the payload sits in the first frame, which this replay serves.
	raw, err := os.ReadFile(spillPath)
	if err != nil {
		t.Fatal(err)
	}
	edited := strings.Replace(string(raw), `"message"`, `"me55age"`, 1)
	if len(edited) != len(raw) {
		t.Fatalf("the edit changed the file length: %d vs %d", len(edited), len(raw))
	}
	if err := os.WriteFile(spillPath, []byte(edited), 0o600); err != nil {
		t.Fatal(err)
	}

	if _, err := resumed.Subscribe(0); err == nil {
		t.Fatal("a replay served an edited frame without noticing")
	}
}

// A frame from another session is refused even when its digest is made to
// match: the session check is per served frame, so a swapped journal cannot
// be delivered under this session's name.
func TestSpillReplayRefusesCrossSessionFramesEvenWithMatchingDigests(t *testing.T) {
	t.Parallel()
	const other = "s_01JQZK9XW80000000000000001"
	if !canonicalSessionID(other) {
		t.Fatal("the foreign session fixture is not a canonical session id")
	}
	spillPath := filepath.Join(t.TempDir(), "events.ndjson")
	b, err := New(testSession, Options{MaxEvents: 2, SpillPath: spillPath, Clock: fixedClock()})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	for i := 0; i < 5; i++ {
		publishText(t, b, "message")
	}
	if err := b.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}

	resumed, err := New(testSession, Options{MaxEvents: 2, SpillPath: spillPath, Clock: fixedClock()})
	if err != nil {
		t.Fatalf("reopen: %v", err)
	}
	defer resumed.Close()

	// Swap the session id inside frame 2 — the first frame this replay
	// serves — same length, and attest it, so only the per-frame session
	// check can catch it. Frame 2 sits in the prefix, so the open itself
	// stays clean.
	raw, err := os.ReadFile(spillPath)
	if err != nil {
		t.Fatal(err)
	}
	records := parseSpillIndex(t, spillIndexPath(spillPath), testSession)
	frame := raw[records[1].offset : records[1].offset+uint64(records[1].length)]
	swapped := strings.Replace(string(frame), testSession, other, 1)
	if len(swapped) != len(frame) {
		t.Fatalf("the swap changed the frame length: %d vs %d", len(swapped), len(frame))
	}
	if !strings.Contains(swapped, other) {
		t.Fatal("frame 2 carries no session id to swap, so the test broke itself")
	}
	copy(raw[records[1].offset:], swapped)
	if err := os.WriteFile(spillPath, raw, 0o600); err != nil {
		t.Fatal(err)
	}
	attestSpillRecord(t, spillIndexPath(spillPath), spillPath, 1)

	if _, err := resumed.Subscribe(1); err == nil {
		t.Fatal("a replay delivered another session's frame under this session's name")
	}
}

// The fast open and the full-decode fallback recover the same session state:
// the sequence continues, the whole history replays, and the index the
// fallback rebuilds agrees with the file. A resume through either path is the
// same resume.
func TestSpillReopenRebuildsStateFromTheIndexIdentically(t *testing.T) {
	t.Parallel()
	const total = 30
	spillPath := filepath.Join(t.TempDir(), "events.ndjson")
	b, err := New(testSession, Options{MaxEvents: 4, SpillPath: spillPath, Clock: fixedClock()})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	for i := 0; i < total; i++ {
		publishText(t, b, "message")
	}
	if err := b.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}

	fast, err := New(testSession, Options{MaxEvents: 4, SpillPath: spillPath, Clock: fixedClock()})
	if err != nil {
		t.Fatalf("fast reopen: %v", err)
	}
	if next := publishText(t, fast, "fast"); next.Seq != total+1 {
		t.Fatalf("sequence after the fast open = %d, want %d", next.Seq, total+1)
	}
	sub, err := fast.Subscribe(0)
	if err != nil {
		t.Fatalf("Subscribe(0) after the fast open: %v", err)
	}
	var want []uint64
	for i := 1; i <= total+1; i++ {
		want = append(want, uint64(i))
	}
	assertSequences(t, sub.Replay(), want...)
	if err := fast.Close(); err != nil {
		t.Fatal(err)
	}

	// The same resume without a usable index: the full decode recovers the
	// same state and rebuilds the index.
	if err := os.Remove(spillIndexPath(spillPath)); err != nil {
		t.Fatal(err)
	}
	slow, err := New(testSession, Options{MaxEvents: 4, SpillPath: spillPath, Clock: fixedClock()})
	if err != nil {
		t.Fatalf("fallback reopen: %v", err)
	}
	if next := publishText(t, slow, "slow"); next.Seq != total+2 {
		t.Fatalf("sequence after the fallback open = %d, want %d", next.Seq, total+2)
	}
	sub, err = slow.Subscribe(0)
	if err != nil {
		t.Fatalf("Subscribe(0) after the fallback open: %v", err)
	}
	want = append(want, total+2)
	assertSequences(t, sub.Replay(), want...)
	if err := slow.Close(); err != nil {
		t.Fatal(err)
	}
	assertIndexAgreesWithTheFile(t, spillIndexPath(spillPath), spillPath, testSession)
}

// Cursor expiry survives the flip: a cursor older than the rotated file is
// refused — never answered with a replay that silently skips the hole —
// through the index path exactly as through the full decode.
func TestSpillReplayExpiresCursorsOlderThanTheRotatedFile(t *testing.T) {
	t.Parallel()
	const (
		window   = 4
		capBytes = 4 << 10
		total    = 300
	)
	spillPath := filepath.Join(t.TempDir(), "events.ndjson")
	b, err := New(testSession, Options{
		MaxEvents:     window,
		MaxSpillBytes: capBytes,
		SpillPath:     spillPath,
		Clock:         fixedClock(),
	})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	for i := 0; i < total; i++ {
		publishText(t, b, "message")
	}
	if err := b.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
	onDisk := readSpill(t, spillPath)
	oldest := onDisk[0].Seq

	resumed, err := New(testSession, Options{
		MaxEvents:     window,
		MaxSpillBytes: capBytes,
		SpillPath:     spillPath,
		Clock:         fixedClock(),
	})
	if err != nil {
		t.Fatalf("reopen after rotation: %v", err)
	}
	defer resumed.Close()

	if _, err := resumed.Subscribe(oldest - 2); !errors.Is(err, ErrCursorExpired) {
		t.Fatalf("Subscribe(%d) error = %v, want ErrCursorExpired", oldest-2, err)
	}
	sub, err := resumed.Subscribe(oldest - 1)
	if err != nil {
		t.Fatalf("Subscribe(%d): %v", oldest-1, err)
	}
	replay := sub.Replay()
	if len(replay) != len(onDisk) || replay[0].Seq != oldest || replay[len(replay)-1].Seq != total {
		t.Fatalf("replay from %d = %d events %d..%d, want %d events %d..%d",
			oldest-1, len(replay), replay[0].Seq, replay[len(replay)-1].Seq, len(onDisk), oldest, total)
	}
}
