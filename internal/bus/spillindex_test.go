package bus

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/onembyte/kolkrabbi/protocol"
)

// The O7 frame index, per docs/spill-index-design.md: the spill file stays the
// single source of truth and the index is a disposable, self-validating cache
// beside it. These tests parse the index format straight from the design
// document — not through the production code — so a production bug has to
// break a real assertion to pass them. Every behavior they pin is one the
// current implementation lacks, so they fail before the index exists.

// parseSpillIndex reads an index file and returns its records, rejecting
// anything the design does not allow: wrong magic, wrong version, a session
// other than the one named, or a torn tail record.
func parseSpillIndex(t *testing.T, path, session string) []spillIndexRecord {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read index: %v", err)
	}
	if len(raw) < 7 || !bytes.Equal(raw[:4], []byte("KSPX")) {
		t.Fatalf("index at %s does not start with the KSPX magic: %q", path, raw[:min(len(raw), 8)])
	}
	if raw[4] != 1 {
		t.Fatalf("index version = %d, want 1", raw[4])
	}
	sessionLen := int(binary.LittleEndian.Uint16(raw[5:7]))
	if sessionLen < 0 || 7+sessionLen > len(raw) {
		t.Fatalf("index session length %d does not fit the file", sessionLen)
	}
	if string(raw[7:7+sessionLen]) != session {
		t.Fatalf("index session = %q, want %q", raw[7:7+sessionLen], session)
	}
	body := raw[7+sessionLen:]
	const record = 52
	if len(body)%record != 0 {
		t.Fatalf("index holds %d bytes after the header, want a whole number of %d-byte records", len(body), record)
	}
	records := make([]spillIndexRecord, 0, len(body)/record)
	for len(body) >= record {
		entry := spillIndexRecord{
			seq:    binary.LittleEndian.Uint64(body[0:8]),
			offset: binary.LittleEndian.Uint64(body[8:16]),
			length: binary.LittleEndian.Uint32(body[16:20]),
		}
		copy(entry.digest[:], body[20:52])
		records = append(records, entry)
		body = body[record:]
	}
	return records
}

// assertIndexAgreesWithTheFile is the never-lies invariant: every record must
// describe the frame bytes actually at its offset, and the records must cover
// the file exactly, in order, with nothing missing and nothing extra.
func assertIndexAgreesWithTheFile(t *testing.T, indexPath, spillPath, session string) []spillIndexRecord {
	t.Helper()
	records := parseSpillIndex(t, indexPath, session)
	raw, err := os.ReadFile(spillPath)
	if err != nil {
		t.Fatalf("read spill: %v", err)
	}
	var offset uint64
	for i, entry := range records {
		if entry.offset != offset {
			t.Fatalf("record[%d] offset = %d, want %d: records must chain with no gaps", i, entry.offset, offset)
		}
		if uint64(entry.length) > uint64(len(raw))-offset {
			t.Fatalf("record[%d] claims %d bytes at offset %d, past the %d-byte file", i, entry.length, offset, len(raw))
		}
		frame := raw[offset : offset+uint64(entry.length)]
		if frame[entry.length-1] != '\n' {
			t.Fatalf("record[%d] frame does not end with LF", i)
		}
		digest := sha256.Sum256(frame)
		if digest != entry.digest {
			t.Fatalf("record[%d] digest does not match the bytes at its offset", i)
		}
		envelope, err := protocol.Decode(frame[:len(frame)-1])
		if err != nil {
			t.Fatalf("record[%d] frame does not decode: %v", i, err)
		}
		if envelope.Seq != entry.seq {
			t.Fatalf("record[%d] seq = %d, want the frame's %d", i, entry.seq, envelope.Seq)
		}
		if i > 0 && entry.seq != records[i-1].seq+1 {
			t.Fatalf("record[%d] seq = %d, want %d: sequences must advance by one", i, entry.seq, records[i-1].seq+1)
		}
		offset += uint64(entry.length)
	}
	if offset != uint64(len(raw)) {
		t.Fatalf("records cover %d of the %d-byte file: the index must cover the file exactly", offset, len(raw))
	}
	return records
}

// The writer maintains the index while the session runs, and a reopen finds it
// complete and agreeing with the file — never ahead of it, never behind.
func TestSpillIndexIsMaintainedAcrossReopen(t *testing.T) {
	t.Parallel()
	spillPath := filepath.Join(t.TempDir(), "events.ndjson")

	b, err := New(testSession, Options{SpillPath: spillPath, Clock: fixedClock()})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	publishText(t, b, "one")
	publishText(t, b, "two")
	if err := b.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
	assertIndexAgreesWithTheFile(t, spillIndexPath(spillPath), spillPath, testSession)

	// Reopen, publish more, close: the index has grown with the file.
	resumed, err := New(testSession, Options{SpillPath: spillPath, Clock: fixedClock()})
	if err != nil {
		t.Fatalf("reopen: %v", err)
	}
	publishText(t, resumed, "three")
	publishText(t, resumed, "four")
	publishText(t, resumed, "five")
	if err := resumed.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
	records := assertIndexAgreesWithTheFile(t, spillIndexPath(spillPath), spillPath, testSession)
	if len(records) != 5 {
		t.Fatalf("index holds %d records after 5 frames, want 5", len(records))
	}

	// A third open over an already complete and valid index rewrites nothing:
	// the mtime the previous close left must survive untouched.
	stale := time.Now().Add(-2 * time.Hour)
	if err := os.Chtimes(spillIndexPath(spillPath), stale, stale); err != nil {
		t.Fatal(err)
	}
	again, err := New(testSession, Options{SpillPath: spillPath, Clock: fixedClock()})
	if err != nil {
		t.Fatalf("reopen: %v", err)
	}
	if err := again.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
	info, err := os.Stat(spillIndexPath(spillPath))
	if err != nil {
		t.Fatal(err)
	}
	if !info.ModTime().Equal(stale) {
		t.Fatalf("a valid complete index was rewritten: mtime %v, want %v", info.ModTime(), stale)
	}
}

// A crash can tear the index's tail or lose it whole. Open still answers from
// the file — the current behavior — and leaves an index that agrees with it.
func TestSpillReopenRebuildsAMissingTornOrGarbageIndex(t *testing.T) {
	t.Parallel()
	build := func(t *testing.T) string {
		t.Helper()
		spillPath := filepath.Join(t.TempDir(), "events.ndjson")
		b, err := New(testSession, Options{SpillPath: spillPath, Clock: fixedClock()})
		if err != nil {
			t.Fatalf("New: %v", err)
		}
		for i := 0; i < 6; i++ {
			publishText(t, b, "message")
		}
		if err := b.Close(); err != nil {
			t.Fatalf("Close: %v", err)
		}
		assertIndexAgreesWithTheFile(t, spillIndexPath(spillPath), spillPath, testSession)
		return spillPath
	}

	t.Run("absent", func(t *testing.T) {
		spillPath := build(t)
		if err := os.Remove(spillIndexPath(spillPath)); err != nil {
			t.Fatal(err)
		}
		b, err := New(testSession, Options{SpillPath: spillPath, Clock: fixedClock()})
		if err != nil {
			t.Fatalf("reopen without an index: %v", err)
		}
		if err := b.Close(); err != nil {
			t.Fatal(err)
		}
		assertIndexAgreesWithTheFile(t, spillIndexPath(spillPath), spillPath, testSession)
	})

	t.Run("torn tail", func(t *testing.T) {
		spillPath := build(t)
		if err := os.Truncate(spillIndexPath(spillPath), 7+28+2*52+20); err != nil {
			t.Fatal(err)
		}
		b, err := New(testSession, Options{SpillPath: spillPath, Clock: fixedClock()})
		if err != nil {
			t.Fatalf("reopen over a torn index: %v", err)
		}
		if err := b.Close(); err != nil {
			t.Fatal(err)
		}
		assertIndexAgreesWithTheFile(t, spillIndexPath(spillPath), spillPath, testSession)
	})

	t.Run("garbage", func(t *testing.T) {
		spillPath := build(t)
		if err := os.WriteFile(spillIndexPath(spillPath), []byte("not an index at all"), 0o600); err != nil {
			t.Fatal(err)
		}
		b, err := New(testSession, Options{SpillPath: spillPath, Clock: fixedClock()})
		if err != nil {
			t.Fatalf("reopen over garbage: %v", err)
		}
		if err := b.Close(); err != nil {
			t.Fatal(err)
		}
		assertIndexAgreesWithTheFile(t, spillIndexPath(spillPath), spillPath, testSession)
	})

	t.Run("foreign session", func(t *testing.T) {
		spillPath := build(t)
		header := []byte("KSPX")
		header = append(header, 1)
		var sessionLen [2]byte
		binary.LittleEndian.PutUint16(sessionLen[:], uint16(len("s_01JQZK9XW80000000000000001")))
		header = append(header, sessionLen[:]...)
		header = append(header, "s_01JQZK9XW80000000000000001"...)
		if err := os.WriteFile(spillIndexPath(spillPath), header, 0o600); err != nil {
			t.Fatal(err)
		}
		b, err := New(testSession, Options{SpillPath: spillPath, Clock: fixedClock()})
		if err != nil {
			t.Fatalf("reopen over a foreign index: %v", err)
		}
		if err := b.Close(); err != nil {
			t.Fatal(err)
		}
		assertIndexAgreesWithTheFile(t, spillIndexPath(spillPath), spillPath, testSession)
	})
}

// The index may lag the file — a crash can lose buffered records that cover
// frames already on the platter. Open must extend it from the decode, never
// refuse, and never leave it behind.
func TestSpillIndexLaggingIsExtendedFromTheDecodedFrames(t *testing.T) {
	t.Parallel()
	spillPath := filepath.Join(t.TempDir(), "events.ndjson")
	b, err := New(testSession, Options{SpillPath: spillPath, Clock: fixedClock()})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	for i := 0; i < 5; i++ {
		publishText(t, b, "message")
	}
	if err := b.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}

	// Simulate the crash: the last two records never reached the index.
	if err := os.Truncate(spillIndexPath(spillPath), 7+28+3*52); err != nil {
		t.Fatal(err)
	}

	resumed, err := New(testSession, Options{SpillPath: spillPath, Clock: fixedClock()})
	if err != nil {
		t.Fatalf("reopen over a lagging index: %v", err)
	}
	publishText(t, resumed, "after the crash")
	if err := resumed.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
	records := assertIndexAgreesWithTheFile(t, spillIndexPath(spillPath), spillPath, testSession)
	if len(records) != 6 {
		t.Fatalf("index holds %d records, want 6", len(records))
	}
}

// Whatever disagrees with the file loses: a tampered record, or a covered
// frame edited in place, means the index is rebuilt from the decoded truth.
// The bus itself opens exactly as it does today.
func TestSpillIndexNeverSurvivesDisagreeingWithTheFile(t *testing.T) {
	t.Parallel()
	t.Run("tampered record", func(t *testing.T) {
		spillPath := filepath.Join(t.TempDir(), "events.ndjson")
		b, err := New(testSession, Options{SpillPath: spillPath, Clock: fixedClock()})
		if err != nil {
			t.Fatalf("New: %v", err)
		}
		for i := 0; i < 4; i++ {
			publishText(t, b, "message")
		}
		if err := b.Close(); err != nil {
			t.Fatalf("Close: %v", err)
		}
		raw, err := os.ReadFile(spillIndexPath(spillPath))
		if err != nil {
			t.Fatal(err)
		}
		raw[len(raw)-1] ^= 0xFF
		if err := os.WriteFile(spillIndexPath(spillPath), raw, 0o600); err != nil {
			t.Fatal(err)
		}

		resumed, err := New(testSession, Options{SpillPath: spillPath, Clock: fixedClock()})
		if err != nil {
			t.Fatalf("reopen over a tampered index: %v", err)
		}
		if err := resumed.Close(); err != nil {
			t.Fatal(err)
		}
		assertIndexAgreesWithTheFile(t, spillIndexPath(spillPath), spillPath, testSession)
	})

	t.Run("edited frame", func(t *testing.T) {
		spillPath := filepath.Join(t.TempDir(), "events.ndjson")
		b, err := New(testSession, Options{SpillPath: spillPath, Clock: fixedClock()})
		if err != nil {
			t.Fatalf("New: %v", err)
		}
		publishText(t, b, "message")
		if err := b.Close(); err != nil {
			t.Fatalf("Close: %v", err)
		}

		// Edit the covered frame in place, keeping the byte length and the
		// grammar: the file still opens (exactly as today), and the index is
		// rebuilt to agree with the edited bytes.
		raw, err := os.ReadFile(spillPath)
		if err != nil {
			t.Fatal(err)
		}
		edited := bytes.Replace(raw, []byte("message"), []byte("me55age"), 1)
		if len(edited) != len(raw) {
			t.Fatalf("editing the frame changed its length: %d vs %d", len(edited), len(raw))
		}
		if err := os.WriteFile(spillPath, edited, 0o600); err != nil {
			t.Fatal(err)
		}

		resumed, err := New(testSession, Options{SpillPath: spillPath, Clock: fixedClock()})
		if err != nil {
			t.Fatalf("reopen over an edited frame: %v", err)
		}
		if err := resumed.Close(); err != nil {
			t.Fatal(err)
		}
		assertIndexAgreesWithTheFile(t, spillIndexPath(spillPath), spillPath, testSession)
	})
}

// The baseline the whole design stands on: opening validates the complete
// persisted stream. A corrupt frame anywhere, a frame from another session,
// or a torn tail line refuses the open — the session then runs without a
// journal rather than over a hole. These pin today's behavior; the index must
// not weaken them.
func TestSpillOpenRefusesACorruptPrefix(t *testing.T) {
	t.Parallel()
	spillPath := filepath.Join(t.TempDir(), "events.ndjson")
	b, err := New(testSession, Options{SpillPath: spillPath, Clock: fixedClock()})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	publishText(t, b, "one")
	publishText(t, b, "two")
	if err := b.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}

	raw, err := os.ReadFile(spillPath)
	if err != nil {
		t.Fatal(err)
	}
	firstLF := bytes.IndexByte(raw, '\n')
	if firstLF < 12 {
		t.Fatalf("the first frame is only %d bytes, too short to corrupt", firstLF)
	}
	// Break the first frame's seq key so the line stops being a valid envelope
	// while staying visibly JSON-shaped: the corruption the disposition means
	// by "opening validates the complete persisted stream".
	corrupt := append([]byte(nil), raw...)
	copy(corrupt[2:12], []byte("}}}}}}}}}}"))
	if _, err := protocol.Decode(corrupt[:firstLF]); err == nil {
		t.Fatal("the corrupted first frame still decodes, so the test broke itself")
	}
	if err := os.WriteFile(spillPath, corrupt, 0o600); err != nil {
		t.Fatal(err)
	}

	if _, err := New(testSession, Options{SpillPath: spillPath, Clock: fixedClock()}); err == nil {
		t.Fatal("a spill file with a corrupt prefix opened as if nothing was wrong")
	}
}

func TestSpillOpenRefusesAForeignSession(t *testing.T) {
	t.Parallel()
	spillPath := filepath.Join(t.TempDir(), "events.ndjson")
	other := "s_01JQZK9XW80000000000000001"
	if !canonicalSessionID(other) {
		t.Fatal("the foreign session fixture is not a canonical session id")
	}
	b, err := New(other, Options{SpillPath: spillPath, Clock: fixedClock()})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	publishText(t, b, "from another session")
	if err := b.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}

	if _, err := New(testSession, Options{SpillPath: spillPath, Clock: fixedClock()}); err == nil {
		t.Fatal("a spill file from another session opened without a mismatch")
	}
}

func TestSpillOpenRefusesATornTail(t *testing.T) {
	t.Parallel()
	spillPath := filepath.Join(t.TempDir(), "events.ndjson")
	b, err := New(testSession, Options{SpillPath: spillPath, Clock: fixedClock()})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	publishText(t, b, "whole frame")
	if err := b.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}

	raw, err := os.ReadFile(spillPath)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(spillPath, append(raw, []byte(`{"seq":2,"trun`)...), 0o600); err != nil {
		t.Fatal(err)
	}

	if _, err := New(testSession, Options{SpillPath: spillPath, Clock: fixedClock()}); err == nil {
		t.Fatal("a torn tail line opened as if the file were whole")
	}
}

// The one direction that must never be trusted: a crash can lose the tail of
// the spill file while the index keeps records covering the bytes that are
// gone. Open rebuilds the index to the frames that exist; records for absent
// bytes are discarded, not believed.
func TestSpillIndexAheadOfTheFileIsRebuilt(t *testing.T) {
	t.Parallel()
	spillPath := filepath.Join(t.TempDir(), "events.ndjson")
	b, err := New(testSession, Options{SpillPath: spillPath, Clock: fixedClock()})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	for i := 0; i < 5; i++ {
		publishText(t, b, "message")
	}
	if err := b.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}

	// Simulate the crash: the file loses its last frame at a frame boundary —
	// the boundary the intact records give away — while the index keeps all
	// five records.
	records := parseSpillIndex(t, spillIndexPath(spillPath), testSession)
	last := records[len(records)-1]
	if err := os.Truncate(spillPath, int64(last.offset)); err != nil {
		t.Fatal(err)
	}

	resumed, err := New(testSession, Options{SpillPath: spillPath, Clock: fixedClock()})
	if err != nil {
		t.Fatalf("reopen over a truncated file: %v", err)
	}
	if err := resumed.Close(); err != nil {
		t.Fatal(err)
	}
	rebuilt := assertIndexAgreesWithTheFile(t, spillIndexPath(spillPath), spillPath, testSession)
	if len(rebuilt) != len(records)-1 {
		t.Fatalf("index holds %d records over a %d-frame file, want %d", len(rebuilt), len(records)-1, len(records)-1)
	}
}

// Rotation rewrites the file from the retained window; the index must be
// rebuilt with it, describing the new file from its first byte.
func TestSpillRotationRebuildsTheIndex(t *testing.T) {
	t.Parallel()
	const (
		window   = 4
		capBytes = 4 << 10
		total    = 300
	)
	tempDir := t.TempDir()
	spillPath := filepath.Join(tempDir, "events.ndjson")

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

	records := assertIndexAgreesWithTheFile(t, spillIndexPath(spillPath), spillPath, testSession)
	if records[0].seq == 1 {
		t.Fatal("the index still starts at the first event, so the file was never rotated")
	}

	// Rotation leaves the spill and its index, and nothing else.
	entries, err := os.ReadDir(tempDir)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]bool{"events.ndjson": true, "events.ndjson.idx": true}
	if len(entries) != len(want) {
		names := make([]string, 0, len(entries))
		for _, entry := range entries {
			names = append(names, entry.Name())
		}
		t.Fatalf("spill directory holds %v after rotation, want exactly the spill and its index", names)
	}
	for _, entry := range entries {
		if !want[entry.Name()] {
			t.Fatalf("rotation left %q behind", entry.Name())
		}
	}

	// A resumed session continues from the rebuilt pair.
	resumed, err := New(testSession, Options{
		MaxEvents:     window,
		MaxSpillBytes: capBytes,
		SpillPath:     spillPath,
		Clock:         fixedClock(),
	})
	if err != nil {
		t.Fatalf("reopen after rotation: %v", err)
	}
	if next := publishText(t, resumed, "after the rotation"); next.Seq != total+1 {
		t.Fatalf("sequence after rotation = %d, want %d", next.Seq, total+1)
	}
	if err := resumed.Close(); err != nil {
		t.Fatal(err)
	}
	assertIndexAgreesWithTheFile(t, spillIndexPath(spillPath), spillPath, testSession)
}
