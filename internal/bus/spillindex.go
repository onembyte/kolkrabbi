package bus

import (
	"bufio"
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"os"
	"sort"
	"time"

	"github.com/onembyte/kolkrabbi/protocol"
)

// The O7 frame index, per docs/spill-index-design.md. The spill file stays the
// single source of truth; this index is a disposable, self-validating cache
// beside it. Open and replay use it to hash the whole file and decode only the
// tail — one digest pass proves the deep prefix intact without parsing it —
// and fall back to the full decode whenever the index is absent, torn,
// structurally wrong, or disagrees with the file in any byte. Doubt discards
// the index, so it can never make open or replay less correct than the full
// decode it stands in for.

const (
	// spillIndexMagic opens the index file; a file without it is not an index.
	spillIndexMagic = "KSPX"
	// spillIndexVersion is the format version a reader maintains.
	spillIndexVersion = 1
	// spillIndexRecordBytes is the fixed width of one record: seq, offset,
	// length, digest.
	spillIndexRecordBytes = 52
)

// spillIndexRecord is one frame's index entry: where it starts, how many bytes
// it occupies with its LF, and the SHA-256 of exactly those bytes.
type spillIndexRecord struct {
	seq    uint64
	offset uint64
	length uint32
	digest [32]byte
}

// spillIndexPath names the index beside its spill file.
func spillIndexPath(spillPath string) string { return spillPath + ".idx" }

// newSpillIndexRecord indexes one frame at the offset it was written to. The
// digest covers the frame bytes including the LF terminator, which is the
// whole range the record claims.
func newSpillIndexRecord(seq uint64, offset int64, frame []byte) spillIndexRecord {
	return spillIndexRecord{
		seq:    seq,
		offset: uint64(offset),
		length: uint32(len(frame)),
		digest: sha256.Sum256(frame),
	}
}

func encodeSpillIndexHeader(session string) []byte {
	header := make([]byte, 0, 7+len(session))
	header = append(header, spillIndexMagic...)
	header = append(header, spillIndexVersion)
	var width [2]byte
	binary.LittleEndian.PutUint16(width[:], uint16(len(session)))
	header = append(header, width[:]...)
	return append(header, session...)
}

func encodeSpillIndexRecord(record spillIndexRecord) []byte {
	var encoded [spillIndexRecordBytes]byte
	binary.LittleEndian.PutUint64(encoded[0:8], record.seq)
	binary.LittleEndian.PutUint64(encoded[8:16], record.offset)
	binary.LittleEndian.PutUint32(encoded[16:20], record.length)
	copy(encoded[20:52], record.digest[:])
	return encoded[:]
}

// readSpillIndex loads an index that is structurally sound for session,
// tolerating a torn tail record the way a crash leaves one: the records up to
// the last whole one are returned together with intact, the byte length they
// occupy, so the caller can cut the debris before extending. Anything else —
// absent, wrong magic, wrong version, a foreign session — reads as absent, and
// the caller rebuilds from decoded frames. Structural soundness is only the
// entry ticket: the caller compares the records against what it decoded from
// the file, which is the real validation.
func readSpillIndex(path, session string) (records []spillIndexRecord, intact int64, ok bool) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, 0, false
	}
	if len(raw) < 7 || string(raw[:4]) != spillIndexMagic || raw[4] != spillIndexVersion {
		return nil, 0, false
	}
	sessionWidth := int(binary.LittleEndian.Uint16(raw[5:7]))
	if 7+sessionWidth > len(raw) || string(raw[7:7+sessionWidth]) != session {
		return nil, 0, false
	}
	body := raw[7+sessionWidth:]
	// A torn tail record is crash debris, not an error: keep the whole records
	// and let the comparison decide the rest.
	whole := len(body) / spillIndexRecordBytes * spillIndexRecordBytes
	intact = int64(7 + sessionWidth + whole)
	body = body[:whole]

	records = make([]spillIndexRecord, 0, whole/spillIndexRecordBytes)
	for len(body) >= spillIndexRecordBytes {
		record := spillIndexRecord{
			seq:    binary.LittleEndian.Uint64(body[0:8]),
			offset: binary.LittleEndian.Uint64(body[8:16]),
			length: binary.LittleEndian.Uint32(body[16:20]),
		}
		copy(record.digest[:], body[20:52])
		records = append(records, record)
		body = body[spillIndexRecordBytes:]
	}
	return records, intact, true
}

// sameSpillIndexPrefix answers whether the loaded index is a faithful prefix
// of the frames the caller decoded. An index holding more than the file does
// is not a prefix: records for bytes that are not there are never trusted.
func sameSpillIndexPrefix(existing, decoded []spillIndexRecord) bool {
	if len(existing) > len(decoded) {
		return false
	}
	for i := range existing {
		if existing[i] != decoded[i] {
			return false
		}
	}
	return true
}

// reconcileSpillIndex makes the index on disk agree with the frames the open
// just decoded. Complete, agreeing and clean means nothing is written at all;
// lagging — a crash lost buffered records after frames reached the platter —
// means the index is truncated to its intact records and the missing ones are
// appended; anything else rewrites the whole index through a temp file, so a
// crash leaves the previous index rather than half of a new one.
//
// No error here fails the open. The file is the truth and the index is
// disposable: the cost of an index that could not be written is a rebuild on
// the next open.
func reconcileSpillIndex(spillPath, session string, decoded []spillIndexRecord) {
	path := spillIndexPath(spillPath)
	existing, intact, ok := readSpillIndex(path, session)
	if !ok || !sameSpillIndexPrefix(existing, decoded) {
		writeSpillIndexWhole(path, session, decoded)
		return
	}
	if info, err := os.Stat(path); err == nil && len(existing) == len(decoded) && intact == info.Size() {
		return
	}
	// Torn tail debris must go before the index grows: records appended after
	// a half record would sit behind a hole forever.
	if err := os.Truncate(path, intact); err != nil {
		writeSpillIndexWhole(path, session, decoded)
		return
	}
	appendSpillIndexRecords(path, decoded[len(existing):])
}

// appendSpillIndexRecords extends a valid lagging index. A partial write is
// crash debris: the next open keeps the whole records it finds and extends
// again.
func appendSpillIndexRecords(path string, records []spillIndexRecord) {
	if len(records) == 0 {
		return
	}
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_APPEND, 0600)
	if err != nil {
		return
	}
	for _, record := range records {
		if _, err := f.Write(encodeSpillIndexRecord(record)); err != nil {
			break
		}
	}
	_ = f.Close()
}

// writeSpillIndexWhole writes a complete index through a temp file and swaps
// it in, so a crash leaves the previous index rather than half of a new one.
func writeSpillIndexWhole(path, session string, records []spillIndexRecord) {
	temp := path + ".rewrite"
	f, err := os.OpenFile(temp, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0600)
	if err != nil {
		return
	}
	abandon := func() {
		_ = f.Close()
		_ = os.Remove(temp)
	}
	if _, err := f.Write(encodeSpillIndexHeader(session)); err != nil {
		abandon()
		return
	}
	for _, record := range records {
		if _, err := f.Write(encodeSpillIndexRecord(record)); err != nil {
			abandon()
			return
		}
	}
	if err := f.Close(); err != nil {
		_ = os.Remove(temp)
		return
	}
	_ = os.Rename(temp, path)
}

// indexFrame records one just-written frame in the index. The index is a
// disposable cache, so an error here drops maintenance for the rest of the
// session instead of failing the journal: the next open rebuilds from the
// file, and the file is the truth.
func (w *spillWriter) indexFrame(seq uint64, frame []byte) {
	if w.idx == nil {
		return
	}
	record := newSpillIndexRecord(seq, w.offset, frame)
	if _, err := w.idxBuf.Write(encodeSpillIndexRecord(record)); err != nil {
		w.dropIndex()
		return
	}
	w.offset += int64(len(frame))
}

// flushIndex pushes buffered records to the file, at the same points the
// frames themselves reach it: a reader's barrier and the close. A flush error
// drops maintenance rather than the journal.
func (w *spillWriter) flushIndex() {
	if w.idx == nil {
		return
	}
	if err := w.idxBuf.Flush(); err != nil {
		w.dropIndex()
	}
}

func (w *spillWriter) closeIndex() {
	if w.idx == nil {
		return
	}
	w.flushIndex()
	_ = w.idx.Close()
	w.idx, w.idxBuf = nil, nil
}

// dropIndex stops maintaining the index for the rest of the session. Buffered
// records are abandoned, not written: the next open extends whatever whole
// records it finds.
func (w *spillWriter) dropIndex() {
	if w.idx == nil {
		return
	}
	_ = w.idx.Close()
	w.idx, w.idxBuf = nil, nil
}

// rebuildIndex replaces the index beside a rotated spill file. It is best
// effort like every index write: a failure drops maintenance, and the next open
// rebuilds from the new file.
func (w *spillWriter) rebuildIndex(session string, records []spillIndexRecord) {
	if w.idx == nil {
		return
	}
	writeSpillIndexWhole(w.idxPath, session, records)
	old := w.idx
	_ = old.Close()
	idx, err := os.OpenFile(w.idxPath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0600)
	if err != nil {
		w.idx, w.idxBuf = nil, nil
		return
	}
	w.idx = idx
	w.idxBuf = bufio.NewWriter(idx)
}

// structuralSpillIndex checks the shape that would let records stand in for
// the file: contiguous sequence numbers and offsets that chain exactly from
// zero, with lengths a writer could have written. It says nothing about
// whether the digests match the file — that is the caller's pass — and a
// false here simply means the index cannot be trusted.
func structuralSpillIndex(records []spillIndexRecord) bool {
	var offset uint64
	for i, record := range records {
		if record.seq == 0 {
			return false
		}
		if record.length == 0 || uint64(record.length) > protocol.MaxStreamFrameBytes+1 {
			return false
		}
		if record.offset != offset {
			return false
		}
		if i > 0 && record.seq != records[i-1].seq+1 {
			return false
		}
		offset += uint64(record.length)
	}
	return true
}

// spillIndexCoversFileExactly answers whether the records end where the file
// does. An index that stops short — a crash lost its tail — or runs past it
// can never serve a fast path; the decode is the truth.
func spillIndexCoversFileExactly(spillPath string, records []spillIndexRecord) bool {
	info, err := os.Stat(spillPath)
	if err != nil || info.IsDir() {
		return false
	}
	if len(records) == 0 {
		return info.Size() == 0
	}
	last := records[len(records)-1]
	return info.Size() == int64(last.offset+uint64(last.length))
}

// verifySpillIndexAgainstFile streams the whole spill file once and proves
// every record's digest over the bytes that are there, ending exactly at the
// last record. One sequential pass, no decode: the measured 26 ms at the cap
// that buys back "the prefix is intact" for the tail scan.
func verifySpillIndexAgainstFile(spillPath string, records []spillIndexRecord) error {
	f, err := os.Open(spillPath)
	if err != nil {
		return err
	}
	defer func() { _ = f.Close() }()

	reader := bufio.NewReaderSize(f, 64<<10)
	frame := make([]byte, 4096)
	for _, record := range records {
		if uint64(len(frame)) < uint64(record.length) {
			frame = make([]byte, record.length)
		}
		if _, err := io.ReadFull(reader, frame[:record.length]); err != nil {
			return err
		}
		if sha256.Sum256(frame[:record.length]) != record.digest {
			return errors.New("bus: spill file does not match its index")
		}
	}
	if _, err := reader.ReadByte(); !errors.Is(err, io.EOF) {
		if err == nil {
			err = errors.New("bus: spill file extends past its index")
		}
		return err
	}
	return nil
}

// spillWindowStart returns the index of the first record of the retained
// window: the maximal suffix that fits the event and byte budgets, with the
// last frame always examined so its sequence and time are recovered even when
// no frame can stay retained. It mirrors what the full decode's trim keeps.
func spillWindowStart(records []spillIndexRecord, maxEvents, maxBytes int) int {
	if len(records) == 0 {
		return 0
	}
	bytes := 0
	start := len(records) - 1
	for start > 0 {
		next := int(records[start-1].length)
		if len(records)-start+1 > maxEvents || bytes+next > maxBytes {
			break
		}
		bytes += next
		start--
	}
	return start
}

// recoverThroughSpillIndex recovers the session state through the index: one
// digest pass over the whole file — the deep prefix proven intact without
// being parsed — plus a decode of only the retained window. It answers false
// without touching any state whenever the index is absent or cannot be
// trusted, and the caller falls back to the full decode, which remains the
// source of every guarantee. The index is left as it is: complete, agreeing
// and digest-checked, it needs no reconciliation, and anything else was
// never trusted in the first place.
func (b *Bus) recoverThroughSpillIndex(spillPath string) bool {
	records, _, ok := readSpillIndex(spillIndexPath(spillPath), b.session)
	if !ok || len(records) == 0 || !structuralSpillIndex(records) {
		return false
	}
	if !spillIndexCoversFileExactly(spillPath, records) {
		return false
	}
	if err := verifySpillIndexAgainstFile(spillPath, records); err != nil {
		return false
	}

	start := spillWindowStart(records, b.maxEvents, b.maxBytes)
	f, err := os.Open(spillPath)
	if err != nil {
		return false
	}
	defer func() { _ = f.Close() }()
	// The exact-cover check proved the last record ends where the file does,
	// so the window runs from its first record to the file's end.
	first, last := records[start], records[len(records)-1]
	section := io.NewSectionReader(f, int64(first.offset), int64(last.offset+uint64(last.length))-int64(first.offset))

	latest, retained, retainedSize := uint64(0), []retainedEvent{}, 0
	var lastTime time.Time
	count := 0
	err = protocol.DecodeNDJSONFrames(section, func(frame []byte, offset int64, env protocol.Envelope) error {
		if env.Session != b.session {
			return fmt.Errorf("bus: spill session mismatch: %q != %q", env.Session, b.session)
		}
		latest = env.Seq
		lastTime = env.Timestamp
		retained = append(retained, retainedEvent{
			envelope: cloneEnvelope(env),
			bytes:    len(frame),
		})
		retainedSize += len(frame)
		count++
		return nil
	})
	if err != nil && !errors.Is(err, io.EOF) {
		return false
	}
	if count != len(records)-start {
		return false
	}
	b.latest = latest
	b.lastTime = lastTime
	b.retained = retained
	b.retainedSize = retainedSize
	b.trim()
	return true
}

// readSpillAfterIndexed serves a replay through the index: the first record
// past the cursor is seeked to directly, and every frame it delivers is
// digest-, sequence- and session-verified against the record that claims it,
// so a frame changed after the index was built — bitrot or tampering, the
// hash cannot tell — is refused rather than delivered. ok=false means only
// that the index is not usable and the caller falls back to the full decode;
// every other error is loud, because bytes have already been proven wrong.
func (b *Bus) readSpillAfterIndexed(afterSeq uint64) (envelopes []protocol.Envelope, ok bool, err error) {
	records, _, ok := readSpillIndex(spillIndexPath(b.spillPath), b.session)
	if !ok || len(records) == 0 || !structuralSpillIndex(records) {
		return nil, false, nil
	}
	if !spillIndexCoversFileExactly(b.spillPath, records) {
		return nil, false, nil
	}

	// A rewritten file starts at the oldest event of the retained window, not
	// at the first event of the session. A cursor older than that cannot be
	// served from anywhere, and saying so is the contract: handing back a
	// replay that silently skips the missing events would be the one failure
	// a Last-Event-ID client cannot detect. The records give the answer
	// without reading a frame.
	i := sort.Search(len(records), func(i int) bool { return records[i].seq > afterSeq })
	if i == len(records) {
		return nil, true, nil
	}
	if records[i].seq != afterSeq+1 {
		return nil, true, fmt.Errorf("%w: cursor %d, oldest on disk %d", ErrCursorExpired, afterSeq, records[0].seq)
	}

	f, err := os.Open(b.spillPath)
	if err != nil {
		return nil, true, err
	}
	defer func() { _ = f.Close() }()
	first := records[i]
	last := records[len(records)-1]
	section := io.NewSectionReader(f, int64(first.offset), int64(last.offset+uint64(last.length))-int64(first.offset))

	k := i
	err = protocol.DecodeNDJSONFrames(section, func(frame []byte, offset int64, env protocol.Envelope) error {
		if k >= len(records) {
			return errors.New("bus: spill file has more frames than its index")
		}
		record := records[k]
		k++
		if env.Session != b.session {
			return fmt.Errorf("bus: spill session mismatch: %q != %q", env.Session, b.session)
		}
		if env.Seq != record.seq {
			return fmt.Errorf("bus: spill frame at seq %d is indexed at seq %d", env.Seq, record.seq)
		}
		if sha256.Sum256(frame) != record.digest {
			return fmt.Errorf("bus: spill frame at seq %d does not match its index", env.Seq)
		}
		envelopes = append(envelopes, cloneEnvelope(env))
		return nil
	})
	if err != nil && !errors.Is(err, io.EOF) {
		return nil, true, err
	}
	if k != len(records) {
		return nil, true, errors.New("bus: spill file has fewer frames than its index")
	}
	return envelopes, true, nil
}
