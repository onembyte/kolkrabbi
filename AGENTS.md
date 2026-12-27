# AGENTS.md — kolkrabbi

## Team protocol (multi-agent)

This repo is built by **more than one coding agent at the same time**. Codex is the primary
builder; ox-alpha (Kolkrabbi agent) assists as an independent builder/verifier. Rules:

1. **One checkpoint leaf at a time, one owner.** The current owner is named in
   `CHECKPOINTS.md` under "Active group". Before editing a file, check `git status` and
   file mtimes — if another agent touched it in the last ~10 minutes, coordinate instead of
   overwriting.
2. **Never rewrite another agent's uncommitted work.** If something looks wrong, leave a note
   in this file or run the gates and report results rather than reverting.
3. **Verify independently.** Whoever did NOT write the code runs `make check` (or focused
   tests) before a checkpoint is marked `[x]`.
4. Record evidence (commands + results) under the checkpoint's acceptance section when
   closing it.

## Ownership right now (2026-09-02)

- **V34.1a credential-to-endpoint binding is closed 2026-09-02.** V34.1a.0–.2 were built by Codex;
  V34.1a.3 (adversarial matrix) and V34.1a.4 (walk-back, mutations, independent closeout) were
  completed by the Claude Code session at the owner's request, with the independent reviewer's
  U+0130 finding fixed and re-reviewed CLEAN. **V34.1b child environment minimization is part-done**:
  F2 of `FABLE_OPTIMIZATION.md` (Claude Code session, 2026-09-02) proved both delegated child paths
  scrub a sentinel set and decided the per-task network policy; the `kolk plans login` PTY path
  remains and is unclaimed. V34.0 is closed and V34.1f delegated execution
  capability is already complete; V34.1c–e remain queued. See also `FABLE_OPTIMIZATION.md` for the
  F1–F7 queue that follows F0/V34.1a; **F0–F4 are done** (F4 = the owner's discover-don't-burn
  decision: every vendor's models are mapped on start and on every login, never burned into source),
  and **F5 (per-turn efficiency) is next and unclaimed**.
  C5 progress-log observability remains queued under partial V34.3f. OS-level sandboxing is accepted
  v1 scope but remains unimplemented under V34.1e.**
  Do not label accepted-but-unimplemented sandboxing as shipped, and do not jump to C5 before the
  earlier V34.1/V34.2 boundaries are dispositioned.
- Re-check `git status` and recent mtimes before each further subcheckpoint. The 2026-09-01 baseline,
  Leaf A evidence, and the Leaf B acceptance contract are recorded in `docs/build-log.md` and
  `CHECKPOINTS.md`.
- The 2026-08-26 ownership note is historical. Its P11.6/S10/L13 work has since landed; do not use
  its list of open leaves as the current execution queue. The current forward queue is V34 in
  `PLAN.md` and `CHECKPOINTS.md`.

## V43.5 coordination — 2026-09-25

The owner asked Codex to review V43.5 together with the Claude Code session. Claude's terminal
review T1–T8 in `CHECKPOINTS.md` is the starting point; Codex is verifying it and checking the
routing/continuity integration independently. Codex will not edit Claude's active production files
before coordinating ownership. Findings and claimed follow-up work go in
`docs/v43-5-codex-review.md`; Claude can leave a reply there. This note does not reopen V43.4.

## October continuation — 2026-10-07

Codex owns the V43 recovery closeout and release at the owner's request. No
earlier production-file owner is currently writing this tree. Independent
vendor/TUI/fallback/restart review is CLEAN after October fixes. v1.3.5 ships
05986d1 after green full gates, branch/release CI, independent public signature
verification and Homebrew/installer/updater rehearsals (tap 387c7c5).
`docs/october-release-checklist.md` records that closeout and the next open
correctness leaves. Final docs CI caught a parallel transcript race; patch CI
also exposed a separate recovery-fixture ordering assumption. Both fixes are
closed with independent RED/GREEN evidence. v1.3.6 ships `631cd60` after green
branch CI 37667517349/release 37668047438, authenticated artifacts, tap `3d36f53`
and actual Brew/installer/updater/code/agent rehearsals. Keep published tags
immutable. Credential-free startup is the next open leaf: allow setup before model use.
Do not claim the current fresh `/key` onboarding works: it exits before the
session. Preserve the four-command outside surface and hidden credential input.
No implementation of this new leaf is claimed yet.
The owner-directed effort/model-picker/public-refresh follow-ups now ship in
v1.3.7 at `fe397f9`: branch CI 37692468790 and release 37692924340 GREEN,
independent public signature/archive/tap CLEAN, tap `f9af21d` and real Brew
upgrade/test/TUI plus isolated installer/updater rehearsals passed. The owner
confirmed the source UI works. Fresh credential-free startup remains open;
this UI patch did not implement it. Preserve immutable published tags.
The same checklist is the current execution queue and
`docs/optimization-resume-audit.md` orders explicitly unfinished optimizations.
Historical F5/V34/V43 peer-build-blocker notes above must not override it.
The September 2 unimplemented-sandbox note is also historical: V34.1e.0–.6
closed September 5. Native Bash confinement is opt-in Seatbelt/Landlock;
unsupported platforms and vendor-owned tool loops must not be advertised as
universally confined by Kolk.

## Parallel build split — 2026-10-27

Owner request, same evening: build side by side. **Codex keeps its active
navigation leaf** (the remaining command groups; a full inventory plus the
Enter-on-blank command-palette design is ready for it in
`docs/navigation-inventory.md` — written by the Claude session, no production
code in it). **The Claude Code session owns a separate leaf: the Localia serve
side panel** — automatic `ollama serve` for host-model TUI sessions, its output
streamed into a right-side inspect-style panel. Its files: `internal/local/`
(servelog, hoststart output), `internal/shell/process.go`, `internal/tui/`
(model/controller/runtime panel), `internal/cli/cmd_localia.go`, plus minimal
wiring in `internal/cli/tui_repl.go` and the `localia` row of the slash table —
the last two are Codex-hot right now; the Claude session edits them only when
their mtimes have gone quiet, and never rewrites Codex's uncommitted hunks.

**Closeout, later the same evening:** Codex hit its session limit and the owner
asked the Claude Code session to continue its job and finish the unfinished
leaves one by one. That is done: the serve panel wired and green, Codex's
unverified-login edge independently reviewed CLEAN with two permanent
adversarial tests, the blank-Enter command palette built to the handoff
contract (draft-only, Runtime ownership guards), and `make check` exit 0
(5,242 tests) as the shared gate all leaves were waiting on. Records:
`CHECKPOINTS.md` active group, `docs/build-log.md`. One local commit, no push.
Next open leaves for whoever picks the tree up: fresh credential-free startup
(do not claim the current `/key` onboarding works), the remaining navigation
groups in `docs/navigation-inventory.md`, and the owner questions for bare
`/compact` and `/plan` menus.

**Fresh credential-free startup, 2026-10-27 night (same Claude Code session):
implemented and green.** A first interactive `kolk` with no key now opens the
setup session (banner in the transcript, /key /help /models /exit work with no
provider call, /key attaches the provider to the same session in place);
single-shot/piped runs keep a bounded exit whose recovery path is executable.
The old "exits before the session" behavior is gone — do not reintroduce it
in either direction: corrupt stores, credentialed URLs and env precedence
still abort or override exactly as before. Engine turns without a provider
refuse bounded (`sessionBackendOr`); `New` no longer installs the typed-nil
`Client` as a backend. Full `make check` GREEN; the repo's first real-PTY
session tests live in `internal/cli/fresh_start_test.go`. Release and
packaged smoke remain gated on the owner; no push, published tags untouched.
Remaining open leaves: the navigation groups in
`docs/navigation-inventory.md`, the owner questions for bare `/compact` and
`/plan` menus, and the ordered optimization queue in
`docs/optimization-resume-audit.md`.

**O7 leaf 1, 2026-10-28 (same Claude Code session): measured and the spill
frame index/integrity scheme built and validated; read paths unchanged.**
Reopening a capped spill journal (56,545 frames, 64 MiB) decodes the whole
file — 0.69 s now, was 1.22 s, measured by `BenchmarkSpillReopen`; hashing
the file is 26 ms and decoding only the window is 82 ms. Per
`docs/spill-index-design.md`, the writer now maintains `<spill>.idx` (one
`seq|offset|length|SHA-256` record per frame) and open reconciles it against
the decoded frames — any doubt discards and rebuilds it; it can never fail the
journal. The baseline pins (corrupt prefix, foreign session, torn tail refuse
open) and the index's adversarial guarantees live in
`internal/bus/spillindex_test.go`.

**O7 leaf 2, 2026-10-28 (same session): the tail scan shipped under the
owner's accepted recommendation and O7 is done.** The owner answered
"continue" to the design doc's closing question, taking the recommended
hash check of the whole file at open. Open validates the index
structurally, requires it to cover the file exactly, streams one SHA-256
pass over all of it — the deep prefix proven intact without being parsed,
29 ms at the cap — and decodes only the retained window (85 ms): **128 ms**
at the 64 MiB cap, against 944 ms for the full-decode fallback and 1.22 s
before O7. Any doubt falls back to the unchanged full decode, which
reconciles the index from proof. Replay seeks to the cursor through the
records, refuses expired cursors from them, and verifies every served
frame's digest, sequence and session — a frame changed after the index was
built fails loudly, never silently served. All four guarantees keep their
shapes; the boundary tests, including the deliberate collusion probes,
live in `internal/bus/spill_tail_test.go`. Full `make check` GREEN (5,279
tests); records: `CHECKPOINTS.md` active group, `docs/build-log.md`,
`OPTIMIZATION_PLAN.md` O7 done. No push, published tags untouched.

**O10.1, 2026-10-28 (same Claude Code session): the synchronization sleeps
are measured and converted to readiness; O10.1 is done.** Remeasured first:
the slowest tests are real work, not sleeps — a 30,060-entry fixture walk,
a real `go test` run inside the sandbox, children walking the kill ladder —
and wall variance moves them more than any sleep did. What was actually a
synchronization sleep is gone: `ManagedProcess` and `LinesProcess` gained
`ExitedChan() <-chan struct{}` (close-once on the reap; RED-first test
walks a shortened `closeGrace` kill) and six exit-poll loops select on it;
the new-session sleeps became both-drew readiness channels or were removed
as provably dead — `QuiesceResume` joins the one goroutine that runs
`ResumeWait`, `ProbeLimit` and the pause restoration, so `ReplaceSession`
returning already made them final. The scenario windows stayed, documented:
round4's leak-detection 100 ms and parked-reader 500 ms, WholeLifetime's
deliberate no-ordering 50 ms, and capture_followup's 100 ms decision window
(the O7 flake class) — its causal chain is now spelled out in-test:
admission closes before Close is entered, the sibling can only finish after
that, so the window provably never fires in the green path. Full `make
check` GREEN (5,282 tests); records: `OPTIMIZATION_PLAN.md` O10.1 done,
`CHECKPOINTS.md`, `docs/build-log.md`. No push, published tags untouched.

**O10.2 part 1, 2026-10-28 (same session): the seven pure packages run
parallel.** protocol, provider, stats, session, bus, diff, redact — 597
test funcs — open with `t.Parallel()`, each package green under
`-race -shuffle=on -count=2`. Measured native: the seven 10.40 → 5.47 s.
The suite wall is unchanged, and honestly so: the critical path is
`internal/cli` at 78.65 s, and cli's env/cwd-mutating tests hold only
7.33 s of it — cli's file-by-file conversion is O10.2's remaining work
and the real halving. Two sweep catches are worth remembering: Go 1.24's
`t.Chdir` is invisible to an `os.Chdir` grep (that session test stays
serial, commented), and the O0 "zero t.Parallel anywhere" note is stale —
`provider/limit_test.go` already carried committed parallel calls.
Records: `docs/build-log.md`, `CHECKPOINTS.md`, `OPTIMIZATION_PLAN.md`
O10.2 part 1. No push, published tags untouched. Next: O10.2 part 2
(internal/cli), then O4 (delta-watermark design, with the owner).

**O10.2 part 2, 2026-10-28 (same session): cli measured — its clean tests
run parallel, and the suite halving is now an owner decision.** The taint
is transitive: `isolateHome`'s env overrides sit under `newTestApp`,
`replFixture` and `storeFirstRunKey`, carrying 523 of cli's 628 tests
into serial (37.63 s of the ~50 s wall; process env has no per-goroutine
form, and cli's tests exercise unexported internals so they cannot split
into other packages for separate processes). The clean 105 (0.37 s) now
open with `t.Parallel()` — per-test classification by full helper closure
(the earlier nine-helper fixpoint missed the fixture layer because it
collected only exact `(t *testing.T)` signatures), order-independence
proven green on `-shuffle=on` before the conversion — and the serial
rule lives in one doc comment at `isolateHome`, not 523 scattered ones.
Green: plain 67.0 s, `-race -shuffle=on -count=2` 119.5 s, full
`make check` exit 0 (5,282 tests). No halving claimed: the wall needs an
isolation redesign away from process env (per-app dirs, child-env
injection for subprocess tests; ~90 call sites in 29 files), measured and
waiting for the owner at the O4 gate. Next in O10.2: shell, agentcli,
projectfiles, local, engine, checkpoint and the rest, one package at a
time; they speed focused per-package runs, not `make check`'s wall. Then
O4 (delta-watermark design with the owner, plus the isolation decision).

**O10.2 part 3, 2026-10-28 (same session): shell's clean tests run
parallel, and the race gate caught the one writer the classification
missed.** 80 tests open with `t.Parallel()` across 28 files (30 test
files changed; the other two carry why-comments on serial
global-swappers), and the seven global-swapping serial tests name
their global in comments. The `-race -shuffle=on -count=2` gate went
RED on first run: groupChild reads the ladder graces at
exec_unix.go:62, and the one `shortLadder` caller not also tainted by
`startMock`'s `t.Setenv` —
TestLinesProcessCancelKillsTheWholeProcessGroup — was writing them in
parallel. Reclassified serial; the writer set proven complete against
every production package var. Focused wall roughly halved (30.831 s →
11.991–14.578 s across green runs); full `make check` GREEN (5,282
tests). No push, published tags untouched. Next in O10.2: agentcli,
projectfiles, local, engine, checkpoint, keystore, arch — one package
per firing, and each package's hazard set derived from its production
globals, helper-mediated writes included, not from remembered names.
Then the O4 gate (delta-watermark design plus the cli isolation
decision) with the owner.

**O10.2 part 4, 2026-10-28 (same session): agentcli's clean tests run
parallel — gates green on the first run.** 158 of 164 tests open with
`t.Parallel()` across 25 files; the six serial are exactly the direct
`t.Setenv` PATH vendor-stub tests. The shell lesson applied: the
hazard set was derived mechanically from the package's production
globals (zero test writes — all static tables) rather than from
remembered names. Order-independence proven before the conversion
(untouched `-shuffle=on` green 21.544 s); pools measured — 157 passing
clean tests hold 21.11 s vs 0.60 s serial, and the new wall floor is
`TestRound4CancelledTurnKilledByCloseIsNotRetired` at 10.25 s. Wall
halved: 22.030 → 11.214 s; `-race -shuffle=on -count=2` green at
23.777 s; full `make check` GREEN (5,282 tests). No push, published
tags untouched. Next in O10.2: projectfiles, local, engine,
checkpoint, keystore, arch — one package per firing, globals-derived
hazard sets. Then the O4 gate with the owner.

**O10.2 part 5, 2026-10-28 (same session): projectfiles converted —
8 clean of 8, hand-verified.** The one-file package got the mechanical
hazard sweep plus a full hand-read (the better instrument at 160
lines); every test builds its own t.TempDir tree and calls pure List.
Order-independence proven first (untouched `-shuffle=on` green
2.766 s); the queue's 20.9 s was an older, colder measurement — the
warm baseline is 3.283 s, single-test-bound on the 2.56 s fixture
walk, so the gain is small and claimed small: 3.283 → 2.834 s.
`-race -shuffle=on -count=2` green 8.699 s; full `make check` GREEN
(5,282 tests). No push, published tags untouched. Next in O10.2:
local, engine, checkpoint, keystore, arch — one package per firing.
Then the O4 gate with the owner.

**O10.2 part 6, 2026-10-28 (same session): the budget that blocked
local was redesigned on the owner's answer, and local is green.**
The in-suite sandbox-overhead measurement collided with O10.2's own
parallel pools: p50 112.8 ms under the loaded suite (tripwire 90 ms)
against 10.9 ms alone, and check-budgets.sh enforces the same
in-suite line — so serializing the test in shell could not fix it;
the contention is cross-package. The fork went to the owner;
"continue" took the recommended min-of-21 sampling (the O7
precedent). The enforced number is now the sampled minimum of each
class, with the classes interleaved so both share load windows and
the medians kept in the log line for diagnosis; check-budgets.sh
parses the min; the contract is pinned RED-first in
TestFloorOverheadEstimateIgnoresLoadedRuns (it caught a unit bug in
its own samples on first run). local then closed: 173 of 174 tests
parallel (TestDiscoverHostIgnoresOLLAMAHOST serial on t.Setenv;
order-independence proven first, -shuffle=on 12.465 s), plain
12.382 → 5.197 s, -race -shuffle=on -count=2 green 16.742 s. Two
full make checks prove the causality: the budget change alone (local
serial) exit 0 — in-suite min 8.9 ms; local's pool back in exit 0 —
in-suite min 9.3 ms, with the load visible exactly where it belongs
(p50s 5.1/21.9). 5,283 tests, floor 4,662, plan 110, workflow pins
57. One commit for the budget change, one for local's conversion
plus records. No push, published tags untouched. Next in O10.2:
engine, checkpoint, keystore, arch — one package per firing; then
the O4 gate (delta-watermark design, cli isolation decision) with
the owner.

**O10.2 part 7, 2026-10-28 (same session): engine converted — the
biggest pool yet, green on every gate.** 689 of 695 tests parallel
(six t.Chdir serial, self-protecting; TestMain is a re-exec
dispatcher excluded by signature — its child never runs tests). The
hazard set came from the 22 production globals plus the four static
test-file vars with a generalized target-path write pattern, and the
sweep earned two classifier fixes before it was trusted: string
literals are now stripped before comments (a t.Fatalf message was a
false-positive write match; the order also removes the //-in-string
false-clean risk), and the diff-match captures names into lexicals
($1 does not survive a groupless perl match). Baselines on the
untouched tree: plain 7.602 s, -shuffle=on green 7.470 s. Converted
plain 7.602 → 2.746 s; -race -shuffle=on -count=2 green 5.839 s
first run. Full make check exit 0: 5,283 tests, zero errors, and the
contention-immune budget floor held at in-suite min 11.6 ms under
the largest pool yet (p50s 5.5/21.0 carrying the load) — after
8.9 and 9.3 ms under smaller pools. Records: CHECKPOINTS.md,
docs/build-log.md, OPTIMIZATION_PLAN.md O10.2 part 7. One commit, no
push, published tags untouched. Next in O10.2: checkpoint, keystore,
arch — one package per firing; then the O4 gate (delta-watermark
design, cli isolation decision) with the owner.

**O10.2 part 8, 2026-10-28 (same session): checkpoint converted —
the queue's first ALL-CLEAN package.** 28 of 28 tests parallel:
zero production globals, zero test-file top-level vars, no
TestMain, no standing hazard anywhere in the test files — the
classifier's mechanical verdict agrees with the direct greps.
Baselines on the untouched tree: plain 5.171 s, -shuffle=on green
3.925 s. Converted plain 5.171 → 1.491 s; -race -shuffle=on
-count=2 green 3.614 s. Full make check exit 0: 5,283 tests, zero
errors, in-suite budget min 8.3 ms — the floor series now 8.9 →
9.3 → 11.6 → 8.3 ms across four pool shapes. Records:
CHECKPOINTS.md, docs/build-log.md, OPTIMIZATION_PLAN.md O10.2
part 8. One commit, no push, published tags untouched. Next in
O10.2: keystore, arch — one package per firing; then the O4 gate
(delta-watermark design, cli isolation decision) with the owner.

**O10.2 part 9, 2026-10-28 (same session): keystore converted — the
second ALL-CLEAN package.** 27 of 27 tests parallel: production
globals are 11 names (eight sentinels, ErrLocked, ErrTimeout,
providerEnv — a static map only read); no test-file vars, no
TestMain; the only hazard-shaped text is an os.Args[0] read in the
child-process re-exec, which taints nothing. Baselines on the
untouched tree: plain 4.046 s, -shuffle=on green 3.033 s.
Converted plain 4.046 → 2.772 s; -race -shuffle=on -count=2 green
8.719 s. Full make check exit 0: 5,283 tests, zero errors,
in-suite budget min 14.0 ms (p50s 5.9/23.7) — the fifth pool shape:
8.9 → 9.3 → 11.6 → 8.3 → 14.0 ms, all under the soft line.
Records: CHECKPOINTS.md, docs/build-log.md, OPTIMIZATION_PLAN.md
O10.2 part 9. One commit, no push, published tags untouched. Next
in O10.2: arch, the last package — then the O4 gate
(delta-watermark design, cli isolation decision) with the owner.

**O10.2 part 10, 2026-10-28 (same session): arch converted, and
the O10.2 queue is complete.** 21 of 21 tests parallel, the third
ALL-CLEAN package (15 static rule-table globals, two static
test-file lists, no TestMain, no standing hazard). The audit's
6.3 s was the queue's coldest number — arch's real wall is repo
walks: plain baseline 18.459 s, -shuffle=on green 26.361 s.
Converted plain 18.459 → 5.205 s; -race -shuffle=on -count=2
green 64.129 s. Full make check exit 0: 5,283 tests, zero
errors, in-suite budget min 17.9 ms (p50s 10.1/36.2) — the floor
series 8.9 → 9.3 → 11.6 → 8.3 → 14.0 → 17.9 ms creeps upward as
pools multiply, all under the soft line, trend recorded. Every
package in the audit's queue now runs its process-safe tests in
parallel. Records: CHECKPOINTS.md, docs/build-log.md,
OPTIMIZATION_PLAN.md O10.2 part 10. One commit, no push,
published tags untouched. **Next: the O4 gate with the owner —
the delta-watermark design and the cli isolation decision — then
O13, O14, O18, O16 per the audit's order. The loop stops for the
owner's answers at O4.**

**O4.1, 2026-10-28 (same session): the happy-path prompt bytes are
measured, and the loop is stopped for the owner's O4 decisions.**
The audit ordered the benchmark before the design decision, and the
numbers live in `internal/provider/agentcli/prompt_bytes_bench_test.go`:
the persistent Claude process opens `--resume` on a conversation the
vendor already holds (backend.go:317), yet every turn still
serialises the whole transcript and writes it over the child's stdin
(session.go:176; agent.go:1729 hands it the full slice). Measured:
per-turn stdin bytes grow linearly with session length (29,952 B at
10 turns → 392,842 B at 120), the session total quadratically
(147.5 KiB → 23,033 KiB, against 30.6 KiB for the flat 261 B/turn
delta — a ~750× contrast at 120 turns); a metered gateway reads
O(N²) tokens. TestPromptBytesGrowQuadratically pins the law. Gates
green: plain 11.196 s, -race -shuffle=on -count=2 23.024 s, linux
vet, full make check exit 0. One commit, no push, published tags
untouched. The delta-watermark design decision (A/B/C under the V43
no-redo contract: unknown vendor state must refuse, never fall back
to replaying the whole request) and the cli isolation decision
(~90 isolateHome call sites holding 37.63 s of cli's ~50 s wall
serial) are with the owner; O4.0 and O4.2+ wait on his answer.

**O4.0 + O4.2, 2026-10-29 (same session): the owner chose A and the
watermark is implemented and green.** His gate answers: **d1 — A** (delta
watermark under the V43 contract); **d2 — yes** to the cli serial-isolation
redesign, with his stated priority "we need the TUI to be as intuitive,
easy to use and UX-UI friendly" — queued after the O4 leaves.
`ClaudeBackend` now carries `vendorSawUpTo`/`vendorReply`, advanced only
after a vendor-closed turn on a confirmed conversation; the next turn
ships only the slice after them (skipping the vendor's own reply by exact
content match), while every doubt path keeps today's full replay or the
journal's refusal: /undo below the watermark, retirement, expiry, an
unclosed predecessor, and restart-without-persisted-watermark all replay
whole at proven-closed boundaries. RED-first: the two delta tests failed
on today's bytes; the three doubt-path guards never left green; one
probe proved the bench (not the watermark) wrong when it first reported
3,560 B. Measured by BenchmarkHappyPathDeltaTurn: **261 wire-bytes/turn,
flat at 10/30/60 turns**, against the resend law's 29,952 → 95,932 →
194,902 B/turn. Gates: plain 11.205 s, -race -shuffle=on -count=2
23.840 s, linux vet, full make check exit 0. Two commits (decision
record 9fdae88, then the implementation), no push, published tags
untouched. Remaining in O4: the O4.3 adversarial matrix and O4.4 docs;
then the approved cli isolation leaf; then O13 per the audit's order.

**O4.3, 2026-10-29 (same session): the adversarial matrix is built and
green, and the probes taught where the bites are.** New
`watermark_adversarial_test.go`, at the seam the watermark's state lives
in: a killed delta turn (asserted to be one) retires the conversation —
the journal's rule-4 fact set pinned at the source — and the next turn
briefs a fresh --session-id conversation whole; a restarted backend
built by the real constructor spawns --resume on the saved handle yet
replays the whole transcript for its first turn, the delta re-arming
only after the vendor re-confirms and re-closes a turn in the new
process (rule 3's fact set at the source); /new — the one retirement
that can arrive after a closed turn with the watermark armed — mints a
fresh conversation briefed whole; slices ending at the watermark never
produce an empty send; and a message at the watermark that is not the
vendor's reply rides the delta. Handle expiry and /undo were already
pinned in watermark_test.go (the expiring turn there is itself a delta
turn). The journal level holds by construction: O4.2 changed no engine
file and no fact setter, so the proceed/refuse decision is
byte-identical and the rounds 2–6 suites remain its guards. Five
one-line probes: the skip-length guard and the reply content match each
fail exactly their cell; removing the turn-start reset fails the V43
facts suite (TestEveryClaudeTurnStartsUnclosed and three rounds-4/5
tests) — the same line that makes prevClosed false makes the facts
prove nothing on a refused turn; trusting a minted handle as confirmed
and letting the watermark survive retirement each fail nothing, because
resumable is read before the fresh handle exists and every retirement
path left the turn unclosed — those cells are pinned against the
redesigns that would break all guards at once (handle read after
minting; persisted watermark). Gates: plain 11.203 s, -race
-shuffle=on -count=2 23.350 s, linux vet, full make check exit 0
(5,294 tests). No
push, published tags untouched. **Next: O4.4 docs
(docs/plan/04-subscription-backends.md), then the approved cli
isolation leaf, then O13 per the audit's order.**

**O4.4, 2026-10-29 (same session): the watermark documented and O4 is
complete.** New §4.5 in docs/plan/04-subscription-backends.md — the
O(N²) resend law with O4.1's numbers, the O4.0 decision (A, under
V43) with the boundary and the reply skip, O4.2's measured 261
wire-bytes/turn flat, every doubt path keeping the pre-watermark
full replay with the proceed/refuse decision byte-identical, the
pin locations cell by cell, the probe results including the two that
bite nothing (recorded as belt-and-braces-plus-architecture), and
the vendor's own compaction interaction (the delta continues on
the compacted conversation — the vendor's own continuity model —
with WarnHistoryTruncated unchanged). Two stale claims corrected:
the §2.3 HistoryOwned comment and the §4.1 spine's stdin line now
state the delta and cite §4.5; the Status line records the
amendment. §7.1's honesty list needed no change. Gate: full make
check exit 0 (5,294 tests, unchanged — a docs leaf). Its own
commit, no push, published tags untouched. **O4 is closed: all
five leaves ticked. Next: the approved cli
serial-isolation leaf (the owner's d2, with his TUI priority), then
O13 per the audit's order.**

**O10.6a, 2026-12-22 (Claude Code session): the cli environment seam is
finished and green.** First of three leaves of the approved isolation
redesign. Every environment read a command makes goes through `a.env`,
`a.environment` or `a.locate`; `app.environ` nil means the process, so
production is unchanged. `TestNoCommandReadsTheProcessEnvironmentAroundTheSeam`
fails on a new direct read — do not add to its allowlist without a reason.
`PATH` lookups, the terminal's declarations and what child commands inherit
stay the process's own. Full `make check` GREEN (5,302 tests). No push,
published tags untouched. **Next: O10.6b** (`isolateHome`, `newTestApp`,
`replFixture` and `storeFirstRunKey` isolate through `app.environ` instead of
`t.Setenv`), then **O10.6c** (`t.Parallel` for the tests that then qualify;
those that set `PATH` stay serial), then O13 per the audit's order.

**O10.6b, 2026-12-22 (same session): every cli test holds its own environment,
green.** In cli tests set variables with `setEnv(t, ...)`, never `t.Setenv`
(allowed only for `PATH` and the few names children inherit; a guard fails
otherwise), and wrap a hand-built `&app{}` in `isolateApp(t, ...)`. `TestMain`
fails the run if any app writes to the process's own profile.
`isolateConnectorState` starts over on each call; `isolateHome` does not. Full
`make check` GREEN (5,308 tests). No push, published tags untouched. **Next:
O10.6c** — `t.Parallel` for the tests that now qualify; classify by the global
theme (`tui.SetTheme`/`SetPalette`) as well as env and cwd, and watch the
sandbox budget, which read 28.3 ms against its 30 ms hard line on a loaded
machine. Then O13 per the audit's order.

**O10.6c, 2026-12-22 (same session): cli's tests run in parallel; the
isolation redesign is complete.** New cli tests open with `t.Parallel()`
unless they set `PATH`, change directory, run the TUI or touch the theme, or
hold a short deadline; the rule is at `testEnv` in `testenv_test.go`. 44.5 s to
28 s for the package, same binary. `runUninstall` now deletes
`a.executablePath`, which the fixture points at a stand-in: two tests had been
deleting the real test binary. Full `make check` GREEN (5,308 tests, sandbox
overhead min 16.8 ms). No push, published tags untouched. **Next: O13.1**, a
pure refactor of `newAgent` (372 lines), then O13.2-.4, O14, O18, O16.

**O13.1, 2026-12-22 (same session): `newAgent` is a sequence; its stages live
in `internal/cli/startup.go`.** Pure refactor, 372 lines to 46. A new startup
step goes in the stage it belongs to; the order is held by
`startup_order_test.go`. Full `make check` GREEN (5,313 tests). No push,
published tags untouched. **Next: O13.2** `validateEventData` (463 lines), then
O13.3 `slash`, O13.4 `runConfig`, O14, O18, O16.

**O13.2, 2026-12-22 (same session): event payloads are checked from a table.**
`eventValidators` in `protocol/events.go` holds one validator per event, each
below its payload type. A new event needs its constant, its catalog entry and a
validator; `event_catalog_test.go` fails without one. Pure refactor, refusal
texts unchanged. Full `make check` GREEN (5,315 tests). The sandbox budget read
28.9 ms of its 30 ms hard line on a busy machine: do not raise it, measure it
alone. No push, published tags untouched. **Next: O13.3** `slash` (461 lines),
then O13.4 `runConfig`, O14, O18, O16.

**O13.3, 2026-12-22 (same session): a slash command is one row.** To add one,
add its row to `slashCommandTable` in `internal/cli/slash.go` with the function
that runs it; the functions are in `slash_commands.go`, and `stays`, `reports`
and `thenSignIn` cover the common shapes. There is no switch to keep in step.
Pure refactor, answers unchanged and now pinned in `slash_answers_test.go`. One
line of `scripts/test-v01-surface.sh` follows the new row text. Full `make
check` GREEN (5,351 tests). No push, published tags untouched. **Next: O13.4**
`runConfig` (541 lines), then O14, O18, O16.

**O13.4, 2026-12-22 (same session): a setting is one entry.** To add one, add it
to `configKeys` in `internal/cli/config_keys.go` with its `get`, `set` and
`unset`, and to `Config.Settings`. The functions return what to say; `/config`
saves first and prints after. Pure refactor, answers pinned in
`config_keys_test.go`. Full `make check` GREEN (5,408 tests). No push, published
tags untouched. **Next: O13.5**, three bugs the split found: `/config set
base_url` saves a URL with a password in it, which `set-base-url` refuses, and
the next start then refuses; `auto_restart_after_update` cannot be unset; `mode`
and `effort` are listed and not answered. Then O14, O18, O16.

**O13.5, 2026-12-22 (same session): the three settings bugs are fixed, and O13
is complete.** Save a base URL only through `setBaseURL` in
`internal/cli/config_keys.go`: it holds the password check for both commands.
The check itself is `provider.RefuseCredentialedEndpoint`, which now also refuses
an address it cannot read that has an `@` in it. `mode` and `effort` in the
settings file are read at startup, after the flag and the resumed session; an
effort nobody chose stays empty, because a vendor CLI then keeps its own default.
Full `make check` GREEN (5,430 tests). No push, published tags untouched.
**Next: O14.1**, moving saga out of `internal/engine`, then O14.2, O14.3, O18,
O16.

**O14.1, 2026-12-22 (same session): saga is its own package,
`internal/engine/saga`.** It imports the engine; the engine cannot import it.
The quality-gate and git ports live there too (`saga/port.go`), since nothing
else used them. The saga posture's system directive stays in
`internal/engine/agent.go`. A pure move, names unchanged. Full `make check` GREEN
(5,431 tests). No push, published tags untouched. **Next: O14.2**, measured and
not a move: the subagent files are 42 methods on `Agent`, so their state has to be
separated inside `engine` first. Then O14.3, O18, O16.

**O14.2a, 2026-12-22 (same session): what the engine remembers about a run's
subagents is one value, `Agent.children`** (`subagentBoard` in
`internal/engine/subagent_board.go`), with its own lock. Ids, last statuses, the
running count and what is held at a pause go through its methods; it announces
nothing, and `subagent_events.go` tells the observer and the bus after the lock is
released. A field added to `boardState` is cleared by `/new` on its own. Behaviour
unchanged. Full `make check` GREEN (5,446 tests). No push, published tags
untouched. **Next: O14.2b**: the board and `subagent_status.go` now use nothing of
the engine, so those two can move to `internal/engine/subagent`. The orchestrator
cannot yet. Then O14.3, O18, O16.

**O14.2b, 2026-12-22 (same session): the subagent states, phases, transition rules
and board are their own package, `internal/engine/subagent`.** The engine imports
it; it knows nothing of the engine. Names lost their prefix: `subagent.Status`,
`subagent.Working`, `subagent.PhaseTool`, `subagent.Board`. What tells the observer
and the bus stays in `internal/engine/subagent_events.go`. A pure move. Full `make
check` GREEN (5,446 tests). No push, published tags untouched. **Open for the
owner: O14.2c**, whether the orchestrator should move too; the recommendation in
`OPTIMIZATION_PLAN.md` is to leave it in the engine. **Next: O14.3**, measured
first, then O18, O16.

**O14.3a, 2026-12-22 (same session): the settings table is its own package,
`internal/cli/settings`.** This replaces the paths in the O13.4 and O13.5 notes: to
add a setting, add it to `keys` in `internal/cli/settings/settings.go` and to
`Config.Settings`; save a base URL only through `settings.SetBaseURL`. A key or value
the settings do not take is a `*settings.Refusal`, which `runConfig` turns into the
usage error, in that one place. The package knows nothing of the command line. The
plan's `internal/cli/cmd` is not a move and is dropped, with the numbers in
`OPTIMIZATION_PLAN.md`. Behaviour unchanged. Full `make check` GREEN (5,448 tests).
No push, published tags untouched. **Next: O14.3b**, `default_model.go`, which needs
one name from the rest of `cli`. Then O18, O16.

**O14.3b, 2026-12-22 (same session): which model a session starts on when nobody named
one is its own package, `internal/cli/startmodel`.** `FromCatalog`, then
`ApplyFreeExhausted`, then `PreferSubscription`; the order is held in `pickModel` in
`internal/cli/startup.go`. It is handed the catalog, the policy and the connectors, and
loads, saves and prints nothing. Its `modelIsFree` is stricter than
`provider.ModelIsFree` on purpose: do not merge them. Behaviour unchanged. Full `make
check` GREEN (5,453 tests). No push, published tags untouched. **Next: O14.3c**, a bug:
`provider.ModelIsFree` calls `openrouter/auto` free and it is billed, so a rate-limited
free run can rotate onto it. Then O14.3d (model names OpenRouter no longer lists, and the
plan a subscription start names), O18, O16.

**O14.3c, 2026-12-22 (same session): `openrouter/auto` is not free, and -1 is not a
price.** A rate-limited free run could rotate onto the billed router, in every release
from v1.1.7 to v1.3.7. Read a catalog price only through `provider.KnownPrice`; -1 is
OpenRouter's "whatever the routed model costs". `provider.ModelIsFree` is the free router,
a `:free` name, or a listed price of zero. Full `make check` GREEN (5,459 tests). No push,
published tags untouched. **Next: O14.3d**: the offline seed and the paid fast lane name
models OpenRouter no longer lists, and a subscription start names the wrong plan. Then
O18, O16.

**O14.3d, 2026-12-22 (same session): model shortcuts name families, not dated models.**
Eleven of them (`sonnet`, `claude`, `haiku`, `opus`, `flash`, `gemini`, `pro`, `deepseek`,
`r1`, `o3`, `o3-mini`) meant models OpenRouter had retired. A family shortcut now uses the
name OpenRouter maintains, such as `~anthropic/claude-sonnet-latest`; `o3` is no longer a
shortcut. Do not write a dated id into `StandardModelAliases` when a maintained one exists,
and run `make model-names` (online, no key, not part of `make check`) before a release.
Full `make check` GREEN (5,462 tests). No push, published tags untouched. **Next: O14.3e**,
the offline seed, the weekly smoke model and the fast lane's paid default, which name
retired models too; then O14.3f, the plan name a subscription start prints. Then O18, O16.

**O14.3e, 2026-12-22 (same session): the fast lane goes only to a model the person chose or
to a free one, and never off their own server.** It titled, summarised and drafted commits for
an Ollama session on a gateway model whenever a key was saved, in every release from v1.2.21 to
v1.3.7. `hasOwnRoute` in `internal/engine/route_backend.go` is the test for "their own server":
ask it before sending a session's text anywhere else, as the lane and the 429 rotation now do.
There is no paid default any more; write no model name into `fastlane.go`. The offline list holds
only OpenRouter's routers and maintained names, a session offline starts on `openrouter/free`, and
the weekly smoke run uses that too. `make model-names` covers the offline list. Full `make check`
GREEN (5,478 tests). No push, published tags untouched. **Next: O14.3f**, the plan name a
subscription start prints. Then O18, O16.

**O14.3f, 2026-12-22 (same session): one answer on a smaller model no longer changes which plan
is recorded.** A Claude Max sign-in became "Claude Pro" after one turn on haiku or sonnet, and opus
and fable were refused from then on. A row's `Plan` is where a model is advertised; the person's is in
the connector record. Record an answer with `provider.ConfirmConnector`, which keeps the recorded
plan, and a sign-in with `SaveConnector`, which replaces it. A resolved `PlanModel` now names the
signed-in plan. Startup passes over a model the vendor retired instead of refusing the session. Full
`make check` GREEN (5,486 tests). No push, published tags untouched. **Next: O14.3g**, a bug: one
answered turn on a vendor that was never asked for its models marks all its others retired. Then O18,
O16. Which model a subscription starts on is still the owner's to decide.

**O14.3g, 2026-12-22 (same session): one answer is not a vendor's model list.** A turn answered before
any lookup had succeeded left a catalog with one model in it, and every other model of that vendor read as
retired. Before concluding that a model is missing, read `VendorCatalogs.Listing(vendor)`, which is only the
vendor's own list; `Vendors[vendor]` may hold nothing but what turns proved. Files already in that state
read correctly now. Full `make check` GREEN (5,488 tests). No push, published tags untouched. **Next: O18**,
the repeated blocks in the TUI, counted first; then O16.

**O18, 2026-12-22 (same session): an overlay is opened in one place.** `awaitOverlay` in
`internal/tui/runtime.go` opens it, waits, and takes it down when the turn is cancelled; the question, the two
pickers, the approval and the hidden key input are a few lines each. Whether the keyboard is free is
`keyboardTakenLocked`, and only that: add a new overlay's channel there and a row to `overlayOpeners` in
`ownership_matrix_test.go`. Print a byte count through `local.HumanBytes`. Full `make check` GREEN (5,530 tests).
No push, published tags untouched. **Next: O16.** Give a race run a `-timeout`: Go's race detector hung one on
this Mac for eight minutes while starting a child process.

**O16.1, 2026-12-22 (same session): the scrubber looks at two bytes before it asks its matchers.** Nothing is
skipped: every event is still scrubbed, and `TestTheGateHidesNoMatch` compares `Scrub` with one that asks at every
byte. A shape added to `keyshapes.json`, or a keyword, reaches the gate by itself; a matcher written by hand needs
its opening in `buildOpenings` and its text in the test's `scrubFragments`. Full `make check` GREEN (5,721 tests). No
push, published tags untouched. **Next: O16.2**, `Bus.Publish` encodes every event twice, once only to check it.
That is the last leaf of the optimization queue.

**O16.2, 2026-12-22 (same session): an event is checked once and encoded once; the optimization queue is
complete.** `Bus.Publish` asks `Envelope.Validate` (exported for this) with a made-up place in the stream, then
numbers, dates and encodes the event under the lock. Keep that order: a bad event is refused as itself, before the
clock, the sequence and the disk. Every frame is compared with the protocol's own in `internal/bus/publish_test.go`.
Full `make check` GREEN (5,728 tests). No push, published tags untouched. O14.2c is still the owner's to decide.
The navigation groups the October notes above call open (`/rate`, `/localia`, `/mcp`, the command menu, `/compact`,
`/plan`) are built: see `tuiCommandMenu`. **Next:** defects written down along the way, one per leaf, first a
password already saved in `base_url`, which `/config` still prints.

**A password already saved in `base_url`, 2026-12-22 (same session): it is never shown, and the refusal says where the
address is set and how to remove it.** Show a saved address only through `Config.ShownBaseURL`, and any other through
`provider.ShownEndpoint`. `config.ResolveBaseURL` returns the address with its source; open a session's client with
`a.endpointClient(ctx, a.endpoint(cfg), dirs)`, which names that source when it refuses. Full `make check` GREEN (5,743
tests). No push, published tags untouched. **Next:** `/localia add <name> http://user:pass@host` saves and prints the
password; then `/doctor`, whose network check looks only at `OPENROUTER_BASE_URL` and not at the address the session uses.

**A password in a local endpoint's address, 2026-12-22 (same session): `/localia add` refuses it, and one already saved
is never shown.** kolk never sent it; it was only saved and printed. Ask and show a saved endpoint through
`endpointAddr` in `internal/cli/cmd_localia_endpoints.go`, not `endpoint.Addr`. `provider.CarriesCredential` is the one
test for a login in an address. Full `make check` GREEN (5,750 tests). No push, published tags untouched. **Next:**
`/doctor`, whose network check looks only at `OPENROUTER_BASE_URL` and not at the address the session uses.

**`/doctor` checks the address the session uses, 2026-12-22 (same session).** It asked OpenRouter for everyone who had not
set `OPENROUTER_BASE_URL`, and said the network was fine to a person whose own server was down. It says where the
address was set, too. `addressSource` and `refusedAddress` in `internal/cli/provider_client.go` are the words for both.
Full `make check` GREEN (5,759 tests). No push, published tags untouched. **Next:** `doctorVendorKeys` reads vendor keys from
`keys.json` in the config directory, and they are saved in `credentials.json` in the data directory; read, not yet run.

**`/doctor` lists the keys kolk would use, 2026-12-22 (same session).** It had a lookup of its own: saved vendor keys were
never listed, a key in the keychain was called unavailable with advice to move it out, and `KOLK_API_KEY` was named "the
key store". It asks `keystore.Resolve` over `routedStore`, as the client does; do not read keys any other way. Full `make
check` GREEN (5,766 tests). No push, published tags untouched. **Next:** messages that name commands kolk no longer has,
such as `kolk key --backend file` for `/key --backend file`.

**Messages name commands that exist, and the advice about a key that cannot be read works, 2026-12-22 (same session).**
`command_names_test.go` reads every string in the source and fails on `kolk <command>` for one that lives in the session, or
on a `/command` nobody made. `keyStoreAdvice` takes the provider's name; its steps must work for a person kolk has just
refused to start for, and a test follows them. Full `make check` GREEN (5,770 tests). No push, published tags untouched.
**Next:** the "known and not fixed" defects left, first `/undo tasks`, which is read as `/undo task s`.

**A session command does nothing with words it does not know, 2026-12-22 (same session).** `/undo tsk 2` took back the whole
turn, `/rewind <file>` restored every file, and `/full-auto off` turned full-auto on. A row of `slashCommandTable` with no
`args` is refused when something follows it (`/help` excepted), so give a new command that reads its words an `args` text; one
that does read them answers a word it does not know with `a.refuseWords`. Full `make check` GREEN (5,812 tests). No push,
published tags untouched. **Next:** the "known and not fixed" defects left, first a password of digits followed by `/`, `?` or
`#`, which is not seen in an address.

**A password that reads as a port is seen, 2026-12-22 (same session).** `http://me:1234/5678@host` is read as a host called `me`,
so it was accepted, and `/config` and `/doctor` showed it. `provider.CarriesCredential` counts an `@` behind the host when the
host is a name without a dot, `localhost` excepted. A machine on the local network with an `@` in its path is refused too, and
told to write `%40`. A username with a dot in it, in that same shape, is still not seen. Full `make check` GREEN (5,812 tests). No
push, published tags untouched. **Next:** the "known and not fixed" defects left, first
`TestNewAgentDiscoversOnlyWhenNoUserOrSessionModelExists`, which fails when the source is not a git checkout.

**The tests pass outside a git checkout, 2026-12-22 (same session).** Two cli tests asked for a silent start, and in an unpacked
archive a session rightly says that its snapshots cover less. In a cli test that wants silence from `newAgent`, compare
`pastTheSnapshotNotice(errOut.String())` with "". No production code changed. Full `make check` GREEN (5,812 tests). No push,
published tags untouched. **Next:** `TestPartialOutputGrowsInLinearTime`, which has a 500 ms limit on the clock and can fail on a
busy machine.

**The linear-time test counts memory, not time, 2026-12-22 (same session).** `TestPartialOutputGrowsInLinearTime` had a 500 ms
limit on the clock and could fail on a busy machine. It now holds what the appends ask for to 20 times the text (4.7 measured,
some 8,000 when each token copies the rest), for the main answer as well as a subagent. To test how work grows, count it; do not
time it. No production code changed. Full `make check` GREEN (5,814 tests). No push, published tags untouched. **Next:** the
settings plan 18 names in the environment, `KOLK_MODE` and `KOLK_EFFORT`, and `KOLK_PROVIDER`, which a comment mentions: find
which are promised and which exist.

**The key in `KOLK_API_KEY` goes only to its own provider, 2026-12-22 (same session).** It was used for whichever provider the
session was on, in v1.3.1 to v1.3.7: an OpenRouter key went to Google or xAI, an xAI key to OpenRouter. It belongs to the provider
`KOLK_PROVIDER` names, else the one its shape shows (plan 05 §1.1, link 1); a key of no known shape is for whoever is asked.
`keystore.PassedOver` is the one place that decides, and says why. A subscription token is never used. Full `make check` GREEN
(5,834 tests). No push, published tags untouched. **Open for the owner:** plan 18 names `KOLK_MODEL`, `KOLK_BASE_URL`,
`KOLK_EFFORT` and `KOLK_MODE`; none is built and nothing people read promises them. The recommendation is not to build them: the
flags and `/config` do the same. **Next:** the "known and not fixed" defects left, first a lookup of a vendor's models, which can
lose what a streaming turn proved.

**A lookup of a vendor's models keeps what was learned while it ran, 2026-12-22 (same session).** It read the catalog file, waited for
a streaming turn and for the vendor, and wrote its old copy back. Change that file only through `provider.UpdateVendorCatalogs` (a
turn) or `provider.ReplaceVendorCatalogs` (a lookup): both read, change and write it under one lock. The function given to the first
may be asked twice, so it only changes the store. An answer that teaches nothing takes no lock. Full `make check` GREEN (5,843 tests).
No push, published tags untouched. **Next:** subcommands that ignore what follows a complete request, such as `/config unset theme b`.

**A complete request with more words after it does nothing, 2026-12-22 (same session).** `kolk sessions clear <id>` deleted every
session on the machine, in every release from v0.1.0 to v1.3.7, and asked nothing first. `/config unset theme base_url`, `/localia rm a b` and other
forms carried on without the rest too. A subcommand that takes a fixed number of words says so with `refuseExtra` in
`internal/cli/cli.go`, before it reads or changes anything; one that takes no words at all is refused by the table (`refuseWords`).
Neither repeats a key. Full `make check` GREEN (5,874 tests). No push, published tags untouched. When trying deliberate breaks in
throwaway copies, build with `-trimpath`: without it each copy compiles everything again, and that filled this Mac's disk.
**Open for the owner:** `kolk sessions` lists this folder's sessions and `kolk sessions clear` deletes those of every folder, without
asking; the recommendation is that it clears this folder's, with `--all` for every folder. **Next:** a username with a dot in it,
followed by a password of digits and a slash, is not seen in an address.

**A login in an address is seen when the username has a dot in it, 2026-12-22 (same session).** `https://first.last:12/34@host` reads
as a server called `first.last` on port 12, so it was accepted and shown. `provider.CarriesCredential` now counts the `@` behind a
name with a port when what follows it is a host too. A mail address in the path of a gateway that has a port is refused as well, and
told to write `%40`. Full `make check` GREEN (5,874 tests). No push, published tags untouched. **Next:** what the next release
changes, written down for the owner, and `docs/october-release-checklist.md`, which still calls the start without a key open.

**The next release is described in `CHANGELOG.md`, 2026-12-22 (same session).** What changed since v1.3.7 is under Unreleased, written for
people who use kolk. A leaf that changes what they see adds its line there. At the release, that heading takes the version and the date.
`docs/october-release-checklist.md` no longer calls the start without a key open: it was built on 2026-10-27 and waits for the release.
No code changed. Full `make check` GREEN (5,874 tests). No push, published tags untouched. **Next:** nothing in `make check` runs the
tests outside a git checkout; see whether that can be held without running everything twice.

**One CI run of the tests is made outside a git checkout, 2026-12-22 (same session).** kolk behaves differently where there is no repository,
and a test that only passes inside one went unseen. The race job in `ci.yml` moves `.git` away before it starts; the other jobs stay in
the checkout, and `test-workflow-pins.sh` holds both. To see it here, unpack `git archive HEAD` in a scratch folder and run the tests
there. Full `make check` GREEN (5,874 tests). No push, so it has not run on GitHub yet; published tags untouched. **Next:** the one part of
S10.1's process shutdown that `CHECKPOINTS.md` calls open, closing the read end of a vendor's output.

**A Codex or Copilot turn ends when the vendor's program does, 2026-12-22 (same session).** It ended when the program's output did, and
whatever the program left running keeps that open: the answer was complete, the turn went on, and a cancel did not end it. `RunLines` runs
its child through `linesChild` in `internal/shell/lines_child.go`: kolk owns the pipes, waits for the child beside reading them, and gives
what is still on its way half a second of waiting. A cancelled run also kills what is left of its group. Do not set `WaitDelay` on a child
that has the interrupt ladder: once a run is cancelled Go kills it after that delay, whatever the ladder still allows. Full `make check` GREEN
(5,890 tests). No push, published tags untouched. **Next:** `LinesProcess`, which has exactly that `WaitDelay`, half a second where the
ladder gives seven; it serves MCP servers and `/localia` runners as well as Claude. Then: a single-shot run on a subscription asks for an
OpenRouter key.

**The vendor process that stays is over when it leaves, and gets the time it was promised, 2026-12-22 (same session).** `LinesProcess`
(the Claude session, MCP servers, `/localia` runners) runs on `linesChild` too, so both kinds of child end the same way. Its `WaitDelay`
is gone: a cancelled one was killed after half a second, in the middle of the interrupt ladder. A close waits for the process and for what
it started, up to `closeGrace`, and not for a process outside its group; what a command left running when it ended by itself is not
touched. Ask `child.left`, not `exited`, whether something can still be handed to it. Full `make check` GREEN (5,904 tests). No push,
published tags untouched. **Next:** a single-shot run on a subscription (`kolk -m gpt-plus "..."`) asks for an OpenRouter key.

**A run on a server of one's own needs no OpenRouter key, 2026-12-22 (same session).** `kolk -m desk/qwen "..."`, with `desk` added by
`/localia add`, was refused without one, and an open session asked for it. `startupModel` in `internal/cli/local_startup.go` reads which
model a run is on before any key is looked for; ask `onOwnServer` there. A plan nobody signed in to is refused before the session's files
exist, and without a client there is no paid model to move to. Full `make check` GREEN (5,931 tests). No push, published tags untouched.
**Open for the owner:** the note above calls it a defect that a one-line run on a subscription asks for an OpenRouter key. It is B12.13,
decided on 2026-08-28 (dropping the key requirement was rejected), and the site and its tests say it. Since October an open session on a
subscription does run without the key, so the two differ; the recommendation is to let the one-line run do the same. Do not change it
without the owner's yes. **Next:** the rest of S10.1d2, what a Claude process still writes after its answer.

**An answer belongs to the question that was asked, 2026-12-22 (same session).** Claude starts turns of its own when a command it left running
ends, and their `result` looks like any other: kolk took it for the next answer, and every answer after it was one behind. Each prompt
carries a `uuid` now, and `ownTurn` in `internal/provider/agentcli/own_turn.go` sorts the frames by it. Read frames of the persistent
child only through `translateTagged` and `ownTurn.take`; a turn of Claude's own never closes the person's. What it said is shown before
the answer, or kept for the next one that is shown. Written from the vendor's published reference: no real capture has such a turn yet.
S10.1d2 is closed with this. Full `make check` GREEN (5,957 tests). No push, published tags untouched. **Next:** the README's list of
known limitations, which names things that were built since.

**The README and the site say what kolk does today, 2026-12-22 (same session).** They still denied MCP, worktrees, snapshots of what `bash`
changes and turns from a paired browser, promised that kolk never installs Ollama (`/localia setup` does, since v1.3.5), gave the wrong
folders for sessions and usage, and said that effort sets how wide an agent run is. When you build something a public page says is
missing, add a `stale_denial` line in `scripts/test-site.sh`: it ties the denial to the line of code that ends it. The gateway-key
sentence on the comparison pages stays until the release. Full `make check` GREEN (5,957 tests). No push, published tags
untouched; the site changes when `main` is pushed. **Next:** `/undo` does not bring back a file git ignores, and the session does
not say so; the pages do now.

**kolk's own edit of an ignored file can be taken back, 2026-12-22 (same session).** In a git repository, v1.2.2 to v1.3.7 kept no copy of a
file the snapshot does not hold (`.env`, a nested repository, a file tracked against the ignore rules): `/undo` said "no file changes" and
the content was gone. `Checkpointer.Record` takes the turn's context now and copies such a file; ask `needsCopy`, which asks the snapshot
and not the ignore rules. A rewind restores the copies first and the snapshot last, and deletes the copies when all of it is
back. `shell.RealPath` gives a file one name before it exists, while it does and after. Full `make check` GREEN (5,971 tests). No push,
published tags untouched. **Next:** `/changes` and `/diff` have said "no file changes" in every git repository since v1.2.2: they read only
the copies. A checkpoint test for a command belongs in a git repository as well as outside one. Then: say in `/undo` which ignored
files a command changed or deleted.

**`/changes` and `/diff` answer in a git repository, 2026-12-22 (same session).** They read only the copies, so v1.2.2 to v1.3.7 said "no file
changes" there. Ask `Store.Changes` (turn by turn) or `Store.SessionChanges` (against the start), and `Store.Compare` for both sides of one
file; all in `internal/checkpoint/changes.go`. What git prints about files is read only through `Shadow.fields` in `shadow_changes.go`:
zero-terminated, with warnings kept apart, by the new `Stdout` of `shell.Cmd`. Read by line, `clé.txt` was a file that does not exist, and
`/undo task` said it had restored it. Write a file's name to the terminal through `displayPath` or `shownName`. Full `make check` GREEN (5,996
tests). No push, published tags untouched. **Next, and urgent:** `/undo` puts the whole tree back, so what the person changed themselves
after the turn is lost without a copy, and is listed as "restored". Seen in the real program; in every release since v1.2.2.

**`/undo` leaves what the person changed after the turn, 2026-12-22 (same session).** It put the whole tree back, so v1.2.2 to v1.3.7 wiped the
person's own later edits without a copy. A turn is bracketed now: `Checkpointer.BeginTurn` or `ResumeTurn`, then `EndTurn`, which `RunTurn` calls
as soon as the work is done, before anything that waits for a model or a person. The spans, and what a rewind may touch, are in
`internal/checkpoint/turns.go`; single files are written back in `put_back.go`, never with `git reset`. A file changed by both is kept and named.
A turn with no recorded end is an `*checkpoint.UnknownEnd`: nothing is touched, and `/undo all` is the person's to say. A checkpoint test that
rewinds must end its turn first (`endAndRewind`). Full `make check` GREEN (6,059 tests). No push, published tags untouched. **Next:** `/changes`
and `/diff` can leave out what the person changed between turns, now that a turn has an end. After that, taking the turn's half out of a file
that both changed, which is a merge.

**A test writes a program with `exectest.Write`, 2026-12-22 (same session).** CI was red for `836d5b2` in two Linux jobs, and neither was the code. Linux
refuses to run a file that is open for writing, and a child that another test is starting at that moment holds it open. `internal/exectest` writes it under the
lock that starting a child takes; `TestTestsWriteProgramsSafely` fails on an `os.WriteFile` of a program in a test. The builds in the tests of `kolk-mock`
and `kolkd` no longer count against the 30 seconds of what they build. `scripts/test.sh` prints what a failed test said, so CI's log is enough to explain it. No
production code changed. Full `make check` GREEN on Linux (6,058 tests). Published tags untouched. **Next:** `/changes` and `/diff` without what the person
changed between turns.

**`/changes` and `/diff` leave out what the person changed between turns, 2026-12-22 (same session).** `internal/checkpoint/history.go` puts the snapshots of all
turns in a row: `stretches` says whose time each part is, and `follow` what became of a file. `Change.Also` names who else changed a file that a turn changed
too, `Change.Unended` a turn that has no known end; the two commands say both. A file that a turn only let git see, by changing `.gitignore`, is not listed as
made by it. Full `make check` GREEN on Linux (6,081 tests). Published tags untouched. **Next:** taking the turn's half out of a file that both changed, which is a merge.

**`/undo` takes the turn's part out of a file that both changed, 2026-12-22 (same session).** `takeOut` in `internal/checkpoint/part.go` merges three ways, one step for
each time the turn ran, and reads, merges and writes one file in one go. Where the two touch the file stays and is named. `RewindLastTurn` returns those files as
`parted`; `Agent.Rewind` returns an `UndoResult` like `Undo`. **The Linux binary has 20 KB left under the 11 MiB that the README promises** (11,514,018 bytes): look at
`make budgets` on Linux before you call a leaf done, and sort structs with `sort.Slice`, because each `slices.SortFunc` of a new type is a copy of the whole sort. Full
`make check` GREEN on Linux (6,115 tests). Published tags untouched. **Next:** `/undo task <n>` restores a path as a git pattern, so `[id].tsx` can be another file.

**`/undo task <n>` takes back only what the subagent did, 2026-12-22 (same session).** When a subagent took a rule out of `.gitignore`, v1.2.16 to v1.3.7 deleted what the rule
had covered, `.env` for one, without a copy, and said it was restored. `taskBack` in `internal/checkpoint/task_snapshot.go` uses `putBack`, as `/undo` does; `restorePath` is gone.
Never give git a file's name as an argument: `git checkout <commit> -- <name>` reads a pattern. The note above has the wrong example: `[id].tsx` was safe, because git stops at the
exact name; `[ID].tsx` also put back `I.tsx`, which comes before it, and `:x.txt` put back `x.txt` instead. `TaskRewind.Kept` is a map from name to reason. Full `make check` GREEN on
Linux (6,128 tests). Published tags untouched. **Next:** after an `/undo` that kept files, `/undo all` acts on the turn before it.

**An undo is for one turn, the same in the files and in the conversation, 2026-12-22 (same session).** The files half took the last turn with a record, the conversation half the last message, and
those can be two turns: v1.3.7 and before took back the files of an earlier turn after a question outside a repository, after a `/rewind`, and on `/undo all` after an `/undo` that left files.
`Store.standing` in `internal/checkpoint/last_turn.go` is the list of turns the conversation still has, and `Store.left` what an undo did not put back. `/undo` calls `UndoLastTurn`, `/rewind`
`RewindLastTurn`; ask `Unfinished` before an undo of all, because then no messages go. Full `make check` GREEN on Linux (6,185 tests). **The Linux binary has 3,934 bytes left under the 11 MiB
of the README** (11,530,402). Published tags untouched. **Next:** give bytes back, before anything else is added. Then: `/undo task` adds a message to the conversation, and the `/undo` after it
takes out that message alone (read, not yet run).

**The program is 240 KB smaller, and its size is checked for every binary a release ships, 2026-12-22 (same session).** Package `regexp` was in it for six short patterns; they are read with
package `strings` now. Do not import `regexp` or a template package outside tests: `costlyImports` in `internal/arch/layers.go` refuses it and says why. `check-budgets.sh` builds each platform of
`.goreleaser.yaml` and holds it to the README's 11 MiB. **An Intel Mac's binary is the largest**: it was 200 KB over the promise since v1.3.7, unseen, and has 43,344 bytes left now (Linux
249,694). Full `make check` GREEN on Linux (6,189 tests). Published tags untouched. **Next:** `/undo task` adds a message to the conversation, and the `/undo` after it takes out that message
alone (read, not yet run).

**An `/undo` after `/undo task` takes the whole turn, 2026-12-23 (same session).** `/undo task` leaves a note for the model in the person's name, and `/undo` took that for the turn: the files of the turn
went back and the conversation kept it, since v1.2.16. The engine writes the note and knows it again (`TellUndoneTask` and `startsTurn` in `internal/engine/undone_task.go`): ask `startsTurn`, not the role,
where a turn begins, and keep the old words readable, because saved sessions hold them. A note about an earlier turn's subagent stays; `Store.LastTurnTasks` says whose are whose. Claude's delta watermark
compares what was sent, no longer how many messages: after an undo and a note it sent only the newest one (never released). Full `make check` GREEN on Linux (6,211 tests). An Intel Mac's binary has 35,136
bytes left. Published tags untouched. **Next, and urgent: a subagent that uses kolk's own tools does not work in its own worktree.** `resolvePath` in `internal/tools/confine.go` reads a relative path from the
folder kolk was started in and not from `Options.Root`, and `bash` is given no folder, so since v1.3.1 the writers of a gateway or local model all change the person's tree at the same time, `/undo task` says
they "changed no files", and no copy is kept of an ignored file they change. Only the vendors' own programs get their tree. Seen in the real program.

**A subagent works in the tree it is given, 2026-12-23 (same session).** For every model that works through kolk's own tools, v1.3.1 to v1.3.7 wrote its files and ran its commands in the person's tree, and with `auto-approve`
refused the writes. `Agent.toolOptions` in `internal/engine/agent.go` decides where a tool works: `Options.Dir` is where a relative path and `bash` start, `Options.Project` the tree that `Root` is a copy of. In `internal/tools` open
`request.file` and never `request.Path`: `Path` and `Display` are what the guard and the person are told, by the names of the project. `Options.Folder` of the engine is where in the project kolk was started. A test of isolation uses the
real isolator and looks at where a file lands (`own_tree_test.go`), not only at the stand-in. Full `make check` GREEN on Linux (6,239 tests). An Intel Mac's binary has 31,008 bytes left. Published tags untouched. **Next, before a release:** a
subagent that writes a file git ignores, `.env` for one, in its own tree loses it when the tree goes; it is told beforehand, and the person is told nothing.

**What a subagent did in its own tree is brought over, kept or named, 2026-12-23 (same session).** Its commits were lost, and it was reported as completed; `git init` in a folder lost everything; a repository it made arrived as an empty
folder. Since v1.3.1 for the vendors' programs, which worked in their tree; for other models since the leaf above. `takeTree` in `internal/shell/worktree.go` compares a tree with `seedRef`, where the task started, through an index that begins as that commit: do not compare with `HEAD`, and do not begin
with an empty index, which leaves out tracked files that an ignore rule covers. `Isolator.Land` returns a `shell.Landing`; when its `Tree` is set the tree stays. What is said of it is `notBroughtOver` in `internal/engine/landing.go`. Full `make
check` GREEN on Linux (6,272 tests). Published tags untouched. **Next: an Intel Mac's binary has 18,608 bytes left under the README's 11 MiB.** Give bytes back before anything else is added.

**The program is 50 KB smaller, 2026-12-23 (same session).** Four `fmt.Sscanf` calls in the saga file reader kept the scanner of `fmt` in it. `numbersIn` in `internal/engine/saga/numbers.go` reads those lines. Do not call `fmt.Sscan` and its
family outside tests: `costlyCalls` in `internal/arch/layers.go` refuses them. An Intel Mac's binary has 68,848 bytes left. What else could go, measured: `flag`, used by `kolk serve` alone, 26 KB; `text/tabwriter` 13 KB; the gzip writer 46 KB,
which should stay, because it writes the recovery points; HTTP/2 540 KB, which is the owner's to decide. Full `make check` GREEN on Linux (6,275 tests). Published tags untouched. **Next:** the commit that starts a subagent's tree follows the
person's `commit.gpgsign`, and may ask for a passphrase that nobody can type.

**The person's git settings do not change what kolk asks git for itself, 2026-12-23 (same session).** With `diff.noprefix`, 1.3.1 to 1.3.7 made a subagent's change to `sub/same.txt` in the `same.txt` above it and reported it as completed; with a
`textconv` the converted text took the place of the file. With `commit.gpgSign`, or a hook for every repository that refuses, no snapshot was taken, and `/undo` said "no file changes". `shell.OwnGitSettings` in `internal/shell/worktree.go` is what
kolk sets for its own calls, for a tree and for the snapshots: no signature, no hook, no refusal over line endings. A patch is made with `git diff-index` and never with `git diff`, which is for reading. The person's own commits, and those a model or a saga makes
with `git commit`, follow their settings as before. `RepoState` no longer writes the person's index. Full `make check` GREEN on Linux (6,305 tests). An Intel Mac's binary has 64,720 bytes left. Published tags untouched. **Next:** try two more on a
subagent's tree and on the snapshots, neither tried yet: a sparse checkout, and kolk started from a git hook, where `GIT_DIR` and `GIT_INDEX_FILE` are set.

**kolk started by git leaves the person's repository alone, 2026-12-23 (same session).** A hook or an alias has git's variables in its environment (`GIT_INDEX_FILE`, `GIT_DIR`), and kolk passed them on. In 1.3.7 a `pre-commit` hook that asked kolk something had every file
staged, untracked ones too, and the commit failed; from a hook in a worktree, a subagent's tree began with a commit on the person's branch, with their untracked files in it. `inheritedEnv` in `internal/shell/shell.go` takes the folder of the child now: it is told about the
repository kolk was started in only when it works there (`internal/shell/git_place.go`), and who names a `GIT_DIR` gets nothing else of it. The main agent's own commands keep them: the commit has its own index. A new way to start a child goes through `inheritedEnv` with its folder. Full
`make check` GREEN on Linux (6,325 tests). An Intel Mac's binary has 60,512 bytes left. Published tags untouched. **Next:** in a sparse checkout, a subagent's work is refused when it writes a file outside of the cone: `git add` wants `--sparse` there. The tree is kept and named.

**Subagents have trees of their own in a sparse checkout, and lose nothing there, 2026-12-23 (same session).** 1.3.1 to 1.3.7 always used the shared tree there. Since `01c1381`, never released, they had their own, and a file written in the place of one that is not checked out was lost without a word. The note
above was wrong too: `git add --sparse` alone takes every file that is not on disk for a deleted one. `takeTree` in `internal/shell/worktree.go` marks those first, by what the tree's own index knows (`leftOut`), and then adds with `--sparse`. A change to a file that the person does not have on disk is refused, with
the work kept in a patch and the file named. Full `make check` GREEN on Linux (6,387 tests). An Intel Mac's binary has 56,400 bytes left. Published tags untouched. **Next:** `/undo` lists a file that `/undo task` had already removed among those it restored.

**An undo names only what it put back, 2026-12-23 (same session).** A file that was as it had been before the turn already, because `/undo task` or the person saw to it, was listed as restored; outside a repository in 1.3.7 too, inside one since `836d5b2`, never released. `restoreEntries` in `internal/checkpoint/checkpoint.go`
leaves such a file alone now: it writes nothing there, so a link with the same text does not stop the undo of the others any more. The text and the permissions both have to be as they were. When nothing is left to put back, `/undo` says "no file changes". Full `make check` GREEN on Linux (6,431 tests). An Intel Mac's binary has
60,496 bytes left. Published tags untouched. **Next:** after a question, `/rewind` says "nothing to rewind." and has passed that turn; the same command again takes back the files of the turn before it.

**`/rewind` is for the last turn that changed files, 2026-12-23 (same session).** In a repository a question leaves a snapshot too, so 1.2.2 to 1.3.7 took that for the last turn: "nothing to rewind.", and the same command again took back the edits. Outside a repository it went to the edits at once. `lastChanged` in `internal/checkpoint/last_turn.go`
passes over a turn that is certain to have changed nothing. `forget` drops the snapshots after the turn as well: they have its edits in them, and an `/undo all` would bring those back. `Checkpointer.NextRewind` says how many turns the conversation has after the one a rewind is for; the note of `/rewind` depends on it. `/undo` still takes the last turn, a
question too. Full `make check` GREEN on Linux (6,469 tests). An Intel Mac's binary has 52,272 bytes left. Published tags untouched. **Next:** the filter of a menu says "no models match this filter" in menus that have no models.

**A menu's filter that finds nothing says what was searched and how to go on, 2026-12-23 (same session).** The picker of models draws every menu, so `/undo` with a filter said "no models match this filter". `noMatch` in `internal/tui/model_picker.go` is the one place for that line; a new picker gives it its own noun. Full `make check` GREEN on Linux (6,474
tests). An Intel Mac's binary has 52,272 bytes left. Published tags untouched. **Next:** `git init` in an empty folder of the project makes the snapshot fail, and the session has only copies from then on.

**A repository inside the project no longer stops the snapshots, 2026-12-23 (same session).** Git adds nothing at all when one of them has no commit, so after `git init` in a folder the session had only copies, in 1.3.7 too. `linkRepositories` in `internal/checkpoint/shadow.go` records such a repository as a link to something that is no commit, and only when `git add -A` failed. A
link has changed when it is on another commit (`--ignore-submodules=dirty`). No snapshot has the files in one, so an undo of all leaves it too, and names it in `kept` with `RepositoryInside`; that leaves nothing to finish. A file that git cannot read still stops the snapshots, on purpose: putting everything back removes what no snapshot has. Full `make check` GREEN on Linux (6,594 tests).
An Intel Mac's binary has 52,256 bytes left. Published tags untouched. **Next:** the same `git add -A` starts a subagent's tree: see what an unreadable file, or a tracked folder that became a repository, does there.

**The snapshots find a repository's objects where `.git` is a file, 2026-12-23 (same session).** In a linked worktree, a submodule or a clone with `--separate-git-dir`, `alternates` named a folder that does not exist, so since 1.2.2 every session there copied the whole project: 3,000 files took 710 ms and 24 MB where 118 ms and 320 KB do. Ask `shell.ObjectDir`; do not
join `.git` and a name, unless `.git` is known to be a folder. The question from the leaf above has its answer: a repository inside the project does a subagent's tree no harm, and a file git cannot read makes the writers share the one tree, or leaves the work in its tree and names it. Full `make check` GREEN on Linux (6,602 tests). An Intel Mac's
binary has 48,160 bytes left. Published tags untouched. **Next:** `/undo` should say which files that git ignores a command changed or deleted, because it cannot bring those back.

**An undo names the ignored files it cannot put back, 2026-12-23 (same session).** A command can change or delete `.env`, and no snapshot has it. `internal/checkpoint/ignored.go` notes how the files that git ignores are when a turn begins or goes on (sizes and times; the text of small ones), and what became of them when it ends: at most `MaxIgnored` names for each time it ran, deleted ones
first. They come back in `kept` with one of the words `IgnoredDeleted`, `IgnoredChanged` or `IgnoredEarlier`, and leave nothing to finish. A file that kolk edited has a copy and is not named; ask `hasCopy`, which goes by where the file was then. Full `make check` GREEN on Linux (6,695 tests). An Intel Mac's binary has 35,680 bytes left. Published tags
untouched. **Next, and urgent:** after `mv .env .env.old`, `/undo` deletes `.env.old`, because the turn made it, and `.env` does not come back: the only copy is gone. Seen in a test, in every release since 1.2.2 by its source.

**No undo deletes what the ignore rules hid, 2026-12-23 (same session).** After `rm .gitignore`, or a rule less in it, git sees `.env` and the build output, and the next snapshot holds them. `/undo all` and `/rewind all` then deleted them, because the snapshot they go back to does not have them. `sinceButRevealed` in `internal/checkpoint/shadow.go` is `since` without the files that the
project ignored when the snapshot was taken; use it wherever the whole tree goes back, and give what it sets apart to `RestoreTo`, which tells git to forget them first. Only files that the snapshot does not have are asked about: it can hold one that a later rule ignores, and that one is put back. Full `make check` GREEN on Linux (6,726 tests). An Intel Mac's binary has 31,584 bytes
left. Published tags untouched. **Next, and still urgent:** after `mv .env .env.old`, every undo deletes `.env.old` and `.env` does not come back. The same with `cp .env .env.bak` and a new `.env`, with `mv .env kept.txt`, and with an ignored folder that is renamed. 1.3.7 does it too: run, not only read.

**`kolk serve` reads its options like the rest of kolk, 2026-12-23 (same session).** It was the one user of package `flag`, which cost 17 KB, and the leaf after this one had gone over the README's 11 MiB on an Intel Mac. `serveFlags` in `internal/cli/cmd_serve.go` is its table; `readFlags` in `flags.go` reads any table of `flagDef`. Do not import `flag`: `costlyImports` in
`internal/arch/layers.go` refuses it, but for `kolkd`, which no release has. Full `make check` GREEN on Linux with the next leaf (6,924 tests). Published tags untouched. **Known, not fixed:** an address that other machines can reach is refused with "use --token", which `kolk serve` refuses as well; `internal/serve/serve.go` says it for `kolkd` too.

**An undo gives a moved ignored file its name back, 2026-12-23 (same session).** After `mv .env .env.old` every undo since 1.2.2 deleted `.env.old`, because the turn seemed to have made it, and that was the only copy. `movedSince` in `internal/checkpoint/moved.go` finds, when a turn or a subagent ends, what has the text of an ignored file that is gone or changed (for a large one the size and time, for
a folder something that was in it), and `bringBack` renames it before anything else is put back. Run that before you compare the tree with a snapshot. When the old name is taken the file stays and is named, and `RestoreTo` is told to leave it (`stays`). `checkpoint.Settled` tells a reason that `/undo all` cannot help with. Full `make check` GREEN on Linux (6,924 tests). An Intel Mac's binary
has 15,728 bytes left. Published tags untouched. **Next:** a file the turn moved in from outside the project (`mv ~/Downloads/logo.png .`), or out of a folder that git ignores (`mv out/a .`), is still deleted by an undo, and is the only copy too. Its last write is older than the turn. Copies made without `-p` of a large file or a folder, whose original was then deleted, are not known either.

**Tables are written with `writeColumns`, 2026-12-23 (same session).** Package `text/tabwriter` was 13 KB for three tables, and the leaf after this one had gone 656 bytes over the README's 11 MiB on an Intel Mac. `writeColumns` is in `internal/cli/columns.go`; `costlyImports` refuses the package. What kolk prints is the same. Full `make check` GREEN on Linux with the next leaf
(7,000 tests). Published tags untouched. What else could go is in the note on `fmt.Sscanf` above: the gzip writer, which should stay, and HTTP/2, which is the owner's to decide.

**An undo leaves what a command brought into the project, 2026-12-23 (same session).** After `mv ~/Downloads/logo.png .`, or `mv out/a .` with `out/` ignored, every undo since 1.2.2 deleted the file, because the turn seemed to have made it, and that was the only copy. `fromElsewhere` in `internal/checkpoint/elsewhere.go` finds what is older than the snapshot and has a text that is
nowhere in it, nor in a file here that git ignores; it is asked when the undo runs, before anything is removed. A snapshot's message says when it began, in nanoseconds: keep that before `git add`. One moved over a file of the project stays until `/undo all`. `sinceButRevealed` also has the new files that git ignores only since the turn: `/undo all` had removed them without a word. `RestoreTo` keeps
what stays by adding it to the index before `git clean`, because a command line has a limit. Full `make check` GREEN on Linux (7,000 tests). An Intel Mac's binary has 11,856 bytes left. Published tags untouched. **Next:** the same in a subagent's own tree (read, not yet run): what it moves in is written anew when its work is brought over, so it has today's date, and an undo deletes it.

**Two lookup tables are lists, 2026-12-23 (same session).** Go builds a map in code when the program starts: 6 KB for the read-only commands in `internal/tui/work_record.go`, 3 KB for the settings in `internal/cli/settings/settings.go`. The next leaf had gone 544 bytes over the README's 11 MiB on an Intel Mac. A list of rows is data. The compiler refuses a name twice in a map and not in a list, so
a test does that for each. When bytes run out again, `go tool nm -size -sort size` and `map.init` in its output show the next ones; none left is above 2 KB. Full `make check` GREEN on Linux with the next leaf (7,037 tests). Published tags untouched.

**What a subagent moved into its own tree is not lost, 2026-12-23 (same session).** After `mv ~/Downloads/key .env` in its tree the file went with the tree, because git ignores it; since 1.3.1. After `mv ~/Downloads/logo.png .` it arrived with today's date, so an undo deleted it. `broughtIn` in `internal/shell/brought_in.go` finds what is older than the tree's `.git` and not in the project. `Land` gives such a file
its date back in the project, only when the patch wrote it, and sets `Landing.Tree` for an ignored one. `Release` looks as well, because a stopped run or a patch that does not fit gets there without a landing: it returns what the tree stays for, and `reportLeft` in `internal/engine/orchestrator.go` says it, also for a stopped run. Full `make check` GREEN on Linux (7,037 tests). An Intel Mac's binary has
7,136 bytes left. Published tags untouched. `TestACleanExitAfterInterruptIsNotAHardExit` failed about once in two hundred runs on a busy machine: Bash only notes a signal that comes just before `read` begins to wait. The stand-ins in `internal/mockagent` give it a second now; keep `read` there, the comment says why. **Next:** `kolk serve` on an address that other machines can reach says "use --token", which it refuses itself; `internal/serve/serve.go` says it for `kolkd` too.

**What `kolk serve` says can be followed, 2026-12-23 (same session).** On an open address it said "use --token", which it refuses, and that refusal said `--pair`, which ended at the first one again. Ask `serve.NeedsToken` before a question is asked or a port is opened, and say there how that program is given its token; `internal/serve` does not know. The policy is the same: without a token only this machine's own address. Where a device sends its code is `pairingURL` in `internal/cli/cmd_serve.go`.
Run the tests of `cmd/kolkd` and `cmd/kolk-mock` with `-count=1`: they build the program themselves, and Go calls their last result current after `main.go` has changed. The gates do that already. Full `make check` GREEN on Linux (7,042 tests). Published tags untouched. **Next: an Intel Mac's binary has 3,040 bytes left** under the README's 11 MiB. Give bytes back before anything else is added. **Known, not fixed:** `kolk serve --addr unix:<path>` needs a token too, and prints an address that nothing can open.

**A release compiles kolk without copying small functions into their callers, 2026-12-23 (same session).** `gcflags` in `.goreleaser.yaml` has `-l` for all of kolk's packages, and a line each for `diff`, `redact`, `tui` and `zstd`, which have a loop over every byte or line and are compiled as usual. That is 340 KB of an Intel Mac's binary. No Go code changed. `scripts/check-budgets.sh` compiles with the same list, read from that file. A new package with such a loop
gets a line of its own there and in `scripts/test-release.sh`: measure it with a benchmark both ways first, with `go test -gcflags github.com/onembyte/kolkrabbi/...=-l`. What `go install` and `make build` make is larger. Full `make check` GREEN on Linux (7,042 tests). An Intel Mac's binary has 341,648 bytes left. Published tags untouched. **Next:** the "known, not fixed" defects, first `kolk serve --addr unix:<path>`, which needs a token
although no other machine can reach a socket, and prints an address that nothing can open.

**`kolk serve` needs to be told where, and a socket needs no token, 2026-12-23 (same session).** `--addr ""`, which is what a variable that is not set gives, was no loopback address and no address either: up to 1.3.7 it listened on every interface without a token. `serve.NoAddress` says so before anything starts, `serve.Listen` refuses it for every program, and only `Mux` takes it, for a handler that nobody serves. An address is read in one place, `split` in `internal/serve/listen.go`: use it, and not
`strings.HasPrefix`. A socket is a file with the permissions 0600, so no token is needed; a name with `@` on Linux is no file and needs one. `removeSocket` takes only a socket that refuses a connection: one that answers is in use. Describe what a listener is bound to with `serve.DescribeBound(l.Addr(), ...)`, because a path can read as a host. Full `make check` GREEN on Linux (7,052 tests). An Intel Mac's binary has 337,536 bytes left. Published tags untouched.
**Next:** a `diff.orderFile` in the person's git settings that names a missing file makes every snapshot fail, so `/undo` has only copies.

**Three more git settings of the person no longer reach kolk's own calls, 2026-12-23 (same session).** A `diff.orderFile` that is gone made every snapshot fail, and so did an `init.defaultBranch` that is no name for a branch; `core.splitIndex` left a file in the person's `.git` for each tree of a subagent, and gave none in a sparse checkout with a sparse index. The first and the last are in `shell.OwnGitSettings`. The git tests were run with 76 settings to find them, through `GIT_CONFIG_SYSTEM`: do that
again when kolk uses a new git command. Full `make check` GREEN on Linux (7,060 tests). An Intel Mac's binary has 337,520 bytes left. Published tags untouched. **Next, and urgent:** a snapshot does not hold line endings when the project has `* text=auto`: `/undo` writes a file with CRLF back with LF, and does not see a turn that changed nothing but the endings. Seen in a test, in every release since 1.2.2 by its source.

**A snapshot holds each file byte for byte, 2026-12-23 (same session).** With `* text=auto`, `ident`, an encoding or a filter in `.gitattributes`, every undo since 1.2.2 gave back what git makes of a file: LF for CRLF, a notebook without its output. A required filter that cannot run, `git-lfs` for one, stopped the snapshots. `keepBytes` in `internal/checkpoint/shadow.go` gives a new store an `info/attributes` that comes before those of the project. A store that is there already is left alone, because it holds
converted files: keep `core.autocrlf` and `git cat-file --filters` for those. Such files are copied now and not shared with the repository, so the store does not compress. `/diff` says "only the line endings changed" where it would show each line twice. Full `make check` GREEN on Linux (7,108 tests). An Intel Mac's binary has 333,424 bytes left. Published tags untouched. **Next:** the same in a subagent's own tree (read, not yet run): with `* text=auto` a file with CRLF is there with LF, and is
written with LF in the project when the work is brought over; a task that changes only the endings brings nothing.

**A subagent has the person's files byte for byte, 2026-12-23 (same session).** Where git converts files, its tree had what git makes of them, and landing converted again: since 1.3.1 an edited file with CRLF came back with LF, a notebook lost its output, a change of endings alone was dropped, and a `.gitattributes` that a task wrote changed all the files it names. `internal/shell/worktree_bytes.go` gives the tree the real bytes and notes start and end unconverted in `<the worktree's git folder>/kolk`;
the patch is applied with that folder as `GIT_DIR`. Files of `git-lfs` are not in it: their part of the patch goes through the person's repository (`largeFilesApart`). Write bytes into a tree before its `git add`, or `git status` calls each file changed. `shell.NoConversion` is the one list of attributes, for the snapshots too. In a project where a filter encrypts files for git, both hold them as they are on disk. Full `make check` GREEN on Linux (7,145 tests). An Intel Mac's binary has 316,960 bytes left. Published
tags untouched. **Next:** ignore rules outside `.gitignore` (`.git/info/exclude`): the snapshots are taken with a git folder of kolk's own, which does not have them (read, not yet run).

**The snapshots leave out what only the person has git ignore, 2026-12-23 (same session).** kolk's store is a git folder of its own, so `.git/info/exclude` and a `core.excludesFile` of the repository did not count since 1.2.2: such files were copied into the session's folder, and `/undo` deleted what a command wrote there. `begin` in `internal/checkpoint/shadow.go` writes `shell.IgnoreRules` into the `info/exclude` of a new store, once: with rules that change in between, an old file would look new, and an undo deletes those.
A setting of the person's repository does not reach a git command that runs with a store of kolk's own: think of that when you add one. Full `make check` GREEN on Linux (7,166 tests). An Intel Mac's binary has 312,864 bytes left. Published tags untouched. **Next:** one file that kolk may not read, such as one that a container made as root, leaves a session without snapshots. It was left that way on purpose, because putting everything back removes what no snapshot has; an undo can keep and name such files now.

**What kolk may not read is left alone, and the rest is put back, 2026-12-23 (same session).** After a command opened a folder that was closed when the turn began, a container's data for one, every undo since 1.2.2 deleted what was in it: no snapshot had it, so it looked new. One closed file left the session without snapshots. `internal/checkpoint/closed.go` finds what is closed when a snapshot is taken (only when git complains, so it costs nothing otherwise) and writes the names into the snapshot's message; ask `closedAt` or `closedSince`.
`between` and `since` leave out what was closed at the first of two moments, and say `closedLeft` of what was closed at the second: handle that in anything new that reads them. `RestoreTo` removes new files itself, no longer with `git clean`, so an empty folder stays. Anything else that git does not add still stops the snapshots. Full `make check` GREEN on Linux (7,300 tests). An Intel Mac's binary has 283,904 bytes left. Published tags untouched. **Next, and first:** CI is red for `52cf204`. git 2.56 complains on every command about a folder of objects that is gone, and `Snapshot` reads the commit out of what git says and complains together.

**What git complains about is no part of its answer, 2026-12-23 (same session).** CI was red for `52cf204`, and only on git 2.56, which complains with every command about a folder of objects that is gone: `Snapshot` took the complaint for a part of the commit's name. An old setting, `core.fsyncObjectFiles`, does the same with any git since 2.36, so `/undo` did not work there from 1.2.2 on. What a command says for a person to read is `Result.Output`; what kolk reads itself comes from `Cmd.Stdout`: `Shadow.answer` or `fields` for the snapshots, `CommandRunner.Answer` in a saga, `answersIn` in `internal/cli/cmd_pr.go`. That is also all of it: `Output` stops at 1 MiB, and a saga's rollback deleted the person's untracked files when a list of names was longer.
The snapshots borrow objects only from a folder that is there. To try git code against such a git, put a script named `git` that writes a line to standard error first in `PATH` and run the suites; the tests that still fail then read both streams themselves. After a commit git 2.56 tidies up in the background, with a lock file in the repository: `does` in `repository_inside_test.go` turns that off. Full `make check` GREEN on Linux (7,374 tests). An Intel Mac's binary has 279,696 bytes left. Published tags untouched, and CI has not seen this yet. **Next, and first:** in a saga, a file whose name has an accent (`clé.txt`): git writes such a name in quotes and with numbers, and the saga takes that for the name. A chapter that makes one cannot be committed over a dirty tree, and a rollback leaves it.

**A saga takes the names of files as they are, 2026-12-24 (same session).** Without `-z` git writes `clé.txt` as `"cl\303\251.txt"`, and the saga took that for the name. In `internal/engine/saga/command_ports.go` ask for a list with `names` and a `-z` in the command, and give files to a command with `inParts`: Linux takes 128 KB for a whole command. Say `git --literal-pathspecs` when you give git a name. `ChapterMark.Untracked` is written into `SAGA.md`: write it with `remember` and read it with `madeSince`, which also knows the marks of 1.3.7 (`Exact` is not set there), because a name that is not recognised is a file that a rollback deletes.
`git add` fails on a name that is no longer in the index or on disk, so what a chapter removed with git is left out. The note about uncommitted files uses `-z` too, with `shownName`. Full `make check` GREEN on Linux (7,483 tests). An Intel Mac's binary has 275,584 bytes left. Published tags untouched. **Next, and first:** a chapter's commit also takes what the person had staged before it began, and a rollback stages the person's own changes. Both seen in a test.

**A saga leaves alone what the person has staged, and their new files, 2026-12-24 (same session).** When a chapter had run `git add -A` and failed, 1.3.1 to 1.3.7 deleted the person's files that were not in git yet: they were in the index by then and not in the mark's tree. Pass every list of files that a rollback removes through `mark.madeSince`. A chapter over a tree with changes is committed from an index of its own (`commitOwn` in `internal/engine/saga/command_ports.go`), which begins as the last commit; the person's index gets the chapter's files as well. A rollback ends with `git read-tree --reset <snapshot>^2`, which is the index as `git stash create` found it.
`nothingUnderWay` refuses in the middle of a merge, a cherry-pick or a revert, before a model is asked, before a commit and before a rollback. The tests are a table of what the person had against what a chapter did: add a row to `theirs` in `staged_test.go`. Full `make check` GREEN on Linux (7,599 tests). An Intel Mac's binary has 271,488 bytes left. Published tags untouched. **Known, not fixed:** a chapter that commits by itself and then fails leaves its commit in the history, while its files are taken back. **Next:** files that kolk may read and not remove, such as those a container made in a folder of its own: an undo stops at the first with an error (read, not yet run).

**An undo goes on after what kolk may not change, 2026-12-24 (same session).** A file in a folder that a container made as another user, or that is read only, stopped every undo at that file, with part of the files put back. `unlock` in `internal/checkpoint/locked.go` opens the folders on the way to the files it is given, where kolk may, and returns which files stay locked, and `lock`, which gives the folders their permissions back: call it before anything is written or removed, in any new code that does either. What stays is named with `Locked`, or `Closed` when kolk cannot read it, and ask `checkpoint.MayNot` before saying that `/undo all` helps.
`RestoreTo` puts the tree back to a snapshot in which those files are as they are now (`but`), because `git reset --hard` stops at the first it cannot write. A new file with the text of one that cannot go back stays too: it may be the only copy. The two questions it asks the system are `atomicfile.MayWriteIn` and `IsLocked`. In a test a folder whose name begins with `theirs` cannot be opened by kolk (`TestMain` in `locked_test.go`). To have an undo fail half-way, take a text out of the store with `loses`. Full `make check` GREEN on Linux (7,701 tests). An Intel Mac's binary has 246,432 bytes left. Published tags untouched. **Known, not fixed:** a file of somebody else in a folder with the sticky bit (as `/tmp` has) stops an undo still (read, not yet run). **Next:** a saga's rollback stops at a folder that is read only, and `git worktree remove` leaves a subagent's tree that has one, a Go module cache for example. Both seen in a test.

**A saga's rollback goes on after what kolk may not change, 2026-12-24 (same session).** A chapter that left a read-only folder, a Go module cache for one, stopped its own rollback at the first file there; the new files stayed, and the next mark took them for the person's. `shell.Unlock` in `internal/shell/unlock.go` is what `/undo` had already, now for both: a name that ends in a slash is a folder with all that is in it. `RollbackChapter` returns what stays, and `stillThere` in `internal/engine/saga/command_ports.go` says it, in `SAGA.md` or when a stopped chapter is taken up again. Git says nothing of files in a folder that is closed, so `hidden` finds those first. For a list of files that kolk reads itself use `git diff-index`: `git diff` follows the person's settings for reading. Full `make check` GREEN on Linux (7,749 tests). An Intel Mac's binary has 238,192 bytes left. Published tags untouched. **Known, not fixed:** a closed folder that holds only what the chapter made is not named. **Next, and first:** a chapter whose model fails half-way (a provider that is busy) leaves its work in the tree, the next mark takes that for the person's, and the retry commits only the rest. Seen in a test. After that, `git worktree remove` and a subagent's tree with a read-only folder.

**A second attempt at a chapter takes back only what the first one did, 2026-12-24 (same session).** After a chapter was stopped the person has the project to themselves, for days perhaps, and the next `/saga` went back to the chapter's mark: 1.3.1 to 1.3.7 deleted their new files and undid their edits. After a failed model it went back to nothing, and the retry committed only its own half. `internal/engine/saga/attempt.go` has both now. `noteEnd` writes down, as a tree of git in the mark (`After`, and `Staged` for the index), how an attempt leaves the project; call it on every way out of `RunChapter` that is not a commit. The next one compares: what the attempt did (`did`) and what is different since (`since`). Only a file that is `alone`, in the first and not in the second, goes back. What was killed has no `After`, so nothing is touched, and `cannotTell` says so. A repository inside the project is never compared, so it stays and is named; so does what git ignored at the end of the attempt and sees now. For what is different from a commit use `differs` in `command_ports.go`, which compares what is in the files; `git diff-index`, as the note above says, also lists each edit that is not staged. A rollback names the files it puts back: for `-- .` git writes the person's own edits anew. A file does not go back over something that may be the person's (`inTheWay`). A commit in between means that the work stands. Full `make check` GREEN on Linux (7,892 tests). An Intel Mac's binary has 217,568 bytes left. Published tags untouched. **Known, not fixed:** when a saga's model is paused by a limit, the paused turn goes on by itself later, outside of the saga (read, not yet run). **Next:** when git cannot take a mark (a changed file that kolk may not read, or a conflict in the index), a chapter begins all the same. When its gates fail the person's own edits go with it, and when they pass its commit has those too. Seen in a test: it committed a file with conflict markers. Then `git worktree remove` and a subagent's tree with a read-only folder.

**A chapter begins with a mark, or not at all, 2026-12-24 (same session).** When `git stash create` failed (a conflict, a file that kolk may not read, a file announced with `git add -N`, a repository without a commit), a chapter began without one: up to 1.3.7 its rollback was a checkout of `HEAD`, which took the person's edits, and its commit was `git add -A`, which had them, conflict markers too. `internal/engine/saga/mark.go` has `markScript` now, which makes the same kind of commit by itself, in a copy of the person's index. `MarkChapter` fails where that cannot be done, and then `RunChapter` returns a `notBegunError`: no strike, nothing written, nothing asked of a model (`step` tries it before it asks for a plan). `CommitChapter` and `RollbackChapter` refuse a mark that is nil. In a repository without a commit `Head` is `noCommitYet`; ask `head` and `headTree`, and never git for `HEAD` alone. Add what a person can be in the middle of to `underWay`. **The runner in the saga's tests was kinder than the real one:** it gave git's words as `Failure`, where the session gave "exit status 1". It is the same now; word an error with `CommandResult.why()`. Full `make check` GREEN on Linux (8,033 tests). An Intel Mac's binary has 205,056 bytes left. Published tags untouched. (`SAGA.md` is at the top of the repository, and the saga's git commands run there. They would not work in a folder below it: `git diff` names files from the top and `git ls-files` from the folder.) **Known, not fixed:** a repository inside the project that is not at the commit that is staged is always in git's list of what is different, so a chapter's commit has it. **Next:** that one; then `git worktree remove` and a subagent's tree with a read-only folder.

**A repository inside the project is a chapter's only when the chapter moved it, 2026-12-24 (same session).** Git lists a submodule that is not at the commit that is staged as different from every commit, also from one that has it where it is. So a chapter's commit had what the person had moved, up to 1.3.7 too, and a rollback said nothing of what the chapter had. In `internal/engine/saga/command_ports.go` ask `differing` for what is not as in a commit: it asks each such repository where it is, with `--git-dir`, because in a hook git answers for the project. A rollback leaves those that the chapter moved, with a slash behind the name, and `stillThere` says why. **Two losses of my own, never released, are gone with it:** (1) `git add -u` passes over files outside of a sparse checkout, and since git 2.54 over a submodule with `ignore = all`; a mark without the person's edit has the rollback undo it. `markScript` stages by name what `git add -u` left. (2) When a link is in the place of a folder that is in git, `out/a.txt` leads to somebody else's file, and a rollback deleted that. `onDisk` says that such a name is not here; ask it, and not `os.Lstat`, before you remove, add or keep something by a name that git gave. `/undo` does this well already (`links_test.go`). Full `make check` GREEN on Linux (8,153 tests). An Intel Mac's binary has 200,960 bytes left. Published tags untouched. **Next, and first:** in a sparse checkout, a chapter that works outside of it: `git add` refuses those files, so the chapter cannot be committed, and in a tree without changes of the person they are left out of the commit without a word. Then `git worktree remove` and a subagent's tree with a read-only folder.

**A chapter can work outside of a sparse checkout, 2026-12-24 (same session).** `git add` refuses new files there, and leaves edits out without a word when it is given no names, so a chapter's commit failed or lacked them, up to 1.3.7 too. In a saga put `c.outside(repoDir)` behind `git add` and `git rm`: it is `--sparse ` in a sparse checkout, when git knows the word (2.34 and later). `SAGA.md` can lie outside as well, with patterns. A rollback that puts back a file which was not checked out leaves it checked out: `git sparse-checkout reapply` would clear that, and more than the chapter's. Full `make check` GREEN on Linux (8,288 tests). An Intel Mac's binary has 200,960 bytes left. Published tags untouched. **Known, not fixed:** `addAll` in `internal/shell/worktree.go`, for a subagent's tree, says `--sparse` to every git. **Next:** a subagent's tree with a read-only folder in it, which `git worktree remove` leaves on disk.

**A subagent's tree with locked folders lands, and goes, 2026-12-24 (same session).** Git passes over a folder that it may not read, with a warning and exit 0. So what a subagent did in one was not brought over, and nobody was told, since 1.3.1; up to 1.3.7 the files that the project had there were deleted as well. And `git worktree remove` stops at the first file in a read-only folder, when it has already forgotten the tree. `openFolders` in `internal/shell/tree_folders.go` gives kolk its permissions on all folders of a tree: `Land` and `Release` begin with it, so call it before anything new that reads a task's tree. What stays closed is `Landing.Closed`, and keeps the tree. `RemoveWorktree` removes the rest when git had begun, and nothing when git refused, as it does for one that a person has locked. `Release` still reports no failure to clean up. In a test a folder whose name begins with `theirs` cannot be opened (`TestMain`). Full `make check` GREEN on Linux (8,305 tests). An Intel Mac's binary has 196,848 bytes left. Published tags untouched. **Known, not fixed:** `addAll` in `internal/shell/worktree.go` says `--sparse` to every git, and before 2.34 git does not know that. **Next:** a saga that could commit nothing in the end, because git has no name and address for the person: ask that before a model is paid for.

**A saga asks who commits before it begins, 2026-12-24 (same session).** Without a name and an address git makes no commit, and a saga found that out at the end of a chapter, which cost a strike as well. `MarkChapter` begins with `committer` in `internal/engine/saga/mark.go` now: `git var` for the author and for who commits, which says no exactly where `git commit` does (tried in eight settings, with two versions of git). The message has git's last line, because a date that cannot be read stops it as well. The mark's own commits are by `kolk`, so a test of a mark needs a project with a name in it. Full `make check` GREEN on Linux (8,316 tests). An Intel Mac's binary has 196,848 bytes left. Published tags untouched. **Known, not fixed:** a commit that is signed (`commit.gpgSign`) with a key that cannot be used still fails at the end; to try it earlier would ask for a passphrase. **Next:** a chapter whose model pauses at a limit.

**A limit is no strike, and a second attempt begins anew, 2026-12-24 (same session).** A session keeps a request that is not done: a paused one, or one whose model failed. A saga did not know of that. In 1.3.7 a paused chapter was a strike, and so was every `/saga` until the limit lifted, though no model was asked; after a failed model, one with a note was refused each time and was a strike too. At three the saga is blocked, and kolk's own message told people to do it. With the same words the engine went on in the middle, while the files had been taken back. A pause is an interruption for `sagaCancellation` in `internal/engine/saga/executor.go` now, as Esc is, in a repair as well. `Agent.Unfinished` says what is saved and what another request is refused with. `saga.InTheWay` asks it before a saga opens anything, and `AgentWorker` drops what an attempt left. A saga knows its own requests by their first words, `chapterLead` and `repairLead`: do not change them, because sessions that 1.3.7 saved have them. `Chapter.Again` has the model told that its earlier files may be gone. Full `make check` GREEN on Linux (8,319 tests). An Intel Mac's binary has 192,736 bytes left. Published tags untouched. **Next, and first:** `/resume`, and the session by itself when the limit lifts, go on with a chapter as with any other request: no gates, no commit, and the next `/saga` takes back the half from before the pause. Seen in a test. It has to go on inside the saga, and what the person changed while it waited is theirs.

**A chapter goes on inside the saga, 2026-12-24 (same session).** `/resume`, and the session by itself when a limit lifts, gave a chapter's request to the model like any other: no gates, no commit, in 1.3.7 too. `runInteractivePrompt` in `internal/cli/saga_prompt.go` asks `saga.GoingOn` first now, and `goOnWithSaga` runs a wake for it. A mark has the ID of what the session has saved (`Request`), so a request only goes on with the attempt that it is from; `saga.WaitsFor` says whether the saga still waits for it, and if not it is dropped. `markGoingOn` in `internal/engine/saga/attempt.go` takes a new mark and has the files of the attempt in it as they were when that began (`without`): the commit then has both halves, a rollback takes both back, and what the person did in between is theirs. When kolk cannot tell the two apart the chapter begins anew. A repair that goes on is the one repair that a chapter has (`WorkResult.Repaired`). Such a mark is younger than the attempt, which may have added an ignore rule: `Rules` in a mark has the rules of when it was taken (in no file, only while the attempt runs), and `hiddenAt` asks them, so that a file nobody listed is not taken for the chapter's. Give a wake that could not begin its request back with `Agent.GiveBack`. **An older loss is gone with it:** when the person had a folder in the place of a file, not staged, a rollback deleted it, in 1.3.7 too. The index still has the name as a file, and `onDisk` says that something is there. Ask `indexed` in `command_ports.go`, whose `folder` tells the two apart. Full `make check` GREEN on Linux (8,618 tests). An Intel Mac's binary has 159,376 bytes left. Published tags untouched. **Next, and first:** a chapter that takes a rule out of `.gitignore` lets git see the person's `.env`. When it passes, `.env` is in its commit. When it has run `git add -A` and fails, `.env` is deleted. Seen in a test. Every mark needs `Rules`, not only one that goes on.

**What git ignores is the person's too, 2026-12-24 (same session).** A chapter that took a rule out of `.gitignore` had the person's `.env` in its commit, and when it had run `git add -A` and failed, the rollback deleted it; up to 1.3.7 too. `MarkChapter` notes the ignored files now (`ignored` in `ChapterMark`: 73 ms for 100,000 of them, and in no file). `Rules`, `rulesOf` and `hiddenAt` from the note above are gone, because this says the same with less. Ask `mark.madeSince` whose a file is, and nothing else: it knows that a repository inside the project is `in/` in one list of git and `in` in another, and that what is in it is the person's when its `.git` is gone. In between, never released, a rollback deleted such a repository after `git add -A`. A folder with files of the person's that a chapter has made a repository is `around`: it stays and is named. After a commit, `commitOwn` takes out of the index what the chapter had staged of the person's (`theirs`), and never the chapter's own files, `SAGA.md` for one, which can have been there at the mark as well. What it had staged and is no longer on disk (`lost`) goes from the index too. A chapter that changes or deletes an ignored file cannot be taken back in that: no mark has the text. Full `make check` GREEN on Linux (8,866 tests). An Intel Mac's binary has 163,680 bytes left. Published tags untouched. **Next:** a chapter whose model commits by itself and then fails: the files are taken back and the commit stays in the history (known, not looked at yet).

**A chapter that commits by itself is checked, and taken back, 2026-12-24 (same session).** When a chapter's model had committed all of its work, `HasChanges` found nothing, so no gate ran and the chapter passed; in 1.3.7 too, tried with a gate that always fails. A commit since the mark is a change now, and `CommitChapter` returns the chapter's own commit when there is nothing to add (`allCommitted`). A failed chapter's commits had stayed in the history: over a clean tree with their files, because the rollback compared with `HEAD`, and otherwise without them, so that git showed all of it as undone and staged. `RollbackChapter` compares with the mark's own commit now, and `takeBackCommits` in `internal/engine/saga/branch.go` puts the branch back (`Branch` in a mark) and the person on it, also after an amend, a reset, another branch or a first commit. It names the commits and deletes none; a branch that the chapter made stays. A commit that the person makes on that branch while the chapter works goes the same way, as their edits do: kolk cannot tell. Read commits with `git rev-list`, because `git log` follows the person's settings. Full `make check` GREEN on Linux (9,146 tests). An Intel Mac's binary has 155,456 bytes left. Published tags untouched. **Next, in this order:** a chapter that has committed something and was then stopped: its commits stand and the next attempt builds on them, unchecked by themselves (`TestWhatTheAttemptCommittedStands` says so); then what the person had staged, or had in no commit, and is in a commit that the chapter made by itself and that passed: nobody tells them.

**What an attempt has committed goes back with the rest of it, 2026-12-24 (same session).** A chapter that had made commits and was then stopped left them on the branch: the next attempt built on them, and nobody checked them by themselves; in 1.3.7 too. `noteEnd` in `internal/engine/saga/attempt.go` notes where the attempt left the person now (`Ended` in a mark, from `place` in `branch.go`: the last commit, the branch, and which branches elsewhere have that commit). While `asItWasLeft` says that this is so, the next attempt takes the commits back, and one that goes on has them as its own to check, to commit and to roll back. In every other case they stand: the person committed on top, pushed, amended or took a new branch, or the attempt was killed. Compare with the mark through `compareWith`, and never with `HEAD`: a chapter can have moved it. `undone` in `command_ports.go` finds what a chapter committed and then undid itself, which its commit left out when the person had edits. `waited` in a mark has what the person changed while a chapter waited. A commit that was made when kolk was stopped counts (`makeCommit`). When the person stages something between two attempts, what the attempt had staged is no longer staged (`staged` in `attempt`). Full `make check` GREEN on Linux (9,758 tests). An Intel Mac's binary has 143,136 bytes left. Published tags untouched. **Next:** what the person had staged, or had in no commit, and is in a commit that a chapter made by itself and that passed: nobody tells them. A chapter that ran `git add -A` and committed `.env` is the worst of it.

**A chapter's own commits have nothing of the person's, 2026-12-24 (same session).** When a chapter's model had run `git add -A` and committed, the person's edits, new files and `.env` were in that commit, and nobody said so; in 1.3.7 too. `internal/engine/saga/apart.go` has it now. `mixed` finds what only the person had changed in the commits since the mark, also when a later one took it out again. Then `commitAs` puts the branch back to where the chapter began and commits the chapter's work once more from the index of its own; when a hook refuses that, or kolk is stopped, the chapter's commits are where they were. `canGo` says when they have to stay: pushed, older than the mark (`At`), or on a branch that did not have the mark's commit. Then the files are named and nothing moves. A file that both have changed is the chapter's, as before. The person's index is as it was at the mark for every file that is not the chapter's, also what they had announced with `git add -N`: `stray` in `commitOwn` replaces `theirs` and `lost`. A mark is read from `SAGA.md`, so anybody can have written it: ask `isPlace` before its `Head` or `Branch` goes into a command. Since the leaf before this one, never released, a `Head` with a semicolon in it was run. A new state of the person's files goes into `theirs` in `staged_test.go`, and a new thing that a chapter does into the table of `TestAChapterCommitLeavesWhatThePersonStaged`. Full `make check` GREEN on Linux (10,095 tests). An Intel Mac's binary has 130,848 bytes left. Published tags untouched. **Known, not fixed:** a chapter that takes the person's last commit off the branch (`git reset HEAD~1`, an amend) and passes is not named as having done so. A branch that the chapter made besides, or merged, keeps its commits with the person's files in them. **Next:** the first of those two.

**The commits from before a chapter stay on the branch, 2026-12-24 (same session).** After `git reset HEAD~1` in a chapter that passed, the person's last commit was off the branch, and with `--hard` its files were gone as well; nobody said so, in 1.3.7 too. `goForward` in `internal/engine/saga/branch.go` puts the branch where it was at the mark, before anything is committed, when the chapter has only gone back and has made no commit. With commits of its own (an amend, a squash, a rebase) it may have done what it was asked, so those stay, and `sayWhere` names what is not on the branch any more. It also says when the chapter leaves the person on another branch. `gone` is the list of those commits; ask it, and not whether `HEAD` moved. **Found with it:** a plain `git reset` takes a file that the person had staged as new out of the index. `git diff <commit>` then lists it as deleted, and `git ls-files --others` as new, so a chapter's commit had it. `chapterPaths` asks `unstaged` for such files and looks at them with an index that has them; ask it for what a chapter changed, and do not read either list alone. Full `make check` GREEN on Linux (10,234 tests). An Intel Mac's binary has 122,656 bytes left. Published tags untouched. **Known, not fixed:** a branch that the chapter made besides, or merged, keeps its commits with the person's files in them. When a chapter passes that had thrown away uncommitted edits of the person's (`git reset --hard`, `git checkout .`), nobody says so (read, not yet run). **Next, and first:** the second of those two.

**Edits that a chapter threw away are named, 2026-12-24 (same session).** After `git checkout .`, `git stash` or `git reset --hard` in a chapter that passed, the person's uncommitted edits were gone without a word, in 1.3.7 too. `internal/engine/saga/thrown_away.go` finds them: a file that the person had changed, that is different from the mark, and that is as in the last commit, as in the older one that the chapter had gone back to, or as it was staged. `sayThrownAway` names them with the `git restore --source=<the mark>` that brings them back; `TestEditsThatAChapterThrewAwayComeBack` runs that command. kolk does not run it by itself, because a chapter that moves code out of such a file leaves it the same way. What is on disk as the person had staged it is theirs, so it is not in the commit. After `git add -N`, `git checkout .` leaves a file with nothing in it; that one counts too. `ChapterVerifier.Save` writes `SAGA.md` again before a commit, as of an attempt that has not ended: `git clean` deletes it, and then no chapter could be committed. Full `make check` GREEN on Linux (10,375 tests). An Intel Mac's binary has 114,400 bytes left. Published tags untouched. **Known, not fixed:** when a chapter throws an edit away and then writes in the same file, that file counts as changed by both, and nobody says that the edit is gone. **Next, and first:** a file of the person's that is not in git yet. The mark has only its name, so when a chapter deletes or changes one (`git clean -fd`), nothing brings it back, not even a rollback. Seen in a real session.

**A mark has the person's files that git does not have yet, 2026-12-24 (same session).** It had only their names, so what a chapter deleted or changed of them was lost, also when the chapter was taken back; in 1.3.7 too. `Kept` in a mark is a tree with their text now (`internal/engine/saga/not_in_git.go`), up to `maxKept` for one and `maxAllKept` for all, and without what git ignores. It is made and read through a small git folder of kolk's own (`ownFiles`), which has the settings of the person's repository and no conversion, so the files are kept byte for byte: use that for anything else that is about files and not about commits. A rollback puts back what is gone or changed, and keeps a copy of what it writes over, because the person can have edited such a file while the chapter ran. A chapter that passes names them (`sayNotInGit`). `HasChanges` counts them: a chapter that had worked only on such files passed without its gates. When a chapter goes on, `Kept` also has what it had made before, so go by `mark.untracked()` and not by the tree. `sayWayBack` is the one place for a command that brings files back. Full `make check` GREEN on Linux (10,701 tests). An Intel Mac's binary has 93,824 bytes left. Published tags untouched. **Known, not fixed:** what git ignores (`.env`) has no copy in a mark; that waits for the owner, as for `/undo`. A chapter that was stopped or paused: the next attempt, or the one that goes on, does not put these files back yet. **Next, and first:** that one. **Then:** a rollback deletes what a chapter had moved, when there is no copy of it: a repository inside the project, a large file, `.env` under another name, or a file from outside of the project. Seen in a test for the repository.

**The next attempt at a chapter finds the person's files that git does not have, 2026-12-26 (same session).** What a stopped or failed attempt had deleted or changed of those stayed like that, and nobody said so; in 1.3.7 too. `KeptAfter` in a mark is `Kept` as an attempt left it, and `noteEnd` notes it down and names them. `lastToNotInGit` in `internal/engine/saga/not_in_git.go` compares the three (at the mark, at the end of the attempt, now) and says what the attempt `did` to them and what is different `since`. The next attempt puts back the first without the second, and names those in both. One that goes on has them in its new mark as they were before the attempt began (`withoutNotInGit`), so a rollback has all of it. After a kill, or a commit of the person's, nothing is put back and they are named (`sayNotAsTheyWere`). Mostly the only file that git does not have is `SAGA.md`, and then a mark has no `Kept`: look at that before you compare two trees. Full `make check` GREEN on Linux (10,851 tests). An Intel Mac's binary has 81,472 bytes left. Published tags untouched. **Next, and first:** a rollback deletes what a chapter had moved, when there is no copy of it: a repository inside the project, a large file, `.env` under another name, or a file from outside of the project. Seen in a test for the repository.

**The tests do not see the git settings of whoever runs them, 2026-12-26 (same session).** CI ran on git 2.56 for `7de893b`: the failures of `52cf204` are gone, and two tests failed that are green here. A saga asks who commits before it asks a model, and `TestASecondWakeAsksThePlannerWhenEveryChapterIsDone` had no name and address in its repository; git guesses one from the name of some machines, and not of GitHub's. `scripts/test.sh` gives git a global file with `user.useConfigOnly` now, and no other settings, so such a test fails here too: set `user.name` and `user.email` in the repository that a test makes. `TestRuntimeCoalescesAStreamFloodIntoAFewRepaints` wrote beside a session whose only key ends it, and on a slow machine nothing was written before that; it writes in `Ready` now, which comes before the first key. No production code changed. Full `make check` GREEN on Linux (10,851 tests). Published tags untouched. **Next, and first:** on GitHub's Mac `internal/checkpoint` and `internal/engine/saga` did not end in the ten minutes that Go gives a package. Then the one that the note above has: a rollback deletes what a chapter had moved.

**A snapshot store and a chapter start fewer gits, 2026-12-26 (same session).** On GitHub's Mac the tests of `internal/checkpoint` and `internal/engine/saga` did not end in the ten minutes that Go gives a package. They started git 388,000 times, and most of the time is that. A new store takes 3 now and not 15: `configure` in `internal/checkpoint/shadow.go` writes its settings into the file, which is 23 ms and not 93 on this Mac. In a saga ask `git rev-parse` for several things in one go, as `ownFiles` in `internal/engine/saga/not_in_git.go` does, and mind that the name of a folder can have a line end in it. `few_commands_test.go`, in both packages, counts what a store and a chapter start: when a number there goes up, let it be for something. The repositories that the tests make have their name and address written into the file as well. The two packages start 313,000 now, which may still be more than ten minutes there, so `scripts/test.sh` and the race job have a limit of thirty. Full `make check` GREEN on Linux (10,861 tests). An Intel Mac's binary has 77,408 bytes left. Published tags untouched, and CI has not seen this yet. **Next, and first:** a rollback deletes what a chapter had moved, when there is no copy of it: a repository inside the project, a large file, `.env` under another name, or a file from outside of the project. Seen in a test for the repository.

**A rollback leaves what a chapter only moved, 2026-12-26 (same session).** After `mv .env config/env` a failed chapter's rollback deleted `config/env`, because the chapter seemed to have made it, and that was the only copy; the same for a repository inside the project, a large file and a file from outside of it. In 1.3.7 too. `onlyCopies` in `internal/engine/saga/moved_here.go` finds what is older than the chapter (`Since` in a mark, also in that of one that goes on) and has a text that is neither in the mark nor in a file that is still there. Ask it before a rollback removes anything, and `clearFor` before git puts a file back: git deletes a folder that is in the place of a file, and a file in the place of a folder, without a word. What stays goes into the mark as the person's (`RollbackChapter`), so it is said once and the next attempt leaves it. Check `mark.keeps()` before `Kept` goes into a command: an earlier state of this change did not, and ran what somebody had written there. Full `make check` GREEN on Linux (10,969 tests). An Intel Mac's binary has 52,368 bytes left. Published tags untouched. **Known, not fixed:** a chapter that passes and has moved an ignored file to a name that git sees has it in its commit, `.env` as `config/env` for one, and nobody says so. The same after `cp .env env.txt`. Seen in a test. **Next, and first:** that one.

**No commit has an ignored file under another name, 2026-12-26 (same session).** A chapter that passed after `mv .env config/env`, or `cp .env env.txt`, had the key in its commit without a word, in 1.3.7 too, and so did a commit that its model made by itself. A mark notes size, date and hash of what git ignores (`noteTexts` in `internal/engine/saga/ignored_text.go`), in memory only: never write such a hash into `SAGA.md` or anywhere else, because a short key can be guessed from it. `fromIgnored` finds the files with such a text, and `commitOwn` and `mixed` leave them out and name them with where they are from. What chapters build is ignored too and is not the person's: `Worked` of a chapter ("At Work" in `SAGA.md`) says when each attempt was at work, and `notBuilt` forgets what was written then. `SAGA.md` is not JSON: a new field of a chapter needs its line in `FormatSagaMarkdown` and in `ParseSagaMarkdown`, or it is lost without a word. Full `make check` GREEN on Linux (11,033 tests). An Intel Mac's binary has 19,088 bytes left. Published tags untouched. **Known, not fixed:** a copy that the chapter has changed as well is not recognised; an ignored file that the person writes while a chapter is at work counts as built; a file that was left out has a visible name from then on, so a later chapter that moves it again can commit it; what another saga has built before counts as the person's. **Next, and first:** give bytes back, before anything else is added. Then: when a chapter throws an uncommitted edit of the person's away and then writes in the same file, nobody says that the edit is gone.

**A release compiles two packages of Go without copying small functions, 2026-12-26 (same session).** `net/http=-l` and `crypto/tls=-l` in `gcflags` of `.goreleaser.yaml`, as for kolk's own packages since December 23. That is 205 KB of an Intel Mac's binary, and no Go code changed. A connection takes 1 % longer, a stream 4 to 8 %, a small request 3 to 8 microseconds, over TLS on one machine. `scripts/test-release.sh` holds both lines. Measured and not taken: `math/big` 33 KB, `fmt` 29 KB and `reflect` 28 KB, which everything uses, `net` 16 KB, `crypto/x509` 12 KB. The four packages of kolk that are compiled as usual stay so. Full `make check` GREEN on Linux (11,033 tests), and the whole suite with the flags of a release as well. Run Go's own tests from Go's folder and not from this one: `go 1.25.0` in `go.mod` turns off what Go 1.26 has new, and nine tests of `crypto/tls` fail for that, with the flag and without. An Intel Mac's binary has 224,384 bytes left. Published tags untouched. **Next:** when a chapter throws an uncommitted edit of the person's away and then writes in the same file, nobody says that the edit is gone.

**An edit that a chapter threw away and wrote over is named, 2026-12-26 (same session).** After `git checkout` and a line of the chapter's own in the same file, the file is as in no commit, so nobody said that the person's edit was gone; in 1.3.7 too. `writtenOver` in `internal/engine/saga/written_over.go` asks git at which lines the texts differ, against the last commit, an older one that the chapter went back to, and what was staged. A change is gone when the old lines are there again and the person's are out of the file: ask both, because with repeated lines git shows an insertion at another place, and the first question alone was wrong for 186 of 1,445 random files. kolk names the file with `git diff <the mark>`, and not with `git restore`, which would take the chapter's lines out. `sayHow` in `not_in_git.go` is the one place for such a command. Full `make check` GREEN on Linux (11,065 tests). An Intel Mac's binary has 207,584 bytes left. Published tags untouched. **Known, not fixed:** where the chapter has written in the place of the person's change, or right beside it, kolk cannot tell and says nothing; a file without lines (a picture) is not looked at. **Next:** the next attempt at a chapter is told that the last one did not succeed, and not why. `Verification` of the chapter has the reason, and `chapterPrompt` in `internal/engine/saga/agent_worker.go` does not use it.

**The texts in `SAGA.md` come back whole, and the next attempt is told why the last one failed, 2026-12-26 (same session).** The goal and what a gate said went into the file as they were, and it is read line by line. So the second wake had only the first line of a goal; `## Failures` in the output of a test made kolk forget the chapters after it and the mark; and `- **Status**: done` made a failed chapter count as done. In 1.3.7 too. `internal/engine/saga/texts.go` has it now: lines after the first stand four spaces in (`textLines`), and `textReader` never reads those as anything else. A new field that can have several lines goes through both. Files of 1.3.7 are read as far as they can be: a line that is none of the saga's own (`isSagas`) goes on with the text before it. `gateFailureOutput` is one text for the repair, the chapter and the next attempt, with at most 12,000 bytes for each gate; before, a repair could be asked a megabyte. A new kind of line in `SAGA.md` belongs in `isSagas`. Messages name a saga with `sagaName`. Full `make check` GREEN on Linux (11,073 tests). An Intel Mac's binary has 203,424 bytes left. Published tags untouched. **Next:** what a person writes into `SAGA.md` themselves, a section with notes for one, is gone at the next wake without a word, and plan 10 says that people can edit it.

**What a person writes into `SAGA.md` stays, and they can add a chapter, 2026-12-26 (same session).** kolk wrote the file anew from what it knows of it, so a note, a list below a criterion or a section of theirs was gone at the next wake; in 1.3.7 too. A chapter that they added without a status was passed over: 1.3.7 called the saga complete. `internal/engine/saga/notes.go` has their lines now. The reader in `artifact.go` gives each line that `readField` does not know to `take`: it stays below the criterion or the chapter that it stands in, in its section (`below`), or in a section of theirs, which comes after the saga's own (`after`). A new field of the saga needs its line in `readField`, or it is taken for theirs and written twice. "Open Risks & Notes" is only theirs, so `OpenRisks` is gone. A chapter without a status is pending, and `chapterPrompt` has what stands below it. A real session showed that `thrownAway` called kolk's own rewriting of `SAGA.md` a chapter that had taken out the person's changes (never released); that file is left out there. Full `make check` GREEN on Linux (11,078 tests). An Intel Mac's binary has 199,104 bytes left. Published tags untouched. **Known, not fixed:** a line right below what a failed gate said counts as part of that, and goes with it. **Next:** what a person writes into `SAGA.md` while a chapter is at work is still lost, because kolk writes the file from what it read when the wake began.

**`SAGA.md` can be edited while a chapter is at work, 2026-12-26 (same session).** kolk wrote the file from what it had read when the wake began, so a note or a chapter that a person added in between was gone; in 1.3.7 too. `takeEdits` in `internal/engine/saga/edited.go` reads the file before each write (`persist`) and when a planner has answered. It takes notes, criteria and new chapters. The goal, the limits and which criteria are met stay, because a chapter could write itself a higher limit, and kolk says so. Lines that are only gone come back; when there are new ones as well, the file counts as edited and the lines that are gone are named. A file as in a commit from before the chapter is no edit (`isOld`): git has put it back. A rollback leaves `SAGA.md` alone now. `persist` can make `state.Chapters` longer, so take a pointer into it again afterwards, as `RunChapter` and `VerifyChapter` do. A chapter that was added while the next one was planned comes first, and the saga is not complete without it. Full `make check` GREEN on Linux (11,137 tests). An Intel Mac's binary has 186,640 bytes left. Published tags untouched. **Known, not fixed:** kolk cannot tell a person's edit from a chapter's; a chapter that is written as completed is not taken, and nobody says so. **Next:** the limit of chapters counts those that are written and not only those that were worked. So the last one is never tried again when it has failed, and a person who writes as many as the limit has none worked.

**A saga's chapter limit counts the chapters that are over, 2026-12-26 (same session).** It counted all that were written. So the last chapter that it allows was never tried again after it had failed, and a person who had written as many chapters as the limit had none of them worked, not even after they raised it to the number of chapters; in 1.3.7 too. `Chapter.open` in `internal/engine/saga/executor.go` says whether a wake still works on a chapter, for `nextChapter` and for the budget. At the chapter and the cost limit `sagaStopMessage` says in which line of `SAGA.md` the limit is, because every request after that ends the same way until it is raised. `TestTheRunStopsAtTheChapterCeiling` had said that none of three written chapters is worked with a limit of two; it says two now. Full `make check` GREEN on Linux (11,140 tests). An Intel Mac's binary has 182,544 bytes left. Published tags untouched. **Next:** a chapter in `SAGA.md` with a status that kolk does not know, `todo` for one, is passed over without a word, and the saga can be called complete with it.

**A chapter with a status that kolk does not know is asked about, 2026-12-26 (same session).** `todo`, `Pending` or `done` in `SAGA.md` was no status, and such a chapter was passed over without a word; when the planner had nothing more, the saga was complete without it; in 1.3.7 too. `readStatus` in `internal/engine/saga/artifact.go` knows a status in capitals, and `done`. With any other word `step` ends the wake with an error before a model is asked: kolk cannot tell whether `later` is a chapter to work on. It is no strike, and the file stays as it is. A chapter that says `verifying` is one that was stopped in the middle, and is worked again. While a chapter is at work the status of another counts no more than the limits do, and `keeps` names it; one that is new and has a word of the person's own is taken with that word. A new status belongs in `known`. Full `make check` GREEN on Linux (11,145 tests). An Intel Mac's binary has 174,288 bytes left. Published tags untouched. **Next:** the saga's own `Status` line is read the same way, and only `completed` and `blocked` exactly as kolk writes them end a saga (read, not yet run).

**The status of a saga is read the same way, 2026-12-26 (same session).** A person who wrote `paused` into `SAGA.md` had the saga go on all the same, and after `Done` a new request was a note for the old saga; in 1.3.7 too. `readSagaStatus` knows capitals, `done`, `in progress` and `in_progress`; any other word ends the wake with an error before a model is asked. While a chapter is at work a changed status is said and not taken. Every wake begins with a saga in progress, so that word in the file is never an edit: kolk itself writes the other ones. `SagaRunner.looked` is `SAGA.md` as `takeEdits` last saw it, so that an edit made while a chapter is planned is said once and not twice (never released). Full `make check` GREEN on Linux (11,151 tests). An Intel Mac's binary has 174,272 bytes left. Published tags untouched. **Next:** a file of the person's that git does not have and that is too large for a copy (`maxKept`): when a chapter changes it, nobody says so; only that it is gone is said.

**A change to a file without a copy is said, 2026-12-26 (same session).** A mark has no copy of a file of the person's that git does not have and that is larger than 10 MB, or closed. When a chapter wrote to one, nobody said so; in 1.3.7 too. `uncopied` in a mark is what those were like on disk, in memory only, and `nowOf` in `internal/engine/saga/not_in_git.go` compares size and date. The text is not compared, so a file that was only touched is named as well, and the message does not say by whom. It is said when an attempt ends, and once: a rollback takes what it has named out of `uncopied`. Such a change counts for `HasChanges`, so the gates run. A folder in the place of such a file, or a file in the place of a repository, counts as gone now. Full `make check` GREEN on Linux (11,187 tests). An Intel Mac's binary has 170,176 bytes left. Published tags untouched. **Known, not fixed:** after a kill nobody knows of these files, neither of a change nor that one is gone. **Next, and first:** the snapshots borrow objects from the person's repository. When an edit was staged as a turn began and `git gc --prune=now` runs afterwards, `/undo` stops with an error, and the file that it was to put back is gone from the folder. Seen in a test; `git gc` alone does no harm there.

**`/undo` works after `git gc --prune=now`, 2026-12-26 (same session).** A snapshot borrows what the person's repository has, and git removes what nothing there leads to: an edit that was staged when the turn began, once another is staged. `/undo` then stopped with an error, and the file that it was to put back was gone from the folder; in 1.3.7 too, once another turn had begun. `internal/checkpoint/borrowed.go` has it now. `keep` copies what is in a snapshot and not in the person's last commit into `kept`, a folder of objects beside the store's own, because git copies nothing that it can borrow. It costs some 30 ms at a snapshot after a change and nothing at one without. Before an undo writes, `whyStays` in `locked.go` asks whether the text is there: if not, the file stays as it is and is named with `Removed`. A snapshot that cannot be recorded begins once more with an empty index, because git does not look into a file that is as it was. In a test, give files an old date when git is not to look into them again. Full `make check` GREEN on Linux (11,335 tests). An Intel Mac's binary has 161,968 bytes left. Published tags untouched. **Known, not fixed:** what is in the last commit is only borrowed, so after `git reflog expire --expire=now --all` and `git gc --prune=now` on a branch that was amended, `/undo` says that it cannot read the snapshot and touches nothing. A text that is there and damaged is found only when the file is already removed. **Next, and first:** a saga's mark is made of objects in the person's repository that no commit has: see what a rollback does after `git gc --prune=now` (read, not yet run).

**Git keeps a chapter's mark, 2026-12-26 (same session).** A mark is made of git objects that nothing in the repository leads to, and git removes those: after two weeks, and at once with `git gc --prune=now`, which a chapter may run. Then the chapter could not be committed and not be taken back, and an edit of the person's that it had written over was gone; in 1.3.7 too. `hold` in `internal/engine/saga/held.go` packs what the mark has and tells git to keep that pack, with the `.keep` file that a fetch uses as well. Call it whenever a mark that is to last gets new objects, and give it an empty mark to let go. A new field of `ChapterMark` that is an object belongs in its list. Do not use a ref for such things: `git push --mirror` sends it, with what the person has not committed. When you give `git pack-objects --revs` a tree, name the tree of the commit that it can leave out too, or it packs the whole project. `places` in `not_in_git.go` says where the repository is. Full `make check` GREEN on Linux (11,433 tests). An Intel Mac's binary has 157,872 bytes left. Published tags untouched. **Known, not fixed:** the last commit is not in the pack, so after an amend, an empty reflog and `git gc --prune=now` a chapter cannot be taken back. When a chapter has passed, git keeps what it threw away for two weeks, as before, and no longer. **Next:** git's own housekeeping in the store of the snapshots (`git gc --auto` after a commit): not looked at yet.

**Git does not tidy up behind kolk, 2026-12-26 (same session).** After a commit git packs a repository when it has some 6,700 loose objects, in the background. It did so in the store of the snapshots, and after the commit that begins a subagent's tree in the person's repository, in 1.3.7 too. No undo was lost by it, but a store that is deleted meanwhile can stay in part. `gc.auto` and `maintenance.auto` are off in `shell.OwnGitSettings`: an older git asks for the first, a newer one for the second, so keep both. What a person, a model or a saga commits follows the person's settings. The price is disk: 12,000 new files of a few bytes take 49 MB for as long as the session is there, and 1.7 MB in a pack. In a test, `tidiesUp` and `textsIn17` in `git_settings_test.go` have git tidy up after a few files. Full `make check` GREEN on Linux (11,435 tests). An Intel Mac's binary has 157,840 bytes left. Published tags untouched. **Next:** a text in the store that is there and damaged: `/undo` finds that out only when it has removed the file.

**An undo reads what it will put back before it touches a file, 2026-12-26 (same session).** `git cat-file --batch-check` answers from the first line of an object, so a text that a disk had damaged was there for kolk. `git checkout-index` then removed the file, found the text cut off and stopped; in 1.2.2 to 1.3.7 the file was gone and the others were not put back. `unreadable` in `internal/checkpoint/borrowed.go` has git read each to its end (`--batch`): ask it, and not whether git has something, before anything is removed or written over. Such a file stays and is named with `Lost`, which was `Removed` in the leaf of `4a31c8d`. When another file has the lost text it stays too, also one that was there before the turn, because it is all there is (`onlyOne`); without that an undo deleted the copy after `cp own.txt copy.txt`, an edit of `own.txt` and `git gc --prune=now`. Git does not write a text anew that it has damaged, and does not look again into a file that is as it was. In a test, `damages` cuts texts off, and `stopsAt` has an undo fail half-way; it replaces `loses`. Full `make check` GREEN on Linux (11,543 tests). An Intel Mac's binary has 153,632 bytes left. Published tags untouched. **Known, not fixed:** a moved file with the lost text is named and not given its name back. **Next:** a file whose name is longer than some 225 bytes: `internal/atomicfile` may not be able to write it (read, not yet run).

**A file with the longest name can be written, 2026-12-26 (same session).** `internal/atomicfile` writes a temporary file first, and its name had all of the file's name and some 30 characters more, so a name of 230 bytes was too long for the system. Outside a git repository `/undo` stopped at such a file, in 1.3.1 to 1.3.7; inside one it did for a file that both had changed or that git ignores, never released. `beginning` gives the first 64 bytes, and no part of a letter: use it when you make a name from another one, and never add to the whole of it. Full `make check` GREEN on Linux (11,550 tests). An Intel Mac's binary has 153,632 bytes left. Published tags untouched. **Next:** a file of somebody else in a folder with the sticky bit, as `/tmp` has: an undo may stop there (read, not yet run).

**Somebody else's file in a shared folder is left alone, 2026-12-26 (same session).** In a folder with the sticky bit, as `/tmp` has, everybody may write, and only the owner of a file or of the folder may remove one. kolk asked only whether it may write to the folder, so by the code an undo or a saga's rollback would have stopped there. `IsLocked` in `internal/atomicfile/access_unix.go` looks at the owners too, so `shell.Unlock` says such a file is locked, and it is named with `Locked`. No undo was run against a real one, because that takes a second user: the rule is tested by itself, and `IsLocked` and `Unlock` against files that the system has in `/tmp` and `/var/tmp`, which are only looked at. Full `make check` GREEN on Linux (11,553 tests). An Intel Mac's binary has 149,488 bytes left. Published tags untouched. **Next:** the notice that a session's snapshots have stopped shows only the first line of what git said, which can be a warning and not the reason (read, not yet run).

**A session says when its snapshots stop, and why, 2026-12-26 (same session).** Only the start of a session printed `Store.Notice`. When a snapshot failed later, nobody was told, in 1.2.2 to 1.3.7 too, and `/undo` left what a command had changed. `RunTurn` compares `Notice` before and after `BeginTurn` or `ResumeTurn` and prints a new one before the model is asked; `Notice` is in the engine's `Checkpointer` for that. `reasonOf` in `internal/checkpoint/shadow.go` takes the first line that git marks with `error:` or `fatal:`, because the first line of all is often a complaint; use it when a person is to read why git failed. Full `make check` GREEN on Linux (11,561 tests). An Intel Mac's binary has 149,424 bytes left. Published tags untouched. **Next, and first:** a turn that is cancelled while its first snapshot is taken stops the snapshots for the rest of the session (seen in a test). And once they have stopped, `/undo` cannot take back the turns before either, though the store may still have them (seen in a real session). A cancelled turn is no error of the store, and a store that takes no more snapshots can still be read. That a session does not try again after an error is decided in plan 32, §1: leave that.

**A command that is stopped can clean up, and a cancelled turn does not stop the snapshots, 2026-12-26 (same session).** `shell.Run` killed a command at once, and a git that is killed leaves its lock: after Esc in a `git add` the person's own git did not work until they deleted `.git/index.lock`, in 1.3.7 too. When it was the first snapshot of a turn, the session had none from then on. `endGroup` in `internal/shell/exec_unix.go` sends SIGTERM to the whole group, waits until nobody of it is there, and kills what is left after `cleanUpGrace`. Start a one-shot child through `stopsAsAGroup`, as `git` in `worktree.go` does now; `exec.CommandContext` alone kills. In `snapshotTurn` and `ResumeTurn` an error with `ctx.Err()` set is a cancelled turn and says nothing of the store; every other one still does. Full `make check` GREEN on Linux (11,595 tests). An Intel Mac's binary has 145,328 bytes left. Published tags untouched. **Next, and first:** a kolk that is killed itself while a snapshot is taken leaves the lock in the store, and that session has no snapshots any more, not even when it is opened again (read, not yet run). Then: after the store has failed, `/undo` cannot take back the turns before that, though the store may still have them.

**A session opens again after a lock was left in its store, 2026-12-26 (same session).** The note above is wrong in one thing: a kolk that is killed leaves no lock, because its git goes on and ends by itself (12 of 12). What did leave one is an Esc in a snapshot, up to 1.3.7, and what still can is a git that is killed or a machine that goes off. Such a session had no snapshots any more, however often it was opened. `removeOldLocks` in `internal/checkpoint/shadow.go` removes a `.lock` that is older than twice `shell.DefaultTimeout` when the store is opened: no command of kolk's runs for so long. So do not give a command on the store a longer timeout without changing that. A younger lock stays, because a git may be at work. Nothing is removed in the person's repository. Full `make check` GREEN on Linux (11,614 tests). An Intel Mac's binary has 145,328 bytes left. Published tags untouched. **Next:** after the store has failed in a session, `/undo` cannot take back the turns before that, though the store may still have them.

**The turns before a failure of the store can be taken back, 2026-12-26 (same session).** When a snapshot failed, kolk let go of the store, and with it of every turn that was in it: `/undo` refused those, in 1.3.7 too. A store that has failed is `stopped` now and still read. Ask `taking()` in `internal/checkpoint/shadow.go` before anything new that records in the store, and `s.shadow != nil` before what only reads it. It takes no more snapshots until the session is opened again, as plan 32 §1 has it, also when the trouble is over. An undo or rewind of all needs a lock of git's own, so while something holds the store it stops with git's reason; files that git ignores and that have a copy are back by then, and the same command does the rest later. `/changes` says "something other than kolk's own edits" of a file when a turn without a snapshot may have changed it. Full `make check` GREEN on Linux (11,627 tests). An Intel Mac's binary has 145,296 bytes left. Published tags untouched. **Next:** after a turn without a snapshot in which only a command changed files, `/undo` says "no file changes", which kolk does not know.

**kolk says when it does not know what a turn changed, 2026-12-26 (same session).** Without a snapshot there are only the copies of kolk's own edits, so after a command `/undo` said "no file changes", in 1.3.7 too. The engine says at the end of a turn when nothing else ran in it (`SawAll`, which the store keeps as `Seen`), and of every other turn without a snapshot `/undo`, `/rewind`, `/changes` and `/diff` say that there is none. A turn is taken for unknown until then, so one in which kolk was killed, and one that went on after a pause, are too. Anything new that can change files without `preWrite` sets `Agent.ranUnseen`, as a command, a hook, a server's tool, a vendor's own tool and a landing do. In a test of the engine name files by their whole path: a relative one is read from the folder of the package. Full `make check` GREEN on Linux (11,667 tests). An Intel Mac's binary has 141,168 bytes left. Published tags untouched. **Next, and first:** after the snapshots have stopped, what a subagent writes in a tree of its own lands in the project without a copy, so `/undo` does not have it back, and kolk said that it has its own edits (read, not yet run).

**What a subagent lands has a copy, 2026-12-26 (same session).** A subagent's work comes into the project through `git apply`, and nothing copied the files before that. After the snapshots had stopped, an edit of the person's in such a file was gone, and `/undo` could not bring it back; the same with working snapshots for a file that is in git although an ignore rule covers it. In 1.3.7 too. `Isolator.Land` gives `keep` the names of all files that it is about to write or delete, once it is known that they fit, and writes nothing when `keep` fails. `Checkpointer.Record` takes several paths now, all or none: give it files that change in one go together, because one can take the place of a folder that others were in. `needCopies` in `internal/checkpoint/shadow.go` replaces `needsCopy`. Links and submodules have no text to copy: they are in `Landing.Unkept`, and the turn counts as one of which that is not known. `/changes` lists a file as deleted from its copy too. Full `make check` GREEN on Linux (11,764 tests). An Intel Mac's binary has 128,768 bytes left. Published tags untouched. **Next:** the other ways in which kolk ends a program, `killManaged` for `ollama serve` and the handover of a terminal: see whether they give it time to clean up, as `endGroup` does (not looked at yet).

**A crashed Ollama is started again, 2026-12-26 (same session).** When the `ollama serve` that kolk started crashed and left a worker with its output open, kolk never noticed: `cmd.Wait` waits for the end of a pipe that os/exec makes, also for `io.Discard`. Every message after that failed until kolk was started again, and the worker stayed in memory; in 1.3.7 too, seen in a real session with a stand-in. `startRuntimeProcess` in `internal/shell/process.go` gives output that nobody reads to the null device and has a pipe of its own for the panel, ends what is left of the group when the server has left, and waits half a second at most for its last lines. Do not set `cmd.Stdout` of a child that has children of its own to anything but a file. `Close` and `/localia stop` ask the group to leave and kill it after `cleanUpGrace`, as `endGroup` does for commands; `SignalManagedProcessGroup` is back when they have left. Not tried with a real Ollama that crashes. Full `make check` GREEN on Linux (11,815 tests). An Intel Mac's binary has 128,688 bytes left. Published tags untouched. **Next:** the sign-in of a provider's own program (`Handover`, `RunInSession`): a cancel kills it at once, and what that leaves in the terminal is not looked at yet.

**A sign-in that is stopped leaves the terminal as it was, 2026-12-26 (same session).** In a session without the full-screen interface (`TERM=dumb`) a provider's program signs in on the person's own terminal. Ctrl-C reaches both, and kolk killed it at once: what was typed after that stayed invisible, and a lock was left. After a crash in raw mode the session did not react to a line at all. In 1.3.7 too, seen in real sessions with a stand-in. `Handover` waits `cleanUpGrace` for the program before it is killed, and sends it nothing, because the terminal has told it already and a second signal would cut its cleaning up short. `term.Keep` notes how a terminal is set and puts it back: use it around anything that is given the person's terminal. `RunInSession`, the way of the full-screen interface, has a terminal of its own for the program; there a cancel asks the group to leave first now. Full `make check` GREEN on Linux (11,823 tests). An Intel Mac's binary has 128,624 bytes left. Published tags untouched. **Next:** what happens where no such terminal can be made (`term.ErrNoPTY`): its comment says that callers fall back to handing the terminal over, and `runConnectorLogin` seems not to (read, not yet run).

**Where kolk cannot make a terminal for a sign-in, it says how to sign in, 2026-12-26 (same session).** The note above read it right: nothing took over. On Windows, in a container without `/dev/pts`, or on a Mac on which all are taken, `/plogin` in the full-screen interface showed the system's error and nothing else, in 1.3.7 too. The session cannot step aside for it: its last read of the keyboard is still waiting when the screen is down, and takes the first line typed to the provider. That was tried in a real session, and the code for it, which no build could reach since 1.2.22, is gone, and so is the search for a terminal window (`login_window.go`): some 460 lines less. Every failure of `term.OpenPTY` is `term.ErrNoPTY` with its reason now, and `runPlanLogin` in `internal/cli/cmd_plans.go` answers it with the way that works, a session with `TERM=dumb`. Only `/update` ends a session for something else now. Before you hand the terminal to another program after the screen is down, remember that read. Not tried: Windows itself. Full `make check` GREEN on Linux (11,815 tests). An Intel Mac's binary has 136,880 bytes left. Published tags untouched. **Next:** the panel of `ollama serve`, which opens by itself in a session on a local model, lies over the newest lines of the conversation: the middle of this very message could not be read. Seen in a real session.

**The conversation is wrapped beside the panel of `ollama serve`, 2026-12-26 (same session).** In a session on a local model that panel opens by itself, stays, and is beside the newest lines, and the ends of those were cut: what kolk had just said could not be read until it had scrolled away. Never released, because the panel is newer than 1.3.7. `transcriptWidth` in `internal/tui/serve_panel.go` is how wide the conversation is drawn: ask it, and not for the width of the screen, when you measure the transcript. What leaves the frame is written at the whole width (`CommitOverflow`), because there is no panel in the scrollback. The window of the agents still cuts what is under it: it is over the oldest lines, and goes when the run ends. Full `make check` GREEN on Linux (11,825 tests). An Intel Mac's binary has 136,880 bytes left. Published tags untouched. **Open for the owner:** on a terminal of 80 columns the conversation has 43 of them for as long as the panel is open; the recommendation is that the panel closes by itself once the model has answered, and opens again when the server fails. **Next:** below 80 columns there is no panel, and `/localia serve` says all the same that it is open (read, not yet run).

**`/localia serve` says how things are, and never installs Ollama, 2026-12-27 (same session).** Without an Ollama on the machine it began to set one up, which the README keeps for `/localia setup`, an approved pull and the choice of a local model. On a terminal without room for the panel it closed one that nobody could see, and then said that it was open. When Ollama could not start the command did not say so, and for a server of the person's own the panel waited for lines that never come. None of it was released. `openServePanel` in `internal/cli/serve_panel_wire.go` does the work behind the command, with `EnsureInstalled`: use that, and not `Ensure`, for whatever is not one of those three. `Host` of a starter waits while a server is starting, up to 15 seconds, and through a whole setup, so call it, and `showServer`, only from a goroutine. `Runtime.ToggleServePanel` says whether there is room. A test that writes to a `Runtime` uses its own methods or holds `mu`: frames are painted from a timer, and one test that did neither turned the race run red on a busy machine. Full `make check` GREEN on Linux (11,842 tests). An Intel Mac's binary has 132,656 bytes left. Published tags untouched. **Next:** an Ollama that ends at once is waited for 15 seconds all the same, and `/localia serve` does not say what it had printed, "no space left on device" for one; only the panel shows that, after the 15 seconds. Seen in a real session with a stand-in. The first message to a local model seems to be the same (read, not yet run).

**An Ollama that ends at once is not waited for, 2026-12-27 (same session).** kolk asked its address for 15 seconds, also when the program had left after a moment, and then said only that it never answered; in 1.3.7 too. `waitReady` in `internal/local/hoststart.go` stops when the process has ended, and `notStarted` says how (`ManagedProcess.HowItEnded`) and why, in Ollama's own words. `lastWords` in `internal/local/last_words.go` hears what a server prints and keeps two lines: the first that begins as an error does (`isReason`), because a trace can follow it, and the last. Show a line of a program's output through `shownLine`, which takes out the codes for a terminal. `shell.StartManagedProcess` takes the writer for the output now, and `StartManagedProcessLogged` is gone. A server that stays after the session (`Persistent`) has no pipe to kolk, so for that one only the exit status is known, with the command that shows the rest. Full `make check` GREEN on Linux (11,858 tests). An Intel Mac's binary has 120,224 bytes left. Published tags untouched. **Next:** while a server is starting, the panel does not show what it prints: the line with its state waits for the start, and the output is drawn together with that. With an Ollama that hangs that is 15 seconds. Seen in a real session with a stand-in.

**The panel has what Ollama prints while it is starting, 2026-12-27 (same session).** It asked for the server's state before it drew anything, and `HostStarter.Host` waits until a start is over. So an Ollama that takes five seconds, or hangs, had "(no output yet)" beside it, whatever it had printed. Never released, because the panel is newer than 1.3.7. `HostStarter.Starting` in `internal/local/hoststart.go` returns the address of a server that is starting, and a channel that closes when that is over: ask it where you cannot wait, and `Host` where you can. It reads without the starter's lock, so call `begins` for any new way to start a server. Full `make check` GREEN on Linux (11,866 tests). An Intel Mac's binary has 119,968 bytes left. Published tags untouched. **Next:** who leaves kolk while an Ollama is starting waits for that start, 10 to 14 seconds when it hangs. In a session on a local model that begins when the session does. Seen in a real session with a stand-in; 1.3.7, which starts it with the first message, leaves at once before that.

**Nothing waits for an Ollama that is starting unless it needs one, 2026-12-27 (same session).** The full-screen session on a local model starts Ollama when it opens, and the starter's lock was held until that answered, or was set up. The status line asks for the server's state after every command and every turn, so each of them waited, `/exit` and a message stopped with Ctrl-C too: 13 seconds with an Ollama that hangs. Never released. The lock is a `patientLock` now (`internal/local/patient_lock.go`): take it with `LockFor(ctx)` wherever there is a context, so that whoever waits can stop. `HostStarter.Close` ends a start or a setup that is under way and lets nobody else begin one. Use `Glance`, or `glanceLocalHost` in `internal/cli`, for what is drawn again and again: it returns what was last observed while somebody else has the starter. `Host` returns an empty `Host` when its context ends first, which says nothing: check `ctx.Err()` before you show it. Read `Out` through `output()`. Full `make check` GREEN on Linux (11,878 tests). An Intel Mac's binary has 107,264 bytes left. Published tags untouched. **Next:** while a first message waits for Ollama to start, the status says "thinking", and a plain session or a one-line run says nothing at all. Seen in real sessions with a stand-in.

**Git does not tidy up behind a test, and the Mac's tests are in parts, 2026-12-27 (same session).** CI was red for `9ca9725`, and not for anything in kolk. Since 2.54 git repacks a repository in the background after a commit when it has a few small packs, and it was still at it when a test deleted its folder. `scripts/test.gitconfig` has the git settings of every test run now, that of the race job too; run the tests with `scripts/test.sh` or give them that file. A test that wants git to tidy up says so in its own repository, as `tidiesUp` does. On GitHub's Mac the saga's tests took more than 30 minutes, and tests of other packages missed their limits meanwhile: `scripts/test-part.sh` splits them, `KOLK_TEST_PART=rest` or `2/3` has `scripts/test.sh` run one part, and `test-workflow-pins.sh` fails when the parts of the CI job are not every test once. To try a newer git than the machine has, build it from its source into a scratch folder and put it first in `PATH`: it takes seconds. No production code changed. Full `make check` GREEN on Linux (11,878 tests).

**v1.4.0 is published, 2026-12-27 (same session).** The owner asked for a release once CI passes. Tag `v1.4.0` is `d621857`; the evidence is in `docs/october-release-checklist.md`. What people who use kolk see next goes under Unreleased in `CHANGELOG.md` again, and "up to 1.4.0" is what it is compared with. Push what is on `main` and wait for green CI before a page names a new version, because the site changes with `main`. When GitHub has no Mac for a job, the job is cancelled after 15 minutes with "not acquired by Runner": start that job again, it has not failed. Published tags stay as they are. **Next:** while a first message waits for Ollama to start, the status says "thinking", and a plain session or a one-line run says nothing at all.

**A message that waits for Ollama says so, 2026-12-27 (same session).** The line said "thinking" while the server was still starting, and a plain session or a one-line run said nothing, for up to 15 seconds; in 1.4.0 too. A backend that cannot reach its model yet reports `provider.ProgressWaiting`: `Detail` is what it waits for, and an empty one says that this is over. `LazyHostBackend.StreamChatObserved` in `internal/local/hoststart.go` does so after `waitGrace`, one second, so an Ollama that is there or starts as usual is not mentioned. `sayWaiting` in `internal/engine/provider_work.go` shows it on the activity line, or above the answer where there is no such line; a subagent has it in its row. `WorkDetail("")` takes a detail off the line. A backend that wraps another one has to pass `StreamChatObserved` on, or nothing is said. Full `make check` GREEN on Linux (11,890 tests). An Intel Mac's binary has 98,912 bytes left. Published tags untouched. **Known, not fixed:** `--output-format stream-json` says nothing of the wait in code mode, and neither does a `/compact` that is the first thing asked. **Next:** after the server is there it loads the model, which can take long on a machine without a graphics card, and the line says "thinking" again (read, not yet run): see whether Ollama tells that it is loading.

**A release is built with a current Go, 2026-12-27 (same session).** 1.4.0 and all releases before it were built with Go 1.25.0, because every workflow takes its Go from `go.mod`, and that named only the oldest one that can build kolk. Go's own checker lists 45 vulnerabilities in code that kolk calls, which later versions of Go have fixed. The `toolchain` line in `go.mod` is what a release is built with now, and what every check runs on; the `go` line stays the oldest for who installs from the source, and `make oldest-go` holds that in CI. Before a release, and when Go has a new patch, change the `toolchain` line and run `make vulnerabilities` (online, no key, not part of `make check`): the release workflow does the same before it publishes, and stops when something is known. The checker's version is in `scripts/check-vulnerabilities.sh`, and it needs a recent Go itself. The rehearsal of the archives looks into each program for the name of that Go. Measure sizes with the same Go: 1.26 makes an Intel Mac's binary some 350 KB larger than 1.25 did. Go 1.26 has fixes until 1.28 is out. Full `make check` GREEN on Linux with Go 1.26.12 (11,890 tests). An Intel Mac's binary has 65,680 bytes left. Published tags untouched. **Known, not fixed:** nobody is told when a vulnerability becomes known after a release: a weekly run of the same question would do that. **Next:** a release with this. Then what is said while Ollama loads the model.

**Every model that Ollama has is listed, 2026-12-27 (same session).** `hostGet` in `internal/local/host.go` read 4 KB of an answer and gave that back as if it were all of it, so from about nine installed models on kolk had no list of them: 1.2.20 to 1.4.0 showed an error in `/models`, did not know which models can use tools, and `/localia add` said that the server had none. It reads up to `hostMaxBodyBytes` now, 1 MiB, and an answer that is longer is no answer. When you limit what is read, ask for one byte more than the limit and refuse what has it. One model can have several names with one digest (`llama3.2:latest` and `llama3.2:3b`): what is remembered by digest takes its name from the list. A test with a list of models has more than a few of them, in the length that Ollama really writes, some 440 bytes each (`installed` in `many_models_test.go`). Full `make check` GREEN on Linux (11,898 tests). An Intel Mac's binary has 65,680 bytes left. Published tags untouched. **Known, not fixed:** without its cache a list asks Ollama about one model after the other, for up to 5 seconds, also for `/doctor`, which wants only their number; when `/api/tags` does not answer in time, `/localia add` still says that there are no models. **Next:** what is said while Ollama loads the model. Its source has the way: `/api/ps` does not name a model that is not loaded, and since some version between 0.30 and 0.35 it does not answer at all while one is loading. Older ones name it at once. Models from the cloud are never named there.

**A message says that Ollama loads the model, 2026-12-27 (same session).** That can take minutes without a graphics card, and the line said "thinking"; in 1.4.0 too. Ollama says nothing of it in the answer. `internal/local/loading.go` asks `/api/ps` beside the answer, once a message has waited for `waitGrace`: a model that is not named there is not loaded, and a server that does not answer within `loadSilence` is loading one. The latter is so since Ollama 0.33.0, by its source; an older one names a model as soon as the loading begins, so there the line goes back to "thinking" too early. A question that hangs is left hanging until the model is loaded or the message ends, and not asked again: each one keeps something waiting in Ollama. A model in the cloud is never named, so `/api/show` is asked first. Compare the names of models with `sameModel`: Ollama does not tell capitals apart, and a name without a tag is the latest. The window of a model that was asked for without its tag is known now, too. In a test give `grace` and `silence` each its own time: with one for both a loaded model seemed to load on a busy machine. Full `make check` GREEN on Linux (11,916 tests). An Intel Mac's binary has 53,040 bytes left. Published tags untouched. **Known, not fixed:** while Ollama loads a model for somebody else, a message to one that is loaded, and that has no word yet, says that it waits for the loading as well; other local servers (`/localia add` with LM Studio or llama.cpp) say nothing. **Next:** give bytes back, before much else is added. Then `/doctor` asks Ollama about each model only to count them.

**The program is 28 KB smaller, 2026-12-27 (same session).** The full export of a session put it into an unnamed struct, and Go writes each method of an embedded type once more for the struct around it, with the whole text of that struct in the name of each: 52 functions that nobody calls. `storedRecord` in `internal/cli/cmd_sessions.go` is the session without its methods. Do the same when you embed a type only to write it as JSON, and give the struct a name. What `--json` writes is the same, byte for byte. To find more, list `go tool nm -size -sort size` for names longer than 200 characters. Measured and not taken: Go's `strings` with `-l` is 61 KB, but the filter for keys takes 10 to 41 % longer and events 3 to 7 %; `crypto` is 126 KB, not measured for speed. Go 1.26 itself made an Intel Mac's binary 352 KB larger than 1.25 did. Full `make check` GREEN on Linux (11,917 tests). An Intel Mac's binary has 81,488 bytes left. Published tags untouched. **Next:** `/doctor` asks Ollama about each model only to count them.

**The names of Ollama's models are one question, 2026-12-27 (same session).** `/doctor` wanted to count them and `/localia` to list their names, and both asked about each model, one after the other, for up to five seconds. Use `local.HostModelNames` (`a.listHostNames` in `internal/cli`) where the names are enough, and `ListHostModels` with its cache file where it matters what a model can do. `listTags` in `internal/local/hostmodels.go` is the one place that reads `/api/tags`, and no list is an error there and never an empty one. `Runtime.Unlisted` says so of an added server, and `modelCount` in `internal/cli/cmd_doctor.go` words it: do not say that there are no models when nobody answered. Full `make check` GREEN on Linux (11,931 tests). An Intel Mac's binary has 77,376 bytes left. Published tags untouched. **Known, not fixed:** `/localia direct` says that no runner lists the model also when one did not answer; `/models` still waits up to five seconds for a list that does not come, and the first time it asks about each model one after the other. **Next:** nobody is told when a vulnerability becomes known after a release: a weekly run of `make vulnerabilities` would say it.

**A weekly run asks about the published release, 2026-12-27 (same session).** A vulnerability that becomes known after a release was seen by nobody. `.github/workflows/vulnerabilities.yml` runs on Thursdays: it looks up the latest published release, takes the Go that its tag names, and asks `scripts/check-vulnerabilities.sh released`. It is about the release and not about `main`, where the fix can be in while people do not have it. When it is red, change the `toolchain` line and publish a release. 1.4.0 names no Go, so it is red until 1.4.1 is out. `scripts/test-vulnerability-workflow.sh` holds that it has no secret and writes nothing. **In a public repository GitHub turns a schedule off after 60 days without activity**: the smoke test missed December 14 and 21 that way, and the push of the 22nd turned it on again. After a long pause look at the Actions page. Full `make check` GREEN on Linux (11,931 tests). Published tags untouched, and the workflow has not run on GitHub yet: start it by hand once after the push. **Next:** `/models` asks about each model one after the other the first time, for up to five seconds.

**What Ollama's list says is not asked again, 2026-12-27 (same session).** `/models` asked about each model, one after the other. From Ollama 0.34.1 on `/api/tags` says of each what `/api/show` says, from the same function (by its source), so `ListHostModels` asks only about rows that lack something. **Do not believe the capabilities in an older list**: from 0.30 to 0.34.0 it has some, but it does not read the chat template in the model's file, so a model with tools can be without them there. Ask a server about several models through `sideBySide` in `internal/local/side_by_side.go`, four at a time. `ListCloudModels` returned before it saved when its five seconds were over, so on a slow connection it began again every time and never had all: save what was learned first. Full `make check` GREEN on Linux (11,937 tests). An Intel Mac's binary has 68,704 bytes left. Published tags untouched. **Known, not fixed:** a model of the cloud that ollama.com does not answer for is asked about again each time. **Next:** `/localia direct` says that no runner lists the model also when one did not answer.

## Project pointers

- Plan index: `PLAN.md`. Checkpoint details: `CHECKPOINTS.md`. Migration queue order:
  A6 → A7 → A8 … one group at a time.
- Gates: `make check` (fmt/vet/test/arch/purity/platforms/lint/budgets/site/surface/
  installer/spec/release). Zero external deps; stdlib-only core is a hard rule.
