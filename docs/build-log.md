# Build log

What has actually been built, step by step, against the migration checklist in
`docs/plan/02-architecture.md` §12. The plan says what to do; this file says
what is done, how it was verified, and what changed along the way.

One line per step. Verification is a command someone else can re-run.

---

## 2026-10-07 — v1.3.7 verified publication and Homebrew handoff

Published immutable annotated tag v1.3.7 at
fe397f9848dc4ea5cb40e0aef6e1a079777b1324 (tag object
5cfbae146262cf1f04811ff5dbd2ed44b3f0e819), after committed snapshot 21 checks
and branch CI 37692468790 all six jobs GREEN. Release 37692924340 verify and
publish GREEN: tagged Linux make check 5,178 tests, 10,776,760 bytes,
cold/sandbox p50 1.4/1.5 ms and four-archive snapshot 21 checks.

Parent `PATH=/private/tmp/kolk-release-tools.K1LNJj:$PATH
./scripts/verify-release.sh v1.3.7` authenticated all public artifacts. Independent
offline exact tag-workflow/GitHub-OIDC Sigstore verification, four manifest
digests, regular archive members, expected architectures, under-11-MiB sizes,
clean CGO-free version/commit stamps and generator-identical tap formula CLEAN:
/private/tmp/kolk-v137-public-review.nnwHCA/REVIEW.md.

Tap f9af21d pushed. Real `brew update`, scoped
`brew upgrade onembyte/tap/kolk` 1.3.6 → 1.3.7 and `brew test onembyte/tap/kolk`
passed. The kolkrabbi alias reports stable/installed 1.3.7. Actual Brew PTY
effort/refresh metadata-only rehearsal passed; mock-backed code write and agent
plan/two tasks/synthesis left exactly two lines in private state/workspace.
Public installer equals site/install.sh: private fresh install, old-version
upgrade and up-to-date check passed. Real PTY `/update` upgraded another isolated
1.3.6 copy, then reported current 1.3.7 after restart. Rehearsal evidence and
scripts under /private/tmp/kolk-v137-handoff.EBwslT and
/private/tmp/kolk-release-tools.K1LNJj/rehearse-v137.py. All mock/PTY processes
closed; no remote model credit or credential inspection.

Homebrew cleaned its old package/cache as usual; immutable 1.3.6 downloads remain
available. No unrelated formula/cask upgrade. The owner's separate older curl
copy and real sessions were preserved; launch `$(brew --prefix)/bin/kolk` to
avoid PATH shadowing. The owner confirmed the source UI works. No fresh-key
onboarding or real vendor inference trial is claimed. Publication closed;
credential-free setup is next and open.

---

## 2026-10-07 — v1.3.7 publication preflight

Owner requested publication after testing the source TUI. Package only the
three verified effort/model-choice/public-refresh leaves below. Remote v1.3.7
is unclaimed; v1.3.6 and all prior tags remain immutable. Site/snapshot version
and paired contracts updated; changelog names exact scope and open onboarding.

Final `GOCACHE=/private/tmp/kolk-oct07-go-cache
GOLANGCI_LINT_CACHE=/private/tmp/kolk-oct07-lint-cache make check` GREEN:
5,181 tests, lint 0, five platform compiles, all contracts; full root race and
coverage GREEN (83.7%). Test-count floor raised to 4,662 (90% of current suite),
without relaxing size/performance budgets. Fresh non-author integrated TUI,
model/discovery and publication contracts CLEAN:
/private/tmp/kolk-v137-preflight-review.YSrYXa/REVIEW.md.
Committed snapshot, branch/release CI, signed assets and tap handoff pending;
preflight is not publication. Credential-free startup remains open.

---

## 2026-10-07 — public `/models --refresh` dispatch

The owner's source-TUI screenshot exposed an omitted boundary: the catalog
handler existed, but `/models` was missing from slash dispatch and its registry.
The preceding model-list leaf tested discovery/presentation, not this public
refresh entry point. Actual slash regression RED (unknown command), then GREEN:
wire the existing handler and advertise refresh through help/completion.

Non-author review also found `kolk help models` and `kolk help /models` were
rewritten to model switching by retired-verb guidance. Exact public help/refusal
regression RED, then GREEN with `models` → `/models`; strengthen the older
prefix-only help assertion. `kolk models` stays refused; no fifth outside verb.
Focused CLI race ×3 GREEN covers dispatch, force-refresh despite a fresh cache,
subsequent cached listing, help/completion and outside guidance. The fixture
accepts only GET metadata, not inference, and session/model/effort stay unchanged.
Final `GOCACHE=/private/tmp/kolk-oct07-go-cache
GOLANGCI_LINT_CACHE=/private/tmp/kolk-oct07-lint-cache make check` GREEN:
5,181 tests, lint 0, five platform compiles and all contracts. Binary 10,444,946
bytes; cold/sandbox p50 5.6/5.7 ms. Full CLI/TUI race GREEN (44.700/2.274 s).
Real `go run ./cmd/kolk help models` prints catalog refresh usage. Non-author
actual slash/TUI probes race ×30 GREEN (9.474 s), missing-dispatch and
missing-registry behavioral mutations RED. Uncached HTTP 503 is surfaced while
vendor rows remain visible. No TCP/DNS/inference or credential inspection;
scoped CLEAN: /private/tmp/kolk-model-refresh-review.uWsIjZ/REVIEW.md.
Closed locally; restart the process to load changes. No release or Homebrew
update is claimed.

---

## 2026-10-07 — distinct discovered models in the picker

Owner-directed follow-up. The Claude preview grouped all versions into family
aliases, while the picker depended on the conservative tier matrix, which
excludes newly discovered Claude/Codex models until a turn verifies them.
Test-first RED proved both omissions. Retain aliases but add unverified pinned
Claude rows (own context, no inferred rank, native hyphenated IDs). Presentation
offers all visible discovered models through the actual login, or names the
vendor sign-in without inventing a tier. Hidden/gone/absent seed choices are out;
`/pmodels` retains diagnostics. Tier derivation and continuity stay unchanged.

Parent affected-package race GREEN (provider/agentcli/cli/tui), final focused
race ×10 GREEN. Non-author focused/extra race ×30 GREEN covers future and legacy
versions, duplicates, context, hidden/gone seeds, disabled login, stable ordering,
actual-plan resolution, exact dispatch and sole pinned roster. Exact old-lister
and suppressed-discovered-rows overlays behavioral RED: scoped CLEAN.
Evidence: /private/tmp/kolk-model-versions-review.9CnEsr/REVIEW.md.

Final `GOCACHE=/private/tmp/kolk-oct07-go-cache
GOLANGCI_LINT_CACHE=/private/tmp/kolk-oct07-lint-cache make check` GREEN:
5,175 tests, lint 0, five platform compiles and all contracts. Binary 10,444,914
bytes; cold/sandbox p50 7.1/7.3 ms. No dependency or budget increase.
Metadata-only `KOLK_LIVE_VENDOR=1 go test ./internal/provider/agentcli
-run '^TestLiveCodexCatalogAnswers$' -count=1 -timeout=30s -v` passed using
Codex 0.160.1, including 6/6.1 models. Anonymous public gateway metadata had
Claude Opus/Sonnet 5 and 5.5; official vendor docs confirmed native ID spelling.
No inference; vendor authentication stayed vendor-owned and credential material
was not inspected or printed. No universal model-count assertion.

Closed locally, packaging pending together with the effort picker. Homebrew
remains v1.3.6. Source testing should refresh discovery with `/models --refresh`
before opening `/model`; cached family-only rows can otherwise survive the TTL.
Credential-free onboarding remains open and no published tag is rewritten.

---

## 2026-10-07 — bare `/effort` TUI picker

The owner's screenshot exposed a genuine remaining legacy command path in the
new TUI, not a PATH/version issue. Bare `/effort` now opens the existing purple
option overlay at the current level, with arrow/Enter, numeric choice and Esc.
Selection dispatches existing slash semantics/persistence. Explicit arguments
and plain REPL output remain unchanged; there is no provider or billing change.

Test-first helper/controller RED then GREEN; actual app.tuiRepl pipe-input
selection/Esc regression observes rendered readiness, not sleeping. Non-author
exact old-wiring mutation is behavioral RED; current actual dispatch race ×30
GREEN also covers current Enter and numeric choice. Default model questions,
refusal, cancellation/draft preservation, sanitized title and widths 0–80 passed
independent race ×30: scoped CLEAN. Evidence:
/private/tmp/kolk-effort-review.dGRtNZ/REVIEW.md.

`GOCACHE=/private/tmp/kolk-oct07-go-cache
GOLANGCI_LINT_CACHE=/private/tmp/kolk-oct07-lint-cache make check` GREEN:
5,170 tests, lint 0, five platform compiles, all contracts. Binary 10,428,386
bytes; cold/sandbox p50 6.6/7.6 ms. The UI leaf is closed locally, not published:
Homebrew still offers v1.3.6. Fresh credential-free startup remains open.
Full affected-package `go test -race ./internal/tui ./internal/cli -count=1
-timeout=300s` GREEN (2.401/42.599 s); post-doc plan/surface/diff checks GREEN.

---

## 2026-10-07 — v1.3.6 verified patch and Homebrew handoff

Annotated v1.3.6 at 631cd60a94fa54016768aaff52ae6c7f6f55a767 was published
only after branch CI 37667517349 passed all six jobs. Release 37668047438
verify/publish passed: tagged Linux full gate 5,159 tests, 10,760,376 bytes,
cold/sandbox p50 both 1.6 ms; snapshot 21 passed. Final local root race passed
(83.6%), and serial snapshot at the committed candidate passed 21 checks.
Parent public verifier and independent offline Cosign/archive/architecture/
formula verification CLEAN, exact tag-workflow/OIDC identity and four hashes.
Independent evidence: /private/tmp/kolk-v136-offline-review.sAQ1aT.

Tap3d36f53 was pushed after review; real Brewupdate/scoped1.3.5→1.3.6upgrade
and formula test passed. kolkrabbi alias resolves current1.3.6. Public installer
and real PTY /update each upgraded isolated1.3.5 copies, then reported current
after restart. Actual Brew code write +agent plan/two tasks/synthesis passed;
file exactly two lines, no remote model/credits. All mocks/updater PTYs closed.
Other formulae, casks, tap trust and the older curl binary were left unchanged
(Brew itself/tap metadata refreshed normally). PATH still selects that older
copy; test explicitly with $(brew --prefix)/bin/kolk --mode code.

The two CI follow-ups below are closed; fresh credential-free startup remains
open and takes precedence over optional optimizations. No published tag was
rewritten and no physical/GPU/subscription trial is implied.

---

## 2026-10-07 — ordinary-error recovery fixture readiness

Patch CI 37666528082 passed normal Linux/macOS tests, lint and budgets but
failed TestAChildErrorRecoveryDrainsAnInflightSiblingBeforeSaving in the race
job (112947064150). No data race was reported: the first child could fail and
correctly close scheduler admission before its supposed in-flight sibling
started. The original quiescent-save assertion then described a scenario the
fixture had not actually established. Release was held at that point; no rerun masking.

Independent private scheduler-yield overlay reproduced the exact old RED
under GOMAXPROCS=1/race, no network: first settled, two siblings still queued.
Codex added secondStarted: failed-child's factory waits (or observes context
cancellation), and the in-flight child's StreamChat signals readiness. The
original child backend and provider-handle semantics are retained. Production
orchestrator SHA-256 remains ca11730a78f4d7bf4e6a2491adce8ac5fd7da8eafa2e82e5ec07af1304e4ffe4.
No scheduler, error-recovery or third-task admission assertion was relaxed.
Parent focused recovery race ×100 passed. Independent scheduler-yield old RED,
fixed race ×100 GREEN and ordinary/pause recovery race ×30 GREEN; scoped CLEAN.
Evidence: /private/tmp/kolk-recovery-fixture-review.MUVZzO. Full gate passed:
5,162 tests, lint 0, all contracts/platforms, unchanged size 10,428,370 bytes;
cold p50 5.9 ms, sandbox p50 7.5 ms. Final root race and fresh branch CI
subsequently passed; publication evidence is in the closeout above.

---

## 2026-10-07 — parallel fallback transcript race, v1.3.6 candidate

Documentation CI 37632527908 at dbeadf7 caught a real data race, not a flaky
assertion: runOneTask's fallback announcement wrote directly to a.Out while
the scheduler's noteRunCost wrote to the same transcript. v1.3.5's earlier
green runs remain historical evidence, not proof against this interleaving.

TestParallelFallbackNoticeStaysInTheChildReport was RED for both transcript
and live surfaces: worker bypassed private transcript buffer. The one-line
fix uses the existing per-child out writer. Reports flush in plan order and
retain exactly one warning; the live route callback still announces fallback.
No locking wrapper was added to tests to mask the production write.

Parent focused engine race/fallback/continuity/report-order tests passed ×30.
Full root `go test -race -coverprofile=<private temp>/coverage-v1.3.6.out
-count=1 ./...` passed, 83.6% coverage. Four-archive snapshot passed 21 checks.
An initial full gate overlapped GoReleaser deleting dist, so an architecture
walk found that directory absent; repeat serially after snapshot completion.
The serial `make check` passed: 5,162 tests, lint 0, five platform compiles,
all contracts; binary 10,428,370 bytes, cold p50 6.2 ms, sandbox p50 8.4 ms.
Independent no-network backend race probe ×30 GREEN, old-writer overlay RED
for plain/live cases. It also pins live callback and monotonic durable fallback
event while a scheduler writes concurrently. Scoped fix CLEAN; version/site
contracts independently passed. Evidence: /private/tmp/kolk-output-review.CPV9Em.
Listener-based review execution hit approval-review limits; the pure probe ran
without network/escalation. Fresh branch CI/publication and tap were held then;
the later fixture follow-up and verified publication are recorded above.
Never rewrite the existing v1.3.5 tag. Fresh-key onboarding remains queued.

---

## 2026-10-07 — v1.3.5 publication and package handoff

Published annotated v1.3.5 at 05986d115392b25a44a709c9dc829338304f0e73 only
after branch CI 37628950051 passed all six jobs. Release 37629415554 verified
the tagged full gate (5,156 Linux tests; 10,760,376 bytes; cold/sandbox p50
2.3 ms each), rehearsed four archives, signed/published and verified assets.
Parent and non-author `scripts/verify-release.sh v1.3.5` both passed Sigstore,
four checksums and downloaded host identity. Tap 387c7c5 matches generator
output and authenticated manifest exactly; non-author CLEAN before push.

Actual baseline fresh Brew1.3.4 install/test, scoped Brewupgrade1.3.5 and
formula test passed; kolkrabbi alias resolves the same formula. Isolated
public installer and real PTY `/update` each upgraded1.3.4→1.3.5, then reported
up-to-date. Actual Homebrew binary completed mock code write and agent plan,
two delegated tools and synthesis; file exactly two lines, no API credit spent.
Old curl binary and user session/settings preserved; PATH still selects the
older copy, so use `$(brew --prefix)/bin/kolk --mode code` for this release.

Fresh no-credential PTY startup uncovered a pre-existing onboarding gap:
the process exits before the session that `/key` guidance needs. Independently
confirmed, no model call made. Existing credentials or a compatible/local
endpoint still work. This next correctness leaf is explicitly open before
optional optimization; its TDD contract and release evidence are recorded in
docs/october-release-checklist.md. Published tags are never rewritten, and no
unperformed subscription/GPU/physical-terminal trial is called verified.

---

## 2026-10-07 — deterministic release-gate fixtures

CI 37628431599 at 0d102e3 subsequently passed all six jobs, including real Linux
ownership, recovery race/coverage, budgets, macOS and guardrails. Final packaged
help review also caught obsolete width/accounting prose below the flag table;
positive and inverse help tests were RED for five assertions, then GREEN.
The old static surface gate required that wrong width prose and was corrected
to pin model/reasoning/tool budgets, whole-plan retention and the data directory.
Non-author focused help race ×10 CLEAN; lint 0, surface 24 and plan 110 passed.
This help-only follow-up requires fresh branch CI before tagging.

Follow-up CI 37626548802 rejected three Linux jobs because the listener test
used `PID + 1` as a foreign process. Linux may use that ID for a thread sharing
the current process's descriptors. The negative check now uses a real owned
child process with no inherited listener; production ownership checks remain
unchanged. Local listener race ×10 passed; Linux CI remains mandatory.

The race job also exposed a scheduling assumption in the recovery-drain
fixture: a first child's tool error can correctly close admission before the
second child opens. A readiness barrier now establishes the intended two-live-
children scenario before failing. Independent scheduler-yield overlay under
GOMAXPROCS=1 reproduced the old fixture's two timeout failures and passed the
fixed fixture ×10. Original admission/drained-save assertions are unchanged;
failure cleanup now cancels and joins the run. Parent focused engine/CLI race
×30 passed. Independent evidence: `/private/tmp/kolk-listener-review.gqt4dR`.

The full local gate under concurrent suite load exposed an older cached-startup
test's 400 ms speed threshold (observed 732 ms with the correct cached model).
It now keeps network responses blocked until startup returns and uses only a
failure timeout, checking the actual nonblocking contract rather than CPU load.
Focused race ×20 passed. `--effort` help is also corrected from orchestration
width to model/reasoning/tool budgets; a new help regression was RED then GREEN.
These are focused O10.1 improvements, not closure of its remaining test queue.

Independent cached-startup mutation proved why the root deadline must precede
the catalog's four-second fallback timeout: the superseded five-second fixture
passed the synchronous-request mutant; the corrected deadline refused it after
two seconds. Current unmutated fixture race ×10 passed. Final five-file delta
review CLEAN; no production listener/scheduler change. Shared `make check`
passed 5,159 tests, lint 0, all five platform compiles and every contract gate.
Size remains 10,428,370 bytes; cold p50 7.3 ms, sandbox overhead p50 8.3 ms.
The final deadline correction also passed parent focused race ×20.

---

## 2026-10-07 — Linux release budget follow-up

Candidate `b042dbb` passed Ubuntu/macOS tests, lint, guardrails and the new
race/coverage job (Ubuntu total 83.1%, coverage artifact uploaded), but CI run
37624838397 refused the Linux size budget: **10,760,376 bytes = 10.26 MiB**,
above the old 10,458,731-byte ratchet seeded from September's Darwin build.
Cold start was 1.7 ms and native sandbox overhead 1.2 ms; 5,155 Linux tests
cleared the 4,642 floor. No tag was published from this failed run.

The baseline is explicitly rebased to this measured Ubuntu size. The added
bytes buy V43's durable compressed recovery/validation and continuation,
managed Localia runtime installation/GPU/lifetime handling, typed work records
and terminal rendering. The +10% ratchet and 20 MiB absolute ceiling remain;
an additional check now compares the *actual* build to the public promise,
not just its historical baseline. README/site consistently say **under
11 MiB**, including units. Local Go 1.26.4 cross-build of Linux/amd64 measures
11,153,570 bytes (10.64 MiB); Darwin/arm64 measures 10,428,370 (9.95 MiB).
CI's Go version follows go.mod's 1.25 line. These are distinct measured builds,
not a claim that every platform produces identical bytes.

Independent four-platform stripped Go 1.26.4 builds: darwin/amd64 11,363,696
(largest, 10.84 MiB), darwin/arm64 10,428,370, linux/amd64 11,153,570 and
linux/arm64 10,223,778 bytes; all meet the 11 MiB public bound. Independent
unchanged-script scratch matrix: baseline and 11 MiB minus one byte pass;
11 MiB equality fails the public claim, 11,836,414 fails the ratchet and
20 MiB plus one fails the absolute ceiling. Site probes reject both old MB
units and numeric drift. Non-author verdict CLEAN; site 474 checks passed.

Current size map, `CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath`
and `go tool nm -size -sort size`, Go 1.26.4, top 30. `nm` includes address-space
symbols, so these figures must not be added up as file size; e.g. the DRBG
memory buffer is not 32 MiB of shipped file contents.

```text
33554432 crypto/internal/fips140/drbg.memory
712344   go:func.*
93464    runtime.mheap_
88064    crypto/internal/fips140/nistec.p256PrecomputedEmbed
69632    runtime.cgroupScratch
30736    crypto/internal/fips140/edwards25519.basepointTablePrecomp
27550    internal/cli.(*app).runConfig
26489    runtime.findfunctab
25029    protocol.validateEventData
21782    chacha20poly1305.chacha20Poly1305Seal.abi0
19592    crypto/internal/fips140/sha3.keccakF1600.abi0
19426    unicode/norm.decomps
19426    chacha20poly1305.chacha20Poly1305Open.abi0
17280    x/net/idna.idnaValues
16576    unicode/bidi.bidiValues
16507    internal/cli.(*app).slash
16064    runtime.semtable
13270    crypto/tls.(*clientHelloMsg).marshalMsg
12604    runtime.typelink
12416    unicode/norm.nfkcValues
12295    internal/engine.(*Agent).streamChatOnObserved
12091    crypto/tls.(*Conn).readRecordOrCCS
11845    internal/engine.(*Agent).runSubagent
11768    internal/cli.(*app).newAgent
11611    time.parse
11141    internal/engine.(*Agent).runOrchestrated
11136    internal/strconv.pow10Tab
10521    unicode.map.init.2
10520    net/http.(*Transport).dialConn
10440    runtime.memstats
```

Text-symbol sums for selected application packages: CLI 425,778; engine
413,451; TUI 209,829; local 148,217; agentcli 95,704; session 64,863; zstd
43,549 bytes. O13 remains the measured function-refactor queue; disabling
recovery, redaction or runtime safety is not a size optimization.

---

## 2026-10-07 — interrupted V43 closeout and optimization audit

Preserved the prior V43 working tree and ordered its remaining recovery,
surface, optimization, walk-back and distribution leaves. Untouched baseline
`make check` passed 5,119 tests. October tests exposed unsafe vendor fallback,
lost TUI resume claims and missing saved main-state validation; fixes and
independent real-runtime/durable-restart evidence are recorded in CHECKPOINTS.
O10.3–5/O17 add SHA-pinned CI race/coverage and real executable smoke tests.
Full race+coverage passed (83.6%); the instrumented run also found and fixed a
file-size-limit test-helper leak without weakening its EFBIG assertion.

Final `make check` passed 5,158 tests, lint 0, five platform compiles and every
contract: site 474/surface 21/installer 72/spec 29/release 24/workflow 41/
verifier 30/smoke 18/plan 110/pins 57. Stripped darwin/arm64 size 10,428,370
bytes (9.95 MiB), cold p50 6.3 ms, sandbox overhead p50 7.4 ms; binary ratchet
unchanged, test floor raised to 4,642. GoReleaser 2.17.1 snapshot passed 21
checks across four archives and host identity. Independent final delta CLEAN.

Release target v1.3.5. Publication/tap verification is recorded only after it
happens. Remaining optimization work is ordered in
`docs/optimization-resume-audit.md`; physical/vendor/GPU trials remain open.

---

## Step 3 — split `cmd/kolk/main.go` into `internal/cli/*`

**Status:** done, 2026-08-22 · **Tests:** 22 → 44 · **Binary:** 5.82 MB · `go vet` clean

`main.go` went from 606 lines to 21. Everything moved per the §4 table:

| From | To |
|---|---|
| `main()` flag loop, session/model resolution, engine construction | `internal/cli/run.go` |
| `main()` dispatch, `printUsage`, `printJSON`, `orDefault`, `configDir`, `sessionsDir` | `internal/cli/cli.go` |
| `runREPL`, `yoloTag` | `internal/cli/repl.go` |
| `handleSlash` | `internal/cli/slash.go` |
| `runConfigCmd`, `saveCfg`, `maskKey` | `internal/cli/cmd_config.go` |
| `runStatsCmd` | `internal/cli/cmd_stats.go` |
| `runSessionsCmd` | `internal/cli/cmd_sessions.go` |
| `runModelsCmd`, `formatPricing` | `internal/cli/cmd_models.go` |
| `fatal` | `internal/cli/exit.go`, as an exit-code table |
| `resolveBaseURL` | `internal/config/resolve.go` |

### What the step added beyond the move

- **`cli.Main(ctx, args) int`.** Nothing below `cmd/` calls `os.Exit` any more, which
  is what makes the surface testable in-process instead of by subprocess.
- **The command table** (`cli.go`) is the single source for dispatch, `kolk help`,
  and the generated "usage:" line each command prints when misused. `kolk help
  <command>` renders a verb's grammar from the same table. A command cannot exist
  undocumented, and a usage string cannot drift from what dispatch accepts —
  both are asserted by tests rather than promised.
- **The flag table** (`flags.go`) is the single source for parsing and for the
  Flags section of help, with the same guarantee.
- **Exit codes** (`exit.go`): 0 ok · 1 error · 2 usage · 3 budget (reserved for
  saga) · 130 interrupt. `UsageError`, `BudgetError` and `GuidedError` map onto
  them; `exitCode` unwraps, so a wrapped `context.Canceled` still exits 130.
- **`GuidedError`** exists to keep the North star honest: a first-run failure
  must end in a line the user can paste. The type carries the hint lines, so the
  obligation is structural rather than remembered.
- **Streams are injected** (`app{stdout, stderr, in}`). One shared `bufio.Reader`
  for stdin, because the REPL and tool confirmations must not each buffer it.

### Deliberate behaviour changes

Three, all in the direction of catching mistakes earlier:

1. **An unknown flag is now exit 2, not prompt text.** `kolk --mdoel gpt-4` used
   to append `--mdoel gpt-4` to the prompt and bill the default model.
2. **A flag missing its value is now exit 2.** `kolk -m` used to be ignored.
3. **`--` ends flag parsing** and `--long=value` is accepted, which together are
   the only way to write a prompt or a value that starts with a dash.

`kolk fix the failing test` still reaches the prompt: dispatch only diverts on an
exact command-table hit.

### Verification

```sh
go build ./... && go vet ./... && go test ./...        # 44 tests, all green
go run ./cmd/kolk-mock                                 # prints a URL
kolk --base-url <url> -y -p "create the hello file"    # in a scratch dir
```

The mock run was done end-to-end against the built binary: the turn streamed, the
`write_file` tool executed, `hello-from-mock.txt` appeared, the session was saved
and `kolk stats` reported 2 calls / 230 tokens / $0.0019. `kolk help`, `kolk help
config`, `kolk sessions`, `kolk stats`, `kolk config set-key`/`show` and the
bad-flag and no-key paths were each run and their exit codes checked by hand.

### Not done here, on purpose

`configDir()`/`sessionsDir()` are still the prototype's hardcoded `~/.config/kolk`,
sitting in `cli.go`. They become `internal/paths` at step 5 with the XDG split.
`maskKey` likewise becomes `secret.Redact` at step 5. `internal/engine` was not
touched at all: mode dispatch is frozen until `docs/plan/06-modes.md` lands.

---

## Step 5 / L0.5 — terminal facts

**Status:** done, 2026-08-23 · **Tests:** 197 → 198 · **Binary:** 6.14 MB ·
**Cold start p50:** 5.0 ms · `go vet` clean

`internal/term` now owns three facts needed by every terminal surface: whether a file is an actual
terminal, whether color is wanted, and the safe output width. It does not render ANSI, manage a
TUI, or change CLI output.

### TDD record

**Red:** `TestIsTerminalRejectsTheNullDevice` opened `os.DevNull` and failed because the initial
implementation equated `os.ModeCharDevice` with a terminal:

```text
--- FAIL: TestIsTerminalRejectsTheNullDevice
    term_test.go:104: /dev/null is a character device, not a terminal
```

**Green:** `IsTerminal` now delegates to native console probes isolated by build target:

- Darwin: `unix.IoctlGetTermios(..., unix.TIOCGETA)`
- Linux: `unix.IoctlGetTermios(..., unix.TCGETS)`
- Windows: `windows.GetConsoleMode`
- other targets: an explicit false-returning stub until that OS has a real probe

This uses `golang.org/x/sys v0.47.0`, the dependency already reserved exclusively for
`internal/term` by the architecture allow-list. The root dependency count is now 1.

**Refactor:** the portable color and width policy remains in `term.go`; only the OS question moved
behind `isTerminal`. The generic package has no platform constants or build constraints.

### Verification

```sh
go test ./internal/term -count=1
go test -race ./internal/term -count=1
GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go test -c ./internal/term
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go test -c ./internal/term
make fmt-check && make vet && make arch && make purity && make buildtags && make budgets
./scripts/test.sh
```

All gates passed. The full suite reports 198 tests. The architecture, purity, build-tag, 20 MB
binary, 30 ms cold-start, test-floor, and dependency-count gates are green.

### Not done here, on purpose

Live terminal resize, ANSI/VT enablement, rendering, and TUI behavior belong to migration step 14
and PLAN item 11. File locking is the separate L0.7 checkpoint. No mode, config, engine, or CLI
behavior changed.

---

## Step 5 / L0.6 — sortable identifiers

**Status:** done, 2026-08-23 · **Tests:** 198 → 211 · **Binary:** 6.14 MB ·
**Cold start p50:** 5.1 ms · `go vet` clean

`internal/xid` now generates self-describing, lexically sortable ULIDs for sessions, turns, events,
tool calls, and delegated tasks. It owns no persistence and has no caller yet; this checkpoint
stabilizes the primitive before the protocol and session-format cuts depend on it.

### TDD record

Three boundaries were demonstrated red independently:

1. `Valid`, `Time`, and `KindOf` accepted a bare ULID, an empty prefix, and arbitrary prefixes such
   as `unknown_…`, despite the package contract requiring typed IDs.
2. `New(Kind("unknown"))` emitted an ID that the corrected validator rejected.
3. An all-`FF` 80-bit monotonic counter wrapped to zero and moved the next ID backward.

**Green:** one `split` parser now owns kind and body validation for all three query functions.
`New` rejects unknown programmer constants at its boundary. Counter overflow advances the logical
millisecond and draws fresh entropy instead of wrapping backward; ordinary generation retains all
80 entropy bits.

**Interoperability:** `TestOfficialULIDVector` checks both directions against
`01ARYZ6S41TSV4RRFFQ69G5FAV` / `1469918176385`, published by the canonical ULID implementation,
and verifies the specification's case-insensitive input rule. This prevents an encoder and decoder
with the same private mistake from passing only by agreeing with each other.

**Refactor:** validation of known kinds, length, Crockford alphabet, and the two overflow padding
bits is centralized. A fuzz target asserts that `Time`, `Valid`, and `KindOf` agree for arbitrary
bytes.

### Verification

```sh
go test ./internal/xid -count=1
go test -race ./internal/xid -count=1
go test ./internal/xid -run '^$' -fuzz '^FuzzParserConsistency$' -fuzztime=2s
make fmt-check && make vet && make arch && make purity && make buildtags && make budgets
./scripts/test.sh
```

All gates passed. The fuzz run executed 256,046 inputs without a panic or parser disagreement. The
full suite reports 211 tests; architecture, purity, build-tag, binary, startup, test-floor, and
dependency-count budgets remain green.

### Not done here, on purpose

No existing session filename or stored row was migrated. The session format adopts these IDs at
migration step 10; protocol envelopes adopt them at steps 6–7. Cross-process total ordering is not
claimed: the later event bus owns sequence numbers for replay and merging.

---

## Step 5 / L0.7 — cross-process file locking

**Status:** done, 2026-08-23 · **Tests:** 211 → 217 · **Binary:** 6.14 MB ·
**Cold start p50:** 6.4 ms · `go vet` clean

`internal/lock` now serializes file-backed read-modify-write operations across independent
Kolkrabbi processes. Immediate `Try` and context-bounded `Acquire` share the same exclusive OS lock;
`BusyError` carries the holder PID so credential and login commands can give a useful next action.

### TDD record

**Red:** the first contract test did not compile because `Try`, `Acquire`, `File`, `ErrBusy`, and
`BusyError` did not exist. It specified the complete smallest behavior before implementation: mode
`0600`, one owner, typed contention with a PID, idempotent close, and reacquisition.

**Green:** Darwin and Linux use non-blocking `flock(2)`. `Acquire` retries with bounded backoff until
its context is cancelled or expires. The owner truncates and syncs its PID only after taking the OS
lock; stale PID text is therefore diagnostic only and can never create ownership. Every failure
path closes its descriptor.

**Cross-process proof:** a child test process acquires the lock and waits on stdin. The parent sees
`ErrBusy` with the child's real PID, then closes the pipe; process exit releases the kernel lock and
the parent immediately reacquires it. The lock path deliberately remains. Removing it would allow
two processes to lock different inodes.

**Refactor:** platform operations are two private functions behind build tags. Windows compiles to
an explicit `ErrUnsupported` boundary until migration step 13 adds and exercises `LockFileEx`; it
does not pretend an in-memory mutex protects separate Windows processes.

### Verification

```sh
go test ./internal/lock -count=1
go test -race ./internal/lock -count=1
GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go test -c ./internal/lock
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go test -c ./internal/lock
make fmt-check && make vet && make arch && make purity && make buildtags && make budgets
./scripts/test.sh
```

All gates passed. The full suite reports 217 tests. Architecture, purity, build tags, binary size,
startup time, test floor, and dependency count remain within budget.

### Not done here, on purpose

The credential manifest consumes this package in owner-trial checkpoint T0.1. No existing writer
was changed here, and there is no distributed/network-filesystem locking claim. Windows runtime
support stays a named step-13 task rather than an untested promise.

---

## Step 5 / L0.8 — platform-boundary closure

**Status:** done, 2026-08-23 · **Tests:** 217 · **Binary:** 6.14 MB ·
**Cold start p50:** 6.1 ms · **Root dependencies:** 1 · `go vet` and lint clean

Architecture migration step 5 is closed. The L0 boundary now consists of `paths`, `shell`,
`atomicfile`, `lock`, `term`, `secret`, `xid`, and `buildinfo`; every package is named in the
architecture table and the complete root module compiles for every CLI release target.

### TDD record

**Red:** `make platforms` was added to the Makefile and CI first. It failed with:

```text
make: ./scripts/check-platforms.sh: No such file or directory
make: *** [platforms] Error 1
```

**Green:** `scripts/check-platforms.sh` compiles every root package and test with `CGO_ENABLED=0`
for Darwin amd64/arm64, Linux amd64/arm64, and advisory Windows amd64. Foreign test binaries are
passed through `-exec=true`: compilation is real, but the gate never pretends foreign tests ran.
The ordinary host suite remains the separate `scripts/test.sh` gate.

**Refactor:** `make check` and CI's named guard-rail job both call the same script. The architecture
document's stale prototype measurements and impossible “zero dependencies below the surface” claim
were replaced with measured closure values and the mechanically true allow-list claim.

### Verification

```sh
make platforms
make check
```

The combined gate ran formatting, vet, all 217 host tests, architecture, purity, build-tag checks,
the five-target compile matrix, lint, and budgets. Everything passed. The binary is 6.14 MB, cold
start p50 is 6.1 ms, and the root graph has one dependency (`golang.org/x/sys`).

### Next checkpoint

T0.1 builds the locked, atomic `0600` credential manifest. It is the first direct implementation
step toward the owner's public install → `kolk` → API-key onboarding trial flow.

---

## Owner trial / T0.1 — credential manifest

**Status:** done, 2026-08-23 · **Tests:** 217 → 236 · **Binary:** 6.14 MB ·
**Cold start p50:** 4.9 ms · **Root dependencies:** 1 · `go vet` and lint clean

`internal/keystore` now owns the version-1 provider/profile routing manifest. The default file
backend stores one tagged base64 value per slot, while list and probe return only metadata. Every
mutation takes the caller-bounded cross-process lock and commits through the durable atomic writer.

### TDD record

**Red:** the first concurrency contract did not compile because `keystore.Ref`, `NewFileStore`, and
the provider/profile store API did not exist. That test defined the smallest public boundary before
implementation and required 40 independent store instances to retain every update.

**Green:** the manifest now normalizes slots such as `OpenRouter` to `openrouter/default`, rejects
unknown versions and backends with typed errors, caps raw values at 2,560 bytes, and encodes them as
`kolk-b64:` plus standard base64. New files land at `0600` inside a `0700` directory; existing loose
modes are tightened, and symlinks or non-regular targets are refused. Empty and cancelled writes
do not create credential state.

**Cross-process proof:** eight child test processes wrote distinct credentials into the same file.
All eight entries survived in valid, sorted JSON. The focused race run also exercised 40 concurrent
in-process writers, and the lock-timeout test proved a cancelled contender cannot mutate the file.

**Refactor:** the superseded raw-string `secret.FileStore` was deleted. Credential persistence and
its `Store` interface now live only in `internal/keystore`; an architecture test permanently
forbids `internal/secret` from importing OS or filesystem packages. Errors derived from corrupt
manifest values no longer quote those values.

### Verification

```sh
go test ./internal/keystore -count=1
go test -race ./internal/keystore -count=1
./scripts/test.sh
make fmt-check vet arch purity buildtags platforms lint budgets
```

All gates passed. The host suite reports 236 tests. The complete module compiles for Darwin and
Linux on amd64/arm64 and for advisory Windows amd64. Lint reports zero issues; the binary, startup,
test-floor, and dependency-count budgets remain green.

### Not done here, on purpose

Base64 is transport-safe encoding, not encryption; the manifest is protected by owner-only file
permissions. No CLI, inference, provider verification, legacy-config migration, keychain, DPAPI,
helper, OAuth, or first-run behavior changed. T0.2 owns the provider-agnostic `kolk key` command.

---

## Owner trial / T0.2a — credential shape classifier and mask

**Status:** done, 2026-08-23 · **Tests:** 236 → 272 · **Binary:** 6.14 MB ·
**Cold start p50:** 4.8 ms · **Root dependencies:** 1 · `go vet` and lint clean

`internal/redact` now owns a versioned embedded `keyshapes.json` table. Classification returns only
safe provider/denial facts, evaluates every deny rule first, applies length and alphabet constraints,
and selects only the longest valid inference prefix. It never retains its input.

### TDD record

**Red:** the table-driven tests failed to compile because `Classify`, `Classification`, the five
denial kinds, the injectable rule evaluator, and `Mask` did not exist. The red matrix named all 15
supported inference forms and all 15 forbidden forms before implementation.

**Green:** the embedded table covers OpenRouter, Anthropic API keys, three OpenAI forms plus the
legacy catch-all, Google, Groq, xAI, Perplexity, Fireworks, Cerebras, Nvidia, Replicate, and
Hugging Face. Claude subscription tokens, GitHub tokens, AWS access IDs, Slack tokens, and private
keys are classified as denials before inference. Synthetic overlapping rules prove longest-prefix
selection and equal-length ambiguity.

**Refactor:** `redact.Mask` now reveals a known shape prefix and last four only when at least eight
bytes remain hidden. Unknown long values reveal at most four bytes at each end; shorter values show
only an ellipsis. `secret.Redact` delegates to this one implementation, fixing the old overlapping
slice behavior without changing the secret type's safe printing contract.

### Verification

```sh
go test -race ./internal/redact -count=1
./scripts/test.sh
make fmt-check vet arch purity buildtags platforms lint budgets
```

All gates passed: 272 host tests, all five compile targets, zero lint issues, and every budget green.
No CLI or network behavior changed in this slice. T0.2b owns the OpenRouter verification request.

---

## Owner trial / T0.2b — OpenRouter key verifier

**Status:** done, 2026-08-23 · **Tests:** 272 → 281 · **Binary:** 6.14 MB ·
**Cold start p50:** 4.9 ms · **Root dependencies:** 1 · `go vet` and lint clean

`provider.OpenRouterVerifier` now makes one authenticated `GET /api/v1/key` under a hard two-second
deadline and parses `limit`, `limit_remaining`, `usage`, and `is_free_tier` into safe metadata. The
response shape was rechecked against OpenRouter's current official API reference before the tests
were frozen.

### TDD record

**Red:** the offline verifier matrix failed to compile because the verifier, result, and typed
rejection/verification errors did not exist. It specified method, URL, bearer delivery, deadline,
current JSON fields, cancellation, empty input, failure classification, and canary scrubbing.

**Green:** authentication is attached only inside `secret.AuthTransport`; response bodies are
bounded to 1 MiB and closed on every path. HTTP 401 is `ErrKeyRejected`; transport, server, redirect,
oversized, and invalid-response failures are `ErrKeyVerification`. No error includes response body
contents or the key.

**Refactor/security audit:** the copied HTTP client refuses every redirect. This is load-bearing:
an authentication transport would otherwise attach the credential again to a redirected request.
An offline redirect test proves a second host is never contacted. Static analysis then caught and
closed one missing error wrap and made response ownership explicit in the fixtures.

### Verification

```sh
go test -race ./internal/provider -count=1
./scripts/test.sh
make fmt-check vet arch purity buildtags platforms lint budgets
```

All gates passed: 281 host tests, all five compile targets, zero lint issues, and every budget green.
The verifier has no CLI caller yet; T0.2c owns that wiring.

---

## Owner trial / T0.2c — `kolk key` CLI path

**Status:** done, 2026-08-23 · **Tests:** 281 → 294 · **Binary:** 6.19 MB ·
**Cold start p50:** 4.5 ms · **Root dependencies:** 1 · `go vet` and lint clean

`kolk key <API_KEY>` now classifies a positional credential before any side effect, infers its
provider, verifies OpenRouter through the bounded T0.2b verifier, and atomically writes
`openrouter/default` to the T0.1 manifest. Explicit `-` reads stdin; `<provider> <key|->` is the
working escape for a provider whose shape is not known yet.

### TDD record

**Red:** the command contract first failed to compile because the app had no verifier/store seams,
the keystore had no safe write-metadata input, and `runKey` did not exist. The initial matrix fixed
the success, offline, denied, unknown, CI, explicit-provider, write-failure, and argument-count
behavior before production wiring. Two audit tests then failed independently: CI dropped an
explicit provider from its suggested stdin command, and an unknown-format key echoed by a store
error escaped the global shape scrubber.

**Green:** the command accepts only one value or one provider/value pair. Denials and ambiguous
positional shapes exit 2 without resolving directories, contacting a verifier, or creating a
manifest. Positional values are refused when `CI` is set, with an executable stdin alternative.
OpenRouter success records the verification instant and safe account facts; an offline verifier is
a redacted warning after the credential is stored. Store failures exit 1 with a key-free re-paste
command.

**Refactor/security audit:** provider names pass through `keystore.NormalizeRef` before they appear
in guidance. The store error path applies both the global shape scrubber and an exact-value mask, so
the explicit-provider escape cannot introduce a new leak. `SetWithMetadata` commits source and
verification facts in the same lock-protected atomic manifest update, and its direct UTC round-trip
test keeps those facts metadata-only.

### Verification

```sh
go test -race ./internal/cli ./internal/keystore -count=1
./scripts/test.sh
make fmt-check vet arch purity buildtags platforms lint budgets
```

All gates passed: 294 host tests, all five compile targets, and zero lint issues. The binary is
6.19 MB, cold-start p50 is 4.5 ms, and the root dependency graph still contains one module.

### Not done here, on purpose

The prototype `config.json.api_key` still exists in the old config schema, and `kolk config
set-key` still follows that legacy path. T0.2d owns evacuating it without overwrite or loss. T0.3
will then make a bare `kolk` read the manifest and print the exact first-run guidance when no key is
available.

---

## Owner trial / T0.2d — legacy credential evacuation

**Status:** done, 2026-08-23 · **Tests:** 294 → 303 · **Binary:** 6.21 MB ·
**Cold start p50:** 4.7 ms · **Root dependencies:** 1 · `go vet` and lint clean

The prototype `config.json.api_key` now moves into `openrouter/default` under the credential
manifest lock before config is atomically rewritten without the field. `internal/config.Config`
has no credential-shaped field, cannot import `internal/secret` or `internal/keystore`, and every
new config serialization is credential-free by construction.

### TDD record

**Red:** the migration fixture did not compile because `MigrateLegacyConfig` and
`ErrMigrationConflict` did not exist. Independent tests also showed `Config` still exposed and
wrote `api_key`, while `kolk config set-key` returned success and created config state. The final
side-effect audit caught a malformed `config set-tier` invocation migrating a credential even
though the settings command itself was invalid.

**Green:** migration preserves every JSON setting it does not own, copies the legacy key before
removing the source field, records `source: legacy-config`, and becomes a no-op on the second run.
An identical manifest key lets cleanup finish without rewriting credential metadata; a different
key returns the typed conflict and leaves both values untouched. The old CLI spelling is an exit-2,
key-free redirect to `kolk key <API_KEY>` before directory resolution.

**Refactor/security audit:** valid state-writing commands are the only migration triggers. Config
symlinks remain symlinks while their targets are cleaned. A forced config rewrite failure proves
the manifest copy already exists and the source file still retains its copy. Runtime help, provider
errors, README setup, and the smoke contract now name the one supported command.

### Verification

```sh
go test -race ./internal/keystore ./internal/config ./internal/cli -count=1
./scripts/test.sh
make fmt-check vet arch purity buildtags platforms lint budgets
```

All gates passed: 303 host tests, all five compile targets, and zero lint issues. The binary is
6.21 MB, cold-start p50 is 4.7 ms, and the root graph still has one dependency.

### Next checkpoint

At the owner's request, W0.1 adds the static purple retro-octopus landing page and records the exact
Cloudflare Pages setup before T0.3 resumes the local first-run path. This is an additive static
surface; the installer itself remains T0.4.

---

## W0.1 — static landing page and Cloudflare handoff

**Status:** deployed, 2026-08-23 · **Site contract:** 44/44 · **App tests:** 303 ·
**Binary:** 6.21 MB · **Cold start p50:** 4.6 ms · `go vet` and lint clean

`site/` is now a framework-free Cloudflare Pages output directory. Its original eight-arm pixel
octopus, black/violet grid, oversized type, and terse terminal composition take the requested cue
from Omarchy's visual restraint without reusing Omarchy assets. The page explains the exact
install → first run → key → run flow and labels the installer honestly as a v0.1 deliverable.

### TDD and visual record

**Red:** the independent site contract began at 36/36 failures because no deploy directory existed.
The test fixed the required semantic HTML, exact commands, no-external-resource rule, responsive
and focus hooks, logo accessibility, purple identity, and Cloudflare header policy before the page
was written.

**Green:** static HTML, CSS, SVG, favicon, 404, robots, and `_headers` files satisfy those checks
with no JavaScript, package manager, framework, analytics, cookie, or external font/image request.
The deployment document checks the production branch, build command, output directory, hostname,
wildcard preservation, TrueNAS-origin ownership, and safe custom-domain ordering, bringing the
contract to 44.

**Visual refactor:** the first rendered mascot had only six distinct arms and clipped its right curl.
The accepted SVG has eight separate arms, a bounded shadow, crisp pixel edges, and a legible
silhouette. A 1600-pixel Quick Look render verified the full desktop hero with local assets. Quick
Look does not expose a true mobile viewport; mobile behavior remains covered structurally by the
640/900-pixel CSS breakpoints and content contract until a browser-based visual suite is justified.

### Live-domain finding

Read-only DNS and HTTPS checks found that `kolkrabbi.francomichetti.com` already resolves through
Cloudflare. Both `/` and `/install.sh` return `302 /login` followed by a cached Next.js HTML page.
The owner confirmed that response is the intentional `*.francomichetti.com` wildcard multitenant
fallback backed by the owner's TrueNAS server, not an exact Kolkrabbi binding. No DNS, Worker,
Pages, TrueNAS, or application binding was changed. The deployment contract now keeps the wildcard
and TrueNAS route untouched and adds only the exact `kolkrabbi` Pages hostname; it also records the
conditional no-script exception needed if a wildcard Worker route, rather than wildcard DNS alone,
fronts the multitenant application.

### Verification

```sh
make site
bash -n scripts/test-site.sh
make check
```

The full gate passed: 303 app tests, architecture/purity/build-tag checks, five target builds, zero
lint issues, every budget, and 44 site checks. [`docs/cloudflare-pages.md`](cloudflare-pages.md)
records the exact Pages values (`main`, `exit 0`, `site`) and the reversible dashboard cutover.

The owner connected the Pages project to `main`, added the exact proxied `kolkrabbi` CNAME while
leaving the wildcard TrueNAS route unchanged, and reported the custom domain **Active**. A direct
public HTTPS check then returned HTTP 200 with the deployed octopus page, CSP, permissions policy,
no-referrer policy, MIME-sniffing protection, and frame denial. The owner visually accepted the
live page, closing the domain-root item in the owner-trial gate.

The post-deploy release audit caught one content error: the footer said MIT while the repository's
`LICENSE` is Apache-2.0. The site contract was changed first and failed 1/44, then the footer label
was corrected without changing its source link; all 44 checks returned green.

### Next checkpoint

T0.3 resumes the executable owner flow: a bare `kolk` must read the credential manifest, print the
exact three-line first-run guidance when absent, and start a computed-default session when present.

---

## Owner trial / T0.3 — first-run path

**Status:** done, 2026-08-23 · **Tests:** 303 → 308 · **Binary:** 6.21 MB ·
**Cold start p50:** 4.9 ms · **Root dependencies:** 1 · `go vet` and lint clean

A bare `kolk` now checks `OPENROUTER_API_KEY` and then the locked
`openrouter/default` file-manifest slot. No credential prints the owner's exact three-line next
action and exits 2; a stored credential builds the ordinary provider client and enters the existing
computed-default session without another setup step.

### TDD record

**Red A — first-run surface:** the exact-output test found all three prototype failures at once:
exit 1 instead of action-required exit 2, old environment/config-oriented wording instead of the
three promised lines, and creation of the data directory merely to discover that no key existed.

**Green A:** path location is now a read-only operation separated from state preparation. The
missing-key branch reads no config value beyond the optional settings file, writes no directory or
file, and uses an action-required guided error whose renderer adds neither `error:` nor the generic
help suffix.

**Red B — manifest boundary:** the stored-key matrix did not compile because `newAgent` had no
invocation context. A credential backend therefore could not honor cancellation. The matrix also
specified environment precedence over a deliberately corrupt manifest, a named hard error for
store corruption, computed defaults, and an offline streamed model turn.

**Green B:** one resolver checks the non-empty environment override before constructing a store,
then reads exactly `openrouter/default` under the caller's context. Only typed `ErrNotFound` becomes
first run; every other error remains wrapped, scrubbed, and actionable. The resolved `secret.Secret`
is revealed only at the existing provider-construction boundary.

**Refactor and leak audit:** directory location and preparation have distinct names and effects;
the default credential reference is local rather than mutable package state. The offline SSE
fixture observed the stored bearer credential and `openrouter/auto`, returned a successful answer,
and then scanned stdout, stderr, the session transcript, and every checkpoint file for the key.
None contained it. Existing engine defaults produced `code` and `standard` without config.

### Verification

```sh
go test ./internal/cli -run '^TestFirstRunWithoutAKeyIsExactAndReadOnly$' -count=1
go test ./internal/cli -run '^(TestStoredCredentialBuildsComputedDefaultAgent|TestEnvironmentCredentialWinsWithoutReadingCorruptManifest|TestCorruptManifestIsNotReportedAsMissingCredential|TestCanceledCredentialReadStopsTheRun|TestStoredCredentialCompletesOfflineDefaultTurn)$' -count=1
go test -race ./internal/cli -count=1
make check
```

All gates passed: 308 host tests, architecture/purity/build-tag checks, all five compile targets,
zero lint issues, a 6.21 MB binary, 4.9 ms cold-start p50, one root dependency, and 44 site checks.

### Next checkpoint

T0.4 owns the release boundary: versioned macOS/Linux archives, checksums, a reviewed installer,
and the exact public `/install.sh` route. Nothing in T0.3 claims that URL is ready.

---

## Owner trial / T0.4a — release artifact contract

**Status:** done, 2026-08-23 · **Host tests:** 308 · **Release contract:** 24 ·
**Snapshot contract:** 21 · **GoReleaser:** v2.17.1 · **Targets:** 4

The CLI release now has one deterministic archive for Darwin/Linux on amd64/arm64 and no Windows
asset. Every build is cgo-free and trimpath-stamped with version, full commit, and release date.
The archives contain `kolk`, README, and Apache-2.0 LICENSE; `checksums.txt` is explicitly SHA-256
and the tag workflow will produce a Cosign v3 `.sigstore.json` bundle over that manifest.

### TDD record

**Red — static contract:** the first release test failed 8/21 checks. The prior skeleton included
Windows and zip output, left archive names to defaults, relied on an implicit checksum algorithm,
and contained no signing command, signature bundle, or checksum-artifact binding.

**Green:** `.goreleaser.yaml` now names `kolk_{{ .Version }}_{{ .Os }}_{{ .Arch }}.tar.gz`, lists
only the four supported targets, states SHA-256, and follows GoReleaser's current Cosign v3 bundle
configuration for signing the checksum manifest once. A second red step required the fast static
contract to be called by both `make check` and CI; it failed 2/24 before those entries were added.

**Executable snapshot red:** GoReleaser's own validator accepted the YAML, but the first snapshot
aborted before building. The historical `proto-0` tag is intentionally not SemVer, while the old
snapshot template called `incpatch .Version`. Snapshot identity is now the explicit prerelease
`0.1.0-dev.<short-commit>`; real tag releases still derive their version from the semantic tag.

**Snapshot green:** the official GoReleaser v2.17.1 Darwin/arm64 validator was downloaded to a
temporary directory and matched its official SHA-256. The repeatable snapshot script then built
and inspected all four archives, rejected Windows/zip output, required the three archive members,
matched all four SHA-256 values, and executed the host artifact. It reported
`0.1.0-dev.3773c79` and `darwin/arm64` rather than `dev`.

### Verification

```sh
./scripts/test-release.sh
KOLK_GORELEASER_BIN=/path/to/goreleaser-v2.17.1 ./scripts/test-release-snapshot.sh
make check
```

The complete gate remains green: 308 host tests, five compile targets, zero lint issues, 6.21 MB,
4.3 ms cold-start p50, one dependency, 44 site checks, and 24 release checks. Primary configuration
references: https://goreleaser.com/customization/sign/sign/ and
https://goreleaser.com/customization/package/checksum/.

### Next slice

T0.4b builds and attacks the installer entirely offline. No tag, GitHub Release, public visibility,
or `/install.sh` production claim is made by T0.4a.

---

## Owner trial / R0.1 — v0.1 chat and code surface

**Status:** done, 2026-08-23 · **Host tests:** 308 → 313 · **Site contract:** 46 ·
**Surface contract:** 7 · **Binary:** 6.21 MB · **Cold start p50:** 4.4 ms

The first working deploy now exposes exactly `chat` and `code`. Plain `kolk` computes `code` as its
default, `--mode chat` selects tool-free conversation, and both the command line and REPL reject
the experimental `agent` value as a usage error. Help, README, and landing-page claims describe the
same two-mode release.

### TDD record

**Red:** the engine registry test reported `[chat code agent]`; the REPL changed its active mode to
`agent`; slash help advertised `<chat|code|agent>`; the site failed both its required two-mode copy
and unreleased-mode exclusion; and the new public-surface contract failed 6/7 checks across the
README and CLI help sources. The focused CLI rerun used its localhost fixture and independently
confirmed both REPL failures.

**Green:** the release registry now contains only `chat` and `code`, and the flag parser validates
against it before runtime setup. The REPL delegates to the same registry. Mode and effort help copy,
the README, metadata, hero, and capability card now make the code-default two-mode boundary
explicit. One small static contract is enforced by both `make check` and CI so those surfaces cannot
silently re-advertise a future mode.

**Preserved future work:** `ModeAgent`, `runOrchestrated`, and their scripted end-to-end tests remain
inside `internal/engine`. Direct internal fixtures can still exercise them, but no v0.1 flag, slash
command, help entry, README example, or website claim can select them. The code-mode tool-loop test
and both dormant orchestration tests passed independently after the boundary changed.

### Verification

```sh
go test ./internal/cli -run '^TestStoredCredentialBuildsComputedDefaultAgent$' -count=1
go test ./internal/engine -run '^TestE2E_ToolLoopWithPersistenceAndRewind$' -count=1
go test ./internal/engine -run '^TestE2E_(OrchestratedAgentMode|OrchestratorFallsBackOnSingleTask)$' -count=1
./scripts/test.sh
make fmt-check
make vet
make arch
make purity
make buildtags
make platforms
make lint
make budgets
make site
make surface
make release-check
```

All gates passed independently: 313 offline tests, five compile targets, zero lint issues, a 6.21
MB binary, 4.4 ms cold-start p50, one root dependency, 46 site checks, seven v0.1 surface checks,
and 24 release-artifact checks.

### Next checkpoint

T0.4b resumes the paused installer harness. It must remain fully offline until platform mapping,
version selection, checksum failure safety, archive validation, and atomic installation are green.

---

## Owner trial / T0.4b — offline installer

**Status:** done, 2026-08-23 · **Installer contract:** 56 · **Host tests:** 313 ·
**Site contract:** 46 · **Release contract:** 24 · **Bash:** 3.2 · ShellCheck clean

`site/install.sh` is now a runtime-free installer for the four CLI release targets. It discovers or
pins a semantic version, downloads the matching GoReleaser archive and SHA-256 manifest, validates
the archive before extracting, and atomically places a mode-`0755` `kolk` in an explicit or writable
PATH directory. It never invokes sudo and needs only standard macOS/Linux tools.

### TDD record

**Harness audit before Red:** the paused truncation test redirected a shortened script into stdin
while still passing the full installer filename to Bash, so it would have tested the wrong program.
That harness was corrected first. Default PATH placement, successful replacement, installed mode,
and Makefile/CI enforcement were also added before production code.

**Red:** with no `site/install.sh`, the focused target failed 13/15 checks: missing script, shell
contract, release origin, version and destination controls, checksum tools, private staging, and
final execution sentinel. It stopped before the black-box matrix, so no fake download could hide
the missing implementation.

**Green:** a definition-only Bash 3.2 script now waits until its final `main "$@"`. Platform and
pinned-version validation happen before downloads. Latest discovery accepts only GitHub's expected
`releases/tag/v<semver>` redirect. Downloads require HTTPS/TLS, bounded connection/retry behavior,
and the selected archive's single lowercase SHA-256 entry. The install file is staged in the target
directory and renamed only after every check.

**Adversarial refactor:** the matrix covers Darwin/Linux on both architectures, latest and pinned
versions, a conventional user PATH directory, an existing-binary upgrade, unsupported OS, unsafe
version, relative destination, tampered and missing hashes, an unexpected member, a symlink member,
and a genuinely truncated stdin stream. Every failure leaves the destination untouched; every run
removes its private staging directory. The local fixture PATH excludes Homebrew coreutils, proving
stock macOS uses `shasum`; Linux CI exercises `sha256sum`. Signal handling converges on the same EXIT
cleanup path. ShellCheck reports no issue.

### Verification

```sh
bash -n site/install.sh
bash -n scripts/test-installer.sh
shellcheck --shell=bash --severity=style site/install.sh scripts/test-installer.sh
make installer
make site
make surface
make release-check
make check
```

The complete gate passed: 313 offline Go tests, five compile targets, zero lint issues, a 6.21 MB
binary, 4.6 ms cold-start p50, one root dependency, 46 site checks, seven two-mode checks, 56
installer checks, and 24 release checks.

### Not ready for owner testing yet

The script contract is green, but the exact three-command flow is not. No tag-only release workflow
or public `v0.1.0` assets exist, and the GitHub repository is still private. T0.4c builds the release
workflow; T0.4d requires explicit owner approval before any visibility change or public tag, and
T0.5 performs the clean-machine rehearsal.

---

## Owner trial / T0.4c — tag-only signed release workflow

**Status:** done, 2026-08-23 · **Workflow contract:** 41 · **Snapshot contract:** 21 ·
**actionlint:** v1.7.12 · **GoReleaser:** v2.17.1 · **Cosign:** v3.0.6

`.github/workflows/release.yml` now reacts only to pushed `v*` tags. Its read-only `verify` job
accepts only strict v-prefixed Semantic Versions, runs `make check`, validates GoReleaser, and
rebuilds/inspects the four release archives. A dependent `publish` job alone receives
`contents: write` and `id-token: write`, then creates the GitHub Release and keyless Cosign bundle
with the repository-scoped token.

### TDD record

**Red:** with no workflow or tag guard, the first contract failed 24/26 checks. It identified the
missing tag-only trigger, default-deny permission boundary, read/write job separation, repository
identity guard, verification commands, immutable action pins, fixed tool versions, clean publish
command, and ordinary-CI enforcement before any YAML was written.

**Green:** `scripts/check-release-tag.sh` implements SemVer 2.0 core, prerelease, and build syntax,
including the no-leading-zero rule for numeric core/prerelease identifiers. The workflow starts
with `permissions: {}`; `verify` grants only `contents: read`, while `publish` depends on it and
adds only the release-write and OIDC permissions. Checkout does not persist credentials.

**Supply-chain refactor:** current official documentation was rechecked on 2026-08-23. Checkout v6,
Setup Go v6, GoReleaser Action v7, and Cosign Installer v4.1.2 were resolved from their official Git
tags to full 40-character commits. Cosign is separately fixed to v3.0.6 and GoReleaser to the
already snapshot-tested v2.17.1. The current official actionlint v1.7.12 Darwin/arm64 archive was
downloaded temporarily and matched its published SHA-256
`aba9ced2dee8d27fecca3dc7feb1a7f9a52caefa1eb46f3271ea66b6e0e6953f`; it accepted both workflows.

### Verification

```sh
bash -n scripts/check-release-tag.sh
shellcheck --shell=bash --severity=style scripts/check-release-tag.sh scripts/test-release-workflow.sh
make release-workflow-check
actionlint .github/workflows/ci.yml .github/workflows/release.yml
goreleaser check
KOLK_GORELEASER_BIN=/path/to/goreleaser-v2.17.1 ./scripts/test-release-snapshot.sh
make check
```

All 41 workflow checks passed. The executable snapshot produced exactly Darwin/Linux × amd64/arm64
at `0.1.0-dev.c76ebfc` and passed 21 archive/checksum checks. The complete gate remains green: 313
Go tests, five compile targets, zero lint issues, 6.21 MB, 4.5 ms p50, 46 site checks, seven
two-mode checks, 56 installer checks, and 24 release checks.

### Live repository settings and remaining owner decision

Read-only GitHub API checks report Actions enabled, all actions allowed, default workflow permission
`read`, pull-request approval disabled, default branch `main`, and repository visibility `private`.
No setting, tag, or release was changed. The official references used were
https://github.com/goreleaser/goreleaser-action,
https://github.com/sigstore/cosign-installer/releases, and
https://github.com/rhysd/actionlint/releases.

T0.4d is now the only remaining cutover slice. An unauthenticated installer cannot download release
assets from the private repository. Changing visibility and pushing `v0.1.0` are intentionally
blocked on explicit owner approval; keeping the source private instead requires a different public
artifact origin and an installer contract change.

---

## Owner trial / T0.4d1 — signed public-release verifier

**Status:** done, 2026-08-23 · **Verifier contract:** 30 · **Host tests:** 313 ·
**ShellCheck:** clean · **actionlint:** v1.7.12

`scripts/verify-release.sh` now provides one fail-closed verdict for a published tag. It validates
strict v-prefixed SemVer before any network operation, downloads the checksum manifest and Sigstore
bundle first, and asks Cosign to authenticate the exact tag-bound release workflow identity and
GitHub Actions OIDC issuer. Only then does it accept and download the four expected Darwin/Linux ×
amd64/arm64 archives.

### TDD record

**Red:** before the production script existed, the focused contract failed 12/14 checks. It named
the absent Bash/fail-closed boundary, fixed release origin and bundle, exact OIDC issuer and workflow
identity, Cosign verification, final execution sentinel, and post-publish workflow call. The
black-box matrix correctly refused to run without an implementation.

**Green:** the verifier now requires exactly one lowercase SHA-256 for every expected archive and
rejects unknown, missing, duplicate, or malformed manifest rows. Each downloaded digest is checked
against the authenticated manifest. Tar inspection then permits exactly one regular `kolk`,
`README.md`, and `LICENSE`, with no link or extra path. Finally, the host archive is extracted into
the private staging directory and its `kolk version` output must match the requested release and
host OS/architecture rather than `dev`.

**Adversarial refactor:** 30 offline checks prove invalid tags make no request, failed signatures
stop before archive downloads, exactly four archives are fetched, tampered bytes fail, a fifth
asset fails, duplicate/missing and malformed manifest rows fail, a missing download fails, an
unexpected archive member fails, and an unstamped host build fails. The release workflow invokes
this same script only after GoReleaser reports a successful publish. Ordinary CI and `make check`
enforce the contract before any tag can reach that workflow.

### Verification

```sh
bash -n scripts/verify-release.sh scripts/test-release-verifier.sh
shellcheck -x scripts/verify-release.sh scripts/test-release-verifier.sh
make release-check release-workflow-check release-verifier-check
actionlint .github/workflows/ci.yml .github/workflows/release.yml
make check
```

The complete gate passed with 313 Go tests, five compile targets, zero lint issues, a 6.21 MB
binary, 4.9 ms cold-start p50, one root dependency, 46 site checks, seven two-mode checks, 56
installer checks, 24 release checks, 41 workflow checks, and 30 release-verifier checks.

### Remaining cutover boundary

T0.4d2 remains intentionally separate. No repository visibility, tag, release, or public artifact
setting changed in this checkpoint. The exact three-command owner trial is still unavailable until
the owner authorizes either a public repository or a separate public release-artifact origin, after
which `v0.1.0` can be published and verified live.

---

## Architecture migration / A6.1 — protocol envelope foundation

**Status:** done, 2026-08-23 · **Protocol checks:** 26 · **Host tests:** 339 ·
**Dependencies:** standard library only · **User-visible changes:** none

Publishing remains postponed at the owner's request, so the implementation sequence resumed with
the first purely additive protocol slice. `spec/VERSION` now holds protocol version `0`;
`spec/schemas/envelope.json` defines the six-field language-neutral wrapper; and one compact golden
`message.delta` frame fixes field names, ordering, canonical IDs, timestamp shape, and object data.
`protocol` is the public Go binding and is registered as the dependency-free L1 contract package.

### TDD record

**Red:** after the spec, golden frame, and conformance test were written, `go test ./protocol`
failed to compile only on the intended absent surface: `Version`, `Envelope`, `Decode`, and
`Encode` were undefined. No existing package was touched to manufacture the failure.

**Green:** `Envelope` now validates a positive sequence, canonical uppercase typed session/turn
ULIDs, RFC 3339 timestamps through `time.Time`, lowercase dot-separated event names, and
object-valued valid JSON data. `Encode` emits one compact frame with no transport delimiter;
`Decode` consumes exactly one JSON value, ignores unknown top-level fields, retains unknown data,
and accepts syntactically valid future event names. This is the byte seam future NDJSON and SSE
wrappers will share.

**Refactor:** the conformance test parses the actual JSON Schema and checks its dialect, field
order, positive minimum, date-time format, ID/event patterns, data shape, and explicit forward
compatibility. Its invalid matrix independently covers every absent required field, zero sequence,
malformed time, wrong/lowercase/overflow/forbidden IDs, malformed event segments, null/array data,
and a trailing JSON value. The pre-existing vendor fixtures now state clearly that they are adapter
inputs rather than Kolkrabbi envelope frames.

### Verification

```sh
go test -race ./protocol
go test ./internal/arch
go vet ./protocol
go list -deps -f '<non-standard dependency filter>' ./protocol
make check
```

The dependency filter printed nothing. The complete gate passed with 339 tests, five compile
targets, zero lint issues, a 6.21 MB binary, 4.7 ms cold-start p50, one root dependency, 46 site
checks, seven v0.1 surface checks, 56 installer checks, and all release contracts unchanged.

### Next checkpoint

A6.2 adds the closed event-name vocabulary and typed payload/golden pairs without connecting the
engine or changing CLI output. Publishing, the public tag, and the clean-machine rehearsal remain
blocked by the owner's explicit sequencing decision.

---

## Architecture migration / A6.2a — streamed delta vocabulary

**Status:** done, 2026-08-23 · **Protocol checks:** 38 · **Host tests:** 351 ·
**Dependencies:** standard library only · **User-visible changes:** none

The first event-vocabulary slice is limited to the two payloads already fixed by the hardened
architecture and provider plans. `message.delta` and `reasoning.delta` now each have an event
constant, a typed Go payload, a versioned JSON Schema, and a compact golden envelope. Both require
one non-empty `text` string and allow unknown payload fields so version-0 producers can extend a
frame without making older decoders discard it.

Lifecycle events and `message.completed` were deliberately excluded: their complete payload fields
are not fixed in the authoritative plans yet. Tool, permission, orchestration, accounting, and
diagnostic events remain separate A6.2 slices as well.

### TDD record

**Red:** after the two schemas, the `reasoning.delta` golden, and the conformance matrix were
written, `go test ./protocol` failed to compile only on the intended missing public surface:
`EventType`, `EventMessageDelta`, `EventReasoningDelta`, `MessageDeltaData`, and
`ReasoningDeltaData` were undefined.

**Green:** `Envelope.Type` now uses the string-backed `EventType`, preserving the exact JSON wire
shape. Known delta events validate their schema-backed payload during both encode and decode;
missing, empty, null, and non-string `text` fail closed. Syntactically valid unknown event names
remain accepted, with their raw data retained exactly as before.

**Refactor:** one internal validator owns the shared known-event dispatch, while the public payload
types remain distinct so later evolution cannot accidentally couple message and reasoning fields.
The table-driven conformance test derives each schema and fixture path from its event constant and
checks schema identity, required fields, forward compatibility, typed decoding, and byte-exact
round trips.

### Verification

```sh
go test -count=1 ./protocol
go vet ./protocol
go list -deps -f '{{if and (not .Standard) (ne .ImportPath "github.com/onembyte/kolkrabbi/protocol")}}{{.ImportPath}}{{end}}' ./protocol
make check
```

The dependency filter printed nothing. The complete gate passed with 351 tests, five compile
targets, zero lint issues, a 6.21 MB binary, 4.8 ms cold-start p50, one root dependency, 46 site
checks, seven v0.1 surface checks, 56 installer checks, and all release contracts unchanged.

### Next checkpoint

A6.2b fixes the handshake, session, turn, and completed-message payloads before adding their
constants, schemas, bindings, and goldens. Publishing, the public tag, and the clean-machine
rehearsal remain postponed by the owner's explicit sequencing decision.

---

## Architecture migration / A6.2b1 — hello handshake

**Status:** done, 2026-08-23 · **Protocol checks:** 50 · **Host tests:** 363 ·
**Dependencies:** standard library only · **User-visible changes:** none

The first lifecycle slice freezes only the handshake fields already explicit in the architecture
and mobile constraint: protocol version, server identity, and capability names. `hello` now has a
public event constant, typed `HelloData`, versioned JSON Schema, and compact golden envelope. The
same payload type can later back `GET /v1/hello` without making the HTTP endpoint a second contract.

The capability list must be present but may be empty, allowing a minimal server to describe itself
honestly. Capability names are non-empty and unique; unknown payload fields remain retained for
version-0 forward compatibility. Platform-specific capability selection stays outside the protocol
package and outside this checkpoint.

### TDD record

**Red:** with the schema, golden, and invalid-field matrix in place, `go test ./protocol` failed to
compile only because `EventHello` and `HelloData` did not exist.

**Green:** the string-backed event constant is `hello`; `HelloData` exposes `protocol`, `server`,
and `capabilities` with the exact snake-case wire fields. Known-event validation requires protocol
`0`, a non-empty server, and a non-null array of unique non-empty capability names. An empty array
and unknown payload fields are accepted, while the complete golden frame round-trips byte-for-byte.

**Refactor:** handshake validation remains inside the existing known-event dispatcher, so both
`Encode` and `Decode` enforce the same contract. No existing package imports `protocol`, and the
architecture dependency guard continues to prove that public conformance tests use only the
standard library.

### Verification

```sh
go test -count=1 ./protocol
go vet ./protocol
go list -deps -f '{{if and (not .Standard) (ne .ImportPath "github.com/onembyte/kolkrabbi/protocol")}}{{.ImportPath}}{{end}}' ./protocol
make check
```

The dependency filter printed nothing. The complete gate passed with 363 tests, five compile
targets, zero lint issues, a 6.21 MB binary, 5.1 ms cold-start p50, one root dependency, 46 site
checks, seven v0.1 surface checks, 56 installer checks, and all release contracts unchanged.

### Next checkpoint

At the owner's direction, the preserved experimental agent implementation is restored through the
public mode surfaces as its own TDD checkpoint before A6.2b2 resumes the session-lifecycle contract.
Publishing, the public tag, and the clean-machine rehearsal remain postponed.

---

## Owner trial / R0.2 — agentic surface restoration

**Status:** done, 2026-08-23 · **Protocol checks:** 50 · **Host tests:** 365 ·
**User-visible changes:** agent mode restored · **Default mode:** code

At the owner's direction, the preserved orchestrator is reachable again as the third public mode.
The engine registry, `--mode`, `/mode`, top-level and slash help, README, landing page, and static
guard rails now expose exactly `chat`, `code`, and `agent`. Plain `kolk` still computes `code` as
its default.

The restored copy describes the implementation that actually exists: agent mode asks one planner
for an ordered task list, runs each tool-capable subagent sequentially in an isolated context, and
uses a tool-free synthesis call for the final response. Effort continues to select a configured
model tier and, in agent mode, caps task width at 2, 3, 4, or 6. This checkpoint did not redesign
or parallelize orchestration and did not change providers, tools, permissions, or protocol code.

### TDD record

**Red:** the new exact-three-mode registry test found only `[chat code]`; `--mode agent` returned the
old `(chat|code)` usage error; `/mode agent` stayed in code mode; slash help listed only two modes;
the public-surface contract failed seven of nine checks; and the landing-page contract failed its
three new agent assertions.

**Green:** `ModeAgent` joined the accepted registry and both invalid-mode errors now enumerate all
three choices. Flags, live mode switching, help, README, and site copy expose agent mode while
retaining code as the default. The pre-existing multi-task orchestration and single-task fallback
tests stayed green without any production change to the orchestrator.

**Refactor:** a CLI-level offline end-to-end test now drives the real `--mode agent -p` path using a
stored credential and scripted provider. It proves four distinct calls with the correct tool
boundaries: planner without tools, two ordered tool-capable subagents, then synthesis without tools.
Static contracts reject inaccurate parallel-execution claims.

### Verification

```sh
go test -count=1 ./internal/engine ./internal/cli -run '<focused R0.2 matrix>'
./scripts/test-v01-surface.sh
./scripts/test-site.sh
go run ./cmd/kolk help
make check
```

The complete gate passed with 365 tests, five compile targets, zero lint issues, a 6.21 MB binary,
4.9 ms cold-start p50, one root dependency, 48 site checks, nine mode-surface checks, 56 installer
checks, and all release contracts unchanged.

### Next checkpoint

A6.2b2 resumes the session-lifecycle protocol contract as an independent schema, binding, golden,
and validation slice. Publishing, the public tag, and the clean-machine rehearsal remain postponed.

---

## Architecture migration / A6.2b2 — session lifecycle

**Status:** done, 2026-08-23 · **Protocol checks:** 91 · **Host tests:** 406 ·
**Dependencies:** standard library only · **User-visible changes:** none

This slice freezes the three session lifecycle names from the architecture and gives each one a
minimal payload that does not duplicate envelope state. `session.started` projects the non-empty
model, mode, effort, and working directory needed when attaching to a live session.
`session.updated` is a non-empty patch whose known optional fields are model, mode, effort, and
title. `session.ended` carries a non-empty reason.

Session and turn IDs plus the event timestamp remain solely in the envelope. Mode, effort, and end
reason are open strings rather than enums, so new product values do not require a protocol bump.
An update containing only unknown future fields is valid and retained; present known fields still
fail closed when empty, null, or the wrong JSON type.

### TDD record

**Red:** after adding the three schemas, compact golden frames, changelog entry, and invalid-field
matrix, `go test ./protocol` failed to compile only because `EventSessionStarted`,
`EventSessionUpdated`, `EventSessionEnded`, and their three payload types were undefined.

**Green:** the constants now match `session.started`, `session.updated`, and `session.ended` exactly.
Known-event validation enforces every required started field, non-empty update patches with valid
known values, and a non-empty ended reason. All three typed goldens round-trip byte-for-byte, while
unknown update fields remain in the raw envelope data.

**Refactor:** optional fields on `SessionUpdatedData` use `omitempty`, and an explicit binding test
proves a one-field Go value marshals to a schema-valid one-field patch. The update validator checks
raw field presence separately from typed values, distinguishing an omitted field from a present
empty or null value without rejecting additive unknown-only patches.

### Verification

```sh
go test -count=1 ./protocol
go vet ./protocol
go list -deps -f '{{if and (not .Standard) (ne .ImportPath "github.com/onembyte/kolkrabbi/protocol")}}{{.ImportPath}}{{end}}' ./protocol
make check
```

The dependency filter printed nothing. The complete gate passed with 406 tests, five compile
targets, zero lint issues, a 6.21 MB binary, 4.5 ms cold-start p50, one root dependency, 48 site
checks, nine mode-surface checks, 56 installer checks, and all release contracts unchanged.

### Next checkpoint

A6.2b3 fixes turn.started, turn.finished, and turn.cancelled as a separate lifecycle slice before
completed content. Publishing, the public tag, and the clean-machine rehearsal remain postponed.

---

## Architecture migration / A6.2b3 — turn lifecycle

**Status:** done, 2026-08-23 · **Protocol checks:** 126 · **Host tests:** 441 ·
**Dependencies:** standard library only · **User-visible changes:** none

This slice freezes the three turn lifecycle names from the architecture and gives each one a
minimal payload that does not duplicate envelope state. `turn.started` preserves the non-empty
input, requested model, mode, and effort needed for replay and newly attached clients.
`turn.finished` records a normalized open-ended reason and can preserve one optional provider
`raw_reason`. `turn.cancelled` records its own open-ended reason.

Session and turn IDs plus the event timestamp remain solely in the envelope. Completed or partial
content, usage, errors, duration, response metadata, persistence, transport, and engine wiring stay
outside this checkpoint.

### TDD record

**Red:** after adding the three schemas, compact golden frames, changelog entry, and invalid-field
matrix, `go test -count=1 ./protocol` failed to compile only because `EventTurnStarted`,
`EventTurnFinished`, `EventTurnCancelled`, and their three payload types were undefined.

**Green:** the constants now match `turn.started`, `turn.finished`, and `turn.cancelled` exactly.
Known-event validation requires every started projection field and both lifecycle reasons while
allowing future reason vocabulary. Typed payloads decode every golden, and each complete envelope
round-trips byte-for-byte.

**Refactor:** `TurnFinishedData.RawReason` uses `omitempty`, while validation separately checks raw
field presence. This distinguishes an omitted provider reason from a present empty, null, or
wrongly typed value without rejecting additive unknown fields.

### Verification

```sh
go test -count=1 ./protocol
go vet ./protocol
go list -deps -f '{{if and (not .Standard) (ne .ImportPath "github.com/onembyte/kolkrabbi/protocol")}}{{.ImportPath}}{{end}}' ./protocol
make check
```

The dependency filter printed nothing. The complete gate passed with 441 tests, five compile
targets, zero lint issues, a 6.21 MB binary, 4.5 ms cold-start p50, one root dependency, 48 site
checks, nine mode-surface checks, 56 installer checks, and all release contracts unchanged.

### Next checkpoint

A separate website checkpoint adds a capabilities navbar page with honest available/planned
status, subscription and API-key options, cap-aware continuity policy, theme plans, and accessible
English/Spanish explainer-video slots. Publishing, the public tag, and the clean-machine rehearsal
remain postponed.

---

## Website / W0.2 — capabilities catalog

**Status:** done, 2026-08-23 · **Site checks:** 93 · **Host tests:** 441 ·
**Runtime dependencies:** none · **User-visible changes:** static catalog and navbar link

The landing-page navigation now includes a prominent `Capabilities` button. Its dedicated page is
a comprehensive catalog divided into working, access, continuity, workflow, safety, and interface
groups. A three-state legend and a status badge on every card distinguish `Available now` from
`Designed` and `Planned`, so the site can describe the product direction without advertising an
unfinished capability as usable.

The catalog records the requested subscription and continuation direction: Claude Agent and Codex
sign-in paths, preserving one Kolkrabbi session across backends, provider-agnostic key onboarding,
limit classification, best-rated eligible-model selection, ask-before-free fallback by default,
and opt-in automatic switching. It also covers themes and the remaining roadmap groups. The last
main-content section reserves accessible English and Spanish explainer slots; both are honest
placeholders with no broken media element or third-party embed.

### TDD record

**Red:** after adding W0.2's checklist and extending the independent contract first,
`bash scripts/test-site.sh` failed 42 of 90 checks. Every failure named an absent W0.2 surface: the
page, nav button, statuses, capability groups, requested continuity text, video slots, or styles.

**Green:** `site/capabilities.html`, the landing-page link, and responsive shared CSS satisfied all
90 checks without JavaScript, external runtime assets, inline styles, a framework, or a build step.

**Refactor:** the site contract now also proves the videos section is the final main-content
section, both language placeholders disclose their pending state, and no iframe, video, or source
element ships before real media sources exist. The final independent count is 93.

### Verification

```sh
bash -n scripts/test-site.sh
bash scripts/test-site.sh
git diff --check
make check
```

The complete gate passed with 441 tests, five compile targets, zero lint issues, a 6.21 MB binary,
5.0 ms cold-start p50, one root dependency, 93 site checks, nine mode-surface checks, 56 installer
checks, and all release contracts unchanged.

### Next checkpoint

A6.2b4 resumes the protocol vocabulary with the authoritative `message.completed` payload as an
independent schema, golden, binding, and validation slice. Publishing, the public tag, and the
clean-machine rehearsal remain postponed.

---

## Architecture migration / A6.2b4 — completed message snapshot

**Status:** done, 2026-08-23 · **Protocol checks:** 138 · **Host tests:** 453 ·
**Dependencies:** standard library only · **User-visible changes:** none

This slice freezes `message.completed` as the authoritative final display-text snapshot for an
assistant message. Its one required `text` string contains the complete assembled text rather than
the last streamed delta, so replay and newly attached clients do not depend on retaining every
coalescible `message.delta` frame.

An explicit empty string is valid because a tool-only or interrupted assistant message can reach a
real completion boundary without display text. Missing, null, and non-string values fail closed.
Unknown future fields remain in the raw envelope, while message identity, status, finish reason,
tools, reasoning, provider state, usage, and annotations remain owned by the envelope or dedicated
events.

### TDD record

**Red:** after adding the schema, compact golden frame, changelog entry, and invalid-value matrix,
`go test -count=1 ./protocol` failed to compile only because `EventMessageCompleted` and
`MessageCompletedData` were undefined.

**Green:** the new constant and typed payload now match the language-neutral artifacts. Known-event
validation requires a present string without imposing a non-empty constraint. The golden decodes
through the typed binding and its complete envelope round-trips byte-for-byte.

**Refactor:** validation uses pointer presence only at the wire boundary, distinguishing missing or
null text from an explicit empty snapshot without adding optionality to the public payload. Focused
tests also prove Unicode acceptance and retention of an additive unknown field.

### Verification

```sh
go test -count=1 ./protocol
go vet ./protocol
go list -deps -f '{{if and (not .Standard) (ne .ImportPath "github.com/onembyte/kolkrabbi/protocol")}}{{.ImportPath}}{{end}}' ./protocol
make check
```

The dependency filter printed nothing. The complete gate passed with 453 tests, five compile
targets, zero lint issues, a 6.21 MB binary, 4.7 ms cold-start p50, one root dependency, 93 site
checks, nine mode-surface checks, 56 installer checks, and all release contracts unchanged.

### Next checkpoint

A6.2c begins with the smallest tool/decision event slice after auditing the architecture and current
engine vocabulary. Publishing, the public tag, and the clean-machine rehearsal remain postponed.

---

## Architecture migration / A6.2c1 — requested tool invocation

**Status:** done, 2026-08-23 · **Protocol checks:** 162 · **Host tests:** 477 ·
**Dependencies:** standard library only · **User-visible changes:** none

This slice freezes `tool.requested` independently from execution progress, outcomes, and permission
decisions. Every request carries a non-empty stable call ID, non-empty tool name, complete valid JSON
argument text, and an explicit executor. Call IDs remain provider-compatible correlation strings;
the protocol does not rewrite them into a second identity system.

The executor vocabulary follows the later hardened subscription decision: `kolk` means the call is
eligible for Kolkrabbi's tool and permission boundary, while `provider` means the backend already
executed it. The latter distinction prevents clients from presenting a false approval control after
an external agent has already changed the working tree. `vendor` remains presentation terminology,
not a third wire value.

### TDD record

**Red:** after adding the schema, compact golden frame, changelog entry, and invalid-value matrix,
`go test -count=1 ./protocol` failed to compile only because `EventToolRequested`, `ToolExecutor`,
its two values, and `ToolRequestedData` were undefined.

**Green:** the constant, typed payload, executor values, and known-event validation now match the
language-neutral artifacts. Validation rejects absent or malformed required fields, malformed JSON
argument text, and unknown ownership while accepting both defined executors.

**Refactor:** arguments remain a string and are checked with `json.Valid` without unmarshalling, so
spacing and byte representation survive in the raw envelope. Tests also prove schema field order,
byte-stable golden round-trip, Unicode arguments, and retention of an additive unknown field.

### Verification

```sh
go test -count=1 ./protocol
go vet ./protocol
go list -deps -f '{{if and (not .Standard) (ne .ImportPath "github.com/onembyte/kolkrabbi/protocol")}}{{.ImportPath}}{{end}}' ./protocol
make check
```

The dependency filter printed nothing. The complete gate passed with 477 tests, five compile
targets, zero lint issues, a 6.21 MB binary, 4.5 ms cold-start p50, one root dependency, 93 site
checks, nine mode-surface checks, 56 installer checks, and all release contracts unchanged.

### Next checkpoint

A6.2c2 audits and freezes `tool.started`, `tool.output`, and `tool.finished` as an independent
execution-lifecycle slice. Permission events remain separate. Publishing, the public tag, and the
clean-machine rehearsal remain postponed.

---

## Architecture migration / A6.2c2a — tool execution started

**Status:** done, 2026-08-23 · **Protocol checks:** 177 · **Host tests:** 492 ·
**Dependencies:** standard library only · **User-visible changes:** none

This slice freezes `tool.started` independently from output and outcome. Its payload contains only
the non-empty tool-call correlation ID and the executor inherited from `tool.requested`. Repeating
ownership on every lifecycle line preserves the safety-critical distinction between a Kolkrabbi-run
tool and work already delegated to a provider backend.

The request event remains authoritative for name and arguments, while the envelope owns event time.
Output, terminal status, duration, permission state, process identity, progress, cross-event
consistency, and engine instrumentation remain outside this checkpoint.

### TDD record

**Red:** after adding the schema, compact golden frame, changelog entry, and invalid-value matrix,
`go test -count=1 ./protocol` failed to compile only because `EventToolStarted` and
`ToolStartedData` were undefined.

**Green:** the new constant and typed payload now match the language-neutral artifacts. Known-event
validation rejects missing or malformed correlation IDs and rejects missing, wrongly typed, or
unknown executors while accepting both `kolk` and `provider`.

**Refactor:** one `validToolExecutor` helper now enforces the same closed ownership vocabulary for
both requested and started events. Tests also prove schema field order, byte-stable golden
round-trip, Unicode unknown-field retention, and continued forward compatibility.

### Verification

```sh
go test -count=1 ./protocol
go vet ./protocol
go list -deps -f '{{if and (not .Standard) (ne .ImportPath "github.com/onembyte/kolkrabbi/protocol")}}{{.ImportPath}}{{end}}' ./protocol
make check
```

The dependency filter printed nothing. The complete gate passed with 492 tests, five compile
targets, zero lint issues, a 6.21 MB binary, 4.4 ms cold-start p50, one root dependency, 93 site
checks, nine mode-surface checks, 56 installer checks, and all release contracts unchanged.

### Next checkpoint

A6.2c2b audits and freezes `tool.output` content semantics without deciding terminal success or
failure. Publishing, the public tag, and the clean-machine rehearsal remain postponed.

---

## Architecture migration / A6.2c2b — tool execution output

**Status:** done, 2026-08-23 · **Protocol checks:** 195 · **Host tests:** 510 ·
**Dependencies:** standard library only · **User-visible changes:** none

This slice freezes `tool.output` independently from terminal outcome. Its payload contains the
non-empty tool-call correlation ID, one complete display-ready output string, and the executor
inherited from the preceding tool lifecycle events. Output is required but may be empty: provider
tools can legitimately finish without producing display text, and dropping that value would make
their lifecycle unreplayable.

The request event remains authoritative for name and arguments, while `tool.finished` will own
success or failure. Streaming markers, stdout/stderr structure, truncation, MIME metadata, duration,
cross-event consistency, provider translation, and engine instrumentation remain outside this
checkpoint.

### TDD record

**Red:** after freezing the acceptance boundary and adding the conformance matrix,
`go test -count=1 ./protocol` failed to compile only because `EventToolOutput` and
`ToolOutputData` were undefined.

**Green:** the new constant, typed payload, schema, golden frame, changelog entry, and known-event
validator now agree. Validation rejects missing or malformed correlation IDs, missing/null/non-string
output, and missing, wrongly typed, or unknown executors while accepting empty output and both
defined ownership values.

**Refactor:** the public payload keeps `Output` as an ordinary string, while the validator uses a
private pointer-valued wire view to distinguish a valid empty string from a missing or null field.
Tests also prove schema field order, byte-stable golden round-trip, Unicode output, unknown-field
retention, and continued forward compatibility.

### Verification

```sh
go test -count=1 ./protocol
go vet ./protocol
go list -deps -f '{{if and (not .Standard) (ne .ImportPath "github.com/onembyte/kolkrabbi/protocol")}}{{.ImportPath}}{{end}}' ./protocol
make check
```

The dependency filter printed nothing. The complete gate passed with 510 tests, five compile
targets, zero lint issues, a 6.21 MB binary, 4.6 ms cold-start p50, one root dependency, 93 site
checks, nine mode-surface checks, 56 installer checks, and all release contracts unchanged.

### Next checkpoint

A6.2c2c audits and freezes `tool.finished` terminal outcome semantics without adding permission or
engine wiring. Publishing, the public tag, and the clean-machine rehearsal remain postponed.

---

## Architecture migration / A6.2c2c — tool execution finished

**Status:** done, 2026-08-23 · **Protocol checks:** 215 · **Host tests:** 530 ·
**Dependencies:** standard library only · **User-visible changes:** none

This slice freezes `tool.finished` independently from permission and engine wiring. Its payload
contains the non-empty tool-call correlation ID, one boolean `ok` outcome, and the executor inherited
from the preceding tool lifecycle events. The wire name follows the existing `tool_ok` analytics
vocabulary rather than exposing a provider-specific `is_error` field; provider outcomes map as
`ok = !IsError`.

`ok` reports whether the invocation produced a valid tool result. It does not reinterpret facts
inside that result: for example, the existing shell runner deliberately returns a subprocess's
non-zero exit as model-visible output when the tool machinery itself worked. Error prose remains in
`tool.output`; duration, exit metadata, cancellation, cross-event consistency, translation, and
instrumentation remain outside this checkpoint.

### TDD record

**Red:** after freezing the acceptance boundary and adding the conformance matrix,
`go test -count=1 ./protocol` failed to compile only because `EventToolFinished` and
`ToolFinishedData` were undefined.

**Green:** the new constant, typed payload, schema, golden frame, changelog entry, and known-event
validator now agree. Validation rejects missing or malformed correlation IDs, missing/null/non-boolean
outcomes, and missing, wrongly typed, or unknown executors while accepting both boolean outcomes and
both ownership values.

**Refactor:** the public payload keeps `OK` as an ordinary boolean, while the validator uses a
private pointer-valued wire view to distinguish a valid `false` from a missing or null field. Tests
also prove schema field order, byte-stable golden round-trip, Unicode unknown-field retention, and
continued forward compatibility.

### Verification

```sh
go test -count=1 ./protocol
go vet ./protocol
go list -deps -f '{{if and (not .Standard) (ne .ImportPath "github.com/onembyte/kolkrabbi/protocol")}}{{.ImportPath}}{{end}}' ./protocol
make check
```

The dependency filter printed nothing. The complete gate passed with 530 tests, five compile
targets, zero lint issues, a 6.21 MB binary, 4.8 ms cold-start p50, one root dependency, 93 site
checks, nine mode-surface checks, 56 installer checks, and all release contracts unchanged.

### Next checkpoint

A6.2c3 audits the permission request/resolution boundary after the tool execution vocabulary is
complete. Publishing, the public tag, and the clean-machine rehearsal remain postponed.

---

## Architecture migration / A6.2c3a — permission requested

**Status:** done, 2026-08-23 · **Protocol checks:** 236 · **Host tests:** 551 ·
**Dependencies:** standard library only · **User-visible changes:** none

This slice freezes the user-facing half of the permission round-trip independently from its later
decision. `permission.requested` carries a non-empty opaque permission request ID, non-empty tool
name, non-empty human-readable detail, and an optional string diff. Diff omission means there is no
separate preview; an explicitly empty string remains valid wire data.

The event deliberately has no executor because only Kolkrabbi-run tool calls can reach this approval
boundary; provider-executed tools have already run. Decision choices, timeout policy, expiration,
risk and rule metadata, structured arguments/diffs, cross-event correlation, the serialized queue,
engine integration, and transport endpoints remain outside this checkpoint.

### TDD record

**Red:** after splitting request from resolution, freezing the acceptance boundary, and adding the
conformance matrix, `go test -count=1 ./protocol` failed to compile only because
`EventPermissionRequested` and `PermissionRequestedData` were undefined.

**Green:** the new constant, typed payload, schema, golden frame, changelog entry, and known-event
validator now agree. Validation rejects missing or malformed request identity, tool, and detail;
accepts omitted, empty, non-empty, and Unicode diff text; and rejects null or wrongly typed diffs.

**Refactor:** validation uses the raw field map plus a private pointer-valued diff view so omission
stays distinct from an explicitly invalid null without changing the public payload. Tests also prove
schema field order, byte-stable golden round-trip, unknown-field retention, the absence of an
executor field, and continued forward compatibility.

### Verification

```sh
go test -count=1 ./protocol
go vet ./protocol
go list -deps -f '{{if and (not .Standard) (ne .ImportPath "github.com/onembyte/kolkrabbi/protocol")}}{{.ImportPath}}{{end}}' ./protocol
make check
```

The dependency filter printed nothing. The complete gate passed with 551 tests, five compile
targets, zero lint issues, a 6.21 MB binary, 5.2 ms cold-start p50, one root dependency, 93 site
checks, nine mode-surface checks, 56 installer checks, and all release contracts unchanged.

### Next checkpoint

A6.2c3b audits and freezes `permission.resolved` correlation and decision vocabulary independently.
Publishing, the public tag, and the clean-machine rehearsal remain postponed.

---

## Release cutover / R0.3 — public v0.1.0 and copyable install command

**Status:** done, 2026-08-23 · **Release:** `v0.1.0` · **Release commit:** `e0b81a4` ·
**Site checks:** 110 · **Public installer:** verified on Darwin/arm64

The first owner install exposed an operational gap rather than an installer parsing bug: with no
public GitHub Release, GitHub sent `/releases/latest` to the releases index. The installer's strict
tag allowlist correctly rejected that destination instead of downloading mutable or unsigned
content. The exact green `e0b81a4` commit is now tagged `v0.1.0`; release run `32666486535` built all
four archives, authenticated the Sigstore bundle, checked every archive against the signed manifest,
and executed the host binary before completing successfully.

The public install pipeline then resolved `/releases/latest` to `/releases/tag/v0.1.0`, downloaded
the Darwin/arm64 archive through the live Pages installer, verified its checksum, installed it into
an isolated temporary directory, and reported the stamped version and commit. A separate temporary
home proved that bare `kolk` still prints the exact three-line API-key next action without touching
the owner's configuration.

The landing page now places a keyboard-focusable Copy button beside the install command. One local,
deferred script uses the secure Clipboard API with a selection-based compatibility fallback, changes
the visible label after success, and announces success or failure through a polite status region.
The CSP remains closed to inline and third-party scripts; only same-origin JavaScript is permitted.

### TDD record

**Red:** the expanded site contract failed 12 checks for the absent controller, copy target, button,
accessible status, responsive layout, styles, fallback, and same-origin CSP allowance.

**Green:** the minimal HTML, CSS, local controller, and header policy passed all 105 initial site
checks and `node --check site/app.js`. The owner-reviewed sequence then placed the API-key command in
the Run row and reduced Use it to the single final `kolk`; three structural checks keep that ordering
fixed. A decorative overlapping-squares icon was then added beside the stable text label with two
accessibility/style checks, bringing the focused contract to 110 checks.

**Refactor:** the exclusion helper now distinguishes a real match from an invalid regular expression;
this removed a false-positive path discovered while checking the new script. The complete repository
gate passed with 570 tests, five compile targets, zero lint issues, a 6.21 MB binary, 4.7 ms cold-start
p50, and all installer and release contracts green.

### Remaining release gate

The fully clean-machine trial still needs a machine with no prior Kolkrabbi state or Go toolchain,
followed by the owner's real key and first model response. This local rehearsal does not claim that
final box.

---

## Architecture migration / A6.2c3b — permission resolved

**Status:** done, 2026-08-23 · **Protocol checks:** 255 · **Host tests:** 570 ·
**Dependencies:** standard library only · **User-visible changes:** none

This slice closes the protocol's permission vocabulary without wiring a permission queue or changing
the CLI. `permission.resolved` correlates to one earlier request by its non-empty opaque `id` and
records exactly one of `allow`, `allow_session`, or `deny`. An optional non-empty `reason` can explain
facts such as an unattended timeout; those cases remain ordinary denies instead of expanding the
decision enum.

The resolution deliberately does not repeat the tool, detail, diff, or executor. The original
request remains authoritative for presentation facts, the envelope owns the event timestamp, and
cross-event correlation remains a later transport/runtime concern. Permanent approval rules also
remain configuration rather than a fourth wire decision.

### TDD record

**Red:** after freezing the scope and adding the complete conformance matrix,
`go test -count=1 ./protocol` failed to compile only because `EventPermissionResolved`,
`PermissionResolvedData`, and the three decision constants were undefined.

**Green:** the event constant, closed decision type, typed payload, schema, golden envelope,
changelog entry, and known-event validator now agree. The validator rejects absent or malformed
identity and decision fields, rejects unknown decisions, and distinguishes an omitted reason from
empty, null, or wrongly typed reason data.

**Refactor:** the validator reuses the public typed payload while a raw field map preserves the
presence distinction needed by the optional reason. Tests also prove all three decisions, Unicode
reason text, schema field order, omission of an absent reason, byte-stable golden round-trip,
unknown-field retention, and the deliberate absence of tool and executor fields.

### Verification

```sh
gofmt -d protocol/events.go protocol/permission_resolved_test.go
go test -count=1 ./protocol
go vet ./protocol
go list -deps -f '{{if and (not .Standard) (ne .ImportPath "github.com/onembyte/kolkrabbi/protocol")}}{{.ImportPath}}{{end}}' ./protocol
make check
```

The dependency filter printed nothing. The complete gate passed with 570 tests, five compile
targets, zero lint issues, a 6.21 MB binary, 4.9 ms cold-start p50, one root dependency, 110 site
checks, nine mode-surface checks, 56 installer checks, and all release contracts green.

### Next checkpoint

The owner's explicit auto-approve command is next, followed independently by a TTY-safe loading
octopus. A6.2d orchestration and operational events remains queued after those product checkpoints.

---

## Owner UX / U0.1 — explicit auto-approve command

**Status:** done, 2026-08-23 · **Host tests:** 572 · **Mode-surface checks:** 11 ·
**Dependencies:** unchanged · **User-visible change:** `/auto-approve [on|off]`

The interactive session now has an explicit approval control. `/auto-approve` and
`/auto-approve on` idempotently enable the same live state as `-y`; `/auto-approve off` disables it.
The enabled response says that tool actions will run without confirmation, while the disabled
response says they will ask first. Invalid values print the exact usage and leave the current state
unchanged. `/yolo` remains the short compatibility toggle.

The command is deliberately process-local. It writes no config, survives no restart, grants no
permanent rule, and changes neither the tool set nor the engine's established confirmation logic.
README and in-session help expose the descriptive command, while the existing launch flag remains
available for single-shot use.

### TDD record

**Red:** `go test -count=1 ./internal/cli` failed only because help omitted the command,
`/auto-approve` left `Agent.Yolo` disabled, and an invalid value fell through to the generic unknown
command response. The public-surface check then failed only because README still named `/yolo`
without the explicit form.

**Green:** the slash-command branch implements no-argument/on/off behavior, reports both states,
rejects unknown values without mutation, and is documented in both command surfaces.

**Refactor:** one `setAutoApprove` helper owns state mutation and its paired safety message, removing
duplicated output while leaving `/yolo` unchanged.

### Verification

```sh
gofmt -d internal/cli/slash.go internal/cli/repl_test.go
go test -count=1 ./internal/cli
go vet ./internal/cli
./scripts/test-v01-surface.sh
make check
```

The complete gate passed with 572 tests, five compile targets, zero lint issues, a 6.21 MB binary,
5.2 ms cold-start p50, one root dependency, 110 site checks, 11 mode-surface checks, 56 installer
checks, and all release contracts green.

### Next checkpoint

U0.2 freezes and implements the verified `kolk update` and `/update` paths independently from the
loading octopus in U0.3.

---

## Owner UX / U0.1b — mode-prefixed interactive prompt

**Status:** done, 2026-08-23 · **Host tests:** 577 · **Dependencies:** unchanged ·
**User-visible change:** `kolk-<mode>` prompt

Every interactive input prompt now identifies the program and its current mode: `kolk-code>`,
`kolk-chat>`, or `kolk-agent>`. A successful `/mode` change is reflected on the very next prompt.
The startup banner, mode state, non-interactive output, color sequence, and input behavior are
otherwise unchanged.

### TDD record

**Red:** the focused CLI test observed the legacy `code>`, `chat>`, and `agent>` strings in all
three table cases and again across a live code-to-chat switch.

**Green:** one renderer format change added the `kolk-` prefix while continuing to derive the mode
from the live agent on every loop iteration.

**Refactor:** the table test uses the engine's public three-mode registry, so any future supported
mode must prove its prompt identity automatically; a separate transition test protects dynamic
mode changes.

### Verification

```sh
gofmt -d internal/cli/repl.go internal/cli/repl_test.go
go test -count=1 ./internal/cli
go vet ./internal/cli
make check
```

The complete gate passed with 577 tests, five compile targets, zero lint issues, a 6.21 MB binary,
5.0 ms cold-start p50, one root dependency, 110 site checks, 11 mode-surface checks, 56 installer
checks, and all release contracts green.

### Next checkpoint

U0.1c makes bare `/model` list the provider catalog before the frozen U0.2 self-update work resumes.

---

## Owner UX / U0.1c — in-session model catalog

**Status:** done, 2026-08-23 · **Host tests:** 580 · **Dependencies:** unchanged ·
**User-visible change:** bare `/model` lists available models

Bare `/model` now prints the current model and the active provider's available catalog, sorted and
rendered with the same context-length and pricing format as top-level `kolk models`. Supplying an ID
keeps the existing fast path: `/model <id>` updates the live agent and saved session without making
a catalog request. Catalog failures are reported without changing the model or ending the REPL.

### TDD record

**Red:** the focused CLI suite failed to compile because slash handling did not accept the REPL
context required by a cancellable catalog request. The new behavior tests also specified sorted
free/paid rendering, failure recovery, and the no-request direct-switch path.

**Green:** the REPL now passes its context into slash commands, and bare `/model` calls the active
agent client while `/model <id>` retains its direct state update.

**Refactor:** top-level and in-session listing share one fetch path and one renderer, removing the
previous sorting/filtering/formatting ownership from `runModels`. Slash help describes the two forms.

### Verification

```sh
gofmt -d internal/cli/cmd_models.go internal/cli/slash.go internal/cli/repl.go internal/cli/repl_test.go
go test -count=1 ./internal/cli
make check
```

The complete gate passed with 580 tests, five compile targets, zero lint issues, a 6.21 MB binary,
4.9 ms cold-start p50, one root dependency, 110 site checks, 11 mode-surface checks, 56 installer
checks, and all release contracts green.

### Next checkpoint

U0.1d addresses the owner's observed empty-response stop and clarifies the process-local scope of
auto-approval. U0.2 self-update, U0.3 loading state, and U0.4 persistent terminal UI remain isolated
follow-on checkpoints.

---

## Owner UX / U0.1d — resilient agent completion

**Status:** done, 2026-08-23 · **Host tests:** 584 · **Dependencies:** unchanged ·
**User-visible changes:** bounded empty-response recovery and explicit auto-approve scope

The owner's live session `20260823-183354-039e` established the failure precisely: after successful
inspection tool calls, `stealth/ox-alpha` twice returned an assistant message with no text and no
tool calls. The engine treated that wire-valid but semantically empty response as a final answer,
printed only its footer, and returned to the input prompt. No tool-loop limit, cancellation, or
permission denial stopped the task.

Kolk now rejects that empty completion, makes one retry carrying a concise continuation instruction,
and proceeds normally if the model returns text or tool calls. A second consecutive empty completion
returns an actionable error suggesting `/model`, bounding latency and spend. Empty replies and the
synthetic instruction never enter saved history, and valid tool calls are never repeated by the
recovery mechanism. The code/agent system prompt also tells a project-building turn to move from
relevant inspection through one concrete verified checkpoint or report evidence for a blocker.

The same review confirmed that auto-approval had worked in the first process but the transcript then
started a new plain `kolk` process. Persisting this dangerous setting remains intentionally out of
scope. `/yolo` and `/auto-approve` now state “this process only” and point to `kolk --yolo` for a
future launch; flag help describes the setting as applying to one run.

### TDD record

**Red:** the engine test failed because the empty-completion recovery marker did not exist, while
the CLI test showed enabled auto-approve output without either process scope or `kolk --yolo`.

**Green:** the loop now sends one copied, recovery-augmented request without mutating canonical
history, accepts the next ordinary tool/text response, and fails after a second empty result. The
prompt and both approval commands expose the new contracts.

**Refactor:** one copy-on-append helper makes it structurally clear that recovery context is
ephemeral. Tests prove continuation through a real file tool and final response, request count,
clean persisted history, bounded repeated failure, prompt content, and both approval spellings.

### Verification

```sh
gofmt -d internal/engine/agent.go internal/engine/agent_test.go internal/cli/slash.go internal/cli/flags.go internal/cli/repl_test.go
go test -count=1 ./internal/engine ./internal/cli
make check
```

The complete gate passed with 584 tests, five compile targets, zero lint issues, a 6.21 MB binary,
5.1 ms cold-start p50, one root dependency, 110 site checks, 11 mode-surface checks, 56 installer
checks, and all release contracts green.

### Next checkpoint

U0.2 implements the already-frozen verified self-update contract. U0.3 then supplies a TTY-safe
loading octopus, and U0.4 builds the persistent terminal UI on that lifecycle seam.

---

## Owner UX / U0.2a — update identity and discovery

**Status:** done, 2026-08-23 · **Host tests:** 620 · **Dependencies:** standard library only ·
**User-visible changes:** none

The first self-update leaf establishes identity without downloading an artifact or touching the
filesystem. Stable build versions accept only numeric `major.minor.patch` (plus an optional input
`v`), reject prerelease/build/dev/ambiguous/overflowing forms, normalize without the prefix, and
compare each numeric component. Darwin and Linux on amd64 and arm64 are the only update targets;
their archive names exactly match GoReleaser.

Latest discovery makes a cancellable `HEAD` request to the compiled official releases origin. It
requires a 2xx final response and accepts only the same scheme/host and exact
`/onembyte/kolkrabbi/releases/tag/v<stable>` destination, with no query, fragment, escaped path,
suffix, leading-zero component, prerelease, or alternate host. Local URLs exist only as the private
test seam; no alternate update source is exposed to users or configuration.

### TDD record

**Red:** the focused package test failed to compile only because stable parsing/comparison, target
resolution/archive naming, and exact redirect discovery did not exist.

**Green:** two small standard-library files implement those pure contracts, and the architecture
registry places `internal/selfupdate` at L0 alongside build identity, paths, and atomic files.

**Refactor:** static analysis identified and removed a redundant `HasPrefix` branch. The final tests
also pin the official origin, oversized-component rejection, cancellation, HTTP status, request
method, all four targets, and unexpected redirect variants.

### Verification

```sh
gofmt -d internal/selfupdate/*.go internal/arch/layers.go
go test -count=1 ./internal/selfupdate ./internal/arch
make check
```

The first full gate exposed only staticcheck S1017; after the refactor, the complete gate passed with
620 tests, five compile targets, zero lint issues, a 6.21 MB binary, 5.2 ms cold-start p50, one root
dependency, 110 site checks, 11 mode-surface checks, 56 installer checks, and all release contracts
green.

### Next checkpoint

U0.2b downloads the exact manifest/archive with hard size and status bounds, then validates checksum
and archive structure entirely in memory. It still cannot locate or replace an executable.

---

## Owner UX / U0.2b — bounded artifact verification

**Status:** done, 2026-08-23 · **Host tests:** 648 · **Race tests:** green ·
**Dependencies:** standard library only · **User-visible changes:** none

The second self-update leaf is a memory-only verification pipeline. It requests the exact versioned
`checksums.txt` and target archive paths in that order, requires HTTP 200, preserves HTTPS across
redirects, closes every response body, rejects declared and streamed over-limit responses, and
honors context cancellation. The limits are 64 KiB for the manifest and 64 MiB compressed for the
archive.

The manifest must contain one unique exact archive-name row with a lowercase 64-character SHA-256.
Kolk compares that digest before constructing a gzip reader. A matching archive may contain exactly
one regular `kolk`, `README.md`, and `LICENSE`, with no path prefix, duplicate, link, extended
metadata, extra member, oversized payload, truncation, trailing data, or concatenated gzip stream.
Expanded data is bounded per member and in total; an empty executable fails. Only the verified
executable bytes leave the function, and no filesystem API is imported.

This matches the public installer's client-side checksum boundary. It does not claim that a checksum
sidecar authenticates itself: the release workflow and verifier continue to authenticate the
Sigstore-signed manifest before GitHub publishes it.

### TDD record

**Red:** the focused package test failed to compile only because bounded download, exact checksum
selection, combined artifact verification, and strict archive extraction did not exist.

**Green:** one standard-library implementation added the status/size/cancellation guards, digest
gate, gzip/tar structural checks, and in-memory binary result. Tests use local HTTP and generated tar
fixtures; they create no update files.

**Refactor:** discovery and download now share one strict release-origin parser. HTTPS downgrade and
missing final URL fail explicitly. The safety matrix added response-body closure, oversize headers,
truncation, and concatenated streams. The first full gate then identified wrapped-EOF and deprecated
tar syntax; `errors.Is`, the modern PAX field, and literal legacy regular marker removed those lint
issues without relaxing the archive contract.

### Verification

```sh
gofmt -d internal/selfupdate/*.go
go test -count=1 ./internal/selfupdate ./internal/arch
go test -race -count=1 ./internal/selfupdate
make check
```

After the lint refactor, the complete gate passed with 648 tests, five compile targets, zero lint
issues, a 6.21 MB binary, 5.0 ms cold-start p50, one root dependency, 110 site checks, 11
mode-surface checks, 56 installer checks, and all release contracts green.

### Next checkpoint

U0.2c composes version/target/discovery/artifact verification around the running executable and one
atomic `0755` replacement. It must prove every preflight and verification failure preserves the old
binary before U0.2d exposes any command.

---

## Owner UX / U0.2c — atomic executable replacement

**Status:** done, 2026-08-23 · **Host tests:** 669 · **Race tests:** green ·
**Dependencies:** standard library only · **User-visible changes:** none (internal API only)

The updater now composes the verified leaves behind `selfupdate.Update(ctx)`. It rejects an unstable
running build and unsupported target before network or filesystem work, discovers latest, and skips
equal or older releases without executable lookup or artifact requests. For a newer release it
resolves the running executable through symlinks to a regular canonical target, verifies the entire
artifact in memory, checks cancellation once more at the mutation boundary, and performs one
same-directory atomic replacement at mode `0755`.

The success fixture begins with a relative `kolk` symlink and a `0600` target. The exact verified
binary replaces the canonical target at `0755`, while the launch symlink remains a symlink. Separate
fixtures prove discovery, executable resolution, archive download, checksum verification,
cancellation, and replacement errors preserve the old bytes and `0700` mode.

`atomicfile.Write` now distinguishes its only post-commit error: if rename succeeded but directory
sync failed, `DurabilityError` says the replacement is already visible. The updater returns
`Updated=true` with that warning rather than falsely claiming a preserved failure. All other errors
occur before rename and retain the previous file. Chmod failure is no longer ignored before writing,
which prevents a successful update from silently installing a non-executable file.

### TDD record

**Red:** the focused package test failed to compile only because the updater composition, public
result/API, executable resolver, and committed durability classification did not exist.

**Green:** the production updater injects only compiled build identity, runtime target, a bounded
HTTP client, the official release origin, `os.Executable`, and `atomicfile.Write`. Its ordered
preflight/discovery/compare/resolve/verify/cancel/replace path satisfies the mutation boundary.

**Refactor:** the first green test exposed macOS canonicalizing `/var` to `/private/var`; the test now
compares canonical targets. Preservation coverage was then expanded to explicit discovery and
archive-download failures, atomic permissions include `0755`, and pre-write chmod errors fail closed.

### Verification

```sh
gofmt -d internal/selfupdate/*.go internal/atomicfile/*.go
go test -count=1 ./internal/selfupdate ./internal/atomicfile ./internal/arch
go test -race -count=1 ./internal/selfupdate ./internal/atomicfile
make check
```

The complete gate passed with 669 tests, five compile targets, zero lint issues, a 6.21 MB binary,
5.2 ms cold-start p50, one root dependency, 110 site checks, 11 mode-surface checks, 56 installer
checks, 24 release checks, 41 release-workflow checks, and 30 release-verifier checks.

### Next checkpoint

U0.2d is the first leaf allowed to expose the updater: keyless top-level `kolk update` and non-fatal
in-session `/update`, with one injected function, exact help/argument behavior, and restart guidance.

---

## Owner UX / U0.2d — update command surfaces

**Status:** done, 2026-08-23 · **Host tests:** 681 · **Static surface:** 13 checks ·
**Dependencies:** unchanged · **User-visible changes:** `kolk update` and `/update`

The verified updater is now reachable through both requested surfaces. `kolk update` is an
argument-free generated command that dispatches before the default model session; tests point all
three state directories at absent temporary paths and prove a successful update creates none of
them and requests no key. Invalid arguments stop before the injected updater, failures exit 1, and
`Ctrl+C` uses the existing interrupt/exit-130 contract.

In the REPL, `/update` uses the same single app dependency and a per-command interrupt context. An
error is printed as `update failed` and the session continues. A replacement prints current→latest,
the canonical executable path, any durability warning on stderr, and the required restart message;
an unchanged build says it is current and does not ask for a restart. The same command context also
makes the earlier `/model` network listing cancellable without terminating the REPL.

### TDD record

**Red:** the focused CLI suite failed to compile because `app` had no updater seam; therefore neither
top-level nor slash behavior could be injected or dispatched.

**Green:** `newApp` owns one `selfupdate.Update` function, the generated command table owns
`kolk update`, slash handling owns `/update`, and one renderer owns current/updated/warning/restart
output. Tests cover keyless/stateless dispatch, exact call counts, arguments, errors, warnings,
restart truth, unchanged truth, active context, and REPL survival.

**Refactor:** signal ownership moved around each slash command and the top-level update so network
work can be interrupted safely. The static release-surface script now pins both spellings, growing
from 11 to 13 checks.

### Verification

```sh
gofmt -d internal/cli/cli.go internal/cli/cmd_update.go internal/cli/repl.go internal/cli/slash.go internal/cli/*_test.go
go test -count=1 ./internal/cli
./scripts/test-v01-surface.sh
make check
```

The complete gate passed with 681 tests, five compile targets, zero lint issues, a 6.32 MB binary,
4.9 ms cold-start p50, one root dependency, 110 site checks, 13 mode/update-surface checks, 56
installer checks, 24 release checks, 41 release-workflow checks, and 30 release-verifier checks.

### Next checkpoint

U0.3 adds the TTY-only loading octopus on the provider-wait boundary. U0.4 then replaces the
single-line REPL with the persistent terminal composer/status layout already frozen in the ledger.

## Owner UX / U0.1e — bounded rate-limit recovery

The owner's live agent-planning request reached OpenRouter successfully, but
`stealth/ox-alpha` returned HTTP 429 with `limit_source: upstream_provider_shared_pool`. Kolkrabbi
previously flattened the response into text and returned immediately to `kolk-agent>`, which looked
like the agent had chosen to stop. This checkpoint distinguishes that temporary upstream failure
from completion while keeping model-routing and cost policy out of the retry mechanism.

**Red:** provider and engine tests required a typed, scrubbed HTTP error plus one shared retry seam.
The focused compile failed only on the deliberately absent `provider.HTTPError` and
`Agent.RetryWait`. Fixtures cover the exact OpenRouter metadata, identical request replay, planner
coverage, bounded exhaustion, `Retry-After`, cancellation, non-429 responses, and an error received
after streaming has begun.

**Green:** pre-stream HTTP failures now retain status, safe response detail, provider name,
limit source, remedy hint, and parsed `Retry-After`. Every engine model call passes through one
boundary that retries only HTTP 429 at 1s, 2s, and 4s, honors a server delay within the four-second
cap, and returns an actionable `/model` error after four total attempts. The wait is context-owned;
only the successful call is persisted and accounted.

**Refactor:** direct-call inspection leaves exactly one `Client.StreamChat` invocation in the engine:
the retry boundary itself. A shared scripted provider fixture can now produce both pre-stream HTTP
and in-stream errors. Response text is scrubbed before it is stored on the typed error, so
`errors.As` does not weaken the existing credential boundary.

### Verification

```sh
go test ./internal/provider ./internal/engine
make check
```

The complete gate passed with 692 tests, five compile targets, zero lint issues, a 6.32 MB binary,
4.9 ms cold-start p50, one root dependency, 110 site checks, 13 mode/update-surface checks, 56
installer checks, 24 release checks, 41 release-workflow checks, and 30 release-verifier checks.

### Next checkpoint

U0.3 now adds the TTY-only loading octopus using this single provider-wait boundary. U0.4 remains
the separate persistent composer and status-layout checkpoint.

## Owner UX / U0.3a — provider-wait lifecycle

U0.3a isolates engine timing from terminal rendering. The engine now knows when one logical model
call is active and when that activity must be gone, but it still owns no animation, cursor sequence,
clock, goroutine, or terminal decision.

**Red:** six focused engine tests described content, tool-only, provider-error, cancellation,
orchestration-phase, and rate-limit-retry lifecycles. The package failed to compile only because the
planned `Activity` option did not exist.

**Green:** `ActivityIndicator.Start` receives the active context and deterministic `thinking`,
`planning`, `working`, or `synthesizing` phase. One `sync.Once`-guarded stop spans the entire logical
call, including U0.1e retries. It runs before the first visible token, or on return before tool
handling and error presentation. Nil remains the default and writes no bytes.

**Refactor:** all ordinary, planner, subagent, and synthesis paths use the existing shared
`streamChat` boundary. Direct-call inspection still leaves only the provider invocation inside that
boundary, so U0.3b needs only to supply a renderer. The indicator's stop contract explicitly permits
joining its own work; this prevents a stale frame racing the next token or prompt.

### Verification

```sh
go test ./internal/engine
go test -race ./internal/engine
make check
```

The complete gate passed with 698 tests, five compile targets, zero lint issues, a 6.32 MB binary,
4.3 ms cold-start p50, one root dependency, 110 site checks, 13 mode/update-surface checks, 56
installer checks, 24 release checks, 41 release-workflow checks, and 30 release-verifier checks.

### Next checkpoint

U0.3b supplies the fake-clock-tested, TTY-only purple octopus renderer and wires it only into
interactive sessions. Redirected and single-shot output remain outside that renderer by contract.

## Owner UX / U0.3b — TTY loading octopus

U0.3b turns the verified activity lifecycle into the owner's requested loading status without
changing scripted output. A 120 ms grace prevents fast model responses from flashing a frame; slow
calls show a compact purple Braille spinner, octopus, and the engine-owned phase label.

**Red:** deterministic CLI tests required the animation clock, renderer, activation dependencies,
and terminal capability predicate. The focused compile failed only on those deliberately absent
types, fields, and functions.

**Green:** the renderer uses one context-owned goroutine and one stoppable timer at a time. It saves
the cursor once, restores and erases to the line end for every frame, and restores once more while
joining on stop. This preserves the existing `assistant` prefix and guarantees cleanup before the
first token, tool line, error, or prompt. Frames advance every 120 ms; `NO_COLOR` and
`KOLK_NO_COLOR` remove magenta without removing status.

**Refactor:** cursor animation activates only for an interactive REPL when both stdin and stdout are
supported terminals and `TERM` is not `dumb`. Single-shot prompts, pipes, redirects, test buffers,
and unsupported targets never construct the renderer. The fake clock drives grace, frame order,
fast-stop, rendered-cancel, idempotent-stop, and no-colour tests without sleeps.

### Verification

```sh
go test ./internal/term ./internal/cli
go test -race ./internal/cli ./internal/engine
make check
```

The complete gate passed with 710 tests, five compile targets, zero lint issues, a 6.34 MB binary,
4.4 ms cold-start p50, one root dependency, 110 site checks, 13 mode/update-surface checks, 56
installer checks, 24 release checks, 41 release-workflow checks, and 30 release-verifier checks.

### Next checkpoint

U0.4 can now reuse the phase-labelled activity seam and octopus frames inside its persistent status
region. Its multiline composer, resize behavior, shortcuts, themes, and fallback remain a separate
terminal-architecture checkpoint.

---

## Architecture migration / A6.2d1 — subagent lifecycle

**Status:** done, 2026-08-23 · **Protocol checks:** 307 · **Host tests:** 568 ·
**Dependencies:** standard library only · **User-visible changes:** none

This slice gives parallel subagent work an explicit parent/child correlation contract before an
event bus or persistent TUI exists. Both lifecycle frames are emitted on the parent turn. A
canonical `k_` task ID identifies the delegated unit, while `child_turn` identifies the turn whose
deltas, tools, completed message, usage, and diagnostics belong to that unit.

`subagent.started` owns the display task, resolved mode, and 1-based index/total coordinates needed
for stable panes. `subagent.finished` repeats only the correlation and mode, then records an explicit
boolean outcome. It deliberately does not duplicate model output or error text: the child turn's
`message.completed` and the diagnostic `error` event remain authoritative for those facts.

### TDD record

**Red:** after freezing the parent/child boundary and adding both schemas, goldens, and the complete
conformance matrix, `go test ./protocol` failed to compile only because `EventSubagentStarted`,
`EventSubagentFinished`, `SubagentStartedData`, and `SubagentFinishedData` were undefined.

**Green:** the two constants, typed payloads, and known-event validators now match the schema and
golden names. Validation rejects missing and malformed task/turn correlation, empty modes and task
labels, zero, fractional, or inverted presentation coordinates, and absent, null, or non-boolean
outcomes. Both `ok: true` and `ok: false` remain valid terminal states.

**Refactor:** shared correlation validation keeps canonical ID and mode rules identical across the
two frames. Tests prove schema field exactness, typed field order, byte-stable golden round trips,
Unicode task text, additive unknown-field retention, and the deliberate absence of result and error
fields. No existing package imports `protocol`, and the public package still has no third-party
dependency.

### Verification

```sh
go test ./protocol
go test -race ./protocol
go test ./internal/arch
go vet ./protocol
go list -deps -f '{{if and (not .Standard) (ne .ImportPath "github.com/onembyte/kolkrabbi/protocol")}}{{.ImportPath}}{{end}}' ./protocol
make check
```

The dependency filter printed nothing. The complete gate passed with 568 tests, five compile
targets, zero lint issues, a 6.34 MB binary, 4.7 ms cold-start p50, one root dependency, 110 site
checks, 13 mode/update-surface checks, 56 installer checks, 24 release checks, 41 release-workflow
checks, and 30 release-verifier checks.

### Next checkpoint

A6.2d2 cannot freeze chapter identity before saga item 10 settles its state model. A6.2d4a proceeds
independently because the hardened provider plan already fixes its accounting fields and nullability.

---

## Architecture migration / A6.2d4a — usage reported

**Status:** done, 2026-08-23 · **Protocol checks:** 416 · **Host tests:** 677 ·
**Dependencies:** standard library only · **User-visible changes:** none

This slice freezes `usage.reported` as one accounting row for one model within one physical
provider attempt. The event envelope remains authoritative for session, turn, and report time;
the payload identifies the model/provider/request, attempt, call role, effort, measurement class,
and cost provenance needed by replay, stats, and the future dashboard.

Optional token, latency, and cost values use presence rather than sentinels. Omitted means unknown,
while a pointer to zero means measured zero. Cost adds a stronger invariant: `unknown` omits
`cost_usd`, `free` carries an explicit zero, and reported, header, follow-up, price-table, or vendor
estimate sources carry an explicit non-negative value. This prevents missing prices from being
ranked as free models.

### TDD record

**Red:** after freezing the schema, golden frame, provider mapping table, and validation matrix,
`go test ./protocol` failed to compile only because `EventUsageReported`, `UsageReportedData`,
`UsageCostSource`, `UsageMeasurement`, and their constants were undefined.

**Green:** the typed payload and validator now implement the frozen field set. Required identity and
attempt context fail closed; optional counters distinguish omission from zero; optional strings
validate only when present; cost-source and measurement vocabularies are closed; and the cost
presence/source relationship is enforced.

**Refactor:** pointer-valued numeric fields retain unknown-versus-zero semantics through JSON. A
shared optional-integer validator keeps all token and TTFT rules identical. The language-neutral
mapping names every source field and records which context remains in the envelope. Tests also prove
schema field exactness, typed field order, byte-stable golden round trip, all vocabulary members,
unknown-field retention, and the deliberate absence of unsafe derived totals and raw provider data.

### Verification

```sh
go test ./protocol
go test -race ./protocol
go test ./internal/arch
go vet ./protocol
go list -deps -f '{{if and (not .Standard) (ne .ImportPath "github.com/onembyte/kolkrabbi/protocol")}}{{.ImportPath}}{{end}}' ./protocol
make check
```

The dependency filter printed nothing. The complete gate passed with 677 tests, five compile
targets, zero lint issues, a 6.34 MB binary, 4.8 ms cold-start p50, one root dependency, 110 site
checks, 13 mode/update-surface checks, 56 installer checks, 24 release checks, 41 release-workflow
checks, and 30 release-verifier checks.

### Next checkpoint

A6.2d4b now freezes `score.recorded` independently. Saga chapter events remain deferred until item
10 fixes their state and identity semantics; the event bus and persistent TUI still remain behind
the complete A6 contract.

---

## Architecture migration / A6.2d4b — score recorded

**Status:** done, 2026-08-23 · **Protocol checks:** 476 · **Host tests:** 737 ·
**Dependencies:** standard library only · **User-visible changes:** none

This slice freezes `score.recorded` as one typed evaluation of a session, turn, or span. It supports
numeric, categorical, boolean, and text primitives without imposing one universal scale. The event
therefore represents today's 1–5 human `/rate`, future judge verdicts, and implicit signals such as
tool success without coercing them into misleading numbers.

Target and provenance rules are explicit. Session and turn targets use canonical IDs; span IDs stay
opaque until A6.3 freezes the span entity. Human, judge, and implicit sources are closed vocabulary.
A judge score must name its model, while non-judge scores may not carry a judge model. The envelope
owns creation time, and optional explanation text works for every source.

### TDD record

**Red:** after freezing the schema, golden frame, and full target/value/source matrix,
`go test ./protocol` failed to compile only because `EventScoreRecorded`, `ScoreRecordedData`, and
the target, data-type, and source vocabularies were undefined.

**Green:** the public types and known-event validator now enforce score identity, canonical
session/turn targets, the declared native JSON primitive, source provenance, judge-model ownership,
and optional explanation presence. All four value types and all three sources decode, while null,
object, array, mismatched, empty, and unknown values fail closed.

**Refactor:** `json.RawMessage` retains the decoded score primitive without an untyped `any` field or
lossy string conversion. Small closed-vocabulary helpers keep the switch exhaustive. Tests prove
schema property exactness and conditional clauses, typed field order, byte-stable golden round trip,
both boolean values, negative/fractional numeric scores, unknown-field retention, and the intentional
absence of scale, threshold, scorer prompt, and aggregation policy.

### Verification

```sh
go test ./protocol
go test -race ./protocol
go test ./internal/arch
go vet ./protocol
go list -deps -f '{{if and (not .Standard) (ne .ImportPath "github.com/onembyte/kolkrabbi/protocol")}}{{.ImportPath}}{{end}}' ./protocol
make check
```

The dependency filter printed nothing. The complete gate passed with 737 tests, five compile
targets, zero lint issues, a 6.34 MB binary, 5.0 ms cold-start p50, one root dependency, 110 site
checks, 13 mode/update-surface checks, 56 installer checks, 24 release checks, 41 release-workflow
checks, and 30 release-verifier checks.

### Next checkpoint

A6.2d3 can now freeze `checkpoint.created` from the already-shipped checkpoint subsystem. Saga
chapter events remain deferred until item 10 is hardened, and A6.2d5 diagnostics/closure follows
after checkpoints.

---

## Architecture migration / A6.2d3 — checkpoint created

**Status:** done, 2026-08-23 · **Protocol checks:** 503 · **Host tests:** 764 ·
**Dependencies:** standard library only · **User-visible changes:** none

This slice freezes `checkpoint.created` as one durable pre-write snapshot entry. The payload carries
an opaque checkpoint ID, open-ended creation reason, tool, path, and explicit prior-existence state.
The envelope owns session, turn, and creation time, so replaying clients can place the snapshot
without protocol data duplicating the checkpoint manifest.

Backup filenames, content, checksums, modes, refusal metadata, and store paths remain private. That
keeps secrets and internal storage layout off the client contract. Runtime integration will publish
only after the checkpoint store has durably recorded the entry and before the corresponding write;
this slice defines that boundary without changing the existing store or CLI.

### TDD record

**Red:** after freezing the scope and adding the schema, golden frame, and conformance matrix,
`go test ./protocol` failed to compile only because `EventCheckpointCreated` and
`CheckpointCreatedData` were undefined.

**Green:** the event constant, typed payload, and known-event validator now require all snapshot
context and distinguish the required boolean from its false zero value. Missing, null, empty, and
wrongly typed fields fail closed, while existing-file and new-file entries both decode.

**Refactor:** the public payload excludes every storage implementation detail. Tests prove future
reason/tool names, Unicode paths, typed field order, byte-stable golden round trip, schema field
exactness, unknown-field retention, and the deliberate absence of backup and envelope metadata.

### Verification

```sh
go test ./protocol
go test -race ./protocol
go test ./internal/arch
go vet ./protocol
go list -deps -f '{{if and (not .Standard) (ne .ImportPath "github.com/onembyte/kolkrabbi/protocol")}}{{.ImportPath}}{{end}}' ./protocol
make check
```

The dependency filter printed nothing. The complete gate passed with 764 tests, five compile
targets, zero lint issues, a 6.34 MB binary, 4.8 ms cold-start p50, one root dependency, 110 site
checks, 13 mode/update-surface checks, 56 installer checks, 24 release checks, 41 release-workflow
checks, and 30 release-verifier checks.

### Next checkpoint

A6.2d5 now freezes diagnostic `error` and `log` events, then proves the shipped vocabulary is closed.
Saga chapter lifecycle remains intentionally open until PLAN item 10 fixes its state machine.

---

## Architecture migration / A6.2d5a — log diagnostics

**Status:** done, 2026-08-23 · **Protocol checks:** 552 · **Host tests:** 813 ·
**Dependencies:** standard library only · **User-visible changes:** none

This slice freezes `log` as the structured non-error diagnostic channel. It carries a closed debug,
info, or warn level; one of the hardened provider-warning codes or the core `deltas_dropped` code;
and optional field, before/after, and message context. Field transitions must name their field, so a
client never guesses what was projected, dropped, or changed.

The bus backpressure design now uses the same payload: `deltas_dropped` names the condition,
`field` names the affected delta family, and `message` reports the count. This resolves the older
one-off `{dropped:N}` sketch without adding renderer-private data. Failures remain excluded because
A6.3 owns the stable error entity, status mapping, retryability, and remedy.

### TDD record

**Red:** after freezing the schema, golden frame, codes, levels, and conformance matrix,
`go test ./protocol` failed to compile only because `EventLog`, `LogData`, `LogLevel`, `LogCode`, and
their constants were undefined.

**Green:** the event constant, public vocabularies, typed payload, and known-event validator now
agree. All three levels and 16 codes decode. Missing, null, wrongly typed, empty, or unknown
vocabulary/context values fail closed, and before/after transitions require an owning field.

**Refactor:** exhaustive helpers keep the machine vocabulary visible in one place. Tests prove the
schema's exact six fields, dependent requirements, typed field order, byte-stable golden round trip,
minimal code-only diagnostics, backpressure rendering shape, and unknown-field retention. The
architecture and provider plans now describe that same wire payload.

### Verification

```sh
go test ./protocol
go test -race ./protocol
go test ./internal/arch
go vet ./protocol
go list -deps -f '{{if and (not .Standard) (ne .ImportPath "github.com/onembyte/kolkrabbi/protocol")}}{{.ImportPath}}{{end}}' ./protocol
make check
```

The dependency filter printed nothing. The complete gate passed with 813 tests, five compile
targets, zero lint issues, a 6.34 MB binary, 5.0 ms cold-start p50, one root dependency, 110 site
checks, 13 mode/update-surface checks, 56 installer checks, 24 release checks, 41 release-workflow
checks, and 30 release-verifier checks.

### Next checkpoint

A6.3 must now freeze the shared error entity and its error-code/status/exit/retryability mapping.
Only then can A6.2d5b add the `error` event and A6.2d5c prove the final vocabulary closure. Saga
chapter events remain separately gated on PLAN item 10.

---

## Architecture migration / A6.3a — error entity and mapping

**Status:** done, 2026-08-23 · **Protocol checks:** 574 · **Host tests:** 835 ·
**Dependencies:** standard library only · **User-visible changes:** none

This slice freezes the shared public error entity before any event or transport can invent a
different failure shape. The wire carries one closed code, safe display text, and optional positive
retry delay and remedy. HTTP status, shell exit, and default retryability are derived from the code
and are therefore absent from the entity itself.

The 28-code table covers current command/setup failures, every failure kind in the hardened
provider plan, and an expired replay cursor. It intentionally distinguishes a bad client argument
(`invalid_argument`, HTTP 400, exit 2) from a malformed upstream request generated by Kolkrabbi
(`invalid_request`, HTTP 500, exit 1). Temporary endpoint rate limiting remains retryable while an
account-wide exhausted quota does not invite an immediate retry or useless peer-model rotation.

### TDD record

**Red:** the schema, golden entity, Markdown mapping, and exhaustive conformance tests were added
first. `go test ./protocol` failed to compile only because `ErrorCode`, `Error`, their policy
methods, and the entity validator did not exist.

**Green:** `protocol/errors.go` now defines the closed constants, one policy lookup, the typed safe
error, and raw-JSON validation that distinguishes omitted optional values from explicit null.
Every code agrees across schema, documentation, constants, and lookup behavior. Unknown
programmatic codes map to HTTP 500 / exit 1 and disable retry, so construction failures fail closed.

**Refactor:** the architecture's cursor-expiry sketch now names the canonical `code` field. The
public HTTP column is explicitly Kolkrabbi's response rather than a copied provider status; this is
why an invalid upstream request caused by Kolkrabbi surfaces as HTTP 500 instead of blaming the
client with 400.

### Verification

```sh
go test ./protocol -count=1
go test -race ./protocol -count=1
go vet ./protocol
go test ./internal/arch -count=1
go list -deps -f '{{if and (not .Standard) (ne .ImportPath "github.com/onembyte/kolkrabbi/protocol")}}{{.ImportPath}}{{end}}' ./protocol
make check
```

The dependency filter printed nothing. The complete gate passed with 835 tests, five compile
targets, zero lint issues, a 6.34 MB binary, 4.8 ms cold-start p50, one root dependency, 110 site
checks, 13 mode/update-surface checks, 56 installer checks, 24 release checks, 41 release-workflow
checks, and 30 release-verifier checks. The Go module-cache stat write warning remains the known
sandbox-only diagnostic; the budget script and full gate exited zero.

### Next checkpoint

A6.2d5b can now reuse this entity verbatim as the terminal `error` event payload. A6.2d5c will then
prove vocabulary closure. Saga chapter events remain deferred until PLAN item 10 freezes their
state machine; A6.3b shared entities and A6.3c commands remain separate later slices.

---

## Architecture migration / A6.2d5b — error event

**Status:** done, 2026-08-23 · **Protocol checks:** 610 · **Host tests:** 871 ·
**Dependencies:** standard library only · **User-visible changes:** none

The terminal `error` event now wraps the A6.3a error entity without copying its fields or policy.
Its JSON Schema contains a relative reference to `schemas/entities/error.json`; the Go event
decoder calls the same entity validator. The event envelope remains the only source of session,
turn, sequence, and time context.

### TDD record

**Red:** the event schema, golden envelope, shared-entity equality proof, all-code matrix, malformed
entity matrix, and additive-field test were added first. `go test ./protocol` failed only because
`EventError` was undefined.

**Green:** the event constant and one validator branch now exist. Every one of the 28 shared codes
decodes through an event; malformed code, message, retry delay, or remedy fails through the shared
validator rather than an event-specific copy.

**Refactor:** the golden event's `data` bytes are asserted equal to the standalone golden entity,
and the event schema is asserted to have only dialect, id, title, and `$ref`. This makes duplication
a test failure at both the schema and fixture layers.

### Verification

```sh
go test ./protocol -count=1
go test -race ./protocol -count=1
go vet ./protocol
go test ./internal/arch -count=1
go list -deps -f '{{if and (not .Standard) (ne .ImportPath "github.com/onembyte/kolkrabbi/protocol")}}{{.ImportPath}}{{end}}' ./protocol
make check
```

The dependency filter printed nothing. The complete gate passed with 871 tests, five compile
targets, zero lint issues, a 6.34 MB binary, 4.9 ms cold-start p50, one root dependency, 110 site
checks, 13 mode/update-surface checks, 56 installer checks, 24 release checks, 41 release-workflow
checks, and 30 release-verifier checks. The known sandbox-only Go module-cache stat warning did not
affect the successful budget or full-gate exit.

### Next checkpoint

A6.2d5c now proves the shipped event vocabulary is closed: every public event constant must own
exactly one event schema and exactly one golden envelope, with no orphan contract files. Saga
chapter lifecycle stays outside that proof until its still-open subsystem freezes the events.

---

## Architecture migration / A6.2d5c — event vocabulary closure

**Status:** done, 2026-08-23 · **Protocol checks:** 635 · **Host tests:** 896 ·
**Dependencies:** standard library only · **User-visible changes:** none

Protocol version 0 now publishes an ordered catalog of its 23 shipped event types, and one
conformance test proves that catalog is closed across every representation. The test parses
`events.go` with Go's standard-library AST, discovers all exported `Event…` constants, and compares
their wire literals to the catalog, schema filenames, canonical schema IDs, golden filenames, and
the types decoded from those goldens.

### TDD record

**Red:** the AST/filesystem/schema/golden closure test and unknown-event compatibility proof were
added first. `go test ./protocol` failed only because `KnownEventTypes` did not exist.

**Green:** `KnownEventTypes` now returns the 23 events in architectural order and protects its
internal catalog with a defensive copy. All six representations agree exactly; no orphan or missing
event contract exists.

**Refactor:** closure does not weaken forward compatibility. The catalog enumerates what this
binding ships, while a syntactically valid future event still decodes and retains its data. Saga
chapter constants remain absent rather than being published before their state machine is frozen.

### Verification

```sh
go test ./protocol -count=1
go test -race ./protocol -count=1
go vet ./protocol
go test ./internal/arch -count=1
go list -deps -f '{{if and (not .Standard) (ne .ImportPath "github.com/onembyte/kolkrabbi/protocol")}}{{.ImportPath}}{{end}}' ./protocol
make check
```

The dependency filter printed nothing. The complete gate passed with 896 tests, five compile
targets, zero lint issues, a 6.34 MB binary, 4.9 ms cold-start p50, one root dependency, 110 site
checks, 13 mode/update-surface checks, 56 installer checks, 24 release checks, 41 release-workflow
checks, and 30 release-verifier checks. The familiar sandbox-only Go module-cache stat warning was
non-fatal; every gate exited zero.

### Next checkpoint

A6.2 now has one intentionally unresolved event family: A6.2d2 saga chapters. That remains gated on
PLAN item 10's state machine. Work can continue independently with A6.3b by freezing only the
shared entities whose owners are already stable, leaving chapter and span identities deferred.

---

## Architecture migration / A6.3b1 — usage entity

**Status:** done, 2026-08-23 · **Protocol checks:** 636 · **Host tests:** 897 ·
**Dependencies:** standard library only · **User-visible changes:** none

The previously frozen `usage.reported` row is now a shared entity rather than an event-private
shape. `schemas/entities/usage.json` owns the 19 fields, `Usage` is the one Go struct, and
`UsageReportedData` is an alias. The event schema references the entity and the event decoder calls
the entity validator.

### TDD record

**Red:** the entity schema, compact entity golden, schema-reference assertion, typed entity test,
alias identity proof, and byte-equality check were added first. `go test ./protocol` failed only
because `Usage` and `validateUsageEntity` did not exist.

**Green:** usage vocabularies, struct, and validation moved intact into `protocol/entity.go`.
Existing event tests still cover every required/optional field, unknown versus zero measurement,
cost provenance invariant, and additive unknown field through the shared validator.

**Refactor:** `usage.reported` now has a four-key schema whose only payload definition is a relative
reference to the entity. The entity golden is byte-identical to the event golden's data. The first
full gate found one redundant test type annotation through staticcheck; the alias proof was replaced
with a stronger runtime type-identity assertion, then the complete gate was rerun successfully.

### Verification

```sh
go test ./protocol -count=1
go test -race ./protocol -count=1
go vet ./protocol
go test ./internal/arch -count=1
go list -deps -f '{{if and (not .Standard) (ne .ImportPath "github.com/onembyte/kolkrabbi/protocol")}}{{.ImportPath}}{{end}}' ./protocol
make lint
make check
```

The final dependency filter printed nothing. The complete rerun passed with 897 tests, five compile
targets, zero lint issues, a 6.34 MB binary, 4.7 ms cold-start p50, one root dependency, 110 site
checks, 13 mode/update-surface checks, 56 installer checks, 24 release checks, 41 release-workflow
checks, and 30 release-verifier checks. The known sandbox-only module-cache warning remained
non-fatal.

### Next checkpoint

A6.3b2 applies the same no-duplication pattern to the already-frozen `score.recorded` evaluation.
Session, model, permission, chapter, and span entities remain correctly deferred to their owners.

---

## Architecture migration / A6.3b2 — score entity

**Status:** done, 2026-08-23 · **Protocol checks:** 637 · **Host tests:** 898 ·
**Dependencies:** standard library only · **User-visible changes:** none

The typed `score.recorded` evaluation is now a shared entity. `schemas/entities/score.json` owns the
nine fields and five conditional clauses, `Score` is the one public struct, and
`ScoreRecordedData` is an alias. Event schema and decoder both reuse the entity contract.

### TDD record

**Red:** the entity schema, compact entity golden, event-reference assertion, typed entity test,
alias identity proof, and byte-equality check landed first. `go test ./protocol` failed only because
`Score` and `validateScoreEntity` did not exist.

**Green:** score vocabularies, struct, and validation moved intact into `protocol/entity.go`.
Existing event tests still cover canonical session/turn targets, opaque spans, all four native JSON
value types, human/judge/implicit provenance, judge-model ownership, optional explanation, and
additive unknown fields through the shared validator.

**Refactor:** `score.recorded` now defines no entity fields; its four-key schema references
`entities/score.json`. The entity golden is byte-identical to event data, and `json.RawMessage`
continues to retain the decoded primitive without normalization.

### Verification

```sh
go test ./protocol -count=1
go test -race ./protocol -count=1
go vet ./protocol
go test ./internal/arch -count=1
make lint
go list -deps -f '{{if and (not .Standard) (ne .ImportPath "github.com/onembyte/kolkrabbi/protocol")}}{{.ImportPath}}{{end}}' ./protocol
make check
```

The dependency filter printed nothing. The complete gate passed with 898 tests, five compile
targets, zero lint issues, a 6.34 MB binary, 4.9 ms cold-start p50, one root dependency, 110 site
checks, 13 mode/update-surface checks, 56 installer checks, 24 release checks, 41 release-workflow
checks, and 30 release-verifier checks. The known sandbox-only module-cache warning remained
non-fatal.

### Next checkpoint

The two owner-stable shared entities are complete. A6.3b3-b6 remain dependency-gated rather than
guessed. The next independent A6 work is A6.3c command bodies whose target/event contracts are
already stable: turn creation/cancellation and permission resolution can be split and frozen one at
a time, while session fork/list remains deferred with the session entity.

---

## Architecture migration / A6.3c1 — permission resolve command

**Status:** done, 2026-08-23 · **Protocol checks:** 651 · **Host tests:** 912 ·
**Dependencies:** standard library only · **User-visible changes:** none

The first client-to-server command is now frozen. `permission.resolve` carries one non-empty opaque
pending request ID and one of the existing `allow`, `allow_session`, or `deny` decisions. It does
not accept a resolution reason: timeout and policy explanations are server-owned facts emitted on
the later `permission.resolved` event.

### TDD record

**Red:** command schema, compact golden body, typed round trip, all-decision matrix, malformed-field
matrix, forbidden-field schema checks, and additive-field validation landed first. The protocol
tests failed only because the command constant, type, binding, and validator did not exist.

**Green:** `protocol/command.go` now defines the command vocabulary and the two-field public
binding, reusing `PermissionDecision` rather than copying its enum. Missing, null, empty, wrongly
typed, and unknown correlation/decision values fail closed.

**Refactor:** the command remains transport-neutral. It does not yet decide how an HTTP path or
stdio command frame carries the name, how already-resolved conflicts surface, or how A8 stores and
expires pending requests.

### Verification

```sh
go test ./protocol -count=1
go test -race ./protocol -count=1
go vet ./protocol
go test ./internal/arch -count=1
make lint
go list -deps -f '{{if and (not .Standard) (ne .ImportPath "github.com/onembyte/kolkrabbi/protocol")}}{{.ImportPath}}{{end}}' ./protocol
make check
```

The dependency filter printed nothing. The complete gate passed with 912 tests, five compile
targets, zero lint issues, a 6.34 MB binary, 5.1 ms cold-start p50, one root dependency, 110 site
checks, 13 mode/update-surface checks, 56 installer checks, 24 release checks, 41 release-workflow
checks, and 30 release-verifier checks. The sandbox-only module-cache warning remained non-fatal.

### Next checkpoint

A6.3c2 can freeze `turn.cancel` as one canonical turn ID. Like permission resolution, it is forced
by mobile/native bindings and does not require the still-deferred session entity or turn-creation
semantics.

---

## Architecture migration / A6.3c2 — turn cancel command

**Status:** done, 2026-08-23 · **Protocol checks:** 661 · **Host tests:** 922 ·
**Dependencies:** standard library only · **User-visible changes:** none

`turn.cancel` is now a transport-neutral command carrying one canonical `turn_id`. It gives HTTP,
stdio, desktop, and mobile callers the value boundary they need without leaking a Go context or
accepting a client-authored cancellation reason.

### TDD record

**Red:** command schema, golden body, typed round trip, canonical-ID matrix, forbidden-field checks,
and additive-field validation landed first. The protocol tests failed only because the command
constant, binding, and validator did not exist.

**Green:** the command now validates through the same canonical typed-ID primitive as event
envelopes. Missing, null, empty, numeric, lowercase, short, session-prefixed, and task-prefixed IDs
fail; the canonical turn golden succeeds.

**Refactor:** cancellation reason, live-turn lookup, idempotency/conflict behavior, HTTP routing,
and `context.CancelFunc` ownership remain server/runtime work. The public command does not guess any
of those decisions.

### Verification

```sh
go test ./protocol -count=1
go test -race ./protocol -count=1
go vet ./protocol
go test ./internal/arch -count=1
make lint
go list -deps -f '{{if and (not .Standard) (ne .ImportPath "github.com/onembyte/kolkrabbi/protocol")}}{{.ImportPath}}{{end}}' ./protocol
make check
```

The dependency filter printed nothing. The complete gate passed with 922 tests, five compile
targets, zero lint issues, a 6.34 MB binary, 4.8 ms cold-start p50, one root dependency, 110 site
checks, 13 mode/update-surface checks, 56 installer checks, 24 release checks, 41 release-workflow
checks, and 30 release-verifier checks. The sandbox-only module-cache warning remained non-fatal.

### Next checkpoint

The two dependency-free commands are complete. Before leaving A6.3c at its explicit A10 blockers,
one closure test should prove exported command constants, the shipped-command catalog, command
schemas, IDs, and goldens are the same set with no placeholder for deferred commands.

---

## Architecture migration / A6.3c5 — command vocabulary closure

**Status:** done, 2026-08-23 · **Protocol checks:** 664 · **Host tests:** 925 ·
**Dependencies:** standard library only · **User-visible changes:** none

Protocol version 0 now publishes an ordered catalog of the two commands it actually ships:
`turn.cancel` and `permission.resolve`. A standard-library AST and filesystem conformance test
proves the exported constants, catalog values, schema filenames, canonical schema IDs, golden
filenames, JSON-object shape, and command validators agree exactly.

### TDD record

**Red:** the closure test landed first and failed only because `KnownCommandTypes` did not exist.

**Green:** the public catalog now returns commands in architectural order through a defensive copy.
Both goldens validate, and no missing or orphan contract file exists.

**Refactor:** `turn.create`, `session.fork`, and `session.list` remain absent rather than being
published with guessed session semantics. Adding any exported `Command…` constant or contract file
without completing its entire cross-representation set now fails the closure test.

### Verification

```sh
go test ./protocol -count=1
go test -race ./protocol -count=1
go vet ./protocol
go test ./internal/arch -count=1
make lint
go list -deps -f '{{if and (not .Standard) (ne .ImportPath "github.com/onembyte/kolkrabbi/protocol")}}{{.ImportPath}}{{end}}' ./protocol
make check
```

The dependency filter printed nothing. The complete gate passed with 925 tests, five compile
targets, zero lint issues, a 6.34 MB binary, 5.0 ms cold-start p50, one root dependency, 110 site
checks, 13 mode/update-surface checks, 56 installer checks, 24 release checks, 41 release-workflow
checks, and 30 release-verifier checks. The sandbox-only module-cache warning remained non-fatal.

### Next checkpoint

A6.3 is now explicitly parked at real subsystem dependencies instead of vague TODOs. A6.4 transport
closure can proceed independently on framing rules and conformance streams using the shipped event
and command catalogs; OpenAPI endpoint completion must still omit deferred session/turn-create
surfaces until A10 settles them.

---

## Architecture migration / A6.4a — single-event framing

**Status:** done, 2026-08-23 · **Protocol checks:** 668 · **Host tests:** 929 ·
**Dependencies:** standard library only · **User-visible changes:** none

`spec/stdio.md` now freezes exact event bytes for NDJSON and SSE. NDJSON is the validated compact
envelope plus one LF. SSE is decimal `id`, exact wire `event`, and one `data` line whose bytes equal
the NDJSON line after removing only its LF, followed by one blank line. Heartbeat is exactly the
non-event comment `: ping\n\n`.

### TDD record

**Red:** byte-exact NDJSON/SSE identity, Unicode/escaped-newline physical-line behavior, invalid
envelope rejection, heartbeat exactness, and heartbeat storage isolation tests landed first. They
failed only because the three framing functions did not exist.

**Green:** `EncodeNDJSON` and `EncodeSSE` both wrap the existing validated `Encode`; there is no
second JSON serializer. `EncodeSSE` derives its decimal ID and event name from the same envelope.
`SSEHeartbeat` returns fresh bytes on each call.

**Refactor:** one test initially assumed the existing message-delta golden used sequence 1; it
actually uses 412. Correcting the expected fixture value demonstrated that the encoder correctly
uses the envelope rather than a constant. All focused gates were rerun after that test correction.

### Verification

```sh
go test ./protocol -count=1
go test -race ./protocol -count=1
go vet ./protocol
go test ./internal/arch -count=1
make lint
go list -deps -f '{{if and (not .Standard) (ne .ImportPath "github.com/onembyte/kolkrabbi/protocol")}}{{.ImportPath}}{{end}}' ./protocol
make check
```

The dependency filter printed nothing. The complete gate passed with 929 tests, five compile
targets, zero lint issues, a 6.34 MB binary, 5.0 ms cold-start p50, one root dependency, 110 site
checks, 13 mode/update-surface checks, 56 installer checks, 24 release checks, 41 release-workflow
checks, and 30 release-verifier checks. The sandbox-only module-cache warning remained non-fatal.

### Next checkpoint

A6.4b can now define a bounded streaming decoder and multi-event fixtures against this fixed
grammar. It must handle NDJSON and Kolkrabbi's SSE blocks without silently accepting mismatched SSE
`id`/`event` metadata or unbounded lines.

---

## Architecture migration / A6.4b1 — bounded decoder grammar

**Status:** done, 2026-08-23 · **Protocol checks:** 700 · **Host tests:** 961 ·
**Dependencies:** standard library only · **User-visible changes:** none

The public protocol reader now decodes exact NDJSON or Kolkrabbi SSE through a callback without
collecting a stream. Envelope JSON is capped at 1 MiB in both transports. Complete LF termination,
SSE field order, canonical ID spelling, ID/sequence equality, event/type equality, and the exact
heartbeat block are checked before delivery.

### TDD record

**Red:** the normative reader rules and 32 focused checks landed first. The focused build failed
only on the absent `StreamFormat`, stream constants, size limit, stable overflow error, and
`DecodeStream` API.

**Green:** a small `bufio.Reader.ReadSlice` loop now accumulates only up to an explicit caller-owned
line bound, avoiding both Scanner's implicit 64 KiB ceiling and unbounded `ReadString` behavior.
NDJSON and SSE share the existing validated `Decode`; SSE comments are ignored only when they are
the exact heartbeat block.

**Refactor:** the callback-stop test deliberately asserts one delivery and original error identity,
not unread bytes in the underlying reader: a conforming buffered reader may prefetch while still
performing no later parse or callback. The 1 MiB limit was tested at the exact byte boundary and one
byte beyond in both transports.

### Verification

```sh
go test ./protocol -run 'TestDecode(NDJSON|SSE|Stream)' -count=1
go test ./protocol -count=1
go test -race ./protocol -count=1
go vet ./protocol
go test ./internal/arch -count=1
make lint
go list -deps -f '{{if and (not .Standard) (ne .ImportPath "github.com/onembyte/kolkrabbi/protocol")}}{{.ImportPath}}{{end}}' ./protocol
make check
```

The dependency filter printed nothing. The complete gate passed with 961 tests, five compile
targets, zero lint issues, a 6.34 MB binary, 4.7 ms cold-start p50, one root dependency, 110 site
checks, 13 mode/update-surface checks, 56 installer checks, 24 release checks, 41 release-workflow
checks, and 30 release-verifier checks. The sandbox-only module-cache warning remained non-fatal.

### Next checkpoint

A6.4b2 remains responsible for canonical whole-turn fixtures and cross-format fixture conformance.
The separately requested user-facing checkpoint now takes priority: make `kolk update` narrate its
current-version/check/update result and make the installer detect and upgrade an older installation.

---

## Update UX / U0.2e — narrated update progress

**Status:** done, 2026-08-23 · **Host tests:** 1,156 · **Dependencies:** unchanged ·
**User-visible changes:** `kolk update` and `/update` now narrate version checks

Both update surfaces print the running build version and the latest-release check before invoking
the existing updater. Equal versions say Kolk is up to date; a newer local build names both values;
successful replacement names the current-to-latest transition and installed path. Only an active
session asks for a restart.

### TDD record

**Red:** exact output and ordering assertions landed first. They failed at compile time only because
the app had no injectable current-version seam.

**Green:** `newApp` now reads the existing stamped `buildinfo` through one tiny function seam.
`applyUpdate` writes the two progress lines before calling the updater, while final rendering remains
shared by top-level and slash commands.

**Refactor:** the unchanged renderer distinguishes an equal latest release from a deliberately newer
local stable build, avoiding the false claim that an older release number is the running version.
No discovery, comparison, artifact, checksum, archive, or executable-replacement code changed.

### Verification

```sh
go test ./internal/cli -run 'Test(TopLevelUpdate|SlashUpdate)' -count=1
go test ./internal/cli -count=1
go test -race ./internal/cli -run 'Test(TopLevelUpdate|SlashUpdate)' -count=1
go vet ./internal/cli
go test ./internal/arch -count=1
make lint
make check
```

The focused test initially needed an unrestricted rerun solely because the managed sandbox refused
the existing local `httptest` listener. Assertions were green outside that network sandbox. The
complete gate passed with 1,156 enumerated tests, five compile targets, zero lint issues, a 6.34 MB
binary, 4.9 ms cold-start p50, one root dependency, 110 site checks, 13 mode/update-surface checks,
56 installer checks, 24 release checks, 41 release-workflow checks, and 30 release-verifier checks.

### Next checkpoint

T0.4b2 adds existing-version awareness to the website installer through its offline black-box
matrix. Explicit `KOLK_VERSION` remains a force/pinning path; only ordinary latest installation may
skip or avoid a downgrade.

---

## Installer / T0.4b2 — existing-install version awareness

**Status:** done, 2026-08-23 · **Installer checks:** 72 · **Host tests:** 1,156 ·
**Dependencies:** unchanged · **User-visible changes:** idempotent install/upgrade reporting

The website installer now asks an existing executable target for `kolk version` after resolving the
latest release and destination. An ordinary install upgrades older versions, returns before asset
downloads when equal, and refuses to replace a newer stable build. Explicit `KOLK_VERSION` still
forces the requested verified install.

### TDD record

**Red:** sixteen black-box assertions landed first across older, equal, newer, differing component
width, and explicit-pinning cases. The previous installer failed eight: it always downloaded and
replaced and had no version-aware output.

**Green:** stable installed identities are parsed from the existing keyless `kolk version` command.
A Bash-3.2-compatible comparator compares decimal component length and then equal-width digits, so
it neither overflows shell integers nor orders `0.10.0` below `0.9.10`. Equal/newer early returns
reuse one PATH guidance function; older versions continue through the existing checksum, archive,
and atomic replacement path.

**Refactor:** unreadable, malformed, non-stable, or failing existing executables do not become trust
signals and therefore cannot suppress a verified install. Pinned installs deliberately bypass the
skip/no-downgrade branch, retaining their reproducible exact-version meaning.

### Verification

```sh
bash -n site/install.sh
shellcheck site/install.sh scripts/test-installer.sh
./scripts/test-installer.sh
./scripts/test-site.sh
./scripts/test-v01-surface.sh
./scripts/test-release.sh
./scripts/test-release-workflow.sh
./scripts/test-release-verifier.sh
git diff --check -- site/install.sh scripts/test-installer.sh
make check
```

The complete gate passed with 1,156 enumerated tests, five compile targets, zero lint issues, a
6.34 MB binary, 4.9 ms cold-start p50, one root dependency, 110 site checks, 13 mode/update-surface
checks, 72 installer checks, 24 release checks, 41 release-workflow checks, and 30 release-verifier
checks. Bash syntax and ShellCheck were clean.

### Next checkpoint

Resume A6.4b2 with canonical whole-turn NDJSON/SSE fixture pairs and decoder conformance. Keep the
fixture slice independent of the future event bus, daemon, and HTTP server.

---

## Architecture migration / A6.4b2a — owner-stable turn streams

**Status:** done, 2026-08-23 · **Protocol checks:** 707 · **Host tests:** 1,163 ·
**Dependencies:** standard library only · **User-visible changes:** none

The language-neutral conformance suite now carries exact NDJSON/SSE twins for a simple code turn, a
denied Kolkrabbi-owned tool, and one parent/child agent fanout. Every stream is a contiguous
session-log sequence with monotonic timestamps, canonical transport bytes, one usage row per model
attempt, and an explicit final turn event.

### TDD record

**Red:** inventory, cross-format equality, canonical byte regeneration, lifecycle ordering,
permission correlation, agent turn scoping, and streamed-delta/final-message assertions landed
first. All three tests failed only because `spec/testdata/streams/` did not exist.

**Green:** three `.ndjson` sources and three exact `.sse` twins satisfy both strict decoders. Code
deltas concatenate to the authoritative completed message. The denied tool correlates request,
permission decision, and unsuccessful finish without a false start. Agent child lifecycle and usage
use the child turn; parent orchestration and final accounting return to the parent.

**Refactor:** canonical regeneration caught `.010Z`, which RFC3339Nano correctly renders as `.01Z`,
and strict SSE decoding caught one missing final blank-line LF. The fixtures were corrected rather
than weakening either rule. `saga-chapter` and `resume-after-drop` remain absent at explicit event
state and cursor/replay blockers.

### Verification

```sh
go test ./protocol -run 'Test(WholeTurn|CodeTurnFixture|PermissionDeniedFixture|AgentFanoutFixture)' -count=1
go test ./protocol -count=1
go test -race ./protocol -count=1
go vet ./protocol
go test ./internal/arch -count=1
make lint
go list -deps -f '{{if and (not .Standard) (ne .ImportPath "github.com/onembyte/kolkrabbi/protocol")}}{{.ImportPath}}{{end}}' ./protocol
git diff --check -- spec/testdata/streams protocol/stream_fixture_test.go
make check
```

The dependency filter printed nothing. The post-documentation complete gate passed with 1,163
tests, five compile targets, zero lint issues, a 6.34 MB binary, 5.0 ms cold-start p50, one root
dependency, 110 site
checks, 13 mode/update-surface checks, 72 installer checks, 24 release checks, 41 release-workflow
checks, and 30 release-verifier checks.

### Next checkpoint

A6.4c may now define only the OpenAPI endpoints supported by already-shipped commands and entities.
Session listing/detail and turn creation remain excluded until A10 owns their session format and
request semantics.

---

## Architecture migration / A6.4c — minimal OpenAPI shape

**Status:** done, 2026-08-23 · **Protocol checks:** 710 · **Host tests:** 1,166 ·
**Dependencies:** standard library only · **User-visible changes:** none

The first OpenAPI 3.1 contract publishes only the three routes whose input and output ownership is
already stable: hello, turn cancellation, and permission resolution. It uses JSON syntax, which is
valid YAML 1.2, so the standard-library-only protocol suite can parse the document without adding a
YAML dependency.

### TDD record

**Red:** exact path/method inventory, auth inheritance, response reuse, schema derivation,
command-catalog closure, deferred-path exclusion, and external-reference checks landed first. All
three focused tests failed only because `spec/kolk.openapi.yaml` did not exist.

**Green:** hello references the shipped payload and explicitly opts out of the global HTTP bearer
scheme. Cancellation derives its one canonical path ID from `turn.cancel` and has no duplicate JSON
body. Permission resolution derives its opaque path ID and decision-only body from
`permission.resolve`. Both mutations return an empty 204 and route every other response through the
shared safe error entity.

**Refactor:** the architecture wording now makes the hello exception consistent and distinguishes
the future target surface from each authoritative owner-stable cut. Session creation/list/detail,
SSE replay, models, stats, dashboard, and every secret-management path remain absent rather than
guessing contracts owned by later migration steps.

### Verification

```sh
go test ./protocol -run 'TestOpenAPI' -count=1
go test ./protocol -count=1
go test -race ./protocol -count=1
go vet ./protocol
go test ./internal/arch -count=1
make lint
go list -deps -f '{{if and (not .Standard) (ne .ImportPath "github.com/onembyte/kolkrabbi/protocol")}}{{.ImportPath}}{{end}}' ./protocol
git diff --check -- CHECKPOINTS.md docs/plan/02-architecture.md protocol/openapi_test.go spec/kolk.openapi.yaml spec/CHANGELOG.md
make check
```

The dependency filter printed nothing. The complete unrestricted gate passed with 1,166 tests,
five compile targets, zero lint issues, a 6.34 MB binary, 4.8 ms cold-start p50, one root
dependency, 110 site checks, 13 mode/update-surface checks, 72 installer checks, 24 release checks,
41 release-workflow checks, and 30 release-verifier checks.

### Next checkpoint

A6.4d adds the spec-change changelog guard and a whole-contract inventory, then runs the complete
A6 closure gate. It must not pull forward the dependency-blocked saga, session, replay, or server
work.

---

## Architecture migration / A6.4d — spec guard and owner-stable transport closure

**Status:** done, 2026-08-23 · **Protocol checks:** 711 · **Host tests:** 1,167 ·
**Spec-guard checks:** 29 · **Dependencies:** standard library only · **User-visible changes:** none

The owner-stable transport cut now has an exhaustive recursive `spec/` inventory and a committed
tree-to-tree changelog guard. A path-filtered read-only workflow compares the GitHub event base to
the checked-out head with full history, while ordinary CI and `make check` independently exercise
the guard implementation and its offline black-box matrix.

### TDD record

**Red:** the contract inventory and sixteen enforcement/workflow assertions landed first. The
inventory passed against the already-closed contract tree; all sixteen guard assertions failed
because no guard script, named Make target, CI step, or spec workflow existed.

**Green:** the Git guard validates explicit base/head treeish values, reads only committed trees,
requires a blob at `spec/CHANGELOG.md`, and distinguishes no contract change, documented change,
undocumented change, and invalid comparison failures. Its matrix covers modification, addition,
deletion, changelog-only changes, a missing changelog, an invalid base, and ignored dirty worktree
noise. The workflow uses pinned checkout/setup actions, read-only contents permission, full history,
and event-specific base selection including the empty tree for a repository's first push.

**Refactor:** ShellCheck caught one intentional literal containing GitHub environment-variable
syntax in the workflow test; the assertion now constructs the dollar sign explicitly with no
suppression. The recursive inventory derives events, commands, and stream pairs from their existing
catalogs and keeps only the currently owner-stable entities and foreign fixtures explicit.

### Verification

```sh
go test ./protocol -run 'Test(SpecContractInventoryIsClosed|OpenAPI|EventVocabulary|CommandVocabulary|WholeTurn)' -count=1
bash scripts/test-spec-change.sh
bash -n scripts/check-spec-change.sh scripts/test-spec-change.sh
shellcheck scripts/check-spec-change.sh scripts/test-spec-change.sh
make spec
go test -race ./protocol -count=1
go vet ./protocol
go test ./internal/arch -count=1
git diff --check -- .github/workflows/ci.yml .github/workflows/spec.yml CHECKPOINTS.md Makefile protocol/contract_inventory_test.go scripts/check-spec-change.sh scripts/test-spec-change.sh
make check
```

The complete unrestricted gate passed with 1,167 tests, five compile targets, zero lint issues, a
6.34 MB binary, 4.8 ms cold-start p50, one root dependency, 110 site checks, 13
mode/update-surface checks, 72 installer checks, 29 spec-guard checks, 24 release checks, 41
release-workflow checks, and 30 release-verifier checks.

### Next checkpoint

The A6.4 transport cut is closed. A6 remains open only for explicitly dependency-gated additions;
the next migration step is A7's internal event bus and byte-identical plain renderer, without
pulling forward A8 permissions, A10 session migration, or A11 serving surfaces.

---

## Release candidate / R1.1 — v1.1.0 installer-upgrade cut

**Status:** done, 2026-08-23 · **Requested label:** `v1.1` · **Release:** `v1.1.0` ·
**Release commit:** `638d12f` · **Workflow:** `32684499294` · **Host tests:** 1,167 ·
**Snapshot checks:** 21

The requested two-component label is normalized to the repository's mandatory three-part SemVer
tag. The binary has no independent hardcoded product version: GoReleaser stamps the immutable tag,
while protocol version remains `0`. Current surfaces now use the v1.1 release line without
rewriting historical v0.1 records.

### TDD record

**Red:** site and release-contract assertions changed first. The site matrix failed exactly because
the live badge still named v0.1, and the release matrix failed exactly because the snapshot identity
still used `0.1.0-dev`. The v1.1.0 installer, workflow, tag, and verifier fixture changes were
already green against their version-independent implementations.

**Green:** the website badge now names v1.1, untagged rehearsals stamp `1.1.0-dev.<commit>`, and
user-facing invalid-tag/version examples show v1.1.0. The installer matrix explicitly upgrades a
v0.1.0 binary to v1.1.0, skips downloads for an equal version, and leaves a v2.0.0 binary untouched.

**Refactor:** target release fixtures use named older/newer variables instead of repeating version
literals. Historical plan, protocol, and v0.1 release evidence remain unchanged.

### Pre-publication verification

```sh
./scripts/test-site.sh
./scripts/test-installer.sh
./scripts/test-release.sh
./scripts/test-release-workflow.sh
./scripts/test-release-verifier.sh
./scripts/check-release-tag.sh v1.1.0
GOCACHE=/private/tmp/kolkrabbi-go-cache \
  KOLK_GORELEASER_BIN=/private/tmp/kolk-goreleaser.2QHQK8/goreleaser \
  ./scripts/test-release-snapshot.sh
make check
```

The pinned GoReleaser v2.17.1 archive matched its official SHA-256 manifest. The snapshot produced
four `1.1.0-dev.8aa5533` archives and passed 21 archive, checksum, and host-identity checks. The
complete unrestricted gate passed with 1,167 tests, five compile targets, zero lint issues, a 6.34
MB binary, 4.4 ms cold-start p50, one root dependency, 110 site checks, 13 mode-surface checks, 72
installer checks, 29 spec-guard checks, 24 release checks, 41 workflow checks, and 30 verifier
checks.

### Publication and live verification

Candidate commit `638d12f` passed ordinary branch CI run `32684376303` before the annotated tag was
created. Tag `v1.1.0` peels to the exact 40-character candidate commit and release workflow run
`32684499294` completed both jobs successfully: the verify job reran the full repository gate and
four-archive rehearsal; the publish job keyless-signed the checksum manifest and then ran the
independent public verifier.

The public release is neither draft nor prerelease and contains exactly six assets: four versioned
Darwin/Linux amd64/arm64 archives, `checksums.txt`, and `checksums.txt.sigstore.json`. GitHub's
`/releases/latest` redirect resolves to `/releases/tag/v1.1.0`. The deployed installer SHA-256
`4016316b2025f2bf57365738c79d6fd9cce91d3a1e2f6816f52ebdcd0f05b740` is byte-identical to the
reviewed source.

The live installer was then exercised in an isolated temporary destination, not against the
owner's normal PATH:

```text
Downloading kolk v0.1.0 for darwin_arm64...
Installed kolk v0.1.0 to <temporary>/bin/kolk

Current version: 0.1.0
Updating kolk 0.1.0 → 1.1.0
Downloading kolk v1.1.0 for darwin_arm64...
Updated kolk 0.1.0 → 1.1.0 at <temporary>/bin/kolk
```

The upgraded executable reports `kolk 1.1.0`, commit
`638d12fd4d473ca75da0f0afa60481574d12fe71`, Darwin/arm64. A second installer run reports
`Kolk is up to date (1.1.0)`, and the shipped binary's own update command reports:

```text
Current version: 1.1.0
Checking for updates to latest version...
Kolk is up to date (1.1.0)
```

### Next checkpoint

R1.1 is closed and ready for the owner's real PATH test. Resume the dependency-ready A7 event-bus
migration one reversible TDD slice at a time; the still-open T0.5 clean-machine rehearsal remains a
separate environment proof.

---

## Architecture migration / A7.1 — bounded in-memory event journal

**Status:** done, 2026-08-24 · **Tests:** 1,175 · **Platforms:** 5 · **Lint:** 0 ·
**Binary:** 6.34 MB · **Cold start:** 4.6 ms p50

This leaf introduces the L2 `internal/bus` hinge without connecting it to the legacy engine or
changing one terminal byte. One journal owns one canonical protocol session, assigns contiguous
positive envelope sequences and nondecreasing UTC timestamps, validates complete envelopes through
the public protocol binding, and retains a count/byte-bounded replay window. `Subscribe(afterSeq)`
atomically returns the retained snapshot after a Last-Event-ID-style cursor and attaches a bounded
live channel; a full channel disconnects only that reader and leaves replay recovery available.

### TDD record

**Red:** `internal/bus/bus_test.go` was added before the package implementation. The focused test
failed at compile time only on the deliberately absent `Options`, `Bus`, `Event`, `Subscription`,
and cursor/backpressure errors. The first green attempt then exposed one test fixture with a
25-character rather than canonical 26-character ULID body; the fixture was corrected without
weakening runtime ID validation.

**Green:** `bus.go` now serializes concurrent publication under one mutex, computes retention from
the exact LF-terminated NDJSON frame size, rejects an individually unreplayable event before taking
its sequence, and snapshots replay while registering live delivery under the same lock. Count and
byte eviction, expired/ahead cursors, slow-reader isolation and resume, invalid clocks/payloads,
idempotent close, and concurrent ordering pass offline.

**Refactor:** payload bytes are cloned on input, retention, subscriber fan-out, replay access, and
the returned published envelope. The journal owns no goroutine, and `internal/arch` now registers it
at L2 with imports limited to the L0 typed-ID primitive and L1 protocol contract.

### Verification

```sh
GOCACHE=/private/tmp/kolkrabbi-go-cache go test ./internal/bus
GOCACHE=/private/tmp/kolkrabbi-go-cache go test -race ./internal/bus
GOCACHE=/private/tmp/kolkrabbi-go-cache go test ./internal/arch
GOCACHE=/private/tmp/kolkrabbi-go-cache go vet ./internal/bus
GOCACHE=/private/tmp/kolkrabbi-go-cache \
  GOLANGCI_LINT_CACHE=/private/tmp/kolkrabbi-lint-cache \
  golangci-lint run ./internal/bus/... ./internal/arch/...
GOCACHE=/private/tmp/kolkrabbi-go-cache \
  GOLANGCI_LINT_CACHE=/private/tmp/kolkrabbi-lint-cache make check
```

The full gate passed with 1,175 tests, Darwin/Linux amd64/arm64 plus advisory Windows/amd64,
zero lint issues, one root dependency, 110 site checks, 13 mode/update-surface checks, 72 installer
checks, 29 spec-guard checks, 24 release checks, 41 release-workflow checks, and 30 release-verifier
checks. The binary and startup budgets remain unchanged at 6.34 MB and 4.6 ms p50.

### Next checkpoint

A7.2 must implement the security plan's `bus.Publish` scrub chokepoint before the journal gains a
spill file or any engine, renderer, or transport consumer. The current package is an isolated,
in-memory seam and therefore creates no new persisted or user-visible secret surface.

---

## Terminal hotfix / U0.3c — Apple Terminal-compatible octopus

**Status:** published, 2026-08-24 · **Release:** `v1.1.1` · **Commit:** `0f0c87e` ·
**Workflow:** `32686977213` · **Tests:** 1,222 · **Snapshot checks:** 21 · **Platforms:** 5

The reported terminal captured every `🐙 thinking…` frame instead of replacing one activity
region. The renderer was emitting SCO `CSI s/u` cursor save/restore sequences, which Apple Terminal
may ignore. Because the engine writes `assistant ` before starting activity, clearing and repainting
the entire line would also destroy valid transcript output. The narrow fix uses the older, broadly
supported DEC save/restore pair and keeps erase-to-end cleanup scoped after that prefix.

### TDD record

**Red:** a compatibility model that deliberately ignores `CSI s/u` reproduced the screenshot: two
frames accumulated after `assistant ` and cleanup could not return the line to the prefix. Exact
byte assertions also failed while the renderer still emitted the unsupported pair.

**Green:** the renderer now emits DEC `ESC 7` / `ESC 8`. Two frames followed by an idempotent stop
leave exactly `assistant ` under Apple Terminal-compatible semantics. Fast replies, cancellation,
TTY gating, no-color output, and the engine-owned activity lifecycle retain their prior behavior.

**Release-version red/green:** candidate assertions were moved to `1.1.1` first. The release matrix
failed only on the old `1.1.0-dev` snapshot identity and the site matrix failed only on the old
badge. The production candidate and badge then moved to `1.1.1`; the installer matrix independently
proves a checksum-verified `1.1.0 → 1.1.1` replacement and an equal-version no-download result.

### Pre-publication verification

```sh
GOCACHE=/private/tmp/kolkrabbi-go-cache \
  go test ./internal/cli -run 'Test(Octopus|AttachInteractiveActivity)' -count=1
GOCACHE=/private/tmp/kolkrabbi-go-cache \
  go test -race ./internal/cli -run 'Test(Octopus|AttachInteractiveActivity)' -count=1
./scripts/test-release.sh
./scripts/test-site.sh
./scripts/test-installer.sh
./scripts/test-release-verifier.sh
./scripts/check-release-tag.sh v1.1.1
GOCACHE=/private/tmp/kolkrabbi-go-cache \
  GOLANGCI_LINT_CACHE=/private/tmp/kolkrabbi-lint-cache make check
GOCACHE=/private/tmp/kolkrabbi-go-cache \
  KOLK_GORELEASER_BIN=/private/tmp/kolk-goreleaser.2QHQK8/goreleaser \
  ./scripts/test-release-snapshot.sh
```

The complete gate passed with 1,222 tests, five compile targets, zero lint issues, one root
dependency, a 6.11 MB binary, 4.6 ms cold-start p50, 110 site checks, 13 mode/update-surface checks,
72 installer checks, 29 spec-guard checks, 24 release checks, 41 release-workflow checks, and 30
release-verifier checks. GoReleaser v2.17.1 produced exactly four
`1.1.1-dev.ab345b8` Darwin/Linux amd64/arm64 archives; all 21 archive, checksum, and host-identity
checks passed.

### Publication and live verification

Candidate commit `0f0c87e` passed ordinary branch CI run `32686840649` before the annotated tag was
created. Tag `v1.1.1` peels to exact commit
`0f0c87e7e77f04d729dd6ce60bd17a99bbb4ef83`; release workflow `32686977213` reran the complete gate,
rehearsed all four archives, keyless-signed the checksum manifest, published the release, and passed
the independent public verifier.

The release is neither draft nor prerelease and contains exactly six assets: the four versioned
Darwin/Linux amd64/arm64 archives, `checksums.txt`, and `checksums.txt.sigstore.json`. A live public
test installed `v1.1.0` into an isolated temporary directory and exercised the binary's own updater:

```text
Current version: 1.1.0
Checking for updates to latest version...
Kolk updated successfully (1.1.0 → 1.1.1)
kolk 1.1.1 (0f0c87e7e77f04d729dd6ce60bd17a99bbb4ef83, 2026-08-24T03:38:08Z) go1.25.0 darwin/arm64
```

A second update reported `Kolk is up to date (1.1.1)`. The exact unpinned public installer URL was
also run into a separate isolated directory and discovered, downloaded, checksum-verified, and
installed `v1.1.1` directly.

### Next checkpoint

Start U0.4 as separate terminal checkpoints: first the transcript/composer boundary, then recent
and prefix-filtered slash commands, and finally the visible status surface. The persistent UI was
intentionally not mixed into this cursor hotfix.

---

## Terminal UI / U0.4a — pure persistent-screen model

**Status:** done, 2026-08-24 · **Tests:** 1,227 · **Platforms:** 5 · **Dependencies:** 1 ·
**Binary:** 6.11 MB · **Cold start:** 4.4 ms p50

This leaf creates a dependency-free L6 screen model before terminal I/O exists. Transcript output,
ephemeral activity, compact status, and the exact input draft are independent regions. A bounded
view gives transcript rows up first and preserves the composer as the final region; narrow visual
wrapping never normalizes or changes the draft that will eventually be submitted.

### Framework spike

The official current releases were measured in temporary modules: Bubble Tea v2.0.9 and Bubbles
v2.2.0 cross-compile to Windows and stay under the binary-size budget, but the textarea prototype
expands the root graph to 18 modules. That fails the repository's hard two-module supply-chain
budget before production integration. The selected primitive is instead official
`golang.org/x/term` v0.45.0 behind `internal/term`; with the existing `x/sys` it keeps exactly two
modules, cross-compiles to Windows, and its standalone stripped prototype is 1.66 MB. U0.4a itself
adds no dependency; U0.4b owns the reviewed module addition.

### TDD record

**Red:** the first test failed only on the missing model API. It then proved transcript and activity
updates could not preserve a multiline draft because no region boundary existed. Two later red
cases showed unbounded transcript rows pushing the composer away and rune-count wrapping treating
`🐙` and combining accents as ordinary one-cell code points.

**Green:** `internal/tui.Model` now snapshots the four regions independently, retains only the
newest transcript rows that fit, keeps the composer at the bottom, wraps emoji/CJK as two cells and
combining/format code points as zero cells, and leaves stored draft bytes unchanged across status,
activity, output, width, and height changes.

### Verification

```sh
GOCACHE=/private/tmp/kolkrabbi-go-cache go test ./internal/tui -count=1
GOCACHE=/private/tmp/kolkrabbi-go-cache go test -race ./internal/tui -count=1
GOCACHE=/private/tmp/kolkrabbi-go-cache go vet ./internal/tui
GOCACHE=/private/tmp/kolkrabbi-go-cache go test ./internal/arch -count=1
GOCACHE=/private/tmp/kolkrabbi-go-cache \
  GOLANGCI_LINT_CACHE=/private/tmp/kolkrabbi-lint-cache make check
```

The complete gate passed with 1,227 tests, five compile targets, zero lint issues, one root
dependency, a 6.11 MB binary, 4.4 ms cold-start p50, and all existing site, installer, protocol,
release, workflow, and verifier contracts green.

### Next checkpoint

U0.4b adds the raw terminal boundary and editor event model behind strict TTY/fallback gating. It
must keep engine/provider policy out of `internal/tui`, preserve every non-interactive byte, and
remain within the two-module dependency gate before the existing REPL is switched over.

---

## Terminal UI / U0.4b–d — persistent runtime, slash discovery, and v1.1.2 candidate

**Status:** release candidate, 2026-08-24 · **Release target:** `v1.1.2` · **Tests:** 1,269 ·
**Snapshot checks:** 21 · **Platforms:** 5 · **Dependencies:** 2 · **Binary:** 6.22 MB ·
**Cold start:** 4.5 ms p50

This cut replaces the interactive line reader with a normal-screen terminal runtime while leaving
redirected and `TERM=dumb` invocations on the byte-compatible plain REPL. Transcript, ephemeral
octopus/tool work, status, slash suggestions, approval, and the multiline composer have separate
storage. Streamed output and tool activity can repaint while type-ahead remains in the fixed
composer; raw mode, bracketed paste, and cursor visibility are restored exactly once on every exit.

### TDD record

**Red:** runtime tests first failed on the absent event loop, renderer, raw terminal boundary, and
engine decision port. Editor tests then failed on fragmented UTF-8/escape/paste sequences and
multiline cursor/history behavior. Slash tests failed before recent-first prefix filtering and
keyboard selection existed. Live rehearsal found one further red case: successful turns were
marked interrupted because lifecycle was inspected after cleanup canceled the child context.

**Green:** `internal/term` owns `x/term` raw mode and size probes; `internal/tui` owns a bounded,
control-sanitized screen model, editor, decoder, controller, renderer, and concurrent runtime. `/`
shows recent commands, filters as letters arrive, selects with Up/Down, and completes with Tab or
an explicitly selected Enter. Empty-composer Up restores the last exact multiline message. One
Ctrl+C clears only the composer without canceling work; a second consecutive Ctrl+C exits. Tool
approvals have an isolated input overlay, and YOLO bypasses the engine decision port as before.

**Refactor:** slash help and discovery share one CLI-owned catalog. Visible model output now uses
`kolk-<mode>` rather than leaking the OpenAI `assistant` role. Tool calls become payload-safe logs
such as `Reading file — PLAN.md`, with a replaceable octopus work row while the action runs. ANSI
and cursor controls from provider/tool text are removed before rendering, transcript retention is
bounded to a valid UTF-8 tail, and engine/provider policy remains outside `internal/tui`.

### Verification

```sh
GOCACHE=/private/tmp/kolkrabbi-go-cache go test -race \
  ./internal/cli ./internal/engine ./internal/term ./internal/tui -count=1
GOCACHE=/private/tmp/kolkrabbi-go-cache \
  GOLANGCI_LINT_CACHE=/private/tmp/kolkrabbi-lint-cache make check
KOLK_GORELEASER_BIN=/private/tmp/kolk-goreleaser.olLZpM/goreleaser \
  GOCACHE=/private/tmp/kolkrabbi-go-cache ./scripts/test-release-snapshot.sh
```

The full gate passed 1,269 tests, Darwin/Linux amd64/arm64 plus advisory Windows/amd64, zero lint
issues, two root modules, a 6.22 MB stripped binary, 4.5 ms cold-start p50, 110 site checks, 13
surface checks, 72 installer checks, 29 spec checks, 24 release checks, 41 workflow checks, and 30
verifier checks. GoReleaser v2.17.1 produced exactly four `1.1.2-dev.e2ce552` archives; all 21
archive, checksum, member, and host-identity checks passed.

An isolated pseudo-terminal rehearsal used the offline `cmd/kolk-mock` server. It verified `/`
filtering, keyboard selection, mode/status updates, Up history, composer-only first Ctrl+C,
double-Ctrl+C exit, `kolk-code` responses, `Writing file — hello-from-mock.txt`, ephemeral tool
activity, a fixed composer during streaming, and a final `ready` lifecycle with no API call or cost.

### Next checkpoint

Commit and push only the reviewed U0.4/A8 decision-port/release files, wait for ordinary branch CI,
then create immutable tag `v1.1.2`. The release workflow must rerun the full gate, publish exactly
the signed six-asset release, and pass public updater plus installer upgrade rehearsals before
U0.4d closes.

### Publication evidence

Commit `ceb8c6b` reached `main`; branch CI run `32691049361` completed successfully with Linux,
macOS, lint, budgets, platform compilation, installer, site, protocol, release, workflow, signature,
and module-tidiness jobs green. The tag preflight accepted `v1.1.2`, then annotated tag `v1.1.2`
started release run `32691207514`. Its verify job reran the complete gate and rehearsed all four
archives; its publish job uploaded and independently verified four archives, `checksums.txt`, and
the Sigstore bundle. The public release is neither draft nor prerelease.

The public website installer was then exercised only inside
`/private/tmp/kolk-v112-public.XMWui6`: a pinned `v1.1.1` install reported its exact version, `kolk
update` replaced it with `v1.1.2`, `kolk version` reported commit `ceb8c6b`, and a second update
reported `Kolk is up to date (1.1.2)`. A separate unpinned invocation of the exact public install
command selected and installed `v1.1.2`. No developer binary, key, config, session, or PATH entry was
changed during the rehearsal. U0.4d is complete; Markdown/diff rendering remains an independent
open acceptance item under U0.4.

---

## Terminal UI / U0.4e — spinner-only free default and v1.1.3 candidate

**Status:** release candidate, 2026-08-24 · **Release target:** `v1.1.3` · **Clean-tree tests:**
1,021 · **Snapshot checks:** 21 · **Platforms:** 5 · **Dependencies:** 2 · **Binary:** 6.45 MB ·
**Cold start:** 4.5 ms p50

This patch removes every user-visible octopus and phase label from loading. Plain and persistent
terminal paths now show only the animated Braille spinner, while descriptive file and command work
remains durable transcript output. The persistent runtime owns exactly one cancellable activity
generation, so a stale or repeated stop cannot erase a newer spinner.

New sessions without an explicit model now query OpenRouter's intelligence-ranked, tool-capable,
text model catalog within a five-second deadline. Selection makes zero cost the first invariant,
then prefers coding suitability and catalog intelligence order. Only documented `:free` variants
and `openrouter/free` are trusted as guaranteed free; a temporary catalog price of zero is not.
The former all-tier `stealth/ox-alpha` preset is retired in memory because observed billing proved
that alias unsafe, while mixed tier maps, saved custom models, resumed models, and `--model` remain
exact user choices. Catalog failure falls back to `openrouter/free`; a provider with no free usable
model gets its cheapest candidate only after a visible charges-may-apply warning.

### TDD record

**Red:** fake-clock tests first failed on decorated `🐙 thinking…`/tool activity and the absence of
an interactive animation lifecycle. Catalog-policy tests then failed on the old paid-capable
`openrouter/auto` default, absent ranking filters, unsafe inference from zero-valued pricing, and
the stale documented preset overriding discovery.

**Green:** both activity implementations now emit only `⠋` through `⠏`; generation IDs, context
cancellation, and idempotent cleanup protect overlapping persistent activity. Provider decoding now
includes tool support and all relevant price components. Pure selection tests cover free-before-paid,
coding/tool preference, explicit-free trust, legacy exclusion, and cheapest-paid fallback; local
HTTP tests cover the exact ranked query, response decoding, outage behavior, precedence, migration,
and pre-turn warnings.

**Refactor:** catalog policy lives in the CLI, HTTP mechanics remain in the provider client, and the
engine still receives one resolved model. Spinner clocks are replaceable test seams. Release-facing
fixtures advance together from `v1.1.2` to `v1.1.3`.

### Verification

```sh
GOCACHE=/private/tmp/kolkrabbi-go-cache go test -race \
  ./internal/cli ./internal/provider ./internal/tui -count=1
GOCACHE=/private/tmp/kolkrabbi-go-cache \
  GOLANGCI_LINT_CACHE=/private/tmp/kolkrabbi-lint-cache make check
KOLK_GORELEASER_BIN=/private/tmp/kolk-goreleaser.olLZpM/goreleaser \
  GOCACHE=/private/tmp/kolkrabbi-go-cache ./scripts/test-release-snapshot.sh
```

The focused race gate passed. A fresh Git export containing only this checkpoint then passed the
complete 1,021-test gate, Darwin/Linux amd64/arm64 plus advisory Windows/amd64 compilation, zero
lint issues, two root modules, the 6.45 MB size and 4.5 ms cold-start budgets, and all site,
surface, installer, specification, release, workflow, and verifier contracts. GoReleaser v2.17.1
produced exactly four `1.1.3-dev` archives and passed all 21 snapshot checks.

An isolated pseudo-terminal rehearsal against `cmd/kolk-mock` showed one animated spinner cell with
no octopus, `thinking` label, or phase text; durable `Writing file — hello-from-mock.txt` output;
successful tool execution; final `ready`; composer-only first Ctrl+C; and double-Ctrl+C exit. A
separate real-catalog startup used the installed key only to list models, selected
`cohere/north-mini-code:free`, and exited before any inference request, so that rehearsal incurred
no model cost.

### Next checkpoint

Push only the U0.4e files, require ordinary branch CI to pass, then create immutable tag `v1.1.3`.
The release workflow, public `v1.1.2 → v1.1.3` updater rehearsal, second no-op update, and fresh
public installer must pass before U0.4e closes.

### Publication evidence

Commit `80213d1` reached `main`; branch CI run `32693114586` completed successfully with Linux,
macOS, lint, budgets, platform compilation, architecture, installer, site, protocol, release,
workflow, signature, and module-tidiness jobs green. The tag preflight accepted `v1.1.3`, then
annotated tag `v1.1.3` started release run `32693216415`. Its verify job reran the complete gate and
rehearsed all four archives. Its publish job uploaded and independently verified four archives,
`checksums.txt`, and `checksums.txt.sigstore.json`; the public release is neither draft nor
prerelease.

The live website installer was exercised only inside `/private/tmp/kolk-v113-public.k5Qxvv`.
A pinned `v1.1.2` install reported commit `ceb8c6b`; `kolk update` printed the current version,
checked the latest release, and replaced it with `v1.1.3`; `kolk version` then reported commit
`80213d1`; and a second update reported `Kolk is up to date (1.1.3)`. A separate unpinned invocation
of the public installer selected and installed `v1.1.3`. No developer binary, API key, config,
session, or PATH entry changed during this rehearsal. U0.4e is complete.

---

## Architecture migration / A7.2a — pure durable secret scanner

**Status:** complete, 2026-08-24 · **Shared-tree tests:** 1,296 · **Final clean-patch tests:** 1,320 ·
**Platforms:** 5 · **Dependencies:** 2 · **Binary:** 6.24–6.26 MB · **Cold start:** 4.9–5.1 ms p50

This leaf moves arbitrary-text credential scrubbing out of `internal/secret` and into the pure,
standard-library-only `internal/redact` package. The embedded key-shape table now supplies explicit
minimum suffix and alphabet facts for every inference and denial prefix. Durable scrubbing applies
exact process-known literals first, then shaped credentials, Bearer tokens, recognized JWTs and
private-key blocks, and finally keyword assignments. Placeholders and a committed false-positive
corpus remain byte-exact unless an exact registered literal matches them.

Matches become stable, idempotent, process-salted HMAC sentinels with a safe label and short
correlation fingerprint. They retain no reusable credential prefix or suffix. `secret.New`
registers its trimmed value at construction, so every credential decoded by the existing file store
is known before a provider request. The random salt now fails closed instead of silently accepting
an unseeded cross-process fingerprint. Architecture tests enforce that `internal/redact` remains
stdlib-only and regexp-free and that `internal/bus` cannot import credential-owning packages.

### TDD record

**Red:** the scanner contract tests initially had no `redact.Scrub` or registration API, while
`secret.Scrub` owned a regular-expression alternation with no durable keyword, JWT, private-key,
placeholder, exact-literal, or process-salted-sentinel semantics. Shape-table boundary tests also
required length/alphabet facts that the embedded rows did not contain.

**Green:** a first-byte-gated scanner now proves every embedded infer/deny shape, durable-only
pattern, exact literal, sentinel correlation, placeholder exception, minimum-length/alphabet
boundary, malformed UTF-8 case, and private-key surrounding bytes. Construction wiring is covered
from `secret.New`, and concurrent registration/scrubbing is exercised directly under the race
detector.

**Refactor:** pattern construction derives from the single embedded table; labels are sanitized;
known literal buckets are longest-first; text without a match returns unchanged with no allocation;
and provider/bus layers receive no scanner policy or credential type.

### Verification

```sh
GOCACHE=/private/tmp/kolkrabbi-go-cache go test -race \
  ./internal/redact ./internal/secret ./internal/arch -count=1
GOCACHE=/private/tmp/kolkrabbi-go-cache go test ./internal/redact \
  -run '^$' -fuzz '^FuzzScrubPreservesValidUTF8AndIdempotence$' -fuzztime=10s
GOCACHE=/private/tmp/kolkrabbi-go-cache go test ./internal/redact \
  -run '^$' -bench BenchmarkScrub12KiB -benchmem -count=5
GOCACHE=/private/tmp/kolkrabbi-go-cache \
  GOLANGCI_LINT_CACHE=/private/tmp/kolkrabbi-lint-cache make check
```

The focused race gate passed. The bounded fuzz campaign completed 580,934 executions with no
crasher, invalid-UTF-8 regression, or idempotence failure. Five benchmark samples measured
154.75–157.80 MB/s for 12 KiB with zero allocations. The shared tree passed 1,296 tests; a fresh
HEAD export containing the final A7.2a files independently excluded concurrent TUI work and passed
1,320 tests, all five compile targets, zero lint issues, budgets, and every site, installer,
protocol, release, workflow, and verifier contract.

The adjacent ox-alpha session independently verified the scanner working tree twice before closure:
focused race/fuzz coverage, platform compilation, lint, budgets, and complete repository gates were
green with no implementation edits. A7.2a closes here. A7.2b is the next security leaf and owns only
JSON string preservation; it must not be mixed with the requested TUI status/composer checkpoint.

---

## Terminal UI / U0.4f — bounded background-output hotfix

**Status:** complete, 2026-08-24 · **Release:** `v1.1.4` · **Clean tests:** 1,321 ·
**Platforms:** 5 · **Dependencies:** 2 · **Binary:** 6.24 MB · **Cold start:** 9.7 ms p50

A live Kolk session froze after running a local mock-server rehearsal shaped as
`cd ... && nohup go run ... &`, followed by foreground checks. Process and descriptor inspection
proved that the direct shell had exited but its orphaned background compound-list wrapper still
owned Kolk's `CombinedOutput` pipe. Because `os/exec` had already observed the direct child's exit,
the ordinary 120-second command context no longer bounded the pipe-copy wait.

### TDD record

**Red:** `TestSuccessfulBackgroundListCannotFreezeOutputCapture` reproduces the same compound-list
grammar with a three-second background process. Before the fix, the foreground completed in roughly
50 ms but `Run` returned after 3.02 seconds, failing the two-second bound.

**Green:** every shell command now gets a 500 ms post-exit `WaitDelay`. When the direct child exits
successfully but a descendant retains stdout/stderr, Kolk closes only its capture side, keeps the
result successful, preserves captured foreground output, and appends a durable note that the
background process may still be running. The regression returns in 0.56 seconds.

**Refactor:** foreground timeouts, cancellation, Unix process-group teardown, non-zero exit
classification, and intentional background-process lifetime remain unchanged. The detachment case
is handled at the one `internal/shell` execution chokepoint and is visible to every bash tool caller.

### Verification

```sh
GOCACHE=/private/tmp/kolkrabbi-go-cache go test ./internal/shell \
  -run '^TestSuccessfulBackgroundListCannotFreezeOutputCapture$' -count=1 -v
GOCACHE=/private/tmp/kolkrabbi-go-cache go test -race ./internal/shell -count=1
GOCACHE=/private/tmp/kolkrabbi-go-cache \
  GOLANGCI_LINT_CACHE=/private/tmp/kolkrabbi-lint-cache make check
KOLK_GORELEASER_BIN=/private/tmp/kolk-goreleaser.olLZpM/goreleaser \
  GOCACHE=/private/tmp/kolkrabbi-go-cache ./scripts/test-release-snapshot.sh
```

A fresh Git export containing only the committed base and U0.4f candidate passed 1,321 tests,
architecture/purity/build-tag checks, Darwin and Linux amd64/arm64 plus advisory Windows/amd64,
zero lint issues, budgets, and all site, surface, installer, protocol, specification, release,
workflow, and verifier contracts. GoReleaser v2.17.1 produced four `1.1.4-dev` archives and all 21
snapshot checks passed.

### Publication evidence

Commits `1700653` and `70ab704` reached `main`; branch CI run `32695380700` passed Ubuntu and
macOS tests, lint, budgets, architecture, platform compilation, site, installer, protocol, release,
workflow, verifier, and module checks. Annotated tag `v1.1.4` triggered release run `32695492111`;
its verify job reran the full gate and all four archives, then its publish job uploaded and
independently verified the signed release artifacts.

The live installer was exercised only inside `/private/tmp/kolk-v114-public.3gBrlT`. A pinned
v1.1.3 install reported commit `80213d1`; `kolk update` printed the current version and replaced it
with v1.1.4 commit `70ab704`; a second update reported `Kolk is up to date (1.1.4)`; and a fresh
unpinned install selected v1.1.4. The Cloudflare homepage advertises v1.1.4 and live `install.sh`
returns HTTP 200 with `Cache-Control: no-store`. No developer binary, key, config, session, or PATH
entry changed during the rehearsal. U0.4f closes here.

---

## Terminal UI / U0.4g — persistent purple composer and raw-row fix

**Status:** release candidate, 2026-08-24 · **Target:** `v1.1.5` · **Focused race:** green ·
**PTY:** green · **Platforms:** 5 · **Dependencies:** 2

The owner reported that v1.1.4 opened with every line shifted farther right and then repeated the
startup banner while text was typed. A raw-terminal inspection showed that the renderer emitted LF
without CR after terminal output post-processing had been disabled. Cursor-up cleanup therefore
started from the wrong column and missed the rows it owned.

### TDD record

**Red:** the first real PTY rehearsal exposed a separate submission fault: Apple Terminal could
deliver ordinary Enter as bare LF, but the decoder classified LF as a multiline key. The focused
decoder regression passed for CR and failed for LF. After that fix, a renderer regression proved
that a three-row frame still emitted `top\nmiddle\nbottom` rather than the raw-mode-safe
`top\r\nmiddle\r\nbottom`. The full architecture gate then caught a direct `os.UserHomeDir` call
outside the one platform owner.

**Green:** bare CR and LF now submit; the existing explicit Shift+Enter escape sequences still add
newlines. The renderer converts logical LF boundaries to CRLF only at the terminal-write boundary,
preserving pure model output and owned-row counts. Home-directory discovery is exposed through
`internal/paths`, keeping the working-folder label compact without weakening the OS-owner rule.

**Refactor:** the boxed composer is replaced by two full-width text rules. Session name and current
model occupy the first footer row; effort, working folder, approval, and lifecycle occupy the second.
Purple ANSI is applied only by the terminal render path to rules, spinner, suggestions, and status;
the pure view, transcript, Markdown/diffs, and typed draft remain unstyled. The duplicated startup
mode/model/session banner is removed because those values now persist in the footer.

### Candidate verification

Focused race tests pass after the final path-owner refactor across TUI, paths, architecture, and the
affected CLI surface. A fresh isolated mock server, config, data directory, work directory,
binary, and `expect` PTY session submitted `create the hello file`, wrote
`hello-from-mock.txt`, streamed descriptive tool activity and the final response, changed the footer
from the session ID to `create the hello file`, and exited on the second Ctrl+C. Its capture contains
CRLF row boundaries and no old box, octopus, `thinking` label, or duplicated startup banner.

The release contracts were advanced test-first: release and site contracts failed against 1.1.4,
then passed at 1.1.5 (release 24, site 110, installer 72, verifier 30). Architecture, purity,
build-tag, five-platform, lint, budget, site, surface, installer, spec, release, workflow, and
verifier gates are green; binary size is 6.27 MB, cold start is 4.4 ms p50, and the dependency count
remains two. The full test target cannot yet be re-run in this sandbox because its local `httptest`
listeners require an unavailable escalation approval. No tag or public-release claim is made until
that clean gate, snapshot, CI, signed assets, updater, and installer rehearsal pass.

### M8.2 free-model routing checkpoint

The ranking contract now rejects paid, non-tool-capable, and sub-32k candidates,
then applies deterministic coding/context/ID ordering. Rotation tests cover
per-turn candidate bounds and pinned-model protection. Focused race tests for
provider, engine, and CLI packages and the full `go test ./... -count=1` suite
passed on 2026-08-26.

### R1.2 v1.2.0 capability release

**Review:** `site/capabilities.html` was re-checked card by card against the source, not against
`PLAN.md`. The page had last been touched at E13.2 and still named `yolo` as the way to skip a
confirmation — a surface `--yolo is gone` had removed — while listing as planned or designed the
work of phases C, D, E, F, G and I. Cards moved to "available now" only where the behavior exists in
the current binary and the offline suite covers it; the gated half is stated on the card instead of
being quietly dropped (localia's unpinned runtime, the gateway key a subscription session still
expects, a paired device that watches and approves but cannot send a turn). A REACH section was added
for item 26, which the page had never covered.

**Ratchet:** `scripts/test-site.sh` now requires the reach section and the six shipped claims most
likely to be lost in a future rewrite — orchestrated runs, saga, permission rules, the dashboard, the
event service, per-device tokens — and excludes `yolo` from the catalog outright. The site contract
went from 110 to 118 checks. `README.md` lost the same class of stale claim: no compaction,
sequential subagents, a `-y` flag, quick/standard/deep/ultra widths, and a fixed 120 s bash timeout.

**Gate:** `make check` green before the tag — 1992 root-module tests, binary 8.65 MB, cold start
3.2 ms p50, two third-party modules, site 118, surface 15, installer 72, spec 29, release 24,
workflow 41, verifier 30.

**Publication:** commit `792a53c4` on `main`, tag `v1.2.0` on that exact commit. The release workflow
(run 33027192164) passed both jobs: tag validation, the complete repository gate, GoReleaser
validation and a four-archive rehearsal, then publication and the independent verifier over the
published assets. `checksums.txt`, its Cosign bundle, and the four Darwin/Linux amd64/arm64 archives
are public, the release is neither draft nor prerelease, and GitHub's latest redirect resolves to
`v1.2.0`, which is what the website installer discovers.

### R1.3 v1.2.1 composer release

**Gate:** `make check` green before the tag — 2022 root-module tests, 0 lint issues, cold start
3.3 ms p50, site 137, release 24, and every other contract.

**Publication:** commit `ce42b9c0` on `main`, tag `v1.2.1`. Release workflow run 33065757135 passed
both jobs, including the independent verifier over the published assets. Four Darwin/Linux
amd64/arm64 archives plus the Cosign-signed `checksums.txt` are public, the release is neither draft
nor prerelease, and the latest redirect resolves to `v1.2.1`.

**A wrong diagnosis, corrected the same day.** Before tagging, `git merge-base --is-ancestor v1.2.0
HEAD` failed and `git describe --tags --abbrev=0 HEAD` resolved to `v1.1.6`, so this session reported
that a force-rewrite had orphaned nine published tags, and said so in the release notes. It had not.
The rewrite moved every tag onto its rewritten equivalent, and `git diff` proves the trees are
byte-identical. The stale refs were local: `git fetch` will not move an existing local tag without
`--force`, so this clone kept pointing at pre-rewrite commits that exist in no other repository.
`git fetch --tags --force` fixed it; `git describe` then reported `v1.2.1` and every tag was
reachable. The check that would have caught it in one command is `git ls-remote --tags origin`,
which reads the published refs instead of the cached ones.

**Also predicted wrongly:** the generated changelog was expected to span `v1.1.6..v1.2.1` and be
useless. GoReleaser resolved the previous release correctly and listed the six real commits. The
notes were replaced by hand anyway; commit subjects are not what an upgrader reads.

## FR1 agent-mode field report — three defects from one run (2026-08-28)

**Numbering: FR, and why it is not a letter-number.** These were written as A33 by a session that had
not pulled, renumbered to A34 when A33 turned out to be the agentic-mode group, and renumbered again
when A34 was taken too — by commits that are published and cannot be moved.

Twice was enough. `A33`, `A34`, `L13`, `B12` are *plan items*: work someone chose in advance, whose
identifier is allocated by PLAN.md. These are not that. They are defects a person hit while using
kolk, discovered in the order they were hit, and they were colliding because they were borrowing a
namespace that belongs to planning.

`FR` is field reports, numbered per report and per defect within it. Nothing in PLAN.md allocates it,
so a parallel session cannot take it by working on the next plan item. If you are adding a defect
someone reported from real use, it is the next `FR`.

One agent-mode run reported by the user produced all three. The session was killed at 02:51 after it
had been running long enough to look hung. The directory it was building, `~/ecommerce-webapp`,
contained **eighteen directories and zero files** — the run had created and re-created the same
skeleton without ever writing code, which is the first defect below observed directly.

### FR1.1 the doom-loop guard missed alternating cycles

**Scope:** a tool cycle is stopped whether or not the repeated call follows itself. Non-goals:
changing what counts as a repeat, or the once-per-loop reporting contract.

**Red:** the guard compared each call only against the one before it, so `d.repeats` reset on every
alternation. A probe drove `bash` and `list_dir` alternately ten times: the guard fired zero times.
`TestAnAlternatingCycleIsALoop` and `TestAThreeCallRotationIsALoop` reproduce it.

**Green:** a nine-call window — a three-call rotation seen three times, `doomThreshold * 3` — and a
count of how often each settled signature comes round again. Both halves of the existing rule still
apply inside the window: arguments *and* result must match, so a test that fails differently each run
is still progress rather than a loop.

**Two bugs the new tests caught in the fix itself**, both worth recording because each would have
shipped as a regression:

1. The first `wouldRepeat` counted by tool and arguments and ignored the result. That broke the
   documented invariant directly and failed the existing
   `TestAPendingCallIsNotARepeatWhenTheResultsMoved`. A command whose output keeps moving is
   progressing; counting it by arguments alone would stop a test run that is fixing itself one
   failure at a time.
2. A six-call window could not see a three-call rotation three times, and the `reported` flag was
   cleared on every differing call, so one cycle reported six times instead of once —
   prompt-per-lap noise, which is exactly what the single report exists to prevent.

### FR1.2 the spinner vanished while work was still running

**Scope:** the activity row reflects whether anything is running. Non-goal: showing more than one
activity at a time.

**Red:** the row was one slot with one owner. Agent mode runs up to three subagents concurrently, so
the first to finish blanked the row while the others worked, and their animators had already stood
down when a newer activity replaced them. The session then looked frozen for the rest of the turn.
A probe confirmed it: two overlapping activities, stop the newer, row `""`.
`TestFinishingOneOfSeveralActivitiesKeepsTheRow` covers it.

**Green:** every in-flight activity is tracked. The row shows the newest — the most specific
description of what is happening — and falls back to whatever is still running when that one ends,
going blank only when nothing is left. One animator serves them all, spawned and retired under the
same lock that adds and removes activities, so a start racing a retirement either spawns a
replacement or is seen by the incumbent, never neither.

**A deadlock the fix introduced, caught by an existing test.** Making a stop join the animator meant
it waited for the animator to notice the empty list — which it only did on its next frame. Against
the injected clock in `TestRuntimeToolWorkUsesOnlyTheEphemeralActivityRegion` no next frame ever
came, and the package hung rather than failed. Emptying the list now wakes the animator directly.
`TestStoppingTheLastActivityDoesNotWaitForATick` pins it. Worth noting that the symptom was a ten
minute timeout, not a failure: a hang reads as an infrastructure problem and is easy to misattribute.

### FR1.3 the transcript was overwritten instead of scrolled

**Scope:** output that leaves the frame reaches the terminal's scrollback. Non-goals: scrollback
navigation inside kolk, and any change to what the frame itself shows.

**Red:** the frame is repainted in place. Once the transcript filled the screen, every new line
shifted the rest up a row and the top one was overwritten — the "printing upwards" in the report.
It also meant nothing that scrolled past could be read afterwards, because it had never been written
to the terminal at all, only drawn over.
`TestOutputThatLeavesTheFrameIsCommittedNotOverwritten` renders sixty lines through a ten-row frame
and asserts every one reached the writer.

**Green:** what no longer fits is cut from the transcript and printed above the frame in the same
write, so the terminal scrolls it into history. The cut is only ever made at a block boundary — a
point where the markdown renderer holds no state — so what goes to scrollback renders exactly as it
did on screen. `TestCuttingAtABoundaryChangesNothing` checks that invariant directly across seven
samples at two widths. An unclosed fence is not a boundary, since it is still streaming; a single
block taller than the screen is left whole and clipped as before rather than committed in half.

**One-write ordering:** the committed lines and the new frame go out in a single write, so a line is
never on screen twice and never missing for a frame.

### Verification

`make fmt-check`, `make vet`, `make arch`, `make purity`, `make buildtags`, `make budgets` and
`./scripts/test.sh` all green — 2340 tests across all modules. `internal/tui` and `internal/engine`
additionally under `-race -count=2`.

**A false diagnosis, corrected within the minute.** A per-test hang hunt reported all five new
activity tests as HANG/FAIL. They were passing; macOS has no `timeout(1)`, so every invocation had
failed with `command not found` and the loop read a non-zero exit as a hang. `go test -timeout` is
the portable form and named the one genuinely hanging test immediately.

### FR1.4 questions the user answers by picking, not by typing

**Scope:** the model can put a fixed-option decision to the person, who answers with the arrow keys.
Non-goals: free-text questions, which prose already handles; questions from subagents; more than one
question at a time.

**Red:** there was no way for the model to ask anything. It asked in prose, and the answer had to be
typed back — which meant re-reading the options, choosing a spelling, and hoping the model read it
the way it was meant. `TestArrowKeysAndEnterAnswerTheQuestion` is the smallest statement of what was
missing.

**Green:** an `ask_user` tool carrying a question and two to eight options, answered by the surface
rather than by the tools package, because the answer comes from a person and nothing below the
surface can reach one. The engine intercepts the call before the work indicator and the confinement
guard, neither of which means anything for a question waiting on a human. The screen shows a picker:
`↑`/`↓` move, Enter takes the highlighted row, the number beside a row takes it outright, Ctrl+C
dismisses. The first option is preselected and the model is told to put its recommendation there, so
Enter alone is a real answer rather than an accident.

**Four ways to get this wrong, each pinned by a test:**

- **Dismissing is not choosing.** Reporting a dismissal as the first option would put words in the
  user's mouth and let the model build on a decision nobody made. `ok` is carried separately from the
  answer the whole way through, and the model is told to decide and say what it assumed.
- **Subagents never ask.** Up to three run at once, so two asking would race for one terminal, and an
  answer could not say which of three parallel tasks it belonged to. `mayAsk` is false on the
  subagent path.
- **A second question is refused, not queued.** Stacking questions in front of the person is worse
  than making the model wait for the first answer.
- **An interrupted turn takes its picker down.** Otherwise it sits on screen waiting for an answer
  nobody is listening for.

A question with fewer than two distinct options, or none, is refused before it reaches the screen and
the model is redirected to prose: blank and repeated options are choices that cannot be made
meaningfully.

**Ratchet:** `TestDoctorReportsWhatSchemasCost` asserts the tool count literally and went from five
to six. That is the assertion working — a new tool is sent on every request of every turn, so adding
one should require saying so out loud. `make budgets` and the schema budget test confirm the sixth
schema still fits.

**Verification:** all gates green — `fmt-check`, `vet`, `arch`, `purity`, `buildtags`, `budgets`,
`surface`, `plan-check`, `spec`, and `./scripts/test.sh` at 2356 tests. `internal/tui`,
`internal/engine` and `internal/cli` additionally under `-race -count=2`.

### R1.4 v1.2.15 agent-mode release

**Gate:** `make check` green before the tag — 2356 tests across all modules, plus `internal/tui`,
`internal/engine` and `internal/cli` under `-race -count=2`.

**Publication:** commit `b16d1ec` on `main`, tag `v1.2.15` on that exact commit. Release workflow run
33147365805 passed both jobs, verify and publish. The four Darwin/Linux amd64/arm64 archives and the
Cosign-signed `checksums.txt` are public, the release is neither draft nor prerelease, and the latest
redirect resolves to `v1.2.15`, which is what the website installer discovers.

**Version line:** the user chose to stay on `1.2.x` rather than take the minor bump SemVer would
suggest for the new `ask_user` capability, keeping the agent-mode fixes as one continuous series.

### FR1.5 the picker, made reachable

**Scope:** the model is told when to ask, and Esc backs out of the picker. Non-goals: free-text
questions, and Esc anywhere other than the picker.

**The gap FR1.4 left.** The tool, the schema and the picker were built and tested, and none of it
could fire. Nothing in the system prompt mentioned `ask_user`, and the surrounding text pushed the
other way — *"keep using tools until that checkpoint is complete, or state a concrete blocker"*. A
model reading that decides for itself. A capability the model is never told about is one it does not
have, and the unit tests could not see it because every one of them called the tool directly.

`TestTheCodePromptSaysWhenToAsk` is the test that was missing. It also asserts the *bounds*: without
them an invitation to ask turns the session into a questionnaire, so the prompt names what is the
user's (framework, database, which of several designs, work not asked for) and what is not
(permission to continue, confirmation of something readable, anything answered the same way either
way). Chat mode has no tools, so `TestTheChatPromptDoesNotOfferATool` keeps the promise out of it.

**Esc did nothing, anywhere.** There was no `KeyEscape` at all: a lone escape byte returned
incomplete from `decodeEscape` and sat in the buffer until the next key absorbed it. Esc cannot be
told from the start of a sequence by looking at bytes — every sequence begins with it — so the read
boundary is the evidence: terminals emit a sequence in one write and it arrives whole. A lone escape
left at the end of a read is now the Esc key.

The trade is deliberate and recorded: a sequence split across two reads would be read as Esc plus its
tail as text. Against that, Esc was otherwise a key that never did anything at all, and the worst a
spurious one does is close a picker. Four tests hold the line — arrows, Shift+Tab and Delete must not
decode as Esc, an escape mid-chunk is not the key, and an escape inside a bracketed paste is content.

### FR1.6 a concurrent map write in the new subagent events

Found by running `-race` over the tree after merging the A33 group, which `make check` does not do.

`subagentTaskID` mints and memoizes one id per task index. `subagentRunning` beside it was correctly
guarded by `subagentMu`; the memo was not, and it is written from the per-task goroutines — so two
subagents starting together read and write the same map at once. The detector called it on
`TestARealOrchestratedRunEmitsThePairs`. This is not a wrong-number bug: a concurrent map write is a
runtime panic, mid-turn, in exactly the mode being released.

Fixed by taking the same lock. No nesting risk: `noteSubagents` releases before `publishSubagentStarted`
calls this, and the observer was already called outside the lock so a slow renderer cannot stall the
run. `TestSubagentIDsAreMintedSafelyInParallel` starts sixteen tasks on one channel close and checks
both properties the memo exists for — every index gets a distinct id, and an index keeps the id it
was given, or a finish can never be paired with its start and the count never comes back down.

**Standing note:** `make check` does not run the race detector, so a concurrency bug passes every
gate. `go test ./... -race` belongs in the checkpoint routine for anything touching goroutines.

### R1.5 v1.2.16 reachable-picker release

**Gate:** `make check` green before the tag, and `go test ./... -race` clean over the whole tree —
the run that found FR1.6, and the reason it is now part of the routine rather than a thing this
session happened to do.

**Publication:** commit `7f9da2a` on `main`, tag `v1.2.16`. Release workflow run 33189793519 passed
verify and publish. Four archives plus the Cosign-signed `checksums.txt` are public, the release is
neither draft nor prerelease, and the latest redirect resolves to `v1.2.16`.

**What v1.2.15 got wrong.** It published a feature that could not fire. The lesson is narrow and
worth keeping: a tool is reachable only if the prompt invites it, and a test that calls the tool
directly proves nothing about whether the model ever will.

## FR2 three things a person hit while using it (2026-08-28)

### FR2.1 the composer sat at the top and jumped on resize

Reported from a 125×57 window: the composer near the top, fifty empty rows below it, and the box
moving upward whenever the window was resized.

The frame was only as tall as its content. With a full transcript that already came to exactly the
terminal height — the transcript is clipped to `height − chrome` — so the composer sat on the last
row and looked right. With little or no output the frame was four rows, drawn wherever the cursor
happened to be, anchored to nothing. So the composer started near the top of a fresh session, crept
down as output arrived, and on a resize appeared to jump: a terminal adds its new rows *below*.

The frame is now padded above to the terminal's full height, always. One height, one position, from
the first frame on. `TestTheComposerDoesNotMoveAsOutputArrives` walks sixty lines of output past a
twenty-row frame and fails if the composer moves a single row.

Three tests had encoded the old layout by reading `view[0]` — the composer rule is no longer the
first line. They were rewritten to find what they were looking for rather than to assume where it
falls, which is what they meant in the first place.

### FR2.2 `/plogin` opened Claude Code instead of a login

`runConnectorLogin` called `handover(ctx, selected.Connector, nil, "")`. Nil arguments: it ran the
bare `claude`, which is Claude Code itself. Someone asking kolk to sign in to their Max plan got
another agent's entire interface in place of the one they were using, with no indication of how to
get back, and the login they wanted somewhere inside it.

A connector's login is a subcommand: `claude auth login`, `codex login`. Both verified against the
installed CLIs rather than assumed — `claude auth --help` and `codex login --help`.

`gemini` is deliberately absent from the table. Its subcommand could not be verified because the CLI
is not installed here, and an unknown connector falls back to the bare executable: the fallback runs
the program the user named, while a wrong guess fails in a way that sounds like a broken
subscription. `claude setup-token` was also rejected — it issues a long-lived credential kolk would
then be responsible for, and the point of a provider-CLI connector is that the provider keeps it.

**A gate that had to be re-read rather than re-pointed.** `TestPlansLoginUsesHandoverAndPersistsMetadata`
asserted `len(args) != 0` under the message "want no provider credential inputs". The rule it was
protecting is that kolk passes no credential to the provider CLI — not that it passes no arguments.
It now checks the arguments for anything credential- or path-shaped and requires the login subcommand
by name.

### FR2.3 there was no way to uninstall

Asked directly: how do I uninstall? There was no answer. No command, no script, nothing in the
README — an install path with one command and an uninstall path with none.

`kolk uninstall` lists every path it will remove, what each holds and how big it is, then asks once.
`--keep-data` spares the API key, settings and sessions, which is the difference between "I am done
with this" and "I am reinstalling". `--yes` skips the question for scripts.

The directories come from the same resolver the rest of kolk uses, so an install steered by
`KOLK_DATA_DIR` is removed from where it actually is. A directory that does not exist is not listed:
a list of paths that were never kolk's reads as a threat to delete them. The binary goes last, so a
directory that cannot be removed leaves the command that reported it still on disk.

Anything that is not an explicit yes is a no, end of input included —
`TestUninstallTreatsAClosedStdinAsNo` exists because a closed stdin must never delete an API key.

**Three surface gates fired, all correctly.** The verb is nine letters against a six-letter rule, so
it joins `longVerbs` with its reason: uninstall is the one verb people look for while frustrated, and
a short alias nobody guesses is worse than nine letters. The parity gate wanted a `/uninstall` slash
twin; it is in `batchOnly` instead, because removing the running binary and the session's own state
mid-session would delete the sessions file being written to. And the two length gates were checking
the same rule from two lists — they now share `longVerbs`, so they cannot disagree.

**Verified by running it**, not only by unit tests: a throwaway install under `KOLK_*_DIR` with a
fixture key, a config, a cache and a session. Refused with no answer, then accepted with `--yes`, and
every path was gone including the binary, which unlinks itself cleanly on Unix.

### R1.6 v1.2.17 uninstall release

**Gate:** `make check` green before the tag, and `go test ./... -race` clean over the whole tree.

**Publication:** commit `3f61a98` on `main`, tag `v1.2.17`. Release workflow run 33207424596 passed
verify and publish. Four archives plus the Cosign-signed `checksums.txt` are public, the release is
not a draft, and the latest redirect resolves to `v1.2.17`.

**Note on the uninstall path.** `kolk uninstall` covers the case where kolk still runs. It does not
cover a broken or missing binary, where the files are still on disk and nothing can remove them but
`rm`. A `site/uninstall.sh` alongside `site/install.sh` would close that, and is not built yet.

### M1.1 merging two sessions' work, and the one conflict that mattered

Two sessions were committing into this checkout at once. One had five commits local and unpushed —
four TUI/engine fixes and a `v1.2.18` bump; the other had six pushed — the `a34` group teaching the
vendor connector to carry kolk's mode, effort and session across processes. 856 lines against 1592,
overlapping in exactly two files.

**The conflict was in `Agent.streamChat`, and both sides were right.** One had made
`lastPromptTokens` an `atomic.Int64` because the TUI meter reads it mid-turn from another goroutine.
The other had changed the line beside it, because a provider that runs its own tool loop returns a
message with no calls in it, so `len(msg.ToolCalls)` undercounts and the backend's `meta.ToolCalls`
is the only real number. Taking either side alone would have silently dropped the other's fix: a
race, or a tool count that reads zero for every vendor-connector turn. Resolved by keeping both —
the atomic store, then the larger of the two counts.

Every other use of `lastPromptTokens` was already on the atomic API (`compact.go`, `Context()`), so
the resolution needed no follow-on edits. Checked rather than assumed.

**Verification after the merge, not before:** `make check` green, and `go test ./... -race` clean over
the whole tree. A merge that compiles is not a merge that works, and the two halves had never seen
each other.

### R1.7 v1.2.18 merged release

**Gate:** `make check` green and `go test ./... -race` clean *after* the merge, on the tree that
actually shipped — the two halves had never seen each other before this.

**Publication:** commit `c4a87ff` on `main`, tag `v1.2.18`. Release workflow run 33222459642 passed
verify and publish. Four archives plus the Cosign-signed `checksums.txt` are public, the release is
neither draft nor prerelease, and the latest redirect resolves to `v1.2.18`.

**A stale tag caught before it shipped.** A local `v1.2.18` already existed, created by the other
session and never pushed. It pointed at `50081ce` — a commit the rebase had rewritten, so it was
orphaned: not an ancestor of `main`, and missing the entire `a34` connector group. Pushing it would
have published a release built from history nobody could reach, whose contents did not match its own
notes.

Two checks catch this, and both are one command. `git merge-base --is-ancestor <tag> HEAD` says
whether the tag is on the history being shipped. `git ls-remote --tags origin` says whether the
remote has it at all, reading published refs rather than this clone's cached ones — the same check
R1.3 arrived at after misdiagnosing exactly the opposite problem. The tag was deleted and recreated
on the merged HEAD.

### M1.2 main arrived broken, and what the three failures had in common

A pull brought the `a34.3`–`a34.5` group and `main` did not pass its own gates. Three failures, none
of them in the new feature, all three the same shape: **the change was right and something that
still described the old world was not brought along.** That is gate 8 of the checkpoint contract —
the one that looks behind — and it is the gate that goes unrun when a session is moving fast.

**The spec inventory was no longer closed.** `a34.5` added three codex fixtures
(`codex-error.jsonl`, `codex-plain.jsonl`, `codex-tool-use.jsonl`) without adding them to
`TestSpecContractInventoryIsClosed`. Working as designed: the inventory is closed on purpose so a
spec file cannot appear without someone saying it should. Declared, with a note on why codex is
JSONL where claude is NDJSON.

**A test asserted a model that had just been deleted.** `TestSessionRefusesAPlanModelWithNoAdapterYet`
used `o3` as its example of a plan model whose connector has no adapter. `a34.5` removed `o3` and
`gpt-4.1` from the codex rows for being dead on current codex — so the reference stopped resolving as
a plan model at all, fell through to OpenRouter, and the test failed for a reason unrelated to
adapters. The rule it protects is still exactly right: codex still has no adapter, and `run.go` still
has only `case "claude"`. Only the example had died. It now reads the first codex row out of the
catalogue instead of naming one, so the next dead model cannot rot it, and skips with a reason if the
catalogue ever carries none.

**A type assertion on an error.** `session.go:255` did `err.(*providerError)` to recover the cause of
a plan-limit failure. The vendor's failure reaches that function through the run and translate
layers, so the moment either wraps it the assertion stops matching and the limit message silently
loses the cause it exists to report. `errors.As`, which is what the linter was saying.

**None of this is visible without running the gates.** The tree compiled and the feature worked. The
lesson is the cheap one: `make check` before the push, not after the pull.

### R1.8 v1.2.19 codex-connector release

**Gate:** `make check` green — 2523 tests — and `go test ./... -race` clean. Both run *after* the
three repairs in M1.2, because the tree as pulled did not pass either.

**Publication:** commit `f3ffc19` on `main`, tag `v1.2.19`, checked with
`git merge-base --is-ancestor HEAD origin/main` before tagging — the check R1.7 added after a stale
tag pointed at an orphaned commit. Release workflow run 33226897598 passed verify and publish. Four
archives plus the Cosign-signed `checksums.txt` are public, the release is neither draft nor
prerelease, and the latest redirect resolves to `v1.2.19`.

### S1.1 the site catches up with the product (2026-08-28)

The version badge had been tracking releases correctly — Pages builds from `main`, so each release
bump deployed itself. The prose had not.

**Uninstall was absent from the entire site.** Not a stale sentence: no mention anywhere, in either
page. It is the thing someone looks for while already frustrated, and they will not go hunting, so it
is now the fourth step in the install terminal, next to the three that got them there.
`--keep-data` is named beside it, because "I am reinstalling" and "I am done with this" are different
intentions and only one of them should cost you your API key.

**Five focused tools was four words and one wrong number.** `ask_user` made it six. The count matters
enough to state because every tool's schema is sent on every request of every turn — the same reason
`TestDoctorReportsWhatSchemasCost` asserts it literally.

The doom-loop card said three identical calls. It now also says alternating calls count, which is the
FR1.1 fix: remove, list, remove, list is a cycle even though no call ever follows itself.

Two new cards — the question picker and uninstall — and both, plus the corrected count, are ratcheted
into `scripts/test-site.sh`. 96 checks to 117. The picker is pinned for the reason FR1.5 earned: a
capability nobody is told about is one the product does not have.

**Audited rather than assumed.** `kolk help` was diffed against both pages, the method that found the
missing self-update entry earlier. Nothing else substantive was missing: `model`, `mode`, `config`
and the plan commands are covered in prose by cards that do not spell the verb, and `help`,
`version` and `completion` do not earn cards.

**Verified live**, not just in the repo: the deploy landed in about twenty seconds, and
`kolk uninstall`, `Six focused tools`, `Leaving is one command too` and `A question you answer by
picking` all came back from the public hostname.

One thing left alone: `index.html` links `/capabilities.html`, which Cloudflare 308s to
`/capabilities`. It works, browsers follow it, and changing the link is a cosmetic edit to a
published page for no reader-visible gain.

## FR3 four things asked for while using it (2026-08-29)

Investigated with a four-way parallel read of the code, each investigation then checked by an
adversarial reader. Every one of the four came back `needs-work`, and the critiques were worth more
than the investigations: one falsified a proposed pty call by **running it** (`TIOCSWINSZ` on the
master before the slave is opened returns `ENOTTY` on darwin), one found the seam the investigation
said it could not promise already existed three times over in the same file, and one found the test
file the investigation proposed creating.

### FR3.1 the Ollama plan, and what it is not

`/plans ollama` said "no plans match", because there was no Ollama row. Added one.

The distinction that matters and was nearly lost: kolk **already** supports Ollama, as a local
runtime — `kolk localia`, `internal/local/*`, models running on this machine. What was asked for is
ollama.com's paid tier, which is a different thing reached a different way. Both are true at once,
and the provider wall now says so on one tile rather than growing a second Ollama.

`Sandbox: false`, alone among the provider-CLI rows. Sandbox means the vendor's CLI enforces its own
tool-execution jail — that is what `claude --permission-mode` and `codex --sandbox` are. `ollama run
--help` has no such flag, because ollama runs inference, not an agent. Claiming `yes` would have
printed a jail that does not exist into the SANDBOX column and persisted it into the connector
manifest.

`"ollama": {"signin"}` joins the login table, verified against the installed CLI (`ollama signin
--help` → "Sign in to ollama.com"). No plan-model row was added: `planBackendFor` has only
`case "claude"`, so a row claiming `Access: "provider CLI"` would be a trap that fails at the user's
first turn rather than at login.

### FR3.2 searching plans the way people describe them

"make plans search better, like when searching models."

Both filters were substring matches, but per-field: each field was tested against the *whole* filter.
So the words had to land inside one field, in the order that field prints. `kolk plans claude max`
worked only because "claude max" is verbatim the plan's name; `max claude` and `anthropic max` — a
provider and a tier, which is how anyone actually describes a plan — found nothing.

Now every word must appear somewhere in the row, in any order. For a single-word filter this is
byte-for-byte the old behaviour, because a word cannot span the space the fields are joined by, so
every existing assertion still holds. The model and settings pickers route through the same matcher,
because four pickers disagreeing about what a search means is four things to learn.

**A bug found on the way.** `tuiPlans` fed all fifteen catalogue rows into the `/plogin` picker,
including the six signed into with an API key — which `runPlanLogin` refuses outright. Those were
menu entries whose only possible outcome was an error message. The picker now offers only what the
command can act on. A `PlanSpec` with no stated `Auth` is still offered: it is a presentation struct,
and a caller filling only the display fields should still get a menu.

**The site gate caught the rest.** Adding a provider to `plans.go` fails `make site` until that
provider has a tile on the wall — which is how the duplicate Ollama tile was found immediately, and
why the existing live tile was amended instead.

### R1.9 v1.2.20 Ollama release

**Gate:** `make check` green — 2530 tests — and `go test ./... -race` clean, both run after pulling
the E1–E4 host-Ollama group rather than before.

**Publication:** commit `f7a3253` on `main`, tag `v1.2.20`, checked with
`git merge-base --is-ancestor HEAD origin/main` before tagging. Release workflow run 33277647165
passed verify and publish. Four archives plus the Cosign-signed `checksums.txt` are public, the
release is neither draft nor prerelease, and the latest redirect resolves to `v1.2.20`.

**Two sessions converged on Ollama from opposite ends and did not collide:** this one added the
plan-catalogue row and its login subcommand, while the other built host discovery, the
model-to-backend router and the host-model decoder. The rebase was clean and the merged tree passed
on the first run, which is what the E-group's separate `internal/local` files bought.
## S10 codex spawn backend — verified by a session that did not write it (2026-08-29)

**Gate:** `make check` exit 0 — **2,529 tests, 0 lint issues**, cold start 3.8 ms p50, site 155 /
surface 15 / installer 72 / spec 29 / release 24 / workflow 41 / verifier 30 / smoke 18 / plan 98.
Before it: `go build ./...` clean, and `go test -count=1 -race` green on
`internal/provider/agentcli`, `internal/cli`, `internal/provider`, `internal/shell`.

**Why this needed a second session at all.** The session that wrote S10 was driven by
`glm-5.3-flash:cloud` over the Ollama integration and was killed by its vendor mid-step —
`429 · you have reached your session usage limit` — about five minutes after `codex.go` landed. It
had written 3,701 lines across the §11 S-group and recorded **none of it** in `CHECKPOINTS.md`, so
the work existed only in a chat transcript that had already been summarised past its own context
twice. Nothing was broken; nothing was proven either. Reproducing the commands:

```console
$ go -C . build ./...
$ go test -count=1 -race ./internal/provider/agentcli/ ./internal/cli/ ./internal/provider/ ./internal/shell/
$ make check
```

**Two defects, and the difference between them is the lesson.** `make check` failed the first run on
exactly two lint issues, both in the unexercised code.

`session.go` pulled the vendor's cause out of a plan-limit failure with `err.(*providerError)`.
`Collect` returns that type bare, so the assertion worked — today. One `fmt.Errorf("…: %w")`
anywhere on that path drops the cause and leaves `claude plan limit reached: the seven-day window is
fully used` with no reason attached: a message that still reads as complete. The red test wraps a
`providerError` and asserts the cause survives; it fails on the assertion and passes on `errors.As`.
This was a latent bug.

`codex.go` returned `nil, nil` after a failed `json.Unmarshal`, which `nilerr` flags and which is
**correct** — a line that is not JSON is a version-manager shim announcing itself before the first
frame, real output on a shimmed machine, documented in `spec/testdata/foreign/README.md`. It was
written so that nothing in the code said so. Fixed with the `//nolint:nilerr` and reason that
`cmd_sessions.go` and `cmd_uninstall.go` already carry for the same deliberate skip, rather than a
second spelling of the same idea.

One was a bug; the other was correct code that could not be told apart from a bug. A gate cannot
distinguish those, which is why both stop it, and why "it compiles and it is wired" was never
evidence that this worked.

**Left open, deliberately, as S10.1b.** `scripts/capture-foreign.sh`, `internal/mockagent`'s four
fake binaries and the L0 integration test, `spec/testdata/foreign/synthetic/`, and the six
priority-1 `claude-*` fixtures. §10.3 prices priority 1 at **$0** with four of six already observed
live, so this is cheap and was passed over rather than refused — §11 sends an implementer to S3
first precisely because its fixtures were already committed.

## H0 a shared fuzzy matcher — and a scoring term that turned out to be free (2026-08-30)

**Gate:** `make check` exit 0 — **2,614 tests, 0 lint issues**, `-race` green on `internal/tui`.

The owner asked for every TUI option surface, not only `/model`, to filter live while typing and
feel like Claude Code's and Codex's own pickers. Two concrete gaps: `/model`'s full-screen overlay
has arrow-key navigation but no text filter once open, and `/config` bare has no overlay at all —
it falls through to the static CLI dump. `internal/tui/fuzzy.go`'s `fuzzyScore`/`fuzzyMatches` is
the first leaf: the one matching primitive every picker will route through, replacing
`matchesFilter`'s whole-substring-per-token matching with case-insensitive **subsequence**
matching — "cld" now finds "claude" the way "claude" itself already did — while preserving
`matchesFilter`'s own reason to exist: "claude max" and "max claude" both still find the row, since
each whitespace token is matched independently and every token must be found, in any order.

**Two design decisions were made explicit before writing code, specifically so a later reader would
not have to reconstruct why the simpler path was chosen.** Matched-character highlighting (bolding
the letters that matched, the way fzf and Claude Code's own model picker do) is deferred rather than
shipped alongside this: `writeStyled`/`viewRow` in `internal/tui/model.go` support exactly one style
per whole rendered row today, and giving them per-character spans touches code every screen region
in the TUI depends on — the same class of change that produced U0.4g's raw-terminal row-displacement
bug. And in the `/model` overlay (a later leaf, H3), left/right keeps cycling effort exactly as it
does today rather than being freed for filter-text cursor movement, so the query box only ever
appends and backspaces — zero regression to an already-shipped keybinding.

**A three-term score collapsed to two, and mutation is why.** The first draft scored a
word-boundary bonus (does the match start where a person's eye would look for it), a contiguity
bonus (do consecutive characters land next to each other), and a gap penalty (how far apart do they
land when they don't). Mutating the boundary bonus to zero failed
`TestFuzzyScoreRanksAWordBoundaryStartAboveAMidWordOne`. Mutating the gap penalty to a no-op failed
`TestFuzzyScoreRanksATighterRunAboveAScatteredOne`. Mutating the contiguity bonus to zero **failed
nothing** — because a fully contiguous run already pays zero gap-penalty, which already outscores a
scattered run's negative one. The bonus was reproducing an effect the penalty already produced for
free. Writing a test to justify keeping it would have been proving code was needed by asserting
that it was; deleting it was the honest move, and the two-term version passes the same seven tests
with nothing left unproven.

**The session's own red-first discipline slipped, and was caught before green.** The implementation
was written before its test — `fuzzy.go` existed when `fuzzy_test.go` was still being drafted. Caught
on review of the very discipline this session has been enforcing on every other leaf: the
implementation file was deleted, the test written first, `go test -run TestFuzzy` observed failing
to compile against undefined symbols, and only then was the implementation restored. Worth recording
plainly rather than quietly fixing, since the discipline only means something if slipping on it gets
named.

**Mutation verification used `go test`, not hand arithmetic**, after a hand-calculated prediction
disagreed with what a first mutation attempt actually did — the `sed` pattern's spacing didn't match
gofmt's actual output, so no mutation was applied at all, and a silently-passing suite looked
identical to a validly-caught one. Every mutation below was confirmed by `diff` against the original
before trusting its test result, and reverted to a byte-identical file after.

## H9 post-H8 hardening (2026-08-30)

**Gate:** `make check` exit 0 — **2,802 tests, 0 lint issues**, platform compilation and all
release/workflow/verifier/smoke/plan gates green; final package `-race` tests on session, shell,
provider, provider CLI, engine, TUI, and CLI green.

The first full gate after H8 exposed two real gaps. `SubscriptionModelShortcut` had become a
test-only export after every production caller moved to the plan-aware helper, and a cancelled
`LinesProcess` could kill a provider immediately from its reader while `exec.CommandContext` was
starting the provider's SIGINT → SIGTERM → SIGKILL ladder. Under scheduling pressure that skipped
SIGINT, violating the provider's graceful cancellation contract. Session path entry points now
validate IDs before joining paths and reject decoded IDs that do not match their filenames. A
cancelled reader waits for the ladder to reap the child; unrelated reader failures still kill and
reap immediately. The obsolete shortcut was removed, and the formerly empty `workflow-pin-check`
Make target now runs its existing 43-check script.

The two Codex errors are now distinguished. The current bounded `ReadSlice` provider reader has no
`bufio.Scanner` ceiling, and exact first-turn and resume invocations with `gpt-5.6-sol` succeeded
through the installed signed-in Codex CLI. `Reading prompt from stdin...` is stderr from a Codex
process that exited nonzero; it is not the current reader's large-frame error.

**Red/green:** the full gate first caught the dead export and the interrupt race; the signal test
then passed 20 normal repetitions and 10 race repetitions after the wait-for-ladder change. Session
security tests, all affected package race tests, the 43 workflow-pin checks, and the final end-to-end
`make check` are green. No commit or release tag was created here.

## H8 Codex output and subscription model selection (2026-08-30)

**Gate:** `make check` exit 0 — **2,780 tests, 0 lint issues**, platform builds and all release
workflow/verifier/smoke/plan gates green; focused `-race` tests on shell, provider, provider CLI,
TUI, and CLI green.

The first live use of the newly routed Codex plan model failed before any event reached the
translator: `bufio.Scanner` rejected a provider JSONL line above its arbitrary 1 MiB buffer and
surfaced the opaque `bufio.Scanner: token too long`. Because the same failure appeared beside
sign-in guidance, it looked like authentication had failed even though the connector was enabled.

Both one-shot and persistent provider readers now use one bounded `bufio.Reader.ReadSlice`
accumulator. It accepts lines through 16 MiB, enough for the large tool-result frames these CLIs
emit, and gives a named bounded-output error above that limit. The red reproduction also revealed
that the old failure path killed only the shell leader: a pipeline child retained stdout and made
the wait stall. Reader failures now kill and reap the whole provider process group.

Model selection had two independent gaps. Bare `/model` in the plain REPL depended on the API
catalog and gave no plan choices when that request failed, while the TUI picker emitted an effort
suffix the slash dispatcher treated as part of the model id. Bare `/model` and singular `kolk model`
now show subscription rows with exact ids, `claude-pro`/`claude-max` and `gpt-plus`/`gpt-pro`
shortcuts, and the exact sign-in command when needed. `/model <id|alias> <effort>` applies the model,
session effort, and provider backend together. Help, shell completions, welcome text, and TUI rows
use the same vocabulary; ordinary aliases such as `flash` retain their existing API route.

The race gate found one adjacent ownership defect: raw PTY output and a pending renderer frame
could write the same output writer concurrently. Runtime now shares one synchronized writer between
the renderer and attached child, preserving escape-sequence boundaries and making embedded
non-thread-safe writers safe.

**Red/green:** the large-line regression failed under the old Scanner and then passed at 12 MiB;
the over-limit regression rejects 16 MiB+1 with a clear bounded error; alias and picker-effort
tests failed before their routing changes and pass now; the existing `flash` alias regression
caught and forced the plan-alias narrowing; the CLI race test caught and forced the synchronized
writer. No release tag or commit was created here.

## H7 five ways to own the terminal, and only some of them knew about each other (2026-08-30)

**Gate:** `make check` exit 0 — **2,700 tests, 0 lint issues**, `-race` green on `internal/tui`,
release/plan/spec guards all passing.

Found while verifying a merge, not by anything failing on its own. `main` had diverged from
`origin/main` for the entire duration of this group: H0–H6 on one side, a PTY-based provider-login
feature (`RunAttached`) and new agentic/subagent orchestration on the other, both touching
`controller.go` and `runtime.go`. `git merge-tree` reported it clean — no conflict markers, the two
sides never edited the same lines — but a clean text merge is not a proof of correctness, and
reviewing the merged `runtime.go` by hand instead of trusting the green diff is what surfaced this.

Five separate places can claim exclusive ownership of the terminal's input: `Question`, `Approval`,
the `/model` picker, the `/config` picker, and now `RunAttached`'s raw PTY forwarding. Each guarded
only against the ones that already existed when it was written:

- `Ask`/`Decide` predate `modelPick`/`configPick` (H3) and were never revisited when those landed.
- `AskModel`/`AskConfig` correctly check all four overlay fields — written last, with the others
  already in front of them — but neither checks `attached`, which did not exist yet.
- `RunAttached`, new on the other branch, only refuses a *second* attach; none of the four overlay
  fields existed from that branch's perspective either.

The failure mode is a hang, not a crash. While `attached` is set, the read loop forwards raw bytes
straight to the child and never calls `HandleKey`. While a picker is open, `HandleKey` checks it
ahead of `question`/`approval`. Either way, an overlay opened on top of another exclusive state gets
no keys, ever, and blocks on its reply channel until its caller's context is cancelled — which, for
a subagent's own turn, may be a long time. The newly-merged concurrent-subagent orchestration makes
two of these five colliding a real scenario now, not a theoretical one.

The fix is the same change at all five entry points: each now refuses when *any* of the other four
are active, not just the ones that predate it. `RunAttached` keeps its own `ErrAlreadyAttached`
return rather than adopting `AskModel`'s bare bool, since that is the contract its existing callers
already depend on. Each of the six new tests runs its blocking call on its own goroutine with a
bounded timeout specifically so a still-buggy guard times out that one test instead of the whole
suite — and the failure observed really was the hang the bug describes, not a compile error. Five
targeted mutations — one per newly-added clause across `Decide`, `RunAttached`, and `AskModel` —
each caught by exactly the test written for it, all reverted byte-identical.

## H6 both filter boxes silently dropped a paste (2026-08-30)

**Gate:** `make check` exit 0 — **2,643 tests, 0 lint issues**, `-race` green on `internal/tui`.

The composer's own `Editor.Update` has always treated `KeyText` and `KeyPaste` as the same act of
adding text (`case KeyText, KeyPaste: return EditResult{Changed: e.insert(...)}`). H3's and H4's
filter-box key handlers wired only `KeyText`. A model ID or setting key pasted into either overlay's
search box did nothing at all — the key fell through the switch to the default no-op branch.

Red: `TestModelPickerFiltersOnPasteTheSameAsTyping` and its config-picker twin, both sending
`Key{Kind: KeyPaste, Text: "..."}` and asserting the same filtered result typing the same text would
give. Both failed with the filter still empty. Green: `case KeyText, KeyPaste:` in both overlays'
switches, matching the composer's own contract exactly. Mutation on both: removing `KeyPaste` again
fails only the paste test and leaves the typing test green, confirming each test proves what it
claims to and nothing more.

## H5 infrastructure that named its own reason for existing, then went unused (2026-08-30)

**Gate:** `make check` exit 0 — **2,641 tests, 0 lint issues**, `-race` green on `internal/tui`.

Found by re-reading H2's own commit, not by anything failing: `scrollWindow` was justified in the
same sentence that named "a future /model filter box and a future /config picker" as the reason it
existed. Both shipped in H3 and H4 without ever calling it. `filteredModelIndices`/
`filteredConfigIndices` narrow and rank a catalog on every keystroke, but the line-builders still
rendered every surviving row — a settings list or model catalog longer than the terminal would
overflow it the moment either overlay opened with no filter typed yet, exactly the
worse-than-arrow-keys failure this whole group exists to fix.

Nothing tested this because nothing was asked to: H3's and H4's own tests all used two- or
three-row lists, so the gap was invisible to every test either leaf actually wrote. The same shape
as H0's dead scoring term and H3's marker-reset bug — a real gap survives not because it is hard to
catch, but because coverage never looked at the case that would reveal it.

The fix mirrors the suggestion dropdown exactly: `modelTop`/`configTop` fields track the first
visible row via `scrollWindow` on every key that moves the marker or changes the filtered set, and
the line-builders slice to `c.windowSize()` rows with the same `"  ↑"`/`"  ↓"` indicators — the same
fixed window size the suggestion dropdown already uses, not one derived from the terminal's actual
height. `Question` is untouched on purpose: a fixed, small, model-proposed menu, never a searchable
catalog, and never in this leaf's scope.

One red test was red for a mistaken reason before it was red for the right one: the first version
undercounted how many `KeyDown`s it takes to walk from row 0 to the last of fifteen rows — caught by
reading the failure output before trusting it as a mutation-proof.

## H4 the literal ask, and the one place its answer had to differ from /model's (2026-08-30)

**Gate:** `make check` exit 0 — **2,639 tests, 0 lint issues**, `-race` green on `internal/tui` and
`internal/cli`.

Bare `/config` fell straight through to the non-interactive dump `kolk config` itself prints.
`ConfigPicker` gives it the overlay `/model` already has: `filteredConfigIndices` filters and ranks
`SettingSpec` rows through H0's `fuzzyScoreFields`, the twin of H3's `filteredModelIndices`, and the
key handling — type to filter, Backspace to edit, Escape clears-then-closes — is deliberately
identical in shape, so learning one picker in this app does not mean learning a second rulebook for
the other. `tuiSettings(a)`, which already built this exact row shape for the inline `/config`
suggestions, feeds the picker too — no new CLI-side data plumbing needed.

**The one place it could not just copy /model: what Enter does.** `/model`'s Enter answers with a
complete command; `/config`'s cannot, because a setting still needs its value typed and no picker
should guess it. `resolveConfigPicker` calls the identical two lines `completeSuggestion` already
uses for the inline dropdown's Tab-completion — `c.editor.setDraft(...)`, `c.screen.SetDraft(...)`
— rather than inventing a second way to say "a setting was chosen." Wiring the CLI side is one
`else if` beside the existing `/model` check, because `AskConfig` mirrors `AskModel`'s blocking
contract exactly, including the mutual-exclusion guard now extended in both directions.

**A second red-first slip, corrected the same way as the first one this session made.** The CLI
wiring was written and working before its two tests existed, so they passed on arrival — never
observed failing for their own reason. Caught by the same self-check applied to every other leaf:
mutating away each test's exact claim (force the bare-`/config` guard to always refuse; loosen the
args-guard to a prefix check) confirmed both fail for precisely the reason they exist, before
either was trusted.

**A genuine data race, not a flake.** `internal/tui`'s own picker tests read controller state
directly under its lock because they live inside the `tui` package; a test in `internal/cli` cannot
reach that private field, and polling it without the lock raced `AskConfig` mutating the same state
from the picker's own goroutine — caught by `-race`, not by inspection. Fixed with
`Runtime.ConfigPicker()`, a thin locked passthrough mirroring the existing `Snapshot()`/`SetStatus()`
pattern, rather than working around the race inside the test. Ten repeated `-race` runs after the
fix, all clean.

## H3 a row's identity and its screen position stop being the same variable (2026-08-30)

**Gate:** `make check` exit 0 — **2,632 tests, 0 lint issues**, `-race` green on `internal/tui`.

The `/model` overlay could always be arrowed through; it could not be typed into. `c.modelIndex`
now indexes a filtered, ranked view of `c.modelPicker` — recomputed by `filteredModelIndices()`
from H0's `fuzzyScoreFields` on every keystroke — instead of the catalog itself, and typing or
Backspace narrows or widens that view live.

**The bug worth naming: `KeyLeft`/`KeyRight` mutated `c.modelPicker[c.modelIndex]` directly**, which
was only ever safe because the displayed order and the catalog order were the same order. Once a
filter can show a different row at index 0 than the catalog's own row 0, that line turns the
*wrong model's* effort — silently, since both reads succeed and nothing panics unless the row it
happens to hit has no `Efforts` at all. The fix keeps `modelPicker` as the one source of truth and
reaches it only through `c.modelPicker[indices[c.modelIndex]]`. Mutation: revert to the direct
index, and turning the dial on a single filtered claude row silently turns "vendor/mock"'s absent
dial instead — the claude row's effort never moves, caught by exactly one test and none of the
pre-existing ones, which is the point: the bug is specific to filtering, not a general regression.

**A second bug in the same family, caught only because a test went looking for it.** Move the
marker down an unfiltered list, then type a filter that narrows the list below the marker's raw
position, and `indices[c.modelIndex]` reads past the end of a list that just got shorter. The reset
line that prevents this already existed when the leaf was written; what didn't exist was a test
requiring it, and mutating it away passed the whole suite silently. Same lesson H0 already taught
with its dead scoring term: a mutation surviving is a claim about missing coverage, worth chasing
down rather than shrugging off because the rest of the suite stayed green.

Escape backs out one step — clears an active filter first, closes the overlay only once there is
nothing left to clear — matching fzf and the rest of this group's own stated aim, implemented
exactly as the owner scoped it before any of H's code existed rather than re-litigated here.

## H2 two small pieces, not a shared skeleton — the plan changed on contact (2026-08-30)

**Gate:** `make check` exit 0 — **2,627 tests, 0 lint issues**, `-race` green on `internal/tui`.

The scoped plan for this leaf was an embedded `*Editor` as a filterable overlay's query line,
reusing its existing rune buffer. Wrong, on contact with the keys `Editor` claims: `Up`/`Down` do
history navigation and vertical cursor movement there, and `Left`/`Right` move a text cursor — but
a filterable overlay's `Up`/`Down` mean "select the next row", and `/model`'s `Left`/`Right`
already mean "cycle this row's effort," by the owner's own decision earlier in this group. There is
no cursor position left for `Editor` to move and no history for it to navigate. Wrapping it and
disabling most of what makes it `Editor` would not be reuse of a rune buffer; it would be carrying
a multiline, history-aware input type into a role obligated to refuse nearly everything it does.
`filterBox` is fifteen lines — append text, remove the last rune, report whether removing one did
anything — because that is the actual size of a query line that only ever appends and backspaces.

**No shared overlay skeleton either, for the same reason `ModelPick` and `Question` already don't
share one.** This codebase has no generic container anywhere (checked: no `[T any]` under
`internal/`), and the two existing pickers are already separate concrete types despite looking
alike — their own row shape, their own key handler, their own line-builder. What a future `/model`
filter box and a future `/config` picker actually share is not the row list, which differs by
picker, but two pieces that don't: the query buffer, and the "scroll the least amount that keeps
the selection visible" arithmetic every windowed list needs regardless of what it lists.

**The second piece already had a body; it just didn't have a name yet.** The suggestion dropdown's
`showSelectedSuggestion` had this exact rule inlined. Writing a second, textually identical copy for
the next overlay instead of naming the first one and calling it twice is the specific duplication
the refactor gate exists to catch. `scrollWindow(selected, top, window)` is that rule as a pure
function of three integers; `showSelectedSuggestion` now calls it. The regression net is the
existing thirty-row scroll test, unchanged and still green, since the arithmetic did not move —
only where it lives did.

## H1 a field join for fuzzy search reopened the bug the join was meant to stop (2026-08-30)

**Gate:** `make check` exit 0 — **2,623 tests, 0 lint issues**, `-race` green on `internal/tui`.

Every list-filtering surface in the TUI — slash commands, `/model`, `/plogin`, `/config`,
`@`-mentions — now routes through H0's `fuzzyScore`, ranked by score instead of catalog order.
`matchesFilter` is deleted outright: all three of its call sites moved, so there was nothing left
to leave behind for someone to forget was dead.

**Nine of ten new tests were the expected shape.** A query whose letters are a scattered
subsequence rather than one contiguous run now finds the row a literal-substring match could not —
`/cfg` finds "config", `@mdl` finds "model.go". The tenth went red on an already-passing suite,
which is the more useful kind of red: `/config eff` matched "auto_restart_after_update" as well as
"effort".

**The cause was inherited, not introduced.** `SuggestSettings` has always joined a setting's key,
summary and value with spaces into one haystack before matching — `matchesFilter`'s own design.
That join carries a hidden assumption: a query, once split into whitespace tokens, will never find
a match by threading through the seam between two unrelated fields. Literal substring matching
keeps that assumption true almost by accident, because a real cross-field literal run barely
happens in natural text. Subsequence matching breaks it outright: `auto_restart_after_update` and
`restart into the new version after an update` each carry exactly one `f`. Joined, "eff" is a valid
subsequence — an `e` and an `f` from the key, a second `f` borrowed from the summary three fields
later. Nothing about the setting says "effort"; the letters just lined up once concatenation made
that possible.

**The fix could not just search fields one at a time, because a legitimate feature depends on
crossing them.** `SuggestPlanLogins` needs "anthropic max" to find a plan whose provider is
"anthropic" and whose name is "Claude Max" — one query, two tokens, two different fields, by
design. So the fix is not "never let a query cross a field boundary" but "never let one *token's*
subsequence cross one" — `fuzzyScoreFields` tries every token against every field independently
and keeps whichever field scored that token best, rather than concatenating fields before matching
at all. Cross-token, cross-field distribution survives; cross-field spanning inside a single
token's own subsequence does not. `fuzzyScore` is now `fuzzyScoreFields` called with one field,
removing a second copy of the same token loop rather than keeping two in sync.

**A malformed mutation earned its own line in the record instead of a quiet redo.** Proving the
field-isolation mattered meant reverting `fuzzyScoreFields` to call `fuzzyScore` on the joined
string — except `fuzzyScore` had just been rewritten to delegate *back* to `fuzzyScoreFields`,
turning the "mutation" into infinite mutual recursion and a stack-overflowing test run rather than
a result. Not a finding; a broken experiment, discarded and redone by inlining the join directly
so the mutation could actually run to a verdict.

**Seven mutations, one per call site plus the fix itself, all reverted to byte-identical diffs.**
Each isolated to its own surface: reverting `SuggestModels`' wiring failed only its two tests,
reverting `SuggestCommands`' failed only its one, and so on — confirming the leaf did not
accidentally let one picker's behavior leak into another's just because the code looks similar.

## S10.2 a fixture nobody replayed hid a dead code path (2026-08-29)

**Gate:** `make check` exit 0 — **2,531 tests, 0 lint issues**, cold start 3.2 ms p50.

**The find came from asking a bookkeeping question, not a debugging one.** While correcting the
fixture README (S10.1a) the obvious next question was which tests replay these files. The answer was
none. `claude-plain.ndjson` and `claude-tool-use.ndjson` appear in exactly one place in the tree — a
filename list in `protocol/contract_inventory_test.go` that asserts they exist. Their own README
says they exist so the translator can replay real vendor output *"offline, forever"*. The codex half
of the same package does it properly, replaying all three of its fixtures in six places.

```console
$ grep -rn "claude-plain\|claude-tool-use" internal/ protocol/
protocol/contract_inventory_test.go:22:  "testdata/foreign/claude-plain.ndjson"
protocol/contract_inventory_test.go:23:  "testdata/foreign/claude-tool-use.ndjson"
```

**The bug that hid behind it.** The vendor nests `rate_limit_event` under `rate_limit_info` in
camelCase; `wireFrame` declared the fields flat and snake_case at the top level. `jq` on the
committed capture settles it in one line:

```console
$ jq -c 'select(.type=="rate_limit_event")' spec/testdata/foreign/claude-plain.ndjson
{"type":"rate_limit_event","rate_limit_info":{"status":"allowed_warning","resetsAt":1787731200,
 "rateLimitType":"seven_day","utilization":0.78,…},…}
```

So `frame.Status` was `""` on every real frame, the status check dropped it, and two things that
look implemented were not: the plan warning never reached the user, and `s.rejectedLimit` was never
set — leaving `classifyLimitFailure` unreachable against real vendor output. A user hitting their
Claude plan limit got a bare "credit balance too low" rather than the window and its reset time.
The wrapped-cause fix made under S10 hours earlier was, against a real machine, repairing a path
nothing could enter.

**Five tests asserted the invented shape and passed.** Hand-written flat snake_case JSON across
`translate_test.go` and `session_test.go`, testing this package's assumption against itself. They
have been moved onto the shape the vendor sends. This is A33.1's vacuity lesson from the other
direction: there the fixture was too easy to fail, here the fixture was never opened.

**Mutation, because a green test proves nothing about a test written after the fix.** Disabling the
nested branch with `if false &&` fails three tests — the fixture replay, the rate-limit projection,
and `TestClaudeSessionWarnsThenClassifiesThePlanLimit` — confirming the session-level path is
genuinely covered and not merely adjacent. `translate.go` was diffed byte-identical against a
pre-mutation copy afterwards.

**The flat spelling is kept, and pinned.** No vendor frame has ever carried it, so it is evidence of
nothing — but a rate-limit frame this package cannot read is a plan limit the user never hears
about, and an extra tolerated spelling costs four lines. It has its own test so that it stays a
decision someone can find and delete, rather than a shape that merely still happens to decode.

## S10.1d7 async stdin — the pipe was reporting itself instead of the child (2026-08-29)

**Gate:** `make check` exit 0 — **2,544 tests, 0 lint issues**, `-race` green on `internal/shell`.

Amendment A6 wants an asynchronous stdin write that ignores `EPIPE`, and its own sentence is the
leaf: *"a 200 KB prompt against a child that exits on a bad flag blocks past the 64 KiB pipe buffer
and reports 'broken pipe' as the cause, discarding the real diagnosis."*

A diagnosis bug, not a plumbing one. The child has already said what is wrong — `claude: unknown
flag --nope` — and it waits in stderr for the reader, which S10.1d1 bounded and the exit path
reports. `Send` wrote synchronously and returned first, so the turn failed with a symptom and the
sentence the user needed was never printed. Red:

```
Send reported writing provider request: write |1: broken pipe
```

**The write error is not returned at all, rather than ranked below the exit code.** A6 says it may
never outrank the exit code and stderr. Ranking implies a comparison every call site has to get
right; never producing the error deletes the comparison. The reader owns diagnosis.

**One writer goroutine, not one per Send.** This is a line-delimited protocol, so ordering is part
of the contract and N goroutines racing on a pipe do not preserve it. A buffered channel with a
single consumer keeps sends FIFO while letting `Send` return before the child has read anything.

**A discarded mutation, recorded because throwing it out was the point.** The first attempt at
restoring synchronous behaviour left a `select` whose only remaining case was `<-p.exited`, so
`Send` blocked forever against `cat` and the run was killed at the timeout. A hang is not evidence
about the code — it is a broken experiment, and counting it as "the mutation was caught" would have
been self-deception dressed as rigour. Re-run with the exact pre-fix write, it fails the new test
with the original message.

## S10.1d6 the drain was reading the receipt and throwing it away (2026-08-29)

**Gate:** `make check` exit 0 — **2,543 tests, 0 lint issues**, `-race` green.

§2.5 starts the cancel ladder at SIGINT for one stated reason: the vendor still produces a `result`
frame, so a cancelled turn is accounted rather than a hole in the dashboard. Three leaves went into
making that frame exist and arrive. `abandonTurn` was already draining it, looking only for the
completion event to resynchronise the stream, and discarding everything else — so the benefit the
ladder was built for was never actually collected.

**The second defect is worse and has nothing to do with cancellation.** `chargeTurn` converts the
vendor's *running session totals* into a per-turn delta by rebasing `s.spent*` on every report. An
abandoned turn never charged, so those totals stayed stale and the next turn's delta silently
absorbed the abandoned turn's usage. Cancel a turn, retry immediately, and the cancelled turn is
billed twice — once invisibly, once inside the retry. The test pins both halves:

```
next turn cost = 0.8, want only its own share (0.3)
```

That is the mutation output from removing `chargeTurn` while keeping the reporting fix — the
plausible half-fix, since reporting the cancelled turn and *charging* it are separable and only the
first is visible in a returned meta.

**B12.11 is amended rather than left standing.** Its entry read "a session turn records its own cost
and tokens, not the provider's running totals" without qualification. That was true only of turns
that completed. Gate 8's job is to notice when a leaf makes an older claim finally true, or reveals
it was never quite true, and this was the second.

**Not recovered, deliberately: the partial message.** The drain collects accounting only. The turn
failed and still says why; returning half an answer as if it were an answer is §1.2's `Truncated`
and A4's flattening rule, and is not decided here. `Collect`'s own error on this path is discarded
for the same reason — the turn already failed, `cause` is the diagnosis, and a parse error from a
stream interrupted mid-flight would replace it with a symptom.

## S10.1d5 (part) saying a conversation was retired, and knowing when not to (2026-08-29)

**Gate:** `make check` exit 0 — **2,542 tests, 0 lint issues**, `-race` green.

S10.1d4 made the retirement safe and left it silent. The vendor has lost its own record of the
session and nothing said so.

**The wording is the decision.** §2.5 names this warning `WarnHistoryLost`, and taken literally that
is the wrong thing to tell the user: nothing of theirs was lost. `promptFromMessages` replays the
entire conversation every turn, so kolk's transcript is intact and the vendor's copy is the only
casualty. The line reports what changed — the next turn starts a fresh conversation, your transcript
is intact — instead of announcing data loss that did not occur. A warning that overstates itself is
one people learn to skip, including on the day it matters.

**Silence is a feature with its own test.** §2.5 marks a user cancellation `Silent:true`. Someone who
just pressed Ctrl-C knows why the provider stopped, and the notice would appear on *every*
cancellation, bolted onto the thing they deliberately did. "Does not appear" is invisible in a test
that only asserts presence, so it gets its own — and the mutation (announcing unconditionally) fails
it with the whole unwanted line printed in the failure.

**Routed through `onToken`, not `watch`.** `watch` sets `streamed`, which decides whether a turn may
be retried, and a notice is not half an answer. Keeping the trail off that flag preserves what the
retry logic needs `streamed` to mean.

**The typed code is deliberately absent.** `provider.Meta` has no warnings field — §2.6's amendment
A2 is unbuilt, and A7's three `Warn*` codes with it. Minting a private warning vocabulary inside
`agentcli` would create exactly the second vocabulary those amendments exist to prevent. Prose
through the existing trail channel is the honest interim, recorded as `[~]` rather than ticked.

## S10.1d4 a hard exit retires the conversation — and the bug mutation found in the fix (2026-08-29)

**Gate:** `make check` exit 0 — **2,540 tests, 0 lint issues**, `-race` green on `agentcli` and
`shell`.

§2.5's starred rule: a SIGTERM/SIGKILL exit invalidates the vendor conversation, because the vendor
**continues an unfinished turn** on `--resume`. So resuming after a hard exit lets it silently
execute the tool calls kolk already told the user were cancelled — editing files after a "cancelled"
turn. S10.1d3 gave the vendor its chance to finish; nothing acted when it did not take it. Red was
the second turn spawning with `--resume <same handle>`, printed in the failure.

**Retiring the handle costs nothing.** `promptFromMessages` serialises the whole conversation every
turn, so kolk replays its own transcript regardless of what the vendor remembers. That is what made
it right to ship the correctness half alone and split §2.5's `<prior-conversation>` label and
`WarnHistoryLost` out as S10.1d5 — a notification gap should not hold up the fix that stops files
being edited after a cancellation.

**The predicate was wrong, and only mutation testing says so.** `exitedHard` first excluded SIGINT,
reasoning from §2.5's "SIGINT ends the turn gracefully and still produces a result frame":

```go
return status.Signal() != syscall.SIGINT   // the wrong line
```

Deleting the exclusion **failed no test**. The branch was unreachable: the test meant to cover it
used a child that exits *cleanly* after SIGINT, whose wait status is not signalled, so the
comparison never ran.

Reading it again with that fact in hand showed the line was not just dead but wrong. **A process
that handles a signal is never signalled** — it exits with a code of its own choosing. A signalled
status means no handler ran, so there is no result frame and the turn is unfinished, and that is as
true of SIGINT as of SIGTERM. The exclusion would have called a SIGINT-killed vendor resumable,
which is precisely the failure the rule exists to prevent. `mockagent.KilledByInterrupt` — no traps
at all, so SIGINT's default action kills it — now covers the branch, and reinstating the exclusion
fails a test where before it failed none.

The lesson is not "write more tests". It is that a mutation surviving is a *claim about coverage*
worth chasing to its source, because the uncovered line is disproportionately likely to be the
wrong one. Two of the four leaves in this loop have now had a defect found this way.

## S10.1d3 the cancel ladder, and the fake vendors that make it provable (2026-08-29)

**Gate:** `make check` exit 0 — **2,536 tests, 0 lint issues**, `-race` green on `internal/shell`.

Cancellation went straight to SIGKILL; §2.5 says start at SIGINT. The reason is not politeness. The
vendor documents that SIGINT ends the turn gracefully and **still produces a `result` frame**, which
carries the turn's accounting. And the starred rule is heavier: a SIGTERM/SIGKILL exit *invalidates
the vendor session*, because the vendor resumes an **unfinished** turn on `--resume`. Killing first
risks the vendor later executing tool calls kolk already reported as cancelled, editing files after
a "cancelled" turn. This was a correctness bug dressed as a manners bug.

**`internal/mockagent` finally earned its place.** Two leaves ago it was deliberately not built,
because `sh -c` and `cat` were reaching the defects without it. This leaf is where that stopped
being true: no stock POSIX tool ignores SIGINT on request, so escalation cannot be observed without
a child written to ignore it. Two fakes — one exits on SIGINT, one traps it and leaves on SIGTERM —
each appending received signals to a log. **The log is the evidence**, because an exit status cannot
tell the rungs apart once a child chooses its own exit code. Only the two kinds this leaf needed
exist; the write-end holder arrives with the drain that needs it.

**The race detector found a bug in this leaf's own design.** The graces are variables so a test can
walk three rungs in 0.17 s instead of seven seconds, and the ladder goroutine read them while a test
adjusted them:

```
WARNING: DATA RACE
  exec_unix.go:82  (ladder goroutine reading sigintGrace)
  ladder_test.go:22 (test writing it)
```

Fixed by capture rather than by locking: the schedule is read on the goroutine that starts the
child. The graces belong to the child **as configured at spawn**, not to whatever the package holds
when cancellation lands — which is also the more truthful model.

**Mutation:** starting the schedule at SIGTERM fails both tests, reporting `[TERM]` where
`[INT, TERM]` belongs. That is the §2.5 violation verbatim.

**A test that taught POSIX rather than kolk.** `TestLinesProcessCancelKillsTheWholeProcessGroup`
started failing once the ladder existed: its grandchild is `sleep 30 &`, and POSIX makes a
background job in a non-interactive shell **ignore SIGINT**. It really does survive rung 1 and die
on rung 2. The test was right and the ladder was right; the expectation had been written when
cancellation meant an immediate SIGKILL.

**The arch gate rejected the first draft** for comparing `runtime.GOOS`, which
`docs/plan/02-architecture.md` §8 forbids in favour of build-tagged files. Rightly: the split is now
`mockagent_unix.go` and `mockagent_windows.go`, and the Windows one **refuses** rather than faking a
child, because a green signal-ladder test on a platform whose `groupChild` is a documented no-op
would mean nothing.

**Recorded as still open, not ticked — S10.1d4, and it is the dangerous one.** The ladder now gives
the vendor its chance to produce a `result`; nothing yet acts on the case where it did not. Honouring
§2.5's starred rule needs `agentcli` to mint a fresh `--session-id` after a hard exit and replay
kolk's own transcript as a labelled `<prior-conversation>` prelude with `WarnHistoryLost`. Until
that lands, a `--resume` after SIGTERM/SIGKILL can still let the vendor continue the unfinished turn.

## S10.1d2 (part) the long-lived child gets the rule the one-shot already had (2026-08-29)

**Gate:** `make check` exit 0 — **2,534 tests, 0 lint issues**, `-race` green on `internal/shell`,
windows/amd64 cross-build green.

`command()` has put every one-shot in its own process group since the beginning, kept honest by
`TestTimeoutKillsTheWholeProcessGroup`. `StartLinesProcess` — the child that lives for the whole
session rather than one command — had neither `Setpgid` nor a group-aware cancel. The rule matters
*more* here: running the vendor's own tool loop is the premise of this backend, so whatever it
starts is kolk's grandchild, and `exec.CommandContext`'s default cancel signals only the leader.

**The test runtime is the measurement.** Red: 30.01 s, because the orphaned `sleep 30` held the
pipe and the deferred `Close` waited on it. Green: 0.04 s. A cancellation that takes 750× the
cancel is not a cancellation — the same observation the Run-path test already records.

**Mutation:** dropping `Setpgid` while keeping the `Cancel` hook restores the 30 s failure, because
`killGroup`'s negative pid then names no group and falls back to killing the leader alone. That is
the plausible half-fix, and it is caught.

**Windows is worse and says so.** `groupChild` is a no-op there for the reason `command()` already
gives — grouping needs a job object, which A13 owns — so a persistent provider child leaks its
grandchildren. Recorded in `exec_windows.go` beside the existing note.

**Deliberately not closed, and marked `[~]` rather than ticked.** §2.5/P6 wants a bounded 3 s drain,
then a **ladder** — SIGINT first, escalating — then closing the stdout **read end**. Today
cancellation goes straight to SIGKILL. P6 names the hang the rest prevents and this leaf does not:
a background `Bash` grandchild inherits the stdout write end, so an unbounded drain never sees EOF
and hangs the CLI after a complete answer. Testing that honestly needs a child holding the write end
and a child that ignores SIGINT, which is the concrete job `internal/mockagent` exists for — and the
reason it was right not to build it speculatively two leaves ago.

## S10.1d1 the stderr ring — a session-long buffer nobody was emptying (2026-08-29)

**Gate:** `make check` exit 0 — **2,533 tests, 0 lint issues**, cold start 3.2 ms p50, `-race`
green on `internal/shell`.

S2 asks for a stderr **ring**; `StartLinesProcess` had a `bytes.Buffer`. B12.5 made this process
persistent — one child serves every turn of a session — so that buffer was appended to for the whole
life of the session and never drained. A vendor that narrates to stderr grows kolk's memory for as
long as somebody keeps working.

**The visible half was worse than the leak.** On a failed exit the entire buffer was interpolated
into the error string that reaches the terminal and the transcript:

```go
err = fmt.Errorf("provider process exited unsuccessfully: %s: %w", stderr.String(), waitErr)
```

A chatty vendor turned one failed turn into as much output as it had ever written, with the line
that says *why* — the last one — at the far end of it.

**Keeping the tail is the whole design.** The ring discards the head and names the elision, because
"the last 8 KiB" and "all of it" send a reader to different next questions and the text alone cannot
tell them apart. 8 KiB holds a stack trace or a login refusal comfortably.

**The mutex is load-bearing.** `os/exec` writes stderr from its own goroutine while the reader
goroutine reads it at exit; a `bytes.Buffer` across that boundary races only when a child is chatty
at the moment it dies, which is the flavour that survives CI for months.

**Mutation:** keeping the head — `r.buf = r.buf[:stderrRingBytes]` — is the plausible wrong
implementation, and the test reports `noise line 0` retained with the cause gone. Reverted and
re-verified.

**`internal/mockagent` was not built, deliberately.** S2 names four fake binaries, but this package's
tests already drive real children through `sh -c` and `cat`, and that reached the defect without a
new package. It earns its place when S10.1d2 needs a child that ignores `SIGINT`, and not before.

**Gate 8, and the part that stings.** The walk-back found nothing promising the flat shape — because
`04-subscription-backends.md` had it right the whole time. It names `rate_limit_info.utilization`
twice, at §7.3's dashboard column and again at §11, and even records *"0.78 of the seven-day window
in both fixtures"* — the exact number this checkpoint's test now asserts. So this was not a spec gap
and not vendor drift. It was implementation drift away from a correct spec, invisible because the
tests were written from the same assumption as the code and the one artifact that disagreed —
the captured fixture — was never opened by anything. Two independent records were right and the
third was wrong, and nothing compared them.

### R1.10 v1.2.21 host-Ollama release

**Gate:** `make check` green — 2607 tests — and `go test ./... -race` clean, both on the merged
tree: the other session's 14 unpushed commits rebased onto the E series, three conflicts resolved
by hand, and a pre-release review confirming all three preserved their intent.

**Publication:** commit `352fdee` on `main`, tag `v1.2.21`. Release workflow run 33287783208
passed verify and publish. Four archives plus the Cosign-signed `checksums.txt` and its Sigstore
bundle are public, the release is neither draft nor prerelease, and the latest redirect resolves to
`v1.2.20` — it still read `v1.2.20` for the first minute after publication, which was propagation
and was re-checked rather than recorded.

**Two things the release almost shipped wrong, both caught before the tag.** macOS CI failed on the
cancel ladder: the mock vendors looped on a `sleep` child, and macOS's `/bin/sh` re-raises SIGINT
on itself when a foreground child dies of it, so a trap that said `exit 0` read as a hard exit; the
mocks now block in `read`, a builtin with no child. And the pre-release review found a kolk-started
Ollama was killed the moment the request that started it ended — `StartManagedProcess` is an
`exec.CommandContext`, and the test fake never honoured its context — so the server now starts
detached from the caller, and a fake that does honour its context pins it. Six sentences the code
no longer honoured went with it, and the four catalogue tests `a34.6` dropped without saying so
are restored.

**Tagged at the head, not the release commit.** `chore(release): v1.2.21` was two fixes behind by
the time CI was green; a tag on it would have shipped the macOS-broken fixture and the
request-bound server.

### FR3.3 the login happens inside the session

"i dont want to login outside kolk. all need to be inside the same session."

Then, from a real run, the reason it had become urgent:

```
❯ /plogin anthropic Claude Max
Signing in to Claude Max — a separate terminal window is opening for claude.
plan login error: no terminal emulator found to open a login window; set $TERMINAL
```

**The window path cannot work on a stock macOS at all.** `LoginWindow` searches `$TERMINAL`,
`$TERM_PROGRAM` and a list of emulator binaries; Terminal.app and iTerm are `.app` bundles, not
executables on `PATH`, so the search finds nothing and the login fails outright. The other branch —
defer the login, end the session, run it after the screen is down — was not reachable in production
anyway, because `newApp` always sets `handoverWindow`.

**Why the child could not simply run in the session.** `Runtime.Run` owns `os.Stdin` from a read
goroutine while the terminal is in raw mode, and `Handover` gave the child that same descriptor. Two
readers on one fd, each taking half the keystrokes.

**A pty, and one reader.** The child gets a terminal of its own that kolk owns both ends of. The read
goroutine stays the only reader on the real terminal and *forwards* raw bytes to the pty while a
child is attached — nothing is decoded on the way through, so a password typed at a vendor's prompt
cannot also be interpreted as one of kolk's keys, and kolk remains a wire rather than a reader.

Zero cgo, `golang.org/x/sys` only, and it lives in `internal/term` because `internal/arch` permits
that import in exactly one package. Everything above receives `*os.File` and never learns which
ioctl opened it. `pty_other.go` returns `ErrNoPTY` so windows/amd64 still compiles for release, and
the window and handover paths remain as fallbacks.

**Two things verified by running them rather than by reading a man page:**

- *The size must be set after the slave is opened.* An earlier design sized the master immediately
  after unlocking it, which on darwin returns `ENOTTY` — a call that looks correct and silently is
  not. `TestAChildOnThePTYSeesARealTerminal` asserts the child reports `30 100`, so a regression here
  fails rather than producing an invisible zero-sized terminal.
- *The name comes from `Minor(rdev)`, not `TIOCPTYGNAME`.* The naming ioctl wants a 128-byte buffer
  and reading it back would need `unsafe`. The device number gives the same answer with neither cgo
  nor unsafe.

**A data race the detector caught in the new code.** `RunInSession` closed the master by clearing
`pty.Master` while both copy pumps were reading that field. `make check` does not run `-race`, so it
passed every gate; `go test ./... -race` failed three tests immediately. The master is now held
through a local, and the struct is never written while a pump is alive.

**The keyboard pump is deliberately not joined.** It is parked in a read on the session's terminal,
which does not unblock when the child exits — waiting for it would hang the login until the user
happened to press a key. `TestItReturnsWithoutWaitingForAKeystroke` pins that.

### R1.10 v1.2.22 in-session-login release

**Gate:** `make check` green — 2625 tests — and `go test ./... -race` clean.

**Publication:** commit `ba40df3` on `main`, tag `v1.2.22`. Release workflow run 33288720527 passed
verify and publish. Four archives plus the Cosign-signed `checksums.txt` are public and the latest
redirect resolves to `v1.2.22`.

**The first attempt failed the gate, and the release gate is the reason it was caught.** Run
33288587029 failed at `verify`, on a test written in this session:
`TestALoginRunsInsideTheSessionOnItsOwnTerminal` asserted the child reported `/dev/tty`. A pty slave
is `/dev/ttysNNN` on darwin and `/dev/pts/N` on linux, so the assertion described the machine it was
written on rather than the behaviour it meant to check. Everything ran green locally; nothing was
wrong with the code.

The fix asks `tty` the actual question — the output must name a device and must not be "not a tty" —
and the two sibling tests in `internal/term` and `internal/shell` carried the same trap and were
hardened with it. Worth keeping: a pty test that names a device path is testing an operating system,
not a program. CI also proved `/dev/ptmx` is available in the runner, since the failure was the
assertion rather than the allocation.

The tag was deleted and recreated on the fixed commit rather than left pointing at a build that
never published.

### FR4.1 the selected model is a ceiling

Asked for while designing agent mode over a subscription:

> "never use a superior model than selected without asking thats needs to be coded... not asked to
> the model. for example if i select sonnet model, and select agentic, only sonnet and haiku have to
> be available. not opus or fable... and the same for other vendor subs connections"

**The rule.** Orchestration routes *downward* freely — that is what the slots are for, and running a
commit or an mkdir on the cheapest model is how a subscription lasts the day. It must never route
*upward*. Selecting Sonnet makes {Sonnet, Haiku} the entire reachable set.

**Coded, not prompted.** "that needs to be coded... not asked to the model" is the load-bearing half.
A system-prompt line saying "prefer cheaper models" is a request, and a model reading it may decide —
reasonably — that this particular task deserves the strong one. A filter over the candidate set is a
guarantee, and a spending limit has to be a guarantee.

**Applied at one point.** `modelForKind` was split into `routeKind` (the choice) and `modelForKind`
(the choice held to the ceiling), so every branch — configured slot, fast lane, catalogue ranking,
effort model — passes through `underCeiling`. A ceiling with an exception is not a ceiling, and the
next branch someone adds would not know it was supposed to ask. A configured slot normally beats
every ranking; it does not beat this, because the slot was configured once and the model was selected
just now.

**Ranked per vendor**, from what each vendor says about its own models: Claude's picker calls Fable
"most capable", Sonnet "efficient for routine tasks", Haiku "fastest for quick answers". Codex and
Gemini have their own ladders. Matching is by prefix, so `claude-sonnet`, `claude-sonnet-5` and
`anthropic/claude-sonnet-4` all land on one rung.

**Two deliberate refusals to act.** A model on no ladder is never clamped — a ceiling that guessed
would be worse than one that admits it does not know. And a ceiling does not reach across vendors: a
Claude ceiling says nothing about a codex model, because that is a different bill, and silently
rewriting a model configured for another provider would be a surprise of its own.

**Made visible.** Entering agent mode now prints what the run may use and says the selection is the
ceiling. A limit nobody can see is one people find out about by being surprised. Nothing is printed
for an unranked model or for a user already on the cheapest rung, because neither line would say
anything true and new.

### FR4.2 a test that read the maintainer's own config

`TestSlashUpdateReportsRestartAndKeepsSessionAlive` began failing locally while passing on CI.

`replFixture` built its `app` directly and never called `isolateHome`, so `armRestart` resolved the
real `~/.config/kolk/config.json`. The maintainer had turned on `auto_restart_after_update`, which is
exactly what the setting is for — and the test then saw `/update` exit the REPL, which is exactly
what the setting does.

Nothing was wrong with the code. A suite that reads the developer's settings reports the wrong thing
on precisely one machine: the maintainer's. `replFixture` isolates now, like `newTestApp` already
did.

### FR4.3 two corrections the adversarial pass found in FR4.1

A four-way design investigation into agent mode over vendor CLIs, each investigation then checked by
an adversarial reader, found two defects in the ceiling shipped an hour earlier. Both were in code
already pushed, and neither had failed a test.

**A whole id namespace the ceiling could not see.** `modelRank` normalised by stripping everything up
to the last `/`, so `claude/haiku` became `haiku`, which does not prefix-match the rung
`claude-haiku`. An unranked model is deliberately never clamped — so any `vendor/model` route would
have been invisible to the ceiling, silently exempt from the one guarantee it exists to provide. All
three spellings a model arrives in are now tried: the bare plan name, the catalogue's
`provider/model`, and the namespaced `claude/haiku` folded to `claude-haiku`.

**A message that promised what the router does not do.** Entering agent mode printed
`agent runs may use: claude-sonnet, claude-haiku`. The ceiling is real, but that line predicted a
routing decision rather than stating a guarantee — and the prediction is wrong today. On a plan
session `a.Catalog` is still the gateway catalogue (`run.go` loads it regardless of backend), so
`SlotExplore` ranks gateway rows and `SlotFast` returns `FastLaneModel`, which on a non-free session
model is `google/gemini-2.5-flash`. The clamp then correctly leaves it alone — a different ladder is
a different bill — but the user had been told to expect their plan's own models.

It now says what is guaranteed: `agent runs are capped at claude-sonnet — claude-fable and
claude-opus stay out of reach`. Refusal is a guarantee; selection is not yet. `ModelsAtOrBelow` was
deleted rather than allowlisted when the dead-export gate caught it losing its caller, and
`ModelsAboveCeiling` replaced it.

**Recorded as the honest state of the work:** the ceiling is enforced. Routing a subagent to the
plan's own cheap model is the other half and is not built — on a plan session the slots still resolve
gateway ids. Saying so here matters more than the code did, because the previous line said otherwise
to the user's face.

## FR5 Stigi — agentic orchestration over vendor subscriptions (2026-08-30)

Ten checkpoints, 54 tasks, built one at a time with the failing test first. The whole feature in one
sentence: a session on model X plans a big task, labels each subtask by the capability it needs, and
each subtask runs on its own vendor process at a rung of a ladder whose top is X.

**The design was chosen by a panel, and the panel's value was not the winner.** Four architectures
were designed independently and scored by independent readers. All four judges found the same fatal
flaw — `planModelCatalog` has no `claude-haiku` row, so `ResolvePlanModel` returns `ErrNotAPlanModel`
and `planBackendFor` answers with a nil backend AND a nil error. Every one of the four designs would
have shipped looking built and changed nothing. The winning shape (capability levels, not names) was
worth less than that single finding.

**The guarantee is structural, not enforced.** X states `trivial | routine | hard`; code binds that to
an index into a roster whose element 0 is the user's own model. A stronger model is *unrepresentable*
rather than rejected — the clamp in `ceiling.go` stays as defence in depth for paths that still take
a model by name, but nothing on this path can produce one. That is why the planner prompt must never
contain a model name, and why a test checks it against `vendorLadders` itself rather than a list.

**Two real bugs were fixed on the way, both pre-existing:** an unguarded `a.Model` / `a.Backend`
written from a subagent goroutine while every other subagent read it, and an unbuffered `finished`
channel that stranded senders when a run was cancelled.

**Three tests failed for the right reason and corrected a wrong belief:**

- The cancelled-run leak took three attempts to see. `runtime.NumGoroutine()` is too blunt; counting
  by stack name is precise and still passed, because a task with the **zero `Kind` writes files** and
  `writesFiles` serialises those — all four tasks ran one at a time, so nothing was ever in flight to
  strand.
- A roster assertion encoded a miscount (`claude-opus` has two cheaper rungs, not one) rather than
  its own intent, which was that the ceiling is never checked for availability.
- The plan-limit question goes through `a.Ask.Choose`, not the `Decider`. The first version of that
  test was asked zero times.

**And one bug caught before it shipped, by checking rather than assuming.** Having lifted codex's
agent-mode refusal at C7, `subagentBackend` still handled only claude — so a codex session would have
returned `(nil, nil)`, shared one backend, and interleaved its subagents into one vendor thread:
exactly the failure the refusal existed to prevent, reintroduced by the change that removed it.
Lifting a refusal is safe once the reason is gone, not once the plan says so.

**Verification:** `make check` green at 2739 tests, `go test ./... -race` clean, `make spec` green.
Every checkpoint verified against a built binary where it had observable behaviour.

See [`STIGI.md`](../STIGI.md) for the checkpoint ledger and for what was deliberately left unbuilt.

### R1.11 v1.2.24 Stigi release

**Gate:** `make check` green at 2739 tests, `go test ./... -race` clean, `make spec` green.

**Publication:** commit `09ff233` on `main`, tag `v1.2.24`, checked with
`git merge-base --is-ancestor HEAD origin/main` before tagging. Release workflow run 33311971921
passed verify and publish. Four archives plus the Cosign-signed `checksums.txt` are public, the
release is neither draft nor prerelease, and the latest redirect resolves to `v1.2.24`.

**What a tester should know before trying it.** Agent mode works on a claude subscription; codex was
opened in the same change. The lane prints on entering agent mode, so what a run may spend on is
visible before it spends anything. Three things are deliberately unbuilt and would otherwise read as
bugs: cross-vendor rungs do not yet join the roster (the gate is enforced, the ordering is not),
`/model claude-haiku` still reports it is not a plan model (the subagent path bypasses that catalogue
on purpose), and the fast lane still returns a gateway id on a plan session.

## H10 — ordered agent-work ledger and trace polish (2026-08-31)

**Status:** complete, pending the user's separate commit/release decision.

Agent mode now preserves an ordered, durable `work.updated` ledger for the main agent and every
subagent. Each task has a stable ID and child turn, a monotonic update sequence, an observed state
and phase, plus one bounded/sanitized current step. Provider and local-tool boundaries publish into
that ledger without exposing raw tool arguments or unbounded output. The TUI projects the latest row
as `agent [i/n] · model · effort · state: summary — step`, with semantic colour that remains explicit
under `NO_COLOR`; concise milestones stay chronological while full child reports flush in plan order.

**Hardening:** concurrent task updates survive a one-event in-memory journal, an unread subscriber,
spill-file reopen, retry, provider fallback, cancellation, and wide/narrow/wide terminal resize.
The final gate also corrected Saga artifact discovery so a world-writable ancestor such as `/tmp`
cannot make an unrelated temporary checkout inherit its `SAGA.md`; normal non-Git project-ancestor
discovery remains covered.

**Verification:** affected bus/engine/TUI/CLI/provider/protocol packages passed normally and under
`-race`; `make spec` passed 29 checks; final `TMPDIR=/var/tmp make check` passed at **2,946 tests**,
with 0 lint issues, four platform compile matrices, and every budget/site/surface/installer/spec/
release/workflow/plan/pin gate green. No tag or release was created here.

## E11.0 — Cloud catalogue contract and boundaries (2026-08-31)

The Cloud catalogue work starts with a corrected contract. The public
`https://ollama.com/api/tags` response is metadata only and is never given a
Kolkrabbi or Ollama credential. Each direct model name will be normalized to
the local Ollama Cloud selector (`:cloud` for an untagged name,
`-cloud` after an explicit tag) and verified through the local `/api/show`;
capabilities and context are accepted only from that response, and only a
response identifying a remote host becomes a Cloud row.

Rows absent from the local `/api/tags` result are explicitly **not pulled** and
will show `ollama pull <name>`. They are not classified as local or free, and
no command path will pull them implicitly. Public-catalogue or proxy failure
is best effort: already-known host rows remain available and startup or
`/model` does not fail solely because discovery is unavailable.

The previous plan sentence claiming Cloud models ran with no prior pull was
wrong for current Ollama behavior and was corrected. The official Cloud
contract requires pulling the Cloud stub before local use; the local source
parser confirms the `:cloud`/`-cloud` normalization and `/api/show` proxy
boundary. `git diff --check` and `make plan-check` passed (98 checks). No
production code changed in this leaf.

### E11.1 bounded public catalogue (2026-08-31)

Added `internal/local/cloudcatalog.go` with a fixed
`https://ollama.com/api/tags` endpoint and an injectable test helper. The
request has no authorization header, strips caller cookies, refuses redirects,
and carries the caller's cancellation through a three-second ceiling. The
response is bounded to 1 MiB and 256 rows; names and retained metadata fields
are bounded and terminal-hostile names are rejected. A valid `models: null`
means an empty catalogue, while a null document, malformed JSON, non-200
response, oversized body, excessive rows, or invalid field is an error.

Verification: `TMPDIR=/var/tmp go test ./internal/local` and
`TMPDIR=/var/tmp go test -race ./internal/local` pass. Seven targeted mutations
were caught and reverted: cookie isolation, body limit, row limit, null
document guard, unsafe-name guard, metadata-field limit, and redirect refusal.
`git diff --check` is clean. The public client is not wired into the picker in
this leaf; that belongs to E11.2/E11.3.

### E11.2 local proxy enrichment (2026-08-31)

Added `internal/local/cloudmodels.go`. Public entries are normalized using
Ollama's source rules: an untagged name becomes `name:cloud`, an explicitly
tagged name becomes `name-tag-cloud`, and already normalized selectors remain
stable. Each candidate is sent to the local `/api/show`; a row is accepted
only when that response identifies a non-empty `remote_host`. Capabilities,
thinking/tools/vision flags, and context length come only from that response;
public metadata supplies display size/family/parameter/quantization fields.

The existing `/api/show` decoder now bounds response bodies to 1 MiB. Cloud
enrichment is bounded to the public row limit and five seconds, honors
cancellation, rejects invalid candidates, and reuses only cache entries whose
name, Cloud flag, and remote-host proof all match the current digest/version.
Returned Cloud rows are marked `NotPulled`; merge and presentation remain the
next leaf.

Verification: `TMPDIR=/var/tmp go test ./internal/local` and
`TMPDIR=/var/tmp go test -race ./internal/local` pass. Focused mutations for
remote proof, cache proof, alias selection, and the `/api/show` body limit all
failed and were reverted. `git diff --check` is clean.

### E11.3 merged presentation (2026-08-31)

Added separate CLI seams for public Cloud discovery and local enrichment. A
running host contributes pulled rows first, then verified Cloud catalogue rows;
duplicate normalized names keep the pulled record. Cloud discovery is
best-effort, so a public fetch or proxy failure does not hide known host rows.
The `/model` picker and `kolk models` now both distinguish a pulled Cloud row
from an unpulled catalogue row. The latter says `ollama pull <name>` while
retaining the Cloud subscription or sign-in-first label; it is never classified
as local or free. Tests keep the new production seams disabled unless a test
explicitly supplies them, preventing accidental network access.

Verification: `TMPDIR=/var/tmp go test ./internal/cli` and
`TMPDIR=/var/tmp go test -race ./internal/cli` pass. Targeted mutations removing
picker merge, command merge, deduplication, picker pull guidance, and command
pull guidance all failed and were reverted. `git diff --check` is clean.

### E11.4 final hardening and gate (2026-08-31)

The final audit added one regression for partial `/api/tags` results followed
by manifest fallback, proving that a pulled model is not duplicated when the
host listing is degraded. Its merge guard mutation failed and was reverted.
All E11 code was then formatted and checked without changing the earlier H10
work already present in this dirty worktree.

Final verification: `TMPDIR=/var/tmp make check` passed at **2,975 tests**;
architecture, purity, build tags, Darwin/Linux/Windows platform matrices,
lint, budgets, site, v0.1 surface, installer, protocol/spec, release,
workflow, plan, and workflow-pin gates all passed. Focused local and CLI race
suites passed earlier in E11. The local environment has Ollama installed but
no server listening on `127.0.0.1:11434`, so live `/api/show` and picker
rendering could not be smoke-tested; deterministic HTTP fixtures cover those
paths. No temporary mutation or review artifact remains in the repository.
No commit, push, tag, or release was created.

## V34.0a — release baseline (2026-09-01)

**Scope:** establish the reproducible pre-change baseline for the V34 completion program. No
production code, release artifact, tag, or external configuration changed.

**Baseline:** the record began on clean commit `5074e6206780c5590417a21da9512c25fea04207`
(`release: v1.2.32`, 2026-09-01T00:04:04-03:00). The host uses Go 1.27.0 on Linux amd64; `go.mod`
declares Go 1.25.0. Git is 2.55.0 and golangci-lint is 2.13.1. GoReleaser and Cosign are not
installed.

**Supported product boundary:** macOS and Linux on amd64/arm64 are runtime targets. Windows amd64
cross-builds in the advisory matrix but is not a runtime support claim. OpenRouter-compatible
endpoints and a host Ollama are supported. Subscription execution is available through Claude
Pro/Max and ChatGPT Plus/Pro provider CLIs; the current Codex catalog contains `gpt-5.6-sol`,
`gpt-5.6-terra`, and `gpt-5.6-luna`. Gemini remains visible as explicitly unsupported subscription
metadata, not a runnable backend.

**Verification:** `make fmt-check vet plan-check`, `make platforms`, and `git diff --check` passed;
the plan ratchet reported 101 checks. `make test` reached 1,874 tests, then exited 2 because this
sandbox denies `httptest` IPv6 loopback (`listen tcp6 [::1]:0: socket: operation not permitted`),
not because an assertion failed. `TMPDIR=/var/tmp make check` is also environment-blocked before
tests because `/var/tmp` is read-only. A release rehearsal remains pending until GoReleaser and
Cosign are installed in a release-capable environment.

**Review:** an independent baseline collector recorded the source, toolchain, provider, and gate
facts; the checkpoint owner verified the declared runtime boundaries and documentation walk-back.

## V34.1f — delegated execution capability envelope (Leaf A complete 2026-09-01)

**Scope:** make delegated provider children receive an explicit, host-verified workspace and network
capability while keeping provider authentication owned by the provider CLI and excluding Kolkrabbi's
ambient credentials. SAGA entrypoint/state progression remains V34.3f Leaf B and was not changed.

**Implementation:** `verifiedProjectRoot` canonicalizes and validates the project directory before
agent construction. `engine.SubagentCapabilities` is copied per task and mapped by the CLI to
`agentcli.ExecutionOptions`. Shell process runners validate/canonicalize cwd and use the existing
credential-scrubbed inherited environment. Codex uses `--cd`, explicit `--add-dir`, and
`sandbox_workspace_write.network_access=true` only for a network-enabled workspace-write child.
Claude uses explicit cwd/additional roots and fails closed for a network-disabled non-empty envelope,
because its enabled Bash/WebFetch/WebSearch tool set has no equivalent narrow network-off control.
Capability status names the workspace and network state; invalid handoffs do not silently run from
the parent directory.

**Focused verification:**

- `TMPDIR=/tmp go test ./internal/shell ./internal/provider/agentcli ./internal/engine ./internal/cli -count=1`
  passed.
- `TMPDIR=/tmp go test -race ./internal/shell ./internal/provider/agentcli ./internal/engine ./internal/cli -count=1`
  passed.
- Adversarial tests covered relative/missing/file roots, nested and sibling checkouts, symlink roots,
  duplicate additional roots, API/token sentinel variables, Codex network omission, Claude fail-closed
  network-off, provider startup failure, and cancellation. The Codex runner-handoff test was tightened
  after review so it verifies the actual option-aware seam.

**Independent review:** a separate read-only Codex 0.149.1 run, limited to three shell commands and
the changed execution-boundary files, reported `CLEAN`. It checked workspace/symlink escape, provider
network flags, environment leakage, capability propagation, and compatibility without editing.

**Repository gate:** `TMPDIR=/tmp make check` passed with **3,051 tests**. Architecture, purity, build
tags, Darwin/Linux/Windows platform matrices, lint, budgets, site, v0.1 surface, installer, protocol/
spec, release, release workflow, release verifier, smoke workflow, plan, and workflow-pin checks all
passed. During the first run, `internal/arch` correctly caught the new option-aware builders leaving
legacy exported builders test-only; the empty-envelope runtime compatibility path fixed that, and the
rerun was fully green. No commit, push, tag, or release was created.

## V34.3f B1 — typed internal SAGA posture (complete 2026-09-01)

Added `engine.Posture` with the internal `PostureSaga` value. The SAGA CLI path passes that marker
when constructing its agent; the engine appends one fixed progression directive to system prompt
construction only. Ordinary modes retain the previous prompt, while user/chapter requests and the
durable conversation do not receive a repeated SAGA paragraph.

Verification: focused engine/CLI tests and their `-race` variants passed for `TestSagaPosture`,
`TestDefaultPosture`, and existing SAGA tests. A temporary mutation disabling the SAGA branch was
caught by the positive posture test and restored. A separate read-only Codex review reported
`CLEAN`. `git diff --check` passed. B2 (the exactly-one-bounded-wake front door) remains queued;
no commit, push, tag, release, scheduler, or provider turn was performed for B1.

## V34.3f B2.1 — one bounded SAGA wake (complete 2026-09-01)

`SagaRunner.RunWake` now plans and executes at most one chapter per invocation, preserving the
explicit wake boundary instead of entering the older continuous loop. The selected chapter number is
recorded in `ActiveChapter`; successful and failed outcomes are persisted, and the CLI gives a
resumable next-wake or retry command. Artifact-write errors now fail the wake without falsifying the
chapter's real outcome. Worker and verification cancellation preserve a resumable `executing`
chapter without strikes, rollback, or repair after cancellation.

Verification: `TMPDIR=/tmp go test ./internal/engine ./internal/cli -count=1` and their `-race`
variants passed; focused wake/CLI/persistence/active-chapter/cancellation tests passed; and
`git diff --check` passed. Targeted mutations disabling the bounded return, active-chapter marker,
persistence propagation, and cancellation guards were caught and restored. An independent
read-only review found three defects in the first pass—swallowed artifact-write errors, false worker
cancellation strikes, and false verification-cancellation strikes/rollback—and reported no further
 B2.1 defect after correction. B2.2-C1 (inline-only SAGA surface) follows as the next integration
 checkpoint. No commit, push,
tag, release, scheduler installation, or provider turn was performed.

The final `TMPDIR=/tmp make check` rerun passed with **3,063 tests** and all repository gates. It also
confirmed the B1 cleanup removing the unused exported `PostureDefault` zero-value constant; no
runtime behavior changed.

## V34.3f B2.2-C1 — inline-only SAGA surface (complete 2026-09-01)

SAGA is now a workflow marker inside an ordinary Kolkrabbi request, for example `build an ecommerce
web app /saga`. The standalone `kolk saga` command and its `run`, `resume`, `status`, and `stop`
subcommands were removed from the public command surface. The marker parser accepts only a
whitespace-delimited `/saga`, preserves the remaining goal text, and rejects URL/path-like text from
accidentally changing workflow posture. A bare `/saga` gives inline usage guidance.

Verification: `TMPDIR=/tmp go test ./internal/cli -count=1` and `git diff --check` passed. A targeted
mutation replacing the marker search was caught and restored. README, site, command-surface,
roadmap, SAGA plan, architecture notes, and durable checkpoint records were updated; stale command
tests were removed or rewritten while artifact-root confinement coverage remained. C2 (routing the
inline marker through the SAGA posture and bounded wake in both REPLs) is next. No provider turn,
commit, push, tag, release, or scheduler action was performed.

## V34.3f B2.2-C2.1 — session-preserving SAGA posture seam (complete 2026-09-01)

The current engine agent can now enter the internal `PostureSaga` value and return to the ordinary
empty posture without creating a second session. `Agent.SetPosture` accepts only those two internal
values, refreshes the existing session system message, persists the transition, and leaves arbitrary
posture text rejected and state-neutral. The fixed SAGA directive appears exactly once while active
and the ordinary system message is restored byte-for-byte afterward.

Verification: `TMPDIR=/tmp go test ./internal/engine -run
'^(TestPostureCanEnterAndLeaveSAGAOnTheCurrentSession|TestSagaPostureIsAnInternalSystemDirective|TestDefaultPosturePreservesTheOrdinarySystemPrompt)$' -count=1`, its `-race` variant, and
`git diff --check` passed. A temporary mutation removing the system refresh was caught by the new
regression test and restored. C2.2a (plain REPL inline routing) follows; no provider turn,
commit, push, tag, release, or scheduler action was performed.

## V34.3f B2.2-C2.2a — plain REPL inline routing (complete 2026-09-01)

The ordinary REPL now recognizes a non-empty whitespace-delimited `/saga` marker before slash
dispatch, persists the cleaned goal, and runs one bounded wake through the existing agent and session.
The SAGA posture is active only for that wake and is restored afterward. `runSagaLoop` no longer
constructs a second agent. Goal persistence refuses outside a Git repository before creating an
artifact, and wake failures remain errors while ordinary posture is restored.

Verification: `TMPDIR=/tmp go test ./internal/cli -count=1`, focused inline-routing tests with
`-race`, and `git diff --check` passed. The routing mutation that disabled the REPL branch was
caught (the test reached the ordinary provider path and failed) and restored. C2.2b, TUI routing
with status and Esc behavior preserved, follows; no provider turn, commit, push, tag, release, or
scheduler action was performed.

## V34.3f B2.2-C2.2b — TUI inline routing (complete 2026-09-01)

The TUI turn callback now recognizes a non-empty inline `/saga` marker before slash-command and
picker dispatch, then uses the shared current-agent/session boundary. The existing Runtime owns the
per-turn cancellable context and final lifecycle. Escape cancels a held SAGA wake, queued work is
dropped according to the existing interrupted-turn contract, and the TUI exits cleanly through EOF.

Verification: `TMPDIR=/tmp go test ./internal/cli -count=1`, focused inline-routing tests with
`-race`, and `git diff --check` passed. A mutation disabling the TUI inline branch was caught by the
current-session integration test and restored. C3 (one-wake progression, durable log, and Esc
lifecycle hardening) is next; no provider turn, commit, push, tag, release, or scheduler action was
performed.

## V34.3f C3.1 — durable executing-before-work state (complete 2026-09-01)

`RunChapter` now persists the chapter's `executing` marker before invoking its worker, including when
the chapter was just appended by the planner. A failed pre-work artifact write stops before provider
or repository mutation, leaves the in-memory chapter resumable, and returns the typed persistence
failure without spending a strike or reporting a false chapter failure. The normal failed-worker
path records the truthful `executing` then `failed` artifact sequence.

Verification: `TMPDIR=/tmp go test ./internal/engine -count=1`, focused saga/chapter/wake/posture
tests with `-race`, and `git diff --check` passed. A mutation removing the pre-work persistence
guard was caught by the new worker-observation test and restored. C3.2 (wake cancellation and
terminal-state hardening) remains queued; no provider turn, commit, push, tag, release, or scheduler
action was performed.

## V34.3f C3.2a — durable terminal-state normalization (complete 2026-09-01)

`SagaRunner.Run` and `RunWake` now treat durable `completed` and `blocked` saga statuses as
authoritative terminal states, preventing a later wake from reopening pending chapters in either
artifact. Goal completion and planner exhaustion persist `completed` through one terminal boundary;
resumable wake, chapter, budget, and timeout stops remain `in-progress`. A failed terminal artifact
write is returned as an error rather than reported as a successful stop, while the in-memory marker
remains truthful for diagnostics.

Verification: `TMPDIR=/tmp go test ./internal/engine -count=1`, focused saga/chapter/wake/posture
tests with `-race`, and `git diff --check` passed. A mutation clearing the terminal status was caught
by the completion persistence and persistence-failure tests and restored. C3.2b (wake cancellation
boundaries) remains queued; no provider turn, commit, push, tag, release, or scheduler action was
performed.

## V34.3f C3.2b1 — cancellation-error preservation (complete 2026-09-01)

Both `RunWake` and the continuous `Run` API now preserve the active context cancellation together
with any failure raised while persisting the resumable `executing` marker. A cancelled chapter stays
resumable and non-striking; a cleanup-write failure is not hidden behind a bare `context canceled`
result and the wake is never reported as successful.

Verification: `TMPDIR=/tmp go test ./internal/engine ./internal/cli -count=1`, focused
saga/chapter/wake/posture tests with `-race`, and `git diff --check` passed. A mutation removing the
joined-cause preservation was caught by `TestSagaCancellationResultPreservesJoinedCauses` and
restored. C3.2b2 (TUI interrupted/ready lifecycle) remains queued; no provider turn, commit, push,
tag, release, or scheduler action was performed.

## V34.3f C3.2b2 — TUI interrupted/ready lifecycle (complete 2026-09-01)

The inline SAGA TUI path now refreshes metadata with the turn's truthful terminal lifecycle instead
of briefly relabeling a returned wake as `working`. Runtime remains the owner of the final locked
transition and interruption marker. A staged-input regression proves that Escape cancels an inline
SAGA wake, leaves the lifecycle `interrupted`, clears queued work and the draft, starts no second
turn, and exits cleanly; the CLI integration still proves posture restoration.

Verification: `TMPDIR=/tmp go test ./internal/cli ./internal/tui -count=1`, focused CLI/TUI tests with
`-race`, and `git diff --check` passed. A mutation changing cancellation classification to `working`
was caught by `TestTUITurnLifecycleDoesNotRelabelTerminalTurnsAsWorking` and restored. C3.2 is now
closed; C4 (consolidated tests, documentation, and release gates) is next. No provider turn, commit,
push, tag, release, or scheduler action was performed.

## V34.3f C4.1 — consolidated repository gate baseline (complete 2026-09-01)

The accumulated C3 worktree was put through the complete repository gate before the next review leaf.
The first `TMPDIR=/tmp make check` run reached lint and found one real formatting defect in the new
`internal/tui/runtime_test.go` regression test. The installed `golangci-lint v2.13.1` formatter
required the repeated `[]byte` element type to be elided in the staged Escape/EOF literals; the
canonical forms are `{0x1b}` and `{0x04}`. This was a test-formatting-only repair with no runtime or
assertion change.

Focused verification passed with `TMPDIR=/tmp go test ./internal/tui -count=1`,
`gofmt -l internal/tui/runtime_test.go`, `golangci-lint run ./internal/tui`, and `git diff --check`.
The final `TMPDIR=/tmp make check` passed all gates: 3,079 tests, architecture, purity, build tags,
Darwin/Linux/Windows platform matrices, lint, budgets, site, v0.1 surface, installer, protocol/spec,
release, release workflow, release verifier, smoke workflow, plan, and workflow-pin checks. The
binary budget measured 9.46 MB, cold-start p50 measured 3.7 ms, and the plan ratchet passed 101
checks.

This records the initial red result, exact repair, independent formatter check, and final green rerun.
No provider turn, commit, push, tag, release, or scheduler action was performed. C4.2 — independent
ledger and release-line review — is the next leaf.

## V34.3f C4.2a — ledger inventory and stale-claim correction (complete 2026-09-01)

The V34 plan and historical checkpoint ledger were reconciled without changing production behavior.
The inventory records two complete V34 leaves (`V34.0a`, `V34.1f`), `V34.3f` as partial because its
visible running TUI progress promise belongs to queued C5, and the remaining V34.0b/c, V34.1a–e,
V34.2a–f, V34.3a–e, V34.4a–d, V34.5a–e, and V34.6a–c as queued or owner-dependent. Historical
SQLite/sidecar items remain explicitly superseded; Windows, generated clients, platform clients,
clean-machine proof, typed warning/replay work, and provider captures are named as deferred or
owner-dependent rather than treated as shipped.

The review also corrected one stale open claim: A12.5's budget/architecture verification is now
verified by the completed full gate (3,079 tests, 9.46 MB binary budget, 3.7 ms cold-start p50, all
architecture/purity/build-tag checks green). The parent A12 remains partial because its superseded
SQLite and open API decisions remain. `make plan-check` passed 101 checks; `gofmt -l .` and
`git diff --check` were clean.

No provider turn, commit, push, tag, release, or scheduler action was performed. C4.2b — release-line
consistency — is next.

## V34.3f C4.2b — release-line consistency (complete 2026-09-01)

The release identity is consistent across the repository and remote refs: `main`, `origin/main`, and
the annotated `v1.2.32` tag all resolve to `5074e6206780c5590417a21da9512c25fea04207`. GoReleaser
stamps `.Version` and keeps snapshot rehearsals on `1.2.32-dev.{{ .ShortCommit }}`; the site badge
and release contract identify `v1.2.32` as current. README's `v1.2.3` occurrence is an instructional
signature example, not a stale current-version claim.

The unstamped development command reported `kolk dev go1.27.0 linux/amd64`. A release-shaped local
binary stamped with `1.2.32` reported the expected release identity and help surface; its `+dirty`
commit suffix was expected from this intentionally dirty worktree. `./scripts/check-release-tag.sh
v1.2.32` passed, `make release-check release-workflow-check release-verifier-check` passed 24, 41,
and 30 checks, and `./scripts/test-site.sh` passed 162 checks. No mismatch or code defect was found.

No provider turn, commit, push, tag, release, or scheduler action was performed. C4.2c — independent
closeout rerun and disposition — is next.

## V34.3f C4.2c — independent closeout rerun and disposition (complete 2026-09-01)

A separate read-only reviewer inspected the V34 plan, `PLAN.md`, `CHECKPOINTS.md`, build log, release
configuration/scripts/workflows, and refs. It reported `CLEAN`: the V34 statuses and queued,
deferred, and superseded mappings are coherent; the `v1.2.32` release line is consistent; and the
next disposition is V34.0c owner scope freeze. No files or remote refs were changed by the reviewer.

The local final race pass passed `internal/cli`, `internal/engine`, `internal/tui`,
`internal/provider/agentcli`, and `internal/shell`. The final post-walk-back `TMPDIR=/tmp make check`
passed all repository gates with 3,079 tests, including architecture, purity, build tags, all
Darwin/Linux/Windows platform matrices, lint, budgets, site, v0.1 surface, installer, protocol/spec,
release, release workflow, release verifier, smoke workflow, plan, and workflow-pin checks. The plan
ratchet passed 101 checks.

C4.2 is closed and V34.0b is complete. V34.3f remains partial because C5's visible TUI progress-log
work is still queued. The V34 program remains open; V34.0c owner scope freeze is the next leaf. No
provider turn, commit, push, tag, release, or scheduler action was performed.

## V34.0c.1 — owner-scope evidence inventory (complete 2026-09-01)

This read-only leaf compared the current user-facing claims and executable boundaries before any
owner scope decision. `go run ./cmd/kolk help` exposed chat/code/agent modes, model/effort/mode,
plans/pmodels, localia, sessions, stats/dash, serve, devices, version, completion, doctor, and no
standalone SAGA command family. `go run ./cmd/kolk pmodels` exposed Claude Pro/Max and ChatGPT
Plus/Pro subscription rows; Gemini rows were explicitly marked `unsupported subscription`.

The current platform script compiles Darwin amd64/arm64, Linux amd64/arm64, and Windows amd64;
README's boundary correctly calls Windows advisory and unsupported at runtime. README and the local
model contract describe OpenRouter-compatible endpoints and host Ollama. The provider matrix keeps
other subscription providers as unaccepted inventory, and the OS sandbox remains deferred. The
inline `/saga` path is current, while its visible TUI progress-log promise remains queued as C5, so
V34.3f is still partial.

The release-line evidence was consistent: `v1.2.32`, `HEAD`, `origin/main`, and the annotated tag
resolve to the same commit; `./scripts/check-platforms.sh`, `./scripts/check-release-tag.sh v1.2.32`,
`make release-check release-workflow-check release-verifier-check` (24/41/30 checks), and
`./scripts/test-site.sh` (162 checks) passed. No production code or remote state changed.

The owner-facing proposal was awaiting an explicit decision at the end of this leaf. V34.0c.2 now
records that decision separately below; the inventory itself made no scope assumption.

## V34.0c.2 — owner scope acceptance (complete 2026-09-01)

The owner accepted the bounded v1 scope and explicitly included OS-level sandboxing. The accepted
scope is the current macOS/Linux CLI/TUI product, OpenRouter and compatible endpoints, host Ollama,
Claude/Codex subscription handoff, current agent/SAGA surfaces, sessions/dashboard/service, existing
permission boundaries, and OS-level sandboxing. Windows runtime support, desktop/iPad/Android clients,
additional subscription providers, generated clients, and still-open provider/local implementation
work remain deferred.

This is a scope decision, not a claim that the OS sandbox is already shipped. Its implementation and
platform-specific negative proof remain V34.1e work; until then it must not be labeled available.
The owner also confirmed that the clean-machine/provider proof was performed. That owner-provided
evidence is accepted for scope disposition, while the exact reproducible transcript remains attached
to V34.5b and the release-candidate evidence remains independent under V34.5c–e.

No production code, release ref, credential, or remote state was changed. V34.0c.3 must now walk this
decision back through the current plan, README, capabilities site, contracts, and release wording;
V34.0c.4 then performs the independent scope-exit review.

## V34.0c.3 — accepted-scope documentation walk-back (complete 2026-09-02)

The accepted matrix is now explicit across every current-facing scope surface. README says the
current binary has no OS sandbox and identifies native Linux/macOS isolation as accepted-but-
unshipped v1 work. The capabilities page uses its designed/not-shipped state for the same boundary;
Windows runtime and desktop/mobile clients remain planned rather than available.

`PLAN.md` plus plans 13, 23, and 34 record the owner amendment. The sandbox matrix distinguishes
shipped in-process controls, accepted Linux/macOS isolation under V34.1e, and post-v1 containerized
SAGA work. Plan 24 now reflects the existing Claude/Codex handovers and defers every additional
subscription provider; plan 25 freezes host Ollama into v1 while retaining V34.4d's proof burden.
The top-level clean-shell, clean-machine, and T0.5 boxes record the owner's 2026-09-01 provider proof,
with V34.5b retaining ownership of its durable transcript link.

`git diff --check`, `make plan-check` (101 checks), `./scripts/test-site.sh` (162),
`./scripts/test-v01-surface.sh` (15), and the release, release-workflow, and release-verifier gates
(24/41/30) passed. `CHANGELOG.md` remains unchanged because no released runtime behavior changed.
No production code, provider turn, commit, push, tag, release, credential, or remote state changed.
V34.0c.4 is the independent scope-exit review.

## V34.0c.4 — independent scope-exit review (complete 2026-09-02)

McClintock independently reviewed the accepted scope matrix and the current-facing README, site,
PLAN/checkpoint mirrors, build log, and plans 13/23/24/25/34 without editing files. The result was
`CLEAN`: OS sandboxing is accepted but unshipped under V34.1e; Windows, desktop/mobile, additional
providers, generated clients, and containerized SAGA remain deferred; Claude/Codex and host Ollama
remain subject to V34.4; and owner-provided clean-machine/provider evidence stays separate from
repository-local gates with V34.5b owning its transcript link.

The independent rerun passed `git diff --check`, plan 101, site 162, surface 15, and release
24/41/30. Its stale-claim search found only dated or explicitly superseded historical records. It
did not close V34.1e, V34.3f/C5, V34.4, V34.5c–e, or V34.6.

V34.0 is closed. No production code, provider turn, commit, push, tag, release, credential, or
remote state changed. V34.1a credential-to-endpoint binding is the next mandatory leaf.

## V34.1a.0 — credential endpoint threat model and red evidence (complete 2026-09-02)

The current startup path loads the OpenRouter credential, constructs `provider.NewClient` with an
always-authenticating `secret.AuthTransport`, and only then overwrites the public `Client.BaseURL`
from `--base-url`, `OPENROUTER_BASE_URL`, or saved config. The transport attaches the bearer to the
first request on that replacement host; redirect refusal does not protect that initial request. Both
catalog `/models` and turn `/chat/completions` use this client.

The exploit already existed as a passing assertion: `TestStoredCredentialCompletesOfflineDefaultTurn`
requires an arbitrary `httptest` server selected by saved/environment base URL to receive the stored
OpenRouter bearer. `TestModeAgentFlagRunsTheOrchestratedPipeline` follows the same path, and provider
test `TestKeyNeverAppearsInAnythingPrintable` mutates an authenticated client's BaseURL and expects
the key to arrive. Focused CLI/provider reproductions passed, proving the vulnerable contract is
live; host Ollama's separate keyless client and redirect refusal also passed and are not the hole.

V34.1a uses a trusted-endpoint model: an OpenRouter credential may be attached only to the canonical
`https://openrouter.ai` origin. General compatible endpoints become keyless; authenticated custom
endpoints require a future explicit origin-bound credential rather than implicit reuse of the only
secret Kolkrabbi holds. The checkpoint is split into origin-bound transport, startup construction,
adversarial/compatibility, and independent closeout leaves. No production code or remote state
changed; V34.1a.1 is next.

## V34.1a.1 — origin-bound credential transport (complete 2026-09-02)

Three red tests first proved that an unbound token transport, an authenticated client's mutated
`BaseURL`, and a replacement OpenRouter verification URL all reached their underlying transport.
The new transport constructor now privately binds a credential to one normalized scheme/host/
effective-port origin and returns `ErrCredentialOrigin` before network I/O on an absent or mismatched
binding. Normal OpenRouter clients and key verification use only the compiled canonical OpenRouter
origin. Redirect refusal is enforced both by the provider client and independently by the transport.

Independent review found a high zero-to-nonzero token race after the first implementation: one read
could skip validation while a second read attached a concurrently installed credential. The token is
now private and synchronized, and `RoundTrip` validates and attaches one snapshot. The re-review then
found a nil-auth initialization race in `Client.SetKey`; that unused topology mutation was removed.
`SetKey` now rotates only an already-bound OpenRouter transport and returns `ErrCredentialBinding` for
keyless/custom/host clients. Concurrent transport- and provider-level tests cover both boundaries.
The reviewer's final result was `CLEAN` with no file changes.

Scoped package tests passed ten repetitions and `-race`; vet, architecture, whole-module compile,
and diff checks passed. Removing the origin comparison failed all five leak regressions. Removing the
token write lock produced race reports in both concurrent regressions. Each mutation was restored
byte-identically; final transport SHA-256 was
`0d435b8d0ca4aeb6d0096c54fdc87bbe219ec58a6610e5709ea13d2da7f1edcc`.

The two CLI tests that encoded the original leak now stop safely at `ErrCredentialOrigin`; they stay
red until V34.1a.2 builds custom compatible endpoints keylessly. No full-suite-green claim, provider
turn, commit, push, tag, release, credential, scheduler action, or remote mutation occurred.
V34.1a.2 is next.

## V34.1a.2 — endpoint-first startup/client construction (complete 2026-09-02)

Endpoint resolution now precedes credential resolution in both ordinary startup and `/models`.
`providerClientForEndpoint` centralizes the decision: canonical OpenRouter gets its bound credential;
every other OpenAI-compatible endpoint gets a keyless client with no OpenRouter attribution and never
touches the OpenRouter credential manifest. The endpoint precedence remains flag → environment →
saved config → default. The old ambiguous `provider.NewClient` API was removed, and local test-server
fixtures now use `NewCompatibleClient` unless they explicitly test a bound auth transport.

The two corrupt-manifest custom-endpoint regressions and the four-case precedence test were red under
the old construction and green after the change. Mutating the endpoint guard to force credential
resolution made the custom-manifest and precedence tests fail; restoration returned
`internal/cli/provider_client.go` to SHA-256
`09803b67f5cdc19fc8ff5d92ebfc6198692c0396d02fe141707f78b38a15abeb`. Full `make check` passed with
3,099 tests, all platform/build/release/workflow gates, `-race` focused packages, vet, and diff
checking. A separately spawned reviewer was unavailable because the provider usage limit was reached;
the broader adversarial URL matrix and independent final closeout remain V34.1a.3/.4. No provider turn,
credential, commit, push, tag, release, scheduler action, or remote state changed.

## V34.1a.3 — adversarial and compatibility matrix (complete 2026-09-02)

The credential-origin rule is now judged against one shared table rather than a handful of
hand-picked URLs. `replacementOrigins` holds eighteen shapes an attacker, a typo, or a well-meaning
proxy config can produce — lookalike hosts on either side of the name, the canonical host hidden in a
path or query, a trailing-dot FQDN, HTTP downgrades with and without `:443`, wrong and zero-padded
ports, three userinfo shapes, scheme-relative, schemeless, loopback, and empty — and
`canonicalSpellings` holds seven ways of writing the one trusted origin. The client's catalog and
turn requests, the key verifier, and the startup builder are all run over both tables, so a row
added for one is added for all. Every replacement is refused before the transport is called and no
refusal mentions the key; every canonical spelling lands on `https://openrouter.ai` with the bearer
and nowhere else.

The matrix found one thing worth changing: `StreamChat` decided whether to send OpenRouter's
`usage.include` extension by whether the URL *contained* `openrouter.ai`, so a compatible endpoint
at `…/openrouter.ai/api/v1` got OpenRouter's request shape. It now follows the client's origin.
Not a leak — the same substring habit the binding exists to replace. Two of the new assertions were
wrong as first written (they expected the wire host lower-cased); the guard was right and the test
was corrected, and the dossier says so.

Two observations are handed forward rather than fixed here: a userinfo-bearing endpoint gets a
keyless client but Go's `http.Client` still sends the URL's own userinfo as Basic auth to the host
the user named (V34.1d owns rejecting userinfo), and a query or fragment on the canonical URL binds
correctly but produces a malformed request path (config validation, not credential work).

## V34.1a.4 — walk-back and independent closeout (complete 2026-09-02)

The words caught up with the code: the flag help, the setting description, `kolk config
set-base-url`, README, `SECURITY.md`, the capabilities page, and the plan doc all say a non-OpenRouter
endpoint is used without a key. Eight guards, one mutation each, eight focused failures, eight
byte-identical restores.

Then the part that earned its place. An independent reviewer was told to break the binding, not to
read it, and did: `strings.ToLower` folds U+0130 — the Turkish dotted capital I — to a plain ASCII
`i`, so `https://openrouter.aİ/api/v1` compared equal to the canonical host at every layer while
net/http, applying IDNA, dialed `openrouter.xn--ai-sub`. The CLI loaded the stored key for it. Low
practical severity (no such TLD, and TLS verifies the name before the header is written), but the
invariant says a lookalike *cannot* attach the credential, and this one could. It is the only rune
above ASCII with that property against this host name; the reviewer proved that by scanning them all.

The fix refuses any non-ASCII host before lowering, which makes the accepted set exactly the case
variants of `openrouter.ai` and nothing cleverer. Re-review returned CLEAN after a 7,054-candidate
scan in the other direction — every ASCII insertion, substitution, and percent escape at every
position — found nothing the guard accepts that dials elsewhere. `make check` green at 3,190 tests.

Worth keeping from this one: a case-fold is a Unicode operation and a host name is not, and a review
that only reads the diff would not have found the difference. V34.1a is closed. V34.1b is next.

## F1 — the inline SAGA advances, keeps its goal, and resets (complete 2026-09-02)

The inline saga could not get past its first chapter, and the reason was a guard doing the right
thing for a loop that no longer existed. In the old multi-chapter `Run`, planning happened inside
the same call, so "every chapter is done" meant the run was over. `RunWake` plans one chapter per
wake, so "every chapter is done" is exactly the state in which the planner must be asked — and the
guard in front of it returned "nothing left to work" instead. Deleted; the executor's own terminal
judgement, from the artifact's `Status` line, is the only one.

Two more defects sat on the same path. The wake messages tell the user to type `next chapter /saga`
and `retry /saga`, and `saveSagaGoal` made those words the goal; the planner then planned "retry"
for the rest of the run. Now a saga in flight keeps its goal and the text is a note, shown to the
planner and the worker beside the goal it must not replace. And a finished `SAGA.md` was reused
verbatim, so a new `/saga` in that repository was told the old goal was met; now it is archived as
`SAGA.<started>.md` and the request starts a new saga, with no subcommand and nothing deleted.

Smaller, from the same review: the wake budget was built from three of the artifact's four limit
lines and blocked a five-strike saga at three; the verifier threw away a failed `git commit` when
the user cancelled at the same moment. Both fixed with the test that shows the old behaviour.

Each fix was reintroduced by mutation and its test failed; each file came back byte-identical. The
REPL-level test is the one to keep: chapter 1 done, `continue /saga`, and the assertion that the
scripted provider received exactly one request — the planner — is the difference between a saga
and a chapter.

## F2 — delegated execution says what it does, and does what it says (complete 2026-09-02)

Three places described a child's network access — the briefing, the status line, and the vendor's
argv — and nothing made them agree. `run.go` declared network for every child; Codex expressed
"disabled" by saying nothing, which left the user's own config in charge; and the plan doc promised a
policy the code did not have. Now the decision is made once, in the engine, per task, from three
inputs: the `subagent_network` policy, the task's kind, and whether the vendor's child has a switch.
`auto` gives the network to research and withholds it from everything else; Codex is told both ways;
Claude, which has no switch, is declared enabled rather than pretended disabled, and under the strict
policy is refused. Everything downstream renders from that one answer.

The reviewer's third finding was reconsidered rather than fixed as filed. The one-shot path now
scrubs the vendor's own API key, and the reviewer read that as a regression for a Codex user who
authenticates with `OPENAI_API_KEY`. It is — and it is right. A subscription child that receives the
API key bills the API instead of the plan, which is the spend rule violated sideways, and the
`ProcessOptions` comment had already recorded that environment is not a thing a caller may hand a
provider child. What the scrub did need was the shapes it missed: `AWS_SECRET_ACCESS_KEY`,
`GITHUB_PAT`, and `OPENAI_API_KEY_BACKUP` all passed through a suffix-only list. An allowlist was
considered and rejected: a coding child runs the repository's build tools, which read whatever the
user's shell exported, and a list that had to know them all would break the tools first.

## F3 — Fable is a model the harness can select and route below (complete 2026-09-02)

The model the program is named after could not be selected through the plan selector: the catalog
had sonnet on Pro and opus on Max and nothing else, so `claude-fable` resolved as "not a plan model"
and `claude-haiku` — the rung every trivial task should run on — likewise. Both rows exist now, and
both are backed by a live check rather than a memory of the vendor's docs: an invented model came
back `unrecognized_model` at zero cost, and `haiku` and `fable` each answered a one-turn call on this
machine's login. The CLI's own help lists the five effort levels and names `fable` as an alias.

One correction to the plan, recorded rather than smoothed over. F3.3 set out to build plan-native
downward routing because the build log said, on 08-30, that it was not built. STIGI built it on
08-30 and 08-31. On the roster path `bindLevel` always binds, so the gateway slots the old note
worried about are unreachable for a plan session; F3.3 became a Fable-specific test of what exists.
A guard test that asserted the catalogue did *not* know haiku — the premise for bypassing it — was
rewritten to assert the property that actually matters: every ladder rung opens through the
connector manifest, never nil-and-nil.

The one behaviour change beyond the catalog: at the top rung with nothing signed in, the agent lane
used to say nothing, on the grounds that the user had just chosen Fable and there was nothing to add.
There was: a sign-in would let trivial work run on Haiku, and a saving nobody mentions is one nobody
takes. It says that now, and only that.

## Discover, don't burn — owner decision recorded (2026-09-02)

F3 added two Claude rows to the plan catalog by hand after a live check, and the owner's response
was the right one: that is a table, and tables rot. "Do not burn model names before knowing what's
available … tomorrow claude or codex will update his model names and kolk will stop working
correctly" — and, when the first draft named two vendors, "this should be like these for EVERY
vendor." The proof arrived within the hour: `codex debug models` is an official, zero-cost catalog,
and it does not contain `gpt-5.6-pro`, which kolk has burned into both `codexRungs` and the plan
catalog since 08-30, while it does contain `gpt-5.5`, `gpt-5.2`, and an `ultra` effort kolk refuses.
Claude Code, by contrast, has no listing at all: a valid name can only be confirmed by spending a
turn (`--max-turns 0` still spends one), an invalid one fails locally for free, and an
unreachable-API probe retries with backoff for minutes. So "mapping" means two different things —
a listing where the vendor offers one, seed-and-verify where it does not — and the port has to
carry both under one status vocabulary. Recorded as F4 of `FABLE_OPTIMIZATION.md`, ahead of the
efficiency and cleanup phases, because a model command that lies is worse than a slow one. The
2026-09-02 Codex catalog is checked in as a fixture.

## F4.1–F4.2 — the discovery port, and Codex answers it (2026-09-02)

The port is small on purpose: `Discover(ctx) (VendorCatalog, error)`, four statuses, and a rule that
"cannot list" is an answer with a reason rather than an absence. What makes it a contract is the
registry test — every plan kolk can name must resolve to a lister — and what makes it the owner's
rule is that the gateway preview serves every vendor without a catalog by prefix, so a new API-key
connector gets a row the day it is added and never a hand-typed table.

Codex answered on the first try: `codex --version`, `codex debug models`, eight rows, fifty
milliseconds, through the same scrubbed child path a subagent uses. The checked-in fixture is the
`--bundled` catalog; the live one differed already — `gpt-5.4` and its mini are hidden in the binary
and listed by the service — which is the small daily drift the owner was describing, observed the
same afternoon.

One thing worth keeping from the mutations: a reverse `sed` that matched `return nil` restored two
lines instead of one and quietly broke the registry's default case. The cli suite caught it inside
the same run. A mutation script is code too; anchor its reversals on a marker, not on a phrase the
file may contain twice.

## F4.3 — the first prompt is the verification (2026-09-02)

The owner's correction turned Claude's missing catalog from a problem into a shape: the gateway
knows the exact names, the CLI takes a family alias, so a Claude row is a family — `opus` with
`anthropic/claude-opus-5`, `4.8`, `4.5` behind it, the biggest context among them, the CLI's five
efforts — shown before any prompt and marked `unverified`, because the gateway knowing a name is
not the same as this login being able to use it. The first prompt settles that: the stream-json
`init` frame reports the model the vendor actually resolved, and the verifying backend — which
already existed to confirm the connector on its first answered turn — now records that id and
promotes the row. A refusal in the vendor's own words retires the row; anything else teaches the
catalog nothing, because a network error is not information about a model.

Two small honesties from the mutations. `Replace` had to carry `verified` forward across a
re-discovery — a vendor listing a model again does not un-prove a turn — and keep a dropped row as
`gone`, so the person who configured it is told rather than left with a name that silently stopped
resolving. And one planned mutation did not go red: the explicit skip of `:batch`/`-fast` variants
was redundant with the family pattern, so it was deleted; a guard nothing can prove is not a guard.

## F4.4 — every start, every login (2026-09-02)

The mapping now runs where the owner said it should. Startup asks every signed-in vendor behind
the prompt, on the same background lane the gateway catalog refreshes on, so a slow vendor never
holds the first prompt; a login asks that vendor in front of the user and says, in one line, what
it found and how — `codex 0.149.1: 5 models listed by codex debug models: …` — or why it could not.
`kolk models --refresh` asks everyone.

Three rules came out of writing the tests. A vendor whose version changed is forgotten before its
fresh rows land: a model proved under one CLI is not proved under the next, and carrying the proof
forward would be the burned-in claim wearing a timestamp. A vendor that will not answer keeps its
last catalog and is reported, never blanked — yesterday's list with a warning beats no list. And a
recorded-but-disabled connector is not asked; the mutation for that guard only went red once the
fixture contained one, which is the difference between a test that passes and a test that proves.

## F4.5 — the seed ranks, the vendor decides (2026-09-02)

The question this leaf had to answer was what to do with a ladder. The engine's ceiling needs an
order — strongest first — and a vendor catalog gives names, not an order kolk can trust for
routing: Codex's `priority` puts `gpt-5.2` below `gpt-5.4-mini`, which says where the picker lists
them, not which is cheaper to run a commit on. So the seed ladder keeps the ranking and the vendor
catalog decides availability: a rung the vendor no longer lists is not offered however long the
ladder has named it, a model the vendor lists and the seed never heard of is selectable but not
descended to, and a vendor that has not been asked answers from its seed as before. `gpt-5.6-pro`
stops being a rung the day the vendor stops listing it; `gpt-5.5` and `ultra` arrive without a code
change; neither becomes a routing decision kolk cannot defend.

Then the ratchet earned its keep. With every surface reading the derived catalog, four exported
seed-only functions had no production caller left, and the dead-export test named all four in the
same run. They were deleted, not allowlisted: a seed row presented as resolvable is the burned-in
claim this whole phase exists to end, and an entry point that only tests can reach is how it would
have crept back.

## F4.6 — the surfaces say how they know (2026-09-02)

The catalog was right by F4.5; F4.6 is about what a person sees of it. Two decisions shaped the
rendering. Vendor models get their own section rather than joining the gateway list, because one is
a subscription already paid for and the other bills per token, and a list that blurs that costs
someone money. And a status is printed only when it changes what someone would do: `unverified`
says the gateway published this name and no turn has proved this login can use it, `gone` says the
vendor dropped it — while `listed` and `verified` stay quiet, because a column that says "fine" on
every row is decoration people learn to skip.

Every list of vendor rows now carries its provenance: which command or preview produced it, which
vendor version answered, and how long ago. That line is the difference between a catalog and a
claim, and it is the one thing a stale list cannot fake.

One mutation in this leaf would not apply — the sed pattern fought the escaped format string it was
aimed at — and the script reported that rather than passing. It was re-anchored on a plain line.
A mutation that silently fails to mutate is worse than no mutation, because it reports a guard as
proved.

## F4.7 — running it (2026-09-02)

A fresh clone passed the gate, which proves the tree; then the binary was run against the real
installed CLIs in an isolated config, which proved the feature. `kolk models --refresh` asked
codex 0.149.1 and previewed claude from the gateway, and the two things the owner asked for both
happened in the output: `gpt-5.6-pro`, a rung kolk has carried in its own source since 08-30, was
refused by name — *"codex 0.149.1 does not list gpt-5.6-pro"* — and `gpt-5.5`, which kolk's source
has never heard of, appeared on both Codex tiers with the vendor's efforts and context. The live
catalog also lists two models the bundled fixture written that morning hides. One afternoon, and
the vendor had already moved.

The run found what the unit tests had not: `--refresh` rendered the vendor sections before running
discovery, so it showed the old list and then said it had fetched a new one. That is the whole
phase's failure mode in miniature — a display that is confidently out of date — and it survived
six mutations and a full gate because nothing had driven the real command end to end.

Its test then had to be written twice. The first version called the two functions in the right
order itself and passed; mutating the fix left it passing, because it was testing the functions and
not the command. The second drives `runModels` over an httptest gateway, and the mutation fails as
it must. Both facts are in the dossier: a test that cannot fail is worse than no test, because the
report says "proved".

## `kolk version` became a prompt, and sent 74 turns (2026-09-02)

Closing the outside-session surface removed fifteen verbs. Dispatch treats an unrecognised first
word as a prompt — deliberately, so `kolk fix the failing test` works — and nothing was taught that
the removed names were different. So `kolk version` stopped printing a version and started sending
the word "version" to a model.

That would have been a slow annoyance if a person typed it. What made it expensive is that a gate
does: `scripts/check-budgets.sh` measures cold start by running `kolk version` twenty times, and
`make check` runs that gate. Against this machine's real configuration — the budget script does not
isolate HOME, on purpose, because it is measuring the real binary — each run opened a session on the
signed-in Codex subscription and took a turn. `~/.local/share/kolk/stats.jsonl` records 74 calls to
gpt-5.6-sol in code mode between 16:43 and 16:48. They carry no dollar cost because the connector is
a subscription; what they consumed was plan quota.

Nothing caught it for three `make check` runs, because a failing turn is fast and the budget only
fails when the measurement is slow. The run that finally failed did so at 31,679 ms against a 30 ms
budget — the gate reporting a number thirty-thousand times too large, which is a strange way to be
told you are spending someone's subscription.

Two fixes, and the first is the one that matters. A retired verb is now refused by name, for free,
with the spelling that works and a note that quoting still makes it a prompt: `kolk "version"` is one
argument and never equals a verb, so the design that makes `kolk fix the failing test` work is
untouched. The budget script now measures `kolk help`, which exists and is in the closed set, so it
cannot quietly stop existing again.

What this says about the removal: deleting a published command is not finished when the code
compiles and the tests pass. Every place that *types* the old name has to be found too — and a
script that types it twenty times an hour is worse than a user who types it once, because nobody
reads its output.

## Three decisions and the caller the note named (2026-09-03)

The owner answered the three questions F7 left. V34.3a keeps the code and changes the plan: the
session hold is advisory, so a platform without file locks still runs sessions, and two sessions on
one directory get a warning from `kolk sessions` rather than a refusal; the leaf is reworded and
ticked. `SagaRunner.Run`, the continuous loop nothing in the product called, is deleted; the four
tests that used it to prove the cost limit, the doom loop and the planner's memory now drive repeated
wakes, which is the only way the product ever runs a saga anyway.

The third was a question rather than a decision: which call had asked the Claude child for a gateway
model. One more Max wake with the new note active answered it in one line, before any chapter ran —
it was the saga planner. `AgentPlanner` deliberately runs on the fast lane, because choosing the next
chapter is a cheap judgement, and `FastLaneModel` returned the best discovered free gateway model
whenever the session model was not free, without asking whether the session's backend could run it.
On a plan session that backend is the vendor's child, which runs its own rungs and nothing else; it
answered as Fable, and the catalog recorded a Cohere id as a verified Claude model.

The fix is where the fast lane is chosen: on a session with a plan connector it is the roster's
cheapest signed-in rung, or the session model when nothing cheaper is. The first attempt keyed on the
ladder instead of the connector and broke two tests for the same Claude model reached through the
gateway — correctly, because that session's backend is the gateway and can run the free pick. The
connector the session already records is the honest discriminator.

## Mode survives a resume (2026-09-02)

Plan 06 §3 has said for a long time that `session.Mode` is written on switch and restored on resume.
It was not: the session file carried model and effort and nothing about mode, so every `kolk -r`
reopened in code, and the F7.2 transcript re-issued `/mode agent` on all seven wakes. The owner
asked for it to be built, and it is one field with one writer: `Agent.SetMode` records the mode the
moment it changes, for every surface that can change it, startup records what the run actually
runs in, and resume applies the same precedence effort uses — flag, then session, then the default.
Along the way, `newAgent` turned out to hand the engine the raw `--mode` flag rather than the mode it
had resolved, which the new resume test caught before the mutation did.

## v1.3.0 — the release that the closed surface had quietly broken (2026-09-02)

The v1.2.33 tag never became a release. Its verify job built all four archives, extracted the host
one, and ran `kolk version` on it — the verb the outside-session surface had just retired — and got
the retirement notice and exit 1. The public installer does the same thing to decide whether an
existing install is older than the latest, so every `curl | bash` after 1.2.33 would have found the
new binary "invalid" too. The local gates could not see either: the release verifier's fixture is a
fake `kolk` that answered `version`, and the installer test's fake answered anything.

The build identity line — `kolk v1.3.0 (commit, date) go1.27 linux/amd64`, the same formatter the
old verb used — is now a line of `kolk help`, which is in the closed set and cannot quietly stop
existing. The installer, the release rehearsal, and the release verifier read it there, and the
installer still tries `kolk version` afterwards for a binary older than 1.2.33. The fake `kolk` in
the verifier's fixture answers `help` now, so the gate matches the product.

The same commit's CI failed twice on `TempDir RemoveAll cleanup: directory not empty`, six minutes
after the identical code had passed: F4's start-time discovery keeps writing into the app's dirs in
the background, and a test that returns first races the cleanup. The test fixture joins that work
before the directory goes.

The capabilities page taught seven verbs that no longer exist outside a session and said nothing
about what F4–F7 built. It now says `/key`, `/update`, `/doctor` and the rest, states the closed
surface as a capability, and carries three new cards — every vendor mapped before it is offered, the
selected model as a ceiling with a printed lane, delegated children declaring their network — each
pinned by the site gate so the page cannot drift from the binary again.

## F7.3–F7.4 — a reviewer who had built none of it, and the leaves it earned (2026-09-02)

The reviewer was a fresh agent in its own worktree with one brief: restate each of F1–F3's
invariants, rerun the named tests, break a guard per phase and prove it went red, then look where the
tests do not. Fifteen mutations went red. Two did not go the way the record claimed, and one
invariant turned out not to hold at all.

The one that did not hold is the interesting one. F3.2 says `-e max` on Fable reaches the vendor
as `--effort max`, and its test proves that — at the adapter. Above the adapter sits `EffortForPlan`,
which folds Claude's `xhigh` into `max` so a downgrade is never reported between two spellings of the
same thing, and returns the first offered level at that rank. When F4 taught kolk to discover the
Claude catalog, every family row began to offer both `xhigh` and `max`, in that order, and from that
day `max` went to the vendor as `xhigh`. Nothing red, nothing logged; a later phase quietly moved a
dial the earlier phase had proven. An exact spelling now wins before any folding, and the test that
pins it offers both spellings.

The smaller two: `_ACCESS_KEY` was on the denylist but no sentinel pinned it — the one sentinel
with that suffix also contains `SECRET`, so dropping the suffix changed nothing the test could see,
and the F2.5 dossier's claim that it would was false. `MINIO_ACCESS_KEY` pins it now. And npm's
`//registry.npmjs.org/:_authToken` was not scrubbed, because `_AUTHTOKEN` is not `_TOKEN`; it is a
suffix now, with its own sentinel.

F7.4 then judged the seven V34 leaves the program named. One earned its tick: durable chapter
state, on F1's tests plus the live run's habit of committing `SAGA.md` inside every chapter commit.
Five stay open with the reason written beside each. One of those is worth the owner's eye:
V34.3a says lock acquisition errors are fatal, and `run.go` says, in a comment, that the session
hold is deliberately not fatal so a platform without file locks still runs sessions. Both cannot be
right; a tick would only have hidden the disagreement.

## F7.2 — the first live Fable saga, and what it took to get there (2026-09-02)

The plan's line for this point reads like a demo script: install, sign in, pick Fable, switch to
agent mode, run a saga, reset it. The first attempt died on the saga's first command, and that is
the point of running things for real.

Two things were wrong. Claude Code 2.1.258 answers a Bash command it will not run with a
`system/permission_denied` frame whose `message` is a plain string, and kolk's adapter had typed
that field as an object — so one denial ended the turn with a Go struct dump for an error. And the
denial itself should never have happened under `-P full-auto`: plan 04 §4.2 maps kolk's full-auto
onto the vendor's `bypassPermissions`, and nothing had ever built the mapping, so the child ran
`acceptEdits` with nobody there to approve, could edit files, and could run nothing. Both are fixed
in `8bb243f0`, both anchored — one by a real capture of the vendor's frames, the other by tests at
all three layers — and both guards go red under mutation.

The whole thing is captured verbatim in
[`docs/transcripts/f72-fable-saga-2026-09-02.txt`](transcripts/f72-fable-saga-2026-09-02.txt): a pty
with `TERM=dumb`, one line sent per prompt, colour stripped, nothing else touched. The decisive
exchanges, quoted from it.

The session opens, names the loss, and shows where it stands:

```text
full-auto on claude: the vendor child runs with bypassPermissions — kolk's hardline blocklist does not apply inside it, and the child keeps this mode until the session ends.
kolk — mode: code · effort: medium · model: claude-fable  (full-auto)
session: s_01M1HYTEP4PA4TPD084TN1P8YK
Type your request, or /help for commands. Ctrl+C interrupts a turn, /exit quits.

❯
```

`/mode agent` restarts the child and prints the lane:

```text
=== 21:01:26 send: /mode agent ===
/mode agent
mode: agent
claude restarted in agent mode (claude-fable (Claude Max, via the claude CLI))
agent lane: claude-fable → claude-opus → claude-sonnet → claude-haiku

❯
```

The saga's first wake, planning and running chapter 1 — with real commands this time:

```text
=== 21:01:26 send: Build a tiny Go CLI called tinytodo with add, list and done subcommands that store tasks in tasks.json, with unit tests and a README. /saga ===
Build a tiny Go CLI called tinytodo with add, list and done subcommands that store tasks in tasks.json, with unit tests and a README. /saga
chapter 1: Initialize the Go module and add a main.go with a subcommand dispatcher that prints usage for add, list and done.
◆ planning (claude-fable)…
◆ single-step task, running directly
kolk-agent I'll check the repo state, then init the module and write main.go.
· Bash: {"command":"ls -la && cat SAGA.md && go version","description":"Inspect repo and Go version"}
  → ok total 8

· Bash: {"command":"go mod init tinytodo 2>&1 && cat > main.go <<'EOF'\n// Command tinytodo is a tiny task m…
  → ok go: creating new go.mod: module tinytodo
Chapter 1 is done and verified.

**What changed**
- `go.mod` created with module name tinytodo, Go 1.27.
- `main.go` added with a `run(args) int` dispatcher. It handles add, list and done by printing their usage lines, prints full usage on help, and prints usage plus exits 1 on no command or an unknown command.

**Verification**
- `gofmt -l .` reported nothing, `go vet ./...` passed, `go build` succeeded.
- Smoke test: no args and an unknown command both exit 1 with usage. Each of add, list and done prints its usage line and exits 0.

The dispatcher is a plain function returning an exit code, so later chapters can unit test it without spawning a process. Next chapter should add the task model and tasks.json load and save.
  [agent · claude-fable-5-1 · 1150 tok · $0.1400 · 18013ms]
saga "Build a tiny Go CLI called tinytodo with add, list and done subcommands that store tasks in tasks.json, with unit tests and a README.": wake complete at chapter 1. Include /saga in your next request for the next chapter.

❯
```

The planner chose six chapters where the plan's author had imagined three; the artifact reached
`completed` on the seventh wake, which is what the reset rule in plan 10 waits for:

```text
saga "Build a tiny Go CLI called tinytodo with add, list and done subcommands that store tasks in tasks.json, with unit tests and a README.": every acceptance criterion is met. SAGA.md is finished; the next /saga request archives it and starts a new saga.

❯
```

And the reset — a new goal on a finished artifact archives it and starts over:

```text
saga "Build a tiny Go CLI called tinytodo with add, list and done subcommands that store tasks in tasks.json, with unit tests and a README." was completed; archived to SAGA.20260902-180126.md. starting a new saga "Add a --json flag to tinytodo list that prints the tasks as a JSON array, with a unit test.".
chapter 1: Add a --json flag to the list subcommand that prints the tasks as an indented JSON array, with a unit test.
◆ planning (claude-fable)…
◆ single-step task, running directly
kolk-agent I'll extend listTasks with a JSON mode, wire a --json flag in main.go, add tests, and update the README.
· Bash: {"command":"grep -n \"listTasks\\|list \" main.go commands.go commands_test.go README.md","descripti…
  → ok main.go:15:  list         list all tasks

· Bash: {"command":"python3 - <<'EOF'\nimport re\n# commands.go\np='commands.go'; s=open(p).read()\ns=s.repl…
  → ok commands_test.go
gofmt flagged commands_test.go (import ordering). Fixing that and rerunning.
· Bash: {"command":"gofmt -w commands_test.go && gofmt -l . && go vet ./... && go test ./... 2>&1 | tail -2 …
  → ok ok  	tinytodo	(cached)
Chapter 1 is done and verified.

**What changed**
- `commands.go` gives `listTasks` an asJSON parameter. When set, it writes the tasks as an indented JSON array with a trailing newline, and an empty store prints an empty array.
- `main.go` accepts an optional --json argument on list. Any other argument prints the list usage line and exits 1. The top-level usage text now shows the flag.
- `commands_test.go` adds tests that JSON output is an indented array that round-trips back to the same tasks, that an empty store yields an empty array, and that run rejects unknown list arguments. Existing list tests pass false for the new parameter.
- `README.md` documents the flag in the usage block and list section with example output.

**Verification**
- gofmt reports nothing after formatting the test file, `go vet` passes, and all tests pass under `go test ./...`.
- Smoke test in a temp dir: list --json printed an empty array before any adds, then the full indented array after adding and completing tasks. Plain list still prints text lines, and an unknown flag exits 1 with usage.
  [agent · claude-fable-5-1 · 2582 tok · $0.3357 · 36211ms]
saga "Add a --json flag to tinytodo list that prints the tasks as a JSON array, with a unit test.": wake complete at chapter 1. Include /saga in your next request for the next chapter.

❯
```

Two more things surfaced on the way and are recorded in the F7 dossier rather than fixed here in
full: a gateway model id turned up in the *claude* catalog as verified, with Fable's exact id beside
it, because the persistent child answers whatever it is asked on the model it was spawned with —
the recorder now refuses to verify a model the vendor does not list, and says so once, but which
call asked for that model is still open. And a resumed session restores model and effort but not
mode, so `/mode agent` had to be repeated every wake.

## F6 — four rules that had more than one implementation (2026-09-02)

Nothing here was broken, which is the point: these are the places where the next break would have
come from. Four checks on a directory, written three times with three wordings. Two REPLs, each with
a branch that called the shared prompt boundary and another that inlined what the boundary does,
under a copy of the same error block. A saga loop with two bodies that had already drifted. And a
subagent port that could not carry the execution envelope, which `openSubagentBackend` silently
preferred whenever a host set it — so reaching for the simpler name got you a child with no
workspace confinement and no network declaration, with nothing to tell you.

That last one is the reason a shim was the wrong answer. The plan allowed one; a port that cannot
carry the envelope cannot be confined, so keeping it under any name keeps the hole. It went, and
every subagent test grew a workspace as a result — which is the product's own invariant arriving in
the tests, not an accommodation.

The extraction paid for itself immediately. Folding the two saga loops into one `step` lost a
distinction the copies had held by accident: a *planner* that fails has produced no chapter, so
counting it as a chapter failure and continuing asks a broken planner the same question until the
doom threshold stops it. `TestAPlannerThatFailsStopsTheRun` went red on the first run with the
message "a failing planner reported success", which is a test earning its keep years after it was
written.

One thing worth saying about the vendor rule. `validateClaudeExecutionOptions` was a free function
named for one vendor, called from Claude's three constructors and nowhere else — which is exactly how
Codex ended up without the invariant. It is a table keyed on the envelope's provider now: Claude has
no network switch and is refused a network-disabled envelope, Codex has one, and the next provider is
a row rather than a call site someone has to remember.

## F5 — the work a turn was doing twice (2026-09-02)

Measure first was the rule, and it paid: the guess would have been "argv building is cheap, leave
it", and the measurement said 48 of the 54 allocations in building one Codex turn's argv were
re-validating an envelope the constructor had already validated — every turn, for every subagent.
The fix is a single unexported bool. It is trustworthy *because* it is unexported: an envelope built
outside the package cannot claim to be validated, so the check still runs for everyone who has not
earned the right to skip it. Six allocations remain, against fifty-four.

The Claude finding was plainer. `StreamChatObserved` built a full one-shot invocation at the top of
the function and then, on the persistent path — which is every ordinary session — returned without
ever using it. Fifty-three allocations and a full envelope validation per turn, for an argv nobody
ran. It is built below that return now.

Both tests prove the absence behaviourally rather than by counting: delete the workspace after
construction, and a turn that re-validates fails while a turn that trusts the constructor does not.
That is a better assertion than a benchmark threshold, which would be a number nobody could defend
on a different machine.

One thing was got wrong on the way. Teaching `executionOptionsEmpty` about the new field, I also
added `Efforts` to it — and an efforts-only envelope then looked *delegated*, which made the
session's own Codex invocation start overriding the user's `~/.codex/config.toml` network setting.
F2's test caught it in the same run, which is the argument for having written that test at all.

## TUI progress-log observability — C5 queued 2026-09-01

The requested Codex/Claude-style work log is recorded as a dedicated future checkpoint. It will
consume the existing lifecycle stream and render concise, ordered, bounded summaries for commands,
file edits, verification, checkpoint transitions, and subagents. Ephemeral spinner/status state will
remain separate from persistent completed entries, with stable semantic colors, narrow/no-color
fallbacks, ANSI/control-byte sanitization, secret redaction, and reload reconstruction. The
checkpoint explicitly covers concurrent ordering, start/finish replacement, aggregation, cancellation
and failure, `agent [i/n] — model — effort — summary`, and race/mutation tests. It does not change
execution scheduling or SAGA semantics and remains queued behind the inline SAGA routing/lifecycle
checkpoints. No implementation or provider turn was performed for C5.

## The sandbox has a switch before it has an enforcer — V34.1e.0 closed 2026-09-05

Plan 13 accepted OS-level sandboxing into v1 and left the mechanism to "select and prove under
V34.1e", which was referenced eight times in the ledger and defined nowhere. §7.2 now decides it —
Seatbelt on macOS, Landlock on Linux, one policy, fail closed — and this leaf ships the part every
enforcer will read: the policy type, the switch, and the refusal.

The refusal is a `Result`, not an error, and that was the one design choice worth arguing about. In
this tree `Run`'s error means "the turn was cancelled" and nothing else; a non-zero exit is a
successful Run with a failing Result, because the model should see a failure and react to it. A
sandbox that cannot be established is the same kind of fact: "I would not run this, here is what is
missing, here is the switch" belongs in the conversation, not in an abort. So the command does not
run, the exit code is -1, and the Failure text names the reason and `/sandbox off` verbatim.

The owner changed the default mid-leaf, from on to off, and the plan was amended in the same session
rather than left to drift: the sandbox is opt-in, `/sandbox on` turns it on for the session, and the
one rule that survives is that the state is always explicit — no `auto`, because a sandbox that
downgrades itself is one nobody notices. Default-off weakens the "yolo inside a sandbox" pairing, and
the mitigation is deliberately small: choosing `/full-auto` prints one suggestion, once, and never
throws the switch itself. It also does not mean offline. The sandbox confines writes; network stays
allowed for the user's own commands, so `go test` still fetches.

Red first, and the red was clean: three packages failed to build on exactly the missing symbols and
nothing else. Thirteen tests then went green, `internal/shell` under the race detector because the
mechanism probe is a package variable that tests override.

Two things were got right by the tree rather than by me. `NetworkDeny` was written and then removed
— nothing reads it until the network leaf, and an exported constant with no user is the kind of
promise `arch`'s dead-export check exists to refuse; it arrives with V34.1e.3. And `cmd_sandbox.go`
called `os.UserHomeDir` to build the credential denylist, and `arch` failed the build: home-directory
lookups have exactly one owner, `internal/paths`, so that "the engine touches no OS" is a property
and not a habit. `paths.UserHomeDir()` is the seam, and the fix was one line. The rule caught it in
under a second, which is the whole argument for having rules that are data enforced by Go instead of
conventions enforced by review.

Nothing public changes. The README's "no general execution sandbox", the capabilities rows and the
comparison cells all still say so, because nothing enforces anything yet; they flip in V34.1e.6, in
one commit, with the site pins that guard them. `/sandbox` does appear in `kolk help` and the README's
command list, and turning it on tells you truthfully that it cannot yet be established here.

## The sandbox refuses for real on macOS — V34.1e.1 closed 2026-09-05

Seatbelt, through `/usr/bin/sandbox-exec -p` with a profile rendered from the policy. The leaf was
built the way the contract asks and it mattered here more than usual, because the red had to be the
*right* red. A sandboxed command can be stopped two ways: kolk declining to run it at all, or the
kernel refusing it while it runs. Only the second is a sandbox. So the escape tests assert that the
command ran -- a real exit code -- and that the output says `Operation not permitted`. Before the
enforcer existed every one of them failed with "kolk declined to run the command instead of the
sandbox refusing it", which is exactly the failure that proves the test can tell the two apart.

Two properties of Seatbelt shaped the generator. Rules match on the real path, so every path is
resolved through its symlinks first: `/tmp` is `/private/tmp`, `t.TempDir()` is under
`/private/var/folders`, and a profile that names the unresolved path matches nothing and refuses
everything. And the last matching rule wins, so the credential denylist is written after the broad
allows -- which is what keeps `~/.ssh` refused when the root has been widened to the whole home
directory, the case test 4 exists for.

Test 8 changed the plan. `go test` on a trivial fixture inside the root failed, because Go writes its
build cache to `~/Library/Caches/go-build`, its module cache to `~/go/pkg/mod`, and its scratch to
`$TMPDIR`, none of which are the root. A sandbox that breaks `go test` is a sandbox nobody turns on.
Plan 13 §7.2 said writes are root and temp only; it now also says the toolchain caches, and the
policy carries them as `Writable` -- the user cache dir through a new `paths.UserCacheDir()` seam,
since `internal/paths` is the one owner of that lookup, plus `GOPATH` and `GOMODCACHE`, honouring the
environment when set and Go's defaults when not, because that is what the toolchain will do. `Run`
also sets the child's `TMPDIR` to the policy's temp. The profile goes inline rather than through the
0600 file the plan first described: it holds only paths, and a file would need a lifetime, a cleanup
and a race with the process that reads it.

The cross-package test seam the previous record worried about turned out to be unnecessary. The
`tools` test asked for a sandbox that could not be established by naming a root that does not exist,
which no enforcer can resolve. On macOS that refusal comes from the generator; elsewhere from the
probe; the model reads the same sentence either way.

Nothing public flips. On this machine `/sandbox on` now confines writes for real, and the README still
says there is no general execution sandbox. That is an under-claim, and it is deliberate: the
statements change together in V34.1e.6, with the site pins that guard them, once Linux is real too.

## Linux gets its child before it gets its rules — V34.1e.2a closed 2026-09-05

Leaf 2 was subdivided before a line of it was written, for a reason the machine made plain: there is
no Linux kernel here. No colima or lima instance, docker's daemon down, and Landlock is a kernel
feature. A leaf whose red cannot be observed is not a leaf, so 2a is everything that can be proven on
this Mac and cross-compiled for the rest, 2b is the ruleset and the escape tests, and 2c is running
them on a real kernel — which CI's ubuntu runner provides on a pull request, so no VM is needed.

`x/sys` v0.47 turned out to ship Landlock's constants and attr structs and none of the syscall
wrappers, so the calls are raw `unix.Syscall` on the sysnums, which are the same on every Linux
architecture. The probe asks the kernel its ABI and reports `landlock vN`; `ENOSYS` and `EOPNOTSUPP`
refuse with the kernel floor named.

Go has no pre-exec hook, so the confined child is kolk itself, re-executed in front of the command.
The plan said an internal `landlock-exec` verb. That would have been a fifth outside-session command
on a surface the same plan, the README, the site guard and two tests insist has exactly four. The
entry is gated on an environment variable instead, checked at the top of `main` before an app is
built, with the policy as JSON in a second variable — paths and a network word, nothing secret. The
child strips both before it execs, or a `kolk` run inside the sandbox would think it was the child.

The one decision worth defending is that the linux child *refuses*. It has no rules yet; the honest
options were to refuse, or to exec the command unconfined and call it progress. A child that quietly
runs unconfined is the exact silent downgrade §7.2 exists to forbid, so `applyLandlock` returns an
error and the exit code is 125 until 2b gives it a body.

Two gates earned their keep. The third-party allow-list refused `x/sys` in `internal/shell` until it
was added with a reason — which is the point of a budget rather than a convention — and the rot test
that deletes unused allowances accepted it, because the scanner parses linux-tagged files on any
host. Red was two packages failing to build on exactly the missing names; green on darwin under the
race detector, the Seatbelt tests intact, and the tree building for linux/amd64, linux/arm64 and
windows. That is as far as a Mac can take Landlock; the next step needs a kernel, and CI has one.

## Landlock confines for real, and the kernel taught two things a Mac could not — V34.1e.2b/2c closed 2026-09-05

The leaf ran on a pull request because there is no Linux kernel on the development machine and CI
has one. A tests-only commit went first, and ubuntu reported exactly the red the tests were built to
show: every escape test failed with "the confined child refused before running the command", which is
the child declining for want of rules — not a kernel refusal, not a compile error. Then the ruleset,
and it took two attempts, because Landlock differs from Seatbelt in two ways that only a running
kernel exposes.

The first is that there is no deny. Seatbelt lets a later `(deny …)` win over an earlier allow, so
"everything under the home except `.ssh`" is one line. Landlock can only grant, and a rule on a
directory grants everything beneath it. The read grant already coped: walk the tree, grant siblings
whole, descend only along the ancestors of a denied path. The write grant did not — it was one rule
on the root — and test 4, which widens the root to the whole home, showed `~/.ssh` writable. The walk
is now `grantTree` and serves both access sets. Tests 4 and 9 pin the two halves.

The second is what "re-execute yourself" means under `go test`. The confined child is kolk itself,
and in a test the running program is the test binary. `internal/shell` had the `TestMain` that hands
the child entry `os.Args` before the framework sees them; `internal/tools` did not. Its refusal test
asked for a sandbox with a root that does not exist. On darwin the profile generator refused in the
parent. On linux the parent only encoded the policy, forked, and the child — the `tools` test binary —
ignored the environment it did not know to check and ran the whole suite again, which ran the test
again, twelve levels deep, until timeouts stopped it. Two fixes, both kept: `prepareSandbox`
validates root and temp in the parent exactly as Seatbelt does, so a doomed policy never forks; and
`internal/tools` intercepts the re-exec too, because a future test there could sandbox a real
command and the recursion would be back.

Lint added a third lesson, cheaper than the other two. golangci on darwin does not analyse
linux-tagged files, so four findings — `%v` on an `errno` where `%w` belongs, two capitalised error
strings, two unchecked `unix.Close` — reached CI first. `GOOS=linux golangci-lint run` from the Mac
finds all four; it is in the loop now, before the push rather than after.

Landlock is real on Linux and Seatbelt is real on macOS. Nothing public says so yet. That flips in
V34.1e.6, together, with the pins that guard each statement.

## The network deny is enforced, or refused — V34.1e.3 closed 2026-09-05

One word in the policy, one line in each enforcer, and a refusal where the kernel cannot keep the
promise. Red first on both runners: a TCP connect under `network = deny` printed `connected`, and a
simulated Landlock ABI 3 asked for a deny handed back no error. Then the two lines.

Seatbelt's is `(deny network*)`. A probe earlier settled two things the test needed to know: a shell
still starts under it, and `curl` fails silently — exit 7, not a word — so the escape test connects
through bash's `/dev/tcp`, which prints the kernel's own phrase. The test opens a real loopback
listener first, and a control test makes the same connect under `allow` and requires `connected`,
because a refusal against a closed port would prove nothing.

Landlock's line is `Access_net` on the ruleset. Its network rules are allow-only like its filesystem
rules, so handling connect and bind and then adding no port rule denies every TCP connect and bind —
which is precisely the policy. It exists only from ABI 4, Linux 6.7. Below that the parent refuses in
`prepareSandbox`, naming the floor and the two ways out, before any child is forked: the plan's rule
that a deny the kernel cannot enforce is refused, never approximated. The ABI probe went behind a
variable so a Mac can stand in for a kernel it does not have, and the refusal has a test.

Guard rails failed on the red commit, and correctly: `NetworkDeny` was reachable only from tests,
which is the exact reason it was deferred out of leaf 0. The green commit reads it in both enforcers
and the gate passed. What this leaf does not do is decide *when* the user's own commands get a deny.
§7.1 governs delegated children; in-process subagents inherit the parent's policy. Giving a task
kind a deny is a design question for the owner, and it is written down as one rather than slipped in.

## The sandbox says what it is doing — V34.1e.4 closed 2026-09-05

Three places the user already looks, each told the truth in one line. A sandboxed command that fails
with the kernel's own phrase — `Operation not permitted`, `Permission denied` — gets exactly one
bounded line under its exit error: what is confined, whether the network is allowed, and the switch.
It does not say the sandbox caused the failure, because it does not know that; the phrase is a strong
hint and an overstated line is worse than none. Success, an ordinary non-zero exit, kolk's own
refusal and a timeout get nothing.

`/doctor` reports what would enforce a policy here — Seatbelt, Landlock with its ABI, or why nothing
can — and whether a network deny could be kept on this machine, so a pasted report explains why
`/sandbox on` did or did not take. The status line carries a `sandbox` row: `off` is a word there,
never a blank, since the one rule that survived the switch to opt-in is that the state is always
visible. The row also has a third value the plan never named: `on, unenforced`, for a policy set
where nothing can enforce it. In that state every command refuses, and the user should see why
before the first refusal rather than after.

The leaf is platform-neutral, so it closed on main without a PR: the linux-tagged files were vetted
and linted from the Mac with `GOOS=linux`, as leaf 2 taught. Red was observed the ordinary way — a
test asked the status for a field it did not have. Public claims are still unchanged; V34.1e.5
measures the wrapper's cost, and only V34.1e.6 flips anything.

## The wrapper costs two to seven milliseconds — V34.1e.5 closed 2026-09-05

A sandbox that made every `ls` feel slow would be a sandbox people switch off, so the leaf was a
measurement first. The shell package now times a bare `true` against a sandboxed one, p50 of
twenty-one runs, and holds the difference to the same two lines the binary's cold start is held to:
twenty milliseconds earns a warning, thirty fails the test. The budgets script lifts the line into
its log beside cold start from the one verbose run it already makes, and treats a missing line as an
error rather than silence.

The numbers: about six milliseconds on this Mac, where `sandbox-exec` compiles a profile per command,
and two on the ubuntu runner, where kolk re-executes itself and installs a Landlock ruleset before
handing over to the shell. The plan had guessed ten to thirty. It is corrected to what was measured.

The second half was a property, not a number. The cancel ladder kills a process group so that
`npm test &` does not outlive a cancelled turn; the question was whether a wrapper in front of the
shell breaks that. It does not, and the reason is worth pinning: both enforcers exec the command in
place, so the wrapper *becomes* the shell and the group leader. Two twins of the grandchild test run
under a policy — a timeout and a cancellation — and both pass. To be sure they could fail, Setpgid
was switched off for a moment: both reported a grandchild surviving through the wrapper, which is the
exact regression a future forking wrapper would introduce. Switched back, both pass. Nothing public
has changed yet. V34.1e.6 is the flip, and it needs the owner.

## The flip — V34.1e.6 closed 2026-09-05

Six leaves said nothing in public. This one says it, everywhere at once, and only what the tests
can defend. The README's "no general execution sandbox" became: opt-in, off by default, `/sandbox
on`; Seatbelt on macOS, Landlock on Linux 5.13 or newer; writes confined to the project, temp and the
toolchain caches; credentials unreadable even inside a widened root; a network deny the kernel cannot
enforce refused rather than approximated. The capabilities card moved from "Designed, not shipped" to
"Available now" and carries the escape-test count and the measured cost. `llms.txt` follows.

The comparison pages were the delicate part, because a flipped claim about kolk changes a sentence
about someone else. Codex sandboxes by default with three modes; kolk sandboxes on request with one,
so the card now names that residual gap instead of a capability gap. Claude Code's sandboxed Bash tool
was verified today from its own documentation — Seatbelt on macOS, bubblewrap on Linux and WSL2,
network isolation by allowed domain — and the card says both sandbox the bash tool and that Claude
Code's network rules are finer. Its default state could not be read from the page and is not claimed.

The site guard learned an inverse pin. `contains` proves the new sentence is present; `not_contains`
proves the old one is gone, in every page that carried it, so a stale copy nobody re-read cannot
outlive the flip. V34.1e is closed: one policy, two enforcers, fail closed, off until asked.

## The login child gets the same environment as every other child — V34.1b closed 2026-09-05

Two of kolk's three child paths had a proof that no credential-shaped variable reaches them. The
third, the one that gets the keyboard, had none — and on inspection had no scrubbing either. The
`/plans login` handover left `exec.Cmd.Env` nil, which in Go means "inherit everything", so the
vendor's login process received the parent's `OPENROUTER_API_KEY` a moment after kolk printed that it
would not see credentials. A sentinel test read all twelve canaries back. One line fixed it: the same
`inheritedEnv` the other paths use, with `GOFLAGS` surviving to prove it is a denylist and not a wipe.

The scope said the own-window runner would be inspected and left alone. Inspection changed that: it
had the identical nil `Env`, and a terminal emulator on Linux inherits its parent's environment and
hands it to the `sh -c` it runs. Same defect, same fix, its own red-first test with a fake `$TERMINAL`
standing in for the emulator. The widening is recorded in the ledger rather than folded in silently.
V34.1b is closed; V34.1c, confidential and symlink-safe checkpoints, is next.

## A checkpoint that cannot be turned against its owner — V34.1c closed 2026-09-05

Three small findings in the copy store, each with a red that was easy to see once looked for. A
file removed after its edit and then rewound came back at 0644, whatever it had been — the restore
had to create it, and creating is where a mode gets invented. The shadow store did the same through
git, which recreates a changed file at umask mode. Both now give a file back its own mode.

The second finding was the serious one. A rewind wrote the backup's bytes to the recorded path with
`os.WriteFile`, which follows a symbolic link. A link planted at the path between the edit and the
undo — by a bash command, or by something bash left running — turned "put my file back" into a write
into `authorized_keys`, and a directory swapped for a link did the same one level up. Both observed.
The fix is a root-anchored write: open the project root once, walk each component relative to the
previous descriptor with `O_NOFOLLOW`, and `renameat` onto the final name, which replaces a link
rather than following it. The store also records where each path resolved when it was backed up and
refuses a restore whose answer has changed, naming both paths and the way out. Darwin's stdlib has no
`openat`, so this is the second package allowed `x/sys`, for the same reason as Landlock.

The third was a policy gap rather than a bug. Backups must keep secrets byte-exact, because the edit
people most want undone is the one to `.env`; what they must never do is show them. `/diff` now
scrubs every line it renders, both sides, and plan 32 says in words what the store does with a secret
it holds. V34.1d, bounded and scrubbed outputs, is next.

## Nothing kolk prints, keeps or accepts can carry a secret by accident — V34.1d closed 2026-09-05

Four small leaves with one shape: find the sink or the entry point, prove the leak, close it. A child
that printed eight megabytes cost eight megabytes before the tool layer cut it to twelve thousand
characters; the shell now keeps the first megabyte and counts the rest, and the model's truncation
note counts what kolk never held. The provider client already scrubbed its HTTP errors but not its
transport errors, and net/http keeps a URL's username in those — where people put tokens — so every
error now leaves through the scrubber whatever path made it. A base URL of the form token@host is
refused wherever it can arrive, and the V34.1a endpoint matrix moved those shapes from "keyless" to
"refused".

The last leaf was about hands, not code paths. `kolk serve --token` put a bearer secret in `ps` and
shell history when an environment variable and device pairing already existed, so the flag form is
refused. `/key <key>` did the same in the terminal's scrollback; `/key` now reads the key with echo
off, and inside the TUI, where kolk owns the terminal, through a masked overlay that shows one dot
per character and delivers the value once, with the command history keeping only the bare word. The
pasted form is refused everywhere, with both ways in named and the key never repeated. Between 4b and
4c the TUI kept accepting the paste for one commit, pinned by a test, so nobody was left without a
way to enter a key; 4c flipped it on purpose. V34.1 is closed. V34.2 is next, and the flaky engine
test seen on run 33969381063 is the first thing it owes an explanation.

## Turns finish coherently — V34.2 closed 2026-09-05

Six leaves about the same thing: a turn that stops — by success, by error, by cancellation — has
stopped everywhere, and nothing about it keeps moving afterwards. The first red was already on main:
a task goroutine released its provider after reporting its result, and on cancellation the runner
returned while other goroutines were still inside their turns, free to write results, end checkpoints
and record cost into a turn the caller had declared done. The runner now drains every task before it
returns, and each task closes its backend before it reports.

Two deadlocks and a race followed. A provider child whose grandchild kept the pipes open in its own
session could hang `Close` forever; it now returns within a stated bound whatever the grandchild does.
`Save` marshalled the session without the lock that appends hold, so an autosave during a turn could
snapshot a slice half-written. `/undo task` left its reconciliation message for the next autosave,
and could take back a later task's work along with the earlier one, and could be applied twice; now
it keeps what a later task also changed, saves at once, and spends the snapshot it used.

The transport contract had two holes: an errored turn published no terminal event, and both streams
dropped the retained replay the subscription had taken atomically. The ceiling on run cost could be
crossed by a whole wave of concurrent calls, each admitted while the total was still zero; admission
now reserves the worst known call for every task in flight and lets one task calibrate first, so the
ceiling can be exceeded by one call at most, as a sequential run always could. V34.2 is closed; V34.3,
transactional saga runs, is next.

## A saga that can fail without lying — V34.3c–e closed 2026-09-05

Three leaves, every one proven on a real repository rather than a scripted runner, because the
question was what git does, not what kolk asks it to do. Rollback was `git checkout -- .`: it threw
the user's own uncommitted edits away with the chapter's and left the chapter's new files behind. A
chapter now marks the tree before its worker runs — a `git stash create` object of the worktree as it
stood, the untracked files present, and the commit it stood on — and the mark travels in `SAGA.md`.
Rollback restores the snapshot, removes what the chapter added, and leaves the user's work exactly
where it was.

The mark paid for itself three more times. A chapter stopped mid-work was retried on top of the
abandoned attempt and `git add -A` committed it as if it had been meant; the retry now starts from the
mark. The same `git add -A` swept the user's dirty files into every chapter commit; a commit now holds
what differs from the mark plus the artifact. And when the artifact write after a commit failed, the
restart rolled the committed chapter back out of the worktree and did it again — visible only over a
dirty tree, where the mark has a snapshot older than the commit; the mark's recorded HEAD now tells a
resume that the work stands, and the one commit the restart still makes carries only the artifact,
the record that was lost. The saga's budget also learned to see the planner and the repair turn, which
spent on the same agent and reported nothing.

What remains of V34.3 is the owner's: 3f's running progress log in the TUI, and a live
start/stop/resume/rollback with an independent reviewer. V34.4, provider and local truth, is next.

## A paused turn comes back by itself, spending nothing to wait — V35.2b closed 2026-09-05

The owner's default for a limit is now whole: kolk stops when the model behind the session hits its
allowance, quota or capacity, and comes back on its own when the limit lifts, without a model in the
loop. The monitor is one goroutine per paused session. It waits for the reset the provider named, or
the kind's default when it named none, then asks a question that costs no tokens: the gateway's key
status for a keyed model, `/models` for a compatible endpoint, the sign-in check for a handover. When
the answer is yes, the pause is cleared, `provider.limit{resume}` is published, and the exact turn
that was waiting is handed to the surface to run on the same model. When the answer is no, or cannot
be had, the pause moves to the next reset and the monitor says when it will look again.

Two things were learned building it. The retry loop and the monitor both wait, and giving them one
hook made a test that blocked the monitor's wait block the retry's instead; the monitor now has its
own. And a turn that returns by itself must never run behind the person's back: the TUI enters it as
if typed, running now or queued behind the active turn, and the plain REPL runs it under the same
lock as a typed prompt, so no two turns ever share the backend. `continuity.resume manual` keeps the
pause for `/resume`, which lifts it whatever the clock says. The agent's `Close` joins the monitor,
so a session that leaves takes its monitor with it. Next is 2c, where the status line learns to say
`paused · reason · resumes HH:MM`.

## The pause is visible everywhere it matters — V35.2c closed 2026-09-05

A pause that only the engine knows about is a stall as far as the person reads. The same line now
appears wherever they look: on the status row, beside the cooldown notice, `paused · model · reason ·
resumes HH:MM`; in `/doctor`, which lists every session on disk still paused with the two ways out;
and in the pause message itself. The capabilities card for PAUSE went from Planned to Available now,
and its old sentence is pinned as a lie the site check will refuse if it ever comes back. That closes
V35.2: kolk stops when the model behind a session hits a limit, keeps the turn, waits without
spending, and continues by itself. What follows is V35.3, the recommendation of an equivalent model
on another subscription, which the owner wants gated by the tier equivalence V34.4a has yet to build.

## A model nobody has seen answer is not on a tier — V34.4a closed 2026-09-05

A vendor's catalog is what a login sees; it says nothing about which plan sees it. Kolk used to take
a model the vendor listed and the seed never heard of and put it on every tier the connector uses,
which is an invention dressed as a listing. The owner chose the conservative default: a discovered
model earns its tier rows with its first answered turn, the moment the catalog marks it verified.
Until then it is a row nowhere. The rule only works if the first turn can happen, so the resolver
learned one more step: a discovered name resolves onto the plan the signed-in connector has, with
the vendor's efforts and context, and when nobody is signed in the answer names the connector rather
than falling through to the keyed gateway. Two tests that had asserted the old listing now assert
the order the owner wants: verified first, rows after. V34.4b, the fifth effort level, is next.

## The dial grows a fifth rung — V34.4b closed 2026-09-05

Codex lists an `ultra` effort on its top models and kolk's dial stopped at `max`, so the rung was
reachable only by typing the vendor's word into a place that expected kolk's. The owner chose to
grow the dial: `ultra` is now the fifth canonical level, `u` or `5`, above `max` on tool rounds,
orchestration width and timeout, with its own tier. It stopped being a legacy spelling of `max` the
same day, which the plan records with the date. The ladder every plan is measured on gained the
rung too, so a Claude plan that stops at `max` clamps `ultra` and says so, while a Codex model
whose vendor set lists `ultra` reaches it, and one whose set stops at `xhigh` refuses by name. Seven
tests had pinned the old alias, one of them in the dash, where a record spelled `ultra` now counts
as ultra rather than max; each was re-read rather than flipped. V34.4c, the next four providers, is
the last of V34.4's owner decisions and a large one; V35.3 RECOMMEND can now be built on a
five-rung equivalence.

## Where each provider stands, as data — V34.4c.0 closed 2026-09-05

The owner chose Google, xAI, Perplexity and GitHub as the next providers. Before a line of backend
code, each vendor's current documentation was read, and what was read changed the plan. GitHub Models,
the only API path GitHub had, was retired on 2026-07-30, so GitHub is a Copilot CLI handover and
nothing else. Perplexity's chat completions is deprecated with a date, and its Agent API is shaped like
the Responses API, which kolk does not speak, so that row waits on an owner decision rather than on
engineering. Google's and xAI's OpenAI-compatible endpoints have everything a backend needs and are
blocked only on kolk taking a key for an origin other than OpenRouter. Two vendors' terms pages
refused a read-only fetch; that is written down as unverified, not guessed.

All of it is now a table in the provider package with a gate: every provider kolk names has a
disposition with its evidence and dates, and no model row may claim a provider-CLI path for a
provider that is not shipped. The four leaves that follow are cut to those findings: keyed vendor
origins, the Copilot handover, the Perplexity decision, and the surfaces.

## A vendor's key goes to the vendor and nowhere else — V34.4c.1a closed 2026-09-05

Until today kolk took a key for one origin, OpenRouter, and a base URL pointing at any other host got
a keyless client — so an xAI key exported the way xAI documents it was dropped on the floor. The
client now knows the two owner-chosen vendor origins from their dispositions and builds a keyed
client for them through the same binding transport the gateway uses: the key is attached only to
requests for that vendor's documented base, and a request to any other host through the same client
is refused without the key appearing in the error. A vendor client without a key says which key, in
the vendor's own words. The CLI's single construction site routes a vendor base to it, the key store
already filed keys under the vendor's name from their shape, and `/doctor` lists what it can see.
What is not yet true is written as the next leaf: reasoning effort is not projected onto the
vendor's vocabulary, cost is not labelled, a free Gemini key is not yet told its inputs train the
model, and nothing says shipped.

## The rung reaches the vendor in the vendor's word — V34.4c.1b.i closed 2026-09-05

Plan 07 promised that effort governs the provider's reasoning depth. Reading the request build for
this leaf showed no code had ever sent a reasoning parameter to any provider: the dimension was
designed, not built. It is built now for the two keyed vendor origins, where the vocabulary is
known: the turn carries its rung in the context, and a vendor client says it in the vendor's word,
`xhigh` for xAI's top two rungs and `high` for Google's. The gateway and compatible endpoints get no
reasoning field at all, pinned by body, because plan 03 counted eight vocabularies among the models
they front and a wrong word is a refused request. The same reading found a regression from the day
before: widening "needs a key" to the vendor origins had started sending OpenRouter's private usage
flag to them. It goes to the gateway alone again. What remains for the vendor rows is the honest
billing label, the free-tier notice for Gemini, a live probe of xAI's model listing, and the flip.

## A turn says how it is paid for — V34.4c.1b.ii, the billing label, closed 2026-09-06

Kolk's usage log had one number for what a call cost, and one number cannot tell a free turn from a
metered turn the vendor did not price in its reply. With a paid xAI key that meant the dash would
have shown grok at $0.00, which is the estimate-as-billing lie plan 24 forbids, turned inside out.
Every reply now carries how it is paid for, decided where the truth is known: the client's origin
says gateway, metered, local or unknown, and a handover says subscription. The record keeps the
word beside the cost, the aggregate keeps one mode per model or admits it is mixed, and the dash
prints a figure where there is one and the mode in words where there is not. No estimate is
computed from token prices anywhere; that stays a rule. Next in this leaf: a Google key told before
its first turn that the unpaid tier trains on inputs.

## A Google key is told what its terms say — V34.4c.1b.ii, the notice, closed 2026-09-06

Google's Gemini API terms draw a line kolk cannot see from a key: on the unpaid tier what you send
is used to improve Google's products and may be read by people, and on a paid key it is not. Kolk
cannot tell which tier a key is on without asking, so it tells every Google key the terms' own
words, with their date, once at the session's start and before any turn. xAI, whose terms refused
to be read, gets silence rather than an invented warning. The notice lives with the disposition,
beside the evidence it came from, so the next reading of the terms updates one place.

## The status line and the plans table say what a key buys — V34.4c.1b.ii, the flip, 2026-09-06

The session now remembers how its turns were billed, folded into one word or an honest "mixed", and
the status line's cost cell reads it: a figure where one is known, a figure plus "+metered" where
unpriced turns also ran, "metered" or "subscription" where nothing is priced, and nothing at all for
a local model. The plans table grew Google's keyed row, the documented path to Gemini, beside the
three subscription rows that stay metadata, and every keyed vendor row says whether kolk holds the
key. The gate that every connector must list its models caught the new row at once; it lists through
the gateway's preview, marked as such, until a live keyed lister exists. A flaky disk test was
hardened on the way: two readings a moment apart differed by one block, and the claim was never
about the instant. What is left in this leaf needs a real key or your reading of xAI's terms.

## A Copilot handover built to the page, not to a run — V34.4c.2a closed 2026-09-06

GitHub's only path is its Copilot CLI, and the CLI documents a programmatic contract: one prompt on
the command line, only the response printed, a model flag, a switch that allows every tool, a way to
widen the allowed paths. Kolk now sends exactly that and nothing more, runs one process per turn
through the same line runner Codex uses, streams each printed line as it arrives, folds them into
one reply billed as the plan's turn, and ends a cancelled run with the context's error. Login is
where the page and kolk's own rule met: Copilot signs in inside its interface, and the login table
forbids guessing a subcommand, so copilot stays out of the table and gets a hint instead — type
/login inside, /exit to come back, or export a token with the Copilot Requests permission.

What did not happen is said as plainly: no live run. The binary is the owner's to install, and kolk
does not run third-party software on this machine unasked. So the output shape, the exit code and
what the CLI does with a tool when nothing is allowed are the documentation's claims until one
answered turn replaces them. The disposition stays at chosen, and the gate that refuses a model row
for an unshipped provider keeps refusing.

## Copilot answers through kolk — V34.4c.2b closed 2026-09-06

The owner installed the Copilot CLI, signed in, and said use it. Every claim the pages had made was
then replaced by an observation: there is a login subcommand; there is a JSONL event stream with the
reply, each tool's start and result, usage per model call, the model's capabilities and the plans it
is restricted to, and a terminal record with the session id; a session resumes; the Free plan
accepts only `auto` as its model and refuses an effort on it. The observation that shaped the code
most was the gate: without the flag that allows every tool, a non-interactive Copilot denies the
tool with "could not request permission from user", the model says "done" anyway, and the process
exits 0. Kolk now reads that denial out of the stream and makes it the turn's error, because a turn
that did nothing must never be reported as done.

The first real turn through kolk itself failed, and honestly: startup had handed the vendor the
plan-qualified name typed on the command line, which the vendor refused. The `/model` path already
settled on the plan's own model; startup now does too. The second turn answered on the model the
vendor chose, the connector is verified, and the usage log records the turn as the plan's, with its
own token counts and no invented price. The provider wall says GitHub works today.

## Which model could carry on, and why — V35.3 closed 2026-09-06

Until today a limit ended with one sentence, the same for every model: out of allowance, change a
setting to continue. Now it ends with a block. Which backend stopped and why. That the turn is kept
and when kolk resumes. The best equivalent among the person's own configured options, with the
command that applies it, and the others after it. And what was set aside, each with its reason:
cooling, too many rungs below, no rung known, free and not on the preferred list.

Equivalence is the rule the owner gave when asked: the same rung of the vendor ladder, or one
either side, and never a free model unless the person named it, so a run on a frontier model is not
quietly continued on a small one. Subscriptions come first, then paid, then free, and within a group
the person's own ratings decide. The ranking lives below the engine as pure functions that read
nothing and spend nothing; the engine passes in its ladder and its cooldowns; the surface assembles
the candidates from the connectors that have actually answered a turn. Nothing is applied. That is
the next three leaves, each an opt-in.

## The chain is walked when asked — V35.4 closed 2026-09-06

The recommendation already knew the order: every equivalent on a subscription, then on a paid key,
then the free models the person listed, ranked by their own ratings. Now `/continue` walks it. The
engine asks the surface to switch, since the surface owns the vendor processes; a hop that fails is
set aside with its reason and the next is tried; when one takes, the pause is lifted, the monitor
that was waiting for the reset is dismissed, the hop is printed and published, and the turn that was
waiting runs on the new model at the same effort. Before each hop the cooldown registry is reloaded,
so a limit another session met a minute ago is respected here — the owner's ask that sessions be
aware of each other, kept without any session waiting on another. Nothing about a hop is written
down. The person's own list, when they choose it, is the chain as written, eligibility applied and
equivalence not, because they wrote it. What is left is the two opt-ins: the settings that name the
mode, and the automatic walk under them.

## The continuity knobs, named the owner's way — V35.5 closed 2026-09-06

Four settings now say what a session does when its model hits a limit: whether it walks the chain at
all, which chain, the person's own list, and the order of the three billing groups. The defaults are
the owner's answers: off, auto, no list, subscriptions then paid then free. The two knobs kolk had
before are read as aliases of these for one more release, say so when asked, and an explicit
continuity key always wins over them. The order already reaches the ranking, so a person who puts
paid before subscriptions sees the paid equivalent lead the block; the list already reaches the
chain. What the mode itself does when it is on is the last leaf of the plan.

## A limit no longer ends the work — V35.6 closed 2026-09-06, and with it plan 35

With the mode on, the pause is followed at once by the walk: the session moves to the best
equivalent and the turn that hit the limit runs there, inside the same turn, so what the person
sees is the hop line and then the answer. Under ask, the block becomes one question per run — the
best, the next, or pause and resume later — and declining keeps the pause. Three hops per run is
the bound; past it kolk pauses rather than circles. The defaults are the owner's: off, so nothing
switches unless asked; free never in a chain unless listed; nothing about a hop written down.

Plan 35 is now whole. A limit is told apart from every other limit and remembered across sessions;
a paused turn comes back by itself without spending; the person is told what could carry on and
why; the chain is walked when asked, or by itself when the person said so. Six cards on the site
went from designed or planned to available in two days, each with a pin that fails if the old
wording ever returns.

## Where a key comes from, shown — V05.S.a closed 2026-09-06

Plan 05 wrote the chain a year ago in a table: a flag that is empty by design, one variable that
overrides everything, the provider's own variable from a short list nobody derives, and the store.
It also wrote the rule that makes the chain safe: a store that cannot answer stops the search with
its own name, because a locked keychain rendered as "no key" invites a second key that nobody
rotates. Both are code now, and the CLI's two resolvers are that one chain rather than two copies
of it. `kolk key --why` shows the links with the hit and what it shadowed, masks only; `/doctor`
says the same source kolk will use. The keychain that the card promises is next, built against the
security command's documented exit codes, with its live reading left for the owner because that
reading can raise the login password dialog.

## The keychain, built to the table — V05.S.b closed 2026-09-06

Plan 05 wrote six rules for the macOS keychain from six observed failures, and every one is code:
the write travels on stdin so no secret sits in argv; the login keychain is named on every call as
the last argument so nothing lands in whichever keychain happened to be default; the value is the
tagged base64 that keeps the security tool's output honest; the assembled line is refused before
the size at which the tool splits it; exit codes decide, never English; and a write is not a write
until it has been read back. The manifest routes each key to exactly one backend and the chain asks
exactly that one, so a locked keychain stops the search with its own name instead of inviting a
second key. Moving a key between backends reads, writes, proves, reroutes and only then deletes.

One thing did not happen, on purpose: no real keychain was touched, because a read against a
locked login keychain raises the macOS password dialog and the owner is asleep. The exit codes are
the man page's; the owner's first `kolk key --backend keychain` will be the live proof. The
SECRETS card says what shipped and only the claim the plan allows.

## Three looks, one layout — THEME closed 2026-09-06

The TUI had one palette per colour tier and a promise on the site of themes to come. Now a theme is
a pair of tiers behind a name, three of them: the product's purple, a cool blue, and a quiet one
with no hue at all that keeps only the colours that mean something, the diff and the warning. The
tier still follows what the terminal can show and a person who set NO_COLOR gets no colour from any
theme. The test that matters strips the escapes and proves the three renders are the same text in
the same places, because a theme that moved anything would be a change of behaviour dressed as a
change of look. `/theme` tries one for the session; the setting keeps it; nothing is written until
asked.

## Tool servers, over stdio, under the budget — G16.6 closed 2026-09-06

Plan 16 deferred MCP behind two blockers and both were already cleared: a rule could name a server's
tool, and the schemas had a budget that fails. What remained was the transport and the discipline
around it. The client speaks JSON-RPC over the shell's line process — the handshake, the list, the
call — and keeps a tool's own error apart from a transport failure, because the model should read
the first and kolk should handle the second. A server's tools join the built-ins under one name that
carries the server's, so one rule governs one server. The budget is respected by loading what fits
and naming what does not, with its cost, rather than letting a twelve-tool server eat the window
before the work starts. Without a rule, every call asks; only full-auto runs one unasked.

What did not happen is said plainly: no real server was started. The protocol is proven against an
in-memory server, and the process transport is the one Codex already runs through. The first
`/mcp add` of a real server will be the live proof, and HTTP plus the search-and-load bridge for
servers that do not fit remain the card's honest "still to come".

## Something to use it from — I26.7 closed 2026-09-06

The serve surface had been a server waiting for a client since I26.2 ratcheted it shut. The client
is what plan 26 asked for and nothing more: a page the server renders, with no script, whose
transcript is a stream that the browser draws as it arrives and whose only control is a box that
posts a turn. The hard part was the credential. A browser cannot send a bearer from a form, so the
pairing route learned to render a form while armed and to set a cookie on a right code — scoped to
the client path, HttpOnly, strict, never in a URL — and the middleware honours that cookie under the
client path alone, so the API's bearer rule is untouched. Every post from the page must come from
the same origin. The ratchets did their work: the test that pins the steer set failed the moment the
form post was mounted and grew by one on purpose, and the test that pins "a GET never pairs" was
re-read to "a GET renders and pairs nothing" with the device count as its proof. No browser opened
the page tonight; the owner's phone will.

## Every session, from a phone — I27.7 closed 2026-09-06

The dash already knew which sessions were live, which were blocked on a prompt, what each had cost
and which two shared a checkout; it showed that only on the machine. A paired device now sees the
same cards through the client, and each live card gained the one thing the plan asked for and the
dash had not: what source control is doing in that session's tree, the branch and how many files
differ, read through git under a deadline so a slow repository cannot hold the page. What the card
does not claim is steering a session other than the one the device paired with; a session is
steered through its own server, and a broker for the others is a design still to be written. The
arch gate caught two invented contexts on the way and both now come from the request.

## Coming back after an update — V36.1 closed 2026-09-06

The owner ran `/update` as the first thing in a fresh session and kolk did not come back: the new
binary said it could not load the session, then that it could not reach the provider. Neither
line was about the update. The restart named the session it had been in, trusting that sessions
save after every step, and a session with no step has no file. It now names a session only when
the file loads, and otherwise starts fresh with the model the user had chosen. The second line was
a mislabel rather than a second fault: the transport check asks whether an error is a net.Error,
and a plain errno answers yes, so a missing file was announced as an unreachable provider. File
errors are excluded before that check. Both were red first; what remains unproven is the live
restart itself, which the next release will exercise on the owner's machine.

## Writers together, one tree each — V36.2b and V36.2c closed 2026-09-06

The owner watched four edits run one at a time and asked why. The answer was a rule, not a
limit: the scheduler would not start a second writer on the shared tree, and every task kind but
two writes. The rule stays true for one tree, so the build gives each writer a tree: a detached
git worktree under the data directory, seeded with the user's uncommitted state and that seed
committed there so the task's later patch is its own work alone. What the task did comes back as
one binary patch, applied to the working tree only, under the run's lock and the snapshot that
`/undo` already keeps per task. A patch that does not fit is refused whole, kept beside the
store, and the task fails with git's own words. Where git cannot do this the task runs as before
and its row says why. The two leaves share a commit because the dead-export gate will not accept
plumbing without a caller, and the answer to that gate is a caller, not an allowlist entry. The
race detector earned its place: the tree was being removed after the task had reported, which
the vendor child's own release had long ago been written to avoid.

## The number, and the setting — V36.0 and V36.2d closed 2026-09-06

The owner asked for one orchestrated run on Claude Max and the number published. The run was
four tasks in a scratch module with the dial at max; the plan and the final answer ran on the
frontier model at max, three tasks at medium, one trivial task on the small model. Of the run's
tokens, 87% ran below the top rung and 13% on the small model. It is published on both
subscriptions pages as one dated paragraph that says it is one run. The same run was the first
on the binary with worktree isolation, and it did what the tests said: three writers started
together, the fourth the moment a slot freed, each in its own tree, all four landed, the store
empty after. The setting is `isolation`, worktree by default and shared on request, and the plan
print names the choice. Noted for the owner: the Claude Max window sat above 90% during the run.

## The terminal, on the page — V36.3 closed 2026-09-06

The owner sent two screenshots of agent mode and asked for the same thing on the site, animated,
clean and smooth. The section replays the run measured that morning in the lines kolk prints,
with four agent rows changing state on time and one agent's log zooming in over the transcript.
The whole scene is timings in the stylesheet; the script only starts it in view and replays it,
and under reduced motion the section is a still of the finished run. It was read, not assumed:
headless Chrome seeking the animations to chosen seconds found the first lines clipped, the log
card early and misplaced, and a digit off its baseline, and each was fixed before it shipped.

## The surfaces say the record's words — V34.4c.4 closed 2026-09-06

The disposition record has known since 2026-09-05 which vendors are chosen, which is under
investigation and which are deferred; the surfaces kept saying "listed" and "no adapter yet"
about all of them, and one plan row was named after a consumer plan that grants no API access.
Now `/plans`, the provider wall and `llms.txt` say each vendor's word from the record, a
subscription row of a key-only vendor says unsupported, and Perplexity's row is named after its
path. The test that once required "listed" was re-read rather than deleted: it guarded against
"available", and still does.

## Tab fills the word — V36.4 closed 2026-09-06

The owner wanted `/mode age` and Tab to become `/mode agent`, and the same for every command.
The composer completed names, models and settings but never a command's own vocabulary, so a
vocabulary per position now rides on the command table, one suggester matches the word being
typed, Tab fills it and Enter runs it. A table test reads each command's usage text and fails
the moment a word appears there that completion does not offer. The one gate that broke was a
pin on the update row's exact shape, re-read for the new column.

## v1.3.1 — released 2026-09-06

Tag v1.3.1 on the release commit; the verify and publish jobs both succeeded and the release
carries the four archives, the checksums and their sigstore bundle. The site's installer badge
and structured data say v1.3.1 and were live before the workflow finished. The Homebrew formula
for v1.3.1 was generated from the published checksums and left for the owner to read, as the
tap script asks; the tap still serves v1.3.0 until it lands.

## The agents' window — V37 closed 2026-09-07

The owner wanted the terminal to look like the illustration on the site: a window at the top
right while agents run, their rows and logs in it, closing by itself, and the transcript left
with a summary. The engine now says one line when the agents deploy and one when they finish
whenever a screen is receiving their statuses, and keeps the play-by-play for plain output. The
TUI keeps each agent's last steps and draws the window as the right-hand segment of the top
transcript rows, which the renderer already knew how to place; a narrow screen keeps the old
rows. The window lingers three seconds on the spinner's clock, so the test fires the timer
itself. Three older tests that pinned the full-width rows were re-read, not deleted.

## v1.3.2 — released 2026-09-07

Tag v1.3.2 on the release commit; verify and publish both succeeded (run 34082395875) and the
release carries the four archives, the checksums and their sigstore bundle. The agents' window
is the change. The Homebrew formula for v1.3.2 was generated from the published checksums and
left for the owner to read; the tap still serves v1.3.0 until one of them lands.

## What the agent is doing, and where the plan stands — V38.1 and V38.2 closed 2026-09-08

Two of the three things the owner asked for after watching a run. The spinner said "working" and
nothing more, while the engine already knew which tool was running and what the provider was
doing; that label now sits beside the spinner and is replaced on every update. And a session on
a subscription was reporting dollars it does not spend: the vendor's own plan windows, which
were being discarded unless they warned, are now kept as readings and drawn as meters above the
status rows, spent heavy and grey, remaining light and purple. The cost cell says "subscription"
and the run-cost line stays out. Two older tests were re-read rather than deleted: one required
a plain window reading to be dropped, the other assumed every limit event was news.

## Click to place the caret — V38.3 closed 2026-09-08

The last of the three. The frame now asks the terminal for button reports while it owns the
screen and hands them back whenever it lets go, a left press is mapped through the composer's
own wrap to a rune offset, and the caret goes there. The setting exists because reporting costs
the terminal its drag-select, which not everyone will trade. The work turned up a latent bug
worth more than the feature: the decoder recognised the wheel by prefix and left the rest of
the report in the buffer, so switching reporting on would have typed coordinates into the
draft. Mouse reports are now read whole or not at all.

## The optimization baseline — O0 closed 2026-09-09

`OPTIMIZATION_PLAN.md` opens with a rule: measure before touching anything, and revert any leaf
whose benchmark does not move. O0 is the measurement. Five benchmark sets now live in the suite —
`BenchmarkPublish` in `internal/bus`, `BenchmarkReadStream` in `internal/provider`, `BenchmarkSave`
and `BenchmarkLatestForDir` in `internal/session`, `BenchmarkRatingsByModel` in `internal/stats` —
and `scripts/bench.sh` (`make bench`) runs them with `-count=3 -benchmem`. The first run writes
`bench/baseline.txt` and stops; a later run writes `bench/current.txt` and prints a `benchstat`
delta if benchstat happens to be installed. It is not a dependency and nothing here added one:
stdlib only, still two direct modules.

The baseline, median of three (Apple M3, go1.26.4, darwin/arm64):

| benchmark | median | best observed | B/op | allocs/op |
|---|---|---|---|---|
| `Publish/memory` | 49.0 µs | 48.4 µs | 11.9 KB | 28 |
| `Publish/spill` | 3.28 ms | 2.85 ms | 11.7 KB | 28 (1,192 spill bytes/event) |
| `ReadStream/content/50KB` | 5.35 ms | 5.33 ms | 4.73 MB | 95,155 |
| `ReadStream/content/200KB` | 21.5 ms | 21.5 ms | 18.76 MB | 380,418 |
| `ReadStream/toolargs/50KB` | 20.4 ms | 20.0 ms | 163.75 MB | 96,844 |
| `ReadStream/toolargs/200KB` | 265 ms | 174 ms | **2,434.81 MB** | 387,076 |
| `Save/100KB` | 7.53 ms | 7.08 ms | 0.35 MB | 24 |
| `Save/1MB` | 12.3 ms | 12.2 ms | 5.43 MB | 45 |
| `Save/5MB` | 40.2 ms | 39.9 ms | 28.14 MB | 42 |
| `LatestForDir/10` | 14.9 ms | 10.2 ms | 4.56 MB | 2,330 |
| `LatestForDir/200` | 204 ms | 181 ms | 91.25 MB | 46,228 |
| `RatingsByModel/1k` | 5.15 ms | 2.09 ms | 1.57 MB | 12,246 |
| `RatingsByModel/20k` | 102 ms | 43.7 ms | 34.24 MB | 244,092 |

Four things the numbers changed about the plan's own hypotheses, which were carried over from a
review pass whose artefacts were lost and were explicitly flagged as unverified:

- The spill `fsync` is real and is the P0 it was called: **3.28 ms per publish against 49 µs
  without**, a factor of 67. The plan guessed 2.8 ms and 3 µs. The `fsync` half was right; the
  in-memory half was not, because a 1 KB delta also pays a regex scrub, an envelope encode and two
  clones — 28 allocations before the file is touched. So O1's "within 3× of memory" target is
  reachable, but O16 (skip the scrub on deltas) is where a further order of magnitude sits, not O1.
- The quadratic `+=` for tool arguments is **worse** than reported: 2.43 GB allocated for a 200 KB
  argument, not 1.05 GB. The comparison that matters is against the content path at the same size,
  which uses a builder and allocates 18.8 MB — **130× less memory for the same bytes**. That
  ratio, not the wall clock, is what O2 must move; the wall clock on this machine is too noisy to
  hold a leaf to.
- `Save` at 5 MB is 40 ms, against the reported 23 ms at 4.8 MB. `Agent.save()` runs at least
  three times a turn, so a 5 MB transcript spends about **120 ms a turn** writing itself out.
- `LatestForDir` over 200 sessions of 200 KB costs **204 ms and 91 MB** before `kolk -r` prints
  anything, and `RatingsByModel` over 20,000 records costs 44–102 ms *twice* (`run.go:830` and
  `candidates.go:29`). Both are startup, and neither is in `make budgets`, which measures
  `kolk help`.

**On trusting these numbers.** The machine carried a desktop load and a second agent building in
parallel throughout (load average ~11), and the wall-clock spread within a single `-count=3` run
reached 3× on the longest benchmarks. `B/op` and `allocs/op` did not: they repeat to better than
0.1 % across every run, so they are the durable half of this baseline. A later leaf should re-run
`BENCH_BASELINE=1 scripts/bench.sh` on the machine it is being judged on rather than compare
against a number recorded in a different session.

`BenchmarkPublish` measures one publish, not a turn: O1's acceptance is a per-publish ratio, and a
fixed 10,000-publish batch would take half a minute per iteration against a spill file.
`BenchmarkPublishTurn` is that batch, kept beside it for the human-scale figure and left out of the
baseline's `-bench` regex on purpose. `internal/provider`'s fragmenter is a copy of
`internal/enginetest`'s rather than an import, with the same 7- and 9-rune chunking: enginetest
imports `internal/provider`, and `readStream` is unexported, so neither an import nor an external
test package is available. The copy is commented to say so.

**O0.7, the O10 target list.** `go test ./... -count=1 -json`: 3,569 `=== RUN` lines (2,200
top-level tests, 1,369 subtests) across 38 packages, 23.9 s wall with a warm cache and 90.1 s of
summed per-package time. `internal/cli` (22.8 s) and `internal/shell` (18.2 s) are 46 % of it, not
the 63 % reported. The twenty slowest top-level tests, which is what O10 should attack first:

```
6.76  projectfiles  TestListStopsAtTheWalkBudgetInsteadOfTraversingAHomeDirectory
6.40  shell         TestEscape8_GoTestInsideRootPasses
4.00  local         TestIdentifyKeepsItsDeadline
3.45  cli           TestModeAgentFlagRunsTheOrchestratedPipeline
3.35  shell         TestLoginWindowNeverInheritsASentinelSecret
3.20  keystore      TestConcurrentStoresLoseNoCredentials
2.00  local         TestDiscoverHostIsBounded
1.60  atomicfile    TestReadersNeverSeeAHalfWrittenFile
1.49  checkpoint    TestRewindTaskKeepsAPathALaterTaskAlsoChanged
1.31  shell         TestCloseReturnsWithinItsBoundWhenAGrandchildHoldsThePipes
0.94  checkpoint    TestRewindTaskTakesBackOneSubagentAndLeavesTheRest
0.84  engine        TestAChapterCommitHoldsOnlyTheChaptersOwnChanges
0.83  cli           TestOllamaLoginVerifiesThroughTheServerNotATurn
0.82  cli           TestNewAgentDiscoversOnlyWhenNoUserOrSessionModelExists
0.82  checkpoint    TestARewoundTaskSnapshotIsConsumedAndStaysConsumedOnReopen
0.80  shell         TestRunLinesRejectsAnUnboundedProviderLine
0.79  engine        TestAPersistenceFailureAfterCommitOverADirtyTreeDoesNotRevertTheChapter
0.77  engine        TestAPersistenceFailureAfterCommitDoesNotUndoTheCommittedChapterOnRestart
0.76  checkpoint    TestShadowNeverTouchesTheUsersOwnGitState
0.75  cli           TestNewAgentNeverWaitsOnTheNetworkWhenACatalogCacheExists
```

`time.Sleep` re-counts at 38 calls in 23 test files and `t.Parallel()` at zero, which is the plan's
finding confirmed. The two `local` entries belong to the managed-local-models work in flight
(PLAN item 25) and are listed as measured, not claimed.

**O0.8, the four long functions**, counted from the `func` line to its closing brace at `HEAD`
(v1.3.2, the tree the plan reviewed), each boundary checked to be a lone `}`:

| function | reported 09-08 | measured | file |
|---|---|---|---|
| `newAgent` | 328 | **329** (164→492) | `internal/cli/run.go` |
| `runConfig` | 530 | **553** (16→568) | `internal/cli/cmd_config.go` |
| `slash` | 408 | **409** (183→591) | `internal/cli/slash.go` |
| `validateEventData` | 460 | **461** (444→904) | `protocol/events.go` |

Three of the four were off by one — an inclusive-count difference — and `runConfig` is 23 lines
longer than reported, so O13's largest target is larger than it was written to be. The working tree
during this pass had `newAgent` at 333 lines, four longer than `HEAD`, because the parallel
local-models work was editing `run.go` while this was measured; `HEAD` is the number O13 should be
judged against.

## Local models anywhere — V39.1 to V39.3 closed 2026-09-09

kolk could talk to one Ollama, on one address, written into the startup path. The address was
the only thing missing: the host backend already took any address and the router already keyed
on a name. So the build is a local endpoint — a name, an address, and whatever answers there —
and the three reaches the owner asked for stop being three features. The probe asks rather than
assumes, which is what lets Docker Model Runner, llama.cpp and LM Studio work without a line of
code each. The router was re-read so that any attached route owns its prefix, instead of the two
names in a table, and that one change is what makes a model on another machine reachable by id.
`direct` takes the owner's own runner command, runs it, and then asks the runners which of them
serves what it started. Nothing sends a key to a local endpoint, and adding an address that is
not this machine says so once, plainly, before it is saved.

## The surfaces, and one claim that had stopped being true — V39.4 closed 2026-09-09

Doctor lists the endpoints and says which answer. The README and the local guide describe the
three reaches. The part worth naming: the guide carried a refusal card promising kolk "only ever
probes 127.0.0.1:11434", and the feature the owner asked for made that false. A refusal that is
no longer kept is worse than no refusal, so it was rewritten to the thing that is still true and
still worth promising — kolk probes loopback by itself and any other address only because
someone typed it; there is no scan and no discovery of machines nobody named.

## The build gates — O9, O11, O12 closed 2026-09-09

`OPTIMIZATION_PLAN.md` Phase 1's three CI leaves, taken together because they are one thing: a
gate that cannot trip is not a gate. All three were exactly that.

**O9 — the suite ran three times per `make check`.** `scripts/test.sh` ran each module twice, once
for pass/fail and once with `-v` to count `=== RUN`, and `scripts/check-budgets.sh` ran the root
module a third time for the test-count floor and the sandbox-overhead line. It now runs once:
verbose, `-count=1`, tee'd to a log, the count grepped out of that log, and the module's real exit
status recovered through `${PIPESTATUS[0]}` rather than `tee`'s zero. A failing module prints its
`--- FAIL` lines from the log instead of megabytes of `-v` output. The root module's log goes to
`${KOLK_TEST_LOG:-<temp>}`; `check-budgets.sh` reuses it when the variable is set, the file is
non-empty and it is newer than `go.sum`, and otherwise takes its own run, so `make budgets` alone
still works. `make check` exports the variable for its prerequisites (target-specific `export`,
verified on the GNU Make 3.81 that ships with macOS) and CI's budgets job sets it across a
`make test` + `make budgets` pair. Three runs → one on the `check` path, two → one in CI.

**The floor could not trip.** `TEST_FLOOR` was 22 against a root module that runs 3,575 `=== RUN`
lines: deleting 99.4 % of the suite would have passed. It is now 3,217, 90 % of the measured count,
and ratchets with each release.

**O11 — golangci-lint was `latest`.** Every action in every workflow is SHA-pinned, and the
linter — the one tool that decides whether the tree is acceptable — was a moving pointer, so a
green `main` could turn red with no commit. Pinned to **v2.13.2**, verified clean against this tree
(`0 issues`). `make workflow-pin-check` now owns the tool version as well as the action digests: it
fails if `golangci-lint-action`'s `version:` is anything but an exact `vN.N.N`, and fails again if
the Makefile's install hint names a different one. Both mutations were run and both trip.

**O12 — the size budget only warned, and the README was wrong.** The 12 MB line was a
`::warning::`, so the binary had grown from 6.19 MB (step 3) to **9,507,938 bytes = 9.07 MB**
with nothing to say so, and README plus six site pages all promised "under 9 MB" — a claim that
had quietly become false. The soft line is now a ratchet: `BIN_BASELINE` is the measured stripped
size, the gate is baseline + 10 %, and 20 MB stays as an absolute ceiling. Raising the baseline is
allowed only in a commit that says what the bytes bought. The claim is now "under 10 MB" in all
seven places, and `scripts/test-site.sh` reads the figure out of `README.md`, asserts every site
page quotes the same one, and asserts `BIN_BASELINE` is actually below it — so the number cannot go
stale again without a gate going red. Cold start measured **p50 8.7 ms** from `make budgets`
(darwin/arm64 M3, 20 runs of `kolk help`, soft 20 / hard 30 ms) and 15.6 ms from the same
measurement taken while six agents were building — which is why the README says "milliseconds to
start" and quotes no figure: the number moves with the machine, the budget does not.

**O12.3, where the bytes are** — `go tool nm -size -sort size` on an unstripped `-trimpath` build,
2026-09-09. Sized `T`/`D`/`R` symbols total 10,272,503 bytes (the on-disk half; the stripped
binary is 9.07 MB after `-s -w` drops the symbol table).

| symbol | bytes | note |
|---|---|---|
| `crypto/internal/fips140/drbg.memory` | 33,554,432 | `B` — zero-filled BSS, costs no bytes on disk |
| `runtime.pclntab` | 2,688,528 | the price of Go stack traces; not removable |
| `typerel.*` / `_type:*` | 945,232 each | reflect type metadata |
| `go:func.*` | 636,096 | |
| `runtime.rodata` / `go:string.*` | 264,688 each | |
| `internal/cli.(*app).runConfig` | 22,832 | the largest single function in the binary — O13's target |
| `protocol.validateEventData` | 21,248 | second largest — also O13 |
| `internal/cli.(*app).slash` | 11,984 | third — also O13 |
| `x/text/unicode/norm` + `x/net/idna` tables | ~99,000 | Unicode data behind `net/http` |

By package, the top of the sized total: `runtime` 3.64 MB, reflect metadata ~2.5 MB,
`net/http` 379,691, `internal/cli` 263,464, `crypto/tls` 210,021, `internal/engine` 196,128,
`internal/tui` 124,960. Kolkrabbi's own code is **1,152,596 bytes, 11.2 %** of the sized total;
`net/http` + `crypto` + the `x/text`/`x/net` tables it drags in are **1,588,242, 15.5 %**. The rest
is the Go runtime and reflect metadata. **That is the accepted cost**: the HTTP + TLS stack is what
talking to a provider is, and the runtime is what a single static binary with no runtime to install
is. There is no 3 MB to find here — the only compressible thing in the list is the three O13
functions, and they are 56 KB between them. If the ratchet ever trips, the answer is a new
dependency or a new stdlib subtree, not drift.

**Verified:** `make budgets` (9.07 MB under the 10.4 MB ratchet, cold start p50 8.7 ms, 3,575
tests over the 3,217 floor, 2 modules), `make site` (465 checks), `make workflow-pin-check`
(46 checks), `golangci-lint v2.13.2 run ./...` (0 issues), and the four mutations above.

## 2026-09-09 — O2 (builder for streamed tool arguments) and O15 (bad session ID)

Both leaves of `OPTIMIZATION_PLAN.md` closed in one pass, on top of the O0 baseline recorded
above. `internal/local` and PLAN.md item 25 were not touched: another model is building those in
parallel and its files never entered this working set.

### O2 — `strings.Builder` per tool-call slot

`readStream` accumulated the name and argument text of a streamed tool call with `+=` on the
struct field, so each of the hundreds of fragments in a 200 KB `write_file` argument copied
everything received so far. Two `map[int]*strings.Builder` now sit beside `toolCalls`, keyed by
the same slot (including the synthetic slot used when a new call collides with an occupied index),
and are materialised once where `msg.ToolCalls` is assembled. The first fragment is written to the
builder and cleared off the copied struct, which is the one place this could have silently doubled
a fragment; `TestReadStreamAssemblesLargeFragmentedToolArgs` unmarshals the reassembled arguments
and would catch it.

| `BenchmarkReadStream/toolargs` | before | after | |
|---|---|---|---|
| 200 KB B/op | 2,434.81 MB | **23.01 MB** | −99.1 % (plan asked > 90 %) |
| 200 KB ns/op | 265 ms | **27.5 ms** | 9.6× |
| 50 KB B/op | 163.75 MB | **5.79 MB** | −96.5 % |
| 50 KB ns/op | 20.4 ms | **6.91 ms** | 3.0× |

Linearity, which is the durable claim rather than the wall clock: 4× the input is now 3.97× the
bytes and 3.95× the time, against 14.9× the bytes before. Allocation *count* barely moves
(387,076 → 364,240) and that is expected — the win is allocation size; the per-fragment
`json.Unmarshal` still owns the count and is O3's ground, not this leaf's.

Three honest limits. (a) The before-numbers are the O0 baseline rows from `bench/baseline.txt`,
measured in an earlier session on a loaded machine; the after-numbers are `bench/o2-toolargs-after.txt`
(`-count=3`, spread under 1.6 %). The B/op comparison is sound across sessions, the ns/op one is
indicative — as O0 already warned in this log. (b) The `content` path was already a builder and is
unchanged; toolargs at 200 KB now sits at 27.5 ms against content's 21.5 ms, i.e. the 130× gap O0
flagged is closed to 1.28×, which is the acceptance that does not depend on machine state.
(c) `-benchtime` was left at the default, so the 200 KB row is 43 iterations.

**Corpus.** `fragmentedToolArgs(200 << 10)` is now a seed of `FuzzReadStream`, so the shape runs on
every `go test` and not only under `-bench`. It cuts every 97 bytes and JSON-encodes each fragment
*after* the cut: encoding before would let a cut land inside a `\"` escape, and the reader would
rightly skip that delta, so the fixture would quietly test a fragmentation that never happens.

### O15 — the smallest correct diff

Took the option the plan itself calls likeliest. `path()`, `CooldownsFile()` and `CkptDir()` keep
their `string` signatures, so nothing in `internal/cli` or `internal/engine` changed — turning them
into `(string, error)` would have edited `run.go:309/399`, `slash.go:315` and `cmd_sessions.go:313`,
files the other model is working near. An invalid ID was already an error on every path where one
can actually arrive (`Load`, `Save`, `Delete`, `CompactionArchives`); the three panics were
reachable only from a `Session` assembled by hand. They now go through one `mustValidID` helper
that panics with `session: unvalidated ID; construct through New or Load`, and `New` validates the
ID it mints instead of relying on a reader's memory of what `xid.New` returns.

What makes that safe is now checked rather than asserted. `session_id_test.go` holds two tests:
`TestEveryConstructorValidatesTheID` exercises `New`, `Load`, `List`, `Latest` and `LatestForDir`
against a directory containing both a good session and a file whose stored ID is `"../escape"`,
requiring a validated ID and three in-directory paths from each, and requiring `Load` to error
rather than panic on the corrupt one; `TestTheListOfConstructorsIsComplete` parses the package's
non-test files and fails if any exported function returning a `*Session` (or `[]*Session`) is
missing from that list. Verified negatively: deleting `Latest` from the covered set makes it fail
with the message that names the consequence. It also fails if it finds zero constructors, so it
cannot pass vacuously. `parser.ParseFile` over `os.ReadDir`, not `parser.ParseDir` — the latter is
deprecated as of Go 1.25 and `golangci-lint` (SA1019) rejected the first draft.

**Gates.** `make check` green end to end (exit 0): fmt, vet, the suite once, arch, purity,
platforms, lint (0 issues), budgets (9.07 MB under the 10.4 MB ratchet, cold start p50 8.7 ms,
2 modules), site (465), surface (21), installer (72), spec (29), release (24), release workflow
(41), release verifier (30), plan (107), workflow pins (46).

**Paths touched.** `internal/provider/client.go`, `internal/provider/client_test.go`,
`internal/provider/stream_fuzz_test.go`, `internal/session/session.go`,
`internal/session/session_id_test.go`, `bench/o2-toolargs-after.txt`, `OPTIMIZATION_PLAN.md`,
`docs/build-log.md`. Nothing committed.

## 2026-09-09 — O1: the event journal stops fsyncing every token

The only P0 in `OPTIMIZATION_PLAN.md`, and the one on every session's hot path. `Bus.Publish` wrote
one NDJSON frame and called `Sync()` for it, with `b.mu` held, and `RunTurn` publishes one event per
streamed token. A 2,000-token answer therefore spent seconds inside the journal, serialised against
every subscriber, for a durability nobody had asked for: the text a person reads is in the session
file, and replay promises the retained window, not the last delta before a power cut.

### What moved

**A policy, not a constant.** `Options.SyncPolicy` is `SyncOnTurnBoundary` (the zero value, so the
default arrives by saying nothing), `SyncNever`, or `SyncEvery`. The default flushes on
`turn.finished`, `turn.cancelled`, any `permission.*`, and `Close` — a turn boundary is where a
client stops and takes stock, and a permission prompt is the one thing it must never be asked
twice. `SyncEvery` is the pre-O1 behaviour, kept because the plan's rollback is one word in
`run.go`. `TestSyncPolicyPicksExactlyTheEventsAClientMustNotSeeTwice` walks
`protocol.KnownEventTypes()` under all three policies, so the decision table is pinned against the
whole vocabulary rather than against three examples.

**The write left the critical section.** Encoding, sequencing and retention still happen under
`b.mu`; the frame then goes to one writer goroutine through a 1,024-deep channel. Fan-out to
subscribers is unchanged and still synchronous, so no ordering guarantee moved. A full queue blocks
the publisher, which is the old behaviour exactly — nothing is ever dropped.

**The file is bounded.** Past `Options.MaxSpillBytes` (64 MB) it is rebuilt from the retained
window into a temporary file and renamed into place, and the writer adopts that handle rather than
reopening by path.

### Three decisions inside that, each of which could have gone wrong

*Rotation is decided by the publisher, never by the writer.* The rewrite needs the retained window,
which lives under `b.mu`. If the writer reached for that lock, a publisher blocked on a full queue
while holding it would deadlock the process — a hang under load, the worst possible failure for
this change. So the publisher, already holding the lock, snapshots the window and hands it over.
The snapshot is a slice copy; payload bytes are shared and never mutated after `Publish` clones
them, and `trim` only zeroes the bus's own slice element, not the copy.

Rewriting is skipped unless it would actually shrink the file. That is what bounds the file at
`max(MaxSpillBytes, MaxBytes)` plus one frame *however small the cap is set*, instead of letting a
tiny cap rewrite the whole window on every publish.

*A spill error is sticky, and belongs to the next Publish.* An asynchronous write cannot fail the
`Publish` whose frame it was. The first error is remembered and returned by every later `Publish`
and by `Close`, checked before any state changes so that call still honours "an error leaves the
sequence, replay window and subscribers unchanged". Sticky rather than transient on purpose: once
one frame is missing the file no longer satisfies replay, and appending over the hole would be
worse than failing loudly.

*A cursor the file can no longer serve is refused.* This is the bug the leaf could most easily have
shipped. Before O1 the file held every event of the session, so `readSpillAfter` always covered any
cursor. A rewritten file starts at the retained window, and a `Last-Event-ID` client asking for
something older would have been handed a replay that silently skipped the missing events — the one
failure such a client cannot detect. `readSpillAfter` now returns `ErrCursorExpired` when the
oldest frame on disk is newer than `afterSeq+1`. It also flushes the writer queue before reading,
because the tail of the journal can legitimately still be in flight; without that, replay would
stop short and leave a gap before the first live event.

### Numbers

`bench/o1-publish-after.txt`, `-count=3 -benchmem`, M3, go1.26.4, against the O0 rows in
`bench/baseline.txt`.

| `BenchmarkPublish` | before | after | |
|---|---|---|---|
| `spill` ns/op | 3.28 ms | **51.8 µs** | 63× |
| `memory` ns/op | 49.0 µs | 45.9 µs | unchanged (same machine class, different session) |
| spill ÷ memory | 67× | **1.12×** | plan asked ≤ 3× |
| B/op, allocs/op | 11.9 KB / 28 | 11.9 KB / 28 | untouched; this leaf moved syscalls, not allocations |

The plan's other success line — *a 5,000-delta turn spends < 10 ms total in the bus* — is **not met,
and is not this leaf's to meet.** At 45.9 µs a publish, 5,000 deltas cost 230 ms with no spill file
at all. Splitting one publish on a 1 KB delta says where it goes: `redact.ScrubJSON` **25.7 µs**
(56 %), `validateEvent` **9.8 µs** and `EncodeNDJSON` **9.8 µs** (43 %, and that is the same
envelope encoded twice — once with a dummy sequence to validate before consuming one, once for
real). Sum 45.3 µs against a measured 45.9: the accounting closes. The disk is now 6 µs of the 52.
Reaching 10 ms needs O16 and the removal of the double encode, and O0 already said the remaining
order of magnitude was in the scrub.

### O16, decided (O1.5)

The plan asked whether `message.delta` could skip the scrubber, since `message.completed` carries
the same text and is scrubbed. The test it asked for
(`TestASecretSplitAcrossTwoDeltasIsScrubbedInTheCompletedMessage`) passes: a key split at 23 bytes
— the head below the shape's 16-character minimum suffix, the tail with no prefix at all — goes out
in two unredacted fragments and is whole and redacted in `message.completed`.

The shortcut is still refused, and the test says why in its third assertion. Deltas are fanned out
to live subscribers and appended to the spill file *before* `message.completed` exists; one
provider chunk can carry a whole message (`readStream` calls `onToken(delta.Content)` with whatever
the vendor sent); and a key that arrives inside one delta is redacted in that delta today. The
prefilter as written in the plan — *under 64 bytes and no `=`/`:`* — is unsound besides:
`sk-ant-api03-…`, `ghp_…`, `AKIA…` contain neither character, so the filter would wave exactly the
credentials the scrubber exists for straight through. `message.completed` is the second line of
defence, not the only one. O16 stays open pointed where the measurement points: a first-byte gate
inside `redact`, where the 25.7 µs actually is.

### Honest limits

The `spill` benchmark publishes only `message.delta`, so it crosses no turn boundary and performs
**zero** fsyncs — which is precisely the case under test, the streaming interior of a turn, but it
means the number is not "the cost of a turn". A turn adds one fsync at its boundary, single-digit
milliseconds once, where it used to be that per token. The 22,825 iterations wrote ~27 MB, under
the 64 MB cap, so the rotation path is not in the benchmark; it is in the tests. The machine
carried the parallel agent's work throughout, so the ns/op figures are indicative and the ratio is
the durable claim, as O0 warned.

### Tests

Five new, one amended. `TestSpillFileIsRewrittenFromTheRetainedWindowWhenItPassesItsCap` publishes
400 events into a 4 KB cap with a 4-event window and requires: the file no longer starts at event 1;
its sequences are contiguous to the last; the whole retained window survives on disk; the size is
within the cap plus one frame; a cursor the file can serve replays whole; one older is
`ErrCursorExpired`; no `.rewrite` file is left behind; and a bus reopened on the rewritten file
resumes at sequence 401. `TestCloseFlushesEveryFrameStillQueued` proves Close is now the durability
point (500 frames, `SyncNever`, and Close is idempotent).
`TestReplayFromDiskWaitsForFramesStillInTheWriterQueue` publishes 500 with a 1-event window and
requires the disk replay to be contiguous to the last event — it fails without the flush.
`TestImpossibleSyncPolicyAndSpillCapAreRefused` covers the new option validation. The amended one is
`TestSpillAppendsExactNDJSONFramesToDisk`, which reads the file behind `Publish`'s back and now
calls `flushSpill` first; it passed without the change, which is worse than failing — it was
racing on a fast writer. Nothing in the replay path needs that call: `Subscribe` and `Close` flush
on their own.

### Gates

`make check` exit 0: fmt, vet, suite once (3,592 tests, floor 3,217), arch, purity, buildtags,
platforms, lint 0 issues, budgets (9.08 MB against the 10.46 MB ratchet, cold start p50 7.1 ms,
sandbox overhead 8.1 ms, 2 third-party modules), site 465, surface 21, installer 72, spec 29,
release 24, release workflow 41, release verifier 30, smoke workflow 18, plan 107, workflow pins 46.
`-race -count=1` green on `internal/bus` (1.5 s), `internal/engine` (6.3 s) and `internal/cli`
(16.1 s).

**Paths touched.** `internal/bus/bus.go`, `internal/bus/bus_test.go`, `internal/bus/spill_test.go`,
`internal/cli/run.go`, `internal/cli/cmd_serve.go`, `docs/plan/02-architecture.md`,
`bench/o1-publish-after.txt`, `OPTIMIZATION_PLAN.md`, `CHECKPOINTS.md`, `docs/build-log.md`.
Nothing committed. `internal/local`, `docs/plan/25-managed-local-models.md` and PLAN.md item 25 are
the other model's ground and were not opened; `cmd_serve.go` states the policy explicitly but has
no `SpillPath`, so nothing there changes behaviour today.

## 2026-09-09 — O3: the transcript is saved at boundaries, not at every message

`Agent.save()` was one verb at sixteen call sites. Every one of them rewrote the whole session —
`json.MarshalIndent` of the entire transcript, temp file, `fsync`, rename, directory `fsync` — and a
50-round tool turn hit them about a hundred times. Measured, before this leaf: **102 writes for a
50-round turn**. After it: **2** (one interval save, one at the turn boundary), against the plan's
target of ten.

Option A from the plan, as recommended: coalesce, keep the on-disk format. No journal, no second
file, no migration, and `sessions export|fork|search|doctor` learn nothing new.

### The table is the design

`internal/engine/save.go` replaces the one verb with two — `markDirty()`, which touches no disk, and
`flush(reason)`, which writes now and durably — plus `saveFor(reason)`, which is what the sixteen
call sites became. Which of the two a site gets is a table, not a judgement made sixteen times:

    saveRules[saveTurnEnd]          = {durable: true}
    saveRules[saveFileWrite]        = {durable: true}
    saveRules[savePermissionPrompt] = {durable: true}
    saveRules[savePause]            = {durable: true}   // and resume, undo, compact,
    saveRules[saveToolRound]        = {interval: true}  // continuity switch, system prompt
    saveRules[saveUserMessage]      = {}                // and assistant message, auto title,
                                                        // orchestration step

Each row answers one question: *if the machine died immediately after this, would the user have to
be told?* The durable rows are where the answer is yes — a state the person asked for (`/undo`,
`/compact`, `/resume`), or one they must be able to reason about after a crash (a pause that stops
spending, a prompt they are about to answer, a tool about to change their files). The rest is the
transcript growing, and the turn's own end makes it durable.

Only one row is on the interval, and it is the one a 50-round turn walks fifty times.

### Three boundaries that are not call sites

- **The turn.** `defer a.flush(saveTurnEnd)` at the top of `RunTurn`, so the paused return, the
  continuity hop and the error paths all reach it. It writes only when something is pending, so a
  nested `RunTurn` (the auto-continue path) costs one write, not two.
- **The prompt.** In `Agent.confirm`, not in the permission guard: `confirm` is the one function
  every asker goes through — the guard, the doom-loop question, and whatever asks next. A person
  answering is the longest pause in a turn and so the likeliest moment to be killed or closed.
- **The tool that writes.** In `preWrite`, the hook `tools.Execute` already calls before a
  file-modifying tool touches anything. This is the flush that matters most, and it is why
  `noteFileWrite` also promotes that round's own save from the interval to a durable one: the
  transcript is written before the tree moves and again after the result, so it is never staler
  than the files it describes.

### `WriteOptions{SkipDirSync}`

`atomicfile.Write` keeps its three-argument signature — `internal/selfupdate` and the saga executor
hold it as a `func(string, []byte, os.FileMode) error`, and a seam a fake can stand in for is worth
more than one spelling — and delegates to a new `WriteWith(path, data, perm, WriteOptions)`. The one
option skips the directory `fsync` after the rename. The bytes are still `fsync`ed and the rename is
still atomic, so no reader sees a torn file and no crashed *process* loses anything; what is given
up is a power cut in the window before the OS flushes the directory, where the previous transcript
comes back instead of this one. `session.SaveInterim` is its only caller, and the engine's interval
save is `SaveInterim`'s only caller. Every boundary above goes through plain `Save`.

`SessionPort` grew `SaveInterim() error` to carry that distinction from the engine to the adapter;
an implementation with nothing cheaper to offer may just call `Save`, and both fakes do.

### Proving it, rather than asserting it

`TestAKilledToolLoopResumesFromTheLastFlushedBoundary` re-execs the test binary through `TestMain`,
gives the child `SaveInterval: time.Hour` — so nothing on disk can be there because an interval
elapsed — and kills it from `PostWrite`, the window between the file changing and the engine
recording what it did. `Process.Kill` is SIGKILL on unix: no handler, no defer, no atexit hook. The
parent then requires all three of: the tool's file on disk (so this is the awkward case and not a
turn that never started); the transcript holding exactly system + user + the assistant's tool call
and *not* the result; and `engine.New` appending the synthetic tool result that keeps the next
provider request valid.

Deleting the single line `a.flush(saveFileWrite)` from `preWrite` makes that test fail with **no
session file at all** — which is the regression this leaf could have shipped, and the reason the
test is written against a killed process rather than a cancelled context.

### Numbers

| turn | writes | note |
|---|---|---|
| 50 rounds, read-only tools | **2** | 1 durable + 1 interval; target was ≤ 10 |
| 50 rounds, `SaveInterval: -1` | 102 | the rollback switch, i.e. the old behaviour |
| 50 rounds, every round writes a file | 101 | by design; see below |

`BenchmarkSave` is unchanged (`bench/o3-save-after.txt`), which is the point — O3 changes call
count, not per-call cost. Its wall clock reads faster than `bench/baseline.txt` only because this
machine is less loaded than it was during O0; per O0's own caveat, that is not a cross-session
comparison and no claim rests on it.

### Where the target is deliberately not met

A turn that writes a file every round still costs ~101 writes. Two flushes bracket a file-mutating
round on purpose: `/undo` pairs a checkpoint with a position in the transcript, and coalescing
across a file mutation leaves a checkpoint for a turn the transcript never mentions. Durability
costs everything there and coalescing buys nothing a person would notice, because the round is
already dominated by the tool. The hundred writes O3 was aimed at were in the ordinary turn, where
most rounds read.

### Found on the way

`Session.Save` stamped `UpdatedAt` outside `messagesMu` and marshalled inside it. Two concurrent
saves therefore raced on that field while a third read it — a pre-existing bug that one saving
goroutine in `save_race_test.go` had hidden. O3's second kind of save gave the test a second saver
and `-race` found it in the first run. Fixed by stamping inside the lock, where the comment already
said the snapshot was taken.

### Tests

Fifteen new, and one `TestMain` that exists to be killed. `TestAFiftyRoundTurnWritesTheSessionAtMostTenTimes` is the headline and counts the
port's own calls; `TestANonPositiveSaveIntervalWritesOnEveryCall` reproduces 102 through the
rollback switch in the same harness, so the before and after are one measurement;
`TestARoundThatWritesAFileSavesDurablyTwice` pins the bracketing;
`TestThePromptIsAskedOnlyAfterTheTranscriptIsOnDisk` records what was on disk from inside the
`Decider`, at the moment it was asked. `save_race_test.go` (engine, new) hammers `markDirty`,
`saveFor`, `noteFileWrite` and `flush` from twelve goroutines and requires nothing pending after the
last boundary; `save_race_test.go` (session, extended) races `Save` against `SaveInterim` against
`AppendMessage`, which is the test that found the `UpdatedAt` race.
`TestWriteWithSkipDirSyncStillReplacesAtomically` requires the skipped `fsync` not to mean a skipped
cleanup — one entry in the directory, right mode, new contents.

One more race the leaf created and closed in the same hour: the once-per-session save warning was a
plain `bool` on the Agent, which nothing concurrent had ever reached. Making `preWrite` a flush
point put it behind eight goroutines the moment a disk goes read-only, so the flag moved under the
same mutex as the rest of the bookkeeping and
`TestTheFailedSaveWarningIsPrintedOnceUnderConcurrency` holds it there.

### Gates

`gofmt -l` clean; `go vet ./...`; `go build ./...`; `go test ./... -count=1` green;
`go test -race -count=1` green on `internal/engine` (5.9 s) and `internal/session` (2.1 s);
`check-arch.sh`, `check-purity.sh`, `check-buildtags.sh`, `check-platforms.sh`, `test-plan.sh`
(107), `test-v01-surface.sh` (21), `test-site.sh` (465) all pass. Full `make check` was not run:
it runs the suite three times and `internal/cli` is being edited in parallel, so a failure there
would not have been mine to read. The whole suite passing once, above, covers `internal/cli` as it
stood at 02:20.

**Paths touched.** `internal/engine/save.go` (new), `internal/engine/save_coalesce_test.go` (new),
`internal/engine/save_kill_test.go` (new), `internal/engine/save_race_test.go` (new),
`internal/engine/agent.go`, `internal/engine/{chain,compact,orchestrator,pause,resume,undo}.go`,
`internal/engine/port.go`, `internal/engine/warn_test.go`, `internal/session/session.go`,
`internal/session/{save_race,session}_test.go`, `internal/atomicfile/atomicfile.go`,
`internal/atomicfile/atomicfile_test.go`, `internal/enginetest/fakes.go`, `README.md`,
`bench/o3-save-after.txt`, `OPTIMIZATION_PLAN.md`, `docs/build-log.md`. Nothing committed.
`internal/local`, `docs/plan/25-managed-local-models.md` and PLAN.md item 25 are the other model's
ground and were not opened.

## 2026-09-09 — O5, O6, O8: what a start and a resume actually cost

Three leaves of `OPTIMIZATION_PLAN.md`, all of them on the path between typing `kolk` and seeing a
prompt: the usage log folded twice at startup (O5), every transcript on the machine decoded to pick
one to resume (O6), and every signed-in vendor's CLI spawned on every start (O8).

### O5 — one fold, and the fold remembered

`RatingsByModel` was called from `run.go` for the engine's slot selection and again from
`candidates.go` for the continuity ranking, each one loading and folding the whole of
`stats.jsonl`. Now the app folds once (`a.ratingsByModel`, dropped by `/rate` through
`a.forgetRatings`) and the fold itself is cached in `ratings.json` beside the log.

The cache is keyed on the log's `size`, `modtime` and the byte `offset` the fold consumed. An
unchanged log is answered without opening it; a grown log has only its new bytes scanned; anything
else — shrunk, edited in place, a cache of another version — is folded again from the start.

**The plan's premise needed one correction.** "Ratings are an associative fold per model, so
partial re-fold is exact" is false on its own: a rating joins *backwards* to every call of its
turn, so a call appended for a turn that was already rated moves an average with no new rating line
anywhere in the appended bytes. So the cache carries the rated turns too, and the forward scan
gives up — falls back to the whole log — when the new bytes hold a rating **or** a call of a rated
turn. What is left is the case a session actually produces: calls for turns nobody has rated, which
contribute nothing to this fold and are skipped without touching a number.
`TestTheCachedFoldEqualsTheColdFold` folds a 160-record log after every single append and compares
it, each time, against the same log folded once from cold.

The rated turns sit in the file as `json.RawMessage` and are decoded only when the forward scan
needs them. They are the only part that grows with the log, and decoding 4,000 turn ids into
strings on every warm read was 2.4 ms of the first 2.9 ms measurement.

`BenchmarkRatingsByModel/20k`: **101.8 ms → 275 µs** warm; `/1k`: 5.15 ms → 34.6 µs
(`bench/o5-ratings-after.txt`). A cold re-fold is 51.8 ms, paid after a `/rate`, an edit or a first
run. Startup did this twice, so a 20k-record log cost ~204 ms before anything was drawn.
`kolk stats` still reads the whole log: it is a report, not a startup path (O5.3).

### O6 — a header per session

`<id>.meta.json`, written inside `Session.write` after the transcript it describes, carrying `ID`,
`Title`, `CWD`, `UpdatedAt`, `Model` and `MessageCount` — plus `Effort`, `Connector` and `Pause`,
because the dashboard's cards show the first two and `kolk doctor` lists every paused session on
the machine, and a field the header lacks is a field that costs a full decode. `List` returns
`[]session.Meta`, reading a header where there is one and deriving it with a count-only decode
(`Messages []struct{}`: walked, never allocated) where there is not. `Load` is called for the one
session chosen. `Overview` is now `List` plus the liveness probe, which is the one fact no file can
hold. `cmd_sessions` and `cmd_doctor` were rewritten onto the header (message counts, snapshot
sizes and the paused list all had `*Session` in hand); `serve_session_pick` and `cmd_dash` needed
no line changed, because a `Meta` names the fields they already read.

`BenchmarkLatestForDir/200`: **203.8 ms → 4.95 ms** (median of five; 4.74–5.87 across eight runs at
load average ~6.7). `/10`: 14.8 ms → 1.10 ms. Not flat, and the slope is worth naming: ~21 µs per
session of header reading remains, against ~1 ms per session before, and a resume is now dominated
by the single transcript it decodes (~1 ms at 200 KB). Flat would need one index file for all
sessions, which two kolks in two terminals would have to agree on writing; a header per session has
no such question.

The plan's step 1 — order by `ReadDir` mtime and stop at the first `CWD` match — was not built.
It trades `UpdatedAt` for file mtime as the meaning of "latest", so `kolk -r` and `kolk sessions`
could name different sessions as newest, and it buys ~2.5 ms once step 2 made the scan cheap.

**The header costs 0.3 ms per save, not 4 ms.** It is written atomically — a listing must never
read half a header — but with neither `fsync`. With the file `fsync` it added 4 ms to every save of
a 100 KB session, half the save, so `atomicfile.WriteOptions` gained `SkipFileSync` beside O3's
`SkipDirSync`: still atomic, still safe against a crashed process, giving up only survival of a
power cut for a file that is rebuilt from one written durably. `BenchmarkSave` at 100 KB is
6.7–7.5 ms against O3's 6.4–7.2 ms (`bench/o6-sessions-after.txt`).

Drift has an owner: `session.RepairMeta` rewrites a header from its transcript and reports whether
it had to, and `kolk doctor` runs it over every session in a new `sessions` section — which is also
where a session directory written by an older kolk gets its headers for the first time. That
section carries O5's line too: whether the ratings cache was current or rebuilt.

### O8 — ask a vendor when it matters

`vendorCatalogTTL` is six hours. A vendor whose catalog was fetched inside it is not asked and not
reported, because a catalog that did not change is not news; a vendor that never answered, a login,
and `kolk models --refresh` are all outside it. A warm start therefore spawns **zero** vendor
processes and leaves `vendor-models.json`'s mtime untouched.

**The `VendorVersion` escape hatch was deliberately not built.** Reading a vendor's version means
running `codex --version`, which is a process, and "a warm start spawns zero vendor processes" is
this leaf's own acceptance test. The two cannot both hold. A vendor that renames a model inside the
window is seen late by `/models` and immediately by a turn, which still marks the row `gone` on
contact (F4.3). Rollback for a suspected stale catalog is `vendorCatalogTTL = 0`.

`SaveVendorCatalogs` now compares the bytes it would write against the file and returns without
writing when they match. The start path is not where that pays: `recordVendorModelOutcome`
re-verifies the model the turn just ran on, so every turn after the first rewrote a byte-identical
document with an `fsync`, a rename and a new mtime.

Yielding to the turn needed one flag. `engine.Agent` counts running turns in an `atomic.Int32` and
answers `TurnActive()` — a counter, because a continuity hop re-enters `RunTurn` and a flag would
clear on the inner return — and the background refresh takes that method as its `busy` func,
waiting 250 ms at a time before each vendor and giving up if the run ends. The refresh call moved
from the middle of `newAgent` to its end, after the agent exists, so the flag can never be read
before there is one.

### Tests

`internal/stats/ratings_cache_test.go` (9): warm read, forward extension, a rating appended by
another process, a call appended for an already-rated turn, an edit that keeps the file's length, a
truncation, `/rate` dropping the cache, three unusable cache files, and the cold-vs-warm
equivalence fold. `internal/cli/ratings_once_test.go`: the log moves and the answer does not until
`/rate` says so. `internal/session/meta_test.go` (8): the header a save writes and its size,
listing from a header while the transcript is unreadable JSON, the migration decode, the pause, the
delete, `RepairMeta` on a drifted header, a resume that still carries its messages, and three
headers that must be ignored. `internal/cli/sessions_header_test.go` (3): the listing and the
search over an unreadable transcript, and doctor writing a missing header back.
`internal/engine/turn_active_test.go`: the flag observed from inside a turn through the recorder.
`internal/cli/model_discovery_test.go`: `…OnceUntilStale` (the rename the plan asked for) now
asserts call counts *and* the file's mtime across a warm start and then past the window, plus a
login inside the window, an identical catalog that is not rewritten, discovery waiting on a
streaming turn, and a run that ends while it is waiting.

Three tests that belonged to other people's assertions were adapted, not rewritten:
`session_id_test.go` (List returns headers, so `coveredConstructors` drops it and the loop checks
the ids instead — the O15 author's file, left otherwise intact), `cmd_sessions_extra_test.go` (the
fork is found as a `Meta`), and `first_run_test.go` (counting transcripts, not the header beside
them).

### Gates

Full `make check` green, twice, including `go test ./... -count=1` (3,633 tests, floor 3,217),
`golangci-lint` 0 issues, arch, purity, budgets (binary 9.10 MB, cold start p50 7.5 ms), site 465,
surface 21, installer 72, spec 29, release 24 + 41 + 30, smoke 18, plan 107, workflow pins 46.

**Paths touched.** `internal/stats/{ratings.go,stats.go,ratings_cache_test.go}`,
`internal/session/{meta.go,meta_test.go,session.go,overview.go,session_id_test.go}`,
`internal/atomicfile/{atomicfile.go,skipsync_test.go}`,
`internal/engine/{agent.go,turn_active_test.go}`, `internal/provider/vendor_catalog_store.go`,
`internal/cli/{run.go,candidates.go,cli.go,slash.go,cmd_sessions.go,cmd_doctor.go,model_discovery.go,cmd_models.go}`
(`serve_session_pick.go` and `cmd_dash.go` are on the new path without a line changing),
`internal/cli/{ratings_once_test.go,sessions_header_test.go,model_discovery_test.go,cmd_sessions_extra_test.go,first_run_test.go}`,
`bench/o5-ratings-after.txt`, `bench/o6-sessions-after.txt`, `OPTIMIZATION_PLAN.md`,
`docs/build-log.md`. Nothing committed. `internal/local`,
`docs/plan/25-managed-local-models.md` and PLAN.md item 25 are the other model's ground and were
not opened.

## Two faults read off a screenshot — V40.1 and V40.2 closed 2026-09-09

The owner sent a frame of a real run. In it, a request that began with a screenshot's path had
been eaten as a command and answered with "unknown command", and the request that survived was
purple on its first line and plain on every line after. Both were one-line rules doing too much:
dispatch asked only whether a line began with a slash, and the transcript styled a row if that
row carried the prompt marker, which only the first one can. A command is now recognised by its
first word being a plain word, and the request is styled as a block before it is wrapped.
Rendering the frame afterwards was worth more than the tests: it showed a blank line inside the
message cutting the block in two, and the old per-row rule still overriding the new style.

## Every agent keeps its row — V40.3 closed 2026-09-09

The owner's screenshot said six agents deployed and listed five. That was not a miscount in the
transcript: the window spent a fixed budget on the first agents' logs and stopped, so the last
agents were never drawn. Rows are now guaranteed and logs take what is left, one line each and
then the remainder to whoever is still working. The row also answers the question a mixed-effort
run raises — which model, at what effort — and the task is what gets clipped to make room for
it, because the task is the part already written in the plan above.

## The record outlives the window — V40.4 closed 2026-09-09

The agents' window is meant to go; what the agents did is not. Closing it cleared the statuses
and the logs together, so a finished run left nothing to read. The run is now kept as the window
closes and `/agents` prints it: every agent in plan order, its model and effort, the task it was
given and each step it took. A new run replaces the old record, because that is the run the
question is about.

## The run in full, on the left arrow — V40.5 closed 2026-09-09

The window over the transcript is a glance; this is the whole run. The left arrow opens it from
an empty composer, where the arrow has nothing else to do, and it lists every agent with its
goal, model, effort and state, expanding the one being read into all of its steps. It reads the
live run while one is going and the record of the last one after it has gone, which is what
keeping that record was for. Writing the tests was not enough: two of my own assertions keyed on
the agents' names, which the ordinary window shows as well, so they passed for the wrong reason
until a rendered frame showed the view and the window drawn at once.

## v1.3.4 — released 2026-09-09, and how main got green again

CI had been red for five commits, and both causes were this session's: one `git add -A` that took
another session's claim without the pin that checks it, and one whole-file stage that took a call
without its definition. The repair reverted only what had been swept in, so HEAD built alone, and
the other session's five leaves then landed one commit each in the order that let every commit
compile — verified in a detached worktree at each commit, because a gate run in the working tree
passes against files the commit does not hold. The review moved one test to the leaf it was
written for, caught one adaptation filed under the wrong leaf, and found one contract gap worth
closing before the release: a stale cursor answered with a bare 500, now 410 with an instruction.
The release commit's own CI run failed once on a 150 ms grace in a signal-ladder test and passed
on rerun; that test now holds escalation off for two seconds, which it never waits out.

## Homebrew on the site, as a step and not a footnote — V42 closed 2026-09-09

With the tap at the current release for the first time in three releases, the site could say so
without lying. The install steps carry the Homebrew command beside the curl line, and an Update
step names the in-session `/update` and `brew upgrade kolk`, each with a copy button. The copy
controller had only ever served the first button on the page; it serves all of them now.

## Terminal identity and model controls — V43.1 closed 2026-09-14

Model and effort now keep their space ahead of descriptions and session names in the picker,
footer and worker rows. Picker data is sanitized and copied. Pause and account-cooldown notices
remain distinct; short screens prioritize the actionable pause. Regressions reproduced each
clipping/control/index failure before its fix.

The owner's final supplied purple octopus is a transparent 35×32 PNG, 2,308 bytes, embedded and
displayed in two columns by one row. Known Kitty/Ghostty and iTerm/WezTerm terminals use inline
images; unknown terminals, multiplexers and colourless output use 🐙. Kitty uploads once and
reuses placements. Park and Close erase owned images and restore the terminal. Image tests first
reproduced per-frame upload and incomplete Park erasure. Physical terminal visual rehearsal is
not claimed; protocol output, cursor accounting, sanitization and cleanup have deterministic tests.

`make check` passes: 3,661 tests, zero lint issues, cold-start p50 7.5ms. Independent Claude review
ran focused TUI/term/CLI race tests plus external overlay probes. After its findings were fixed,
final `go test -race ./internal/tui ./internal/term -count=1` passed (1.795s / 1.356s); reviewer
reported CLEAN, including notice compression, cached image reuse after plain frames and full
Park erasure. Reports are in `/tmp/kolk-v43-review2.json` and `/tmp/kolk-v43-review3.json`.
V43.1 supersedes the persistent TUI's historical wheel-only and block-icon geometry decisions.

## Readable work and separated prompts — V43.1b closed 2026-09-15

Native and delegated work now enters the transcript as grouped actions with agent identity,
bounded output, public explanations and actual edit counts. Prompts occupy their own shaded
multiline block, including blank rows and committed scrollback. Added/removed rows have subtle
green/red backgrounds, signed counts and line numbers; truecolour terminals use RGB shades,
with indexed and colourless fallbacks. No extra diff work runs without the work-log callback.

Independent review found that unpaired warnings disappeared, long previews were truncated
twice, and elided diffs could invent line numbers. The fixes retain warnings and unfinished
records, preserve preview tails and supply accurate hunk coordinates. Independent end-to-end
overlay probes covered single, mixed and multiple hunks; final review is CLEAN in
`/tmp/kolk-v43-worklog-fixes.jsonl`. Provider diffs are displayed only when actually reported.

`go test -race ./internal/tui ./internal/tools ./internal/provider/agentcli ./internal/engine
./internal/cli -run 'WorkLog|WorkDiff|WorkReport|ElidedDiff|Prompt|Progress|ObservedStreamKeeps|UnpairedVendorWarning'
-count=1` passes. Final `make check`: 3,674 tests, zero lint issues, cold-start p50 8.6ms.
The actual renderer was also inspected through an ANSI-to-image sample at
`/tmp/kolk-work-preview-rgb.png`; sample entries are not live execution evidence.
The old persistent TUI's one-line provider trails are superseded; plain output stays supported.

## Models and effort follow the task — V43.2 closed 2026-09-15

The selected model now bounds an authoritative menu of discovered ranks on the signed-in
provider. The provider identity travels with the task into launch. Hard/unstated work keeps
the selection, routine work uses the nearest lower model, and mechanical work the lowest.
Explicit slots also stay inside that menu. Effort is resolved once against the chosen model's
advertised levels, then carried to backend setup, request context, status and usage records.
Codex preserves an exact discovered max instead of always rewriting it to xhigh.

Red tests reproduced effort leakage and a low-effort plan losing 11 of 12 tasks. The full plan
now survives, with two simultaneous calls in the twelve-task regression. The owner's request
for arbitrary necessary agent count leaves total queue length uncapped; the existing optional
max_run_cost_usd controls total spend and the concurrency setting controls simultaneous calls.
Independent probes also ran a 120-task plan. Before discovery returns, the menu is conservatively
the selection alone; later plans use the refreshed catalog. Login guidance names only discovered
lower models and is never a runnable route by itself.

`make check`: 3,685 tests, zero lint issues, cold-start p50 5.9ms. Independent review is CLEAN in
`/tmp/kolk-v43-routing-followup.jsonl`; full engine/CLI/agentcli/arch race tests and separate
overlay probes passed. They verified provider binding through fallback, all effort consumers,
malformed menus, fresh catalog/connector state, queue concurrency and production lane text.
The old task-width table and routine-at-ceiling policy are superseded in the plan and ledger.

## Pause ownership and repeated resume — V43.3a closed 2026-09-15

Elapsed reset times no longer consume pending input. A missing callback retains the pause;
watchers retire before handing work back, and separately tracked delivery is canceled and joined
when the surface exits. Repeated limits get a new watcher. A declined handoff retains its input
and retries after 30 seconds; a newer pause is never overwritten. Empty input lifts without a
provider turn. The TUI arms only after startup can accept turns and protects an existing queued
prompt. Plain-REPL mutations serialize with automatic work while its input reader remains live
for EOF and /exit. /continue claims the pause before a potentially slow provider switch.

Independent red probes found startup acceptance before a runnable context and root's EOF test
found a watcher outliving the plain REPL. Both are fixed. Doctor now lists past-reset pauses and
offers explicit session/resume commands; notices say reset at a future time or ready to retry,
without promising that a manual or closed session will run itself.

Final `make check`: 3,706 tests, zero lint issues, cold-start p50 6.3ms. Independent review is
CLEAN in `/tmp/kolk-v43-pause-followup.jsonl` and `/tmp/kolk-v43-pause-surface-review.jsonl`.
The verifier ran focused engine/TUI/CLI race tests three times, continuity/CLI/engine twice, and
external overlays: 400 resume-vs-delivery races, 54 re-paused turns under Close, lifecycle hammer
tests, no lingering goroutines, stale probes, startup/queue acceptance and clock boundaries.
V35.2b's watcher lifetime and clock clearing are superseded. Accepted-queue persistence and
task/child continuation are still V43.3b; this closure does not claim them.

## Durable agent continuation — V43.3b closed 2026-09-16

Allowance pauses now retain an execution journal: the original goal, accepted plan, completed
results, child conversations, remaining tool calls, rounds, repetition guards, actual spend,
provider handles and worktree identities. Resumption continues the saved phase without replanning
or repeating completed work. A shared pause barrier drains work already in flight and prevents
new calls. Worktrees survive the pause and are verified before reuse; TUI automatic delivery
claims only an idle surface. Native conversation and provider-owned handles remain separate.

Red tests reproduced synthesis replaying completed children and one capped child allowing the
scheduler to continue. Real-session restart fixtures preserve a completed write and a partially
completed tool batch. Independent review also found historical journals growing routine saves,
cancellation racing a limit, missing discard recovery, and ignored lower resumed budgets. Fixes
archive old journals, preserve stop/pause distinctions, add `/resume discard`, and keep the tighter
budget. A resume canceled before startup returns ownership to its saved pause.

Final `make check`: 3,727 tests, zero lint issues, cold-start p50 6.1ms
(`/tmp/kolk-v43-continuation-check4.log`). Focused engine/session/CLI race tests pass
(`/tmp/kolk-v43-continuation-race5.log`). Independent Claude review is CLEAN in
`/tmp/kolk-v43-continuation-fix-review.jsonl` and `/tmp/kolk-v43-continuation-final-review.jsonl`,
including focused race tests repeated twice and three times respectively.

V35's pending-prompt removal and V36.2c's unconditional worktree release are superseded. Older
execution histories remain included in session JSON exports. Arbitrary process death during a
tool action is retained as uncertain and requires discard; it is not automatically replayed.
Context pressure is the next leaf, V43.3c; managed Localia remains V43.4.

## 2026-09-22 — context pressure and complete history (V43.3c)

Complete native conversations are archived before compaction; failed archive/session writes
preserve the working conversation. Completed tool rounds can shrink within a long turn without
losing the original goal or orphaning pending calls. Child and orchestration budgets follow the
actual model/backend window. Summaries receive original facts; dependency and synthesis previews
retain full results in the execution journal. Overflow retries require real shrinkage and are
bounded. Undo retains subsequent work. JSON export/fork retain main and child archives.

Red regressions reproduced single-turn failure, archive loss, stale-window refusal, summary fact
loss, routed-window mistakes and undo dropping progress. A real-session restart fixture reads,
compacts, pauses, reloads and resumes a child without repeating its completed read.

Verification: `make check` passes (3,745 tests, zero lint issues, cold-start p50 6.9ms;
`/tmp/kolk-v43-context-check3.log`). Independent review is CLEAN: scoped engine/session/CLI
compaction/context/export race tests pass twice, as do five independent routed-window and failed
save probes. Earlier C12.2a–c/C12.6 promises are marked superseded. Kolk compacts transcripts it
owns; vendor-private context remains vendor-owned. No billed provider rehearsal is claimed.
Continuing with Localia's project lifetime, then managed native installation.

## 2026-09-24 — project runtime lifetime (V43.4a)

`/config set local.ephemeral on|off` now stores a canonical project preference in user config.
Default on keeps a session's runtime across pulls and follow-up tasks, then closes it. Off uses
real process detachment plus an atomic per-project endpoint record and an interprocess startup
lock. Reuse checks the loopback endpoint, project, process identity and Ollama readiness. Failed
publication stops only the new process; registry PIDs are never signalled. Existing servers and
cached weights remain user-owned. Model listing and chat share the pull's runtime.

Independent review found stale follower addresses after another session replaced a runtime,
signin targeting a different server than verification, and missing cleanup when a runtime appeared
after startup. Regressions reproduced each; fixes refresh the follower/client, bind the login's
endpoint per child, and close the app-owned runtime after background/agent shutdown. The detached
process test uses a release-file handshake after its launcher actually exits, including under race.

Final `make check` passes: 3,764 tests, zero lint issues, sandbox overhead p50 6.7ms
(`/tmp/kolk-v43-local-lifetime-check5.log`). Independent review is CLEAN; focused lifecycle/login/
cleanup race tests passed twice, plus a window-daemon environment override probe. E3b/E10 and plan
25's superseded lifetime/ownership wording are marked; the claims guard preserves host reuse.
Windows persistence is unavailable until its existing file-lock implementation lands. No physical
Linux/Windows/GPU runtime trial is claimed. Native setup is the next active leaf, V43.4b.

## 2026-09-24 — managed native Localia setup (V43.4b)

Explicit setup, approved model pulls and local selection now provision a missing native runtime
in private user storage. The installer discovers the stable official release, verifies origins,
size and SHA-256, extracts bounded gzip/Zstandard archives and publishes durable immutable trees.
Library links, companion binaries and licenses survive extraction. Concurrent projects serialize
setup; platform pointers and orphan recovery preserve complete installs. The Go 1.26.4 Zstandard
decoder is copied with original source hashes and its BSD license; no module dependency was added.

Local sessions start/resume without a remote key. Status and pickers remain read-only; exact
cached tags and custom namespaces appear even when remote discovery fails. Unknown cached model
execution stays unknown. Switching remote retains the explicit startup endpoint. Setup progress
uses grouped stages and measured runtime bytes; malformed names cannot start a download.

Independent archive/installer/CLI review is CLEAN after reproducing and fixing normalized link
targets, nested fsync, architecture-pointer collision, unsafe lock aliases, keyless catalog paths,
endpoint loss, cloud-stub labels, hidden local rows on remote outages and incomplete local IDs.
Four independent `/tmp/kolk-v43-*-audit-overlay.json` fixtures record repeated race verification.
Final `make check`: 4,419 tests, zero lint issues, 9.56 MB binary, cold start p50 6.0ms, sandbox
overhead p50 6.5ms (`/tmp/kolk-v43-native-check3.log`). Plans/README and `docs/localia.md` reflect
the final scope. After an initial DNS failure, the independent real macOS archive trial succeeded:
Ollama v0.34.4, 160,042,307 bytes, SHA-256 verified, complete bundle extracted, offline reuse and
temporary-tree cleanup passed under race (38.702s; `/tmp/kolk-v43-real-artifact-audit.log`). No
downloaded vendor executable ran. Linux archives and physical GPU behavior remain unperformed.
The next leaf reviews integrated Localia behavior and additional Linux GPU bundles.


## V43 §8 item 6 Capture — independent closeout, 2026-09-30

Reviewed Claude's eleven Capture fixes and preserved them. Six additional findings were
proved red and fixed: native and vendor-owned tool errors masked by later successful answers,
wrong main backend handles, absent actual model/vendor/effort binding, admission during failed
child cleanup, and budget stops missing recovery. Failed native results save before the next
main action; children close new-task admission immediately and drain before saving; vendor
failures save after the committed response; budget-skipped tasks save together before synthesis.
Failed saves block further work. Cancellation creates no recovery point.

Verification: `go test -race -count=1 -timeout 300s ./internal/engine ./internal/continuity
./internal/session ./internal/provider/... ./internal/cli` passed; 24/24 valid author overlay
mutants killed; `make check` passed 4,905 tests, zero lint issues, all gates (9.87 MB, p50 6.1 ms).
Logs: `/tmp/kolk-capture-followup-final2-race.log`,
`/tmp/kolk-capture-followup-mutants/summary.json`, `/tmp/kolk-capture-followup-check-final.log`.
Fresh non-author `verify_capture_final` returned CLEAN after read-only review, six independent
probes repeated five times under race and three omission mutants killed, with explicit timeouts
and unchanged production hashes (`/tmp/kolk-capture-final-verifier/`). Complete red/fix evidence
is in CHECKPOINTS.md. Capture is closed; Resume, Surfaces and Walk-back remain open. Release
is still gated. This iteration neither stages nor commits other agents' uncommitted work.


## V43 §8 Capture follow-up — Claude F1/F2 verified, 2026-09-30

The previous closeout did not cover Claude's subsequent failed-write hold and cancellation
regressions. Reviewed that delta before starting Resume and preserved its source unchanged.
An overlay removing the hold reproduced trailing JSON writes on five exceptional paths;
all six valid omission mutants were killed (`/tmp/kolk-capture-hold-mutants/`). Focused race
passed with `go test -race -count=1 -timeout 300s ./internal/engine ./internal/continuity
./internal/session ./internal/provider/... ./internal/cli`; `make check` passed 4,917 tests,
zero lint issues and all gates (`/tmp/kolk-capture-hold-{race,check}.log`).

Fresh non-author `verify_capture_hold` returned CLEAN after four independent probes repeated
five times under race, six valid mutants killed, explicit timeouts throughout and unchanged
hashes across 181 files. Probes cover ordinary save reasons/intervals, durable mirror warnings,
synthesis failure and nested continuation. Evidence: `/tmp/kolk-verify-capture-hold/REPORT.md`
and adjacent logs/manifests; full commands/results in CHECKPOINTS.md. Capture is closed
including F1/F2. Resume, Surfaces, Walk-back and release remain open; this iteration stops.


## V43 §8 Resume / Native recovery — 2026-09-30

Reviewed Claude's previously verified Capture F1/F2 changes and preserved them. Added
explicit durable recovery provenance, manual native error/limit claims, pending-call and
committed-answer continuation, and durable retirement before further actions. Failed saves
cannot grant recovery provenance; failed retirement blocks work while preserving the saved
boundary. Settled child results survive and empty vendor handles retain their ownership.
Resume now has separate native, vendor-proof and full restart-validation leaves.

Red: `/tmp/kolk-native-resume-red.log`. Thirteen real-storage public-API regressions pass;
16/16 valid author overlay mutants killed (`python3 /tmp/kolk-native-mutants.py`, tests
`-count=1 -timeout=30s`). Final engine/continuity/session/provider/CLI race passed with
`-timeout=300s`; `make check` passed 4,936 tests, zero lint issues, p50 7.4 ms, all gates.
Evidence: `/tmp/kolk-native-resume-mutants/summary.txt`,
`/tmp/kolk-native-resume-final-race.log`, `/tmp/kolk-native-resume-check.log`.

Fresh non-author `verify_native_resume` returned CLEAN and reaffirmed final tests against
unchanged production hashes: three independent real-disk overlay probes, three mutants,
and independent engine/session/continuity race, all with explicit timeouts. Report:
`/tmp/kolk-native-verify.8O9tOl/REPORT.md`. CHECKPOINTS.md records detailed acceptance.
Native recovery is closed; vendor continuation proof (including legacy LastPause behavior),
full restart validation, Surfaces and Walk-back remain open. Release remains gated; stop
this iteration without staging, committing or overwriting another agent's work.


## V43 §8 Vendor recovery — independent review NOT CLEAN, 2026-09-30

Reviewed the Native closeout and Claude's intervening Vendor implementation without
rewriting its uncommitted source. Later proof revisions are newer than the recorded
4,954-test author gate: current make check and focused race fail to compile obsolete
engine/CLI proof references. Provider adapter race passes alone.

Three root overlay fault-injection probes fail under race: delivered requests with lost
output are falsely proven unstarted by Claude and Codex, Claude resends one twice, and
Claude's drain consumes acceptance/tool/completion without retaining that evidence.
Fresh non-author verify_vendor_recovery also reproduced admission of accepted unfinished
work, legacy unknown work, and a mismatched current vendor handle. All probe tests use
explicit timeouts; engine review discloses its test-only compile shim. No live vendors
were called and no repository production/tests were edited.

Evidence: /tmp/kolk-vendor-review/REPORT.md, /tmp/kolk-vendor-independent/REPORT.md,
/tmp/kolk-vendor-review-{check,race}.log; full findings and required author repairs in
CHECKPOINTS.md and docs/v43-5-codex-review.md. Vendor recovery remains open pending
repair and fresh CLEAN; later checkpoints and release remain gated. This review stops.


## V43 §8 Surfaces — implemented, scoped CLEAN; shared gate pending, 2026-09-30

Following the owner's direction and Claude's explicit disjoint-file task split,
implemented Surfaces while Claude retains Vendor recovery. Every failed exceptional
save emits typed recovery.failed with reason, scrubbed message and durability fact,
including missing storage, failed retirement and durable sidecar/mirror warnings.
The TUI keeps a typed footer notice through status refreshes; startup diagnostics go
to stderr before stream-json reserves stdout. A slow subscriber resumes from its last
written sequence and final events are drained. Missing/expired journals and failed or
short stdout writes fail visibly; output failure cancels provider work.

Red evidence: /tmp/kolk-surfaces-red.log, red-engine-cli.log, slow-red.log (all prefixed
kolk-surfaces-). Thirteen valid author mutants killed; focused engine/CLI/TUI/protocol
race passes with a disclosed missing-import overlay. Fresh non-author verifier returned
CLEAN for Surfaces with six independent tests/seven cases and seven valid mutants:
/tmp/kolk-surfaces-final-verifier/REPORT.md. Full commands/results in CHECKPOINTS.md.

Shared make check still fails formatting in Claude's session.go and CLI compilation
needs errors imported in his backend.go. Both files are preserved. Proposed build-only
patch: /tmp/kolk-surfaces-peer-build.patch, backed by source hashes. An isolated full
copy with those corrections is at /tmp/kolk-surfaces-gate; its result does not certify
the shared tree. Surfaces stays unchecked pending the shared full gate. No commit,
push, release, or takeover of Vendor recovery in this iteration.


## Serve side panel — core leaves RED→GREEN, wiring and shared gate pending, 2026-10-27

Owner leaf (AGENTS.md "Parallel build split", same evening): automatic `ollama serve`
for a host-model TUI session, its own output streaming into a right-side inspect-style
panel, toggleable with `/localia serve`. Codex concurrently owns the navigation leaf;
this leaf's files were disjoint except the two-line wiring in tui_repl.go and the
localia row of the slash table, both deferred until that tree goes quiet.

ServeLog (internal/local/servelog.go): bounded line tail implementing io.Writer, with
coalesced change signalling. RED: undefined NewServeLog → green `go test
./internal/local/ -run TestServeLog -race -count=1` (split-across-writes, bound,
non-blocking signal, concurrent write/snapshot ×4/×2).

Logged managed start (internal/shell/process.go): StartManagedProcessLogged pipes the
child's combined stdout/stderr to a writer; the detached default keeps the null device.
RED: undefined function → green `go test ./internal/shell/ -run TestStartManagedProcess
-count=1`; full package with race green.

Starter wiring (internal/local/hoststart.go): HostStarter.ServeOutput — the production
default start pipes a session-owned server's output to it; injected Start seams are
untouched. RED: unknown field → green via `sh serve`'s own stderr reaching the log
(`go test ./internal/local/ -count=1`, full package).

Panel (internal/tui/serve_panel.go + model layout): non-modal right column docked at
the bottom of the agents window's column, boxed rows, budget-capped, sanitised child
text, bounded tail, closed below the two-column width, never over the agents window.
RED: missing API → six green tests (render/tail order, absent-until-open, narrow
screen, sanitisation+bound, agents coexistence, controller toggle) plus the full
internal/tui suite — the layout change broke nothing.

Session wiring (internal/cli/serve_panel_wire.go): eager start decision from the
session's model, feed goroutine with state header, auto-open only for a server this
session started (an adopted user server keeps its terminal), `/localia serve` toggle
consumed on the interactive screen, state line in the plain REPL (cmd_localia.go).
RED: undefined symbols → green `go test ./internal/cli/ -run
'ServePanel|TuiServePanelCommand|LocaliaServe' -count=1 -race` (feed, eager
start+open, remote session and adopted server left alone deterministically, toggle,
state line, argument rejection). Seam proven: `var _ servePanelScreen =
(*tui.Runtime)(nil)`.

Pending: the tui_repl.go wiring (startServePanel call + intercept) and the slash-table
`serve` word, both Codex-hot at write time; then the shared full gate and the
CHECKPOINTS record. No commit or push yet.

## Serve panel wiring, palette, and the closeout gate — 2026-10-27 evening

Codex hit its session limit; the owner asked this session to continue its job and
finish the unfinished leaves one by one. Sequence and evidence:

Hot-file wiring (internal/cli/tui_repl.go, internal/cli/slash.go): startServePanel
at session open (session context, off the turn path), the `/localia serve` intercept
after the config-picker branch (session context again — the toggle's Ensure must
outlive the turn), `serve` in the localia slash row's Words and grammar. Green
`go test ./internal/cli/ -count=1` (full suite, 34 s) with Codex's in-flight leaf
tests in the same run.

Unverified-login edge, independent review (non-author; the leaf's last open item):
read the edge against the product's own definitions — Verified mirrors the server's
ollama.com sign-in state (refreshOllamaConnector), so "sign in first" is honest;
`/plans login ollama "<plan>"` is the real command (starts `ollama signin` against
the running server, then verifies). Two adversarial probes added as permanent tests
in pmodels_refresh_test.go: unverified selection still routes its turn to Ollama's
cloud selector and never warms; Enabled — not Verified — gates catalog rows
(disabled+verified hides them). `go test ./internal/cli/ -run 'TestOllama|TestPlanModels'
-count=3 -race` GREEN. Verdict CLEAN; no fixes needed.

Blank-Enter command palette (Codex's handoff, scratch at
~/dev/temp/kolk-palette-x4JCvS): the behavioral contract from the handoff was
written into internal/tui/command_palette_test.go first and confirmed RED on the
unmodified tree (blank Enter was a silent no-op; chosen "draft" submitted as a
prompt). Implementation: the controller hunk (idle blank Enter opens a searchable
palette over c.commands, saga excluded, every row Draft-only), plus the ownership
contract the scratch lacked — Runtime.controllerHoldsPicker() guards submit and
all five overlay paths (Ask, AskModel, AskConfig, Decide, ReadSecret), so automatic
submission stands down behind the palette and a foreign ask cannot replace it.
Editor: Up recalls history from a single-line draft (pending preserved, Down
returns to it); multi-line drafts keep Up for the cursor. GREEN full internal/tui;
end-to-end actual-TUI test (internal/cli/tui_command_palette_test.go): blank Enter
opens the palette, choosing /exit drafts without exiting, the second Enter submits.

Closeout gate: `go test ./internal/tui/ ./internal/cli/ -count=1 -race` GREEN,
then `make check` exit 0 — 5,242 tests (floor 4,662), site 474, surface 25,
installer 72, spec 29, release 24/41/30, smoke 18, plan 110, pins 57. This is the
shared gate the Ollama-selection, outside-update and navigation A/B leaves were
waiting on; CHECKPOINTS.md carries the dated closeout. One local commit, staged
by named paths, message with no trailers; no push without the owner.

Fresh credential-free startup (2026-10-27 night; October checklist's next
correctness leaf — "exits before the session in which /key runs").

RED first, two seams: internal/engine/no_provider_test.go — a turn with no
attached provider panicked in provider.Client.StreamChat, because engine.New
assigned the nil *provider.Client Options field into the ChatBackend interface:
a non-nil interface holding nothing. internal/cli/fresh_start_test.go — this
repo's first real-PTY session test (term.OpenPTY master/slave, raw mode, real
sizing): a fresh profile with OPENROUTER_BASE_URL at the real endpoint shape
must open the session and say why, not exit.

Engine: New installs Client only when it is not nil, so a provider-less session
has a truly nil Backend; backendFor's two session paths go through
sessionBackendOr, which returns the bounded refusal ("no provider is attached
to this session yet: /key … /model …") when nothing is attached. retry.go's
pinned backend now overrides the refusal (an orchestrated task opened its own
provider for exactly that model — the fresh-start refusal must not kill it);
wire ids and every other consumer (window, fastlane, recovery resume, compact
child window) keep their existing behavior, all verified error-bounded.

CLI: credentialMissing gained a second wording — guided (bounded exit for
single-shot/piped runs, whose recovery path is now executable: "run kolk, then
/key" rather than a slash command with no session around it) and banner (the
open session's own words). newAgent catches only that refusal and only when
runIsInteractive (no -p, stdin not a pipe); pendingCredential carries the
banner to the TUI transcript (tui_repl, survives repaints) or above the plain
prompt (runDefault). /key's runKey takes the live agent; reconnectAfterKey
attaches this endpoint's provider to the provider-less session in place, says
the vendor terms once (they were never said at startup — there was no provider
to say them about), and clears the note. Every other failure class — corrupt
store, credentialed URL — still aborts the run.

Tests: the PTY test walks the whole contract — banner, plain-turn refusal,
/help, /key picker (the navigation surface) → hidden read with the canary
never echoed, "saved to", "session ready", /exit, and restart persistence
asserting the restarted client carries the stored canary against the real
endpoint (an earlier draft resolved an empty endpoint, which silently passed
via the keyless compatible path — fixed). Esc cancels the hidden prompt: no
store, no readiness, /key opens again, session still in setup. Focused
same-session test for reconnect; keyed-vendor (google origin) gets its own
banner and refusal naming /key google and GEMINI_API_KEY, with the env
override still winning; TestFirstRunWithoutAKeyIsExactAndReadOnly rewritten
to the single-shot contract it now actually serves; the retired-verb harness
passes the new nil agent argument.

Two PTY-harness gotchas worth remembering: consecutive master writes can land
in one runtime read ("\x1b/" decodes as Alt-slash, not Esc then text — a
settle pause separates them), and a probe string must match the banner that
exists ("no OpenRouter API key yet", not "no API key yet").

Focused race `go test ./internal/cli/ ./internal/engine/ ./internal/tui/
-count=1 -race` GREEN. Full `make check` exit 0. Release and packaged smoke
gated on the owner; no push, published tags untouched.

## O7 leaf 1 — spill reopen measured; frame index/integrity scheme built and validated (2026-10-28)

The ordered queue in docs/optimization-resume-audit.md names O7 first. Per the
plan's own disposition ("keep the current implementation until a validated
index/integrity design preserves those guarantees"), this leaf measures the
resume cost and lands the validated scheme with **no read path changed**;
the tail scan stays a later leaf. Design, format and the guarantee analysis:
docs/spill-index-design.md.

Measured (BenchmarkSpillReopen, internal/bus/bench_test.go; 56,545 ~1 KiB
delta frames at the 64 MiB cap, Apple M3): reopening a session decodes the
whole file — **1.22 s** before the leaf, **0.69 s** after it (the recovery
loop's per-frame EncodeNDJSON, which existed only to learn frame lengths, is
gone; the indexed reader hands over the real bytes) — while one SHA-256 pass
over the same file costs **26 ms** and decoding only the last 8 MiB window
costs **82 ms**. Those two are the design data points the tail scan targets.

Built: protocol.DecodeNDJSONFrames (protocol/codec.go) — the indexed NDJSON
reader sharing DecodeStream's exact framing path and error strings, yielding
frame bytes (LF included, a fresh copy), offset and envelope; the spill frame
index (internal/bus/spillindex.go, <spill>.idx: KSPX header naming the
session + 52-byte records seq|offset|length|SHA-256), maintained by the
writer goroutine after each frame, reconciled at open against the just-
decoded frames (complete ⇒ untouched, lagging ⇒ truncated to intact records
and extended, absent/torn/garbage/foreign/disagreeing ⇒ rewritten whole via
temp+rename; an index ahead of its file is never trusted), rebuilt with the
window on rotation, and never able to fail the journal — an unwritable index
drops maintenance and the next open rebuilds. A reader's flushSpill barrier
now also flushes the index, so "readable from the file" implies "indexed".

TDD trail: protocol tests pinned the reader first (exact bytes/offsets, a
>buffer frame for the ErrBufferFull path, error parity with DecodeStream,
mutation-during-yield isolation) — compile-RED to green. The bus index tests
(internal/bus/spillindex_test.go) were written against the design doc with
their own format parser and were runtime-RED (no index existed) through:
maintained across reopen; rebuilt when absent, torn, garbage or foreign;
extended when lagging (crash lost buffered records); rebuilt when a covered
frame is edited in place or a record is tampered; rebuilt when the file lost
frames the index still describes (crash truncated the file); rotation-
consistent, leaving exactly the spill and its index. Two honest test bugs
found on the way: the corrupt-prefix pin first corrupted frame 2 while
checking frame 1 (baseline was fine; the test mis-targeted), and the rotation
assertion demanded ≤window records where the file legitimately holds the
window plus frames published since the last rotation — the invariant is
"index agrees with the file exactly", which the parser asserts. The baseline
the disposition names is now pinned explicitly: corrupt prefix, foreign
session and torn tail each refuse the open (green before and after).
TestSpillFileIsRewrittenFromTheRetainedWindowWhenItPassesItsCap now expects
the spill plus its index — the one deliberate companion — instead of the
spill alone.

Guarantees unchanged by construction: open and replay still decode the whole
file, session identity is checked per decoded frame, cursor expiry still
refuses instead of skipping, replay returns exactly the on-disk frames. The
one design decision left to the owner (design doc's last section): does the
deep prefix get the 26 ms hash check at open — recommended — or is the
writer's attestation trusted with verification only at use. The tail-scan
leaf flips open and replay to the index only after that answer.

Focused race `go test ./internal/bus ./protocol -count=1 -race` GREEN. Full
`make check` exit 0 (2026-10-28): 5,273 tests over the floor 4,662, site 474,
surface 25, installer 72, spec 29, release 24/41/30, smoke 18, plan 110,
workflow pins 57. No push, published tags untouched; verification was the
author's own run — no second agent was active in the tree.

## O7 leaf 2 — the tail scan: open hashes the prefix, decodes the window (2026-10-28)

The owner's answer to the design doc's closing question was "continue" on the
recommendation, so the deep prefix gets the hash check at open. Shipped in
internal/bus/spillindex.go with two lines of wiring in bus.go:

- `recoverThroughSpillIndex` runs before the full decode at New: read the
  index, structural check (contiguous seq, offsets chaining from zero,
  lengths a writer could have written), exact cover against the file size,
  then one sequential SHA-256 pass proving every record's digest over the
  bytes that are there and ending exactly at the last record — the deep
  prefix intact without being parsed. The retained window start is computed
  from the records with the same maximal-suffix semantics trim() enforces
  (the last frame is always examined, so latest/lastTime recover even when
  nothing can stay retained); each window frame is session-checked; the
  decoded frame count must equal the records claimed or the whole answer
  is false. Any doubt at any step returns false without touching state and
  the full decode runs exactly as before — including reconcile, so the
  index is rebuilt from proof — while a complete, agreeing, digest-checked
  index is left untouched, no rewrite, no mtime churn.
- `readSpillAfterIndexed` serves evicted-cursor replays after the flush
  barrier (which flushes the index too): the first record past the cursor
  is located without reading it, the cursor-expiry refusal compares against
  it exactly as the full decode's envelopes[0] check did, and a
  SectionReader decodes from that record's offset to the file's end with
  every served frame verified against the record that claims it — digest,
  sequence and session. An index that cannot be trusted falls back to the
  full decode; bytes already proven wrong fail loudly, never silently
  served.

Measured — BenchmarkSpillReopen restructured into open/fallback/hash/tail on
the same 56,545-frame 64 MiB file: **open 128 ms**, fallback 944 ms (the old
full decode plus leaf 1's bookkeeping), hash 29 ms, window decode 85 ms —
against 1.22 s before O7 and 0.69 s at leaf-1 close.

TDD trail: RED first on the three mechanism tests —
TestSpillOpenSkipsThePrefixDecodeBehindATrustedIndex (a prefix frame
corrupted beyond JSON and re-attested to the index — the collusion the
threat model scopes out, used as the probe — must open, proving the prefix
is genuinely skipped, and its Subscribe(0) must still refuse, proving even a
colluding index cannot serve a broken frame), TestSpillReplayVerifiesEveryServedFrame
(a same-length valid-JSON edit of a served frame after open must make
Subscribe fail loudly where today's replay served it silently), and
TestSpillReplayRefusesCrossSessionFramesEvenWithMatchingDigests (a swapped
session id inside the first served frame, digest re-attested, must refuse
where today it was delivered). The three guarantee pins were green before
the implementation and stayed green after: TestSpillOpenRefusesAPrefixTheIndexProvesWrong
(digest mismatch → fallback → decode refuses: prefix corruption still
detected at open), TestSpillReopenRebuildsStateFromTheIndexIdentically
(fast and fallback opens continue the sequence, replay the whole history,
and the fallback rebuilds an index that agrees with the file),
TestSpillReplayExpiresCursorsOlderThanTheRotatedFile (rotated-file cursors
expire through the index path with the same error). Two test bugs were
fixed before they could lie: the skip test first asserted an in-memory
replay set for a cursor that legitimately takes the disk path (six frames,
including the evicted frame 40), and the session-swap test edited frame 1
while a replay from cursor 1 serves frame 2 onward — the swap moved into
frame 2's exact record range, with its digest re-attested.

Gates: focused race bus+protocol GREEN; full `make check` exit 0
(2026-10-28): 5,279 tests over the floor 4,662, site 474, surface 25,
installer 72, spec 29, release 24/41/30, smoke 18, plan 110, workflow pins
57. One pre-existing engine flake (TestChildErrorsCloseAdmissionBeforeBackendClose
— a 100 ms goroutine timing window, no bus, no spill) fired once under
full-suite load and passed standalone and in every later full run; O10.1
targets that class. No push, published tags untouched; verification was the
author's own run — no second agent was active in the tree.

## O10.1 — the synchronization sleeps became readiness; the scenario windows stayed, documented (2026-10-28)

The queue item said: remeasure today's slow tests, replace synchronization
sleeps with readiness channels/clocks individually, keep failure-path
timeouts. The remeasure came first and set the finding: the slowest tests
are real work, not sleeps. The fresh full-gate list has
TestListStopsAtTheWalkBudgetInsteadOfTraversingAHomeDirectory at 23.09 s
(a 30,060-entry fixture walk; it was 17.48 s in the O7 baseline, so
variance moves the top more than any sleep did),
TestEscape8_GoTestInsideRootPasses at 12.65 s (it runs a real `go test`
inside the sandbox) and TestRound4CancelledTurnKilledByCloseIsNotRetired at
10.33 s (real children walking the kill ladder). None contains a
synchronization sleep. The wall-time halving the O10 success line names
belongs to O10.2's parallelization, and nothing here claims it.

What was synchronization is now readiness. `ManagedProcess` and
`LinesProcess` each gained `ExitedChan() <-chan struct{}` — the close-once
channel of the process's death, so a waiter reacts the instant the reap
lands instead of sampling `Exited()`. The nil contracts mirror each type's
own `Exited`: `LinesProcess` answers nil with an already-closed channel
(`Exited` answers true), `ManagedProcess` has no nil guard, exactly as its
`Exited` does. RED first: the test failed to compile against both types
before the accessors existed. Its `lines` subtest then failed at exactly
5.00 s, and the investigation is the leaf's best catch — not a reap bug but
a semantics one: `LinesProcess.Close` walks its full `closeGrace` (5 s) for
a child that ignores stdin-close before killing the group, and the test's
own 5 s deadline was racing the grace, not the exit. The subtest now
shortens `closeGrace` to 100 ms the way `close_bound_test.go` does and
costs 0.10 s; a killed child's signal stays `Close`'s diagnosis, not the
test's subject. Six exit-poll loops select on the channel with their
deadline on the failure path only: the three agentcli `roundNWaitExit`
helpers, round2's inline wait, and the shell polls in
`lines_not_started_test.go` (the kill report), `lines_process_queue_test.go`
and `stop_unix_test.go`. One deliberate strengthening: round2's old loop
had no check after its deadline — a child still alive at 5 s proceeded
blindly into the next turn — the channel wait fails loudly instead.

`new_session_test.go`'s three sleeps were judged individually against the
engine code, not by class. The 20 ms post-swap drawer sleep became
both-drew readiness: each status-line reader closes a channel on its first
draw, the test waits for both before `ReplaceSession`, and the readers keep
looping until `stop` closes after the swap — drawing across the swap is
structural (the swap spends its middle joining the old watch), not a matter
of a sleep landing them there. The two 50 ms post-swap sleeps are removed
as provably dead: `ResumeWait`, `ProbeLimit` and the pause restoration all
run on the single goroutine `QuiesceResume` cancels and joins
(`a.resumeRunning.Wait()` in `internal/engine/new_session.go:86`), so by
the time `ReplaceSession` returns, `withdrawn` is closed, the probe count
is final, and the old session's pause is already back where it belongs.

The kept windows, each now documented in-test with its why. round4's
100 ms after a cancelled-context turn is the leak-detection window — the
time a leaked process would need to touch the disk; its 500 ms lets the
child park in its read between turns, which is the scenario under test, not
synchronization. WholeLifetime's 50 ms keeps its "long enough to look
finished; no ordering" purpose: it exists to race the swap against a watch
that seems done, which is the bug shape the test guards.
capture_followup's 100 ms is the window O7's flake report named, and the
analysis says it stays: `TestChildErrorsCloseAdmissionBeforeBackendClose`
waits for the queued child to be wrongly admitted while the failed child's
Close is blocked, and the invariant has no readiness signal — the
scheduler's decision point (its admission sweep after the sibling's
`finished`) is invisible from outside. The causal chain that makes the
green path safe is spelled out in the new comment: `requestRecovery()`
closes admission, then `release()` enters Close, then `entered` unblocks
the sibling, so the sibling's `finished` can reach the scheduler only
after the gate is shut — `early` provably never fires in the green path,
which is why the one observed full-suite firing was load, not logic.
Production code was swept for the same shape: the only non-test `Exited()`
caller is `HostStarter.forgetExited`'s one-shot check per request, which is
what `Exited` is for.

Measured before (O7 baseline `.kolk-test.log`) → after (fresh focused
runs): TestANewSessionStopsThePreviousPausesWatch 0.07 → 0.00 s,
TestANewSessionJoinsADeliveryInFlight 0.05 → 0.00 s,
TestAChildKilledOnAFailedReadIsAHardExit 0.71 → 0.61 s; the kept windows
unchanged (WholeLifetime 0.05 s, capture_followup 0.20 s); the new
accessor test costs 0.10 s of shortened grace.

Gates: focused race on shell + agentcli + engine GREEN (19.7 s / 23.0 s /
10.2 s); gofmt, vet, gofmt-clean across all eleven touched files; full
`make check` exit 0 (2026-10-28): 5,282 tests over the floor 4,662, site
474, surface 25, installer 72, spec 29, release 24/41/30, smoke 18, plan
110, workflow pins 57. No push, published tags untouched; verification was
the author's own run — no second agent was active in the tree. Next queue
item: O10.2, parallelize independently owned pure tests one package at a
time; then O4, the delta-watermark design decision with the owner.

## O10.2 part 1 — the pure packages run parallel (2026-10-28)

Measured before converting, and the measurement set the strategy: the
suite's critical path is `internal/cli` at **78.65 s** native; shell
29.5 s, agentcli 24.1 s, projectfiles 20.9 s, local 18.7 s, engine 11.8 s
run concurrently under it. The plan's seven pure packages hold 10.40 s
together — every one of them finishes inside cli's shadow, so converting
them establishes the pattern but cannot move the suite wall. The halving
target in O10's success line therefore lives or dies in cli, whose
env/cwd-mutating tests hold only 7.33 s of its 78.7 s; the other ~71 s is
parallel candidates. cli's conversion, with per-test helper tracing
across 124 files, is the leaf's next part.

The conversion itself, package by package with the hazard sweep first:
`t.Setenv`/`os.Setenv`, `t.Chdir`/`os.Chdir`, fixed ports, fixed temp
paths, stdout capture, process-global knobs, `TestMain`, package-global
writes, child processes. Two catches proved the sweep was worth doing by
hand. First, the hazard grep for `os.Chdir` missed Go 1.24's testing-native
`t.Chdir` in `session/cwd_test.go` — the panic "test using t.Setenv,
t.Chdir ... can not use t.Parallel" named it, and that test now stays
serial with the why-comment the plan's step requires (it moves the whole
process). Second, the O0 audit's "0 `t.Parallel()` anywhere" note is
stale: `provider/limit_test.go` already carried committed `t.Parallel()`
calls, so the mechanical insert doubled them ("t.Parallel called multiple
times") — the duplicates were collapsed to one. 597 top-level test
functions across `protocol`, `provider`, `stats`, `session`, `bus`,
`diff`, `redact` now open with `t.Parallel()`; every package green, then
green again under `-race -shuffle=on -count=2` — parallel,
order-independent, race-clean, twice over.

Measured (native, before → after): the seven together 10.40 → 5.47 s —
session 4.374 → 1.770, stats 2.496 → 1.696, bus 1.521 → 0.646, provider
0.773 → 0.425, diff 0.479 → 0.253, protocol 0.474 → 0.413, redact 0.287
→ 0.240. The suite wall is unchanged and no halving is claimed from this
part; the `=== RUN` count is untouched at 5,282 because `t.Parallel`
adds pause/continue lines, not run lines, and the count grep reads only
`=== RUN`.

Gates: full `make check` exit 0 (2026-10-28): 5,282 tests over the floor
4,662, site 474, surface 25, installer 72, spec 29, release 24/41/30,
smoke 18, plan 110, workflow pins 57. No push, published tags untouched;
verification was the author's own run — no second agent was active in the
tree. Next part: internal/cli, one file at a time.

## O10.2 part 2 — cli measured: the clean pool converted, the halving re-aimed at a design decision (2026-10-28)

The part-1 estimate — "cli's env/cwd-mutating tests hold only 7.33 s of
its 78.7 s, so ~71 s is parallel" — was direct-mutation math, and the tree
said otherwise. The taint is transitive: `isolateHome` sets the
`KOLK_*_DIR` overrides through `t.Setenv`, and it sits under the three
fixtures the suite routes through — `newTestApp` (~100 tests by its own
comment), `replFixture` and `storeFirstRunKey` — so 523 of cli's 628
tests carry the env mutation with them. Process env has no
per-goroutine form — `t.Setenv` panics under `t.Parallel`, two tests
swapping the same variables would read each other's isolation, and one
package's tests share one process — so those 523 are serial by
construction. Measured, they hold 37.63 s of the package's ~50 s warm
wall. The earlier nine-helper fixpoint had missed the fixture layer for a
mechanical reason: it collected only exact `(t *testing.T)` signatures,
so `newTestApp(t *testing.T, stdin string)` slipped its call edge and a
third of the suite looked clean. The rebuilt classifier collects every
top-level func, comment-strips bodies, closes the hazard set over the
full call graph, and its risky verdicts were then verified by hand: the
clean tests inside serial-heavy files, the two preview listers (both
pure over the in-test gateway slice — no network, no cache write) and
`surfaceAgent`'s per-test temp root.

The silent classes swept to zero across the package: no `os.Setenv` or
`os.Chdir`, no std-stream or `os.Args` swaps, no signal handlers, no
listeners (`enginetest` binds `httptest` `:0` ports), no package-global
writes (cli's globals are static tables — shell's `closeGrace` class does
not exist here), and no written fixed temp paths (`cmd_remember`'s
relative `AGENTS.md` write sits inside a `t.Chdir(t.TempDir())` test,
which taints it already). Order-independence was proven before touching
anything: green `-shuffle=on` at 50.7 s, so any post-conversion failure
would be the conversion's.

The verdict: 105 clean tests holding 0.37 s (slowest 0.21 s). They now
open with `t.Parallel()` — 45 files, 105 inserts, the inserted set
diff-matched 1:1 against the classification — and `isolateHome`'s doc
comment now states the serial rule at the taint's source rather than
scattering 523 why-comments. cli's wall is unchanged and no halving is
claimed: 67.0 s converted plain against the 50.7 s unconverted shuffle
baseline and the 78.65 s cold full-suite context are the same package in
the machine's variance class, and `make check` stays cli-bound either
way. The halving the plan hoped for exists only through an isolation
redesign that does not travel through process env — per-app dirs with
child-env injection for the subprocess tests — measured and waiting for
the owner; the touch surface is ~90 `isolateHome(` call sites across 29
files. Until that decision, the remaining O10.2 packages (shell,
agentcli, projectfiles, local, engine, checkpoint, keystore, arch)
improve focused per-package runs only; they cannot move `make check`'s
wall, which is cli's.

Gates: plain `go test ./internal/cli -count=1` green at 67.0 s;
`-race -shuffle=on -count=2` green at 119.5 s (parallel,
order-independent, race-clean, twice over); full `make check` exit 0
(2026-10-28): 5,282 tests over the floor 4,662, site 474, surface 25,
installer 72, spec 29, release verifier 30, smoke 18, plan 110, workflow
pins 57. No push, published tags untouched; verification was the author's
own run — no second agent was active in the tree. Next: the remaining
O10.2 packages, one at a time; the isolation redesign goes to the owner
at the O4 gate.

## O10.2 part 3 — shell converted: the race gate caught the one writer the hazard list missed (2026-10-28)

shell was the part-2 entry's named next: a 30.831 s focused wall whose
tests spawn real children, swap package globals and walk the kill
ladder. The same rebuilt machinery classified per test over the full
helper closure — every top-level func collected, bodies comment-stripped,
hazards closed over the call graph — with a shell hazard set: the
env/cwd classes (`t.Setenv`, `t.Chdir`, `os.Setenv`, `os.Chdir`),
std-stream and `os.Args` swaps, `signal.Notify`, and the named
package-global writers (`closeGrace`, `sandboxExecPath`,
`landlockABIProbe`, `overrideMechanism` calls). Order-independence was
proven before touching anything: green `-shuffle=on` on the untouched
package. Verdict: 81 clean of 102, holding 23.77 s (slowest 9.36 s)
against the serial pool's 6.77 s.

The 81 inserts went in across 28 files, diff-matched 1:1 against the
clean list, two further files took why-comments on their serial
global-swappers, and the first plain run halved the wall: 30.831 →
14.578 s. The race gate then did exactly what it exists for and caught
what the classification missed. `-race -shuffle=on -count=2` went RED
with one DATA RACE — a single pair, both reports the same two words —
and all eight failing tests wore the same label, "race detected during
execution of test": cascade, not eight defects. The pair: `groupChild`
reads `sigintGrace`/`sigtermGrace` at exec_unix.go:62 as it captures
the ladder schedule at spawn (the capture-at-spawn read its production
comment already documents), racing a write in `shortLadder`
(ladder_test.go:22) from
`TestLinesProcessCancelKillsTheWholeProcessGroup`. The hazard list had
named `closeGrace`, `sandboxExecPath` and `landlockABIProbe` but not
the two ladder graces. The other four `shortLadder`/`patientLadder`
callers were already serial by a different route — their `startMock`
call carries `t.Setenv` — and this one builds its own `sh` grandchild,
so nothing tainted it. The fix is one reclassification: serial, with
the why-comment at the func; 80 inserts remain.

The writer set was then proven complete rather than trusted: every
package-level var in the non-test shell files was enumerated and every
test-file write swept. `gitIdentity` — the worktree tests failed in the
RED run and it is a `[]string` global, so slice-element writes that
evade `name =` regexes were the live suspicion — has zero test-file
mentions; those two failures were pure race cascade. Seven
global-swapping serial tests now carry why-comments naming their
global. The lesson for the remaining packages is structural: derive
each package's hazard set from its production globals,
helper-mediated writes included, not from the names a previous package
happened to teach.

Gates: plain exit 0 at 11.991 s (the 14.578 s first run and this one
are the package in its variance class, roughly halved from 30.831 s);
`-race -shuffle=on -count=2` exit 0 at 23.236 s — the gate that caught
the writer now green, twice over and shuffled; full `make check` exit
0 (2026-10-28): 5,282 tests over the floor 4,662, release verifier 30,
plan 110, workflow pins 57. No push, published tags untouched;
verification was the author's own run — no second agent was active in
the tree. Next in O10.2: agentcli, projectfiles, local, engine,
checkpoint, keystore, arch, one package per firing; then the O4 gate
with the owner.

## O10.2 part 4 — agentcli converted: the hazard set derived from the globals, gates green first run (2026-10-28)

agentcli was the shell lesson's first beneficiary: instead of naming
hazard globals from memory, the classifier's write regex was derived
from the package's own production globals — every package-level var
enumerated (claudeFamilies, the two family regexps, the effort and
model tables, codexCatalogArgs, codexRungs, providerNetworkSwitch, the
error sentinels) and any direct or element-wise write to one tainting.
The sweep found zero test writes — agentcli's globals are static
read-only tables — so the regex is belt-and-braces, and the live hazard
surface is the standing classes alone: the six serial tests are exactly
the direct `t.Setenv("PATH", …)` vendor-stub tests, which self-protect
(`t.Setenv` panics under `t.Parallel`) and which the full helper
closure caught without exception.

Order-independence was proven before the conversion: untouched
`-shuffle=on` green at 21.544 s against the 22.030 s plain baseline.
The clean pool is 158 of 164 tests; 158 inserts went in across 25
files (the twenty-sixth is benchmarks only), diff-matched 1:1 against
the clean list with 0 missing and 0 extra, and every test file is
untagged, so no platform-vet work was needed. The one load question
was checked by hand rather than left to the gates: round4's 100 ms
leak window lives inside a serial test (parallel load never touches
it), and the 500 ms parked-reader window — clean, with its O10.1
causal chain — held green through both gate runs.

Measured pools: the 157 passing clean tests hold 21.11 s (the one
remaining clean-classified test, TestLiveCodexCatalogAnswers, skips
at 0.00 s without the real codex binary), against the serial pool's
0.60 s. The wall's new floor is a single test —
TestRound4CancelledTurnKilledByCloseIsNotRetired at 10.25 s of
deliberate close-grace walking — and the converted plain run halved
the wall: 22.030 → 11.214 s.

Gates, green on the first run — no race, no flake: plain exit 0 at
11.214 s; `-race -shuffle=on -count=2` exit 0 at 23.777 s; full
`make check` exit 0 (2026-10-28): 5,282 tests over the floor 4,662,
plan 110, workflow pins 57. No push, published tags untouched;
verification was the author's own run — no second agent was active in
the tree. Next in O10.2: projectfiles, then local, engine, checkpoint,
keystore, arch, one package per firing; then the O4 gate with the
owner.

## O10.2 part 5 — projectfiles converted: the small package, the same discipline (2026-10-28)

projectfiles is the queue's smallest package — one production file,
one 160-line test file, 8 tests — and it got the same two-verification
treatment: the mechanical hazard sweep (no env/cwd/stream/Args/signal
hits; the single production global, skipDirs, is a static map no test
writes) plus a full hand-read of every test, which is the better
instrument at this size. All 8 build their own t.TempDir tree and call
pure List; the verdict is 8 clean / 0 serial.

Order-independence proven first: untouched -shuffle=on green at
2.766 s. The audit queue's 20.9 s for this package was an older,
colder measurement — today's warm plain baseline is 3.283 s, and the
wall is single-test-bound: the 30,060-entry fixture walk (2.56 s,
O10.1's known real work, load-tolerant 5 s bound) against seven
0.00 s tests. The conversion overlaps those seven with the walk; the
honest gain is small and claimed small: 3.283 → 2.834 s. Eight
inserts, diff-matched 1:1 (0 missing, 0 extra).

Gates green on the first run: plain exit 0 at 2.834 s;
-race -shuffle=on -count=2 exit 0 at 8.699 s; full make check exit 0
(2026-10-28): 5,282 tests over the floor 4,662, plan 110, workflow
pins 57. No push, published tags untouched; verification was the
author's own run — no second agent was active in the tree. Next in
O10.2: local, engine, checkpoint, keystore, arch, one package per
firing; then the O4 gate with the owner.

## O10.2 part 6 — local converted, and the budget that blocked it made contention-immune (2026-10-28)

local classified 174 tests: 173 clean / 1 serial
(TestDiscoverHostIgnoresOLLAMAHOST, t.Setenv; the RLIMIT re-exec
helper is child-process-scoped by its own design — the failing
install runs in a helper process, so no other test sees the limit).
Order-independence proven first: untouched -shuffle=on green at
12.465 s against the 12.382 s plain baseline. 173 inserts across all
27 test files, diff-matched 1:1; GOOS=linux vet green. Converted
plain: 12.382 → 5.197 s; -race -shuffle=on -count=2 exit 0 at
16.742 s.

The first full make check went RED outside local — and the finding
was a design conflict, not a product fault: shell's
TestSandboxWrapperOverheadStaysUnderTheColdStartBudget measured
overhead p50 112.8 ms in-suite (its tripwire is 3× the 30 ms hard
line) while the same test alone measured 10.9 ms, and the agentcli
closeout's run — local out — had been ≤ 30 ms with the budgets job
green. local's 173-parallel pool was the marginal load, and the
poisoning is structural: test.sh runs the root module's package
binaries concurrently, and check-budgets.sh enforces the 30 ms line
from the same in-suite log line, so serializing the test in shell
would not remove it. The fork — min-of-21 sampling, a dedicated
quiet budgets run, or capping suite parallelism — went to the owner;
the answer was "continue", taking the recommendation.

The budget now estimates from the sampled minimum of each class —
the one number load cannot inflate — with the two classes
interleaved so both samples share load windows, and the medians kept
in the same log line for diagnosis. check-budgets.sh parses the
min. The contract is pinned RED-first in
TestFloorOverheadEstimateIgnoresLoadedRuns (sandbox_floor_test.go):
synthetic quiet-head/loaded-tail samples must leave the estimate at
the quiet cost while the median collapses — a test that earned its
keep immediately by catching a nanosecond-vs-millisecond bug in its
own first samples.

Two make checks prove the causality: the budget change alone (local
reverted to serial) exit 0 — in-suite min 8.9 ms (p50s 4.4/15.5),
5,283 tests, floor 4,662, plan 110, workflow pins 57, zero errors —
and local's pool back in exit 0: in-suite min 9.3 ms (p50s 5.1/21.9,
the load visible exactly where it belongs, in the diagnostics). No
push, published tags untouched; verification was the author's own
run — no second agent was active in the tree. Next in O10.2: engine,
checkpoint, keystore, arch — one package per firing; then the O4
gate with the owner (delta-watermark design and the cli isolation
decision; the budget fork is now shipped).

## O10.2 part 7 — engine converted: the biggest pool yet, green on every gate (2026-10-28)

engine is the queue's largest package: 64 production files, 134
test files, 695 tests (696 `func Test` grep hits minus the TestMain
dispatcher, whose re-exec child never runs tests and which the
classifier excludes by signature — the inserts cannot reach it).
689 clean / 6 serial, all six t.Chdir, self-protecting under
parallel. No fixpoint propagation: engine's helpers are pure, its
tests chdir directly.

The hazard set was derived mechanically from the 22 production
globals (including var blocks) plus the four test-file top-level
vars — keptFields, renewedFields, finishedTool, vendorLimit, all
static or read-only today, swept anyway — with a generalized
target-path write pattern: G, G[i], G[i].f, G.f, G[i][j], G.f[i],
any assignment landing on a path rooted at a global taints, and
RHS mentions never match. The sweep earned two fixes before its
verdicts were trusted: string literals are now stripped before
comments (TestUltraIsTheFifthRungOfTheDial's t.Fatalf message
"CanonicalEfforts = %v" was a false-positive write match — and
the string-first order also removes the older // inside a string
false-clean risk), and the diff-match now captures names into
lexicals because $1 does not survive a following groupless perl
match.

Order-independence proven first: untouched -shuffle=on green at
7.470 s against the 7.602 s plain baseline (the audit queue's
11.8 s was an older, colder measurement). 689 inserts across 133
files, every added line exactly one t.Parallel(), set-matched 1:1
against the clean list; GOOS=linux vet green. Converted plain:
7.602 → 2.746 s, the package's real shape at last — the wall was
spawn-bound, not CPU-bound. -race -shuffle=on -count=2 exit 0 at
5.839 s, green on the first run: the classification missed
nothing the race detector could find.

Full make check exit 0 (2026-10-28): 5,283 tests over the floor
4,662, plan 110, workflow pins 57, zero errors — and the
contention-immune budget held under the largest pool it has
faced: in-suite min 11.6 ms (p50s 5.1→5.5/21.0 ms carrying the
load), after 8.9 ms and 9.3 ms under the smaller pools. The
floor's stability across three pool sizes is the design's proof.
No push, published tags untouched; verification was the author's
own run — no second agent was active in the tree. Next in O10.2:
checkpoint, keystore, arch — one package per firing; then the O4
gate with the owner.

## O10.2 part 8 — checkpoint converted: the queue's first ALL-CLEAN package (2026-10-28)

checkpoint is a small, pure package — 3 production files, 7 test
files, 28 tests — and the most hazard-free one so far: zero
production globals (the var-block-aware sweep found none), zero
test-file top-level vars, no TestMain, and no standing hazard
(env/cwd/stream/Args/signal) anywhere in its test files, production
helpers included. The classifier's mechanical verdict — 28 clean /
0 serial — agrees with the direct greps; with no root hazard the
fixpoint had nothing to propagate.

Order-independence proven first: untouched -shuffle=on green at
3.925 s against the 5.171 s plain baseline (the audit queue's
9.8 s was an older, colder measurement). 28 inserts across all 7
test files, every added line exactly one t.Parallel(), set-matched
1:1 against the clean list; GOOS=linux vet green.

Gates green on the first run: plain exit 0 at 1.491 s
(5.171 → 1.491 s); -race -shuffle=on -count=2 exit 0 at 3.614 s;
full make check exit 0 (2026-10-28): 5,283 tests over the floor
4,662, plan 110, workflow pins 57, zero errors — and the
contention-immune budget floor read 8.3 ms in-suite (p50s
3.5/13.8 ms), the fourth pool shape it has held through:
8.9 → 9.3 → 11.6 → 8.3 ms. No push, published tags untouched;
verification was the author's own run — no second agent was active
in the tree. Next in O10.2: keystore, arch — one package per
firing; then the O4 gate with the owner.

## O10.2 part 9 — keystore converted: the second ALL-CLEAN package (2026-10-28)

keystore — 7 production files, 4 test files, 27 tests — came back
ALL-CLEAN: 27 of 27 parallel, zero serial. Its production globals
are 11 names — eight error sentinels, ErrLocked and ErrTimeout,
and providerEnv, a curated static map that resolve.go only ever
reads (the classifier's element-write pattern stands guard over
it). No test-file top-level vars, no TestMain, and the only
hazard-shaped text anywhere is an os.Args[0] READ in
manifest_test.go's child-process re-exec for the concurrent-write
test — a read taints nothing, and the child runs one test alone in
its own process, where the inserted t.Parallel() is harmless (the
local RLIMIT precedent).

Order-independence proven first: untouched -shuffle=on green at
3.033 s against the 4.046 s plain baseline (the audit queue's
4.7 s was cold). 27 inserts across all 4 test files, every added
line exactly one t.Parallel(), set-matched 1:1; GOOS=linux vet
green.

Gates green on the first run: plain exit 0 at 2.772 s
(4.046 → 2.772 s — the remaining wall is the package's real work,
its process-spawning concurrency tests); -race -shuffle=on
-count=2 exit 0 at 8.719 s; full make check exit 0 (2026-10-28):
5,283 tests over the floor 4,662, plan 110, workflow pins 57, zero
errors — in-suite budget min 14.0 ms (p50s 5.9/23.7 ms), the fifth
pool shape the floor has held through: 8.9 → 9.3 → 11.6 → 8.3 →
14.0 ms, every one under the 20 ms soft line. No push, published
tags untouched; verification was the author's own run — no second
agent was active in the tree. Next in O10.2: arch, the last
package — then the O4 gate with the owner.

## O10.2 part 10 — arch converted, and the O10.2 queue is complete (2026-10-28)

arch — 2 production files, 3 test files, 21 tests — is the third
ALL-CLEAN package: 21 of 21 parallel. Its 15 globals are all
static rule tables (layer names, import rules, allowlists,
banned lists) plus two static test-file lists; no TestMain, no
standing hazard anywhere, and its tests only read the repo they
parse. The audit queue's 6.3 s was this queue's coldest number:
arch's real wall is repo walks — plain baseline 18.459 s,
-shuffle=on green 26.361 s, order-independence proven on the
untouched tree.

21 inserts across all 3 test files, every added line exactly one
t.Parallel(), set-matched 1:1; GOOS=linux vet green. Gates green
on the first run: plain exit 0 at 5.205 s (18.459 → 5.205 s —
the walks now overlap); -race -shuffle=on -count=2 exit 0 at
64.129 s; full make check exit 0 (2026-10-28): 5,283 tests over
the floor 4,662, plan 110, workflow pins 57, zero errors —
in-suite budget min 17.9 ms (p50s 10.1/36.2 ms), the sixth pool
shape and the highest floor yet. The floor series across the
queue — 8.9 → 9.3 → 11.6 → 8.3 → 14.0 → 17.9 ms — creeps upward
as the pools multiply; every reading is under the 20 ms soft
line and far under the 30 ms hard line the budgets job enforces,
but the trend is real and recorded, not smoothed away.

**O10.2 is complete.** Every package in the audit's queue now
runs its process-safe tests in parallel: the seven pure packages
and cli (part 1–2), shell (3), agentcli (4), projectfiles (5),
local (6), engine (7), checkpoint (8), keystore (9), arch (10) —
with the sandbox-overhead budget made contention-immune in
between (part 6's owner decision). No push, published tags
untouched; verification was the author's own run — no second
agent was active in the tree. Next: the O4 gate with the owner —
the delta-watermark design and the cli isolation decision — then
the audit's remaining order: O13, O14, O18, O16.

### O4.1 — happy-path prompt bytes measured (2026-10-28)

The audit ordered the benchmark before the delta-watermark design decision.
New file `internal/provider/agentcli/prompt_bytes_bench_test.go`:
`scriptedRequest(k)` models the slice the engine hands the backend on turn k
(agent.go:1729 `requestMessages = a.Sess.GetMessages()`), `wireBytes` is the
claudeInput line session.go:176-196 writes to the child's stdin, and
BenchmarkPromptBytesPerTurn reports per session length:

| turns | resend B/turn | session resend | delta alternative |
|-------|---------------|----------------|-------------------|
|    10 |        29,952 |        147.5 KiB |          2.5 KiB |
|    30 |        95,932 |        1,409 KiB |          7.6 KiB |
|    60 |       194,902 |        5,718 KiB |         15.3 KiB |
|   120 |       392,842 |       23,033 KiB |         30.6 KiB |

The per-turn resend grows linearly in session length, the session total
quadratically (12× turns → 156× bytes); the delta alternative is flat
261 B/turn and linear in total — a ~750× contrast at 120 turns. For a metered
gateway the resent transcript is O(N²) tokens read, and the vendor holds its
own copy of the conversation, so each turn re-reads what it already knows. The
backend additionally serialises the whole transcript a second time per turn at
backend.go:170 and discards it on the persistent path — CPU only, not wire
bytes; noted for the design, not fixed in this leaf.

TestPromptBytesGrowQuadratically pins the law (superlinear resend, exactly
linear delta, strictly cheaper) so the watermark has a record of what it
changes. Gates: plain 11.196 s, GOOS=linux vet, -race -shuffle=on -count=2
23.024 s, full make check exit 0. No push, published tags untouched;
verification was the author's own run — no second agent active. The O4 design
decision (delta watermark A/B/C under the V43 no-redo contract: unknown
vendor state must refuse, never fall back to replaying the whole request) and
the cli isolation decision go to the owner with these numbers; O4.0 and
O4.2+ wait on his answer.

### O4.2 — the delta watermark implemented (2026-10-29)

The owner answered the gate: **d1 — A**, the delta watermark under the V43 contract; **d2 —
yes** to the cli serial-isolation redesign ("we need the TUI to be as intuitive, easy to use
and UX-UI friendly"), queued after the O4 leaves. O4.0 recorded at `9fdae88`.

The watermark on `ClaudeBackend`: `vendorSawUpTo`/`vendorReply`, advanced only by
`noteBoundary` after a turn the vendor closed itself (its own result frame) on a confirmed
conversation. The next turn ships only `messages[saw:]`, skipping the vendor's own reply by
exact content match — the vendor holds it in its conversation already. Doubt keeps today's
bytes: an unclosed predecessor replays whole, `/undo` below the watermark resets it (the
rewind makes the watermark describe a transcript that no longer exists), retirement and expiry
reset it, the never-delivered retry resends the same delta, and a restart replays whole until
the watermark is persisted (a follow-up refinement; the dominant O(N²) cost is within one
session, which the in-run watermark already covers).

TDD: the two delta tests failed RED on today's full replay; the three doubt-path guards
(unclosed, undo, forgotten conversation) were written to stay green and did. When the first
`BenchmarkHappyPathDeltaTurn` reported 3,560 B instead of ~261, a probe pinned every backend
fact (saw, reply match, confirmed, closed) before touching anything: the bench itself
double-appended a phantom reply pair before its timed turn, so the delta legitimately carried
three messages. The bench was fixed, the watermark untouched. Measured:

| turns | resend law (O4.1) | happy path (O4.2) |
|-------|-------------------|------------------|
| 10 | 29,952 B/turn | 261 B/turn |
| 30 | 95,932 B/turn | 261 B/turn |
| 60 | 194,902 B/turn | 261 B/turn |

Flat in session length — the plan's success criterion. Three production comments and two test
comments that carried the old "promptFromMessages sends the whole conversation every turn"
safety story were updated to the watermark's (the claim "nothing is lost" still holds: the
watermark resets with the retired conversation and the next turn replays whole to the fresh
one). Gates: plain 11.205 s, GOOS=linux vet, -race -shuffle=on -count=2 23.840 s, full
make check exit 0. No push, published tags untouched; verification was the author's own
run — no second agent active. Next: O4.3's adversarial matrix (kill-mid-turn, handle
expiry, restart, /undo at the journal level), then O4.4 docs, then the approved cli
isolation leaf.

### O4.3 — the adversarial matrix, and what the probes taught (2026-10-29)

New `internal/provider/agentcli/watermark_adversarial_test.go`, at the seam the watermark's state
lives in — the real backend against the real turn state machine, `--resume`/`--session-id` asserted
from the spawn argv:

- **Kill-mid-turn, watermark armed.** The killed turn is itself a delta turn (asserted: its queued
  prompt was `USER:\ntwo`), the process dies hard with the prompt delivered and no result frame, and
  the journal's rule-4 fact set is asserted at the source — delivered, not closed, nothing
  confirmed, retired. The next turn spawns a fresh `--session-id` conversation (new handle, no
  `--resume`) and briefs it with the whole transcript.
- **Restart.** A backend built by the real constructor, `resume=true` on the saved handle, spawns
  `--resume h1` — and still replays the whole transcript for its first turn, because no process in
  this kolk has seen the vendor confirm anything. Rule 3's fact set is asserted at the source
  (closed + confirmed), and the delta re-arms on turn 2.
- **/new.** `ForgetConversation` is the one retirement that can arrive after a turn the vendor
  closed, with the watermark armed and `turnClosed` still true. The fresh conversation it mints is
  briefed whole.
- **Slices ending at the watermark.** Length equal to the watermark, and one past it (the vendor's
  own reply), keep the full replay — never an empty send, which would fail the turn with "claude
  requires at least one non-empty message".
- **A non-reply at the watermark rides the delta.** The skip is a positional content match; a
  message that is not the vendor's own reply is sent, not swallowed.

Handle expiry and `/undo` below the watermark were already pinned in `watermark_test.go` — the
expiring turn there is itself a delta turn, and the engine's `/undo` (`trimLastTurn`) hands the
backend a shorter slice and nothing else.

**The journal level holds by construction, recorded so it stays held:** O4.2 changed no engine file
and no fact setter (`noteTurn` untouched), so the proceed/refuse decision is byte-identical to the
pre-watermark tree; the rounds 2–6 suites remain its guards, and the two cells above assert the
fact sets the journal consumes, at the source that produces them.

**Five one-line probes measured where the bites are.** P3 (drop the `skip < len(messages)` half of
the skip guard) fails exactly the empty-send cell. P5 (blind skip, content match dropped) fails
exactly the ride-the-delta cell. P1 (turn-start reset removed) leaves the watermark matrix green
but fails the V43 facts suite — `TestEveryClaudeTurnStartsUnclosed` and three rounds-4/5 tests: the
same line that makes `prevClosed` false makes the facts prove nothing on a refused turn, and the
watermark inherits it. P2 (a minted handle trusted as confirmed — the form `ProviderHandleConfirmed`'s
own comment warns is insufficient) fails nothing, and neither does P4 (the watermark surviving
`forgetHandle`): `resumable` is read at the top of the turn, before `getSession` mints the fresh
handle, and every retirement path left the turn unclosed — so the fresh-conversation cells are
guarded by read timing and the zero value, belt-and-braces-plus-architecture. Their pins hold the
line against the two redesigns that would break all guards at once: reading the handle after
minting it, and persisting the watermark.

Gates: plain package 11.203 s, GOOS=linux vet, -race -shuffle=on -count=2 23.350 s, full make
check exit 0 (5,294 tests). No push, published tags untouched; verification was the author's own
run — no second agent active. Next: O4.4 docs, then the approved cli isolation leaf, then O13 per the audit's order.

### O4.4 — the watermark documented, and O4 complete (2026-10-29)

`docs/plan/04-subscription-backends.md` gains **§4.5 — the delta watermark — what each turn's stdin
prompt carries**, in the doc that owns the subscription backend's design. The section records the
whole leaf: the O(N²) resend law with O4.1's measured numbers (29,952 B at turn 10 → 392,842 B at
120; 23,033 KiB over a 120-turn session); the owner's O4.0 decision (A, under the V43 contract) with
what advances the boundary, what the next turn ships and the reply skip by exact content match;
O4.2's measured result (261 wire-bytes/turn flat, ~750× contrast); every doubt path keeping the
pre-watermark full replay with the proceed/refuse decision byte-identical and unchanged; where each
doubt path is pinned (`watermark_test.go` and `watermark_adversarial_test.go`, cell by cell); the
probe results — the skip-length guard and the reply match each bite their cell, the turn-start
reset's bite is the V43 facts suite, and the two probes that bite nothing are recorded as
belt-and-braces-plus-architecture with the two redesigns they hold the line against; and the
vendor's own compaction interaction (the delta continues on the compacted conversation — the
vendor's own continuity model for its interactive users — with `WarnHistoryTruncated` unchanged).

Two stale claims in the doc are corrected with the section: the §2.3 `HistoryOwned` comment ("only
the newest user turn goes over") now says "on the happy path — the delta watermark since 2026-10-29
(§4.5); every doubt path still replays the whole transcript", and the §4.1 spine diagram's stdin
line notes the turn-≥2 delta. The Status line records the amendment. §7.1's honesty list needed no
change: a rewind below the boundary still costs the full re-prompt, exactly what it says.

**O4 is complete**: O4.0 decision · O4.1 bench · O4.2 watermark · O4.3 adversarial · O4.4 docs, all
ticked. Gates for this leaf: full make check exit 0 (5,294 tests, unchanged — a docs leaf). No
push, published tags untouched; verification was the author's own run — no second agent active.
Next: the approved cli serial-isolation leaf (the owner's d2: "we need the TUI to be as intuitive,
easy to use and UX-UI friendly"), then O13 per the audit's order.

### O10.6a — the cli environment seam (2026-12-22)

First leaf of the isolation redesign the owner approved as d2. GitHub was checked first:
`origin/main` had nothing new (still `c40eb01`), no open pull requests or issues, weekly smoke green
through 2026-12-07. The leaf itself was in the tree uncommitted since 2026-10-29, not compiling.

**What was wrong with the draft.** It injected `getenv func(string) string`. A lookup cannot answer
the readers that take the whole list, so `local.HostModelDir(os.Environ())`, the Ollama child, the
restart and `paths.Resolve()` still read the process. Its own comment promised "never half of it".

**RED.** `paths.ResolveFrom` undefined; then, with only the new seam in place,
`TestTheAppsEnvironmentIsItsOwn` showed an app with its own `KOLK_*_DIR` locating
`~/.config/kolk`, and `TestNoCommandReadsTheProcessEnvironmentAroundTheSeam` listed 12 direct
reads in `cli.go`, `cmd_localia.go`, `cmd_update.go`, `local_runtime.go` and `tui_repl.go`.

**GREEN.** `app.environ []string`, nil for the process. `a.env` looks one variable up,
`a.environment` returns the list, `a.locate` resolves directories from it. An empty injected
environment is still injected: a variable it omits is unset, never borrowed. `ResolveFrom` takes
the home directory from the same environment (`HOME`, or `USERPROFILE` on Windows) and fails when
there is none. `config.ResolveBaseURL` takes the environment as a value.

**Left on the process, on purpose:** `PATH` lookups in `internal/shell`; what the terminal declares
to `internal/term`; home-directory abbreviation in display paths; and `toolchainCaches`, which
describes the environment confined child commands inherit. The guard names that last exception.

Test callers of the changed functions pass `os.Getenv` or their app's `a.env`; no assertion changed.
Commands: `go test -race -shuffle=on -count=2 ./internal/cli ./internal/paths ./internal/config`
(87.790 / 1.371 / 1.317 s), `GOOS=linux go vet`, `GOOS=windows go build ./...`, `make check` exit 0
(5,302 tests; sandbox overhead min 17.3 ms, soft line 20). No speed is claimed: cli runs 50 s, as
serial as before. No push, published tags untouched. Next: O10.6b, the fixture off `t.Setenv`.

### O10.6b — each cli test holds its own environment (2026-12-22)

Second leaf of the isolation redesign. GitHub had nothing new.

**The net first.** Tests build bare `&app{}` values too, and once the fixture stops writing process
env those would read the developer's. `TestMain` now points the process at a throwaway profile, a
closed provider port and no keys, and fails the run if any file is left there. Measured against the
old fixture it found one write, `data/.gitignore`, from
`TestTUIReplOwnsAndRestoresOneInteractiveTerminal`: that test had been opening the real profile. (The
first reading listed whole sessions; that was the old `isolateHome` returning early on the profile
`TestMain` had set, not leaks.)

**The fixture.** `testenv_test.go` keeps one environment per test, keyed by test name; a subtest
shares its parent's until it sets something, then has a copy. `setEnv` replaces `t.Setenv` and
reaches apps already built, which is what `t.Setenv` did. The base environment is a fresh profile
and home, the process `PATH`, and the closed port: no provider key can arrive from the shell running
the tests. `TestTestsSetOnlyWhatTheProcessMustCarry` went from 71 findings to none; 27 `t.Setenv`
calls remain (`PATH` 23, the Landlock pair, the login child's pair).

**What the first green hid.** Making `isolateConnectorState` an alias for `isolateHome` failed one
test and silently weakened two others: `TestStartupBringsTheOllamaConnectorInLineWithTheServer`
loops over cases and `TestPickerLabelsCloudRowsByTheConnector` builds three apps, each expecting an
empty profile. The helper starts over on every call again, and `TestEachTestHoldsItsOwnEnvironment`
pins it. `TestHelpNeedsNoDirectories` blanked every directory variable and then called a fixture that
set them again, so it never tested its claim; it now asserts that nothing can be located first.

**Sandbox budget.** `make check` read an in-suite minimum of 28.3 ms (soft 20, hard 30) with the
machine at load 43. Three uncached pairs against a copy of `f479853`: 18.9 / 16.5 / 17.1 ms before,
20.8 / 15.5 / 15.8 ms after; alone, 6.1-6.3 ms. Load, not this change, but the margin is thin.

Gates: `go test -race -shuffle=on -count=2 ./internal/cli` 86.582 s; `GOOS=linux` and
`GOOS=windows go vet ./internal/cli`; `make check` exit 0 (5,308 tests). Wall time in a worktree of
`f479853` against this tree: 55.1 / 70.6 / 73.8 s before, 35.0 / 44.8 / 34.6 s after. No speedup is
claimed from that: the old fixture has read both 50 s and 35 s in this checkout. No push, published
tags untouched. Next: O10.6c, the parallel conversion.

### O10.6c — cli's tests run in parallel (2026-12-22)

Third and last leaf of the isolation redesign. GitHub had nothing new.

**Hazards, derived.** A parse of cli and every package it reaches listed each write to a package
variable. Three are reachable: `tui`'s active theme and palette (behind a mutex, but one value per
process), `redact`'s registered secrets (only grows), and `shell`'s mechanism override (its own tests
only). Added to those: `t.Setenv` and `t.Chdir`, and tests holding a deadline under about 5 s or a
fixed wait. A test inherits a hazard from any helper it mentions. The first classifier matched
helper names as text and called 108 tests env-bound, among them tests that already ran in parallel;
matching parsed identifiers gave 78, and every test already parallel stayed consistent with it.

**Result.** 445 tests in 90 files gained one line each; 111 were parallel already. Baseline green
under `-shuffle=on` first (35.071 s). The machine carried other sessions' work, so the comparison is
the same binary alternating `-test.parallel=1` and `8`: 44.3, 44.7 s against 29.1, 26.9 s. The
serial phase is 16-19 s of what remains.

**Two tests deleted the binary they ran from.** Running a prebuilt test binary three times failed
the second time: the file was gone. `runUninstall` called `shell.SelfPath` rather than
`a.executablePath`, the seam `/update` uses, so `TestUninstallWithYesRemovesEverything` and
`TestUninstallKeepDataSparesTheKeyAndSessions` removed the real one. `go test` hides it, because its
binary is temporary. RED: the stand-in binary survived an accepted uninstall and `TestMain` reported
the missing test binary. GREEN: uninstall uses the seam, whose production value is `shell.SelfPath`,
and the fixture gives every app a stand-in.

Gates: three shuffled plain runs; two shuffled `-race` runs, no race; `GOOS=linux` and `GOOS=windows
go vet`; `make check` exit 0 (5,308 tests; sandbox overhead min 16.8 ms, soft 20). Root suite 33 s
uncached. O10 asked for half of O0.7's 23.9 s, measured on a suite of 2,200 top-level tests; that is
not met. No push, published tags untouched. Next: O13.1.

### O13.1 — `newAgent` becomes a sequence (2026-12-22)

GitHub had nothing new. A pure refactor, so the net came first. The suite checked what `newAgent`
returns but not the order it works in, and the order is visible: warnings are read top to bottom,
and a refusal should leave no trace of a session that never started. `startup_order_test.go` was
written against the old function and passed there:

- `TestStartupSpeaksAndOpensThingsInOrder` starts in a directory with no repository, on a legacy
  preset and a misspelled slot, and holds the four lines startup says, that the host is discovered
  once and before the model is chosen, that the catalog and the migrated config come before it too,
  and that nothing is in the sessions directory until there is a model.
- `TestARefusedStartOpensNothing`: a mistyped permission (before the profile is opened at all), a
  missing session, and a `stop` policy with nothing free.

Then the split, into `internal/cli/startup.go`. The plan asked for each stage to return a value the
next consumes; they fill one `startup` struct instead, grouped by the stage that sets each field,
because sixteen of the values meet again in `engineOptions`. Comments moved with their code. A line
multiset comparison of the old function against the new code, with the `s.` prefixes removed, left
only signatures, error returns, declarations and the struct. It also caught two slips of the
mechanical rename before they compiled into anything: a user-facing "free-model" and a closure's own
`model` parameter.

Probes: opening the stores before `pickModel`, and resolving the profile before the permission check,
each fail the new tests. Left as it was, and worth knowing: a plan model that is refused in
`openBackend` is refused after the session's stores are open, as before.

Gates: two shuffled `-race` runs of cli, no race; `GOOS=linux` and `GOOS=windows go vet`; `make
check` exit 0 (5,313 tests; sandbox overhead min 17.8 ms). `run.go` 1,054 lines to 726, `startup.go`
about 435. No push, published tags untouched. Next: O13.2.

### O13.2 — one validator per event (2026-12-22)

GitHub had nothing new. `validateEventData` was one switch of 463 lines over 26 events. Nothing in
the suite pinned what a refusal says, only that there is one, so the net came first:
`TestEveryKnownEventRefusesAnEmptyPayload` holds the exact text each event answers `{}` with, and
passed on the old function. `TestEveryKnownEventHasAValidator` was red until the table existed.

The table is `eventValidators`, a map literal beside the event list, and every validator sits below
the payload type it checks. Two departures from the plan's sketch: no `init`, because a literal does
the same without a second place to look, and a validator receives the event as well as the bytes, so
the bodies moved unchanged and cannot name the wrong event. Three small helpers took the repetition:
`eventPayload` (decode), `requireText` (first empty string field), `validateToolOrigin` (the executor
and task checks that all four tool events end on). The structs each payload is decoded into were kept
exactly, because Go's decoding errors print them.

Proof of no change: a temporary test held the old function beside the new one and compared their
answers over every payload made by damaging one or two fields of each golden with some twenty values
and the schema's own vocabulary. 1,175,550 payloads, 830 distinct answers, no difference, and no
block of the new code left unreached. Cost per event is the same: equal allocations, timings within
the noise. Probes: a dropped validator and two swapped ones fail the committed tests; reordering two
checks inside one validator fails only the comparison, so that order is not pinned from here on.

Gates: shuffled `-race -count=2` of protocol and bus; `GOOS=linux` and `GOOS=windows go vet`; `make
check` exit 0 (5,315 tests). Sandbox overhead read 28.9 ms with the load average between 50 and 65;
alone at that load it reads 18.0 to 20.1 ms, against about 6 ms alone on a quieter machine earlier
today, and nothing here touches the sandbox. No push, published tags untouched. Next: O13.3 `slash`.

### O13.3 — one row per slash command (2026-12-22)

GitHub had nothing new. The plan asked for one command table shared with the TUI, whose
`commands.go` was said to hold a second. That one has since gone: the composer, the palette, `/help`
and `kolk help` all read `slashCommandTable`. The duplicate left was `slash` itself, a 461-line
switch that had to be kept in step with the table by a test.

Tests came first and passed on the old switch. `/changes`, `/undo` and `/rewind` had no test of what
they answer or restore when typed, and nothing held that a pending sign-in ends the session.
`slash_answers_test.go` holds 29 answers exactly, each on its stream; the three file commands against
real files; and which commands end the session once a sign-in or a restart is armed, and which do
not. `TestEverySlashCommandCarriesWhatRunsIt` was red until the rows carried a function.

Then each case became a function in `slash_commands.go`, its code unchanged but for `break` becoming
`return`, and each row gained the function. Three adapters cover the repeated shapes: `stays` (never
ends the session), `reports` (takes words, prints its error after a label), `thenSignIn` (ends it
when a login is waiting). `/model` was split in two, so putting the effort back after a failed switch
has a function of its own. The table is filled in `init`: `/help` and the usage lines print the
table, so a plain initializer would refer to itself.

Proof of no change: a temporary copy of the old switch and the new code each ran 134 scenes on fresh
sessions, 122 single lines and 12 sequences, comparing stdout, stderr, the exit answer and the
session's state. No difference. Probes, each caught: a row with nothing to run, a sign-in that stops
ending the session, `/undo` and `/rewind` swapped, a wrong error label.

The first full `make check` failed: `scripts/test-v01-surface.sh` looks for the `update` row's source
text up to its closing brace, which no row with a handler can match. That line now asks for the whole
new row, handler included. Checked that it still fails with the row removed, and with the row pointed
at another command.

Noticed and left alone: `/undo tasks` is read as `/undo task s`, because the word is matched as a
prefix.

Gates: two shuffled `-race` runs of cli, no race; `GOOS=linux` and `GOOS=windows go vet`; `make
check` exit 0 (5,351 tests; sandbox overhead min 22.5 ms at a load of 55, 9.1 ms in the run before it
at a load of 16). No push, published tags untouched. Next: O13.4 `runConfig`.

### O13.4 — one entry per setting (2026-12-22)

GitHub had nothing new. `runConfig` was three switches over the same twenty-odd keys, one for each
of get, set and unset, 541 lines, with 120 of its 259 blocks never run by a test. The plan asked for
one function per verb; that alone would have left three long switches, so there are two tables:
`configCommands` for the verbs and `configKeys` for the settings, each entry holding its own get, set
and unset. An entry returns what to say and the verb prints it after saving, so the save is written
once per verb and not once per key.

Tests came first and passed on the old code (`config_keys_test.go`): 22 cases taking a setting from unset to
set and back, each answer exact and the file checked at every step; 25 refusals, exact, that leave no
file behind; and a settings directory that cannot be written, where nothing may be announced and a
theme removal may not change the theme.

Proof of no change: a temporary copy of the old code and the new code ran the same 20,234 commands,
every key with every verb and about fifty values, from an empty file and from a full one, some with
the directory read-only, comparing output, error and its kind, the saved file and the theme. 3,459
distinct results, no difference. Not reached on this Mac: the note `sandbox on` prints where no
sandbox mechanism exists, checked by reading. Probes, each caught by the permanent tests: a setting
dropped, a removal announced before it is saved, the theme reset before the save, one answer changed.

Found on the way, left as they were, now O13.5:

- `/config set base_url https://user:pass@host` saves the password in clear, which
  `/config set-base-url` exists to refuse. Checked with a temporary test: the next start then refuses
  the saved address, and `/config` is only reachable from inside a session, so the way back in is
  `--base-url`, `OPENROUTER_BASE_URL` or editing the file.
- `auto_restart_after_update` can be set and not unset.
- `/config` lists `mode` and `effort`, and answers for neither.

Gates: two shuffled `-race` runs of cli, no race; `GOOS=linux` and `GOOS=windows go vet`; `make
check` exit 0 (5,408 tests; sandbox overhead min 12.4 ms). No push, published tags untouched. Next:
O13.5.

### O13.5 — three settings bugs, two of them wider than recorded (2026-12-22)

GitHub had nothing new.

**A password in a base URL.** `/config set base_url` did not call the check that `/config
set-base-url` calls. Before fixing that, the check was tried on passwords that break the URL they sit
in, and it passed eight of ten forms: anything `url.Parse` refuses (`#`, `%`, `/`, `?`, a space or `[`
in the password) and anything without a scheme. So `set-base-url` saved those too, and `/doctor`
printed one in full when it called the address unusable. The fix is in `RefuseCredentialedEndpoint`:
an address with no readable host is refused for any `@` in it, and that refusal names no host, since
what looks like one may be part of the password. `https://gateway/v1/@cf/...` still passes. Not told
apart from it: a password of digits followed by `/`, `?` or `#`, which reads as a port and a path.
Both commands now save through one function, `setBaseURL`.

The line about keys is shared too. `set base_url` did not have it, and `set-base-url` said "used
without a key" about `api.x.ai`, which takes the xAI key.

**`auto_restart_after_update`** can be unset.

**`mode` and `effort`.** `/config` listed both as the value in effect, and startup read neither, in any
version: the verbs that saved them, 2026-08-26 to 2026-09-02, saved something nothing read. A setter
alone would have announced a setting that does nothing, so startup reads them, in the order plans 07
and 18 give: flag, resumed session, settings file, default. The environment twins in plan 18
(`KOLK_MODE`, `KOLK_EFFORT`) are not built.

My first version filled in `medium` when nothing was saved. That is what the engine does, but a
vendor CLI is also started with this value, and there an empty effort means "your own default": it
would have changed what every subscription session is started with. No test covered it; one does now.

Tests first, red for the reasons above. Seven deliberate breaks, each in its own copy of the tree,
each caught. Gates: two shuffled `-race` runs of cli and `-count=2` of provider and config, no race;
`GOOS=linux` and `GOOS=windows go vet`; `make check` exit 0 (5,430 tests; sandbox overhead min
15.3 ms). No push, published tags untouched. Next: O14.1.

Not done: a settings file that already holds a password still shows it in `/config`, and the refusal
at the next start does not say the address came from that file.

### O14.1 — saga in its own package (2026-12-22)

GitHub had nothing new. The plan said the saga files were "self-contained already". A small program over
`go/types` listed every package-level name, field and method used across that line, in both
directions. Saga uses `Agent` through three calls. Back the other way there was one name, `ChapterMark`,
in `port.go`'s `GitCheckpointer`; that port and the quality-gate ones had no user outside saga, so
they moved with it and nothing points back. `chapter_verify.go`, `gates.go` and five test files
belonged to saga without the prefix in their names.

A script did the move: `git mv`, then only package clauses, qualifiers and imports. Then the check that it
was only that: with qualifiers and spacing undone, the code before and after is the same line for
line, except comments. The comments are a package description and a corrected note: `gates.go`
said `FileGateDetector` was unreachable and that `DetectQualityGates` was the live path. The first is
what `SagaRunner` uses when it is given no detector, and the second no longer exists.

One test compared a private name from each side: the engine's posture directive must not be repeated in
saga's chapter prompt. It is now in saga and reads the directive as what the posture adds to the
engine's system message.

Names keep their prefix. `saga.SagaState` repeats itself, but `SagaStatusBlocked` without it is
`StatusBlocked`, which is already a chapter's status, and a rename would have hidden the move.

Gates: shuffled `-race -count=2` of engine and saga, two shuffled `-race` runs of cli, no race;
`GOOS=linux` and `GOOS=windows go vet`; `make check` exit 0 (5,431 tests; sandbox overhead min
10.5 ms). Three deliberate breaks, each caught. No push, published tags untouched.

O14.2 was measured with the same program: the subagent files use 78 methods and 50 fields of the rest of
the engine, and 42 of their functions are methods on `Agent`. Go cannot declare those in another
package, so that leaf starts by separating state, not by moving files.

### O14.2a — the subagent state is one value (2026-12-22)

GitHub had nothing new. `Agent` held what it remembers about a run's children in six fields under one
mutex: ids, last statuses, the turn they belong to, how many are working, and two lists held at a
pause. Three files locked it by hand, and `/new` cleared each field by name. They are now
`subagentBoard` in `subagent_board.go`. It applies the status rules and announces nothing; a method
returns what changed, and `subagent_events.go` tells the observer and the bus after the lock is
released, as before. What `/new` clears is one struct, replaced whole, so a new field cannot be missed.

Coverage first: 13 of 95 blocks of the old file were never reached. Most were guards for errors that
cannot happen; the ones that decide something were how a saved task is queued and a finish that
arrives without a start. Tests for those passed on the old code before anything moved. Then tests for the
board, red because it did not exist.

For the comparison the old code ran beside the new on the same random scripts of 24 steps: starts,
updates (some invalid), fallbacks, finishes, pauses, turn changes, continued runs, `/new`, with and
without a bus and observers. 26,773 scripts gave the same counts, statuses, events and saved tasks,
29,767 distinct lines, and reached every block of the board. That test was temporary and is gone.

Nine deliberate breaks, each in its own copy of the tree. Eight were caught. Announcing a repeated step
again was not: the rule was in the old code too and nothing tested it. One test does now, and the
break is caught.

`capture_review_test.go` and `new_session_test.go` read the old fields and now read the board. In the
second, what `/new` must clear is listed as `children`; `TestAResetBoardHoldsNothing` fills every field
of the board and fails when a new one is not added to it.

Seen on the way, not changed: `TestPartialOutputGrowsInLinearTime` allows 500 ms of wall-clock time.
It failed in two of the broken copies, with four race suites running at once, where the break could not
have touched it. Alone under `-race` it passed five times of five.

Gates: shuffled `-race -count=2` of engine and saga, two shuffled `-race` runs of cli, no race;
`GOOS=linux` and `GOOS=windows go vet`; `make check` exit 0 (5,446 tests; sandbox overhead min
17.0 ms). No push, published tags untouched.

Next: O14.2b. The board and `subagent_status.go` use nothing of the engine now, so those two can move to
a package. The orchestrator still uses 78 of its methods and 44 of its fields.

### O14.2b — subagent status and board in their own package (2026-12-22)

GitHub had nothing new. After O14.2a neither file used anything of the engine, so this was a move:
`internal/engine/subagent` with `status.go` and `board.go`. The engine imports it, the opposite way
round from saga.

Names lost their prefix, unlike saga's. Every use outside the package had to gain a qualifier anyway, and
nothing collides: `subagent.Status`, `subagent.Working`, `subagent.PhaseTool`, `subagent.Board`. The one
use outside the engine is `internal/cli/tui_repl.go`, with the test that reads its source.

The proof is a small program over `go/scanner`: it prints each file's tokens without comments, package
clause or imports, with the renames undone. All 54 non-test files come out the same before and after.
The 607 test names are the same. Tests of the rules and of the board moved with them; the six that
need an `Agent` are in `subagent_events_test.go`, next to what they test. The helper that read the board's
private map now asks it for each task.

Eleven deliberate breaks in copies of the tree, each caught: the nine of O14.2a in their new place, the
package importing an adapter (two arch tests) and importing the engine (an import cycle).

Gates: shuffled `-race -count=2` of the three engine packages and arch, two shuffled `-race` runs of cli,
no race; `GOOS=linux` and `GOOS=windows go vet`; `make check` exit 0 (5,446 tests; sandbox overhead min
9.9 ms). After it one comment in `subagent_events.go` still named the old file; it was corrected and the
engine and arch tests were run again. No push, published tags untouched.

Moving the rest of the subagent files is a question for the owner, with the numbers and a recommendation
in `OPTIMIZATION_PLAN.md`: five files, 78 methods and 44 fields of the engine. O14.3 does not wait for it.
It says to move 26 `cmd_*.go` files out of `internal/cli`, and is measured first, as O14.2 was.

### O14.3a — the settings table in its own package (2026-12-22)

GitHub had nothing new. The plan said to move the `cmd_*.go` files to `internal/cli/cmd`. The program that
measured saga and the subagents says no: 125 of their 198 functions are methods on `app`, using 46 of its
fields, and the rest of `cli` calls 43 of them back. A second small program asked a better question: which
declarations never reach `app`, directly or through anything they use. 3,181 of 10,595 lines, and three
whole files. The largest, the settings table, moved.

`internal/cli/settings` holds one `Key` per setting, with how it is read, set and removed, and `Lookup`. It
changes a `config.Config` in memory; reading the file, saving and printing stay in `cmd_config.go`. A
refused value has to exit 2, and that error type belongs to the command line, so the package has its own,
`Refusal`, turned into the usage error at the end of `runConfig`. `openrouter/free` is now
`provider.DefaultModel`, beside `DefaultBaseURL`. `orDefault` had one caller and is `cmp.Or`.

The package's tests came first. One moved with it; two are new: a refused value is a `Refusal` and leaves
the settings as they were, for every setting that refuses anything, and an address with a password is
never stored.

For the comparison one script ran on a copy of the old tree and on the new: 20,234 `/config` commands, with
and without saved settings, with a file that can be written and one that cannot. Output, error text,
error type, exit code, file and theme were identical, 3,659 distinct results, once the temporary folder
and the project folder were given one name. The script was temporary and is gone.

Nine deliberate breaks. One did not compile the first time, so it was written again, and then it was not
caught: a settings file that cannot be saved could exit 2, "typed wrong", with no test the wiser.
`TestAChangeThatCannotBeSavedIsNotAnnounced` now holds the exit code, and the break is caught.

Running the test binary by hand showed `TestKeyMakesTheOpenSessionReady` failing. It asked whether the
test process's own input is a pipe; `go test` never gives it one. The old code fails the same way. The
test now says a person is typing.

Gates: shuffled `-race -count=2` of settings, provider and arch, two shuffled `-race` runs of cli, no race;
`GOOS=linux` and `GOOS=windows go vet`; `make check` exit 0 (5,448 tests; sandbox overhead min 9.3 ms). No
push, published tags untouched. Next: O14.3b.

### O14.3b — which model a session starts on, in its own package (2026-12-22)

GitHub had nothing new. `default_model.go` needed one name from the rest of `cli`. `subscription_first.go`
takes and returns the same choice and never reaches `app` either, so both moved, as
`internal/cli/startmodel`: `FromCatalog`, `ApplyFreeExhausted`, `PreferSubscription` and
`RetireLegacyPreset`. `pickModel` still calls them in order, and still does the loading, saving and printing.

`codingSuitability` was a line-for-line copy of `provider.CodingSuitability` and is gone. `modelIsFree` looks
like another copy and is not: it takes only the free router and a `:free` name, never a price of zero. No
test held that, so there is one now, and one that a price of -1 is not the cheapest.

The pure tests moved first and failed for want of the package. For the comparison the old two files were
given a package of their own in a copy of the tree, beside the new one: 200,000 random catalogs and 5,000
cut from OpenRouter's public list of the day, each under five policies and with random connectors. Same
answer every time, 201 distinct ones. The copy is temporary.

Ten deliberate breaks. The first run proved less than it seemed: the copies had no `.git`, so startup
printed a note about snapshots and one test failed with or without the break. With a repository in each
copy, two breaks were not caught. The old preset could be chosen from the catalog, and startup could
ignore a signed-in subscription. Both have a test now, and all ten are caught.

Found and not changed, because this leaf moves code: `provider.ModelIsFree` calls `openrouter/auto` free, and
it is billed at the routed model's price. A first check at the engine alone said reading subagents would
be sent there. The shipped command line passes a roster that holds them to the session's model, so they
are not. The rate-limit rotation is the way in. That is O14.3c. O14.3d holds two smaller ones.

Gates: shuffled `-race -count=2` of startmodel, provider and arch, two shuffled `-race` runs of cli, no race;
`GOOS=linux` and `GOOS=windows go vet`; `make check` exit 0 (5,453 tests; sandbox overhead min 15.9 ms). No
push, published tags untouched. Next: O14.3c.

### O14.3c — openrouter/auto is not free, and -1 is not a price (2026-12-22)

GitHub had nothing new. `provider.ModelIsFree` named `openrouter/auto` as free since 26 August. OpenRouter lists
it at -1 and bills each request at the price of the model it picks. Every release from v1.1.7 to v1.3.7
has it. What a person could meet: a free session is rate-limited, the run says "free model rate-limited
(429); rotating to openrouter/auto", and the answer is billed, under the policy that promises to stay free.
The picker labelled the router free. A session on the router named its titles with it.

The -1 did its own harm. `kolk models` printed "$-1000000.00 in", and the slot ranking took it for the
cheapest model there is. Four places parsed a price, one of them correctly. That one is now
`provider.KnownPrice` and the four use it.

The tests came first and failed: a real turn with every free model at 429, a session started from a cached
catalog (its rotation, the picker, the list), the two slots that look for cheap, the fast lane, the
offline seed. My first version of the turn test expected an error sentence; the run pauses and offers
/resume, which is right, so the test asks only that it stops without an answer. `TestRankFreeModels` wanted
two free models and got them because `openrouter/auto` was one: its other free model was 768 tokens under
the limit. It holds the exact list now.

On OpenRouter's list of the day, old and new differ by one model, `openrouter/auto`: 20 free before, 19 after,
17 in the rotation before, 16 after, the rest in the same order. Models listed at zero without `:free` still
count, as before: a person's own Ollama models are priced that way.

Nine deliberate breaks. One did not compile and was written again; all nine are caught.

Gates: shuffled `-race -count=2` of provider, engine and startmodel, two shuffled `-race` runs of cli, no race;
`GOOS=linux` and `GOOS=windows go vet`; `make check` exit 0 (5,459 tests; sandbox overhead min 7.7 ms). No
push, published tags untouched. Next: O14.3d.

### O14.3d — model shortcuts name families, not dated models (2026-12-22)

GitHub had nothing new. The leaf was to replace retired names in the offline seed and the fast lane. A list
of every model id in the source against OpenRouter's current one showed something worse first: the
shortcuts people type. `sonnet`, `claude`, `haiku`, `opus`, `flash`, `gemini`, `pro`, `deepseek`, `r1`, `o3`
and `o3-mini` all meant models OpenRouter's own endpoint answers 404 for. `coder` meant one that is
still there and cannot call tools, which is most of what kolk does.

OpenRouter now keeps a name per family, written with a tilde, that always means the newest model in it. Its
documentation sends one to chat completions like any other id. The family shortcuts use those, so the
vendor moves them and nothing here has to. `r1` is a listed R1 and `coder` is `qwen/qwen3-coder`. There is no
maintained o3 and nothing else is o3, so the shortcut is gone: `/model o3` searches the list instead.
`gpt` and `mini` still work and did not change.

They can still go stale, so there is a test that asks. `make model-names` reads OpenRouter's public list,
with no key, and fails for a shortcut that is not on it or cannot call tools. It is not in `make check`,
which stays offline. On the old table it named all twelve.

A name starting with a tilde had to work everywhere a name is read. The ceiling that keeps a subagent from
running above the chosen model matches the part after the slash, so it already ranks them; a test holds it.
The README's effort-tier example used one of the dead names and uses the maintained ones now.

Seven deliberate breaks. One was not caught: `kolk -m sonnet` could have passed "sonnet" through as typed. The
flag test holds it now. The gates were stopped and started again on the final code.

Gates: shuffled `-race -count=2` of provider and engine, two shuffled `-race` runs of cli, no race; `GOOS=linux`
and `GOOS=windows go vet`; `make check` exit 0 (5,462 tests; sandbox overhead min 7.9 ms). No push,
published tags untouched. Next: O14.3e.

### O14.3e — the fast lane keeps to models somebody chose (2026-12-22)

GitHub had nothing new. The leaf was three retired names: the offline list, the weekly smoke run and the
paid model the fast lane fell back to. The fast lane is what names a session, summarises old history and
drafts commits and pull requests.

Reading who calls it raised a question the leaf did not ask: where does a local session's lane go? To the
gateway. With a key saved, a session on `ollama/...` had its transcript sent to the best free gateway model
to be titled after the second turn, and to be summarised at compaction; `/commit` sent the staged diff. The
code is in every release from v1.2.21, where local models arrived, to v1.3.7. The site says that with a local
model and no gateway turn nothing goes anywhere at all. Without a key nothing was sent, because there was
nowhere to send it.

A model on the person's own server, Ollama or an endpoint they attached, is now its own lane, and when it fails
nothing else is asked. The same rule was missing in one corner of the turn itself: an attached model
whose name ends in `:free` joined the gateway's rotation when it was rate-limited, taking the conversation
with it. `hasOwnRoute` answers both.

The paid default is gone and nothing was put in its place. Choosing the cheapest model from the catalog was
the plan; on the real list that is a model nobody picked, and it would be sent the person's work. A lane
that fails goes back to the session's own model. A free session tries one other free model, skips one known
to be capped, and stops there; under `routing.on_free_exhausted stop` it substitutes nothing. No path from a
free session leads to a bill.

The offline list is the two routers and two names OpenRouter maintains. `openrouter/free` is the only free one,
so it is what a session starts on with no catalog, as the README says, and it is what the weekly smoke
run uses. The smoke contract follows the constant instead of a spelling. `make model-names` reads the offline
list too; it named three dead ones before the change and none after. No request was sent through the new names.

Fifteen deliberate breaks. Three were not caught: a capped free model asked anyway, a paid name in the free
list, and a failed model's first words kept in front of the next one's answer. Each has a test.

Gates: shuffled `-race -count=2` of engine, provider and startmodel, two shuffled `-race` runs of cli, no race;
`GOOS=linux` and `GOOS=windows go vet`; `make check` exit 0 (5,478 tests; sandbox overhead min 10.4 ms). No
push, published tags untouched. Next: O14.3f.

### O14.3f — an answer confirms a sign-in, it does not rewrite it (2026-12-22)

GitHub had nothing new. The leaf was a wrong word: somebody on Claude Max starts on `claude-haiku` and reads "your
Claude Pro subscription". Six of the nine plans had it, ChatGPT Pro and four Copilot plans among them, because
startup took the connector's first row and said that row's plan.

The same plan name was being saved. The first turn that answers confirms the connector, and the record it
wrote was the answering row's: provider, connector and plan. There is one record per vendor, so it replaced the
sign-in. Haiku and sonnet are advertised on Claude Pro. A Max sign-in and one turn on either left "Claude Pro" on
disk, and from then on opus and fable were refused with an instruction to sign in to Claude Max. Haiku is the model
a verified Claude sign-in starts on, so this was the ordinary path and not a corner. The code reads the same
in every release from v1.2.28 to v1.3.7. A record already changed cannot be told from a real Claude Pro one, so
nothing repairs it on its own: signing in again does.

An answer proves the sign-in and says nothing about the plan. `ConfirmConnector` keeps what was recorded and
marks it verified; `SaveConnector` still replaces, because that is the person's own word. Resolving a model
names the signed-in plan too, so the `/model` line is right. The note about an effort level names the
model: Claude Max has max effort, haiku does not.

Two more in the same few lines. When a vendor retired the first row's model, startup chose it anyway and then
refused the session; a ChatGPT subscriber would have been locked out of a plain `kolk` the day Codex stopped listing
gpt-5.6-sol. It takes the next row the plan can open, or the gateway's choice with a sentence saying the
subscription was passed over. And rows that only a turn has proved came out in map order, so one machine
could start on a different vendor from run to run.

One old test expected "Claude Pro" from a fixture signed in to Claude Max. It was pinning the bug and says what
is true now. Eighteen deliberate breaks: one was not caught, the time of the last write, and has its check; one did
not compile and was rewritten.

Found and written down as O14.3g: one answer on a vendor that was never asked for its list makes every other
model of that vendor read as retired.

Gates: shuffled `-race -count=2` of provider and startmodel, two shuffled `-race` runs of cli with different
seeds, no race; `GOOS=linux` and `GOOS=windows go vet`; `make check` exit 0 (5,486 tests; sandbox overhead min 11.8
ms). No push, published tags untouched. Next: O14.3g.

### O14.3g — one answer is not a list (2026-12-22)

GitHub had nothing new. kolk keeps, per vendor, the models it offers. A lookup writes the vendor's list; an
answered turn marks the model it ran on as proved, and when there is no list yet it starts the record
itself. Everything that read the record took it for the list. After one answer on `claude-haiku` with no lookup behind
it, opus was refused with "claude does not list claude-opus", the picker offered one Claude model, a subagent
roster lost its effort levels, and the record's date kept the next starts from asking for six hours.

Reproducing it showed it could be permanent. Claude Code has no command that lists models, so its list is
previewed from OpenRouter's. With no OpenRouter list on the machine that lookup fails every time, and the
one-model record stayed. That is somebody using only a Claude subscription, offline or on another endpoint.

The record already said where it came from: "verified by a turn", which a real list replaces. `Listing` returns
a vendor's catalog only when it is a list. Marking rows gone, availability for a subagent, the roster and the
freshness window use it. What a turn proved still counts wherever it is found. Files written before this
carry the same words, so they read correctly with nothing to repair.

Eleven deliberate breaks. Two did not compile and were rewritten; one of those then passed every test: a
model the vendor had dropped could be handed to a subagent. The test drops one now.

Seen and left: a lookup reads the file, waits for a streaming turn, and writes the file whole, so what that turn
proved can be lost. The next answer records it again.

Gates: shuffled `-race -count=2` of provider, two shuffled `-race` runs of cli with different seeds, no race;
`GOOS=linux` and `GOOS=windows go vet`; `make check` exit 0 (5,488 tests; sandbox overhead min 12.8 ms). No
push, published tags untouched. Next: O18.

### O18 — one way to open an overlay (2026-12-22)

GitHub had nothing new. The plan reported a block repeated five times in `tui/runtime.go`, and it was five: the
question, the two pickers, the approval and the hidden key input each opened, waited, and cleaned up after a
cancelled turn with their own copy. They are `awaitOverlay` now, and `runtime.go` is about 75 lines shorter.

Each copy began with a list of what might already have the keyboard, and attaching a program had a sixth. A table
that tries every opener against every owner found the lists disagreed. With the hidden key input open, a question,
either picker or an attached program was let in; an attached program was also let in behind the command menu.
Bytes typed for a key would have gone to the program. Nothing reaches this today: only `/key` opens the hidden input,
inside the one running turn. The list is one function now, and the table replaces the older matrix, which had
neither the hidden input nor the menu. On the old code the final tests fail in those five cases and nowhere else.

The helpers: `slices.Contains` for three hand-written copies, `min`, `strconv.Itoa`, and one way to write a size.
`kolk sessions`, `kolk uninstall` and `kolk doctor` said "40KB" for what `kolk localia` calls "40.0 KiB"; all say the
second. The uninstall column is two characters wider for it.

Twenty-five deliberate breaks. Five passed at first. One matters: a cancelled overlay could close the one opened after
it. That, a rule stored twice, an address asked twice and the count a subagent is told have tests. The fifth is only
a larger buffer for the same read.

One race run hung for eight minutes. The stack is Go's race detector, waiting inside a child process between fork
and exec, in a test that runs a shell command; the rerun took six seconds. Race runs get a `-timeout` from here.

Gates: shuffled `-race -count=2` of tui, config, session, local and engine, two shuffled `-race` runs of cli with
different seeds, no race; `GOOS=linux` and `GOOS=windows go vet`; `make check` exit 0 (5,530 tests; sandbox overhead
min 8.8 ms). No push, published tags untouched. Next: O16.

### O16.1 — look at two bytes before asking (2026-12-22)

GitHub had nothing new. Every event is scrubbed of credentials before anyone sees it, and O1 measured that as over half
of a publish. It also ruled out the easy answer, skipping some events, so this makes the scrub itself cheaper.

The measurement was the worst case. Its payload is 1 KiB of the letter `x`, which begins two key prefixes, so
every byte was compared with five shapes. A real token took 0.46 µs. There are benchmarks now for a token, prose,
code, command output and that worst case.

The scrubber asked up to six matchers at every byte. The first letters of the shapes and keywords are most of the
alphabet, so it now looks at two bytes in a table of 65,536 bits: the openings of every shape, every keyword in either
case, and every key registered while running. In prose it stops at fewer than one byte in ten. And a string with no
escape in it, which is most tokens, is read as it stands and not decoded.

| | before | after |
|---|---|---|
| one token | 460 ns, 7 allocations | 212 ns, 3 |
| 1 KiB of prose | 14.6 µs | 4.2 µs |
| 1 KiB of code | 15.6 µs | 10.6 µs |
| 12 KiB of command output | 187 µs | 126 µs |
| 1 KiB of `x` | 25.4 µs | 3.7 µs |
| one 1 KiB publish, no spill file | 45.2 µs | 23.5 µs |
| one 1 KiB publish, spill file | 52.2 µs | 28.0 µs |

Medians of three; the runs after are in `bench/o16-scrub-after.txt`.

The risk is a key that is no longer found. The tests compare `Scrub` with one that asks every matcher at every byte, on
30,000 texts made of prefixes, near misses, keywords in mixed case, broken UTF-8 and registered keys, 3 million more
from the fuzzer. A one-off run put the old package beside the new one on every line and file of this repository, plain
and as JSON: 242,444 texts, 271 with something redacted, no difference.

Twenty-one deliberate breaks; two did not compile and were rewritten. Two pass and are harmless: stopping one byte
earlier, since no match is two bytes long, and accepting a one-byte prefix, which stops the program at startup
anyway. One draft copied the whole event first and used 30% more memory on a long output; it copies string by string.
One new test failed once because a parallel test registered a key between its two scrubs; each registers its own first
now, and forty shuffled runs pass.

Gates: shuffled `-race` of redact, bus, secret, keystore and hooks, two shuffled `-race` runs of cli with different
seeds, no race; `GOOS=linux` and `GOOS=windows go vet`; `make check` exit 0 (5,721 tests; sandbox overhead min 7.7 ms).
No push, published tags untouched. Next: O16.2.

### O16.2 — check once, encode once (2026-12-22)

GitHub had nothing new. `Bus.Publish` encoded each event twice. The first time was with a made-up number and date, to see
whether it was valid before reading the clock; the result was thrown away. It checks now, takes the number and the
date under the lock, and encodes. The scrubbed payload is already a copy of its own, so the journal keeps that one, and the
subscribers and the caller still get their own.

| | before O16 | after O16.1 | now |
|---|---|---|---|
| one token | 2.7 µs, 28 allocations | 2.4 µs, 24 | 1.4 µs, 13 |
| 1 KiB, no spill file | 45.4 µs | 23.5 µs | 13.7 µs |
| 1 KiB, spill file | 52.5 µs | 27.9 µs | 16.0 µs |

Medians of three on one machine, minutes apart; the last column is in `bench/o16-publish-after.txt`. O1 asked for 5,000
deltas in under 10 ms. At the size of a real token that is 7 ms.

The bus writes its own frame, so a test holds it to the protocol's: every event in `spec/testdata`, an unknown one, a
payload spread over lines, one with characters the encoder escapes and one with a key in it, byte for byte in the
file, for the caller and for a subscriber. Another refuses bad events while the disk has failed, while no numbers are left and
with a clock that must not be read. Both pass on the old code. The third counts allocations, and failed on it with 24.

Eighteen deliberate breaks. Three passed: a failed disk, no numbers left, and a frame over 1 MiB. Those refusals are older
than this change and had no test; they have one. The allocation limit first failed under the race detector, which drops some
of the buffers `encoding/json` reuses: 17 there for 13. The limit is 18, and a second encode adds nine.

That was the last leaf of the optimization queue, except O14.2c, which waits for the owner. The October notes in
`AGENTS.md` still called the navigation menus open; they are built.

Gates: shuffled `-race` of bus, protocol, redact and tui, two shuffled `-race` runs of cli with different seeds, no
race; `GOOS=linux` and `GOOS=windows go vet`; `make check` exit 0 (5,728 tests; sandbox overhead min 9.0 ms). No push,
published tags untouched. Next: a password already saved in `base_url` is still printed by `/config`.

### A password already saved in the address (2026-12-22)

GitHub had nothing new. O13.5 stopped `/config set base_url` from saving an address with a password in it. This leaf is for
the people who already have one, because v1.3.7 and older could save it.

Tried first on the real program, in a throwaway home folder. `/config` and `/config get base_url` printed the password, the
picker showed it, and `/config hunter2` found the setting by it. It was also a trap. kolk refuses to start on such an
address and did not say where it had read it, and the command that removes it works only inside a session.

- What is shown is `https://…@host.invalid/v1`, that kolk refuses it, and `/config unset base_url`. An address that the
  password broke, or that has a second `@`, is `(hidden)`: what looks like the host may be the rest of the password. The
  refusal named that host too, and does not now.
- The refusal ends with where the address comes from: `--base-url`, `OPENROUTER_BASE_URL`, or `base_url in` the file, with
  the two steps that remove it. A test follows them, and so did a run of the real program.
- `config.ResolveBaseURL` returns the address and its source. Three places looked up the session's address and built the
  client each in its own way; they share `endpoint` and `endpointClient`.

Eighteen deliberate breaks. Two passed at first and have tests: switching model without the source, and `/key` connecting an
open session to the default address instead of its own. The second is older than this change.

Gates: shuffled `-race` of config, provider and settings, two shuffled `-race` runs of cli with different seeds, no race;
`GOOS=linux` and `GOOS=windows go vet`; `make check` exit 0 (5,743 tests; sandbox overhead min 17.9 ms). No push, published
tags untouched. Next: `/localia add` saves a password written in the address, and `/doctor` checks the network at an address
the session may not be using.

### A password in a local endpoint's address (2026-12-22)

GitHub had nothing new. Tried first on the real program with a small fake model server and a throwaway home folder. The
server was asked seven times during the session, never with a login. After `/localia add box
http://user:hunter2@127.0.0.1:45811` the settings file had the password, and the answer, the list and `/doctor` showed it.

- `/localia add` refuses an address with a login in it, before asking anything there, and says to give host:port. An address
  the password broke used to be repeated whole in the error.
- One saved by an older version keeps working. It is asked and shown by its base, which the probe builds without the login. The
  list and `/doctor` add how to remove it. The file is left alone until the person does: it is their password.
- `provider.CarriesCredential` is the question the refusal of a base URL already asked, on its own, with its exceptions.

A guard the change leans on is new too: the base a probe finds, asked for again, finds the same runtime, for Ollama and the
three places others serve at. Fifteen deliberate breaks, all caught.

Gates: shuffled `-race` of provider and local, two shuffled `-race` runs of cli with different seeds, no race; `GOOS=linux`
and `GOOS=windows go vet`; `make check` exit 0 (5,750 tests; sandbox overhead min 10.6 ms). No push, published tags
untouched. Next: `/doctor` checks the network at `OPENROUTER_BASE_URL` or OpenRouter, whatever address the session uses.

### `/doctor` checks the address the session uses (2026-12-22)

GitHub had nothing new. A session on a server saved in `base_url` was tried on the real program. The session asked that server
for its models, and `/doctor` answered `https://openrouter.ai/api/v1 answered HTTP 200`. With the server down it would have
said the same, which is the one time a person asks.

- The check takes the session's address, as `/models` and `/model` do.
- It adds where the address was set, up or down: `--base-url`, `OPENROUTER_BASE_URL`, or `base_url in` the file. Nothing is
  added for OpenRouter's own address when nobody set one.
- A refused address reads as it does at startup, from the same function, indented for the report.

Eleven deliberate breaks. One passed at first: the steps for clearing the settings, given to a person whose address comes from
the variable. The settings in that test hold a refused address too, so the steps would have changed nothing for them.

Gates: two shuffled `-race` runs of cli with different seeds, no race; `GOOS=linux` and `GOOS=windows go vet`; `make check`
exit 0 (5,759 tests; sandbox overhead min 8.2 ms). No push, published tags untouched. Next: `/doctor` looks for saved vendor
keys in `keys.json` in the config directory, and kolk saves them in `credentials.json` in the data directory.

### `/doctor` lists the keys kolk would use (2026-12-22)

GitHub had nothing new. The comment above the key check said "the chain, not a second copy of it", and below it was a second
copy. A test of six states failed in four:

| state | `/doctor` said | kolk does |
|---|---|---|
| a Google key saved with `/key google` | nothing | uses it |
| the OpenRouter key moved with `/key --backend keychain` | the store is unavailable; move the key to the file | uses it |
| `KOLK_API_KEY` set | a vendor key "from the key store" | uses the variable |
| a vendor key in a keychain that does not answer | nothing | refuses, with the remedy |

One loop now asks `keystore.Resolve` over the same routed store as the client, for OpenRouter and each vendor that takes a
key. A vendor without a key is still not a fault. The pointer to `/key --why` is one line under the list.

Ten deliberate breaks, all caught; two did not build at first and were written again. The real program was tried with a made-up
key in a file. The keychain was only the played one the tests have: a trial would write to the owner's own.

Gates: two shuffled `-race` runs of cli with different seeds, no race; `GOOS=linux` and `GOOS=windows go vet`; `make check`
exit 0 (5,766 tests; sandbox overhead min 7.3 ms). No push, published tags untouched. Next: messages that name commands kolk
no longer has.

### Messages name commands that exist (2026-12-22)

GitHub had nothing new. Most commands moved into the session on 2026-09-02. A scan of the string literals in the source for `kolk
<word>` and `/word` found what stayed behind: five messages with `kolk key`, one with `kolk localia`, no unknown `/command`.

Trying the advice before rewording it showed that two of them could not work under any name. A key kept in a store that
does not answer came with "move the key with `kolk key --backend file`". Moving reads the key from that store, fails, and
prints the same advice. And kolk refuses to start in that state, with no advice at all, so there is no session to type in.

- The advice: save the key again with `/key <provider>`, which keeps it in a file; if kolk does not start, start it with the
  provider's variable set to the key first. The refusal at startup ends with it. A test follows it from a refused start to a
  start without the variable. A locked store keeps its own advice, to unlock it.
- `kolk key clean`, for a copy left in the keychain after a move, never existed, and `/key clean` would have asked for the key
  of a provider called "clean". The warning says which item to delete in Keychain Access.
- `command_names_test.go` is the scan, kept.

Twelve deliberate breaks. Four passed at first and have tests: no way around a store that is only slow, advice about another
provider's key in `--why` and in a failed move, and the copy left behind without its account.

Gates: two shuffled `-race` runs of cli with different seeds, no race; `GOOS=linux` and `GOOS=windows go vet`; `make check`
exit 0 (5,770 tests; sandbox overhead min 6.8 ms). No push, published tags untouched. Next: `/undo tasks` is read as
`/undo task s`.

### A session command does nothing with words it does not know (2026-12-22)

GitHub had nothing new. The leaf was `/undo tasks`, read as `/undo task s`. Each command was tried with a word it does not know,
and the harmless case was the one in the note. Everything else after `/undo` was ignored and the whole turn went back, files and
conversation. The same for commands that take nothing: `/rewind <file>` restored every file, `/full-auto off` set full-auto,
`/new <request>` left the session and dropped the request, `/exit <anything>` ended it.

- A row of `slashCommandTable` without `args` is refused when words follow it, in `slash`, so a command added later is covered.
  `/help` is the exception.
- `/undo`, `/compact` and `/plan` read their words and refuse the ones they do not know, as `/mode`, `/effort`, `/rate`,
  `/resume` and `/sandbox` did. `/plan on` is kept.
- The refusal repeats the words, since they may be a request typed after `/new` or `/ask`:
  `/new does not take "fix the login", so nothing was done. usage: /new`.
- The plain prompt stopped the wait for a paused turn on any line starting with `/exit` or `/new`, before running it. It does so
  now only when the line is that command.

`/update` exists outside too, so the first version said `usage: kolk update` in a session; tests already there caught it.
Some subcommands still ignore what follows a complete request (`/config unset theme b`, `/localia rm a b`, `/version x`). They
do what was named and nothing else, and were left.

Twelve deliberate breaks, all caught. The old and new real programs were given the same lines in a throwaway home.

Gates: two shuffled `-race` runs of cli with different seeds, no race; `GOOS=linux` and `GOOS=windows go vet`; `make check`
exit 0 (5,812 tests; sandbox overhead min 9.6 ms). No push, published tags untouched. Next: a password of digits followed by `/`,
`?` or `#` is not seen in an address.

### A password that reads as a port is seen (2026-12-22)

GitHub had nothing new. The refusal of an address with a login left one shape out, on record: a password that starts with digits
and then has a `/`, `?` or `#`. `http://me:1234/5678@host/v1` is a well-formed address of a host called `me`. On the real program
all three forms, and a token with a `/` in it (`http://tok/en@host`), were accepted, tried, and shown by `/config` and `/doctor`.

It had been left because gateways use `@` in paths, and that stays allowed. What tells the two apart is the host: a username has no
dot, and a gateway's name does, or is an IP or `localhost`. So an `@` behind the host counts when the host is a name without a
dot.

- The cost is a machine on the local network, such as `http://nas:4000/v1/@cf/meta`. It is refused, and the refusal says to write
  the `@` as `%40`, which is the same path.
- An endpoint saved with `/localia` answered at its base, so an `@` in that is no login, and it is listed as it was.
- A username with a dot in this same shape is still not seen. Refusing it would refuse gateways on their own port.

Eleven deliberate breaks, all caught. The refusal's own steps were followed on the real program: open with `--base-url`,
`/config show` says `(hidden)`, `/config unset base_url` removes it.

Gates: two shuffled `-race` runs of cli and two of provider, no race; `GOOS=linux` and `GOOS=windows go vet`; `make check` exit 0
(5,812 tests; sandbox overhead min 6.8 ms). No push, published tags untouched. Next: a test that fails when the source is not a
git checkout.

### The tests pass outside a git checkout (2026-12-22)

GitHub had nothing new. One test was on record as failing when the source is not a git checkout. The whole suite on an archive made
with `git archive` had two: `TestNewAgentDiscoversOnlyWhenNoUserOrSessionModelExists` and `TestSessionKeepsAnEffortThePlanOffers`.
Both start a session and want nothing on stderr. The project of a test session is the folder the source is in, and where that is
no repository kolk says "Snapshots cover kolk's own edits only", as it should.

`pastTheSnapshotNotice` in `testenv_test.go` sets that one line aside, and both tests want silence about everything else: with
another line printed at the start they fail, in a checkout and out of one. No production code changed. All 45 packages with
tests pass in the archive. Nothing in `make check` runs them there, so a new test of this kind can come back.

Gates: two shuffled `-race` runs of cli with different seeds, no race; `GOOS=linux` and `GOOS=windows go vet`; `make check`
exit 0 (5,812 tests; sandbox overhead min 8.2 ms). No push, published tags untouched. Next: `TestPartialOutputGrowsInLinearTime`,
which has a 500 ms limit on the clock and can fail on a busy machine.

### The linear-time test counts memory, not time (2026-12-22)

GitHub had nothing new. `TestPartialOutputGrowsInLinearTime` guards against a token being saved by copying all the text before it.
It timed 131,072 appends and failed above 500 ms. Alone they take a few milliseconds, 40 to 60 with the race detector, and it
had failed when several race suites ran at once.

It now reads how much memory the appends ask for. A growing buffer asks for 4.7 times the text, the same in every run with and
without the race detector; copying on every token would ask for some 8,000 times. The limit is 20. The test is no longer
parallel, so nothing else is counted. The main answer's text goes through its own function, which no test covered, and is held to
the same limit.

Four deliberate breaks, all caught: a copy on every token in each of the two, a copy every hundred tokens, and a token lost.
No production code changed.

Gates: two shuffled `-race` runs of engine and two of cli, no race; `GOOS=linux` and `GOOS=windows go vet`; `make check` exit 0
(5,814 tests; sandbox overhead min 9.1 ms). No push, published tags untouched. Next: plan 18 names `KOLK_MODE` and `KOLK_EFFORT`,
and a comment names `KOLK_PROVIDER`; find which are promised and which exist.

### The key in KOLK_API_KEY goes only to its own provider (2026-12-22)

GitHub had nothing new. The leaf was to find which `KOLK_*` settings are promised and which exist.

Plan 18 names `KOLK_MODEL`, `KOLK_BASE_URL`, `KOLK_EFFORT` and `KOLK_MODE`. None is built, and neither the README, the site nor
`kolk help` says otherwise. That is left to the owner; the flags and `/config` already do it.

`KOLK_PROVIDER` was in a comment of `keystore.Resolve`: "KOLK_API_KEY, its provider from KOLK_PROVIDER or the key's shape". The code
read neither. It gave the key to whichever provider was asked for and set a warning, which `resolveCredential` dropped. So with
`KOLK_API_KEY` exported, an OpenRouter key was sent to Google or xAI when the session's address was theirs, and an xAI key, an
Anthropic key or a Claude subscription token was sent to OpenRouter in any session. kolk says that "the OpenRouter key only ever
goes to openrouter.ai"; the transport binds a key to a place, and was handed the wrong one. The resolver came in v1.3.1.

- `keystore.PassedOver` answers whose key it is, as plan 05 §1.1 has it: `KOLK_PROVIDER`, else the shape. A key of no known shape
  is for whoever is asked, as before. What `/key` refuses by shape, a subscription, GitHub, AWS or Slack token, is never used.
- A key that is passed over does not end the chain: the provider's own variable and the store come next, so a saved OpenRouter key
  works again beside an xAI key in the environment.
- With no other key, the message that there is none ends with the reason: "The key in KOLK_API_KEY is not used here: it is for
  xai, by its shape".
- An older test asked for the opposite, that the key be "still used for the provider asked". That holds now only when
  `KOLK_PROVIDER` says so.

A key in a provider's own variable, such as `OPENROUTER_API_KEY`, is still taken at its word whatever its shape.

Thirteen deliberate breaks, all caught. The real program was tried with made-up keys and its network pointed at a closed port; the
old one was not, since it would have sent them.

Gates: two shuffled `-race` runs of cli and two of keystore, no race; `GOOS=linux` and `GOOS=windows go vet`; `make check` exit 0
(5,834 tests; sandbox overhead min 11.7 ms). No push, published tags untouched. Next: a lookup of a vendor's models can lose what a
streaming turn proved.

### A lookup of a vendor's models keeps what was learned while it ran (2026-12-22)

GitHub had nothing new. This was seen in O14.3g and left: the file that holds each vendor's models is written by lookups and by
turns, and a lookup read it once, at the start. Then it waited until no turn was streaming, asked each vendor, up to 15 seconds
each, and wrote its copy back whole. Anything written in between was gone: the model a turn had proved, one a vendor had refused by
name, and what another kolk had just been told. The test that shows it lost all of these. The first two came back with the next
answer; a second session's list came back with its next lookup.

- `provider.ReplaceVendorCatalogs` takes what a round of lookups learned and puts it into the file as it stands, and
  `provider.UpdateVendorCatalogs` does the same for a turn. Both hold a lock while they read, change and write, as the connector
  record does. Nobody holds it while waiting for a vendor.
- Whether a vendor's version changed is decided there too, against the file as it stands.
- Taking the lock costs a write and an fsync, which O8 had removed from the ordinary turn. So a turn first looks without the lock,
  and stops there when the file already says what it proved.
- A turn waits at most two seconds for another kolk to finish writing, and then leaves its note unwritten, as with any other
  failure to write it.

Left: when a vendor's program was updated since the last lookup, what a turn proved just before the lookup is forgotten with the
rest. The file does not say which version answered. The next answer records it again.

Sixteen deliberate breaks: thirteen were caught at once. The other three wrote when there was nothing to write, or took a lookup that
could not tell the version for a new version; each has a test now. Not tried on the real program: it would have asked real vendors.

Gates: two shuffled `-race` runs of cli and two of provider, no race; `GOOS=linux` and `GOOS=windows go vet`; `make check` exit 0
(5,843 tests; sandbox overhead min 6.9 ms). No push, published tags untouched. Next: subcommands that ignore what follows a complete
request, such as `/config unset theme b`.

### A complete request with more words after it does nothing (2026-12-22)

GitHub had nothing new. The note said that some subcommands ignore what follows a complete request and do only what was named.
That was not true of all of them. `kolk sessions clear` takes nothing, and `kolk sessions clear <id>` reads like clearing one
session. It deleted every session of every folder, said "all sessions deleted." and asked nothing first. Three real sessions in a
throwaway home, one named, none left. It has been so in every release from v0.1.0 to v1.3.7.

The rest did less than they were asked, or something near it: `/localia rm a b` forgot `a`, `/devices revoke a b` left `b` paired and
said nothing of it, `kolk sessions export <id> --jsn` wrote text, `kolk serve 4096` served on the usual address.

- `refuseExtra` says how many words a form takes. More than that is refused before anything is read or changed, with the words it did
  not know and how it is used. Outside a session it exits as a command typed wrong.
- The words are scrubbed before they are repeated, here and in `refuseWords`: `/key --why openrouter <key>` would have shown the key.
- The test types 28 of them and compares every saved file before and after.

Left for the owner: `kolk sessions` lists this folder's sessions and `sessions clear` deletes those of every folder, without asking.
Its help says neither. The recommendation is that it clears this folder's, and every folder's with `--all`, as the listing does.

Thirty-four deliberate breaks, every limit one too high and one too low among them. One got through, `sessions rm` refusing its own id: no test
removed a session. One does now.

The breaks run in throwaway copies of the source, and Go compiled everything again for each copy. That had put 8.8 GB into the build
cache and filled the disk halfway through this leaf. Only the outputs that name those copies were deleted, and the copies are built
with `-trimpath` now, which lets them share what did not change. The breaks that had failed for want of space were run again.

Gates: two shuffled `-race` runs of cli, no race; `GOOS=linux` and `GOOS=windows go vet`; `make check` exit 0 (5,874 tests; sandbox
overhead min 8.5 ms). No push, published tags untouched. Next: a username with a dot in it, followed by a password of digits and a
slash, is not seen in an address.

### A login in an address is seen when the username has a dot in it (2026-12-22)

GitHub had nothing new. This was left when passwords that read as a port were first seen: `https://first.last:12/34@host` is, to
anyone who parses it, the server `first.last` on port 12, with an `@` in its path. A gateway may look the same, so it was let through:
accepted as a base URL, and shown by `/config` and `/doctor`.

What follows the `@` tells them apart. In a login it is the real server; in `/v1/@cf/meta`, `/npm/pkg@1.2.3` or `/pkg@latest` it is
not one. So the `@` counts when the first name has a port and a host follows the last `@`: an IP address, `localhost`, any name with a
port, or a name with a dot that ends in a letter. A gateway with a port and a mail address in its path is refused too, and told to
write the `@` as `%40`.

- Found while writing it: an IPv6 address with a zone (`fe80::1%en0`) would have been taken for a username. It is read as an address.
- Not seen still: such a login whose real server is a bare name without a port, as in `first.last:12/34@nas`. `/pkg@latest` has
  the same shape.

Fifteen deliberate breaks, all caught; one needed a password with an `@` and a slash of its own. Two more had shown that a step
did nothing, and it was removed.

Gates: two shuffled `-race` runs of cli and two of provider, no race; `GOOS=linux` and `GOOS=windows go vet`; `make check` exit 0
(5,874 tests; sandbox overhead min 7.1 ms). No push, published tags untouched. Next: what the next release changes, written down for
the owner.

### The next release, written down (2026-12-22)

GitHub had nothing new. Fifty-six commits are not on GitHub, and the only account of them was this log, which is written for whoever
builds kolk. `CHANGELOG.md` has an Unreleased part now, for people who use it: three security fixes first, with what to do about
the first, then what is new, changed and fixed. Refactors, tests and speed that nobody would notice are left out.

The versions named come from the records of each leaf. Two statements were read again in the v1.3.7 source before they were written:
a key saved with `/key` was looked up by its provider, so only `KOLK_API_KEY` could go to the wrong one; and `/localia rm a b` read
the first name and nothing after it.

The changelog has no entry for 1.2.2 to 1.3.6, and says so now. Those were not reconstructed.

`docs/october-release-checklist.md` still called the start without a key open. A note at that place says that it was built in
`5be0f6a` and that its last step, trying the packaged program, waits for the release.

For the owner: these notes name two leaks that v1.3.7 still has, and so do the commit messages. When they are pushed, the release
should follow soon.

No code changed. Gate: `make check` exit 0 (5,874 tests; sandbox overhead min 6.7 ms). No push, published tags untouched. Next: nothing
in `make check` runs the tests outside a git checkout.

### One CI run is outside a git checkout (2026-12-22)

GitHub had nothing new. Two tests had failed wherever the source is not a git repository, and nothing would have shown it if a third
came. Running the suite a second time in `make check` would hold it, at twice the time.

CI runs the suite four times: on Ubuntu, on macOS, with the race detector, and for the budgets. The race job now moves `.git` away before
it starts. No run was added. `GIT_CEILING_DIRECTORIES`, which hides a repository from git, would not have done: kolk looks for the
`.git` folder itself.

The checkout action's own last step returns when it finds no `.git/config`; that was read in its source at the pinned commit.
`test-workflow-pins.sh` fails when the folder is not moved, when it is moved after the tests, and when more than one job moves it.

Tried in an unpacked archive of the last commit: all 45 packages with tests pass, and the race and coverage command works there on
two of them. With the fix of `cfd1898` undone, its two tests fail in the archive and pass once it is a repository.

Four deliberate breaks of the contract, all caught. Gate: `make check` exit 0 (5,874 tests; sandbox overhead min 7.8 ms). The job itself has
not run: that takes a push. Published tags untouched. Next: closing the read end of a vendor's output, the one part of S10.1's process
shutdown that `CHECKPOINTS.md` calls open.

### A turn ends when the vendor's program does (2026-12-22)

GitHub had nothing new. The leaf was "closing the read end" of a vendor's output, open in the ledger since August. For the Claude
process that stays, V34.2a had done it. For the programs that run once per turn, Codex and Copilot, nobody had.

A program's output ends when everyone who inherited it has let go. A server that a vendor's tool started may hold it for hours. `RunLines`
read to the end and then waited for the program, so the answer was complete and the turn went on. Cancelling did not end it: the signals
go to the program's group, and a process with a session of its own is not in it. With a stand-in `codex` that leaves a 25-second process
behind, `kolk -m gpt-plus` took 25.2 s before and 0.7 s after, with the same answer. Every release that runs Codex has it,
v1.2.21 to v1.3.7.

`linesChild` owns the pipes and waits for the program beside reading them. Once it has left, what may still be on its way gets half a
second, the time the bash tool gives. Only waiting counts: what the program wrote is in the pipe already, so a slow screen loses none of
it, and whoever goes on writing uses the time up. The prompt goes the same way, because `cmd.Stdin` makes `Wait` wait until all of
it is read. A program that left with 0 did its work, whatever it left running, and that is left alone.

A second defect came out of the tests: a background job that ignores the interrupt outlived a cancelled turn, because the ladder
stops when the program itself is gone. What is left of the group is killed then.

Go's `WaitDelay` would have been one line and wrong. It starts at the cancel too, and when it is over Go kills the program: half a second
where the ladder gives a vendor five to end its turn and say what it cost. `LinesProcess` has had that line since V34.2a. The Claude
session is not cancelled that way, but an MCP server and a `/localia` runner are. That is the next leaf.

Seventeen deliberate breaks. Five were not caught at first, and two only by luck: one test hung on which of two ready channels Go
picks, the other on when the garbage collector runs. All have exact tests now. A limit on bytes was removed, since breaking it changed
nothing.

Also found: `kolk -m gpt-plus "..."` asks for an OpenRouter key when none is saved, though the model needs none.

Gates: shuffled `-race -count=2` of shell, agentcli and local, two shuffled `-race` runs of cli, no race; `GOOS=linux` and `GOOS=windows go
vet`; `make check` exit 0 (5,890 tests; sandbox overhead min 6.5 ms). No push, published tags untouched. Next: `LinesProcess`.

### The vendor process that stays (2026-12-22)

GitHub had nothing new. `LinesProcess` keeps one child for many turns: the Claude session, an MCP server, a `/localia` runner. V34.2a gave it
a `WaitDelay` of half a second, so that a process outside its group could not hold it for ever. Go starts that delay at a cancel too,
and kills the child when it is over. The interrupt ladder, five seconds and then two, never got past its first half second. A child killed
that way counts as a hard exit, and a vendor's conversation is given up after one.

It runs on `linesChild` now, like the programs that run once per turn. Three things changed for people:

- A cancelled MCP server or runner has the seven seconds. The Claude session was not affected: its process is only ever closed.
- A process that crashed says so at once. While something held its output, nobody was told, and a turn waited until it was cancelled.
- Closing does not wait for a process outside the group. In the real program with a stand-in `claude`, 6.7 s before and 1.2 s after.

What had to stay is held by tests that passed before: what the process started and still has its output open gets the rest of
the five seconds, and is stopped after that. `groupAlive` tells it from a stranger. New is the other side: a command that started a server and
ended by itself has done its work, and the close that follows leaves that server alone.

Seventeen deliberate breaks. Five were not caught at first: a cancel while a line was still unread, twice; a leftover past its grace;
and output held on one of the two pipes only, twice.

Gates: shuffled `-race -count=2` of shell, agentcli and mcp, two shuffled `-race` runs of cli, no race; `GOOS=linux` and `GOOS=windows go vet`;
`make check` exit 0 (5,904 tests; sandbox overhead min 6.6 ms). No push, published tags untouched. Next: `kolk -m gpt-plus "..."` asks for an
OpenRouter key.

### A key for a server that takes none (2026-12-22)

GitHub had nothing new. The leaf was to be the one-line run on a subscription, `kolk -m gpt-plus "..."`, which asks for an OpenRouter key. It
was built and green when the site's own words, "removing that is an open decision", led to B12.13: on 2026-08-28 the owner rejected
dropping the key requirement. That part was taken out again and is a question for the owner. What makes it one worth asking: since 5be0f6a
(2026-10-27) an open session on a subscription runs its turns without the key, so the same person can type the question and cannot pass it.

What the decision does not touch stayed:

- `kolk -m desk/qwen "..."`, with `desk` a server added by `/localia add`, was refused in v1.3.4 to v1.3.7 although nothing goes to OpenRouter
  and no key is ever sent there. It answers now. An open session on such a server no longer asks for a key.
- A model of a plan nobody signed in to was refused after the session's files were made. It is refused before.
- A session on a subscription without a key named the free router as what to move to when the plan runs out. Nothing could have answered
  for it: the vendor's program would have been asked for a model it does not have. There is no such model now.

An old test caught the first way of building it: a run refused for its key may not even create the data folder. So the model is read by
`startupModel`, which opens nothing, before any key is looked for.

Eighteen deliberate breaks, all caught. They are compiled with the broken file laid over the real one (`go test -overlay`) and run in
one copy of the tree: 39 seconds instead of three and a half minutes for as many.

Gates: two shuffled `-race` runs of cli, no race; `GOOS=linux` and `GOOS=windows go vet`; `make check` exit 0 (5,931 tests; sandbox overhead
min 7.6 ms). No push, published tags untouched. Next: the rest of S10.1d2.

### The answer to another question (2026-12-22)

GitHub had nothing new. The last open part of S10.1d2 said that kolk cuts off long answers because it does not go on reading after a `result`.
Reading the code said otherwise: the Claude process stays, nothing kills it, and an answer is whole before its `result` comes. The
question worth asking was what the process writes after that, and who reads it. The next prompt does.

The vendor's published reference (code.claude.com/docs/en/agent-sdk/typescript) says what that can be. When a command Claude left running
ends, a turn is started for it, with replies, tools and a `result` like any other; a command that runs into its time limit goes on in
the background by itself, so nobody has to have asked for it. kolk read the next `result` as the next answer. In the real program with a
stand-in `claude` and three questions: question two was answered with "BACKGROUND-TESTS-FAILED", the request that names the session got the answer to
question two, and question three got the name. The transcript was saved like that, and the turn was recorded as closed while Claude
was still working on it.

The same reference has the remedy. Each prompt is sent with a `uuid`; the first reply and the `result` of the turn that answers it name
it, and a turn nobody asked for names none and says where it came from. `ownTurn` sorts by that. An answer is still shown as it comes, since
its first reply names it; only a frame that names nobody waits. A Claude too old to name prompts is read as before. What Claude said by itself
is shown before the answer under its own line, and is not part of the answer. When kolk was asking something it does not show, it is
kept for the next answer that is shown. It is lost in one case: a cancelled turn whose process had to be given up.

Not claimed: that a real Claude was seen doing this. The frames in the tests are played from the reference; a capture needs the owner's
sign-in (S10.1e).

Thirty-two deliberate breaks. Six were not caught at first and three did not build; one of those then showed a seventh missing test.

Gates: shuffled `-race -count=2` of provider and engine, two shuffled `-race` runs of cli, no race; `GOOS=linux` and `GOOS=windows go vet`; `make
check` exit 0 (5,957 tests; sandbox overhead min 6.5 ms). No push, published tags untouched. Next: the README's list of known limitations.

### Pages that still said no (2026-12-22)

GitHub had nothing new. The README's list of known limitations was to be checked for things built since. Most of it was wrong, and so were
`llms.txt` and the three comparison pages, while the capabilities page had been right all along.

| The text said | What kolk does | Since |
| --- | --- | --- |
| No MCP | tool servers over stdio, `/mcp add` | v1.3.1 |
| Subagents share one working tree | a git worktree for each one that writes | v1.3.1 |
| What `bash` changes is not tracked | `/undo` takes it back in a git repository | v1.2.2 |
| A remote device cannot send a turn | the paired page has a box for it | by v1.3.7 |
| kolk never installs Ollama | `/localia setup`, an approved pull or a chosen local model does | v1.3.5 |
| Sessions and usage are in `~/.config/kolk` | `~/.local/share/kolk` | long before |
| Effort sets how wide the agent work goes | it sets the model, tool rounds and time limits | always |

Each was tried or read in the code before a word was changed, and that changed the words. In the real program `/undo` put back a file that
`bash` had overwritten and one it had deleted, but not a deleted file that git ignores: the snapshot never holds those. The paired page sends
turns, but has no button for a permission prompt, so the old sentence was wrong in both halves. An MCP call asks, except in `full-auto`.
All of that is on the pages now.

The Ollama promise was not only stale. A check required it, so the pages could not have been put right without failing. The new checks work
the other way: `stale_denial` names the line of code that ends a denial and fails while any public text still makes it, or when that
line moves. Seven of them; twenty-eight deliberate breaks, all caught.

The comparison pages said that every claim was checked on 2026-09-03. They name now which of kolk's own entries were checked again. What they say
about the other tools was not checked. They keep the sentence about the gateway key, since it is true of the version people can install.

Gates: full `make check` exit 0 (5,957 tests; sandbox overhead min 6.9 ms). No Go code changed. No push, published tags untouched. Next: say in the session that
`/undo` leaves files git ignores.

### The copy nobody kept (2026-12-22)

GitHub had nothing new. The leaf was to be one sentence: `/undo` does not bring back what a command did to a file git ignores. Reading the
code for the right place to say it, `Record` turned out to return at once when the snapshot store is in use, since "the turn's opening snapshot
already contains every path". It contains every path git adds. An ignored file is not one of them, so nothing at all was kept of it.

In the real program, in a git repository with `.env` ignored, the model changed `.env` with kolk's own `write_file`:

| | `/undo` says | `.env` |
| --- | --- | --- |
| before | undid the last turn: 4 messages, no file changes | changed, the original gone |
| after | undid the last turn: 4 messages, 1 file(s) restored: .env | original |

Plan 32 promises this in its section on secrets ("`/undo` needs their exact bytes, so the store keeps them") and rules it out in the section before
it, where `Record` is a no-op. The plan is amended. The same held for a file in a nested repository and for one git tracks against its own rules.

The snapshot is asked whether it holds the path, not git whether it ignores it: a turn can edit `.gitignore` first. The copies go back before the
snapshot does, so for everything the snapshot knows, it has the last word.

Three more defects were in the way:

- A refused `/undo` tells the person to remove the link and run it again. The second run failed with "missing backup", because each copy was
  deleted as soon as it was used. They are deleted when the whole turn is back.
- `shell.RealPath` resolved a file that exists and left one that does not. In a project reached through a link, a file kolk edited and a
  command then deleted had two names, and `/undo` refused it.
- A file kolk created was removed by its path alone. With a folder above it replaced by a link, that removed the file of the same name elsewhere.

And one is next: `/changes` and `/diff` read only the copies, so in a git repository they have said "no file changes recorded this session" since
v1.2.2. Their tests all ran in a folder without git.

Twenty-eight deliberate breaks, all caught; one after a better test.

The first run of the gates found a data race in cli, in a test this leaf does not touch: `TestALoginRunsInsideTheSessionOnItsOwnTerminal` reads its
screen while the session still paints on it. A thousand runs did not show it again; a copy of the test that reads for as long as the frame timer can
fire shows it every time, and not with the locked screen the test has now. All gates were run again.

Gates: shuffled `-race -count=2` of checkpoint, engine, shell and tools, two shuffled `-race` runs of cli, no race; `GOOS=linux` and `GOOS=windows go vet`;
`make check` exit 0 (5,971 tests; sandbox overhead min 7.3 ms). No push, published tags untouched. Next: `/changes` and `/diff` in a git repository.

### Two commands that said nothing had changed (2026-12-22)

GitHub had nothing new. Since v1.2.2 a turn in a git repository is known from a snapshot of the whole tree, and kolk's own edits are no longer copied
first. `/changes` and `/diff` went on reading the copies. In the real program, after a turn that edited one file and made another:

| | `/changes` | `/diff` |
| --- | --- | --- |
| before | no file changes recorded this session | no file changes recorded this session |
| after | turn 1 edited clé.txt, turn 1 created made.txt | both files, as diffs |

Plan 32 says that the snapshots stand behind both commands, so there was nothing to decide. Their tests used folders without git; the new ones use a
repository.

A snapshot knows what changed and not who changed it. A turn lasts until the next one starts, so an edit the person makes while reading the answer is in
the list. Both commands say so in one line.

The names were the surprise. git writes a name that is not plain ASCII in quotes with its bytes spelled out, and kolk read them line by line:

- `/undo task 1` looked for a file called `"cl\303\251.txt"`, found none, took that for a file the subagent had made, and reported it as restored.
  `clé.txt` stayed as the subagent had left it. In v1.2.16 to v1.3.7.
- `/undo` did restore such a file, and then could not give it its permissions back: a private file could be read by everyone.
- A file that a subagent moved, once another had started, was listed by its new name alone, so the old one did not come back.

Names are read zero-terminated now, with what git says on the side kept apart. They are printed with control characters spelled out, since a name can hold
an escape sequence.

49 deliberate breaks: 48 caught, five of them after a better test, and one that changes nothing (abbreviated object names).

Gates: shuffled `-race -count=2` of checkpoint, engine, shell and tools, two shuffled `-race` runs of cli, no race; `GOOS=linux` and `GOOS=windows go vet`;
`make check` exit 0 (5,996 tests; sandbox overhead min 19.7 ms). No push, published tags untouched.

Next, and more serious than this one: `/undo` puts the whole tree back to where the turn began. In the trial above `mine.txt` was changed by hand after the
turn had ended; `/undo` wrote the old text over it, kept no copy, and listed it as restored.

### An undo that took the person's work with it (2026-12-22)

GitHub had nothing new. The trial of the leaf before, in the real program: a command changes `clé.txt` and makes `made.txt`; then `mine.txt` and `made.txt`
are changed by hand; then `/undo`.

| | mine.txt | made.txt | what it says |
| --- | --- | --- | --- |
| before | the old text | deleted | 3 files restored, `mine.txt` among them |
| after | the person's text | the person's text | 1 file restored, `made.txt` left as it is: changed after the turn |

Plan 32 has the sentence that decides it: "kolk changed my files, kolk can put them back". What was missing was the moment a turn ends. kolk knew where one
began and compared that with the tree as it was at the `/undo`, a minute or a week later.

- `RunTurn` says when the work is done, before it names the session or asks which model to go on with. Both can take long, and the answer is on the screen.
- A turn that waited for a limit has two stretches. What the person did in between is theirs.
- A cancelled turn has an end too, so that snapshot does not use the turn's own context. It has 20 seconds.
- `git reset --hard` cannot leave a file out. The files concerned are written from a temporary index, after what the turn made has been removed. Nothing is
  written or removed through a link, and a folder with something in it is not cleared away.
- A turn can take a rule out of `.gitignore`. What git then sees for the first time looks like something the turn made; the rules of the turn's beginning are
  asked before anything is removed.
- When kolk was killed in the turn, or the session comes from an older version, there is no end to go by. Guessing would be the old bug again, so `/undo`
  names the files, touches nothing, and says that `/undo all` puts everything back.

68 deliberate breaks, all caught. 14 got through at first: twelve needed a better test, and two were conditions that did nothing and are gone.

The second snapshot costs 55 ms per turn with 5,000 files and 110 to 135 ms with 30,000. Measured on the way: the first snapshot of 30,000 files that are not
in the repository yet takes 20 seconds on this Mac, before the first answer. That is not new, and is written down here.

Gates: shuffled `-race -count=2` of checkpoint, engine, session and dash, two shuffled `-race` runs of cli, no race; `GOOS=linux` and `GOOS=windows go vet`;
`make check` exit 0 (6,059 tests; sandbox overhead min 18.7 ms). No push, published tags untouched. Next: `/changes` and `/diff` without what the person changed
between turns.

## 2026-12-22 — two red CI jobs that were not about the code

The push of `836d5b2` was green on macOS and in one Linux job, and red in two others that run the same tests. The log of the first said only `--- FAIL:
TestRound4SecondTurnOnTheSameProcessIsNotClosedByTheFirst (0.00s)`: `scripts/test.sh` leaves out what the test said, and the full log was gone with the machine. The test
did not fail again in some 10,000 repetitions on a Linux machine, nor in 24 runs of its whole package.

0.00 seconds means that the stand-in program never ran. The likely reason is known for Go on Linux: a file cannot be run while anybody has it open for writing, and a child
has all the open files of its parent from the moment it exists until it becomes the other program. A trial of its own, sixteen at once writing a script and running it:

| written | starts | "text file busy" |
| --- | --- | --- |
| with `os.WriteFile` | 41,734 | 1,060 |
| with `syscall.ForkLock` held for reading | 40,740 | 0 |

That it was this in CI is a conclusion and not something the log shows. The tests have run in parallel since October, which is what makes it possible.

- `exectest.Write` is the one way for a test to write a program. The rule in `internal/arch` found a place that the search by hand had missed.
- The other job said it plainly: `build: signal: killed` after 30.04 s. The limit was for the program under test and covered `go build` as well.
- `scripts/test.sh` prints up to 30 lines of what each failed test said, with subtests under their own names.

Breaks tried: `exectest` without the lock (40 failures in five runs), and an `os.WriteFile` of a program put into another package (the rule names the line).

Gates, on Linux: `-race` of everything outside a git checkout, no race; `GOOS=windows` and `GOOS=darwin go vet`; `make check` exit 0 (6,058 tests; sandbox overhead min
7.2 ms). Published tags untouched. Next: `/changes` and `/diff` without what the person changed between turns.

## 2026-12-22 — what the person did between turns is not the session's

A turn has an end since `836d5b2`, so the lists no longer have to say that they include what somebody else did. The trial in the real program: a command changes `clé.txt` and
makes `made.txt`; then `mine.txt` and `made.txt` are changed by hand; then a turn that only talks.

| | `/changes` | `/diff` |
| --- | --- | --- |
| before | `clé.txt`, `made.txt` and `mine.txt`, all in turn 1 | all three, and a line that somebody else's changes are included |
| after | `clé.txt`, `made.txt` | both; `made.txt — new file; also changed by you or another program` |

- The snapshots of all turns stand in one row, and every part between two of them belongs to a turn or to nobody. It is still one git process however long the session is.
- `/diff` starts at what the first turn that touched the file found, not at the start of the session: what the person had written in it by then is theirs.
- It ends at the file as it is now, not as the last turn left it. The question is whether to keep it, and that is about the file on the disk. Where both changed it, it says so.
- A file is compared with the tree only when it changed after the last snapshot, all files of one turn at once. For the others the snapshots already know.
- For a file git ignores there is only the copy of each turn. A command of a later turn can have changed it unseen, so there it says "something other than kolk's own edits".
- A turn that takes `*.cfg` out of `.gitignore` used to be listed as the maker of every `.cfg` that was already there. `/undo` knew better since the leaf before; the lists do now.
- kolk killed in a turn, a session from an older version, or an end that could not be saved: the list has everything up to the next snapshot and names the turn.

60 deliberate breaks. Four got through: three needed a test, and one line did nothing. Seven did not build and were written again; two of those got through and have a test now.

Gates, on Linux: two shuffled `-race` runs of checkpoint, cli, engine, session and dash, no race; `GOOS=windows` and `GOOS=darwin go vet`; `make check` exit 0 (6,081 tests;
sandbox overhead min 2.6 ms). Published tags untouched. Next: the turn's half of a file that both changed, which is a merge.

## 2026-12-22 — taking the turn's part out of a file that both changed

GitHub had nothing new, and `main` is still red there until the fix of the tests is pushed. The trial in the real program: a command changes the second line of `notes.txt` and the
only line of `kept.txt`; then the last line of `notes.txt` and the same line of `kept.txt` are changed by hand; then `/undo`.

| | notes.txt | kept.txt |
| --- | --- | --- |
| before | left with both changes in it | left as it is |
| after | the second line is back, the line by hand is still there | left as it is: "changed after the turn, in the same place" |

- `git merge-file` with the file as it is, the file as the turn left it and the file as the turn found it. It is what `git revert` does for one file.
- git takes changes in neighbouring lines for one place. That is the careful answer, and the file is named.
- A turn that waited for a limit did two things. The last is taken out first, and what was changed by hand in between stays.
- Each file is read, merged and written in one go, after everything else is back. The first version merged all files first; with many of them, a change saved in the meantime would have
  been written over.
- An undo that could not write one of the files can be run again. A file that is done already is seen to be, and is not written twice.
- A copy, of a file git ignores or outside a repository, keeps only what was there before the turn, so there is nothing to merge from. Those files stay whole, as before.

48 deliberate breaks. Three got through until a test was added: versions that are not text before or after the turn, and the list of an undo that stopped half-way. One line did nothing.

The binary: `make budgets` runs on Linux in CI and has run on the Mac here, where the program is smaller. On Linux it was 11,534,498 bytes, 162 more than the 11 MiB the README promises.
Since v1.3.7 it grew by some 300 KB, of which 65 KB are the snapshots. `slices.SortFunc` is compiled for each type it sorts; the one place where kolk did that for a type of its own now uses
`sort.Slice` like the 49 others, which is 20 KB less. That leaves 20 KB under the promise.

Gates, on Linux: two shuffled `-race` runs of checkpoint, cli, engine, session and dash, no race; `GOOS=windows` and `GOOS=darwin go vet`; `make check` exit 0 (6,115 tests;
sandbox overhead min 2.7 ms). Published tags untouched. Next: `/undo task <n>` gives git a file's name as a pattern, so for `[id].tsx` it can restore another file.

## 2026-12-22 — /undo task takes back only what the subagent did

GitHub had nothing new. The leaf was a file name that git reads as a pattern. The first trial, in a repository made for it, said that the note was wrong: `git checkout <commit> -- '[id].tsx'` leaves
`i.tsx` alone, with git 2.48.1 on macOS and 2.39.5 on Linux. git stops looking once it has seen the exact name, so only a file that comes before it is hit.

| asked for | also put back | itself |
| --- | --- | --- |
| `[id].tsx` | nothing | yes |
| `[ID].tsx` | `I.tsx` | yes |
| `[2024].md` | `2.md` | yes |
| `a*c.txt` | `a c.txt` | yes |
| `:x.txt` | `x.txt` | no, and it was said to be |

Beside what `/undo` does, `/undo task` had more missing, and the worst of it had nothing to do with names. A subagent takes `.env` out of `.gitignore`; the snapshot did not hold `.env`, so it
counted as made by the subagent, and `/undo task` deleted it. The old command, in a test: "took back subagent 1 (one), 3 file(s) restored: .env, .gitignore, [A].txt", and `.env` was gone. There
was no copy. In v1.2.16 to v1.3.7.

- It uses the same restore as `/undo` now: names on standard input, nothing through a link, folders the subagent made go with it.
- What the ignore rules of that moment covered was there before, and stays. Only files the subagent seems to have made are asked about: one the snapshot holds comes back, ignored or not.
- A repository, and what has something else in its place, are left and named. They stopped the undo half-way before.
- A file that is as it was before already is not said to be restored. If that is all of them, it says so.
- When it stops, it says what is back by then, to the person and to the model, and can be run again.

28 deliberate breaks. A nested `.gitignore`, the way through a link, a repository that was removed, and telling the model about files that were only kept got through until a test was added or repaired. One
new test failed for a reason of its own at first, and the thirteen breaks it had seemed to catch were run again.

Gates, on Linux: two shuffled `-race` runs of checkpoint, cli, engine and session, no race; `GOOS=windows` and `GOOS=darwin go vet`; `make check` exit 0 (6,128 tests; 11,514,018 bytes; sandbox
overhead min 2.8 ms). Published tags untouched. Next: after an `/undo` that kept files, `/undo all` acts on the turn before it.

## 2026-12-22 — an undo is for one turn, in both halves

GitHub had nothing new. The leaf was `/undo all` after an `/undo` that left files: it took back the turn before. Reading why, the files half of an undo looked for the last turn with a record,
and the conversation half for the last message. Six sequences in the real program; the first turn writes `one.txt`, the second changes `kept.txt`:

| what was typed | `one.txt` before | after |
| --- | --- | --- |
| `/undo` that left `kept.txt`, `/undo all` | gone, and both turns out of the conversation | there, and the first turn too |
| `/rewind`, `/undo` | gone, the conversation still has its turn | there |
| `/rewind`, `/rewind`, `/undo` | gone, as asked | the same |
| no repository: one turn, a question, `/undo` | gone, only the question out of the conversation | there |
| repository: one turn, a question, `/undo` | there | the same |
| `/rewind` that left `kept.txt`, `/undo all` | gone | there |

The second is what `/rewind` itself says to do. The fourth needs nothing unusual: ask something after an edit, in a folder without git, and take the question back.

- The store lists the turns the conversation still has. `/undo` is for the last of them, whose files can be back already, or never were.
- What an undo left is kept until the next turn starts, with the copies it needs. `/undo all` puts that back and takes no messages. The answer of the first undo says so now.
- After two undos, "where the turn began" is where the earlier one did: the later one began with what the earlier had done, and going back there would bring it again.
- The subagents of a turn that was taken back are taken back. `/undo task` could write over what had been changed since.
- A session from an earlier version has no such list; its records are used, as before, until it has.

47 deliberate breaks; ten got through until a test was added. One line that looked redundant was not: without it `/rewind`, `/undo`, `/undo all` forgets where the turn began.

The Linux binary went up by one step of 16 KB, to 11,530,402 bytes. That is 3,934 under the 11 MiB of the README, so the next leaf is to give bytes back.

Gates, on Linux: two shuffled `-race` runs of checkpoint, cli, engine and session, no race; `GOOS=windows` and `GOOS=darwin go vet`; `make check` exit 0 (6,185 tests; sandbox overhead min 2.7 ms).
Published tags untouched.

## 2026-12-22 — 240 KB back, and the size of every binary

GitHub had nothing new. The Linux binary had 3,934 bytes left under the 11 MiB of the README, so this came before anything else.

What is in it, by symbol, in KB: the runtime 725, function tables 701, kolk's own packages some 2,000, `net/http` 430, TLS and its cryptography some 800, `slices` 109, and `regexp` with its parser 92 before the
Unicode tables that only it used. Nothing in the standard library needs `regexp` here. kolk had six patterns: two spellings of a Claude model's id, a slash command's name, a graphics card's
name, an endpoint's name, and the release number of a Jetson.

| binary | v1.3.7 | before this | now | left under 11 MiB |
| --- | --- | --- | --- | --- |
| darwin/amd64 | 11,384,256 | **11,738,928** | 11,490,992 | 43,344 |
| darwin/arm64 | 10,444,946 | 10,765,234 | 10,511,250 | 1,023,086 |
| linux/amd64 | 11,174,050 | 11,530,402 | 11,284,642 | 249,694 |
| linux/arm64 | 10,223,778 | 10,551,458 | 10,289,314 | 1,245,022 |

The bold one is 204,592 bytes over the promise. The gate built for the machine it ran on, Linux in CI and an Apple Mac here, and the largest is an Intel Mac's. It now builds all that
`.goreleaser.yaml` names. Run on the code before this, it fails for that one and no other.

- The tests keep the patterns and compare the plain code with them, over every text of a few pieces: letters, digits, signs, a line break, an Arabic digit, a broken byte.
- An architecture rule refuses `regexp`, `text/template` and `html/template` outside tests.
- `kolk help` takes 2.65 ms instead of 2.77 ms, the median of 400 runs in turn.
- Leaving HTTP/2 out would give another 540 KB. That changes how kolk talks to providers, so it was measured and not done.

24 deliberate breaks; an id without its prefix got through until a case was added.

Gates, on Linux: two shuffled `-race` runs of local, cli, agentcli and arch, no race; `GOOS=windows` and `GOOS=darwin go vet`; `make check` exit 0 (6,189 tests; sandbox overhead min 3.0 ms).
Published tags untouched. Next: `/undo task` adds a message to the conversation, and the `/undo` after it seems to take out that message alone.

## 2026-12-23 — An `/undo` after `/undo task`, and a worktree nobody works in

GitHub had nothing new. The leaf was one that had been read and not run: `/undo task <n>` tells the model what went back, in a message in the person's name, and `/undo` looks for the last message of
the person.

Two turns of two subagents each, in the built program, before and after:

| typed after the two turns | files | conversation before | conversation now |
| --- | --- | --- | --- |
| `/undo task 3`, `/undo` | first turn's | both turns | the first turn |
| `/undo task 1`, `/undo task 3`, `/undo` | first turn's, less subagent 1's | both turns, note about 1 | the first turn, note about 1 |
| `/undo task 1`, `/undo task 4`, `/undo` twice | none | both turns | empty |
| `/undo`, `/undo task 2`, `/undo` | none | the first turn | empty |

- `TellUndoneTask` writes the note and `undoneTask` reads its number again, with the words 1.2.16 to 1.3.7 used, because saved sessions hold them. A person's message that quotes it is a turn.
- Which notes go is asked before the undo: those about subagents that worked in the turn it takes (`Store.LastTurnTasks`). The others are still true.
- Compaction kept one turn fewer than it said when there was a note, and a session was named a turn early.
- Claude's delta watermark was a number of messages. After an undo, a note and a new question the conversation was as long as before, so Claude was sent the question alone, and heard of neither the undo nor
  the subagent. It compares what it sent now. The system prompt is left out: it changes with the mode. Written on 2026-10-29, so no release has it.

31 deliberate breaks. A message with all of the note but its first words was read as one, until a case was added. One break changes nothing: a shorter conversation is sent whole either way.

Gates, on Linux: two shuffled `-race` runs of engine, checkpoint, cli and agentcli, no race; `GOOS=windows` and `GOOS=darwin go vet`; `make check` exit 0 (6,211 tests; sandbox overhead min 5.4 ms).

**What the built program showed.** With the default settings `/undo task` answered "subagent 3 (make two-a) changed no files", for a subagent that had just made one. A trace of the snapshots: the file was in
the person's tree before the subagent's work was brought over from its own. The engine hands the worktree to the tools as `Options.Root`, but a relative path is made absolute from the folder kolk was started in,
and `bash` runs there too. The tests of isolation use a stand-in and never look at where a file lands. So, for every model that works through kolk's own tools, since v1.3.1:

- writers that are said to have a tree each change the person's tree, at the same time;
- `/undo task` finds nothing to take back, or takes back what happened to land in between;
- no copy is kept before an ignored file is changed, because the write is taken for one in another tree.

The vendors' own programs are started in their tree and are not affected. This is the next leaf. The checks above were made with `/config set isolation shared`, which is not affected either.

Also seen: `/undo` lists a file that `/undo task` had removed already among those it restored.

## 2026-12-23: a subagent works in the tree it is given

`Options.Root` was the only thing kolk's own tools knew of a subagent's worktree, and it is only the line a path may not cross. A stand-in model that plans two writing subagents, in the built program:

| permission, start | before | now |
| --- | --- | --- |
| `full-auto` | both files in the person's tree before anything was brought over; `/undo task 1`: "changed no files" | each in its own tree; `/undo task 1` takes its file back |
| `full-auto`, from `sub/` | the same, in `sub/` | the same as above, in `sub/` |
| `auto-approve` | no files: "writing /…/work/one-a.txt was not allowed" | as `full-auto` |
| `auto-approve`, `isolation shared` | works | works |
| `full-auto`, `deny write(one-a*)` | not run | `one-a.txt` refused, `one-b.txt` written |
| `full-auto`, `bash`, with and without the sandbox | not run | each command runs in its own tree |

- `tools.Options` has `Dir`, where a relative path and a command start, and `Project`, the tree that `Root` is a copy of. Both are empty for the main session, which works as before.
- A model that names a file by its full path in the project means its own version of it, so the path is led into the worktree. Without that, `full-auto` would still write in the person's tree and `auto-approve` would refuse.
- The guard, the rules and the preview use the name in the project. A test found that a rule for `sub/*` did not hold: with the old code the file was not in the project at all by its shown name. Another found the name shown as
  `../../002/new.txt` when the folder of the worktrees is reached through a link. Place, shown name and judged name come from one function now, `Options.locate`.
- The sandbox let a command write in the person's tree only. A subagent with its own tree gets a copy of the policy with that tree as its root.
- kolk started in a folder of the project: a subagent starts in the same folder, in either tree, and is told so. The folder is made when git ignores it. A vendor's own program starts at the top of its tree, as before, and is told that.
- Plan 36 promised that the briefing says ignored files are missing. It did not; it does now, and says that changes to them are not brought over.

37 deliberate breaks. Three passed at first: a path outside both trees, moved by mistake, came back to the same place because the test's two folders were neighbours, and nothing looked at the hook after a write. All are caught now.

Gates, on Linux: two shuffled `-race` runs of tools, engine, cli and shell, no race; `GOOS=windows` and `GOOS=darwin go vet`; `make check` exit 0 (6,239 tests; sandbox overhead min 3.2 ms; Intel Mac binary 31,008 bytes under the 11 MiB).

**Not done.** What a subagent does to a file git ignores in its own tree goes with the tree. Before this change such a write reached the person's tree by accident. The subagent is told, the person is not: next leaf, before a release. A
command that names the person's tree by its full path still reaches it, unless the sandbox is on.

## 2026-12-23: nothing a subagent did in its own tree is lost without a word

The leaf was to name the files git ignores. The code that brings the work over compared the tree with its `HEAD`, so other work could be lost too. Two writing subagents of a stand-in model, in the program as built before this leaf and after it. In v1.3.1 to v1.3.7 the same code brought over the work of the vendors' programs, which is read and not run here: a real one costs the owner's plan.

| what each did | before | now |
| --- | --- | --- |
| committed its file | nothing arrived; "2 completed" | the file arrives, not committed; "its commit is not in your history" |
| committed on a branch | nothing arrived; the branch stayed | the file arrives; the branch stays |
| committed one file, left another | the second arrived | both arrive |
| a file, and `git init` in a folder | nothing arrived, tree removed; "did not land: git add: …" | the file arrives; the tree stays and is named |
| a file, and a repository with a commit | the file, and an empty folder | the file arrives; the tree stays and is named |
| a file, `.env` and `*.cfg`, both ignored | the file; no word of the rest | the file; ".env, one-a.cfg" are named |

- A task's tree notes where it started as `refs/worktree/kolk/seed`. Git keeps refs under `refs/worktree` to one worktree, so two trees do not share it and the project gets no ref. A tree that a pause kept from an earlier version is marked when it is resumed.
- The temporary index begins as that commit. It began empty, and `git add -A` then leaves out tracked files that an ignore rule covers: they were missing from every subagent's tree.
- Folders git takes for repositories are left out of the patch, by their exact name, and so is what was put in a submodule. The tree stays then. To bring such a repository over as it is would be better; not built.
- A tree without its mark is not read: a task that replaced the repository in it would be compared with itself. It stays, and the refusal says where.
- The note is added to the subagent's result, so the answer that is made of the results can say it, and printed for the person. Files come before folders, five names and a count.
- A project with repositories inside it that are not submodules: the tree is made without them. One without a commit had stopped the tree from being made, and all writers took turns.

Starting a tree takes about 220 ms instead of 170, and bringing it over 80 instead of 50, with 5,000 tracked and 20,000 ignored files.

34 deliberate breaks. Three passed until a case was added: a folder with the name of a pattern, a file the task has git track no longer, a project with nothing uncommitted. One has no effect: it takes files for submodules, and a file has nothing inside.

Gates, on Linux: two shuffled `-race` runs of shell, engine and tools, no race; `GOOS=windows` and `GOOS=darwin go vet`; `make check` exit 0 (6,272 tests; sandbox overhead min 2.4 ms). An Intel Mac's binary has 18,608 bytes left.

**Read, not run:** the commit that seeds a tree follows the person's `commit.gpgsign`, so it may ask for a passphrase that nobody can type; the writers would take turns then.

## 2026-12-23: 50 KB back

An Intel Mac's binary had 18,608 bytes left under the 11 MiB of the README. What some parts weigh there, each taken out of a throwaway copy:

| part | used for | bytes |
| --- | --- | --- |
| the scanner of `fmt` | four `Sscanf` calls that read a saga file | 54,336 |
| gzip writer | recovery points | 46,256 |
| `flag` | `kolk serve` | 25,760 |
| `text/tabwriter` | two lists | 12,560 |

The linker keeps no exported method by mistake, and the copies of the sort functions are the standard library's own. The scanner went. The gzip writer stays: recovery points can be large, and a compressor of our own would be
the wrong thing to have in the file that brings a session back. `flag` and `tabwriter` are the next 38 KB if they are needed.

`numbersIn` was compared with `Sscanf` itself. The comparison showed that `Sscanf` wants the spaces: a file edited to `Chapter 4/20` or `$1/$50` kept the old number of chapters and the limit of $5, without a word. Those are read now.
A line made of signs only took half a second at 64 KB, because every length of it was tried; a number is looked for in 64 characters now, and a test counts the tries.

14 deliberate breaks. Two passed at first: no end to a number, and a number that is too large; one did not build and was rewritten. All are caught now.

Gates, on Linux: two shuffled `-race` runs of saga and arch, no race; `GOOS=windows` and `GOOS=darwin go vet`; `make check` exit 0 (6,275 tests; sandbox overhead min 6.4 ms; Intel Mac 68,848 bytes left, Linux 274,270).

## 2026-12-23: git settings that are not for kolk

The leaf was a passphrase: the commit that starts a subagent's tree follows `commit.gpgSign`. Trying the isolator under 28 git configurations found worse. What each did, before:

| the person has | a subagent's work | the snapshot of a turn |
| --- | --- | --- |
| `commit.gpgSign`, and no signature to be had | the shared tree, when something was not committed | none, so `/undo` said "no file changes" |
| `diff.noprefix` | a change to `sub/same.txt` was made to `same.txt`; new files landed one folder up; otherwise refused | right |
| a `textconv` | a new file held its converted text; an edit was refused, or lost when the converted text was the same | right |
| `core.safecrlf`, and `eol=crlf` | the shared tree | none |
| a hook that fails | the shared tree | none, when the hook is for every repository |
| a hook that writes a file | the file arrived as the task's work | it wrote into the project |

The first three rows were repeated with v1.3.7, whose isolator and snapshots do the same. There only the vendors' own programs worked in a tree of their own; that part was run with stand-ins and not with a real vendor.

`git diff` is made for reading, and follows the settings for that. `git diff-index` is the command for programs and follows none of these; it is told to find moves, because that is what `git diff` did, and a file that the person changed while the task moved it
keeps their change. For the rest, `shell.OwnGitSettings` goes with each call for a tree and is written into the store of the snapshots.

A choice to know of: `post-checkout` does not run in a subagent's tree any more. Some people prepare a worktree with it. Against that stood that a failing one cost the task its tree, that its files landed as work, and that kolk would run, outside the sandbox, a hook that a model
could have written. It can be taken back in one line.

`RepoState`, which asks for the branch and the number of changes, ran `git status`, which refreshes the person's index and holds its lock. It asks without that now.

Seen and left: with `core.autocrlf=true` what lands has CRLF, which is what that setting asks for.

15 deliberate breaks, all caught. The built program was run with six kinds of `~/.gitconfig`: before, both subagents' changes went into the wrong files with "2 completed", and after a failed signature `/undo` left four files as they were; now all land in place, and all come back.

Gates, on Linux: two shuffled `-race` runs of shell, checkpoint and engine, no race; `GOOS=windows` and `GOOS=darwin go vet`; `make check` exit 0 (6,305 tests; sandbox overhead min 2.5 ms; Intel Mac 64,720 bytes left, Linux 274,270).

## 2026-12-23: kolk started from a git hook

Git tells a hook or an alias which repository it is in, and which index the commit has, through the environment. kolk gave its whole environment to every child. A `git commit` in a small project, with a hook that asks kolk something, `a.txt` staged and `secret.txt` never added:

| hook | 1.3.7 | now |
| --- | --- | --- |
| `pre-commit` | everything is staged; the commit fails: "invalid object ... for 'secret.txt'" | the commit has `a.txt` |
| `prepare-commit-msg` | the commit has `a.txt`; `secret.txt` stays staged; `git diff --cached` told kolk of all three files | `a.txt` alone, in all of these |
| the same, with subagents, in a worktree | a commit of kolk's on the person's branch, with `secret.txt` in it; the person's own commit fails: "cannot lock ref 'HEAD'" | the commit has `a.txt` |

`commit --all` and a commit of one file were tried as well, with the same outcome for the index. The failed commit comes from where the snapshot puts what it holds: the names went into the person's index and the content into kolk's store.

What decides is where a child works, and not who starts it, so nothing has to be passed along and nothing can be forgotten: the same rule that git has for a submodule. The commands of the main agent work in the person's repository and keep the variables. They have to: with `commit --all` the
index of the commit is another file, and a message written from the usual one would be about nothing. A subagent's tree is another repository in this sense, for kolk's own tools and for the vendors' programs alike.

The list of variables is git's own (`git rev-parse --local-env-vars`), and a test compares the two, so that one that a later git adds is noticed.

16 deliberate breaks. Three passed at first, because the tests did not start in the project, or not in a worktree. All are caught now.

Tried and left for the next leaf: in a sparse checkout `git add` refuses a file outside of the cone, so a subagent that wrote one is reported as not landed, with its tree kept and named.

Gates, on Linux: two shuffled `-race` runs of shell, checkpoint, engine and agentcli, no race; `GOOS=windows` and `GOOS=darwin go vet`; `make check` exit 0 (6,325 tests; sandbox overhead min 2.9 ms; Intel Mac 60,512 bytes left, Linux 266,078).

## 2026-12-23: subagents in a sparse checkout

A project with `sub` checked out, and `far/f.txt` tracked and not on disk. What a subagent did, and what the person got:

| the subagent | 1.3.7 | since `01c1381` | now |
| --- | --- | --- | --- |
| anything | the shared tree, with a reason | a tree of its own | a tree of its own |
| writes `far/new.txt` | | all its work refused, the tree kept and named | it lands |
| writes `far/f.txt` | | **lost, and reported as completed** | refused, kept in a patch, `far/f.txt` named |
| works where the person changed `far/f.txt` | | a tree without the person's change | the shared tree, with a reason |

`01c1381` is from the same day and was not released. It made the index of a tree begin with the commit it started from; that is what made trees possible here, and `git add` then passes over a file outside of what is checked out without a word.

The way out that the last entry named, `git add --sparse`, would have been worse by itself: an index that is read from a commit does not know which files were left out, so all of those count as deleted. The tree's own index knows. What it has as left out, and what is not on disk, is marked in kolk's index first. What is not on disk for
another reason was deleted by somebody, and that lands as before.

A change to a file that the person does not have on disk could be brought over by writing the file first. It is not: a deletion of such a file would not be seen by git afterwards, so the two would need different answers. The patch is kept and the refusal has git's own words.

Who has no sparse checkout pays one `git config` for it at each tree. `--sparse` came with git 2.34; an older git has the shared tree in a sparse checkout, as 1.3.7 did. That was read in git's release notes from memory and not run.

Ten deliberate breaks; one passed until a test asked for it. The built program, with two subagents: before, "2 completed" and nothing in `far`; now both files land, or both are refused by name.

Gates, on Linux: two shuffled `-race` runs of shell and engine, no race; `GOOS=windows` and `GOOS=darwin go vet`; `make check` exit 0 (6,387 tests; sandbox overhead min 3.1 ms; Intel Mac 56,400 bytes left, Linux 266,078).

## 2026-12-23: an undo names only what it put back

Two subagents change a file each. The built program, before and after:

| typed | before | now |
| --- | --- | --- |
| `/undo task 1`, `/undo` | 3 files restored, one of them the first task's | 2 files, the second task's |
| both tasks taken back, `/undo` | 2 files restored | no file changes |
| `/undo task 1`, `/rewind` | 3 files | 2 files |
| one file put back by hand, `/undo` | 4 files | 3 files |

The files themselves were right each time. Inside a repository this came with `836d5b2`, not released, whose test asked for it: a file "is back", whoever did that. `/undo task` has never listed such a file, and `/undo all` did not either, so the four commands had two answers. Now they have one.

Outside a repository, and for the files a snapshot does not hold, 1.3.7 has it too, tried on its source. There the copy was also written over the file that was right already. When the person had put a link there, to a file with the same text, kolk refused to write through it and the undo stopped, for every file after it in line. Nothing is written
to such a file now.

"As it was" is the text and the permissions. With the text alone, a `.env` that went from 0600 to 0644 would have stayed readable by everyone, and no test would have said so: that is one of the breaks. A copy from a version that did not note permissions is compared by its text.

My first run of the built program showed no difference, because the script that types for me had opened a menu and prints each line only once. It was put right and run again; the table is from that run.

Found on the way: after a turn that changed nothing, such as a question, `/rewind` says "nothing to rewind." and has moved past that turn. Typed again, it takes back the files of the turn before.

Ten deliberate breaks, one passing until a test asked for it. Gates, on Linux: two shuffled `-race` runs of checkpoint and engine, no race; `GOOS=windows` and `GOOS=darwin go vet`; `make check` exit 0 (6,431 tests; sandbox overhead min 2.6 ms; Intel Mac 60,496 bytes left, Linux 266,078).

## 2026-12-23: `/rewind` after a question

Edits, then a question, then `/rewind`, in the built program and in a repository:

| typed | before | now |
| --- | --- | --- |
| `/rewind` | nothing to rewind. | the four files are back |
| `/rewind` again | the four files are back | nothing to rewind. |
| `/undo all` after the first | the question goes | the question goes, and the files stay back |

Whoever read "nothing to rewind." had no reason to type it again. Outside a repository a question leaves nothing on record, so the same command went to the edits at once. The comment above the function had always said that: the last turn "that has any" changes. The source of 1.3.7 does the same as "before".

A turn is passed over when it is certain that it changed nothing: it has a known end, no file of it was copied, and the snapshots at the start and the end of each time it ran are alike. What the person changed while it waited does not count. If git cannot say, the turn is not passed over.

The question's snapshot has the edits in it. Left on record, an `/undo all` for the question would have put the whole tree back to it, with the edits that had just been taken out. So the snapshots after a turn go with it. A rewind that is refused drops nothing.

The note under the list said "/undo takes the turn out of it too", which is not so when a question came after: the next `/undo` is for the question. It says now how many turns there are after the edits. That was untrue for a second `/rewind` in a row as well.

`/rewind all` follows the same rule: it puts everything back to where the edits began, the person's own changes since then too. That is what "all" says, and what it did outside a repository.

The stand-in model of my first trial edited files after "hello there" as well, so that run showed nothing; the table is from the next one, with a turn that only answers.

Eighteen deliberate breaks, one passing until a check asked for it. Gates, on Linux: two shuffled `-race` runs of checkpoint and engine, no race; `GOOS=windows` and `GOOS=darwin go vet`; `make check` exit 0 (6,469 tests; sandbox overhead min 2.9 ms; Intel Mac 52,272 bytes left, Linux 257,886).

## 2026-12-23: a filter that finds nothing

`/undo`, then `zzz`, in the built program: "no models match this filter". One picker draws the models, the commands and the menus of single commands, and the line was written when it had models only, as in 1.3.7; the menus came after that and were not released. It says "choices" in a menu now, and "models" and "settings" where those are listed.

Enter does nothing while no row is there, and no line of the picker named the key that does. Now this one does: "Esc clears it; Esc again closes the list." The test presses both.

Five deliberate breaks, all caught. Gates, on Linux: two shuffled `-race` runs of tui, no race; `GOOS=windows` and `GOOS=darwin go vet`; `make check` exit 0 (6,474 tests; sandbox overhead min 2.5 ms; Intel Mac 52,272 bytes left, Linux 257,886).

## 2026-12-23: a repository inside the project

`git init` in a new folder of the project, or a project made there by a generator. Git records a repository inside another as the commit it is on. When it is on none, `git add -A` ends with "does not have a commit checked out" and has added nothing, not even the other files. The snapshot failed, and kolk went on with copies for the rest of the session. It said so, but not why it mattered:

| the repository without a commit | before, and in 1.3.7 | now |
| --- | --- | --- |
| there when the turn began | `/undo`: "no file changes", and what a command changed stays | the files are back |
| made in the turn | `/undo` does not know when the turn ended, and touches nothing (1.3.7 had no such check) | the files are back, the folder is left and named |
| made in the turn before | 1.3.7: the turn can no longer be taken back at all | the files are back |

When adding fails, the repositories that are not in the index are put there as links to something that is no commit, and git adds everything again. That second time corrects the ones that do have a commit. Git takes the others for unchanged until they have one, so the later snapshots of the session need none of this.

Two things came out of the tests. A repository with files that are not committed was "not as it was when the turn began" at any time, also when nobody had touched it, so `/undo` of a turn without a known end named it, and `/undo all` listed it as restored. It counts as changed now when it is on another commit. And `/undo all` listed a repository made in the turn as restored while it was still there: no snapshot has the files in one, so it is left and named, and no line says that "all" would help.

What this does not do: what a command changes in the files of a repository inside the project is in no snapshot, as before. The README and the site say so now.

A file that git cannot read makes `git add -A` fail in the same way. There the snapshots still stop, on purpose. Git can be told to go on without the file, but then the snapshot lacks it without a word, and putting everything back removes what the snapshot lacks. That test cannot run as root, so it ran on the Mac.

Eighteen deliberate breaks. One showed that a call to git was not needed, and it is gone. One passed until a check asked for it. One changes nothing: a file that is linked by mistake is replaced when git adds everything again. In the built program, with one there before the turn, `/undo` said "no file changes" before and lists the four files now.

Gates, on Linux: two shuffled `-race` runs of checkpoint and engine, no race; `GOOS=windows` and `GOOS=darwin go vet`; `make check` exit 0 (6,594 tests; sandbox overhead min 2.6 ms; Intel Mac 52,256 bytes left, Linux 257,886).

## 2026-12-23: where `.git` is a file

The question was whether a subagent's tree fails like the snapshots did. Fourteen states of the project were tried: repositories inside it with and without a commit, a tracked folder that became one, files that cannot be read, before the subagent starts and made by it. Repositories do no harm there. With a file that git cannot read the writers take turns in the one tree, and a subagent that makes one keeps its tree, which is named. No work was lost, so no code changed. The README now says that other repositories inside the project are not in a worktree; the subagent was told already.

Reading how the store starts showed another fault. It borrows the objects of the project from `.git/objects`, so that a snapshot copies only what changed. In a linked worktree, a submodule or a clone with its git folder elsewhere, `.git` is a file, and that folder does not exist. Git says nothing about it and copies. `/undo` was right all the time, so nobody saw it. With 3,000 files of 8 KB:

| the project is | first snapshot, before | now | store, before | now |
| --- | --- | --- | --- | --- |
| a linked worktree | 710 ms | 118 ms | 24.4 MB | 320 KB |
| a submodule | 716 ms | 115 ms | 24.4 MB | 320 KB |
| a clone with its git folder elsewhere | 704 ms | 115 ms | 24.4 MB | 320 KB |

The store belongs to a session, so each session made that copy, since 1.2.2. Git is asked for the folder now, only where `.git` is a file. When it does not know, as in a worktree whose repository was moved, the snapshots copy as before. What earlier sessions copied goes when they are deleted.

Six deliberate breaks. One changes nothing: with no folder to borrow from, git copies. In the first run some were tried against the wrong package and passed; they were run again.

Gates, on Linux: two shuffled `-race` runs of checkpoint and shell, no race; `GOOS=windows` and `GOOS=darwin go vet`; `make check` exit 0 (6,602 tests; sandbox overhead min 2.5 ms; Intel Mac 48,160 bytes left, Linux 257,886).

## 2026-12-23: the files git ignores

A command deletes `.env` and changes `local.cfg`, and the turn edits four files. In the built program, `/undo` said "4 file(s) restored" and listed the four. Now this follows:

```
not put back, because git ignores them and kolk has no copy:
  .env: deleted
  local.cfg: changed
```

No snapshot has these files, so kolk has to look at them itself, when the turn begins and when it ends. Git lists them in 5 ms on Linux and 11 ms on a Mac, with 30,000 files in `node_modules`, because a folder that is ignored is one name to it. So what changes inside such a folder is not seen; that the folder is gone or empty is.

Reading all the small ones cost half a second at each end of a turn with 20,000 of them. Now the size and the time of the last write are compared first, and only then the text, which is read when the turn begins, of 500 files at most and none above 64 KB. That takes 2 to 5 ms with a hundred files, 23 with 2,000 and 130 with 20,000. A file that was written again with the same text is not named, if its text was read.

A build can change thousands. A hundred names are noted for each time the turn ran, those of deleted files first, and ten are shown.

kolk copies such a file before its own edit, so that one is put back and not named, whatever a command does to it later. When a command changed it first, the copy has that change in it, and this is what is said. An older test caught a mistake here: the copy has to be looked for by the place the file had then, because a link may be there now.

`/undo all` cannot bring these back either, and is not recommended for them.

What would bring them back is a copy of every small ignored file when a session starts. That is one more place where the keys in `.env` are kept, so it is the owner's to decide.

Found while trying this, and worse: after `mv .env .env.old`, `/undo` deletes `.env.old`, because the turn made it. `.env` is not brought back. The only copy is gone. This is next.

Twenty-six deliberate breaks. Two passed until a test asked for them, and two did not build at first and were tried again. Gates, on Linux: two shuffled `-race` runs of checkpoint and engine, no race; `GOOS=windows` and `GOOS=darwin go vet`; `make check` exit 0 (6,695 tests; sandbox overhead min 2.5 ms; Intel Mac 35,680 bytes left, Linux 237,406).

## 2026-12-23: a rule less in .gitignore

The leaf was to be the ignored file that a command moves. Trying ten ways of losing one showed a second fault, with a smaller cure, so that came first. A turn takes a rule out of `.gitignore`, or deletes the file. Git now sees `.env` and what the build made, and the next snapshot holds them. The snapshot from before the turn does not. An undo of all goes back to that one, so git removed them. In the built program, after `rm -f .gitignore`:

| command | `.env` before | `.env` now | listed before | listed now |
| --- | --- | --- | --- | --- |
| `/undo` | stays | stays | 5 files | 5 files |
| `/undo all` | deleted | stays | 7 files, `.env` among them | 5 files |
| `/rewind all` | deleted | stays | 7 files, `.env` among them | 5 files |

A plain `/undo` was right since it learned which changes are the turn's. In the source of 1.3.7 it was not: it deleted `.env` once a later message had taken a snapshot. Without one it listed `.env` as restored and left it alone.

The rules of the first snapshot are asked now which of the new files they ignore. Those are not listed, not in question when a turn has no known end, and git forgets them before it puts the tree back. The rules can be the same again by then, because the person restored them, while a snapshot between the two still holds the files. So the question is always asked when there are new files, and not only when `.gitignore` differs.

What a turn makes in an ignored folder stays, as it does when the rules never changed. Only `.gitignore` files are asked: a rule that is taken out of `.git/info/exclude` or of the person's own git settings is not seen, and was not tried.

Six deliberate breaks. One passed: asking about changed files as well as new ones. It matters when a rule came after the file, because the snapshot holds the file and has to put it back. There is a test for it now, and it catches that break.

The moved file is next. All of these lose the only copy, with every undo, here and in 1.3.7 as far as it was run (the first and the last): `mv .env .env.old`; `cp .env .env.bak` and a new `.env`; `mv .env kept.txt`; `mv .env b/env`; `mv out kept-out` for a folder that git ignores.

Gates, on Linux: two shuffled `-race` runs of checkpoint and engine, and of the undo tests of cli, no race; `GOOS=windows` and `GOOS=darwin go vet`; `make check` exit 0 (6,726 tests; sandbox overhead min 2.6 ms; Intel Mac 31,584 bytes left, Linux 237,406).

## 2026-12-23: the options of kolk serve

The next leaf did not fit: an Intel Mac's binary was 5,664 bytes over the 11 MiB of the README, and 1,456 after that code had been made smaller. Package `flag` was on the list of what could go. Only `kolk serve` used it.

The rest of kolk has read its options from a table since the start, so `kolk serve` has one now and the same function reads both. That gave back 17 KB, not the 26 KB measured for `flag` alone: the table and the help took some.

Sixteen command lines were run with the built program before and after. What is different:

| command line | before | now |
| --- | --- | --- |
| `--help`, `-h` | the options, exit 1 | the options, exit 0 |
| an unknown option, or a value that is missing | the error and all the options, exit 1 | one line, exit 2, as everywhere in kolk |
| `--pair=true`, `--stdio=1` | taken | refused before anything starts |

`-addr` and the others with a single dash still work.

Seen on the way and left: `kolk serve --addr 0.0.0.0:4096` is refused with the advice to use `--token`, and `--token` is refused as well. The one to set is `KOLK_AUTH_TOKEN`. The text is shared with `kolkd`, where it is right.

## 2026-12-23: the ignored file that a command moved

A turn runs `mv .env env-old.txt; mv local.cfg cfg-old.txt`. In the built program:

| command | before | now |
| --- | --- | --- |
| `/undo` | both files gone, "deleted" said of both | both back under their old names |
| `/undo all` | the same | the same |
| `/rewind` | the same | the same |

The two new names were not in the snapshot from before the turn, so they were taken for the turn's work and deleted. They were all there was. The source of 1.3.7 does it as well, for a file and for a folder.

When a turn ends, kolk now looks for what became of each ignored file that is gone or changed. Among what is new it finds a file with the same text; for one above 64 KB, or past the first 500, one with the same size and time of last write; for a folder, one that still has something the old one had. An undo renames that before it does anything else. So a file that was moved over a tracked one goes back, and the tracked one is then restored. The permissions of the original come back too, because a copy can have others.

If something else has the old name, the moved file stays where it is and is named:

```
left as they are, with what the turn did to them still in them:
  kept-out/: what out/ was before the turn, and there is another one now
```

`/undo all` puts a file back over the one that has its name, as it does with everything else. A folder is never put over another.

Found on the way:

- `/rewind` passed over a turn that had moved only ignored files, because its snapshots are alike.
- Two files of one size, written within the same tick of the clock, were taken for one another. The system's own number for the file is compared now as well.
- With 20,000 ignored files changed and 3,000 new ones, the end of the turn took 4.3 s, because each was compared with each. Looked up by size it takes 1.2 to 1.5 s. With a hundred, and two of them changed, a turn ends in 30 ms.

What an undo still deletes although it is the only copy: a file moved in from outside the project; one moved out of a folder that git ignores, because kolk does not look into those; a copy of a large file or a folder made without `-p`, when the original is deleted after it; a moved file whose text was changed in the same turn. A turn that moved a file, waited for a limit and then moved it again is not followed either, nor one in which kolk was killed. The text of most of these is still in the snapshot from the end of the turn, in the folder of the session, but kolk has no command that gets it out.

Fifty-four deliberate breaks. In the first runs some had no effect: they showed conditions that were not needed, which are gone, and cases without a test, which have one now. Those that did not build were tried again. The size gate failed once, by 5,664 bytes, and the entry above is what made room. Gates, on Linux: two shuffled `-race` runs of checkpoint and engine, and of the undo, serve and flag tests of cli, no race; `GOOS=windows` and `GOOS=darwin go vet`; `make check` exit 0 (6,924 tests; sandbox overhead min 4.0 ms; Intel Mac 15,728 bytes left, Linux 221,022).

## 2026-12-23: three tables without package text/tabwriter

The next leaf did not fit either: 656 bytes over the 11 MiB on an Intel Mac. The list of commands, the list of flags and the list of paired devices were the only tables written with `text/tabwriter`. A function of twenty lines writes them now, and its test compares it with the package. The binary was 12,624 bytes smaller.

`kolk help`, `kolk help serve`, `kolk help devices`, `kolk devices` and `kolk --help` were run before and after. Only the line with the version differs, because the two were built from different folders.

## 2026-12-23: the file that came from somewhere else

Two subagents, in the shared tree, each moved a picture and a folder of twenty files from beside the project into it, and a file out of the ignored `out/`. In the built program:

| command | before | now |
| --- | --- | --- |
| `/undo` | all 44 gone, listed as restored | all 44 there and named |
| `/undo all` | the same | the same |
| `/rewind` | the same | the same |

The turn seemed to have made them. What tells them apart is the date: a move keeps the time of the last write, and that is before the turn. So an undo leaves a file that is older than the snapshot when its text is nowhere in the snapshot. When the text is in it, the turn moved or copied a file of the project, and that one is back. When a file that git ignores has the same text, there is another copy, and this one goes.

A snapshot says in its message when it was begun, in nanoseconds, because git keeps only the second. It is asked when the undo runs. So it also works for a turn in which kolk was killed, and for what the person brought in after the turn when they say `/undo all`. A snapshot from an earlier version does not say when, and then an undo does what it did.

What was unpacked from an archive has old dates too, and stays. When more than ten such files are in one folder, `/undo` names the folder and their number. A file that was moved over one of the project stays as well, until `/undo all`: only one of the two can have the name.

Found on the way:

- When the turn had ignored `*.png` and moved a picture in, `/undo all` put the rules back and `git clean` removed the picture, which nothing had named. New files that only the turn's rules hide are looked at now.
- An undo of all said of `.env`, moved over a tracked file and edited after that, that it stays, and wrote over it. That was in the commit before, never released.
- `git clean` was told what to leave on its command line. The names of 2,500 files can be longer than Linux lets one argument be, so they are in the index instead. That was worked out and not seen to fail; the test has so many files.
- With 300 files brought in and 20,000 ignored ones an undo took 2.6 s, because each text was read once for each comparison. It takes 0.3 s.

What an undo still deletes although it can be the only copy: a file brought in and then changed in the same turn; one whose date was made new, as `cp` without `-p` does when the original is deleted after it; what a subagent moves into its own tree. On a network disk whose clock is behind this machine's, a file that the turn made can seem older than it is; then it stays and is named.

Thirty-six deliberate breaks, and the fifty of the leaf before this one that still apply. In the first run some had no effect: two conditions were not needed and are gone, and three cases had no test. One of those was an ignored link that leads to the file: it counted as another copy of it. Taking out one check too many was caught by an older test, in the full gate. Gates, on Linux: two shuffled `-race` runs of checkpoint and engine, and of the undo, changes, help and device tests of cli, no race; `GOOS=windows` and `GOOS=darwin go vet`; `make check` exit 0 (7,000 tests; sandbox overhead min 5.4 ms; Intel Mac 11,856 bytes left, Linux 212,830).

## 2026-12-23: two lookup tables are lists

The next leaf went 544 bytes over the 11 MiB on an Intel Mac. All the sorting code that is in the program more than once belongs to Go's own library. What stood out were two maps with fixed contents: the read-only commands that the work log knows, and the settings. Go fills a map with code that runs at every start, 5,920 and 3,424 bytes of it. As lists they are data, looked up in one place each. The first gave back 3,584 bytes of the file, the second 4,096.

The compiler refuses a map with a name in it twice, and takes such a list. Each has a test for that now.

## 2026-12-23: what a subagent moved into its own tree

Two subagents, each with a tree of its own, moved a picture, a folder of twenty files and a key from `~/down`, the key into a folder that git ignores. In the built program:

| | before | now |
| --- | --- | --- |
| the keys, when the tasks ended | both gone | in the two trees, which stay and are named |
| pictures and folders after `/undo`, `/undo all` | all gone | all there and named |
| `/undo task 1` | that subagent's gone | all there and named |

The isolator of 1.3.7 does the same with a file moved to `.env`, one moved into an ignored folder and an ignored folder moved as a whole: they are gone when the task ends, without an undo. In 1.3.7 only the vendors' own programs worked in such a tree.

A move keeps the time of the last write. Git writes the `.git` of a tree before its files, so a file that is older than that was not there at the start, and the task did not write it. A patch writes files anew, with today's date, and the undo of the leaf before goes by the date; so a file that the patch brought over gets its old one again. An ignored file is in no patch, and the tree stays for it.

A tree is also removed without a landing, when the run is stopped or the patch does not fit. Removing it now looks first, and what it stays for is said to the person. A stopped run said nothing of its tasks until now; it says this.

Found on the way, in the first version of this:

- An agent that misses `.env` may copy the project's with `cp -p`. The tree would have stayed for good for a file that is not the only one. What the project has under that name, with the same size and date, does not count.
- A file that was moved over one with the same text is in no patch, and the project's got the old date although nothing had changed it. The date is set only when the patch wrote the file.
- `node_modules`, a Python environment and Composer's folder have files with old dates. A tree does not stay for them.

A tree that stays is not removed later: kolk does not know when the file has been taken out. The README has the command. In a project of 50,000 files the look takes 0.12 s, once when the work is brought over and once when the tree goes.

What is still lost: a file moved in and then changed, or copied without its date with the original deleted, when git ignores it; what was moved into one of the package folders.

Twenty-four deliberate breaks. In the first run four had no effect. Three of them had no test for their case, one of those in the settings. The fourth was a folder that may not be read: on Linux the tests run as root, who may read all, so it was tried on a Mac, and there the test had its two folders in the wrong order. Two breaks that did not build were tried again. Gates, on Linux: two shuffled `-race` runs of shell, engine, checkpoint and the settings, and one of the undo, changes and config tests of cli, no race; `GOOS=windows` and `GOOS=darwin go vet`; `make check` exit 0 (7,037 tests; sandbox overhead min 5.8 ms; Intel Mac 7,136 bytes left, Linux 216,926).

## 2026-12-23: an interrupt that Bash only noted

The first race run of the leaf above failed in `TestACleanExitAfterInterruptIsNotAHardExit`, which that leaf does not touch. The test starts a small Bash program, waits for "ready" and sends SIGINT at once. When the signal comes after "ready" and before `read` begins to wait, Bash notes it, waits for input that never comes, and does not run its trap. After two seconds kolk went on to SIGTERM, as it should with a program that does not answer, and the test took that for a mistake of kolk's.

On Linux, with twelve copies at once, 9 of 1,800 runs failed. `read` has a limit of one second now, and the trap runs after it: none of 1,800 failed. Putting `sleep` in the place of `read` worked there too and would have been wrong: the comment in the file says that Bash 3.2, on a Mac, then reports a clean exit as a signal. On a Mac the ladder tests passed 15 times in a row. No production code changed.

## 2026-12-23: advice that ended where it began

| command | said before | says now |
| --- | --- | --- |
| `kolk serve --addr 0.0.0.0:4097` | use `--token` | set `KOLK_AUTH_TOKEN`, or leave out `--addr` |
| `kolk serve --token x` | set `KOLK_AUTH_TOKEN`, or pair with `--pair` | set `KOLK_AUTH_TOKEN` |
| `kolk serve --pair` | re-run with `--addr` on a reachable address | set `KOLK_AUTH_TOKEN` and re-run with `--addr` |
| `kolk serve --pair --addr 0.0.0.0:4097` | use `--token` | as the first |

The first refusal is in the package that `kolkd` uses too, and `kolkd` does take `-token`. A shared package cannot say how a program is given its token. It answers whether an address needs one, and each program asks that before it starts and says the rest. What is served without a token is the same as before: this machine's own address.

`kolk serve` had asked which session to serve, and only then refused the address. `kolkd` had opened the port before it refused. Both refuse first now.

A server on every interface is bound to `[::]`, and the line for the device said `POST http://[::]:4097/v1/pair`. It has the first address that kolk lists for reaching it, the tailnet's when there is one.

In the built program, with the token set, a device was paired at the printed address: it got a token of its own and the page; without a token the page answers 401, with a wrong one 403. That was over loopback, because the place where the tests run has no network. Which address is printed was tested with made-up interfaces, not on a phone.

Found on the way: Go said "(cached)" of the test of `kolkd` after `main.go` had changed. The test builds the program itself, and nothing of `main` is in the test binary, so to Go nothing had changed. The gates and CI run tests with `-count=1` and are not affected.

Seen and left: `kolk serve --addr unix:<path>` needs a token as well, although no other machine can reach a socket, and it prints `http://` with the path as the address.

Ten deliberate breaks, all caught; the one in `kolkd` had to be tried without the cache. Gates, on Linux: two shuffled `-race` runs of serve, kolkd and netaddr, and of the serve, pairing, device and help tests of cli, no race; `GOOS=windows` and `GOOS=darwin go vet`; `make check` exit 0 (7,042 tests; sandbox overhead min 2.9 ms; Intel Mac 3,040 bytes left, Linux 212,830).

## 2026-12-23: 340 KB that were copies

An Intel Mac's binary had 3,040 bytes left under the 11 MiB of the README, and the last five leaves had each looked for a few kilobytes. The compiler copies a small function into each place that calls it. That saves a call and costs the bytes of each copy. Compiled with `-l` it does not, and the flag can be given for some packages and not for others.

| packages with `-l` | Intel Mac, bytes | left |
| --- | --- | --- |
| none | 11,531,296 | 3,040 |
| all of kolk's | 11,123,152 | 411,184 |
| all but `diff` and `redact` | 11,127,264 | 407,072 |
| and but `zstd` | 11,147,744 | 386,592 |
| and but `tui` | 11,192,688 | 341,648 |

What it costs in time was measured on Linux with the benchmarks there are and three written for this, each compiled both ways and run in turn, the best of four or five:

| | with `-l`, compared with without |
| --- | --- |
| a diff of 2,000 lines | 1.69 |
| unpacking a file with `zstd` | 1.46 |
| scrubbing keys out of text and events | 1.19 to 1.45 |
| drawing the screen after a word | 1.10 |
| publishing an event, one token or a large one | 1.02 to 1.06 |
| reading a stream, saving a session, finding the last one, ratings, starting a turn | 0.91 to 1.09 |

The first four are loops over every byte, cell or line. Those packages keep the copies. For the rest a call more or less is lost in the disk and the network.

GoReleaser gives each line of `gcflags` to Go as it is, in the order of the file, and Go takes the last one that fits a package; read in the source of the version that the workflow pins. The size gate reads the same lines, so it measures what a release ships. A line for a package that was renamed would do nothing and say nothing; the release checks look for that.

The whole suite passed compiled this way. In a terminal, with a stand-in model and two subagents, the program before and after said the same. GoReleaser is not installed where this was built, so the release workflow will be the first to run it, and its rehearsal comes before anything is published.

`make check` exit 0 (7,042 tests; sandbox overhead min 3.4 ms; Intel Mac 341,648 bytes left, Linux 552,798).

## 2026-12-23: an address that says nothing

The leaf was a small one: `kolk serve --addr unix:/tmp/s` asked for a token, although no other machine can open a socket, and printed `http:///tmp/s`. Reading what decides about the token showed something else. No address at all counted as one that needs none, because a handler that is not served has none. `--addr ""` came the same way, and Go takes that for every interface and a free port. A script with `--addr "$ADDR"` and no `ADDR` is enough. Run with the source of 1.3.7:

| asked without a token | answer |
| --- | --- |
| `/v1/events`, `/v1/client/stream` | open |
| `/v1/client`, `/v1/client/sessions` | 401 |
| `/v1/client/turn` | 403 |
| `/v1/turns`, `/v1/permissions/resolve` | 501, because `kolk serve` is attached to no session |

An address is read in one place now, and what has no address in it is refused there. `kolk serve` says it before it asks which session to serve, with a token or without: who sets one still did not say where. `unix:` and `tcp:` with nothing behind them are the same mistake.

A socket is a file, and its permissions say who can open it. They follow the person's umask, so on most machines other users cannot, and on some they can. The file is 0600 now. That is stricter than a port on 127.0.0.1, which every user of the machine can open and which has never needed a token. Between the moment when the socket is made and the moment when its permissions are set, another user could connect if the umask allows it; that is a few microseconds, and still no more than on the port. A program of another user that was given the socket through the umask has to be given it again, with `chmod`, after the start.

A second server on the same path deleted the socket of the first one and took its place. The first went on, and nobody could reach it. It is asked first now: only a socket that refuses a connection is left over. One for messages instead of a stream answers with another error, and stays. After a kill the file stays behind, refuses, and is removed by the next start, as before.

A socket has no address for a browser. What is printed is a `curl` that opens it and the `ssh` that brings it to a port elsewhere. `ssh` ends a part of its argument at a colon, so a path with one gets a backslash; `ssh -G` shows how it reads that. A tunnel through a real server was not tried.

`make check` exit 0 (7,052 tests; sandbox overhead min 4.6 ms; Intel Mac 337,536 bytes left, Linux 544,606).

## 2026-12-23: seventy-six settings

The note said that a `diff.orderFile` which names a missing file stops the snapshots. One setting at a time is a slow way to find these, so the tests that use git, some 230, were run with 76 settings in the place where the ones of a machine are read. That took eleven minutes, most of it for the settings that broke many tests.

| setting | what happened |
| --- | --- |
| `diff.orderFile`, file is gone | no snapshot: `git commit` compares, and stops |
| `init.defaultBranch`, no name for a branch | no store for the snapshots |
| `core.splitIndex` | a `sharedindex` file stays in the person's `.git` for each tree; with a sparse index, no tree |
| `core.excludesFile`, a folder | git adds nothing, also for the person: left |
| `core.autocrlf = true`, or `eol=crlf` for all files | text arrives with CRLF: known, and next |
| `core.fsmonitor`, a hook that is gone | only a message |
| `core.bigFileThreshold = 1` | a file is copied into the store that the repository has |
| the other 68 | nothing |

With the first of them `git status` fails for the person as well, so nobody has it for long. The second shows only in a new repository. They are settings for kolk's own calls now, or, for the branch, given when the store is made. `core.fsmonitor = true` starts a watcher in each tree of a subagent on macOS; it ends when the tree goes.

A project in SHA-256 and one in SHA-1 on a machine that makes SHA-256 were tried too: the snapshots work, and share nothing with the repository.

The next leaf came out of the same table. With `* text=auto` in `.gitattributes`, which many projects have, git holds text with LF. A file with CRLF comes back from a snapshot with LF, and a turn that only changed the endings changed nothing for `/undo`.

`make check` exit 0 (7,060 tests; sandbox overhead min 4.8 ms; Intel Mac 337,520 bytes left, Linux 544,606).

## 2026-12-23: byte for byte

Git keeps a file in the form that `.gitattributes` ask for, and a checkout makes the file again from that. The two are the same file for git. A snapshot is for a person who wants back what was there, so a new store now has an `info/attributes` of its own, which comes before those of the project and turns all of it off.

The built program, with one command in one turn on `one,1` and `two,2` with CRLF:

| case | 1.3.7 | now |
| --- | --- | --- |
| `* text=auto`, a line edited, `/undo` | back with LF | as it was |
| the same, `/undo all` | back with LF | as it was |
| only the endings changed, `/undo` | "no file changes" | as it was |
| a filter for `git-lfs`, which is not installed | "no file changes" | as it was |

Twelve kinds of conversion are in the tests, among them `ident`, which wrote a version's name over the text of another tool, and UTF-16 with a mark that git does not want, which stopped the snapshots.

What it costs. A file that git keeps in another form is no longer shared with the repository's objects, so it is copied into the store. First snapshot, time and size of the store:

| project | before | now |
| --- | --- | --- |
| 3,000 files with LF, `* text=auto` | 67 ms, 288 KB | 57 ms, 292 KB |
| 3,000 files with CRLF, `eol=crlf` | 72 ms, 288 KB | 218 ms, 12 MB |
| 200 MB behind a filter that only reads it | 0.9 s, 92 KB | 1.2 s, 195 MB; with compression 5.2 s |
| one untracked file of 600 MB | 17 s | 3.8 s |
| 1,767 untracked files of Go source, 31 MB | 0.69 s, 20 MB | 0.34 s, 40 MB |

That is why the store does not compress any more. The price is the last line: text that no commit has takes twice the space until the session is deleted. `core.looseCompression` was the first try, and does nothing for a file above 512 MB, which git writes into a pack.

A store that an earlier version made holds converted files, and is read with the old rules. A session that 1.3.7 began and this version goes on with has the old fault until it ends; it was run, and gives back LF.

One of the 16 breaks changes nothing: git takes `-working-tree-encoding` as well as `!working-tree-encoding`, and a comment here had said that it does not. Another, without `core.autocrlf`, was not seen until the test for the old store had a file that no attribute names.

Not tried: the real `git-lfs`, which is on neither machine.

`make check` exit 0 (7,108 tests; sandbox overhead min 3.8 ms; Intel Mac 333,424 bytes left, Linux 544,606).

## 2026-12-23: the bytes of the person

A subagent's tree is a worktree of the person's repository. Git wrote its files, a patch of what was not committed was applied to it, and at the end another patch was applied to the project. Each of these converts, as `.gitattributes` say. 1.3.7's own code, with a task that did one thing:

| the task | the person had | the task found | the person has after 1.3.7 |
| --- | --- | --- | --- |
| edits a line, `* text=auto` | CRLF | LF | the whole file with LF |
| changes CRLF to LF | CRLF | LF | CRLF, and "completed" |
| adds a line, behind a filter that takes the output out | code and output | code | code and the line: the output is gone |
| writes `*.txt text` into `.gitattributes` | CRLF | CRLF | LF, in every `.txt` file |

The last one was found by its test. The task changed one line in one file.

For the snapshots it was enough to give kolk's own store its own `info/attributes`. A worktree shares that file with the person's repository. `core.attributesFile` comes after what the project says, and `--attr-source` needs git 2.41. So there is a second, very small repository beside the tree's own files, `kolk/` in the folder that git keeps for the worktree. It has the bytes of the start and the end, and the patch is applied from it. Git removes it with the tree, and nothing of it is in the person's objects.

Two things that the tests taught. Git calls a file changed when its size is not the one it noted, without a look at the text, so the bytes have to be there before the tree's `git add`. And `git-lfs` had to be kept out: from the small repository a patch would write the three lines that name a large file in the place of that file.

| 10,000 files | tree before | now | landing before | now |
| --- | --- | --- | --- | --- |
| nothing is converted | 0.32 s | 0.42 s | 0.22 s | 0.28 s |
| `* text=auto` | 0.34 s | 0.82 s | 0.26 s | 0.50 s |
| `* text=auto eol=crlf` | 0.42 s | 1.19 s | 0.29 s | 0.50 s |

Of the 28 breaks one did not build at first and six were not caught: `eol` without `text`, a second copy of a large file, the settings of the person's disk, a file made executable, objects left with the person, and a write through a link. Each has a test now.

What stays: a file that has another encoding and a wrong mark at its start is refused by git, and its tree is kept and named. The stand-in for `git-lfs` does what its manual says; the real one is on neither machine.

One thing about the leaf before this one was not written down. A file that a filter encrypts for git, as git-crypt does, is in the snapshots as it is on the disk, in kolk's private folder until the session is deleted. Before, such a filter had to run in kolk's own store, where it has no key.

`make check` exit 0 (7,145 tests; sandbox overhead min 9.6 ms; Intel Mac 316,960 bytes left, Linux 528,222).

## 2026-12-23: rules that only the person has

Beside `.gitignore` there are two places for ignore rules: `.git/info/exclude`, for what is nobody else's business, and the file that `core.excludesFile` names. The snapshots are taken with a git folder of kolk's own. It has neither the first nor what the person set in the repository's own configuration.

The built program in a project with `private.txt` and `out/` in `.git/info/exclude`, and 60 MB in `out/`. A command wrote `out/new`, `private.txt` and `made.txt`, and then `/undo`:

| | 1.3.7 | now |
| --- | --- | --- |
| `out/new` | deleted | stays |
| `private.txt` | put back | stays as the command left it, and is named |
| `made.txt` | removed | removed |
| in kolk's folder | 60 MB, with `private.txt` | nothing of either |

The second line is the price. It is the same for a file in `.gitignore`, and whether kolk should keep a copy of small ones is a question that is with the owner.

The rules are written into the store when it is made, and stay. The first idea was a link to the person's file, which would always be current. But a rule that goes away in the middle of a session makes old files look new, and an undo of all deletes new files. A session that an earlier version began has these files in its snapshots and keeps them there.

The first version of this asked for the home folder itself, which only `internal/paths` may, and the test for that failed the gates. Git can fill in its own default place, so kolk does not have to know it.

A `core.excludesFile` that is a folder stopped the snapshots, and no longer does: kolk reads the rules itself, and tells git that there is no such file.

`make check` exit 0 (7,166 tests; sandbox overhead min 6.2 ms; Intel Mac 312,864 bytes left, Linux 520,030).

## 2026-12-23: files and folders that are closed to kolk

A container that runs as another user leaves files that kolk may not read. The note said that one such file leaves a session without snapshots, on purpose, because putting everything back removes what no snapshot has. Running it showed something worse next to it, for folders.

The built program, one turn that changes `a.txt`, makes `note.txt` and does what the first column says, then `/undo`:

| | 1.3.7 | before this | now |
| --- | --- | --- | --- |
| a closed file, left alone | nothing put back | nothing put back | both put back |
| a closed file that the turn opens and changes | not told | not told | named |
| a file that the turn makes and closes | deleted | nothing put back | named, the rest put back |
| a closed folder, left alone | fails half way | both put back | both put back |
| the same with `/undo all` | fails half way | fails half way | both put back |
| **a closed folder that the turn opens** | **its files deleted** | **its files deleted** | they stay |

The last line is what happens after `sudo chown` or `chmod` on the data of a database. Git only warns about a folder it may not list, so the snapshot was taken without it, and once open its files were new.

**How it is known.** `git add` can be told to go on after a file it cannot add. What is then still missing in the index, and cannot be opened, is closed. No message of git's is read for it. After that git is asked once more without those names, and has to succeed: a file that is missing for any other reason would be deleted by an undo, so that still stops the snapshots. A file called `git~1`, which git refuses by its name, is the test for it.

The names are in the message of the snapshot and not in the manifest, which is written again each turn.

Two checks in the first version did nothing, and a break showed it for each: whether a folder can be entered, because each file in it is then found closed by itself, and whether a folder is a repository, because git has linked those by then. Both are gone. Five breaks did not build the first time and had to be written again.

`/undo all` used `git clean`, which fails at a folder it may not look into. kolk removes the new files itself now, from git's own list of them. One difference: an empty folder stays, also one that was there before the turn, which `git clean` had removed.

The package's tests also pass on macOS. From here on the build machine gives a run two processors, where it gave four.

With 10,000 files a snapshot takes 36 to 40 ms as before, and 94 to 102 ms when something is closed.

`make check` exit 0 (7,300 tests; sandbox overhead min 2.3 ms; Intel Mac 283,904 bytes left, Linux 495,454).

## 2026-12-23: red CI, and what git says on the side

CI failed for `52cf204` in three Linux jobs, and the same tests passed here. The machines there have git 2.56.1.

**The first failure** was an undo in a worktree whose repository is gone: `fatal: bad revision 'error: unable to normalize alternate object path: ...`. The snapshots borrow objects from the project's repository, and the file that says where named a folder that did not exist. Older gits complain about that only when they need an object. This one does it with every command, and kolk read the name of the commit from everything the command had written.

That looked like a matter of one new git and one odd folder. It is not. `core.fsyncObjectFiles` was good advice for years, and since git 2.36 a warning about it comes before every answer. With that one line in `~/.gitconfig`, one turn that changes `a.txt` and makes `note.txt`:

| | 1.3.7 | now |
| --- | --- | --- |
| `/changes` | no file changes recorded this session | both files |
| `/undo` | fails: `invalid object name 'warning'` | both put back |
| `/commit`, nothing staged | a model drafts a message for the warning | nothing is staged |
| what the model is told of uncommitted files | `ning: core.fsyncObjectFiles is deprecated; ...` | nothing |
| a folder kolk may not open, no setting | `/undo` fails | put back |

A saga had one for the mark that it goes back to.

**A list that is cut.** The saga read its lists of files from the same place, which stops at one megabyte. A rollback removes what is in the list of now and was not in the list of before. When the chapter takes away some files at the front, the list of now goes on where the other was cut, and what is there looks new. In a test with 6,000 untracked files of the person, 10 were deleted. Where the files were committed, the rollback failed on half a name instead.

Now everything that kolk reads itself is what git wrote to its standard output, all of it. What a quality gate prints, and what a person is shown, is still both streams in their order, up to a megabyte. A staged diff is read up to a megabyte too, because a draft is made from the first 24 KB.

**The second failure** was a test that lists every file in the project before and after an undo. After a commit git tidies up in the background, and 2.56 holds a lock file while it does. The test turns that off. What it means for the snapshots' own store, and for the person's repository when kolk commits in a subagent's tree, has not been looked at.

**How it was checked.** A script called `git` that writes a complaint and then runs the real one was put first in `PATH`, and six packages were run that way. Before, 1 of them passed. Now 2 do, and the 11 tests that fail in the others were read one by one. Ten run git themselves and take both streams together. The other looks for a reason in the notice that the snapshots have stopped, which has only the first line of what git said: with such a git that is the complaint. That one is as it was.

One break was not caught at first, because only the new tests were run for it: a command that fails and counts as an answer. The package's other tests catch it. One did not build and was written again.

`make check` exit 0 (7,374 tests; sandbox overhead min 2.5 ms; Intel Mac 279,696 bytes left, Linux 491,358).

## 2026-12-24: the names of files in a saga

A saga commits what its chapter changed, and takes it back when the chapter fails. For both it asks git for lists of files. It read them by line, and git writes a name by line only when it is a plain one: `clé.txt` is `"cl\303\251.txt"`.

What that did, while the person has changes of their own in the project:

| a chapter | before | now |
| --- | --- | --- |
| makes `clé.txt`, and passes | the commit fails: no such file | committed |
| makes `clé.txt`, and fails | the file stays | taken back |
| makes `*.txt` | commits the person's `user.txt` too | commits its own file |
| makes `[ID].tsx` beside the person's `I.tsx` | commits both | commits its own |
| runs `git rm tracked.txt` | the commit fails | committed |
| makes some 700 files with long names | the commit fails: too long a command | committed, in parts |

And without any odd name: when a chapter begins, the names of the files that are not in git go into `SAGA.md`, as one line. The reader took lines of up to 64 KB. In a project with a thousand such files the saga could not be read back, and it stopped at `token too long`.

**The trap in it.** A rollback deletes each file that is not in the mark. A mark that 1.3.7 wrote has the names as git wrote them. Read with the new code alone, the person's `clé.txt` would not have been recognised, and an update in the middle of a saga would have deleted it. So a name in quotes is read as what it stands for. That also gives a place to a name that is not text, from an old Latin-1 disk for example, which JSON cannot hold: it is written in quotes too. Marks of 1.3.7 can also end at a megabyte, and then nothing that is not in git is deleted.

Five breaks were not caught at first. Each was a case that was missing in the tests: an edit of a file with an odd name, a name that is in quotes as a whole, `mv` followed by `git add` of the new name only, how many commands are used, and a file that the chapter makes in a project with a very long list. Two did not build and were written again.

The note about uncommitted files that a turn begins with has the same lists. It showed `"cl\303\251.txt"`, and `b.txt"` for a file called `a -> b.txt`. Now each is named as it is. A line break in a name is still spelled out there, because the note is one file a line.

`make check` exit 0 (7,483 tests; sandbox overhead min 2.4 ms; Intel Mac 275,584 bytes left, Linux 487,262).

## 2026-12-24: what the person has staged, and a saga

The leaf before this one left two faults to look at: a chapter's commit took what the person had staged, and a rollback staged what they had not. Reading the code for those showed a worse one.

A rollback removes the files that are in the index now and were not in the mark. A model often runs `git add -A`. Then the person's own new files are in the index too. With 1.3.7's own code, a project with a new file `own.txt`, and a chapter that makes `made.txt`, runs `git add -A` and fails:

| | the person had | after the rollback, 1.3.7 | now |
| --- | --- | --- | --- |
| a new file | `own.txt`, not in git | **deleted** | there, not in git |
| an edit | `user.txt`, not staged | staged | not staged |
| an edit staged in part | two versions | one of them | both |

And when the chapter passes, 1.3.7 commits the person's staged files as the chapter's.

**The commit.** It is made from an index of its own that begins as the last commit and gets the chapter's files. The person's index gets those too. Without that they would show up there as staged for taking back, and the person's next commit would do it. `git commit --only` does nearly this, but it puts a file back that a chapter had taken out of git and left on disk.

**The rollback.** `git stash create`, which makes the mark, also keeps the index, as the second parent. It was there all along and was not used.

**A merge.** With an index of its own a commit in the middle of a merge would be recorded as that merge, with none of it in it. So the saga refuses, for a cherry-pick and a revert too, and before a model is asked. A rollback refuses as well: it would take back the conflicts that the person has resolved. A rebase is let through, because a commit in the middle of one is an ordinary commit.

The tests are a table: what the person had, times what the chapter did. 63 of those failed before. Of 22 breaks, 6 were not caught at first. Two were guards that git does not need, and they are gone. Four were cases that were missing: an index that an editor has locked at that moment, a file added with `git add -f`, a staged file that the chapter deletes, and `SAGA.md` staged by the chapter.

Not fixed: a chapter that commits by itself and then fails. Its files are taken back and its commit stays. The branch cannot simply be moved back, because the person may have committed in the meantime.

`make check` exit 0 (7,599 tests; sandbox overhead min 2.6 ms; Intel Mac 271,488 bytes left, Linux 483,166).

## 2026-12-24: an undo and what kolk may not change

A container often runs as another user. What it writes into the project is then in folders that kolk may read and not write to. Go makes its module cache read only too, and that can be inside a project. An undo went through the files one by one and stopped at the first it could not change. A turn changes `a.txt` and `data/db`, makes `made/m` and `zz.txt`, and `data` cannot be written afterwards. With the built programs:

| after `/undo` | 1.3.7 | now |
| --- | --- | --- |
| what it says | undo failed | 3 files restored, 2 left and named |
| `a.txt` | put back | put back |
| `made/m`, `zz.txt` | still there | gone |
| `data/db` | as the turn left it | the same, and named |
| the conversation | still has the turn | without it |

When the folder is the person's own and only read only, 1.3.7 fails in the same way, and now all of it is put back and the folder is read only again.

**Asking first.** `access` says whether a folder can be written to, and `chmod` whether that can be changed. Both are asked before anything is touched, so the undo knows what stays before it begins. Trying and looking at the error would not do: git writes the files, says that something failed, and a full disk looks the same.

**An undo of all** is a `git reset --hard`, which stops at the first file too. It goes to a snapshot of its own now, which has the locked files as they are, so git has nothing to do there.

**The only copy.** When a turn moved `data/db` to `moved` and `data` is locked then, `moved` was made by the turn and would go, and `data/db` cannot come back. So `moved` stays and is named, as with files that git ignores.

Two older tests made an undo fail by having a folder read only. It does not fail any more. They take a text out of the store now, which is what a damaged disk does.

The tests found three faults in the first version. The index was old when the person had changed a file after the turn. A file that can neither be read nor replaced looked new, and the undo tried to remove it. And a closed folder was named twice, once by itself and once by each file in it.

Of 36 breaks, 10 were shown only by a test that failed for a reason of its own. With that repaired and five cases more, all are caught. One branch could never be reached, and is gone.

Not fixed: in a folder with the sticky bit a file of somebody else can be read, and not removed, though the folder can be written to. `access` does not say so (read, not tried). A saga's rollback has its own way of removing files, and stops at a read-only folder still; so does git when it removes a subagent's tree. Those are next.

`make check` exit 0 (7,701 tests; sandbox overhead min 2.8 ms; Intel Mac 246,432 bytes left, Linux 458,590).

## 2026-12-24: a saga's rollback and read-only folders

A chapter that fails is taken back with `git checkout` and `rm`. Both stop at a folder that cannot be written to. Go makes its module cache read only, and a container writes as another user. With 1.3.7's own code, a chapter that changes `sub/a.txt` and `zz.txt`, makes `mod/x` and `zzz.txt`, and leaves `sub` and `mod` read only:

| after the chapter failed | 1.3.7 | now |
| --- | --- | --- |
| the rollback | failed: unable to unlink old 'sub/a.txt' | done |
| `zz.txt` | put back | put back |
| `sub/a.txt` | as the chapter left it | put back |
| `mod/x`, `zzz.txt` | still there | gone |
| what the next chapter takes for the person's | all three | nothing |

The last line is the harm. The next mark notes down what is in the tree, so no later chapter commits those files and none takes them back.

**One way to open folders.** `/undo` had it since the entry above. It is in `internal/shell/unlock.go` now, and does one thing more: a name that ends in a slash is a folder that goes as a whole. A chapter can run `git init`, and git names only the folder of such a repository. When anything in it cannot be removed, all of it stays.

**What git does not say.** For a folder that is closed, git passes over the files in it, and the rollback said nothing. The files of the mark are looked for first now. A closed folder that holds only new files is still not named: git warns, and nobody reads that.

**What stays is said,** after the gates' own words in `SAGA.md`, or when a stopped chapter is taken up again.

Of 27 breaks, two were not caught at first. One showed a wrong reason in a comment: `git diff` does list a file that kolk may not read. The real reason for `git diff-index` is that `git diff` follows the person's settings for reading, and fails when `diff.orderFile` names a file that is gone. That has a test now. The other is about files that macOS locks, and is caught there. Running that test on the Mac also found a fault in its own clean-up.

Found on the way, and next: a chapter whose model fails half-way, because a provider is busy for one, is not rolled back. Its files stay, the next mark takes them for the person's, and the retry commits only what it did itself.

`make check` exit 0 (7,749 tests; sandbox overhead min 2.4 ms; Intel Mac 238,192 bytes left, Linux 454,494).

## 2026-12-24: what the person did between two attempts at a chapter

This began with a chapter whose model fails half-way, because the provider is busy. The files of that half stayed in the project, the next attempt took them for the person's, and its commit had only what it did itself. Looking for how a stopped chapter is taken up again showed something worse. It goes back to the mark that was taken when the chapter began, and everything since then goes: also what the person has done after they stopped it.

With 1.3.7's own code: a chapter changes `tracked.txt` and makes `first.txt`, and ends. The person makes `notes.txt` and adds a line to `user.txt`. The next attempt makes `second.txt`.

| | stopped, 1.3.7 | failed, 1.3.7 | both, now |
| --- | --- | --- | --- |
| `notes.txt` | deleted | there | there |
| the line in `user.txt` | gone | there | there |
| what the chapter did first | taken back | left, not committed, not said | taken back |
| the commit | `second.txt` | `second.txt` | `second.txt` |

**Two trees.** The mark says how the project was when the chapter began. It says now as well how the attempt left it, as a tree of git, written from an index of its own. At the next attempt the project is written down once more. What differs between the first two is what the attempt did; what differs between the last two is the person's. Only a file in the first list and not in the second goes back. One in both stays and is named, as `/undo` does.

**What is staged** goes back whole when nothing was staged since. Otherwise only the files of the attempt do.

**When nobody can tell,** nothing is touched. A kill leaves no note of the end. Until now that case went back to the mark as well. A file that kolk may not read cannot be compared, and git throws away the trees of a saga that was left for some weeks. In each of these all of it stays, is named, and no chapter commits it.

**A place that is taken.** A chapter removes a folder, the person writes a file of that name. Putting the folder's files back would have git remove theirs. So the way to a file is looked at too, and what is in a folder that has its place.

The person reads it when the attempt ends: what it did so far is still in your files, the next attempt takes that back, commit what you want to keep.

**Three faults in the rollback itself** came to light on the way. The entry above has it ask `git diff-index` for what changed. That also lists each edit that is not staged, whatever is in it, so an older edit of the person could be named as the chapter's. It is `git diff` again, with the two settings that got in its way set aside. `git checkout -- .` wrote the person's own edits anew, with other line endings where the project has rules for those; only what changed is put back now, by name. And a repository that a chapter had made and staged stopped every rollback, because `rm -f` does not remove a folder.

Not done: a turn that a limit pauses goes on by itself when the limit is over. When that turn is a chapter's, the saga does not know of it (read, not run).

Of 45 deliberate breaks, seven were not caught at first. Each showed a case that the tests did not have: a chapter that has committed something itself, which was told that the next attempt takes the rest back, while it does not; a gate that fails, after which nothing is left to speak of; a closed folder, a repository without a commit, the saga's own file when it is in git, and twice what is staged, which the next attempt's commit happened to put right before the test looked. It looks when that attempt begins now.

`make check` exit 0 (7,892 tests; sandbox overhead min 2.2 ms; Intel Mac 217,568 bytes left, Linux 434,014).

## 2026-12-24: a chapter that could not be taken back

A chapter begins with a mark, a commit of the person's files as they are. `git stash create` made it, and where that failed the chapter began all the same, with a note that a rollback would restore tracked files only. That sounds careful, and is not: the tracked files were restored to the last commit, with the person's own edits in them.

With 1.3.7's own code, and a chapter that makes `made.txt`:

| | its gates pass | its gates fail |
| --- | --- | --- |
| a conflict in `user.txt` | committed, with the markers in it | the file is as in the last commit, whatever was resolved so far |
| edits in `user.txt`, and `git add -N own.txt` | both files are in the commit | the edits are gone |
| no commit yet, and `own.txt` | `own.txt` is in the commit | "invalid reference: HEAD", and nothing is taken back |

**Most of these need no refusal.** Git stash cannot work before the first commit, nor with a file that was only announced. Nothing in a mark needs that. `markScript` writes the same two commits, of the files and of what is staged, in a copy of the person's index, so an editor that has locked theirs does not matter either. A saga that begins in a new project has a real mark now.

**What is left is refused:** conflicts, and a file that kolk may not read. It is tried before a plan is asked for, so it costs nothing, and it is no strike. Without a mark nothing is committed or taken back any more.

**In the middle of something.** A merge, a cherry-pick and a revert were refused already. A chapter's commit in a rebase or a bisect ends up on no branch when the person stops that, so those are refused too, and `git am`.

**The words of git.** The saga's tests have a runner of their own, and it put what git says where the session puts "exit status 128". Every message looked right in a test and said nothing to a person: a hook that stops a commit was "commit failed: exit status 1", in 1.3.7 too. The stand-in does as the session does now, and one test goes from the prompt to the message.

Of 37 deliberate breaks, five were not caught at first, all of them about what is staged: an edit that is staged and undone in the file, an ignored file that was announced, one that is gone by the next attempt, one that the person has thought better of, and a mark of 1.3.7. One of these showed a fault: when a file had left the index between two attempts, `git rm --cached` refused to forget it, and kolk said that it could not tell whose work was whose.

Not done, and next: a repository inside the project. When it is at another commit than the one that is staged, git calls it changed whatever it is compared with, so a chapter's commit has it, although the person moved it.

`make check` exit 0 (8,033 tests; sandbox overhead min 2.4 ms; Intel Mac 205,056 bytes left, Linux 413,534).

## 2026-12-24: a repository inside the project, and what git passes over

Git has a submodule as a link to a commit. When it is at another one than the one that is staged, `git diff` lists it, whatever it is compared with. A chapter's commit is made of that list, so it had every submodule that the person had moved. 1.3.7 does that, and when a chapter that fails had moved one, it stays moved and nobody is told.

`differing` asks such a repository where it is and compares that with the commit. What the chapter moved is committed. A rollback leaves it, since the commits in it can be work, and names it. When a chapter had deleted one, git "puts it back" as an empty folder, which is worse than nothing.

**What git add passes over.** While I looked at how git reads a submodule that is not to be watched (`ignore = all`), its newest source turned out to skip those in `git add -u`, since 2.54, and it says nothing. The same function skips what is outside of a sparse checkout, in every version. The mark is made with `git add -u` since the leaf before this one, so the person's edit of such a file was not in it, looked like the chapter's, and was undone when the chapter failed. 1.3.7 does not lose it. What is left over is staged by its name now, as git stash does it.

**Through a link.** The test for that had a row in which a tracked folder is a link by now. After `mv out elsewhere; ln -s elsewhere out` the last commit has `out/a.txt`, and that name leads to a file of the person that git does not have, or one outside of the project. The rollback took it for a new file, because the mark does not have it, and removed it. This was mine too, from the leaf about new files that a chapter had staged, and it was never released. On the way to a commit the same question had git refuse: "pathspec is beyond a symbolic link". 1.3.7 has that one.

The undo was tried with links in the same way, 24 cases, and stays out of them.

The newer git is not here to run. The second step was tried alone, without `git add -u`, and marks the submodule by itself; without its option it does not.

Of 21 deliberate breaks, two were not caught at first, and both lacked a case: a person who has git hide such repositories in every diff, and the empty folder that git makes of one that is gone.

`make check` exit 0 (8,153 tests; sandbox overhead min 2.5 ms; Intel Mac 200,960 bytes left, Linux 409,438).

## 2026-12-24: a chapter outside of the sparse checkout

In a sparse checkout only a part of the files is on disk, and a model can write elsewhere all the same. `git add` treats that in two ways. A new file it refuses, with advice, and the chapter's commit fails after the work is paid for. An edit it leaves out when no names are given: the chapter passes, and its commit does not have the edit. 1.3.7 does both. Since 2.34 it can be told that such files are meant, with `--sparse`, and a chapter's commit, the note of how an attempt ends, and the file that the person had announced all say so now.

With patterns instead of folders, the files at the top are outside as well unless a pattern names them. `SAGA.md` is one of those, so there a saga's first chapter could not be committed at all.

An older git does not know the word and does not need it. There is none here, so a stand-in refuses it, and does not have it in its help, which is where kolk looks.

A file that was not checked out and is put back by a rollback is on disk afterwards, with the text of the last commit. Git calls the tree clean. That stays: to clear it kolk would have to apply the person's patterns again, to all of the tree.

Of 7 deliberate breaks, two were not caught at first, both about the older git. That is why there is a stand-in.

`make check` exit 0 (8,288 tests; sandbox overhead min 2.4 ms; Intel Mac 200,960 bytes left, Linux 409,438).

## 2026-12-24: locked folders in a subagent's tree

The leaf was about a tree that stays on disk. Go's module cache is read only, on purpose, and when a task has put one in its tree, `git worktree remove --force` stops at the first file in it. By then git has forgotten the tree, so nothing would ever have removed it.

A trial with a few kinds of locked folders showed the worse half. For git a folder that it may not read is a warning, and the command succeeds. What a task wrote in a folder with the permissions 000 was not in its patch, and an edit of a tracked file there was not either. The task was reported as completed. 1.3.7 does more: it takes the files that the project has in such a folder for deleted ones, and lands that. Had only the removal been mended, by opening the folders first, the one copy of that work would have been removed too.

So the folders are opened before a tree is landed, and before one is removed: a stopped run is not landed, and a file that the person had elsewhere can be in a closed folder just the same.

What kolk cannot open is somebody else's, as a container that runs as root leaves it. Nobody can tell what is in there, so it is named, and the tree stays. When such a folder can be read and not removed, its files were landed. Git gives up at it, and kolk removes the rest.

Git also refuses trees: one that a person has locked, or one that it does not know. There it has not begun, and kolk removes nothing either. It can tell because git's own folder for the tree is still there.

Of 13 deliberate breaks, two were not caught at first: the tree's own folder named as a closed one in it, and a tree that git never knew, removed all the same.

`make check` exit 0 (8,305 tests; sandbox overhead min 2.5 ms; Intel Mac 196,848 bytes left, Linux 409,438).

## 2026-12-24: who commits a chapter

Git makes no commit when it has no name or no address and may not guess them. A saga learned that from `git commit`, when the chapter had been worked on and its gates had passed. In 1.3.7 that is a failed chapter and a strike.

`git var` answers the question alone. It was compared with `git commit` in eight settings on two versions of git: nothing set, only settings allowed, one of the two missing, an empty one, an author without somebody who commits and the other way around, both, and a date that is none. They agree in all of them. So a chapter does not begin where it could not be committed. That costs nothing and is no strike, the same as for a conflict.

What git says is long, and what is wrong is in its last line. That line is in the message, as it is not always the name.

A signature is not tried. With `commit.gpgSign` and a key that cannot be used the commit fails at the end as before, but to find out would ask for a passphrase at the start of every chapter.

Of 8 deliberate breaks, one was not caught at first: a run that the person stops while git answers, which was told that git does not know who they are.

`make check` exit 0 (8,316 tests; sandbox overhead min 2.4 ms; Intel Mac 196,848 bytes left, Linux 405,342).

## 2026-12-24: a chapter whose model waits

The leaf came from reading: a paused turn goes on by itself later, and a saga does not know of that. A trial in the real session, with a model that runs out of credit in the middle of a chapter, showed more than that.

The session keeps a request that is not done, and refuses any other until it is. To a saga that was a failed chapter. In 1.3.7 the pause is one strike, each `/saga` after it is another without a model being asked, and with the third the saga is blocked. The message under each of them says to include /saga in the next request to retry. After a model that failed it is the same as soon as the next `/saga` has a note, because the note is part of what is asked.

Without a note the words are the same, so the engine went on with the saved request where it had stopped. That is what it should do for a person who resumes. But the saga had taken back the files of that attempt, or, in 1.3.7, left them out of the commit. The chapter was committed without its first half, and called complete.

Three rules come out of it. A model that waits has not failed, so the chapter stays open, as it does when the person presses Esc. A chapter does not begin while the session waits, or while a request of the person's own is saved: that is asked before the saga writes anything. And an attempt that begins anew does so in both places, in the files and in the session. The model still has the old conversation, so it is told that its earlier files may be gone.

A test of the worker alone found a mistake of mine: it would have dropped a chapter that was still waiting, and with it the pause.

Not done here, and next: what `/resume` does with such a chapter.

`make check` exit 0 (8,319 tests; sandbox overhead min 2.4 ms; Intel Mac 192,736 bytes left, Linux 401,246).

## 2026-12-24: a chapter that goes on

A chapter that waited for a limit could be taken up in two ways, and only one of them knew of the saga. `/saga` begins it anew. `/resume`, or the session when the limit lifts, finished the model's work as an ordinary turn: no gates, no commit, and the next `/saga` took back the half from before the pause and left the other one.

The request that the session has saved is now tied to the attempt that it is from, by its ID in the mark. When it is handed back, the saga runs a wake that goes on with it: the model finishes, the gates run, the commit is made.

The hard part is whose the files are. The mark is from before the chapter, and the person has had the project to themselves since, for days perhaps. To go on with the old mark would commit their work, or delete it when the gates fail. A new mark alone would make the first half theirs, and the commit would lack it. So the mark is taken anew, and the files that only the attempt changed are put in it as they were before. A file that both changed counts as the person's, and is named.

The tests found six things that reading had not:

- A chapter that added an ignore rule hid the person's new files from the new mark. When it then failed, the rule went and the files with it. The mark keeps the rules of its moment.
- Those rules may be in a file that is in no commit yet.
- In a project without a commit the question of what is not committed has no answer, and the chapter quietly began anew.
- After the chapter's `git add -A` the person's own new files looked staged, and a rollback left them half so.
- A folder that the person has made in the place of a file was deleted by a rollback. The index names a file there, a folder is there, and the folder was taken for the file. That is no part of going on: 1.3.7 does it too, when any chapter fails.
- A saga that had just used up its strikes still said that `/resume` goes on.

Of the deliberate breaks, ten were not caught at first. Three of them were in code that nothing needed, and it is gone. The others led to a test each, and one of those tests found the folder above.

Trying the ignore rules showed an older fault, in every first attempt, that is next: a chapter that takes a rule out of `.gitignore` has the person's `.env` in its commit, and deletes it when it has staged everything and fails.

`make check` exit 0 (8,618 tests; sandbox overhead min 3.0 ms; Intel Mac 159,376 bytes left, Linux 368,478).

## 2026-12-24: what git ignores is the person's too

A saga's mark listed the files that were not in git when a chapter began, but not those that git ignored. That was no matter as long as git went on ignoring them. A chapter that removed a rule had git see the person's `.env`, and then it looked like a file that the chapter had made. When the gates passed it was in the commit. When they failed, and the chapter had run `git add -A`, it was deleted. 1.3.7 does both.

The leaf before this one had kept the ignore rules of the mark's moment and asked git with those. Listing the ignored files is simpler, and it does not take a file that the chapter made for the person's because an old rule covers its name. The list costs 73 ms for 100,000 files. It is not written into `SAGA.md`: how an attempt ended is noted there already, without such files.

Reading the change again raised a question that the tests had not: a repository inside the project. Git lists it as `in/` when it is not told of it, and as `in` when it is staged. The mark had the first, the rollback looked for the second, did not find it, and removed the repository with its history. That came with the rewrite of the rollback in this series and was never in a release: 1.3.7 leaves the repository there and staged, and has it in the commit as a link when the chapter passes. Two more cases are next to it. A chapter can delete the `.git` in there, and then git lists the files one by one, as if they were new. Or it can run `git init` in a folder of the person's, and then all that is in it is one name that nobody has seen before.

After a commit, what the chapter had staged of the person's is taken out of the index again. The first version of that reset it to the last commit, which is wrong for a key that the person is just taking out of git: the last commit still has it. The second version took `SAGA.md` out as well, when that was there before the chapter. A test from the leaf before found that. And a file that the chapter had staged, and that was gone from the disk by the time of the commit, stayed in the index, for the person's next commit to pick up.

Of the 71 deliberate breaks, five were not caught at first. One was a slip in a test of mine, whose tree was never clean, and one a sentence that no test read. The other three were states that a person can be in and that no test had: a new file that they edit, or make anew, while a chapter waits, and a repository that a chapter stages in its first half and unstages in its second. The tests for those found the file that was staged and gone.

`make check` exit 0 (8,866 tests; sandbox overhead min 2.9 ms; Intel Mac 163,680 bytes left, Linux 376,670).

## 2026-12-24: a chapter that commits by itself

The note said: a chapter whose model commits by itself and then fails leaves its commit in the history. Trying it in a real session showed something worse. The chapter did not fail. A chapter without changes needs no check, and kolk looked for changes in what is not committed. A model that had tidily committed all of its work had none, so the gates never ran, and the chapter was marked as passed. The gate in that trial was `false`. 1.3.7 does the same. It had not come up in the package's tests, because there the saga writes `SAGA.md` for the first time after the mark, and that is a change.

So a commit since the mark is a change. The gates run, and what happens then had to be right in both ways. When they pass there may be nothing left for kolk to commit, which was an error and a strike; now the model's commit is the chapter's. When they fail, the branch goes back as well. The plan has always said that the entire chapter is rolled back. No commit is deleted, and they are named with their hashes, so that work which failed for a small reason can be had back.

A model can do more to a branch than add to it. It can amend the person's last commit, reset to an older one, change to a new branch, rename the one that it is on, or make the first commit of a project. A mark notes which branch the person was on, next to its commit, and a rollback restores both, whatever was done in between.

The race run failed once in a test of a sparse checkout. That was not this change: the test failed in 3 of 25 runs without it and in 1 of 25 with it. It let `git status` decide whether a file counts as checked out, and whether git writes that down depends on the clock. The test says it itself now, and passed 80 times in a row.

What kolk cannot know is who made a commit. If the person commits on that branch while a chapter works, and the chapter fails, their commit is taken off the branch and named like the others. Their edits in that time have always gone the same way.

Of the 24 deliberate breaks, three were not caught at first. Each led to a row in a test: a chapter that did nothing, for which the last commit is not its own; a person who has staged something else; and a chapter that commits on the person's branch and then leaves it.

`make check` exit 0 (9,146 tests; sandbox overhead min 2.7 ms; Intel Mac 155,456 bytes left, Linux 364,382).

## 2026-12-24: what an attempt has committed goes back with the rest of it

The last leaf had a chapter's own commits checked when it ends. This one is about a chapter that does not end: it was stopped, its provider failed, or it waits for a limit. Its files were taken back before the next attempt, and its commits were not. A test said so in its name, "what the attempt committed stands". The reason was a good one, from an older leaf: when the last commit is not where the mark was taken, somebody has committed something, and going back would undo that. kolk could not tell who.

It can, when it notes down where an attempt left the person. That is one line in the mark: a hash of the last commit, the branch they are on, what their own branch has, and which branches elsewhere have the commit. If all of that is the same when the next attempt begins, nobody has done anything with those commits, and they go back with the files. If any of it is different, they stand, as before. Pushing counts as having done something, because to take back what is already elsewhere only makes the two differ. A new branch or tag at the commit does not count: it keeps the commits, and the person's branch can go back all the same. An attempt that was killed notes nothing, so its commits stand.

A chapter that goes on after a limit is the other half. Its mark is made anew, as if it had done nothing yet, and now that includes its commits. So the gates run on both halves, and a rollback takes back both.

The tests are the tables that were there, run again with an attempt that commits. The result has to be the same as without, and that found the rest. A file that the attempt had committed and the person then changed was staged for deletion after the chapter's commit. What an attempt had staged stayed staged when the person staged something else in between; an older test had allowed for that, and does not any more. And a chapter that commits a file and then deletes it again had the deletion missing from its commit, when the person had an edit of their own: kolk compared with the time before the chapter, when there was no such file either.

One case had to be kept out of this. When kolk is stopped while it makes a chapter's commit, git may have made it already. That chapter had passed, and the next attempt would now have taken it back. So a commit that was made counts, and the chapter is done.

Of the deliberate breaks, six were not caught at first, and each led to a test: a commit of the person's on the branch that the attempt had changed to; something of theirs that the attempt had staged, while they staged something else; a file that the chapter had committed and then put back as the person had it; what is staged after a commit during which kolk was stopped; an attempt that only changed to another branch; and a stop before git had made the commit. Two more changed nothing at all, and showed code that was not needed. It is gone, and 32 are left.

`make check` exit 0 (9,758 tests; sandbox overhead min 2.9 ms; Intel Mac 143,136 bytes left, Linux 352,094).

## 2026-12-24: a chapter's own commits have nothing of the person's

kolk makes a chapter's commit with care: only what the chapter changed, and nothing that the person had changed, staged or had git ignore. A model that commits by itself takes none. `git add -A` and `git commit` is what most of them do, and then the person's notes, their half-done edit, and `.env` when the chapter had touched `.gitignore`, are in the history. The gates pass, because nothing is wrong with the code. kolk then took those files out of the index, which left a staged deletion of each and no word on why.

In real sessions with a mock model:

| before the chapter | 1.3.7 | now |
| --- | --- | --- |
| all clean, `.env` ignored, and the chapter removes the rule | `.env` in the commit, nothing said | not in it, named |
| a new `notes.txt` and an edit | both in the commit, and the chapter counts as failed | neither, both named |
| an edit that is staged, and a plain `git commit` | in the commit, nothing said | still staged, named |
| `notes.txt`, and the model pushed | in the commit, nothing said | in the commit, named |

**Why the commit is made again.** The other way was to leave it and say so. But a key in the history is a key that goes out with the next push, and the person would have to know how to take it out. kolk already takes a failed chapter's commits off the branch and names them. This is the same step, and then one commit with the chapter's work. What the model had made of it, three commits with messages of their own for one, is lost from the branch and kept in git for some weeks. That only happens when something of the person's is in there; otherwise the model's commits stay as they are.

**When it is not.** What is pushed is out, and another history here would only make the two differ. A branch that was there before has commits that are not the chapter's. In those cases nothing is touched, and kolk says which files of theirs are in there. To tell an older commit from one of the chapter's, a mark has the time it was taken.

**A file for a while.** A second commit that removes `.env` again does not help, because the first one still has it. So every commit is looked at, and not only the last.

**The index.** After a commit the person's index is now what it was at the mark, for every file that is not the chapter's. Before, only files that were not in git at all were taken out again, and an edit that the chapter had staged stayed staged. Two older tests had an exception for that, and do not any more.

Found on the way: the leaf before this one put the last commit of a mark into a command as it was written in `SAGA.md`. That file comes with a project. With a mark written for it, a line of it was run. It was never released, and a test holds it now.

Of the deliberate breaks, seven were not caught at first. One was a guard for marks of 1.3.7, which never get here, and the guard is gone. One was aimed at a test without the case, and another test had caught the same break. The other five led to tests: `SAGA.md` that was there before, a first commit on another branch, a file that the person made while the chapter waited, and a mark that somebody has written, in two places. Reading the code again found a chapter that only goes back to an older commit: it would have been told that it had committed something of the person's. All 37 are caught now. Two shuffled `-race` runs of saga (344 s) and cli (63 s), no race; `GOOS=windows` and `GOOS=darwin go vet`. After those runs one line changed, because the linter had found an error that was dropped; the tests of what a chapter commits ran twice more under `-race`, and all of `make check`.

`make check` exit 0 (10,095 tests; sandbox overhead min 3.0 ms; Intel Mac 130,848 bytes left, Linux 339,806).

## 2026-12-24: the commits from before a chapter stay on the branch

A model that wants to begin anew runs `git reset`, and one that has counted wrong runs it once too often. In real sessions with a mock model, with a commit "two" of the person's on the branch:

| the chapter | 1.3.7 | now |
| --- | --- | --- |
| `git reset HEAD~1` | "two" is gone, its file is in the chapter's commit | "two" is on the branch, the chapter's commit is on top |
| `git reset --hard HEAD~1` | "two" is gone, and its file too | "two" is on the branch, and the chapter's commit removes its file, where it can be seen |
| the same, and a commit of its own | "two" is gone | the same, and "two" is named |
| `git commit --amend` | "two" is replaced | the same, and "two" is named |
| `git checkout -b other` | on `other`, nothing said | the same, and said |

**Why not always put them back.** Going back and making nothing in its place is never a chapter's result: what it wants to undo it can undo in its own commit. So the branch goes forward again. A squash or a rebase of commits can be the very thing that was asked for. To undo that would make the chapter pass and its work disappear. So kolk leaves it, and names the commits that are not on the branch now, with where they still are.

**The index.** After a `git reset` the index has the older commit. A file that git ignores, and that had been added by force in the commit that went, would be deleted by the chapter's commit: `git add -A` passes over it. So what was only in those commits goes back into the index first.

**Found by the table.** The tests take the twenty states that a person's files can be in. With a file staged as new, `git reset HEAD~1` put that file into the chapter's commit. It has nothing to do with going back: a plain `git reset` does it. The file is then not in the index, so git calls it deleted when it compares, and new when it lists what it does not know. kolk believed both. It looks at such a file with an index that has it now, and then git says that nothing has changed. A first version did that for every file that is not in the index, and older tests stopped it: a chapter may take a file out of git, and a branch that begins anew has nothing in it.

**Tried and left out:** a copy of one ready repository for each test, in place of making it with five calls of git. The saga's tests take 155 seconds with it and 165 without, on two processors at low priority. The time goes into git, for some thousands of cases, and that is what they are for.

Of the deliberate breaks, six were not caught at first. Two showed a condition that nothing needs, and those are gone: git leaves a file that it knows alone when `git add -N` names it, which was tried with two versions of git. Four led to tests: a file that the person had staged and the chapter unstaged and then changed, the same after the chapter had committed it, a folder that the chapter put in its place, and a chapter that goes to an older branch and deletes the person's. All 23 that are left are caught. Two shuffled `-race` runs of saga (366 s) and cli, no race; `GOOS=windows` and `GOOS=darwin go vet`.

`make check` exit 0 (10,234 tests; sandbox overhead min 3.7 ms; Intel Mac 122,656 bytes left, Linux 331,614).

## 2026-12-24: edits that a chapter threw away are named

The last entry left one thing that was read and not run. In real sessions with a mock model, with an uncommitted edit of the person's in `user.txt`:

| the chapter | 1.3.7 | now |
| --- | --- | --- |
| `git checkout .`, or `git stash` | the edit is gone, nothing said | the file is named, with the command that brings the edit back |
| `git checkout .`, with half of the edit staged | the staged half is in the chapter's commit | it stays out, and staged; the file is named |
| `git clean -fd` | `SAGA.md` is gone, and the chapter cannot be committed | it is committed |

**Why kolk does not put them back.** After `git reset` it puts the person's commits back on the branch, so why not the edits in the files? A chapter that is asked to move a function out of a file that the person has changed leaves that file as it is in the last commit, just as `git checkout` does. With the old text beside the new place the program does not build any more, and that would be after the checks have passed. Nobody can tell the two apart from the files. The edits are in the mark, which git keeps for some weeks, so one line is enough to have them again.

**How they are found.** A chapter that writes a file seldom writes what was there before. So a file is looked at when the person had changed it and the chapter has changed it too. When it is as in the last commit, as in an older one that the chapter had gone back to, or as it was staged, then it was not written but put back. The tests run the command that kolk prints and compare all files with those of before, with what is staged as well where the chapter did not touch that.

**Found by the table.** `git add -N` only tells git that there will be a file. `git checkout .` then makes that file empty, and an empty file was in the chapter's commit. It is recognised by having nothing in it, and stays out.

**`SAGA.md`.** It is not in git before the first chapter is committed, so `git clean` deletes it like any other new file, and `git add SAGA.md` then failed. kolk writes it again right before the commit, because a repair or a check can delete it too. It says that the chapter is being worked on, as it did before: when kolk is killed at that moment, the next wake finds an attempt that has not ended.

Of the deliberate breaks, five were not caught at first. One showed a condition that nothing needs, one had been run with the wrong test, and three led to more chapters in the second table. All 21 that are left are caught. Two shuffled `-race` runs of saga (397 s) and cli, no race; `GOOS=windows` and `GOOS=darwin go vet`.

`make check` exit 0 (10,375 tests; sandbox overhead min 2.7 ms; Intel Mac 114,400 bytes left, Linux 327,518).

## 2026-12-24: a mark has the person's files that git does not have yet

A file that the person wrote this morning and has not added to git is in one place only. A mark had its name, so that no rollback removes it, and not its text. In real sessions with a mock model, with such a `notes.txt`:

| the chapter | 1.3.7 | now |
| --- | --- | --- |
| `git clean -fd`, and its check fails | taken back, and `notes.txt` is gone | `notes.txt` is there again |
| writes over it, and its check fails | taken back, with the chapter's text in it | the person's text is there again, and the chapter's has a copy |
| writes over it and nothing else, and its check fails | the check is not run, and the chapter passes | the check runs, and the chapter is taken back |
| deletes or changes it, and passes | nothing is said | it is named, with the command that brings it back |

**Where the text goes.** Into git's own store, as a tree that no commit has, beside the mark's commit of the other files. Git clears both away after some weeks. The usual way there, `git add`, holds what git makes of a file: with `* text=auto` a file with other line endings does not come back as it was. So kolk makes a small folder that git takes for a repository, with the person's settings and with no conversion, and removes it again. It takes 12 ms with a few files. For 90 MB it is 2.4 seconds the first time, and 0.3 after that, on two processors at low priority. What is larger than 10 MB, or comes after 100 MB, is not copied. When a chapter deletes such a file kolk says that it has no copy.

**Why a rollback may write over a file.** The person can have edited `notes.txt` while the chapter ran, and nobody can tell that from the chapter's own work. With the files that git has it is the same, and there the rollback has always written. But those are often in a commit as well, and these are nowhere else. So what is written over gets a copy too, and kolk prints the command for it. When it can keep no copy, because the file has grown too large for one, the file stays and is named.

**Found by the tests.** A chapter that goes on after a pause has a new mark, taken with its own files in the tree. Those are taken out of the list of names, and were still in the tree of texts: the rollback removed them and put them back again. It goes by the list now. The tests also showed that a rollback deletes a repository of the person's that the chapter had moved to another folder: in its new place it looks like the chapter's. That is as old as the rollback itself, and one of the next steps.

Of the deliberate breaks, nine were not caught at first. One showed a setting that nothing needs, and eight led to more cases. All 29 that are left are caught. Two shuffled `-race` runs of saga (458 s) and cli, no race; `GOOS=windows` and `GOOS=darwin go vet`.

`make check` exit 0 (10,701 tests; sandbox overhead min 3.2 ms; Intel Mac 93,824 bytes left, Linux 307,038).

## 2026-12-26: the next attempt finds the files that git does not have

Since the leaf before this one a rollback puts back the person's files that git does not have yet. A rollback is for a chapter whose checks fail. A chapter can also end in the middle, when its model fails, when the person stops it or at a limit, and then the next attempt takes back what the last one did. That one passed over such files. Real sessions with a mock model, where a chapter writes over `notes.txt` and deletes `todo.txt`:

| the chapter | 1.3.7 | now |
| --- | --- | --- |
| its model fails | nothing is said of the two | both are named, with the commands that bring them back |
| its model fails, and `/saga` again | the chapter's text, and no `todo.txt` | both as the person had them |
| a limit, `/resume`, and its check fails | the check is not run; the chapter's text, and no `todo.txt` | both as the person had them |
| a limit, `/resume`, and it passes | no check and no commit; nothing is said | both are named, and are not in the commit |

**Whose change is it.** Days can be between two attempts, and `notes.txt` can be different again by then. So how an attempt leaves these files is noted down when it ends, as a second tree of git. From the three (at the mark, at the end of the attempt, now) kolk knows what the attempt did and what came later. The first goes back. A file with both stays and is named. When kolk was killed there is no second tree. Then nothing goes back, and all that are different are named with the command that brings them back.

**One that goes on** gets a new mark, which has the files as they were before the attempt began and not as it left them. Otherwise its rollback would bring back the chapter's own text.

**Found by the tests.** Mostly the only file that git does not have is the saga's own `SAGA.md`. A mark has no tree then, and an earlier state of this change compared the empty name with a tree, failed, and so took nothing back at all of a stopped attempt. No table had that case, and it is the most common one. The other: an attempt that had only deleted a file of more than 10 MB, of which there is no copy, ended without a word.

Of the deliberate breaks, four were not caught at first. One had been run with the wrong test, and three led to more cases. All 25 are caught. Two shuffled `-race` runs of saga (519 s) and cli, no race; `GOOS=windows` and `GOOS=darwin go vet`.

`make check` exit 0 (10,851 tests; sandbox overhead min 2.9 ms; Intel Mac 81,472 bytes left, Linux 290,654).

## 2026-12-26: green here and red on GitHub

`main` went to `7de893b`, 23 commits, and CI ran with git 2.56.1. What had failed for `52cf204`, where git's complaints were read as a part of its answers, passes. Two other tests failed. On the Mac there, two packages did not end in ten minutes as well; that is the next step.

**Who commits.** A saga asks git who makes the commits before it asks a model for anything. A test for the planner makes a repository with no name and address in it. Where the name of the machine has a domain, git makes an address out of that and the user's name. GitHub's Linux machines have none, so git says that it does not know, and the saga rightly stopped. The test sets both now. So that the next one is seen here, `scripts/test.sh` runs with one git setting, that git may not guess, and with none of the person's own. With the old test it now says what CI said. All packages were run like that, and nothing else failed.

**The session that had ended.** A test writes 200 times into the terminal interface to see that it draws only a few times. Its only key is the one that ends the session, and the writes went on beside it. With the race detector on a busy machine the session had ended before the first one. With a pause of 200 ms before the writes it fails every time. The writes are made in `Ready` now, which kolk calls before it reads the first key. Two breaks of the drawing itself, no pacing and nothing drawn at the end, are both caught.

No production code changed. `make check` exit 0 (10,851 tests; sandbox overhead min 3.9 ms; Intel Mac 81,472 bytes left, Linux 290,654). Shuffled `-race` runs: the session tests twenty times, tui and cli twice.

## 2026-12-26: fewer programs to start

On GitHub's Mac two packages were stopped after ten minutes, which is what Go gives the tests of one. A longer limit alone would have hidden why. So every start of git was counted, on Linux with both packages beside each other:

| package | git started before | now |
| --- | --- | --- |
| `internal/engine/saga` | 337,190 | 281,256 |
| `internal/checkpoint` | 50,778 | 32,057 |

A git takes 5 to 8 ms to start on a Mac. Turning off what it writes through to the disk changed nothing.

**What kolk did itself.** For each of seven things that can be under way, a merge for one, a saga started a git to ask where that is noted down. It asks once now, for the folder. Where the repository keeps its things was four questions and is one. A new snapshot store had twelve settings and a git for each; they are written into its file in one go. For a person that is 23 ms and not 93 before the first turn on this Mac, against the code of yesterday; 1.3.7 had fewer settings.

**What can go wrong with that.** One answer for four questions is split into lines, and the name of a folder can have a line end in it. Then kolk asks one by one, as before. In the file with settings, a quote or a backslash in a name means something. Both are in a table of six places where a repository can be. One deliberate break was not caught at first: without the setting for longer hashes the files still came back, but their objects were of the wrong kind for the repository. The test compares the length now. All 14 are caught.

**The tests** make their repositories with two commands less each. A sample of the saga's takes 124 s here and not 150. How long the two packages take on GitHub's Mac is not known before it has run them, so the limit is thirty minutes now, for a test that hangs.

**The child that was never killed.** One more test had failed there: a child that writes a line which is too long has to be killed, and "the killed child never exited". The test waited ten seconds for that line, which has 17 MB. Kolk reports the line only when the child is gone, so that message can only come when the wait has ended first and nobody has killed anything. The times say so as well: ten seconds, five more, and the five that closing it takes are the 20.01 of CI. With a child that begins late the old test says the same here. A first try, with a wait of a millisecond, did not: the line came in the five seconds after it. The test waits two minutes now, and says so when it is the wait that ended. Kolk itself did nothing wrong.

Two shuffled `-race` runs of saga, checkpoint, shell and cli, no race; `GOOS=windows` and `GOOS=darwin go vet`. `make check` exit 0 (10,861 tests; sandbox overhead min 2.6 ms; Intel Mac 77,408 bytes left, Linux 286,558).

## 2026-12-26: a chapter that moves a file

A chapter that fails is taken back, and every file that was not there before is removed. A file that the chapter has moved is one of those. Real sessions with a mock model, where a chapter moves `.env` to `config/env`, a picture into the project, another one over `user.txt`, and a repository to another folder:

| the chapter | 1.3.7 | now |
| --- | --- | --- |
| its check fails | all four are gone, and nothing is said | the first two and the repository stay and are named; `user.txt` is back, with the command that brings the picture back |
| its model fails, and `/saga` again | nothing is taken back: `user.txt` has the picture in it, and nothing is said | the same; of the repository it says that you may have changed it |
| a limit, `/resume`, and its check fails | the check is not run, and nothing is taken back | the same; the repository counts as yours |

**How kolk can tell.** A file keeps its date when it is moved. A chapter writes nothing that is older than itself, so an older file was moved, copied with its date, or unpacked. When its text is in the mark, or in a file of the person's that is still there, it goes as before: a file of git that was moved comes back under its own name, and two of it would be wrong. Git may have the text with other line endings than the disk, so git is asked as well. Of a repository the dates in it count, but for its objects, which a clone shares with where it is from. What npm, Python or Composer install has old dates too, and goes.

**Where it was lost besides.** The removal was not the only place. When git puts a file back it deletes what is there, also a whole folder that has the file's name, or a file that has the name of one of its folders, and ends with exit 0. So the picture is copied into git first, and when there is no copy, of a large file for one, the file is not put back.

**Said once.** The real sessions showed two sentences that were not true after a rollback: that the chapter's work is still in the files, and that the next attempt takes it back. What stays is noted down as the person's now.

**A hole, closed before it was committed.** The mark is in `SAGA.md`, which anybody can have written, and the name of the tree in it went into a command unchecked. A test with a command in that place showed that it ran. It is refused now, and the test stays.

**Not recognised:** a copy with a new date of which the original was deleted, but for a repository. An empty file goes.

Of the deliberate breaks one was not caught at first, a repository from outside of the project; it has a case now. A first run of them was worth nothing, because one test failed without any break. All 30 are caught. Two shuffled `-race` runs of saga, shell and cli, no race; `GOOS=windows` and `GOOS=darwin go vet`. `make check` exit 0 (10,969 tests; sandbox overhead min 3.1 ms; Intel Mac 52,368 bytes left, Linux 257,886).

## 2026-12-26: a key under another name

Git ignores `.env`, so no commit of a saga had it. A chapter that gives its text another name got around that. Real sessions with a mock model, where a chapter moves `.env` to `config/env` and copies `dump.sql`, which is ignored too, to `data.txt`:

| the chapter | 1.3.7 | now |
| --- | --- | --- |
| passes | both are in its commit, and nothing is said | neither is; both are named with where they are from |
| commits by itself | both are in that commit, and nothing is said | its work is committed again without them, and the old commit is named |
| waits for a limit, and `/resume` | the model finishes it like any other request, and nothing is committed | as when it passes |

**By the text.** When a chapter begins kolk notes the size and the date of each ignored file, and of small ones the hash of the text. A file of the chapter's with one of those stays out, unless the last commit has that text already. All of it is in memory: whoever has the hash of a short key can try keys until one fits. For a chapter that goes on after a limit the names are in its mark, and a test looks that no hash is.

**The first state of this was wrong.** Everything that git ignores counted as the person's, also what a chapter had just built. A chapter that goes on, a second attempt, or the next chapter could not commit `docs` when that was a copy of `dist`. 88 cases of a test that was there already failed. Now `SAGA.md` says when each attempt was at work, and what was written in such a time counts as built. A key that the person writes between two chapters is still theirs.

**Lost on the way to the file.** The times were a field of the saga first. `SAGA.md` has a line for each thing that it knows, and a new field is lost without a word. The test reads the file back between two chapters, as a new session does, and saw it.

**What it takes.** 0.1 s for 100,000 ignored names on this Mac: at most 20,000 are looked at and 1,000 are read, those in the fewest folders first.

Of the first 30 deliberate breaks eight were not caught or did not build, and nine of the next. Five of them were code that is not needed, and that is gone; the others have a test now, but for one that only saves the reading of a large file. All 39 that are left are caught. Two shuffled `-race` runs of saga and cli, no race; `GOOS=windows` and `GOOS=darwin go vet`. `make check` exit 0 (11,033 tests; sandbox overhead min 3.2 ms; Intel Mac 19,088 bytes left, Linux 229,214).

## 2026-12-26: 205 KB from two lines

The README promises 11 MiB, and an Intel Mac's binary had 19,088 bytes left. Since December 23 a release compiles kolk's own packages with `-l`: a small function is called, and not copied into each place that calls it. The packages of Go were compiled as usual.

What each of ten of them gives on its own, in bytes: `crypto/tls` 114,720, `net/http` 86,464, `math/big` 32,768, `fmt` 28,608, `reflect` 28,320, `net` 16,400, `crypto/x509` 12,224, `encoding/json` 7,744, `encoding/asn1` and `os` nothing. The first two are taken. `fmt`, `reflect` and `encoding/json` are in every event, and the rest is small.

What it costs, over TLS on one machine, the best of four runs of each, in turns:

| | HTTP/1.1 | HTTP/2 |
| --- | --- | --- |
| a connection | +0.4 % | +1.2 % |
| a small request | +7.5 % (3 microseconds) | +16.7 % (8 microseconds) |
| a stream of 2,000 events | +8.1 % (0.5 ms) | +3.8 % (0.5 ms) |
| 16 MB | +2.8 % | +3.1 % |

A model takes some hundred milliseconds to begin.

kolk's whole suite passes with all the flags of a release, and Go's own short tests of the two packages pass when they are compiled like that. Nine tests of `crypto/tls` failed at first. They were run from kolk's folder, and `go 1.25.0` in its `go.mod` leaves out two ways to exchange keys that are new in Go 1.26. The same nine fail there without the flag, and none fails in Go's own folder with it. `make check` exit 0 (11,033 tests; sandbox overhead min 2.8 ms; Intel Mac 224,384 bytes left, Linux 438,110).

## 2026-12-26: An edit that is gone beside new lines

A chapter that wants to begin anew runs `git checkout`, and the person's edits that were in no commit are gone. Since December 24 kolk names them, when the file is as in a commit again. When the chapter then wrote a line of its own in the file, it was as in no commit, and nobody said anything.

Git says at which lines two texts differ. For each change of the person's kolk asks two things now. Are the old lines there again, so that the file does not differ from the commit at that place? And are the person's lines out of the file, so that it differs there from what they had? Each alone is wrong. A chapter that writes in the person's own lines takes them out, and has not thrown them away. And in a file with repeated lines git has a choice of where to show an insertion, so the first alone would have named 186 of 1,445 random files in which the chapter had not touched the person's lines. Both together named none.

The two questions do not have the same measure. For the first, a change right beside the person's counts as in the same place, because git shows both as one. For the second it does not: with that, ten of the 1,445 were named.

The file has lines of both now, so kolk does not offer `git restore`, which would take the chapter's out. It gives a `git diff` that has the person's in the lines with a minus. Where the chapter has written in the place of a change, or right beside it, kolk cannot tell, and says nothing.

Eight of the first eighteen deliberate breaks were not caught, and tests were added for them. In three real sessions with a stand-in model (its check passes, it commits by itself, it waits for a limit) kolk names the file, and 1.3.7 does not. `make check` exit 0 (11,065 tests; sandbox overhead min 3.3 ms; Intel Mac 207,584 bytes left, Linux 429,918).

## 2026-12-26: A file that is read line by line

This began as a small thing. When a chapter fails, the next attempt was told that an earlier one "did not succeed", and not why, although the chapter keeps the reason. After a restart no conversation has it either.

The reason goes into `SAGA.md`, and that is where it was lost. The file is read line by line, and each line begins with what it is. What a gate said was written as it came. Of a failed test only the first line came back. A line `## Failures` began a new section, so the chapter's mark and all chapters after it were gone. A line `- **Status**: done` was the chapter's status. No test had to be malicious for that: many print headings.

The person's goal is in the same file. "Build the app", a list below it, `/saga`: the first chapter had all of it, and each one after that only "Build the app". 1.3.7 then said that the saga goes on with a note, when it was given the same words again.

Lines after the first stand four spaces in now, and what stands in is never read as a heading or a field. An empty line stays empty, because some projects refuse a commit with spaces at the end of a line. A file that 1.3.7 wrote is read as far as it can be: a line that is nothing of the saga's own belongs to the text before it.

What a gate says can be a megabyte. The repair was asked all of it, which is more than many models take. It is at most 12,000 bytes for each gate now: a third from the beginning, where a compiler says what does not build, and the rest from the end, where a test run says what failed. The commit of a chapter that passes does not have the words of the attempt that failed.

Of the first thirty deliberate breaks five were not caught and one did not build. That one was for a line which put the old reason back after the commit was made: nothing needs it, so it is gone. The first comparison with 1.3.7 proved nothing for the gate, because the gate itself had a syntax error; its output is in a script of its own now. `make check` exit 0 (11,073 tests; sandbox overhead min 2.9 ms; Intel Mac 203,424 bytes left, Linux 421,726).

## 2026-12-26: A page that people can edit

Plan 10 calls `SAGA.md` human-editable. kolk read the fields that it knows and wrote the file anew from them, so everything else was gone at the next wake: a note below a chapter, the points below a criterion, a section with links. A list inside "Open Risks & Notes" came back flat.

A line that is not the saga's own is kept now where it stands: below its criterion, in its chapter, or in its section. The order within a chapter can change, because the fields come first. A section of the person's own comes after the one of the saga's that it stood behind. It cannot come between two chapters, or the next chapter that kolk adds would be in it.

"Open Risks & Notes" had a field of its own in the code. kolk never writes one and never reads it for anything, so the field is gone and the section is the person's like any other. That was less code than to keep the lists in it whole.

A chapter that a person had added by its title had no status, and no status was not one that is worked. 1.3.7 asked the model what comes next, and when that said nothing, the saga was complete, with the person's chapter still in it. Such a chapter is pending now, and the model is told what stands below the title.

The real session found what no test had: kolk said that the chapter had "taken out changes of yours" in `SAGA.md`. That was kolk itself, which had written the file anew with the person's notes in it. The check is from this morning and was never released.

Of the first thirty deliberate breaks eleven were not caught and one did not build. Two of those, and one more in the next round, were for code that nothing needed, which is gone; for the others there are tests now. `make check` exit 0 (11,078 tests; sandbox overhead min 2.8 ms; Intel Mac 199,104 bytes left, Linux 413,534).

## 2026-12-26: Two who write in one file

kolk read `SAGA.md` when a wake began and wrote it from memory at least twice after that. A chapter can take an hour, and whatever a person wrote into the file in that hour was gone.

kolk now reads the file before it writes it. The difficulty is that two can have changed it, the person and the chapter's model, and the file does not say which. So the rule goes by what a change can do. A note, a criterion or a new chapter does no harm, whoever wrote it, and is taken. The goal, the limits and what is met decide when the saga ends, so they count only between two chapters, and kolk says that it did not take them.

Lines that are gone were the other question. A person deletes a note; a model writes the file anew and leaves the notes out. When nothing new came with it, the old lines stay, because a line that comes back is a smaller loss than one that does not. When there are new lines too, it is an edit, and the ones that are gone are named.

A `git checkout` or a `git stash` in a chapter puts an old `SAGA.md` back, which looks like an edit that removes the latest note and brings back an earlier one. Git knows it: the text is in a commit from before the chapter. An editor that was open since before has an old file as well, but with the new note in it, and that is in no commit.

A rollback had put `SAGA.md` back with the other files, and kolk wrote it anew right after. That would have undone the edit, so a rollback leaves it alone now.

Of forty deliberate breaks eleven were not caught at first and two did not build. For each there is a test now. `make check` exit 0 (11,137 tests; sandbox overhead min 2.9 ms; Intel Mac 186,640 bytes left, Linux 401,246).

## 2026-12-26: What a limit counts

A saga works on fifteen chapters at most, unless its file says otherwise. The check compared that with the number of chapters in the file. While kolk plans one chapter at a time the two are the same, except at the end: the fifteenth is in the file as soon as it is planned. When it failed, the next request found fifteen and stopped, and the chapter was never tried again.

It showed when people could add chapters themselves. Somebody who writes down fifteen steps and asks kolk to begin was told that the limit is reached.

The limit counts the chapters that are over now. A failed one is not over: three failures in a row end a saga, and so does the money.

A test had held the old behaviour, with three written chapters, a limit of two and none worked. Its name says what it is for, that a run stops at the ceiling, and it still does, after two.

The message at a limit was the other half. It gave the number and nothing else, and each request after it ended with the same line. It names the line of `SAGA.md` that has the limit now, in the words that are in the file. A test holds the two together.

Ten deliberate breaks, each caught. `make check` exit 0 (11,140 tests; sandbox overhead min 2.7 ms; Intel Mac 182,544 bytes left, Linux 401,246).

## 2026-12-26: A word that kolk does not know

A chapter in `SAGA.md` has a status, and a person who writes one down writes `todo`, `Pending` or `done`. None of those was a status to kolk. Such a chapter was not worked and not mentioned, and when the planner had no more ideas, the saga was called complete.

Two of the three are easy: capitals do not matter now, and `done` is `completed`. The rest is not. `todo` asks for work and `later` asks for none, and a list of such words would be a guess with somebody's money. So a wake that finds one ends at once and says which chapter it is and what can be written instead. It costs nothing, because no model has been asked by then.

That is a stop where there was none. A saga with `skipped` in it used to go on, and now it asks once. `aborted` is the word for that, and the message says so.

`verifying` is a status that kolk itself gives a chapter while its gates run. In a file it can only mean that kolk was stopped there, and it was passed over like the others. It is worked again now.

Eighteen deliberate breaks, each caught; one of them only after a chapter with the name of another was in a test. `make check` exit 0 (11,145 tests; sandbox overhead min 2.8 ms; Intel Mac 174,288 bytes left, Linux 393,054).

## 2026-12-26: Paused

The status of the whole saga had the same gap as that of a chapter. Only `completed` and `blocked`, written as kolk writes them, ended a saga. Somebody who wrote `paused` found that the next request worked on it and spent money, and somebody who wrote `Done` could not begin a new one: their next goal was taken for a note to the old saga.

It is read the same way now, and with a word that kolk does not know nothing is worked until a person writes one that it does.

Two mistakes of this day came out with it. A real session ended a saga, and kolk said that a person had changed the status. It had done that itself: the file still had the old word when it looked for edits. And an edit that was made while the next chapter was planned was said twice, because kolk looked at the same file two times before it wrote it. Neither was in a release. The first came from a session and not from a test, so there is a test for the end of a saga now, for both ways in which one ends.

The first full run of the tests was red. Five tests had `in_progress` with an underscore as the status of their saga, which kolk has never written, and nobody had noticed because nothing looked at that word. They have kolk's own word now, and the underscore is understood too, since a person can write it as easily as a test did. Only the tests of this change had been run before that, and not the whole package.

Fourteen deliberate breaks, each caught. `make check` exit 0 (11,151 tests; sandbox overhead min 2.8 ms; Intel Mac 174,272 bytes left, Linux 393,054).

## 2026-12-26: What cannot be put back can still be said

kolk copies the person's new files before a chapter begins, up to 10 MB for one. A database or a recording is larger. When a chapter deleted such a file, kolk said so, and when a chapter wrote to it, kolk said nothing.

It cannot have the old text. It can know that there was one: the size and the date of a file cost nothing to note. So it says that the file was written to and that it stays like that. It does not say that the chapter did it, because a server of the person's may have the same database open.

A chapter that waits for a limit needed care. The size and the date are taken again when it goes on, so what the person writes in the meantime is not held against it.

The real session found one mistake that no test had: a chapter that fails is taken back first and noted down afterwards, and both said it. There is a test for that now. One condition turned out to do nothing but harm. It was there to protect a repository that had been moved in, no test could show that it did, and without it kolk also notices a file in the place of a repository.

The first full run was red, for a test and not for kolk: it made a commit in a repository inside the project and gave it no name to commit by. The tests are run without the settings of whoever runs them, so that this shows here and not on another machine.

Twelve deliberate breaks, each caught. `make check` exit 0 (11,187 tests; sandbox overhead min 3.1 ms; Intel Mac 170,176 bytes left, Linux 388,958).

## 2026-12-26: What is borrowed can be taken away

The snapshots are cheap because they borrow. What git has already is not copied, and a first snapshot of a large project takes milliseconds. The plan calls that a trick, and it has a price that nobody had looked at: what is borrowed belongs to somebody else.

Git removes what nothing leads to. An edit that is staged is safe for as long as it is staged. When a turn stages another one in its place, the first has no owner any more, but for a snapshot that git knows nothing of. `git gc` leaves such a thing alone for two weeks. With `--prune=now` it goes at once, and a model that tidies up may well say that.

Then `/undo` did the worst it could: it removed the file, looked for the old text and found none.

So there are two answers. The store has copies of its own of what is in a snapshot and not in the last commit, which is little, and is copied once. And an undo looks first. A file whose text is gone stays as it is, the others are put back, and kolk says which one it was.

The breaks showed that the tests were kinder than they looked. Seven of nineteen were not caught at first. One passed on the build machine and failed on a Mac: git looks again into a file that is as new as its own list, and so it found by accident what the test had taken away. With an old date on the files that does not happen.

What is in the last commit is still only borrowed. To lose that takes an amended branch, an empty reflog and `--prune=now`. kolk then says that it cannot read the snapshot, and nothing is touched.

Nineteen deliberate breaks, each caught. `make check` exit 0 (11,335 tests; sandbox overhead min 3.1 ms; Intel Mac 161,968 bytes left, Linux 380,766).

## 2026-12-26: A note that nobody can clean away

The leaf before this one asked what `/undo` does when git has cleaned up. A saga has the same question, and the answer was worse. What a saga notes down of the person's files when a chapter begins is made of git objects too. No branch leads to them, so to git they are rubbish.

A chapter that ran `git gc --prune=now` could not be committed any more, and not be taken back. The person's edit that it had written over was in the note, and only there.

There are two ways to have git keep something. The usual one is to give it a name, a ref. That is one command, and it survives everything. It is also in `git log --all`, and when I pushed everything to another repository with `--mirror`, the person's uncommitted edit and their draft were there. Nobody who starts a saga has agreed to that.

The other way is what a fetch does while it runs: the objects go into a pack, with a small file beside it that says to keep it. I tried seven ways of cleaning up, and it stayed through all of them. It has no name, so nothing shows it and nothing sends it. When the chapter is over the small file goes, and git does with the pack what it does with anything else.

The first version was right and slow. Asked for a tree without the last commit, git leaves out nothing, and packs the whole project: 1.7 seconds for 20,000 files. When the tree of that commit is named as well, the pack has only what is different, in 40 to 70 milliseconds.

21 deliberate breaks, each caught. The one that was not at first was a repository without a commit. `make check` exit 0 (11,433 tests; sandbox overhead min 2.9 ms; Intel Mac 157,872 bytes left, Linux 376,670).

## 2026-12-26: The housekeeper nobody called

Plan 32 says that there is no garbage collection in the store of the snapshots, because nobody can see it there or has asked for it. There was. Git starts it by itself after a commit, once a repository has some 6,700 loose objects, and the first snapshot of a project with thousands of files that are in no commit has that many.

I expected lost undos and found none. With a clean-up of the store before every turn and every undo, three tests of `internal/checkpoint` failed, and those three look at the store's own files. Every other undo came out the same.

What I did find is smaller. On this Mac, one snapshot that came while git was packing, or just after, took 4.6 seconds, where the others take 0.15. And a store that was deleted while git was at work in it was not gone: in two of six tries a part stayed, because git went on writing there. The same commit begins the tree of a subagent, and that one had git tidy up the person's own repository.

Two settings turn it off, one for a git before 2.29 and one for those since. It costs disk. The store of 12,000 files with a few bytes each takes 49 MB, a block for every file, where a pack takes 1.7 MB. Snapshots are no slower for it, and the store goes when the session goes.

5 deliberate breaks, each caught. `make check` exit 0 (11,435 tests; sandbox overhead min 3.4 ms; Intel Mac 157,840 bytes left, Linux 372,574).

## 2026-12-26: Having it is not the same as being able to read it

Before an undo writes over a file it asks whether the store has what goes there. That was an earlier leaf of today, and it asked the wrong question. Git answers from the first line of an object. I cut one in half, and git said that it had it, with the right size.

A checkout does things in this order: it removes the file, reads the text, and writes it. When the text ends too early git stops, and the file is gone. In a real session 1.3.7 did that, and the other file of the turn was not put back either.

So git reads every text to its end first, and nobody keeps what it read. It stops at the first one that it cannot read on, so kolk asks again for those after it. For an undo of 3,000 files that is a quarter of a second.

Then a test showed something that I had not asked. The turn had moved the file, and the text in the store was damaged. The undo said that it could not put the file back, which is right, and removed the one that the turn had made, which was the only good copy left. It was the same without any damage, after git had removed the text and the copy was more than a second old. That file stays now and says why.

20 deliberate breaks, each caught. Three were not at first: two needed a test, and one showed a line that nothing needed. `make check` exit 0 (11,543 tests; sandbox overhead min 3.0 ms; Intel Mac 153,632 bytes left, Linux 364,382).

## 2026-12-26: A name with no room left

This one had been on the list as something that I had read and not run. A file is written under a temporary name first, and then it takes its own. The temporary name was made from the whole of the other, with a dot, two numbers and an ending. A system takes 255 bytes, so for a file with 230 there was no room.

It was easy to run and it was true. In a folder without git, 1.3.7 says "file name too long", and the undo is over. In a repository git writes most files, and kolk only those that both had changed or that git ignores.

The temporary name begins with 64 bytes of the other now. That is enough to see whose it is, when a crash leaves one. The cut is never inside a letter, because a Mac does not take such a name.

My first line for the changelog said that it happened to files that git ignores, or that both had changed. That is this version, which nobody has yet. In the real session 1.3.7 did not fail in a repository, because it puts the whole tree back with git, and it did fail without one. The line says that now.

5 deliberate breaks, each caught. `make check` exit 0 (11,550 tests; sandbox overhead min 4.2 ms; Intel Mac 153,632 bytes left, Linux 364,382).

## 2026-12-26: Whose file it is

A folder can be open to everybody and still have files that only their owner may remove. `/tmp` is like that, and a container can leave such a folder in a project. kolk asked one question before it put a file back, whether it may write to the folder, and there the answer is yes.

It asks two more now: whether the folder has the sticky bit, and whether the file and the folder both belong to somebody else. Then the file stays as it is and is named, and the rest is put back, as with everything else that kolk may not change. Root may remove all of them, so for root nothing is different.

I could not see an undo fail on this. That takes a file of a second user, and making one takes rights that I do not have on either machine. So the rule is tested with made-up owners, and the two functions that use it are asked about files that the system itself has in its shared folders. Those are looked at and never changed. That an undo stopped there before is what the code says, and not something that I saw.

7 deliberate breaks, each caught. The first run missed one: the test for `Unlock` found no file of anybody else on Linux, where there were only folders, and was skipped. It takes folders as well now. `make check` exit 0 (11,553 tests; sandbox overhead min 3.2 ms; Intel Mac 149,488 bytes left, Linux 364,382).

## 2026-12-26: Nobody was told

The list said that the notice about snapshots that have stopped shows the first line of what git said, and that this can be the wrong one. That was so. With an old setting git begins with a complaint about it, and the reason comes after.

It was the smaller half. The notice is made in the turn in which a snapshot fails, and only the start of a session ever printed it. I left a lock in the store between two turns of a real session, on this version and on 1.3.7. Neither said a word. The command of the second turn wrote over a file, and `/undo` left it like that. The words were there all the time, in a place that nobody looked at.

The turn prints it now when it is new, before the model does anything. The reason is the first line that git marks as an error. The rest of the sentence says what an undo can still do, and since today also what it cannot.

The same session showed two more things, which are next. When a person cancels a turn while its first snapshot is taken, that counts as a failure, and the session has no snapshots from then on. And after a failure the turns before it cannot be taken back either, because kolk lets go of the store that has them.

11 deliberate breaks, each caught; one of them did not build at first and proved nothing until it did. `make check` exit 0 (11,561 tests; sandbox overhead min 2.7 ms; Intel Mac 149,424 bytes left, Linux 364,382).

## 2026-12-26: Killed at once

What I had seen was small. When a person cancels a turn while its first snapshot is taken, the session takes no more of them. It looked like one line: an error with a cancelled context is no error of the store.

Before I wrote that line I cancelled a snapshot at forty moments. In 39 of them git left its `index.lock` in the store, and the next snapshot failed on that. The one line would have changed nothing.

A command that was stopped got SIGKILL, and nobody can clean up after that. I tried three signals on `git add`, twelve times each: with SIGKILL the lock was left twelve times, with SIGTERM and SIGINT never, and git was gone within 3 ms.

The store is not the only place where kolk runs git. A model that is stopped in a `git add` leaves the lock in the person's own repository, and their next command says that another git process seems to be running. That was so in 1.3.7, seen in a real session. The commands for a subagent's tree did the same, and there one waited for 30 seconds more, for a program that git had started and that held its output open.

A command is asked first now, with all that it started. Whatever is still there after a second is killed. The wait ends when the last of the group is gone, so a cancelled turn ends about as fast as before: 20 ms after the cancel in that session, where it was 10.

12 deliberate breaks, each caught. One was not at first: a turn that goes on while the store fails could be taken for one that was cancelled, and then an undo would have been sure of something that nobody knows. It has a test now. `make check` exit 0 (11,595 tests; sandbox overhead min 2.8 ms; Intel Mac 145,328 bytes left, Linux 360,286).

## 2026-12-26: What does not leave a lock

I had written down as the next thing that a kolk which is killed leaves a lock in its store. That was read and not run, and it is not so. I killed one twelve times while git had the lock. Git is a process of its own, went on, and removed the lock when it was done.

The lock is there all the same in sessions that were stopped with Esc in 1.3.7 or before, and a machine that goes off can leave one. Those sessions were lost for good as far as snapshots go: each time they were opened the first turn failed on it. 1.3.7 did not say so, and `/undo` failed.

Opening the store removes such a lock now. The question is only whose it is. No command that kolk runs there may take longer than two minutes, so one that is older than four is nobody's. A younger one stays, and the session says that it has no snapshots.

6 deliberate breaks, each caught. The one that was not at first removed everything that is old, and not only the locks. All tests used stores that were some seconds old, so nothing was lost in them. There is one now with a store of a month ago. `make check` exit 0 (11,614 tests; sandbox overhead min 2.7 ms; Intel Mac 145,328 bytes left, Linux 360,286).

## 2026-12-26: A store that takes nothing more can still be read

The plan says that a session whose store fails goes on with copies until it ends. The code did that by forgetting the store. So the turns from before the failure went with it: `/undo` said that this session can no longer read the store that holds them, and the store was there and in order. 1.3.7 does the same, seen in a real session.

The two are separate now. The store is kept and read, and nothing is recorded in it any more. That is one field, and five places that ask whether snapshots are taken. All others only read.

Reading needs no lock of git's, so `/undo` works while the thing that stopped the snapshots is still there. Putting back a whole tree does need one. Then git's reason is what the person sees. I had said that nothing is changed in that case, and it is not quite so: `.env`, when kolk has a copy of it, is put back before git is asked. The same command does the rest once the store is free.

One thing had to be said differently. `/changes` can name again who else changed a file, and it said "you or another program" where a command of kolk's own may have done it, in a turn that has no snapshot. It says "something other than kolk's own edits" there.

10 deliberate breaks, each caught. One was not at first: a turn after the failure was not on record until it ended, or edited a file, and a kolk that is killed does neither. There was code for it and no test. `make check` exit 0 (11,627 tests; sandbox overhead min 3.7 ms; Intel Mac 145,296 bytes left, Linux 356,190).

## 2026-12-26: Nothing that I know of

"undid the last turn: 4 messages, no file changes." That is what kolk said outside a repository of a turn in which a command had added a line to a file. It has no snapshot there, and what it meant was that it had nothing on record.

The store cannot tell the two apart by itself, and the conversation cannot either: what a vendor's program does with its own tools is not in it, and neither is what a subagent does. The engine sees each of them. So it says at the end of a turn when nothing ran but kolk's own edits, and of all other turns without a snapshot the answer is that nobody knows. It is this way round because of the turns that never end. When kolk is killed nobody says anything, and then it must not sound as if all were well.

The answers name no files, because there are none to name. A question gets the same short answer as before.

A rewind of all is different where it has a snapshot to go back to. Then everything that came after is back as well, whoever did it, and there is nothing to add.

26 deliberate breaks, each caught in the end. Two were not at first: a turn that goes on after a pause, and a rewind that finishes the one before it. One of my own tests wrote `a.txt` into the source folder, because a relative name is read from where the test runs. I saw it in `git status` after the gate had begun, and began that again. `make check` exit 0 (11,667 tests; sandbox overhead min 3.0 ms; Intel Mac 141,168 bytes left, Linux 352,094).

## 2026-12-26: Kolk's own edits

When the snapshots stop, kolk says that `/undo` still restores its own edits. For a subagent that was not so. It works in a tree of its own, where nothing needs a copy, and then git brings the work into the project in one go. Nobody made a copy there. The leaf before this one said that such a turn has files nobody knows of, which was honest and no help: the edit that was written over is gone all the same.

So the landing names its files now, before it writes them. It asks git first whether everything fits, because a refused landing must not leave a list of files behind that it never touched. And when a copy cannot be made it does not land. The work is kept as a patch then, which is what happens to work that does not fit.

A landing can do what a single edit never does, turn a file into a folder. Then the order counts when it is taken back. What is new goes away first, and the copies are written after that. The empty folder that is left in the place of a file is removed; one with a file of the person's in it stays, and the file is named.

The same change helped where the snapshots work. A file that is in git although an ignore rule covers it is in no snapshot, and a subagent's change to it could not be taken back. 1.3.7 said "no file changes" of that.

27 deliberate breaks, each caught in the end. One was not at first: without a snapshot git answered from what the store had last, and my tests had no turn before the failure. My first version also counted the files that need a copy where it had to count those that land. `make check` exit 0 (11,764 tests; sandbox overhead min 2.7 ms; Intel Mac 128,768 bytes left, Linux 339,806).

## 2026-12-26: Waiting for the end of a pipe

I had gone to see whether kolk is too rough when it stops `ollama serve`. It is, a little: it killed it at once. What I found on the way was worse, and it was about a server that stops by itself.

kolk has code for that. When its server has left, the next message starts another. The code asks whether the process is done, and the answer came from `cmd.Wait`. Go waits there for the process and for the end of its output, when that output goes through a pipe of Go's own. It makes such a pipe even for `io.Discard`. A server that crashes leaves its worker, the worker has the same output, and the end never comes. So kolk went on sending messages to an address where nobody listened.

This code had no test. Mine runs a server with a worker, and it failed on the first run. In a real session with 1.3.7 the first message had an answer, and none after the crash did.

Output that nobody reads goes to the null device now. For the panel kolk has a pipe of its own. It waits for the process alone, ends what that left running, and then takes the last lines, because those say why it crashed. A program that went off on its own can still have the pipe; half a second is all that it gets.

Stopping is as for commands now: asked first, killed after a second. A runtime that stays between sessions is stopped the same way, and kolk says that it is stopped when it is.

I have not seen a real Ollama crash. The stand-in does what I expect one to do, and that is as far as this goes.

16 deliberate breaks, each caught. Two did not build at first, and one had a test hang where it should fail, so the tests wait for a stop only so long now. `make check` exit 0 (11,815 tests; sandbox overhead min 2.8 ms; Intel Mac 128,688 bytes left, Linux 339,806).

## 2026-12-26: Ctrl-C reaches both

The last program that kolk killed at once was the one that signs a person in. In the full-screen interface that hardly matters. The program has a terminal of its own there, Ctrl-C goes to it as a key, and it ends itself.

Without that interface the program gets the person's terminal. Ctrl-C is a signal to everyone on it then, so the program begins to clean up at the same moment in which kolk kills it. My first stand-in was quick and put the terminal back in time, and only its lock stayed. One that takes 50 ms was too slow, and what I typed into kolk after that was not shown.

The obvious thing was to ask it to leave, as kolk does with everything else since today. Here that would be wrong. It has been asked already, and a second signal stops a program that has no handler for that one in the middle of its cleaning up. So kolk sends nothing. It waits a second, and then it kills.

That does not help with a program that crashes. So kolk notes how the terminal is set before it hands it over, and sets it that way again, however the program ended. Before, a crash in raw mode left a session that waited for the end of a line which could not come any more.

7 deliberate breaks, each caught. `make check` exit 0 (11,823 tests; sandbox overhead min 2.8 ms; Intel Mac 128,624 bytes left, Linux 339,806).

## 2026-12-26: a way back that nobody could take

A comment in the code said what happens when kolk cannot make a terminal for a sign-in: it hands its own over. I had read that nothing does so. It was half true. The code was there, with tests that passed: the session ends, the provider gets the terminal, and kolk comes back. Only no build had been able to reach it since the sign-in moved into the session.

So I connected the two, the tests were green, and a real session on a Linux without `/dev/ptmx` came down, showed the provider's question, and never got its answer. kolk reads the keyboard all the time. A read that has begun cannot be called back, so one was still waiting when the screen was down, and it took the first line that was typed. The tests could not see that, because in a test nobody types.

It could be done, with a read that can be interrupted. For the few who have no terminal to give, a plain session does the same today: nothing reads there while the provider asks. So kolk says that, with the words to type, and the old way is gone, together with the search for a terminal window that came before it.

The same session showed something else. The panel of `ollama serve` lay over the end of the message, and the words that said what to do were behind it. That is next.

7 deliberate breaks, each caught. `make check` exit 0 (11,815 tests; sandbox overhead min 2.7 ms; Intel Mac 136,880 bytes left, Linux 347,998).

## 2026-12-26: beside, not under

The panel of `ollama serve` came with six tests, and one of them held the defect: it checked that the conversation is clipped to make room. So it was, with three dots at the end of each line that was too long, and those are the newest lines, because the panel is at the bottom.

A conversation is there to be read, so it is wrapped beside the panel now, as if the screen were that much narrower. What scrolls away gets the whole width again: the scrollback has no panel, and somebody may want to copy from it.

I left the window of the agents as it is. It cuts lines too, but the oldest ones, and only while the agents work. To wrap those would move the whole conversation when a run begins and again when it ends, and leave a hole at the top.

Two of the six deliberate breaks were not caught at first. One test compared a session with another that had the same fault, and no line in the other test was long enough to touch the panel. Both are caught now.

6 deliberate breaks, each caught. `make check` exit 0 (11,825 tests; sandbox overhead min 3.0 ms; Intel Mac 136,880 bytes left, Linux 347,998).

## 2026-12-27: a panel is not a yes

I went to look at one sentence. On a narrow terminal `/localia serve` said that the panel is open, and there was none. In a real session it was the other way round: the panel had opened by itself, where nobody could see it, so the command closed it first.

Then I tried the same command in a session without Ollama, and kolk began to look for the newest release of it. The panel wants a server, and the call that gives one also installs one. That call is right for somebody who chose a local model. There is a second one that installs nothing, made for sign-ins, with a comment that says why: nobody was asked. It fits here word for word.

Two more came with the other sessions. A server of the person's own does not write to kolk, so the panel said "no output yet" for good, and now says that it does not come here. When Ollama cannot start, the command says so.

The first gate was red, and not for this. The race detector had found a test from October that writes to the screen without its lock, while a timer paints the next frame 33 ms later. It takes a busy machine to see it. With frames every 0.2 ms it shows at once, and in no other test of the package. The code of kolk writes there without the lock once, before anybody else has the screen.

What the command says comes in two parts, and that is on purpose. A server that is starting holds its state until it answers, so the first line comes at once, and the rest when it is known.

14 deliberate breaks, each caught. `make check` exit 0 (11,842 tests; sandbox overhead min 2.8 ms; Intel Mac 132,656 bytes left, Linux 343,902).

## 2026-12-27: it had left long ago

`ollama serve` on a full disk prints one line and ends. kolk had started it, and went on asking an address with nobody behind it, every 50 ms for 15 seconds. Then it said that Ollama never answered and that the person should check whether it can run on this machine. Ollama had told it. The line went to the null device, or to a panel that showed it when the 15 seconds were over.

The process knows when it has left, so that part is one more case in a `select`. The words were the longer part. The last line is not always the reason: a Go program that crashes says why first and prints a trace after it. So the first line that begins with "Error:", "panic:" or "fatal error:" counts, and the last line only when there is none. One that says such a thing in the middle of a log line does not count. A server that is there and does not answer still has its 15 seconds, and an error it has printed is said too.

My own measurement was wrong at first. It said that a plain session waits 40 seconds, with the old version and with the new one, and the new one had answered at once. The script looked for "error: " and there is a code for the color between the two. The same number for both should have told me sooner.

19 deliberate breaks, each caught. `make check` exit 0 (11,858 tests; sandbox overhead min 3.7 ms; Intel Mac 120,224 bytes left, Linux 335,710).

## 2026-12-27: no output yet

The panel beside the conversation is there to show what Ollama is doing. When Ollama takes long to start is when a person looks at it, and then it said "no output yet", with the output in memory. It drew two things in one go, the lines and the state, and to know the state it asked somebody who does not answer before the start is over.

So there is a second question now, which is answered at once: is one starting, and where. The same answer has a channel that closes when the start is over. Without it the panel would say "starting" until Ollama prints another line, and an Ollama that has nothing to do prints none.

Measuring it cost me ten minutes for nothing. The script waited until no process had `brk.sh` in its command, and its own command had that. It waits for the number of the process now.

10 deliberate breaks, each caught. `make check` exit 0 (11,866 tests; sandbox overhead min 2.8 ms; Intel Mac 119,968 bytes left, Linux 335,710).

## 2026-12-27: everybody stood in line

I wanted `/exit` to be quick while Ollama is starting. Closing the session waits for the lock that a start has, so I made closing end the start. After that a session without a local model left at once, and one on a local model still took 13 seconds.

A dump of the stacks said why. The status line has a warning about where the model will run. For that it asks which cards the server cannot use, and that question waits in the same line. It is drawn after every command and every turn, so all of them stood there: `/exit`, `/help`, a message that was stopped with Ctrl-C. It even took the context off first, for a good reason of its own, so nothing could end it.

A status line does not need the newest answer. It gets the last one now while somebody else has the starter. Everybody else can stop waiting: the lock takes a context.

My first numbers for this were wrong again. The script typed `/exit` into an open menu, and pressed Ctrl-C twice where once was meant, so 1.3.7 looked as bad as this version. Measured properly it leaves at once: it starts Ollama with the first message, and the session that starts it by itself is newer. So nobody has had this in a release.

15 deliberate breaks, each caught; one only after its test made sure that somebody was in the line first, and one only after that wait had a limit: the broken code hung the test instead of failing it. `make check` exit 0 (11,878 tests; sandbox overhead min 3.2 ms; Intel Mac 107,264 bytes left, Linux 319,326).

## 2026-12-27: the folder that would not go

The owner wants a release once CI is green, and CI was red. Fifteen tests had passed all they check and then could not delete their folder. Git tidies up after a commit, in the background, and GitHub's machines have a newer git than ours. That was my guess, and three tries did not show it: not with an older git told to tidy up always, not with 2.56.1 on one small commit, and not with a machine under load. A trace of what git starts by itself did: 118 repacks behind two of the tests. It needs a few small packs first. With those, git still had its lock after 60 of 60 commits; with two settings, after none.

The setting has to be the same everywhere, so it is in a file now that all runs of the tests read. One test wants git to tidy up and had taken for granted that it does. It says so itself now.

The Mac was the other half. The tests of a saga start git some 200,000 times, and 30 minutes were not enough there. A longer limit would have hidden that two tests of another package missed theirs because of the load. The saga's tests run in three parts beside each other instead. What nobody may notice is a test that is in no part, so a check compares the parts with all there is.

`make check` exit 0 (11,878 tests). No production code changed.

## 2026-12-27: 1.4.0

The first release since October, with 160 commits. CI was red when the owner asked for it, and the release waited for that: a folder that git was still writing in, a Mac that was too slow for one package, and twice no Mac at all. None of it was kolk, and all of it had to be green before I could say so.

The pages were a leaf of their own. The landing page still showed what 1.3.7 prints on a first start, and three others said that a session needs a key. I ran a first start and wrote down what it says. The release page is a list of commits, which tells nobody that a key could have gone to the wrong provider. It leads to the changelog now, where that comes first.

The evidence is in `docs/october-release-checklist.md`.

## 2026-12-27: thinking, it said

A first message to a local model may have to wait for Ollama. The line said "thinking" all that time, which was not true: nobody had the message yet. A plain session and a one-line run said nothing, and after 15 seconds came the error.

The one who knows is the route to the server, and it had no way to say it. The vendors' programs report what they are doing while they answer, so the route reports in the same way now: what it waits for, and that this is over. The engine puts it where a person looks, which is the line, or the conversation where there is no line. A subagent's row came for free.

It says nothing in the first second. An installed Ollama is there in less than half of one, and a line that only flickers tells nobody anything.

15 deliberate breaks, each caught. `make check` exit 0 (11,890 tests; sandbox overhead min 3.3 ms; Intel Mac 98,912 bytes left, Linux 311,134).

## 2026-12-27: the oldest Go that works

The sizes did not fit. A release had 420 KB left where my own builds had 100, from the same source. The reason was the Go that built it: 1.25.0, from August of last year.

`go.mod` says which Go is the oldest that can build kolk. The workflows took their Go from there, so that number, which was meant for others, was the one that built every release. All the fixes to TLS, certificates and HTTP since then were not in it. My tests ran on a newer one, so nothing showed, and I published 1.4.0 without asking what had built it.

There are two lines now, one for each question. The release asks Go's vulnerability database before it publishes, and the rehearsal looks into the programs for the name of the Go that made them.

I nearly believed a wrong proof. The check failed with Go 1.25.0, as it should. But it had not looked at kolk at all: the checker itself needs a newer Go. With 1.26.4 it runs, and lists 23. Had I not read the log, I would have written down that it works.

`make check` exit 0 with Go 1.26.12 (11,890 tests; sandbox overhead min 3.6 ms; Intel Mac 65,680 bytes left, Linux 278,366).

## 2026-12-27: nine models

I was looking for a way to see whether Ollama is loading a model, and read the function that asks it things. It stopped after 4,096 bytes.

That was written for the question "is this Ollama?", whose answer has a few words. Then the list of models used it too. One model takes some 440 bytes there, so up to eight fit. With nine the list ends in the middle, and half a list is no JSON: whoever had nine models had none. The tests had two.

Beside it was a smaller one. What the server says about a model is remembered by its digest, with its name. A model that was pulled under two names has one digest, so the second name was never there, and the first one twice.

My first try at a real session proved nothing. It printed no line at all, for the old one and the new one, and the run was green, because nothing looked at whether there were any. In a terminal the two differ as they should: none of 14, and 14.

`make check` exit 0 (11,898 tests; sandbox overhead min 3.1 ms; Intel Mac 65,680 bytes left, Linux 278,366).

## 2026-12-27: no answer is one, too

Ollama does not say that it is loading a model. The first message to a large one can wait for minutes, and kolk said "thinking" all the while.

There is a question that Ollama answers at any time: which models are loaded? I read in its source what it says to that during a load. At first the model is not in the list. Then the question gets no answer at all, because the list waits for the same lock as the loading. That is no feature of theirs, but it says what I wanted to know, and the answer comes at the very moment when the model is there. So kolk asks once and waits, and does not ask every second: each question would stay in Ollama until the end.

I had told the owner that the version on their Mac was too old for that. I had only looked at the versions around it. It is the first one that has it.

A test failed once in a full run and not again in twelve. The time that a loaded model has to say so was a quarter of another one, and in the tests that is a millisecond. The two are apart now. Of my deliberate breaks four did not build and one was not seen by any test. A break that does not build proves nothing, so the count begins when all of them do.

`make check` exit 0 (11,916 tests; sandbox overhead min 2.7 ms; Intel Mac 53,040 bytes left, Linux 270,174).

## 2026-12-27: fifty-two functions that nobody calls

An Intel Mac's binary had 53,040 bytes left under the 11 MiB of the README. I compared it with one that Go 1.25 makes from the same source: 352 KB of it came with Go 1.26, spread over everything, so there was nothing to take out in one place.

The list of names had something else. 52 functions had names of more than 300 characters, all the same but for the end. The full export of a session puts it into a struct that has no name of its own, with the archives beside it. Go gives such a struct all methods of the session, and names each after the whole text of the struct. Nobody calls them. The export only wants the fields, so it takes the session as a type without methods now, and that is 28 KB.

Before the change I wrote down what the export prints, in a test, and after it I had 1.4.0 and this one export the same three sessions: the same bytes.

The next candidate was twice as large. Go's `strings` can be compiled without copying its small functions into their callers, for 61 KB. Drawing the screen and saving a session did not take longer. The filter that keeps keys off the screen took up to 41 % longer, and it reads every byte that a model or a command writes. That one stays as it is.

`make check` exit 0 (11,917 tests; sandbox overhead min 2.7 ms; Intel Mac 81,488 bytes left, Linux 294,750).

## 2026-12-27: sixty-three questions to count to sixty

`/doctor` says how many models Ollama has. For that it asked for the list, and then about each model in it: what can you do, how long is your window. The answers were thrown away. `/localia` did the same to print the names. With sixty models that is sixty-three questions, and five seconds at most, because then the time was up.

There is a function for the names alone now, and it asks once.

While I was there I looked at what happens when the list does not come. kolk took that for an empty list: "0 model(s)" of an added server, and "it lists no models yet; pull one there". Who reads that pulls a model that is already there. No answer is an error now where the list is read, and each of the four places says that the list did not answer.

I had written tests for three of the four and thought that was all. The real session showed the fourth: `/localia` looks on the disk when the server does not answer, and when it found nothing there either it said "nothing pulled yet".

`make check` exit 0 (11,931 tests; sandbox overhead min 3.8 ms; Intel Mac 77,376 bytes left, Linux 294,750).

## 2026-12-27: the check that was not there on Monday

A release is asked for known vulnerabilities before it is published, and then never again. So I wrote a workflow that asks once a week. It asks about the published release: `main` can have the fix for weeks while the program that people installed is without it, and a check of `main` would be green all that time.

There was a weekly workflow already, the smoke test. I looked at how its runs went, and two were missing. GitHub turns a schedule off in a public repository after 60 days without activity. The last push of the autumn was on October 8, the last run on December 7. Nobody had noticed, because a run that does not happen is not red. The push of December 22 turned it on again.

The first full run was red. A guard wants every workflow to take its Go from `go.mod`, and this one takes it from that of the release. The guard was written so that no release is built with an old Go, and it is right for all the others, so it has one exception with a name and not a wider pattern.

The new workflow has the same limit, and it is worst for this one: a release grows old in the months when nobody works on kolk. A workflow can keep itself alive by calling GitHub's interface, but it would need the right to write for that, only to get around a rule of the place. I left it and wrote it down where the next reader of the workflow sees it.

`make check` exit 0 (11,931 tests; sandbox overhead min 2.9 ms; Intel Mac 77,376 bytes left, Linux 294,750).

## 2026-12-27: a list that says almost the same

`/models` asked Ollama about each installed model, one after the other, to learn whether it can use tools. Newer versions of Ollama put that in the list itself, so the questions looked superfluous. I nearly took the field wherever it is there.

It has been there since 0.30. But up to 0.34.0 the list worked it out by itself, from less than `/api/show` reads: the chat template inside the model's file is not looked at. A model whose tools are declared only there is without them in the list, and kolk would have refused it in code mode. In 0.34.1 somebody rewrote the list on top of the same function, with a comment that the two cannot drift. So kolk believes the list from that version on, and asks an older server about four models at a time.

The part for Ollama's cloud had the same loop, and there I found something worse. Those questions go on to ollama.com. After five seconds the function gave up, and it returned one line before it saved. With a quarter of a second for each answer it had 19 of the 30 models, and the next time it asked about the same 19 again. Nobody would have reported that: the list looked complete.

The race run found a third thing, in a test of this morning. It ends a message while the model loads and then waits until the question has left the server. On a busy machine the message was over before the question got there, and the test waited ten seconds for something that never came. My gate ended with exit 0 all the same, because its last line asks only `make check`. The script that writes these notes reads the race run as well, and refused.

`make check` exit 0 (11,937 tests; sandbox overhead min 2.9 ms; Intel Mac 68,704 bytes left, Linux 282,462).
