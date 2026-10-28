# Spill frame index and integrity — O7 design

Written by the Claude Code session, 2026-10-27, as the O7 leaf the optimization
queue names first: *measure spill-reopen cost at the existing cap; design a
validated frame index/integrity scheme before a tail scan.* The first leaf
shipped the scheme with every read path unchanged; the tail scan that rides on
it shipped 2026-10-28 after the owner accepted the recommendation at the end of
this document. See the last two sections for what shipped and what it measures.

## The measured problem

`BenchmarkSpillReopen` (internal/bus/bench_test.go) builds the file a resume
actually faces — ~1 KiB delta frames published until the 64 MiB cap — and times
three ways of opening it (Apple M3, this Mac):

| path                                   | cost        | allocates        |
|----------------------------------------|-------------|------------------|
| `New` before the leaf: decode + re-encode every frame | **1.22 s**  | 638 MB, 1.53 M   |
| `New` with the index maintained (below) | **0.69 s**  | 580 MB, 1.07 M   |
| hash the whole file once (SHA-256)     | 26 ms       | 33 KB, 5         |
| decode only the last 8 MiB window      | 82 ms       | 49 MB, 120 K     |

File at the cap: 56,545 frames, 67,107,809 bytes. `New` decodes all of it from
byte zero to learn three things that live in the last window: `latest`,
`lastTime`, and the retained slice. `readSpillAfter` pays the same full decode
again for every evicted-cursor replay. A person resuming a long session pays
the better part of a second before their first prompt.

The second row is what the leaf's own change did to the same path: the
recovery loop used to re-encode every decoded envelope with `EncodeNDJSON`
just to learn its frame length, and the indexed reader hands over the real
bytes instead — that removed marshal beats the SHA-256 digest the index adds
per frame, so open dropped to 0.69 s while also maintaining and validating the
index. Still O(file) as before; the tail scan is what changes the order.

The gap is the design target: **~8x** from 0.69 s to the window-only decode
the index enables, with the digest pass available as a 26 ms integrity check if
wanted.

## Principle

**The spill file stays the single source of truth. The index is a disposable,
self-validating cache: any doubt about it means it is discarded and rebuilt
from the file, never trusted.** Every correctness decision — session identity,
sequence, cursor expiry, what replay returns — keeps coming from decoded frame
bytes, exactly as today. The index can therefore never make open or replay less
correct than the current implementation; its worst failure is costing the next
open a full decode.

## Format

Sidecar next to the spill file: `<spill>.idx` (e.g.
`s_XXX.events.ndjson.idx`), mode 0600, append-only, fixed-width records.

- Header: magic `KSPX`, version byte `1`, session length `uint16` LE, session
  bytes. A foreign or future index is rejected structurally before any content
  comparison.
- Per frame: `seq uint64 | offset uint64 | length uint32 | SHA-256 [32]`,
  little-endian, 52 bytes. Offset is the frame's first byte from the start of
  the spill file; length includes the trailing LF; the digest covers exactly
  `[offset, offset+length)` — the whole frame as the writer wrote it.

56,545 records ≈ 2.9 MB at the cap, 4.4% of the file.

No hash chain. Record order is already sealed without cryptography: seq must
advance by one and `offset+length` must land exactly on the next record's
offset, so records cannot be reordered, dropped or spliced without failing the
structural check. Independent per-frame digests are what serve-time
verification needs anyway: any single range can be verified by reading only
that range, which a chain cannot offer.

## Maintenance

- **Writer**: the spill writer goroutine — the only writer, same discipline as
  the frames — appends one record after each frame it writes. Records are
  buffered and flushed after the frames they cover, riding the existing sync
  policy; no new fsync points. A crash can leave the index lagging (frames
  durable, records not); the open-side rules below handle lag by extending.
- **Open**: `New` first tries the tail scan (next section); the full decode is
  the fallback, unchanged, and from that decode it knows every frame's seq,
  offset, length and digest and reconciles the index: valid and complete →
  nothing is written; valid but lagging → the missing records are appended;
  absent, foreign, torn, or disagreeing with the decoded frames in any way →
  rewritten whole from the decode, via temp+rename. After open, the index on
  disk agrees with the file.
- **Rotation** (`rewriteFrom`): the rewritten spill is accompanied by a
  rewritten index built from the same window. Both go through temp+rename,
  spill first. A crash between the renames leaves an index that disagrees
  with the file, which the open-side rules discard and rebuild.
- **Errors**: an index that cannot be maintained (read-only directory, full
  disk) never fails the bus. The file is truth; the cost is only that the next
  open rebuilds the index. Index errors stay out of the sticky writer-failure
  path, because no journal promise was broken.

`protocol` owns the framing, so it gains one reader that reports what the bus
needs instead of the bus re-deriving it: `DecodeNDJSONFrames(reader, yield)`
delivers the exact frame bytes (LF included, a fresh copy), the frame's byte
offset, and the decoded envelope. `DecodeStream` and it share the same framing
path; the NDJSON grammar and every error message are unchanged, and `spec/`
is untouched because the wire contract does not change.

## What the index buys, and when

Leaf 1 (2026-10-27) shipped only the maintenance and validation: no read path
used the index, and every observable behavior was today's behavior plus one new
file. (One measured side effect landed with it: the recovery loop took frame
bytes from the indexed reader instead of re-encoding every envelope to learn
their lengths, which is why the open column in the table above improved.) That
staging was deliberate: every existing and new test ran index creation,
validation, extension and rotation in real traffic before anything trusted it.

The tail scan — leaf 2, 2026-10-28, under the owner's accepted recommendation —
flips two reads:

- **Open**: with a valid complete index, decode only the last-window frames,
  take `latest`/`lastTime` from the final frame. Without a valid index, fall
  back to the full decode: the previous implementation is the fallback, not a
  thing replaced.
- **Replay** (`readSpillAfter`): seek to the indexed offset of the first frame
  after the cursor and decode forward, verifying each served frame's digest,
  sequence and session. O(served) instead of O(file), and every byte handed to
  a subscriber is verified as what the writer wrote — which before the leaf it
  was not.

## The tail scan, as implemented

`recoverThroughSpillIndex` (internal/bus/spillindex.go) runs at open: load the
index, check it structurally, require it to cover the file exactly, stream one
digest pass over the whole file — the deep prefix proven intact without being
parsed — then decode only the window the records promise and hand the caller
`latest`, `lastTime` and the retained slice. Any doubt at any step answers
false without touching state and the full decode runs exactly as before, then
reconciles the index from what it proved. A complete, agreeing, digest-checked
index is left untouched — no rewrite, no mtime churn.

`readSpillAfterIndexed` serves replays: the records give the first frame past
the cursor without reading it, the cursor-expiry refusal compares against the
first indexed record, and each served frame is checked against the record that
claims it — digest, sequence and session. An index that cannot be trusted falls
back to the full decode; bytes that have already been proven wrong fail loudly,
because a changed frame must never be silently delivered.

Measured at the cap (`BenchmarkSpillReopen`, Apple M3, same 56,545-frame
64 MiB file):

| path                          | cost        |
|-------------------------------|-------------|
| open before O7                | 1.22 s      |
| open with the index maintained| 0.69 s      |
| **open through the index**    | **128 ms**  |
| full-decode fallback (measured with the index removed) | 944 ms |
| hash pass (inside open)      | 29 ms       |
| window decode (inside open)  | 85 ms       |

A resume of the largest session the cap admits now pays 128 ms instead of
1.22 s — about 9.5x — and every evicted-cursor replay is seek-plus-verify
instead of another full-file decode.

The collusion boundary the tests pin deliberately: whoever can rewrite both
the index and the file can attest bytes the writer never wrote — the same
attacker who could rewrite the journal itself, which the threat model has
always excluded. `TestSpillOpenSkipsThePrefixDecodeBehindATrustedIndex` uses
exactly that power to prove the prefix is genuinely skipped at open, and
asserts in the same breath that even a colluding index cannot make replay
*deliver* a frame that does not decode; `TestSpillReplayRefusesCrossSessionFramesEvenWithMatchingDigests`
does the same for session identity at serve time.

## The four guarantees

- **Prefix corruption.** Before O7: any frame that fails to decode, anywhere in
  the file, refuses the open; `run.go` then runs the session without a journal
  rather than over a hole. With the tail scan under the owner's accepted
  recommendation, the deep prefix is digest-checked at open without being
  parsed: a mismatch falls back to the full decode, which refuses exactly as
  before — the guarantee keeps its old shape, *detected at open*, while open
  stops parsing the prefix. Serve-time decode-plus-digest then keeps the
  never-serve-unverified property for replay on top of it.
- **Session identity.** The index header names the session and is discarded on
  mismatch; open still checks every decoded frame's session exactly as today;
  the serve-time digest check makes a foreign frame inserted mid-file fail
  where `readSpillAfter` today would happily serve it.
- **Cursor expiry.** The `envelopes[0].Seq > afterSeq+1` refusal is untouched;
  under the tail scan the same comparison comes from the first indexed record.
  A replay that would start past the cursor still refuses rather than skipping.
- **Persisted replay.** Replay returns exactly the frames after the cursor;
  the seek changes only how many bytes are read to find them, and the digest
  check adds verification the current path never had.

## The decision for the owner

The deep prefix — the ~56 MiB a tail scan would stop reading at open — can be
integrity-checked at open for the 27 ms the hash pass costs, against digests
the writer attested: torn writes and bitrot cannot forge them, and only an
attacker who can already rewrite the whole session directory can collude
(which is outside the threat model today, since they could rewrite the
journal itself).

Recommendation: take the hash pass at open (26 ms at the cap is 4% of today's
0.69 s, a third of the 82 ms tail target), so the open-time guarantee stays
*detected at open* for the whole file, and the serve-time digest checks keep
the never-serve-unverified property for replay. The alternative — trust the
writer's attestation and verify only at use — is fully safe against
non-colluding corruption too, and saves the 27 ms; doctor can hold a deep-verify
pass either way.

**Resolved 2026-10-28: the owner answered "continue" to this recommendation,
and the hash pass at open is what shipped.** The prefix guarantee therefore
keeps its old shape — corruption anywhere in the file is detected at open, via
digest-then-fallback-decode — while open itself stops parsing the prefix.

## Rollback

Delete the `.idx` files: the next open rebuilds them. Stop maintaining them:
every read path falls back to today's full decode. No spill file format
change is ever made — the NDJSON journal on disk is identical byte-for-byte
with or without this scheme.