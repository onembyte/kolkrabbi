# Kolkrabbi — optimization plan

Written 2026-09-08 from a review of the tree on `main` (v1.3.2). This file is a queue of
engineering leaves in the style of [`FABLE_OPTIMIZATION.md`](FABLE_OPTIMIZATION.md): one program,
small steps, one at a time, each ticked only when it is done **and** its gates are green. It is
deliberately not `docs/plan/NN-*.md`, because `make plan-check` requires every numbered doc to have
a PLAN.md item, and this is engineering, not a product decision.

Status: `[ ]` queued · `[~]` in progress · `[x]` done · `[!]` blocked

---

## Why this program exists

Kolkrabbi's headline promise is *fast and lightweight*. The build, the cold start, and the sandbox
overhead all sit inside their budgets. What is **not** inside any budget is the cost of a turn once
the model starts talking: every streamed token pays a synchronous `fsync`, every message rewrites
and double-syncs the whole transcript, and every vendor-CLI turn resends the whole conversation.
None of that shows in `make budgets`, because the budgets measure `kolk help`, not a session.

The second half of the program is maintainability: the two packages that hold half the code
(`internal/engine`, `internal/cli`) are flat, four functions are several hundred lines long, and the
test suite runs three times per `make check` while never running in parallel and never under
`-race` in CI.

## The rules that bind everything

Inherited from `AGENTS.md`, `docs/plan/02-architecture.md` and `FABLE_OPTIMIZATION.md`:

1. **Stdlib only; the engine touches no OS.** `make purity`, `make arch`, and the two-dependency
   budget stay green. Nothing here adds a module.
2. **One leaf, one owner, one dossier.** Red test → green → adversarial mutation → `make check` →
   entry in `docs/build-log.md`. Never two leaves in flight.
3. **Measure before and after.** Every performance leaf starts with a benchmark that is kept in
   the suite. A leaf whose benchmark does not move is reverted, not merged.
4. **Durability is a product promise.** `README.md` says sessions "auto-save after every step
   (atomic writes)" and a transcript "is the one thing here a person cannot reconstruct". No leaf
   may trade a committed transcript for speed. The event spill file is *not* that promise; it is a
   replay window for `kolk serve` clients.
5. **Zero-config stays zero-config.** No new required setting. Tunables ship with a computed
   default and are discoverable later.

## Verified ground truth (this review, 2026-09-08)

Read directly from the tree. Re-verify before building on any row; do not re-litigate.

| Fact | Where |
|---|---|
| The event bus is created with a spill file for **every** interactive session, not only `kolk serve` | `internal/cli/run.go:347` |
| `Bus.Publish` scrubs, encodes, writes the frame, then `Sync()`s the spill file, all under `b.mu` | `internal/bus/bus.go:196-257` |
| One `Publish` per streamed content token (`EventMessageDelta`) | `internal/engine/agent.go:1516-1523` |
| The spill file is opened `O_APPEND` and replayed in full on open; nothing truncates or rotates it | `internal/bus/bus.go:152-188` |
| Streamed tool-call arguments are accumulated with string `+=`; content uses `strings.Builder` | `internal/provider/client.go:489`, `:518` |
| `Session.Save` marshals the whole session with `MarshalIndent` and writes through `atomicfile.Write` (temp file, `Sync`, rename, directory `Sync`) | `internal/session/session.go:228-247`, `internal/atomicfile/atomicfile.go:47-96` |
| `Agent.save()` is called at least three times per turn: after the turn, and inside the tool loop per round | `internal/engine/agent.go:1488`, `:1577`, `:1634` (16 call sites in the engine) |
| Vendor CLI backends send the whole conversation every turn **and** `--resume` the vendor conversation | `internal/provider/agentcli/backend.go:136-137`, `:238-239` |
| Startup folds the entire `stats.jsonl` for model ratings (twice: `run.go` and `candidates.go`) | `internal/cli/run.go:830`, `internal/cli/candidates.go:29`, `internal/stats/ratings.go:19` |
| `kolk -r` loads and unmarshals **every** session file to pick the newest for this directory | `internal/cli/run.go:806` → `session.LatestForDir` → `session.List` → `session.Load` |
| Every start runs vendor discovery in the background for every enabled connector (spawns `codex --version`, `codex debug models`, …) and rewrites `vendor-models.json` whenever any vendor answered | `internal/cli/run.go:226`, `internal/cli/model_discovery.go:173-248` |
| `make check` ran the test suite **three** times: `scripts/test.sh` ran each module once for pass/fail and once `-v` for the count; `scripts/check-budgets.sh` ran the root module `-v` again — **fixed under O9 on 2026-09-09**: one run, shared through `KOLK_TEST_LOG` | `scripts/test.sh`, `scripts/check-budgets.sh` |
| 37 `time.Sleep` calls in 23 test files; **zero** `t.Parallel()` anywhere | `rg time.Sleep --glob '*_test.go'` |
| CI runs no `-race` and collects no coverage (O10, still open); golangci-lint was `version: latest` while every action is SHA-pinned — **pinned to v2.13.2 under O11 on 2026-09-09** | `.github/workflows/ci.yml:125-127` |
| Binary soft budget (12 MB) is a warning; README claims a "static binary under 9MB" — **measured 9.07 MB on 2026-09-09, so the claim was false**; both fixed under O12 | `scripts/check-budgets.sh:10,30`, `README.md:19` |
| `cmd/kolkd` and `cmd/kolk-mock` have no tests | `cmd/**/*_test.go` → none |
| Largest files: `engine/agent.go` 1,654 · `tui/model.go` 1,226 · `tui/controller.go` 964 · `tui/runtime.go` 961 · `cli/run.go` 944 · `protocol/events.go` 936 · `engine/orchestrator.go` 803 · `cli/tui_repl.go` 798 | `wc -l` |
| Longest functions: `newAgent` (`cli/run.go:164`), `runConfig` (`cli/cmd_config.go:16`), `slash` (`cli/slash.go:183`), `validateEventData` (`protocol/events.go:444`) | **measured in O0 on 2026-09-09: 329 / 553 / 409 / 461 lines** (`func` line to its closing brace at `HEAD`); the 09-08 pass reported 328 / 530 / 408 / 460 |
| `go build ./...` clean; two direct deps (`x/sys`, `x/term`); Go 1.25 | `go.mod` |

**Reported but not re-verified here** (from the 2026-09-08 review pass whose artefacts were lost;
treat as hypotheses until O0 re-measures them): release binary 9.4 MB, cold start p50 6.6 ms, full
suite 57.5 s wall / 3,533 tests with `cli` + `shell` at 63 % of the time, spill `fsync` ≈ 2.8 ms per
publish vs 3 µs without, tool-argument `+=` at 200 KB ≈ 82 ms and 1.05 GB allocated, `Save` at
4.8 MB ≈ 23 ms.

**O0 has now measured all but the first two** (2026-09-09, see the table under O0): the suite is
23.9 s wall / 3,569 `=== RUN` lines with `cli` + `shell` at 46 %; the spill `fsync` is 3.28 ms
against 49 µs in memory; tool-argument `+=` at 200 KB is ~265 ms and 2.43 GB; `Save` at 5 MB is
40 ms. Release binary size and cold start remain unmeasured hypotheses and belong to O12.

---

## Findings ledger

| ID | Sev | Where | Finding | Phase |
|---|---|---|---|---|
| O1 | **P0** | `bus/bus.go:232-237`, `engine/agent.go:1519` | `fsync` per streamed token, under the bus mutex, in every session; spill file grows without bound — **both fixed 2026-09-09** | 1 |
| O2 | P1 | `provider/client.go:518` | Quadratic string `+=` for streamed tool arguments | 1 |
| O3 | P1 | `session/session.go:228`, `engine/agent.go:1488/1577/1634` | Full-transcript `MarshalIndent` + file `fsync` + dir `fsync` on every save, several saves per turn | 2 |
| O4 | P1 | `provider/agentcli/backend.go:136` | Whole conversation resent every vendor-CLI turn while also resuming: O(N²) prompt bytes per session | 3 |
| O5 | P2 | `cli/run.go:830`, `cli/candidates.go:29`, `stats/stats.go:126` | Full `stats.jsonl` parse at startup, twice — **fixed 2026-09-09**: one fold per process, cached in `ratings.json` | 2 |
| O6 | P2 | `session/session.go:395`, `cli/run.go:806` | `kolk -r` unmarshals every session file to find one — **fixed 2026-09-09**: `<id>.meta.json` headers, one decode for the session chosen | 2 |
| O7 | P2 | `bus/bus.go:152-180` | Whole spill file replayed and re-encoded on every session resume | 2 |
| O8 | P2 | `cli/model_discovery.go:240`, `:229` | Vendor CLIs spawned on every start; catalog file rewritten even when unchanged — **both fixed 2026-09-09**: 6 h freshness window, and a save that compares first | 2 |
| O9 | P2 | `scripts/test.sh:17-20`, `scripts/check-budgets.sh:73` | Suite runs three times per `make check` | 1 |
| O10 | P2 | 23 test files | 37 `time.Sleep`, 0 `t.Parallel`; no `-race` and no coverage in CI | 2 |
| O11 | P2 | `.github/workflows/ci.yml:127` | golangci-lint unpinned (`latest`) | 1 |
| O12 | P2 | `check-budgets.sh:30`, `README.md:19` | Size budget only warns; README size claim unmeasured — **and false**: "under 9 MB" against a 9.07 MB build (fixed 2026-09-09) | 1 |
| O13 | P2 | `cli/run.go:164`, `cli/cmd_config.go:16`, `cli/slash.go:183`, `protocol/events.go:444` | Four functions of 300–530 lines; `newAgent` wires the whole engine inline | 3 |
| O14 | P3 | `internal/engine` (55 files), `internal/cli` (~90 files) | Flat packages mixing several concerns; `agent.go` 1,654 lines | 3 |
| O15 | P3 | `session/session.go:198-218` | `path()`, `CooldownsFile()`, `CkptDir()` panic on an invalid ID instead of returning an error | 1 |
| O16 | P3 | `bus/bus.go:197` | Scrub of every payload on the publish path, including per-token deltas — **25.7 µs of a 45.9 µs publish, measured 2026-09-09**. O1.5 refused the "skip deltas" shortcut (deltas reach subscribers and disk first, and one chunk can hold a whole key); the work belongs inside `redact` | 1 (with O1) → done 2026-12-22 |
| O17 | P3 | `cmd/kolkd`, `cmd/kolk-mock` | No tests on two of three entry points | 2 |
| O18 | P3 | `tui/runtime.go` | Repeated cancel-and-dismiss blocks (reported ×5) | 3 |

---

## O0 — Baseline: measure before touching anything  ·  **done 2026-09-09**

**Observable:** a `bench/` target and a set of `Benchmark*` functions that print the numbers the
rest of this file quotes, kept in the suite, run by `make bench`.

- [x] **O0.1** `internal/bus`: `BenchmarkPublish/{memory,spill}` — 1 KB delta payload, 10,000
      publishes, report ns/op, allocs/op, and bytes written.
- [x] **O0.2** `internal/provider`: `BenchmarkReadStream/{content,toolargs}` at 50 KB and 200 KB
      of fragmented SSE using the `enginetest` fragmenter.
- [x] **O0.3** `internal/session`: `BenchmarkSave/{100KB,1MB,5MB}` into a `t.TempDir()`.
- [x] **O0.4** `internal/stats`: `BenchmarkRatingsByModel/{1k,20k}` records.
- [x] **O0.5** `internal/session`: `BenchmarkLatestForDir/{10,200}` sessions of 200 KB each.
- [x] **O0.6** A `scripts/bench.sh` that runs the five with `-count=3 -benchmem`, writes
      `bench/baseline.txt` once, and diffs later runs against it with `benchstat` **if installed**
      (not a dependency). Record the baseline numbers in `docs/build-log.md`.
- [x] **O0.7** `go test ./... -count=1 -json | jq` (or `-v` + a tiny awk) to list the twenty
      slowest tests; record them in the build log as the O10 target list.
- [x] **O0.8** Measure the four long functions with `gocyclo`-free arithmetic (start line → closing
      brace) and record the real lengths beside O13.

**Exit:** baseline file committed; every later leaf quotes a before/after pair from it.

**Measured 2026-09-09** — `bench/baseline.txt`, `make bench`, dossier in `docs/build-log.md`.
Median of three on an Apple M3 (go1.26.4, darwin/arm64) under desktop load; `B/op` and
`allocs/op` repeat to better than 0.1 % and are the durable half, wall clock spread reached 3×
on the longest rows. Re-run `BENCH_BASELINE=1 scripts/bench.sh` on the machine a leaf is judged
on rather than comparing across sessions.

| benchmark | median | B/op | allocs/op |
|---|---|---|---|
| `Publish/memory` | 49.0 µs | 11.9 KB | 28 |
| `Publish/spill` | 3.28 ms | 11.7 KB | 28 (1,192 spill bytes/event) |
| `ReadStream/content/50KB` | 5.35 ms | 4.73 MB | 95,155 |
| `ReadStream/content/200KB` | 21.5 ms | 18.76 MB | 380,418 |
| `ReadStream/toolargs/50KB` | 20.4 ms | 163.75 MB | 96,844 |
| `ReadStream/toolargs/200KB` | 265 ms | 2,434.81 MB | 387,076 |
| `Save/100KB` | 7.53 ms | 0.35 MB | 24 |
| `Save/1MB` | 12.3 ms | 5.43 MB | 45 |
| `Save/5MB` | 40.2 ms | 28.14 MB | 42 |
| `LatestForDir/10` | 14.9 ms | 4.56 MB | 2,330 |
| `LatestForDir/200` | 204 ms | 91.25 MB | 46,228 |
| `RatingsByModel/1k` | 5.15 ms | 1.57 MB | 12,246 |
| `RatingsByModel/20k` | 102 ms | 34.24 MB | 244,092 |

What this corrects above: the spill `fsync` is 67× the in-memory publish, not the ~1,000×
reported — the `fsync` guess (2.8 ms) was right, the in-memory guess (3 µs) was not, because a
1 KB delta pays a scrub, an encode and two clones for 28 allocations before the file is touched.
Tool-argument `+=` allocates 2.43 GB at 200 KB, not 1.05 GB, against 18.8 MB for the content
path at the same size: **130×**, and that ratio is O2's acceptance, not the wall clock. `Save`
at 5 MB is 40 ms, not 23 ms at 4.8 MB, so a 5 MB transcript costs ~120 ms a turn across three
saves. The suite is 3,569 `=== RUN` lines (2,200 top-level) across 38 packages, 23.9 s wall with
a warm cache and 90.1 s summed; `cli` + `shell` are 46 % of it, not 63 %. `time.Sleep` at 38
calls in 23 files and `t.Parallel()` at zero are confirmed.

---

## Phase 1 — Quick wins (each under a day, no design decision needed)

### O1 — Stop `fsync`ing every token  ·  P0  ·  **done 2026-09-09**

**Problem.** `Bus.Publish` writes one NDJSON frame and calls `Sync()` per event, with `b.mu` held
(`bus.go:232-237`). `RunTurn` publishes one event per streamed token (`agent.go:1519`), and every
interactive session has a spill file (`run.go:347`). On a laptop SSD an `fsync` is single-digit
milliseconds, so a 2,000-token answer spends seconds in `fsync`, serialised against subscribers.
The file is also `O_APPEND`-only with no rotation, so it grows for the life of the session.

**What the spill is for.** Replay of retained events to a late `kolk serve` client (Last-Event-ID
semantics) and recovery of the sequence counter across restarts. Neither needs per-token
durability; losing the last few deltas after a power cut costs nothing a person can notice, because
the transcript itself is in the session file (O3 owns that promise).

**Steps.**
1. Add `Options.SyncPolicy` with three values: `SyncNever`, `SyncOnTurnBoundary` (default),
   `SyncEvery`. Publish stops calling `Sync()` unless the policy says so.
2. On `SyncOnTurnBoundary`, `Sync()` when `event.Type` is `turn.finished`, `turn.cancelled`, or
   any `permission.*` event (those are the ones a client must not see twice), and from `Close()`.
3. Move the `Write` outside the critical section: encode and sequence under `b.mu`, hand the frame
   to a single writer goroutine through a bounded channel, and make `Close()` drain it. Fan-out to
   subscribers stays synchronous as today so ordering guarantees do not change.
4. Bound the spill file: when it exceeds `Options.MaxSpillBytes` (default 64 MB), rewrite it from
   the in-memory retained window (which `trim()` already bounds) into a temp file and rename. The
   replay contract is "retained window", so nothing observable is lost.
5. (O16) Skip `redact.ScrubJSON` for `message.delta` payloads whose text is under 64 bytes and
   contains no `=`/`:` characters — or, better, scrub once per completed message and let deltas
   through, since `message.completed` carries the same text and is scrubbed. Decide with a test
   that a secret split across two deltas is still scrubbed in `message.completed`.

**Files.** `internal/bus/bus.go`, `internal/bus/bus_test.go`, `internal/bus/spill_test.go`,
`internal/cli/run.go:347`, `internal/cli/cmd_serve.go:54`.

**Success.** `BenchmarkPublish/spill` within 3× of `BenchmarkPublish/memory` (today it is
reported at ~1,000×); a 5,000-delta turn spends < 10 ms total in the bus; existing spill replay
tests unchanged; new test proves a spill file over the cap is rewritten and still replays the
retained window.

**Risk / rollback.** A client reconnecting after a crash may miss the final deltas of the
interrupted turn; it already re-reads `message.completed` from the session, so document it in
`docs/plan/` and `protocol/`. Rollback is `SyncPolicy: SyncEvery` in `run.go`, one line.

**Result (2026-09-09).** `BenchmarkPublish/spill` **3.28 ms → 51.8 µs** (63×), and the criterion
this leaf was given — spill within 3× of memory — lands at **1.12×** (memory 45.9 µs, statistically
unchanged from the 49.0 µs baseline). Evidence in `bench/o1-publish-after.txt`.

The other success line, *a 5,000-delta turn spends < 10 ms total in the bus*, is **not met, and is
not O1's to meet**: at 45.9 µs a publish, 5,000 deltas cost 230 ms with no spill file at all.
Splitting one publish says where the time goes on a 1 KB delta — `redact.ScrubJSON` 25.7 µs (56 %),
`validateEvent` 9.8 µs and `EncodeNDJSON` 9.8 µs (43 %, the same envelope encoded twice, once with
a dummy sequence to validate and once for real). The disk is now 6 µs of the 52. That line needs
O16 and the removal of the double encode; the fsync was never the whole of it, and O0 said so.

**O16 decided here (O1.5): every delta keeps its scrub.** The test the plan asked for passes — a
key torn in half by the tokenizer is whole again in `message.completed` and is redacted there — but
the fallback is not a licence to drop the first line of defence. Deltas are fanned out live to
every subscriber and appended to the spill file *before* `message.completed` exists, one provider
chunk can carry a whole message, and a key that arrives inside one delta is scrubbed in that delta
today. The prefilter as written in step 5 is also unsound: `sk-ant-api03-…` and every other
shape-prefixed key contains neither `=` nor `:`, so "no `=`/`:`" would wave exactly the credentials
the scrubber exists for straight through. O16 stays open as what the measurement actually points
at — a first-byte gate inside `redact`, where 25.7 µs is spent, not a skip list in the bus.

**Two contract changes, both deliberate.** A spill write that fails is now reported by the *next*
`Publish` and by `Close`, not by the `Publish` whose frame failed, and it is sticky: once a frame
is missing the file cannot satisfy replay, and appending over the hole would be worse than failing
loudly. And a cursor older than what a rewritten file still holds is refused with
`ErrCursorExpired` instead of being served a replay with a silent gap in it. Documented in
`docs/plan/02-architecture.md`; the wire contract in `spec/` is unchanged, because none of this is
visible in a frame.

- [x] O1.1 benchmark first (O0.1) · [x] O1.2 policy + turn-boundary sync · [x] O1.3 writer
      goroutine · [x] O1.4 spill cap · [x] O1.5 delta scrub decision · [x] O1.6 `make check` +
      dossier  ·  **done 2026-09-09**

### O2 — `strings.Builder` for streamed tool arguments  ·  P1  ·  **done 2026-09-09**

**Problem.** `existing.Function.Arguments += tc.Function.Arguments` (`client.go:518`) copies the
whole accumulated string per fragment. Content deltas already use a builder (`:489`). A 200 KB
`write_file` argument arrives in hundreds of fragments and allocates on the order of a gigabyte.

**Steps.**
1. Keep a `map[int]*strings.Builder` beside `toolCalls` for the argument text (and one for the
   name, which is also `+=`'d at `:516`); materialise into `ToolCall.Function.Arguments` once at
   the end where `msg.ToolCalls` is assembled.
2. Add the fragmented fixture at 200 KB to `stream_fuzz_test.go`'s seed corpus.

**Files.** `internal/provider/client.go`, `internal/provider/client_test.go`.

**Success.** `BenchmarkReadStream/toolargs` allocations drop by > 90 %; time linear in size.

**Risk / rollback.** None observable; pure refactor. Revert the commit.

**Result (2026-09-09).** `BenchmarkReadStream/toolargs/200KB` 2,434.81 MB/op → **23.01 MB/op**
(−99.1 %, target was > 90 %) and 265 ms → 27.5 ms. Linear in size confirmed: 4× the input is
3.97× the bytes and 3.95× the time (50 KB: 5.79 MB, 6.91 ms), against the quadratic 28× bytes
before. Allocations move only 387 k → 364 k, which is the point — the win was allocation *size*,
not count; the per-fragment `json.Unmarshal` still dominates the count and is O3's ground.
Evidence in `bench/o2-toolargs-after.txt`.

- [x] O2.1 benchmark (O0.2) · [x] O2.2 builder · [x] O2.3 corpus · [x] O2.4 gates  ·  **done 2026-09-09**

### O9 — Run the test suite once per `make check`  ·  P2  ·  **done 2026-09-09**

**Problem.** `scripts/test.sh` runs each module twice (pass/fail, then `-v` for the count), and
`scripts/check-budgets.sh:73` runs the root module a third time for the test-count floor and the
sandbox-overhead line. That triples the longest step of CI.

**Steps.**
1. `test.sh`: run once with `-v -count=1`, tee to a log, count `=== RUN` from the log, propagate the
   exit status through `${PIPESTATUS[0]}`.
2. `test.sh` writes the log to `${KOLK_TEST_LOG:-$(mktemp)}`; `check-budgets.sh` reuses it when the
   variable is set and the file is newer than `go.sum`, otherwise runs the suite itself (so
   `make budgets` alone still works).
3. Wire `KOLK_TEST_LOG` in the `Makefile` `check` target and in `ci.yml`'s `budgets` job (which
   runs on a separate runner, so it will still test once — that is fine, it is one run, not two).
4. Raise `TEST_FLOOR` from 22 to a number that can trip: 90 % of the current count, and bump it
   with each release (O12 owns the same ratchet for size).

**Files.** `scripts/test.sh`, `scripts/check-budgets.sh`, `Makefile`, `.github/workflows/ci.yml`.

**Success.** `time make check` drops by roughly two suite runs; test count still printed and
enforced; a deliberately failing test in a nested module still fails `make test`.

**Risk / rollback.** `-v` output for a passing run is large; keep it in the temp file only. Revert
the three scripts.

- [x] O9.1 single run + PIPESTATUS · [x] O9.2 shared log · [x] O9.3 Makefile/CI wiring ·
      [x] O9.4 floor ratchet

**Done 2026-09-09.** Three suite runs per `make check` became one and two per CI became one.
`TEST_FLOOR` 22 → **3,217** (90 % of the 3,575 `=== RUN` lines the root module runs), a floor that
can finally trip. Dossier in `docs/build-log.md`.

### O11 — Pin golangci-lint  ·  P2  ·  **done 2026-09-09**

Replace `version: latest` with the exact version that passes today (check `golangci-lint version`
locally), and add it to `make workflow-pin-check`'s contract so an unpinned tool version fails CI
the same way an unpinned action does. Also print the pinned version in the `make lint` install hint.

**Files.** `.github/workflows/ci.yml:127`, `scripts/check-workflow-pins.sh` (or whichever script
`workflow-pin-check` runs), `Makefile:91`.

- [x] O11.1 pin · [x] O11.2 guard test

**Done 2026-09-09.** Pinned to **v2.13.2**, verified `0 issues` against this tree.
`make workflow-pin-check` now fails on any `version:` that is not an exact `vN.N.N` and on a
Makefile install hint that names a different one; both mutations trip.

### O12 — Make the size budget a budget, and the README true  ·  P2  ·  **done 2026-09-09**

1. Turn the 12 MB soft limit into a **ratchet**: `BIN_HARD` becomes `max(current release size +
   10 %, …)` recorded in `scripts/check-budgets.sh` and bumped only in a commit that says why.
   Keep 20 MB as the absolute ceiling.
2. Measure the actual stripped build (`make build`) and cold start and put the real numbers in
   `README.md:18` and `site/` (`make site` checks the landing page; extend it to assert the README
   and site quote the same figure).
3. Add `go tool nm -size -sort size` top-30 to `docs/build-log.md` once so the next person knows
   where the bytes are; if `net/http` + TLS dominate, that is the accepted cost and the note says so.

**Files.** `scripts/check-budgets.sh`, `README.md`, `site/`, `scripts/test-site.sh`.

- [x] O12.1 ratchet · [x] O12.2 measured claims · [x] O12.3 size map

**Done 2026-09-09.** The stripped build measures **9,507,938 bytes = 9.07 MB**, so the 12 MB soft
warning had been hiding 3 MB of growth and "under 9 MB" in `README.md` and six site pages was
false. `BIN_BASELINE` + 10 % is now the failing gate, 20 MB the absolute ceiling; the claim reads
"under 10 MB" everywhere and `scripts/test-site.sh` asserts README, every site page and
`BIN_BASELINE` agree. Cold start p50 **8.7 ms** from `make budgets` here (soft 20 / hard 30). Size map and the
accepted-cost note in `docs/build-log.md`: kolkrabbi's own code is 11.2 % of the sized symbols,
`net/http` + crypto + Unicode tables 15.5 %, the rest runtime and reflect metadata.

**2026-10-07 release follow-up:** Linux V43 crossed the old Darwin-seeded ratchet
(10,760,376 bytes vs 10,458,731). The size-map was rerun and the baseline explicitly
rebased to that actual Ubuntu build; +10% and the 20 MiB ceiling remain. The public
claim is now under 11 MiB and budgets compare the actual build to it, closing the
old baseline-only blind spot. Larger local Go 1.26.4 Linux cross-build is 10.64 MiB.
See the dated build-log entry for accepted feature costs, measurements and CI evidence.

### O15 — Errors, not panics, for a bad session ID  ·  P3  ·  **done 2026-09-09**

`path()`, `CooldownsFile()`, `CkptDir()` panic on an invalid ID. `Load` validates before
constructing, so the panic is unreachable from disk today, but any future constructor that forgets
`validateSessionID` turns a corrupt file into a crash. Change the three to return `(string, error)`
or validate once in a private constructor and make `Session.ID` unexported-settable. Pick the one
with the smallest diff (probably: validate in every constructor, keep the panics as
`panic("session: unvalidated ID; construct through New/Load")` with a test that every constructor
validates).

**Files.** `internal/session/session.go`, callers in `internal/cli/cmd_sessions.go`.

**Resolution (2026-09-09).** Took the second option the section names, because it is the
smaller diff by a wide margin: `path()`/`CooldownsFile()`/`CkptDir()` keep their `string`
signatures, so `cli/run.go`, `cli/slash.go`, `cli/cmd_sessions.go` and `engine` are untouched.
An invalid ID is already an *error* everywhere it can actually arrive — `Load`, `Save`, `Delete`,
`CompactionArchives` all return one — and what remains is a single `mustValidID` helper whose
panic now names the fix (`session: unvalidated ID; construct through New or Load`). The claim
that makes this safe is now enforced rather than remembered: `TestTheListOfConstructorsIsComplete`
parses the package and fails if any exported function returns a `*Session` without a case in
`TestEveryConstructorValidatesTheID` (verified by deleting `Latest` from the list and watching it
fail). `New` validates the ID it mints.

- [x] O15.1  ·  **done 2026-09-09**

**Phase 1 exit.** O1, O2, O9, O11, O12, O15 ticked; `bench/baseline.txt` shows O1 and O2 moved;
`make check` green and measurably shorter.

---

## Phase 2 — Medium (one to three days each, a small design decision each)

### O3 — Save the transcript once per boundary, not once per message  ·  P1  ·  **done 2026-09-09**

**Problem.** `Session.Save` marshals the whole session with indentation and does temp-write,
`fsync`, rename, directory `fsync` (`atomicfile.go:47-96`). The engine saves after every model
round and every tool round (`agent.go:1488`, `:1577`, `:1634`, plus 13 other sites). A 50-round
agent turn on a multi-megabyte session performs ~100 full rewrites.

**Design decision (recommendation first).**
- **A. Coalesce, keep the format.** `Agent.save()` marks dirty; a `saveNow()` runs at turn end,
  before any tool that mutates files, before every permission prompt, on `/compact`, `/undo`,
  `/new`, on pause, and on exit. Inside the tool loop, save at most once per `Options.SaveInterval`
  (default 2 s) unless the round wrote a file. Format unchanged, resume unchanged. **Recommended**:
  smallest diff, keeps the README promise (every *step* that matters is still durable).
- **B. Append-only journal + periodic snapshot.** Messages appended to `<id>.journal.ndjson` with
  one `fsync` per append; the JSON snapshot rewritten at turn boundaries; `Load` replays journal
  over snapshot. Faster still, but a second on-disk format, a migration, and every session tool
  (`sessions export`, `fork`, `search`, `doctor`) learns the journal. Defer unless A is not enough.
- **C. Drop `MarshalIndent` for `Marshal`.** Cheap, cuts bytes ~30 %, but `sessions export` and
  humans read these files; keep indentation, or indent only in `export`.

**Steps (A).**
1. `BenchmarkSave` (O0.3) first.
2. Introduce `Agent.markDirty()` and `Agent.flush(reason)`; replace the 16 `a.save()` call sites
   with one or the other, table-driven: which reasons flush immediately, which mark.
3. `atomicfile.Write` gains `WriteOptions{SkipDirSync bool}`; the interval save uses it and the
   boundary save does not (a rename's durability only matters at a boundary).
4. Test: a session that is killed (SIGKILL, via `TestMain` re-exec) mid-tool-loop resumes with
   the last flushed boundary and the interrupted tool call repaired — the existing repair code at
   `agent.go:780-808` is the safety net; prove it holds with a flush interval of 1 h.
5. `-race` on `engine` and `session`; `save_race_test.go` extended for the dirty flag.

**Files.** `internal/engine/agent.go`, `internal/engine/{chain,pause,undo,resume,compact,orchestrator}.go`,
`internal/session/session.go`, `internal/atomicfile/atomicfile.go`.

**Success.** Saves per 50-round turn ≤ 50 → target ≤ 10 with file writes; `BenchmarkSave` itself
unchanged (the win is call count, not per-call cost); README's "auto-save after every step" still
true for steps that change files or need a prompt.

**Risk / rollback.** A crash between two interval saves loses up to one interval of chat-only
messages. Bound it at 2 s and flush before every user-visible prompt. Rollback: set the interval
to 0, which restores save-on-every-call.

**Result (2026-09-09, option A as recommended).** A 50-round turn went from **102 writes to 2**
(1 durable + 1 interval), against a target of 10. Measured by
`TestAFiftyRoundTurnWritesTheSessionAtMostTenTimes`, which counts the port's own calls, and
reproduced at 102 by flipping the rollback switch (`SaveInterval: -1`) in the same test harness.
`BenchmarkSave` is unchanged, which is the point: the win is call count, not per-call cost
(`bench/o3-save-after.txt`).

**The target is met for the loop the plan describes and deliberately not for a turn that writes a
file every round**, which still costs ~101 writes. Two flushes bracket a file-mutating round — the
tool call before the tree moves, the result after it — because /undo pairs a checkpoint with a
transcript position, and coalescing across a file mutation would leave a checkpoint for a turn the
transcript never mentions. Coalescing buys nothing there and durability costs everything; the
ordinary turn, where most rounds read, is where the hundred writes were.

**Durability proved, not asserted.** `TestAKilledToolLoopResumesFromTheLastFlushedBoundary` re-execs
the test binary, lets it write a file, and SIGKILLs it from `PostWrite` — the window between the
tree changing and the result being recorded — with `SaveInterval: time.Hour`, so nothing on disk can
be there because an interval elapsed. The parent finds the file written, the transcript holding
exactly system + user + the assistant's tool call, and `engine.New` repairing the dangling call.
Removing the one line `a.flush(saveFileWrite)` from `preWrite` makes it fail with *no session file
at all*, which is the regression this leaf could have shipped.

**Found on the way.** `Session.Save` stamped `UpdatedAt` outside `messagesMu` while marshalling
inside it. Two concurrent saves raced on that field; one saving goroutine in the old race test hid
it, and O3's second kind of save exposed it. Fixed by stamping inside the lock.

- [x] O3.1 bench (O0.3) · [x] O3.2 dirty/flush table · [x] O3.3 dir-sync option · [x] O3.4 kill test ·
      [x] O3.5 gates + dossier  ·  **done 2026-09-09**

### O5 — Ratings without reading the whole log  ·  P2  ·  **done 2026-09-09**

**Problem.** `RatingsByModel` loads every record in `stats.jsonl` (`stats.go:126`) and folds it via
`Aggregate`; startup calls it from `run.go:830` and again from `candidates.go:29`. The file grows
by one line per model call forever.

**Steps.**
1. Call it once: compute in `newAgent`, pass the map to the candidate ranking.
2. Cache the fold: write `ratings.json` beside `stats.jsonl` with `{offset, modtime, ratings}`;
   on load, if the log is unchanged reuse, else fold only the bytes after `offset` (ratings are
   an associative fold per model, so partial re-fold is exact). Invalidate on `/rate` writes.
3. Keep `kolk stats` reading the whole log; it is a report, not a startup path.

**Files.** `internal/stats/ratings.go`, `internal/stats/stats.go`, `internal/cli/run.go`,
`internal/cli/candidates.go`.

**Success.** `BenchmarkRatingsByModel/20k` warm path < 1 ms; startup with a 20k-record log within
1 ms of an empty log.

**Risk / rollback.** A stale cache after a hand-edited log; the `modtime+size` check covers
edits; `kolk doctor` gets a "ratings cache rebuilt" line. Rollback: delete `ratings.json`.

**Result (2026-09-09).** One fold per process, and the fold itself cached in `ratings.json`.
`BenchmarkRatingsByModel/20k` went from **101.8 ms to 275 µs** warm (370×, `bench/o5-ratings-after.txt`),
`/1k` from 5.15 ms to 34.6 µs; startup did it twice, so a 20k-record log cost ~204 ms before
drawing anything and now costs one `stat`, one small read and no parse of the log at all. A cold
re-fold is 51.8 ms and happens after a `/rate`, an edit, or a first run.

**One correction to the plan.** "Ratings are an associative fold per model, so partial re-fold is
exact" is not true on its own: a rating joins *backwards* to every call of its turn, so a call
appended for a turn already rated changes an average with no new rating line in sight. The cache
therefore carries the rated turns as well as the averages, and the forward scan of the appended
bytes falls back to a whole-log fold when it meets a rating **or** a call of a rated turn.
Everything else — a call for an unrated turn, which is what a running session appends all day —
contributes nothing to this fold and is skipped without touching the numbers. `/rate` deletes the
cache on its way past (in `Append`, the one door every writer of a rating goes through), and the
`size + modtime + offset` check catches a rating another kolk appended.

**Kept honest by** `TestTheCachedFoldEqualsTheColdFold`, which folds a 160-record log after every
single append with the cache in place and compares it to the same log folded once from cold.

The rated turns are stored as `json.RawMessage` and decoded only when the forward scan needs them:
they are the only part of the file that grows with the log, and decoding 4,000 turn ids into
strings on every warm read cost 2.4 ms of the first 2.9 ms measurement.

- [x] O5.1 · [x] O5.2 · [x] O5.3  ·  **done 2026-09-09**

### O6 — `kolk -r` without unmarshalling every session  ·  P2  ·  **done 2026-09-09**

**Problem.** `LatestForDir` → `List` → `Load` reads and decodes every `<id>.json` (`session.go:395`).
With a few hundred sessions of a few hundred KB each that is tens of MB of JSON per resume, and
`kolk sessions`, `doctor`, and the serve session picker do the same.

**Steps.**
1. Order by `os.ReadDir` modtime first and stop at the first session whose `CWD` matches — but
   `CWD` needs the decode, so:
2. Write a small header file per session, `<id>.meta.json` (`ID, Title, CWD, UpdatedAt, Model,
   MessageCount`), updated inside `Save` (it is a few hundred bytes; no `fsync` needed, the session
   file is the source of truth). `List` reads metas, falls back to the full decode for a session
   with no meta (migration path), and `Load` is only called for the one chosen.
3. `sessions list/search` use metas; `search` on message text still decodes, but only the
   candidates whose title did not match.

**Files.** `internal/session/session.go`, `internal/session/overview.go`, `internal/cli/cmd_sessions.go`,
`internal/cli/serve_session_pick.go`, `internal/cli/cmd_doctor.go`.

**Success.** `BenchmarkLatestForDir/200` under 5 ms; `kolk -r` resume time flat in session count.

**Risk / rollback.** Meta drift from the session file: `Save` writes both, `doctor` verifies and
repairs. Rollback: ignore metas (`List` still works from full decode).

**Result (2026-09-09, step 2 as recommended).** Each save writes `<id>.meta.json` beside the
transcript; `List` returns `[]session.Meta` read from those headers, deriving one by a
count-only decode for a session written before they existed, and `Load` is called for the single
session actually chosen. `BenchmarkLatestForDir/200` went from **203.8 ms to 4.95 ms** (median of
five, range 4.74–5.87 across eight runs at load average ~6.7; `bench/o6-sessions-after.txt`), and
`/10` from 14.8 ms to 1.10 ms.

**Flat, with the slope named.** Resume is now dominated by the one transcript it decodes (~1 ms at
200 KB); what remains per session is ~21 µs of header reading, against ~1 ms per session before.
Truly flat would need a single index file across sessions, which two kolks in two terminals would
have to agree on writing; a header per session has no such question and is the plan's step 2.

**Step 1 was not built, and step 2 is why.** Ordering by `ReadDir` modtime to stop at the first
`CWD` match trades `UpdatedAt` for file mtime as the meaning of "latest", so `kolk -r` and `kolk
sessions` could disagree about which session is newest — for ~2.5 ms, once the headers made the
scan cheap.

**Three fields beyond the six named.** The header also carries `Effort`, `Connector` and `Pause`,
because the dashboard's cards show the first two and `kolk doctor` lists every paused session on
the machine — and a field the header lacks is a field that costs a full decode, which is the whole
point. It is still a few hundred bytes, and the test holds it under 2 KB.

**The header costs 0.3 ms per save, not 4 ms.** Written atomically but with neither `fsync`: it is
derived from a transcript that was written durably, so a power cut costs a stale line in a listing
and nothing else. With the file `fsync` it cost 4 ms on every save of a 100 KB session — half the
save — which is why `atomicfile.WriteOptions` gained `SkipFileSync` beside O3's `SkipDirSync`.
`BenchmarkSave` is otherwise unchanged (100 KB: 6.7–7.5 ms against O3's 6.4–7.2 ms).

**Drift has an owner.** `session.RepairMeta` rewrites a header from its transcript and says whether
it had to; `kolk doctor` runs it over every session in a new `sessions` section, which is also
where an older session directory gets its headers written for the first time.

`sessions search` asks the header first and decodes only the candidates whose title did not match.

- [x] O6.1 · [x] O6.2 · [x] O6.3  ·  **done 2026-09-09**

### O7 — Bounded spill replay on resume  ·  P2  ·  **done 2026-10-28**

**2026-10-07 disposition: design work remains, not a release blocker.** O1 already bounds
normal spill growth at 64 MiB (plus the retained-window rewrite). Opening currently validates
the complete persisted stream, including session identity and prefix corruption. A tail-only
scan would silently stop checking that prefix. Keep the current implementation until a
validated index/integrity design preserves those guarantees; do not mark O7 implemented.
**Resolved 2026-10-28:** the scheme in `docs/spill-index-design.md` preserves all four
guarantees under the owner's accepted recommendation (hash check of the whole file at
open), and O7 is done — see the leaf results below.

Once O1.4 caps the spill file this mostly solves itself. Remaining step: on open, seek to the
last `MaxBytes` of the file (or the last N frames) instead of decoding from the start, and set
`latest`/`lastTime` from the final frame. Requires a frame-aligned backward scan: read the tail
chunk, drop the partial first line, decode the rest.

**Files.** `internal/bus/bus.go:152-180`, `internal/bus/spill_test.go`.

- [x] O7.1 — measured and the index/integrity scheme built and validated, 2026-10-28 (below); the tail scan is the remaining step and stays open.
- [x] O7.2 — the tail scan built under the owner's accepted recommendation, all four guarantees preserved, 2026-10-28 (below).

**Result (2026-10-28).** `BenchmarkSpillReopen` puts numbers on the resume cost at
the existing cap (56,545 frames, 64 MiB, Apple M3): opening the journal decodes
the whole file — 1.22 s before the leaf, 0.69 s after it, because the recovery
loop now takes frame bytes from the new indexed reader instead of re-encoding
every envelope to learn its length — while hashing the same file once costs 26 ms
and decoding only the last 8 MiB window costs 82 ms. The design, format and
guarantee analysis live in `docs/spill-index-design.md`. The scheme is now
maintained and validated everywhere with **no read path changed**: the writer
appends one 52-byte record per frame (`seq | offset | length | SHA-256`) beside
the spill file, open reconciles the index against the frames it just decoded
(complete ⇒ untouched, lagging ⇒ extended, torn/foreign/absent/disagreeing ⇒
rebuilt; records for bytes the file no longer has are never trusted), rotation
rebuilds it with the rewritten window, and an index that cannot be maintained
never fails the journal. Its guarantees are held by adversarial tests in
`internal/bus/spillindex_test.go` — maintained across reopen, rebuilt when
missing/torn/garbage/foreign, extended when lagging, rebuilt when a covered
frame or a record is edited, rebuilt when the file lost frames the index still
describes, rotation-consistent — plus the first explicit pins of the baseline:
a corrupt prefix, a foreign session and a torn tail still refuse the open
(`internal/bus/spill_test.go`, `spillindex_test.go`). At leaf-1 close the tail
scan itself was **not** implemented: open and replay still decoded the whole
file, and flipping them to the index waited on the owner's decision the design
doc ends with — whether the deep prefix gets the 26 ms hash check at open
(recommended) or is trusted to the writer's attestation and verified only at
use.

**Tail scan (2026-10-28, leaf 2).** The owner answered "continue" to the design
doc's recommendation, so open now hashes, not parses, the deep prefix. With a
complete index that covers the file exactly, `recoverThroughSpillIndex`
(internal/bus/spillindex.go) streams one SHA-256 pass over the whole file —
every record's digest proven against the bytes that are there — then decodes
only the retained window the records promise; any doubt answers false without
touching state and the unchanged full decode runs as the fallback, reconciling
the index from what it proved. `readSpillAfterIndexed` serves replays by
seeking to the first record past the cursor, refusing expired cursors from the
records alone, and verifying each served frame's digest, sequence and session;
a frame changed after the index was built fails loudly instead of being
delivered. Measured at the same cap (`BenchmarkSpillReopen`): **open 128 ms**
(hash 29 + window decode 85 + index read) against 944 ms for the full-decode
fallback and 1.22 s before O7 began. The guarantees hold their shapes: prefix
corruption is still detected at open — a digest mismatch falls back to the
decode that refuses — session identity is checked per decoded window frame
and per served frame, cursor expiry compares the first indexed record exactly
as the full decode did, and replay returns exactly the frames after the
cursor, now verified. The boundary tests live in
`internal/bus/spill_tail_test.go`, including the deliberate collusion probes:
a prefix corrupted *and* re-attested to the index proves open really skips
the prefix — and that even that colluding index cannot make replay deliver a
frame that does not decode or belongs to another session. O7 is done.

### O8 — Discover vendors when it matters, not on every start  ·  P2  ·  **done 2026-09-09**

**Problem.** `refreshVendorCatalogsInBackground` runs on every `newAgent` (`run.go:226`) and spawns
each enabled vendor CLI (`codex --version`, `codex debug models`, …) with a 15 s bound each; it
then rewrites `vendor-models.json` whenever any vendor answered (`model_discovery.go:229`), even
if nothing changed. Background or not, it competes with the first turn for CPU and disk, and it
churns the file's mtime.

**Steps.**
1. Stale-while-revalidate with a TTL: skip a vendor whose catalog was fetched less than
   `vendorCatalogTTL` ago (default 6 h; the gateway catalog already has this shape) unless
   `--refresh`, a login, or a `VendorVersion` mismatch (cheap: `codex --version` only) says
   otherwise.
2. Compare the new catalog to the stored one and skip `SaveVendorCatalogs` when equal.
3. Start the background discovery **after** the first prompt is shown and yield to the turn: run
   it on a goroutine that checks `ctx` and pauses while a turn is streaming (a single atomic flag
   the agent sets).

**Files.** `internal/cli/model_discovery.go`, `internal/provider/vendor_catalog_store.go`,
`internal/cli/run.go:226`.

**Success.** A warm start spawns zero vendor processes; `TestStartupDiscoversEveryEnabledConnectorInTheBackground`
becomes "…OnceUntilStale"; `vendor-models.json` mtime unchanged across warm starts.

**Risk / rollback.** A vendor that renames a model inside the TTL is seen up to 6 h late; the
first turn's `unrecognized_model` path (F4.3) already marks it `gone` on contact. Rollback: TTL 0.

**Result (2026-09-09).** A warm start spawns **zero** vendor processes and leaves
`vendor-models.json`'s mtime alone, held by
`TestStartupDiscoversEveryEnabledConnectorOnceUntilStale` — the rename the plan asked for — which
maps two vendors, starts again inside the window and asserts both the call counts and the mtime,
then moves the clock past `vendorCatalogTTL` and watches both vendors be asked again.

**The version-mismatch escape hatch was deliberately not built.** Reading a vendor's version means
running `codex --version`, which is a process — and "a warm start spawns zero vendor processes" is
this leaf's own acceptance. A vendor that renames a model inside the six hours is seen late by
`/models` and immediately by a turn, which still marks the row `gone` on contact (F4.3). A login and
`kolk models --refresh` bypass the window entirely, which is what a person saying "now" should do.

**The no-op save pays off per turn, not per start.** `recordVendorModelOutcome` re-verifies the
model the turn just ran on, which for every turn after the first is the same document — rewritten
with an `fsync`, a rename and a fresh mtime, once per turn. `SaveVendorCatalogs` now compares the
bytes it would write against the file and returns without writing when they match, which covers
that path and every other caller at the cost of one read of a small file.

**Yielding needed one flag and no new plumbing.** `engine.Agent` counts its running turns in an
`atomic.Int32` and answers `TurnActive()`; the background refresh takes that method as its `busy`
func and waits 250 ms at a time before each vendor, giving up if the run ends. A counter rather
than a flag because a continuity hop re-enters `RunTurn` and a flag would clear on the inner
return. The refresh itself moved from the middle of `newAgent` to its end, after the agent exists,
so the flag can never be read before there is one.

- [x] O8.1 TTL · [x] O8.2 no-op save · [x] O8.3 yield to the turn  ·  **done 2026-09-09**

### O10 — A faster, parallel, race-checked suite  ·  P2

**Problem.** 37 `time.Sleep` in tests, none of them behind a clock abstraction; no `t.Parallel`;
CI never runs `-race`; no coverage number exists.

**Steps.**
1. From O0.7's slowest-twenty list, replace each `time.Sleep` with a channel, `sync.WaitGroup`,
   `context` cancellation, or the existing `FakeClock` (reported unused — this is its job). Where
   a sleep is a *timeout*, keep it but make it the failure path only.
2. Add `t.Parallel()` package by package, starting with the pure ones (`protocol`, `provider`,
   `stats`, `session`, `bus`, `diff`, `redact`); anything touching `os.Chdir`, `t.Setenv`, or a
   fixed port stays serial and says why in a comment.
3. CI: add `go test -race ./internal/engine/... ./internal/cli/... ./internal/provider/...
   ./internal/shell/... ./internal/bus/...` as its own job on Ubuntu (macOS `-race` is slow; skip).
4. CI: `-coverprofile` on the Ubuntu test job, upload as an artifact, print the total. No third-party
   coverage service, no badge, no threshold in the first leaf; add a ratchet floor in a second leaf
   once the number is known.
5. `cmd/kolkd` and `cmd/kolk-mock` (O17): one smoke test each (`--help` exits 0; mock serves a
   scripted turn on a loopback port).

**Files.** the 23 test files, `.github/workflows/ci.yml`, `cmd/kolkd/main_test.go`,
`cmd/kolk-mock/main_test.go`.

**Success.** Wall time of `scripts/test.sh` halved from the O0.7 baseline; `-race` green on every
push; coverage number in the build log.

**Risk / rollback.** Parallel tests expose real races — that is the point; each one found is a
finding for the ledger, not a reason to serialise. Rollback per package by removing `t.Parallel()`.

- [x] O10.1 sleeps · [x] O10.2 parallel · [x] O10.3 race job · [x] O10.4 coverage · [x] O10.5 cmd tests
- O10.6 cli isolation (owner's d2, 2026-10-29): [x] O10.6a env seam · [x] O10.6b fixture · [x] O10.6c parallel

**2026-10-07 partial closeout.** Ubuntu CI now runs the full root-module race suite with coverage
and uploads a 14-day report through a SHA-pinned action. Local race+coverage passed, total 83.6%.
An isolated RLIMIT_FSIZE failure test now restores the limit before Go writes its report; the
actual EFBIG classification assertion remains. Real executable smoke tests cover daemon help
and the mock's tool-call/final-reply sequence on an ephemeral loopback port (O17 complete).
The new contract was red (5 missing checks) before CI wiring and now passes 57 checks.
Independent review verified the workflow and instrumented disk-failure helper. Sleep removal,
package-by-package parallelization and the wall-time target remain open; no halving is claimed.

**O10.1 done 2026-10-28: synchronization sleeps became readiness; scenario windows stayed,
documented.** Remeasured first, and the remeasure says the slowest tests are real work, not
sleeps: the top three (TestListStopsAtTheWalkBudgetInsteadOfTraversingAHomeDirectory 23.09 s on
a 30,060-entry fixture walk — 17.48 s in the O7 baseline, so variance moves it more than any
sleep did; TestEscape8_GoTestInsideRootPasses 12.65 s running a real `go test`;
TestRound4CancelledTurnKilledByCloseIsNotRetired 10.33 s driving real children through the
kill ladder) contain no synchronization sleep. What was synchronization is now structural:
`ManagedProcess` and `LinesProcess` gained `ExitedChan() <-chan struct{}` — close-once on the
reap, nil contracts mirroring each type's own `Exited`, RED-first test that walks a shortened
`closeGrace` kill — and six exit-poll loops select on it instead of sampling (the three agentcli
roundN waits, round2's inline wait — which now fails loudly at its deadline where the old loop
proceeded blindly — and three shell polls). The new-session sleeps became readiness or proof:
the 20 ms drawer sleep is both-drew channels closed before the swap, and the two 50 ms
post-swap sleeps are removed as provably dead, because `ResumeWait`, `ProbeLimit` and the pause
restoration all run on the one goroutine `QuiesceResume` cancels and joins inside
`ReplaceSession`. Kept, each with its why in-test: round4's 100 ms leak-detection and 500 ms
parked-reader windows, WholeLifetime's deliberate 50 ms no-ordering window, and
capture_followup's 100 ms decision window — the O7 flake class — whose causal chain is now
spelled out: admission closes before Close is entered, the sibling can only finish after that,
so the window provably never fires in the green path, and no signal marks the scheduler's
decision point, so the window stays time. Measured: StopsThePreviousPausesWatch 0.07→0.00 s,
JoinsADeliveryInFlight 0.05→0.00 s, KilledOnAFailedRead 0.71→0.61 s. Focused race
shell+agentcli+engine GREEN; full `make check` exit 0: 5,282 tests over the floor 4,662.
O10.2 carries the halving target; nothing here claims it.

**O10.2 part 1 done 2026-10-28: the seven pure packages run parallel; cli holds the wall.**
Baseline: the suite's critical path is `internal/cli` at 78.65 s native; the pure seven hold 10.40 s
together, all inside cli's shadow. 597 top-level test funcs across protocol, provider, stats,
session, bus, diff, redact now open with `t.Parallel()`, each package verified under
`-race -shuffle=on -count=2` (parallel, order-independent, race-clean). The hazard sweep caught two
things a mechanical pass would have shipped: Go 1.24's `t.Chdir` (which the `os.Chdir` grep misses —
that session test stays serial with its why-comment), and `provider/limit_test.go`'s pre-existing
committed parallel calls (the O0 "zero t.Parallel" note is stale; the doubled inserts collapsed).
Measured native, the seven went 10.40 → 5.47 s; the suite wall is unchanged and no halving is
claimed — cli's env/cwd-mutating tests hold only 7.33 s of its 78.7 s, so its ~71 s of parallel
candidates are the halving, and cli's file-by-file conversion is O10.2's remaining work.
*(That estimate was direct-mutation math; part 2's measurement below supersedes it.)*

**O10.2 part 2 done 2026-10-28: cli's clean tests run parallel; the halving is the owner's to
unlock.** The taint is transitive: `isolateHome`'s `t.Setenv(KOLK_*_DIR)` sits under `newTestApp`,
`replFixture` and `storeFirstRunKey`, and the fixture layer carries 523 of cli's 628 tests into
serial — measured 37.63 s of the ~50 s warm wall. Process env has no per-goroutine form, so
`t.Setenv` tests cannot be parallel inside one process, and cli's tests exercise unexported
internals, so they cannot split into other packages to get separate processes. The clean pool is
105 tests holding 0.37 s; those now open with `t.Parallel()` (45 files, the inserted set
diff-matched 1:1 to the per-test classification), the serial rule documented once at
`isolateHome`, order-independence proven green on `-shuffle=on` before the conversion, then green
under `-race -shuffle=on -count=2` and full `make check` (5,282 tests). The wall is unchanged and
no halving is claimed. The halving this item carried exists only through an isolation redesign
that does not travel through process env — per-app dirs, child-env injection for the subprocess
tests; ~90 `isolateHome` call sites in 29 files — measured and queued as an owner decision to
raise with O4. The remaining O10.2 packages (shell, agentcli, projectfiles, local, engine,
checkpoint, keystore, arch) are per-test classified next; they improve focused per-package runs,
not `make check`'s wall, which stays cli's until that decision.

**O10.2 part 3 done 2026-10-28: shell's clean tests run parallel; the race gate caught the one
writer the hazard list missed.** Classification per test over the full helper closure with a
shell hazard set naming the known global writers (closeGrace, sandboxExecPath, landlockABIProbe,
overrideMechanism) proved 81 of 102 tests clean (23.77 s) against 21 serial (6.77 s);
order-independence was green on `-shuffle=on` before the conversion, the 81 inserts
diff-matched 1:1 across 28 files, and the plain focused wall halved: 30.831 → 14.578 s. The
`-race -shuffle=on -count=2` gate then went RED with one race — groupChild's ladder-grace read
at exec_unix.go:62 against shortLadder's write from TestLinesProcessCancelKillsTheWholeProcessGroup,
the only grace-writer `startMock`'s `t.Setenv` taint didn't also cover — which is the gate doing
its job: the fix reclassified that one test serial (80 inserts remain), and a sweep of every
production package var proved the writer set complete (gitIdentity, the suspected slice-writer,
has zero test mentions; all eight failing tests were "race detected during execution" cascade).
Green after: plain 11.991 s, race/shuffle/count=2 23.236 s, full make check exit 0 (5,282
tests). The structural lesson for the remaining packages (agentcli, projectfiles, local,
engine, checkpoint, keystore, arch): derive each hazard set from the package's production
globals, helper-mediated writes included. These speed focused runs only; `make check`'s wall
stays cli's until the isolation decision.

**O10.2 part 4 done 2026-10-28: agentcli's clean tests run parallel; the hazard set is now derived
from the package's globals, and the gates were green on the first run.** Classification with a
write regex built from every production package var (zero test writes; agentcli's globals are
static tables) plus the standing classes found 158 of 164 tests clean — the six serial are
exactly the direct t.Setenv PATH vendor-stub tests. Order-independence proven first on untouched
-shuffle=on (21.544 s vs 22.030 s plain baseline); 158 inserts across 25 files diff-matched 1:1,
every file untagged. The 100 ms leak window sits in a serial test; the 500 ms parked-reader window
held green through both gate runs. Pools: 157 passing clean tests hold 21.11 s vs 0.60 s serial;
the new wall floor is TestRound4CancelledTurnKilledByCloseIsNotRetired at 10.25 s, and the
converted wall halved: 22.030 → 11.214 s. Gates green first run — plain 11.214 s,
-race -shuffle=on -count=2 23.777 s, full make check exit 0 (5,282 tests). Remaining packages:
projectfiles, local, engine, checkpoint, keystore, arch — same discipline, one per firing.

**O10.2 part 5 done 2026-10-28: projectfiles converted — 8 clean of 8, and the honest gain is
small.** The one-file package verified both mechanically (no hazard hits; skipDirs, its only
production global, is a static map) and by full hand-read: every test builds its own t.TempDir
tree and calls pure List. Order-independence proven first (untouched -shuffle=on green 2.766 s);
the audit queue's 20.9 s was an older, colder measurement — today's warm baseline is 3.283 s,
single-test-bound (the 2.56 s fixture walk against seven 0.00 s tests). Eight inserts
diff-matched 1:1; wall 3.283 → 2.834 s — the seven instant tests now overlap the walk, no
halving claimed. Gates green first run: -race -shuffle=on -count=2 8.699 s, full make check
exit 0 (5,282 tests). Remaining: local, engine, checkpoint, keystore, arch — one per firing.

**O10.2 part 6 done 2026-10-28: local converted behind an owner-approved budget redesign — the
sandbox overhead now budgets the sampled minimum, immune to suite load.** local classified 174
tests (173 clean; TestDiscoverHostIgnoresOLLAMAHOST serial on t.Setenv), order-independence
proven first (untouched -shuffle=on 12.465 s), 173 inserts across 27 files diff-matched 1:1,
GOOS=linux vet green. Its own gates green: plain 12.382 → 5.197 s, -race -shuffle=on -count=2
16.742 s. The first full make check went RED on shell's overhead budget at p50 112.8 ms
in-suite vs 10.9 ms alone — O10.2's parallel pools colliding with O9's one-run budget pipeline
(check-budgets.sh enforces the same in-suite line, and the contention is cross-package, so
serializing the test in shell could not fix it). The owner's "continue" took the recommended
min-of-21 sampling: the enforced number is now floorOf(boxed) − floorOf(bare) with the two
classes interleaved so both share load windows, the medians kept in the log line for diagnosis,
check-budgets.sh parsing the min, and the contract pinned RED-first in
TestFloorOverheadEstimateIgnoresLoadedRuns (it caught a unit bug in its own first samples).
Two make checks prove causality: budget change alone exit 0 (in-suite min 8.9 ms), local's
pool back in exit 0 (in-suite min 9.3 ms, diagnostic p50s 5.1/21.9). Remaining: engine,
checkpoint, keystore, arch — one per firing, then the O4 gate.

**O10.2 part 7 done 2026-10-28: engine converted — the biggest pool yet, green on every gate.** 689 of
695 tests parallel (six t.Chdir serial, self-protecting; TestMain is a re-exec dispatcher the
classifier excludes by signature — its child never runs tests). Hazard set from the 22 production
globals plus the four static test-file vars, with a generalized target-path write pattern
(G, G[i], G[i].f, G.f, nested chains). Two classifier fixes earned before trusting it: string
literals now stripped before comments (a t.Fatalf message "CanonicalEfforts = %v" was a
false-positive write match; the order fix also removes the //-in-string false-clean risk), and
the diff-match captures names into lexicals ($1 does not survive a groupless match).
Order-independence proven first (untouched -shuffle=on 7.470 s; plain baseline 7.602 s — the
audit's 11.8 s was cold). 689 inserts across 133 files diff-matched 1:1; GOOS=linux vet green.
Converted: plain 7.602 → 2.746 s (the wall was spawn-bound, not CPU-bound);
-race -shuffle=on -count=2 green 5.839 s first run. Full make check exit 0: 5,283 tests, zero
errors, and the budget floor held at in-suite min 11.6 ms under the largest pool yet (p50s
5.5/21.0 carrying the load) — after 8.9 and 9.3 ms under smaller pools, the floor's stability
across three pool sizes is the design's proof. Remaining: checkpoint, keystore, arch — one per
firing, then the O4 gate.

**O10.2 part 8 done 2026-10-28: checkpoint converted — the queue's first ALL-CLEAN package.** 28 of
28 tests parallel: zero production globals, zero test-file top-level vars, no TestMain, no
standing hazard anywhere — the classifier's mechanical verdict agrees with the direct greps, and
with no root hazard the fixpoint had nothing to propagate. Order-independence proven first
(untouched -shuffle=on 3.925 s; plain baseline 5.171 s — the audit's 9.8 s was cold). 28 inserts
across 7 files diff-matched 1:1; GOOS=linux vet green. Converted: plain 5.171 → 1.491 s;
-race -shuffle=on -count=2 green 3.614 s. Full make check exit 0: 5,283 tests, zero errors,
in-suite budget min 8.3 ms (p50s 3.5/13.8) — the floor series now 8.9 → 9.3 → 11.6 → 8.3 ms
across four pool shapes. Remaining: keystore, arch — one per firing, then the O4 gate.

**O10.2 part 9 done 2026-10-28: keystore converted — the second ALL-CLEAN package.** 27 of 27
tests parallel. Production globals: 11 names (eight sentinels, ErrLocked, ErrTimeout, providerEnv —
a static map only read); no test-file vars, no TestMain; the only hazard-shaped text is an
os.Args[0] read in the child-process re-exec, which taints nothing. Order-independence proven
first (untouched -shuffle=on 3.033 s; plain baseline 4.046 s — the audit's 4.7 s was cold). 27
inserts across 4 files diff-matched 1:1; GOOS=linux vet green. Converted: plain 4.046 → 2.772 s
(the rest is real process-spawning work); -race -shuffle=on -count=2 green 8.719 s. Full make
check exit 0: 5,283 tests, zero errors, in-suite budget min 14.0 ms (p50s 5.9/23.7) — the fifth
pool shape: 8.9 → 9.3 → 11.6 → 8.3 → 14.0 ms, all under the soft line. Remaining: arch — one
firing, then the O4 gate.

**O10.2 part 10 done 2026-10-28: arch converted — and O10.2 is complete.** 21 of 21 tests
parallel, the third ALL-CLEAN package (15 static rule-table globals, two static test-file lists,
no TestMain, no standing hazard; its tests only read the repo they parse). The audit's 6.3 s was
the queue's coldest number — arch's real wall is repo walks: plain baseline 18.459 s, untouched
-shuffle=on green 26.361 s. 21 inserts across 3 files diff-matched 1:1; GOOS=linux vet green.
Converted: plain 18.459 → 5.205 s; -race -shuffle=on -count=2 green 64.129 s. Full make check
exit 0: 5,283 tests, zero errors, in-suite budget min 17.9 ms (p50s 10.1/36.2) — the floor
series 8.9 → 9.3 → 11.6 → 8.3 → 14.0 → 17.9 ms creeps upward as pools multiply, every reading
under the soft line, trend recorded rather than smoothed. **Every package in the audit's queue
now runs its process-safe tests in parallel: pure seven + cli, shell, agentcli, projectfiles,
local, engine, checkpoint, keystore, arch, with the overhead budget contention-immune since
part 6.** Next: the O4 gate with the owner (delta-watermark design, cli isolation decision),
then O13, O14, O18, O16 per the audit's order.

**O10.6a done 2026-12-22: cli reads its environment through one seam.** `app.environ` (nil = the
process, which is all production ever runs with) answers every environment read a command makes:
credential chain, base URL, vendor keys, directories (`paths.ResolveFrom`), the host model store
and the environments handed to Ollama and to a restart. It is a list because a lookup function
could not serve the readers that need all of it; the first draft used one and left 12
`os.Environ()` reads and `paths.Resolve()` on the process, so an app holding its own environment
still located the developer's real `~/.config/kolk`. A source guard now fails on any new direct
read. Still the process's own, on purpose: `PATH` lookups, what the terminal declares to `term`,
and what child commands inherit. No speed is claimed: the package is as serial as before (50 s).
O10.6b moves the fixture off `t.Setenv`; O10.6c converts the tests that then qualify.

**O10.6b done 2026-12-22: every cli test holds its own environment.** `testenv_test.go` keeps one
environment per test, found by test name, so `isolateHome`, `setEnv`, `newTestApp` and
`replFixture` agree on it and nothing is written to the process. 71 process-wide `Setenv` calls
became 27, all for what child processes inherit or `internal/shell` looks up, and a source guard
keeps it so. `TestMain` is the net: the test process points at a throwaway profile and the run
fails if anything is written there. It found one test that had been opening the developer's real
profile. O10.6c starts from 464 of 633 tests free of process env and working directory; its known
hazard is the global theme (`tui.SetTheme`, `tui.SetPalette`). **Watch the sandbox budget there:**
the in-suite minimum read 28.3 ms on a loaded machine (hard line 30) and 15.5-20.8 ms in three
uncached runs, against 16.5-18.9 ms before this leaf and 6.2 ms alone. If more parallel tests push
it over, that is the owner's question, not a number to raise.

**O10.6c done 2026-12-22: cli's tests run in parallel, and O10 is complete except for its number.**
445 more tests open with `t.Parallel()` (556 of 634); 78 stay serial for a named reason. The same
binary, alternating on a loaded machine: 44.3 / 44.7 s with parallelism off, 29.1 / 26.9 s with it
on. The sandbox budget held (16.8 ms in `make check`). **The success line, half of O0.7's wall, is
not met:** that baseline was 23.9 s for a much smaller suite, and the root suite now takes 33 s, all
of it cli. What is left there is the serial tests, 16-19 s, mostly restart scenarios that put a fake
vendor CLI on `PATH`; `internal/shell` would have to look programs up in a given environment before
those could move. Next: O13.

**Phase 2 exit.** O3, O5, O6, O7, O8, O10 ticked; a 200-session, 20k-record profile starts and
resumes as fast as an empty one; CI runs the suite once, in parallel, under `-race`.

---

## Phase 3 — Long-term (design first; each is a `docs/plan` conversation or an owner decision)

### O4 — Send the delta, not the transcript, to a resumed vendor conversation  ·  P1

**2026-10-07 safety walk-back.** The design below is historical, not approved implementation.
Its "full replay on any doubt" rule is superseded by the accepted V43 recovery contract:
never replay an accepted unfinished vendor request or silently move its effects to another
model. Continue only through a confirmed, owned vendor conversation at a proven boundary;
otherwise retain the journal and refuse with advice. Any future happy-path watermark must
preserve that rule on hard exit, expired handle, restart and undo. O4 remains design-first,
including its owner decision and benchmark; its old abnormal-path success criterion must not
be used as a release gate. See `docs/v43-resume-snapshot.md` and
`docs/optimization-resume-audit.md` for the current queue.

**2026-10-28 O4.1 measured.** `prompt_bytes_bench_test.go` pins and measures the happy path:
per-turn stdin bytes grow linearly with session length (29,952 B at 10 turns → 392,842 B at
120), session totals quadratically (147.5 KiB → 23,033 KiB over 120 turns, vs 30.6 KiB for the
flat 261 B/turn delta — a ~750× contrast), while the process is resumed on a conversation the
vendor already holds. The O4.0 decision goes to the owner with these numbers in hand.

**2026-10-29 O4.3 adversarial: the matrix is built and the probes taught the guard structure.**
`watermark_adversarial_test.go` holds the cells at the seam the watermark's state lives in: a
killed delta turn retires the conversation and the next turn briefs a fresh `--session-id`
conversation whole (the journal's rule-4 fact set — delivered, not closed, nothing confirmed —
asserted at the source); a restarted backend built by the real constructor resumes the saved handle
(`--resume` asserted) yet replays the whole transcript for its first turn, the delta re-arming only
after the vendor re-confirms and re-closes a turn in the new process (rule 3's fact set at the
source); `/new` — the one retirement that can arrive after a closed turn with the watermark armed —
mints a fresh conversation briefed whole; slices ending at the watermark keep the full replay and
never produce an empty send; and a message at the watermark that is not the vendor's reply rides
the delta instead of being swallowed. Handle expiry and `/undo` below the watermark were already
pinned in `watermark_test.go` — the expiring turn there is itself a delta turn. The journal level
holds by construction and is recorded so: O4.2 changed no engine file and no fact setter, so the
proceed/refuse decision is byte-identical and the rounds 2–6 suites remain its guards. Five
one-line probes measured the bite: the skip-length guard fails exactly the empty-send cell; a blind
skip (content match dropped) fails exactly the ride-the-delta cell; removing the turn-start reset
fails the V43 facts suite (`TestEveryClaudeTurnStartsUnclosed` and three rounds-4/5 tests) — the
same line that makes `prevClosed` false makes the facts prove nothing on a refused turn; trusting a
minted handle as confirmed, and letting the watermark survive retirement, each fail nothing,
because `resumable` is read before the fresh handle exists and every retirement path left the turn
unclosed — those cells are belt-and-braces-plus-architecture, pinned against a future redesign that
reads the handle after minting it or persists the watermark.

**2026-10-29 O4.4 documented.** `docs/plan/04-subscription-backends.md` gains **§4.5 — the delta
watermark**, in the doc that owns the subscription backend design: the O(N²) resend law with its
measured numbers; design A under the V43 contract (what advances the boundary, what the next turn
ships, the reply skip by exact content match); every doubt path keeping the pre-watermark full
replay with the proceed/refuse decision unchanged and byte-identical; where each doubt path is
pinned (`watermark_test.go`, `watermark_adversarial_test.go`); the probe results — which cells bite
and which are belt-and-braces-plus-architecture; the vendor's own compaction interaction (the
delta continues on the compacted conversation, the vendor's own continuity model,
`WarnHistoryTruncated` unchanged); and pointers to the evidence records. The §2.3 `HistoryOwned`
comment and the §4.1 spine diagram now state the delta and cite §4.5; the Status line records the
amendment. **O4 is complete.**

**2026-10-29 O4.0 decided: A — the delta watermark, under the V43 contract.** The owner chose A.
The watermark advances only at a proven boundary: a vendor-closed turn (the vendor's own result
frame, `TurnClosed`) on a confirmed conversation (`ProviderHandleConfirmed`), and it advances to
the transcript length that turn was sent. The next turn sends only the messages after the
watermark — and only when the previous turn closed cleanly. Every doubt path keeps today's
exact bytes: a fresh conversation, an `/undo` rewind below the watermark, or a restart that
never learned the watermark all replay the full transcript at proven-closed boundaries, and
wherever the boundary is not proven the existing V43 refusal decides, unchanged. Unknown
vendor state never falls back to replaying a possibly-accepted request: the proceed/refuse
decision stays exactly the journal's. The owner also approved the cli serial-isolation
redesign (d2: yes — "we need the TUI to be as intuitive, easy to use and UX-UI friendly"),
queued as its own leaf after the O4 watermark leaves.

**2026-10-29 O4.2 implemented.** `ClaudeBackend` carries `vendorSawUpTo`/`vendorReply`,
advanced only by `noteBoundary` after a turn the vendor closed itself; the next turn on a
confirmed conversation ships only the slice after them, skipping the vendor's own reply by
exact content match. `/undo` below the watermark, retirement and expiry reset it to a full
replay at proven-closed boundaries; the retry resends the same delta; a restart replays whole
(today's bytes) until the watermark is persisted. Measured by `BenchmarkHappyPathDeltaTurn`:
**261 wire-bytes/turn, flat at 10/30/60 turns**, against the resend law's 29,952 → 95,932 →
194,902 bytes/turn. `watermark_test.go` holds two RED-first delta tests and three doubt-path
guards that never left green.

**Problem.** `promptFromMessages` sends the whole conversation every turn (`backend.go:136`) even
when the process was opened with `--resume` on a handle the vendor already holds (`:238`). Over a
session that is O(N²) bytes through the child's stdin and into the vendor's context, and for a
metered gateway it is O(N²) *tokens*. The comment explains why: a killed process leaves the
vendor's turn unfinished, and resending is how kolk's transcript stays authoritative.

**Design (owner decision — the trade is cost vs. certainty).**
- **A. Delta on a confirmed resume.** Track `vendorSawUpTo int` (message index) on the backend; on
  a turn where `session.Resumed()` and the previous turn ended cleanly (`stop_reason` observed, no
  `HardExit`), send only messages after `vendorSawUpTo`. On any doubt (hard exit, unusable session,
  fresh handle, kolk restart), fall back to the full replay as today. **Recommended.** Keeps the
  existing safety story; the full replay remains the rule for every abnormal path.
- **B. Always full replay, but compacted.** Reuse `/compact`'s summariser on the vendor prompt when
  it exceeds a byte threshold. Cheaper to build, still O(N) per turn, and the vendor sees a summary
  it did not write.
- **C. Trust the vendor's memory entirely.** Send only the new user message when resumed. Simplest,
  but the comment at `backend.go:130-137` is the record of why that was rejected once.

**Steps (A).** Benchmark bytes-per-turn over a 30-turn scripted session in `backend_test.go`;
implement the watermark; adversarial tests for kill-mid-turn, handle expiry, kolk restart, `/undo`
(which rewinds kolk's transcript below the watermark and must force a full replay); document in
`docs/plan/04-subscription-backends.md`.

**Files.** `internal/provider/agentcli/backend.go`, `session.go`, `translate.go`, `backend_test.go`.

**Success.** Prompt bytes per turn flat in session length on the happy path; every abnormal path
test still sends the full transcript.

- [x] O4.0 owner decision · [x] O4.1 bench · [x] O4.2 watermark · [x] O4.3 adversarial · [x] O4.4 docs

### O13 — Four functions become tables and small functions  ·  P2

Order by leverage:
1. **`newAgent` (`cli/run.go:164`)** blocks every other change to startup (O5, O6, O8 all edit it).
   Split into `resolveEndpointAndKey`, `pickModel`, `openSession`, `openBus`, `buildToolset`,
   `wireSubagents`, `startBackground`, each returning a value that the next consumes; `newAgent`
   becomes ~40 lines of sequence. No behaviour change; the existing `first_run_test.go`,
   `default_model_test.go`, `plan_backend_test.go` are the net.
2. **`validateEventData` (`protocol/events.go:444`)** is a switch over event types; make it a
   `map[EventType]func(json.RawMessage) error` populated in `init`, one validator per event in the
   file that defines the event's data type. `event_catalog_test.go` already enumerates every type,
   so it can assert every type has a validator.
3. **`slash` (`cli/slash.go:183`)**: a `map[string]slashCommand{Run, Help, Aliases}` — the TUI's
   `commands.go` already has a command table; there should be one, shared.
4. **`runConfig` (`cli/cmd_config.go:16`)**: subcommand table, one function per `config` verb.

One function per leaf; each leaf is a pure refactor with `make check` green and no test edited
except to add one. Measure with the O0.8 arithmetic before and after.

- [x] O13.1 newAgent · [x] O13.2 validateEventData · [x] O13.3 slash · [x] O13.4 runConfig
- [x] O13.5 settings bugs the split found

**O13.1 done 2026-12-22: `newAgent` is 46 lines of sequence, from 372.** Its stages are in
`cli/startup.go`: `loadStartupConfig`, `resolveEndpointAndKey`, `openSession`, `pickModel`,
`openSessionStores`, `openBackend`, `engineOptions`, `wireAgent`. They fill one `startup` value
rather than each returning its own, because sixteen of those values meet in `engineOptions`. The
longest stage is that one, 82 lines and nearly all of it a struct literal. The order is behaviour,
so `startup_order_test.go` was written and passed against the old function first. Measured the
O0.8 way, the other three are now `runConfig` 541, `validateEventData` 463, `slash` 461.

**O13.2 done 2026-12-22: `validateEventData` is 7 lines over a table, from 463.** The table is
`eventValidators` in `protocol/events.go`, one validator per event directly below its payload type
(`recovery.failed` in `recovery.go`; usage, score and error wrap the entity validators). It is a
map literal, not filled in `init`, and a validator is also given the event, so it cannot refuse in
another event's name. The longest validator is `validateLog`, 34 lines. `event_catalog_test.go`
now holds that every known event has one. Left: `runConfig` 541, `slash` 461.

**O13.3 done 2026-12-22: `slash` is 9 lines over the command table, from 461.** The TUI's second
table was already gone: it builds its list from `slashCommandTable`. What was left was the switch, so
each row now carries the function that runs it. The commands are in `cli/slash_commands.go`, the
longest 44 lines (`slashMode`). The table is filled in `init`, because `/help` and every usage line
print it. `slashAliases` holds the one unlisted spelling, `/permission`. One line of
`scripts/test-v01-surface.sh` matched the `update` row's source text to its closing brace, so it was
updated to the whole new row. Left: `runConfig` 541.

**O13.4 done 2026-12-22: `runConfig` is 45 lines, from 541.** A table of verbs
(`configCommands`, `cli/cmd_config.go`) and a table of settings (`configKeys`,
`cli/config_keys.go`), where one entry holds how a setting is read, set and removed. Saving is in
one place per verb, and nothing is announced before it succeeds. All four functions are done.

**O13.5, found by the split and left as they were:**
1. `/config set base_url https://user:pass@host` is saved, password in clear, and the next `kolk`
   refuses to start on it. `/config set-base-url` refuses the same URL. Fix first.
2. `auto_restart_after_update` can be set and not removed: `unset` calls it an unknown key.
3. `/config` lists `mode` and `effort`, and get, set and unset call both unknown keys.
`TestEverySettingAnswersEveryVerb` names 2 and 3 as exceptions; the fix deletes them.

**O13.5 done 2026-12-22.** All three fixed, and two were wider than recorded. The password guard
passed any address it could not parse, so a password with `#`, `%`, `/`, `?` or a space in it was
saved by both commands; it is fixed in the guard, which every caller shares. `mode` and `effort`
were never read at startup, so they are now real settings: flag, then the resumed session, then the
settings file, then the default (plan 18 §2.1). `KOLK_MODE` and `KOLK_EFFORT` from that plan are
still not built. O13 is complete.

### O14 — Package boundaries inside `engine` and `cli`  ·  P3

Not a big-bang split. Extract along seams that already exist in file names, one sub-package per
leaf, with `make arch` updated to name each new package's layer:
- `internal/engine/saga` (the `saga_*.go` files, ~2,300 lines) — self-contained already.
- `internal/engine/subagent` (`subagent_*.go`, `orchestrator.go`, `roster.go`, `level_routing.go`).
- `internal/cli/cmd` for the `cmd_*.go` files, leaving `run.go`, `repl.go`, `tui_repl.go`, `flags.go`
  in `cli`.
Stop when `agent.go` is under 800 lines and no package has more than 30 non-test files. Do this
**after** O13.1, which is what makes the `cli` split possible.

- [x] O14.1 saga · [x] O14.2a subagent state · [x] O14.2b status and board in a package · [ ] O14.2c orchestrator (owner to decide) · [x] O14.3a settings (cli/cmd measured and dropped) · [x] O14.3b starting model · [x] O14.3c `openrouter/auto` is not free · [x] O14.3d shortcuts name families · [x] O14.3e seed, smoke model and fast lane · [x] O14.3f the plan a start names · [x] O14.3g one answer is not a list

**O14.1 done 2026-12-22.** `internal/engine/saga` holds the saga: 13 non-test files, 1,898 lines, with
the quality-gate and git ports that only it used. It imports the engine through `RunTurn`,
`FastLaneChat` and `SessionCostUSD`; the engine cannot import it back. `internal/engine` goes from 64
non-test files to 52. Names are unchanged (`saga.SagaState`): dropping the prefix would collide,
since `StatusBlocked` is a chapter's status and `SagaStatusBlocked` the saga's.

**O14.2, measured the same day: not a move.** The six files are 2,178 lines with 42 methods on `Agent`.
They use 78 methods and 50 fields declared in the rest of the engine, and eleven other files use
theirs. A sub-package needs the state separated first, inside `engine`, before anything moves.
`agent.go` is 1,966 lines, so the 800-line goal needs the same kind of work.

**O14.2a done 2026-12-22.** The state is `subagentBoard`, one field on `Agent` instead of seven, in a file
that uses nothing else of the engine. `subagent_status.go` uses nothing of it either, so O14.2b can move
the two of them. O14.2c is the rest: `orchestrator.go`, `subagent_events.go`, `roster.go`,
`level_routing.go` and `subagent_backend.go` still use 78 methods and 44 fields of the engine (50
before), 20 of the methods in `execution.go`, the saved run. Whether the orchestrator is worth a
package at that price is a question to settle before starting it.

**O14.2b done 2026-12-22.** `internal/engine/subagent` holds the states, the phases, the moves allowed
between them and the board: two files, 407 lines. `internal/engine` has 51 non-test files.

**O14.2c, recommendation: leave the orchestrator in the engine.** Moving it takes five files out and would
need an interface of about 78 methods with one implementation, which hides nothing. It is the turn loop
run once per task. What makes `internal/engine` hard to read is `agent.go`, 1,955 lines, and that is
better reduced as O14.2a did it: take one piece of state at a time out of `Agent`. The saved run
(`execution.go`, `execution_pause.go`, four fields under `executionMu`) is the largest left.

**O14.3, measured 2026-12-22: `internal/cli/cmd` is not a move, and is dropped.** The 26 `cmd_*.go` files
hold 198 functions, 125 of them methods on `app`. They use 46 fields, 24 methods and 25 functions of the
rest of `cli`, and the rest uses 43 of their methods. A file prefix is not a boundary. What never reaches
`app`, directly or through what it uses, is: 3,181 of 10,595 lines, most of it helpers beside the one
command that needs them. Three whole files are free of it, one subject each.

**O14.3a done 2026-12-22.** The largest of them is `internal/cli/settings`: one file, 629 lines, one entry
per setting. It needed five names from the rest and gives eight. Its errors are `*settings.Refusal`, which
`runConfig` turns into the usage error. O14.3b is `default_model.go`, which needs one name.
`octopus.go`, 129 lines, needs none and is too small to be worth a package. `internal/cli` has 66
non-test files, so the goal of 30 is not reachable this way: it would take splitting `app` itself, which
is worth doing only where a command needs it.

**O14.3b done 2026-12-22.** `internal/cli/startmodel`, two files, 334 lines: the best free model in the
catalog, what to do when there is none, and a subscription ahead of both. `internal/cli` has 64 non-test
files. Reading who else asks "is it free" found the next two.

**O14.3c, a bug that can bill.** `provider.ModelIsFree` answers yes for `openrouter/auto`. OpenRouter lists it
at -1, which means the price of whatever model it routes to. In the shipped command line that puts it in
the free rotation (8th of 17 on the list of 2026-12-22, 2nd of 2 in the offline seed), so a run whose free
models return 429 can move on to it under the `free` policy, saying "free model rate-limited; rotating".
The model picker shows it as free. -1 is also read as a price: `kolk models` prints "$-1000000.00", and
`promptPrice` in `slotrank.go` ranks a router as the cheapest model there is. Subagents of a session are
not affected today: the roster holds a gateway session's children to its own model.

**O14.3c done 2026-12-22.** `openrouter/auto` is billed everywhere it is asked about, and `provider.KnownPrice` is
the one reader of a catalog price. Found on the way: with no catalog the free rotation is now one model,
the retired llama, so O14.3e also decides what the offline seed should offer.

**O14.3d done 2026-12-22, and cut in three.** What was written down as two small things was bigger. Eleven
shortcuts people type meant retired models, so `kolk -m sonnet` could not work. They name families now.

**O14.3e done 2026-12-22.** The offline list holds OpenRouter's routers and maintained names; the weekly
smoke run uses `openrouter/free`. The plan was to take the fast lane's paid default from the catalog. It
was dropped after looking at the real list: the cheapest tool-capable models there are ones nobody chose, some
of them `:batch` variants, and a title or a summary carries the person's work. The lane goes to a free
model or back to the session's own. Found on the way and fixed: it took a local session's transcript off
the person's own server.

**O14.3f done 2026-12-22.** The name was the visible half. The first answered turn wrote the row's plan over the
sign-in, which turned Claude Max into Claude Pro. Which model a subscription starts on is unchanged
(`claude-haiku` for Claude) and is the owner's to decide; the suggestion is `claude-sonnet`.

**O14.3g done 2026-12-22.** It lasted longer than was written here first: Claude is previewed from OpenRouter's
list, so on a machine without that list every lookup fails and the state never cleared. `Listing` tells a
vendor's list from a record of answers.

### O18 — TUI duplicate blocks  ·  P3

Extract the repeated cancel-and-dismiss sequence in `tui/runtime.go` into one method; confirm the
count with `rg` first (reported ×5). Also fold the reported duplicate helpers (`firstLine`,
`humanBytes` with differing output, hand-rolled `contains`/`min64` on Go 1.25) into one each using
`strings.Contains`, `min`, and a shared `internal/text` helper if one is warranted.

- [x] O18.1

**Done 2026-12-22.** The count was right: five. `awaitOverlay` is the one method, and `keyboardTakenLocked` the one
answer to who has the keyboard, which had six copies that disagreed. `contains` (three), `min64` and `itoa` are the
standard library's. `humanBytes` is `local.HumanBytes`, which counts in KiB and says so. The two `firstLine`s were
not the same function: one is a `strings.Cut` where it is used, the other skips blank lines and stays in `saga`. No
`internal/text` is warranted. Left alone: the two pickers' key handling and drawing, alike but for the effort dial,
the number keys and what Enter does.

### O16 — The scrub and the double encode on the publish path  ·  P3

O1.5 decided that every delta keeps its scrub and that the work belongs inside `redact`.

- [x] O16.1 a gate inside `redact` · [x] O16.2 encode an event once

**O16.1 done 2026-12-22.** The 25.7 µs this was opened on came from 1 KiB of the letter `x`, which begins two key
prefixes: the worst case. One real token cost 0.46 µs. A first-byte gate would have done little, because the first
letters of the shapes and the keywords are most of the alphabet; two bytes skip nine places in ten in prose.
What is left on a long output is `encoding/json` checking and decoding it. A decoder of our own for escapes would
save about 35 µs of 126 on 12 KiB, and is not worth having in the scrubber.

**O16.2 done 2026-12-22.** `Publish` checks the envelope, then numbers and encodes it. O1's other line, 5,000 deltas in
under 10 ms, is met for real tokens: 1.4 µs each is 7 ms. It is not for 1 KiB deltas (68 ms), which no model streams.
Checking an event's payload is now the largest part; `encoding/json` reads it three times. Left alone.

---

## How success is measured

| Metric | Where measured | Baseline (O0) | Target |
|---|---|---|---|
| Bus publish, spill vs memory | `BenchmarkPublish` | measured 67× (3.28 ms vs 49.0 µs) | ≤ 3× — **met 2026-09-09: 1.12×** |
| Tool-args stream, 200 KB | `BenchmarkReadStream/toolargs` | reported 82 ms / 1.05 GB | < 5 ms / < 5 MB |
| Session saves per 50-round turn | counter in `engine` test | ~100 | ≤ 10 |
| Startup with 20k stats records | `BenchmarkRatingsByModel` + `check-budgets` cold start | reported 57 ms | < 1 ms warm |
| `kolk -r` with 200 sessions | `BenchmarkLatestForDir` | (measure) | < 5 ms |
| Warm-start vendor processes | test counter | every start | 0 inside TTL |
| Vendor prompt bytes, turn 30 vs turn 1 | `backend_test` | O(N) | flat on happy path |
| `make check` suite runs | scripts | 3 | 1 |
| `scripts/test.sh` wall time | CI log | reported 57.5 s | ≤ 30 s |
| `-race` in CI | `ci.yml` | none | every push |
| Coverage | CI artifact | unknown | measured, then ratcheted |
| Longest function | O0.8 arithmetic | reported 530 lines | < 120 lines |
| Binary size claim vs measured | `check-budgets`, README | "~5 MB" vs reported 9.4 MB | one number, ratcheted |

Every performance leaf records before/after from `scripts/bench.sh` in `docs/build-log.md`; a
leaf whose target is not met is either reverted or its target is re-argued in this file, in
writing, before it merges.

## Order and stop rules

`O0 → O1 → O2 → O9 → O11 → O12 → O15 → O3 → O5 → O6 → O7 → O8 → O10 → O4 → O13 → O14 → O18`.

- O0 first; nothing else merges without its baseline.
- O1 outranks everything: it is the only P0 and it is on every session's hot path.
- O3's decision was taken on 2026-09-09: option A, coalesce and keep the format. O4 needs the
  owner (cost vs. certainty).
- O13.1 (`newAgent`) may be pulled forward if O5/O6/O8 start fighting over `run.go`.
- Any new P0/P1 found on the way goes into the ledger and the earliest phase that owns its file.
- Stop a leaf and record `[!]` when its benchmark does not move or a gate goes red for a reason the
  leaf did not cause.

## Non-goals

- No new dependency (no SQLite, no benchstat requirement, no coverage SaaS).
- No change to the on-disk session JSON format in this program (O3 option B is deferred; O6's meta
  file is additive and disposable).
- No change to the protocol's event vocabulary or ordering guarantees; O1 changes durability
  timing only, and says so in `protocol/`.
- No prompt-level change to any vendor backend beyond the O4 watermark.
- No package split before O13.1 lands.

## Sources

- File reads and `rg`/`wc` over the tree at v1.3.2, 2026-09-08 (every row in "Verified ground
  truth" names its line).
- `FABLE_OPTIMIZATION.md` F5 (per-turn efficiency, done) and its non-goal "no performance work
  beyond what F5.1 measures" — this file is that work, measured.
- `docs/plan/02-architecture.md` §11 budgets; `scripts/check-budgets.sh`.
- The 2026-09-08 review pass (structure / performance / quality documents, artefacts lost to a
  session limit); its numbers are quoted as "reported" and O0 re-measures them.
