package bus

import (
	"bufio"
	"crypto/sha256"
	"encoding/binary"
	"os"
)

// The O7 frame index, per docs/spill-index-design.md. The spill file stays the
// single source of truth; this index is a disposable, self-validating cache
// beside it. Any doubt about it means it is discarded and rebuilt from decoded
// frames, never trusted, so it cannot make open or replay less correct than
// the implementation that decodes the whole file — which is still what every
// read path does. The index is maintained and validated everywhere first; the
// tail scan that uses it is a later leaf.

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
