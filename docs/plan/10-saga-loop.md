# 10. The careful-progression loop (`saga`)

Status: hardened on 2026-08-26 · supersedes: — · PLAN.md item 10

## Decision (the short version)

**`saga` is Kolkrabbi's autonomous, careful-progression engine designed to advance complex, multi-step engineering goals chapter by chapter without losing control, context, or money.** Where agent mode provides *width* (parallel subagents on a single turn), `saga` provides *longitudinal depth*: executing an overarching objective through a sequence of bounded, verified, atomic iterations called **chapters**.

Each chapter follows a strict five-step contract: (1) inspect progress, (2) execute exactly one bounded change, (3) verify with real shell quality gates (test, build, lint), (4) checkpoint and commit on green, and (5) log the human-readable result to `SAGA.md`. `SAGA.md` lives in the project root as a durable, human-editable artifact that survives machine restarts and anchors the next normal request carrying `/saga`. Execution is self-paced by default, bounded by strict monetary and chapter budgets, protected by a 3-strike doom-loop detector, and cancellable with Esc like any other active turn.

---

## Spec

### 0. ★ North star compliance

#### 0.1 The napkin test
```console
# 1. Start careful progression inside the normal session
$ kolk "migrate sqlite store to pure-go modernc.org/sqlite and verify tests /saga"
◆ saga started: s_20260826-004012-7b1a
◆ goal: migrate sqlite store to pure-go modernc.org/sqlite and verify tests
◆ progress artifact: SAGA.md created

chapter 1: audit existing database package and list dependencies
  → read_file(internal/store/db.go)
  → verification: clean (no code touched)
  ✓ chapter 1 committed [cost: $0.02 · 18s]

chapter 2: replace cgo sqlite import with modernc.org/sqlite
  → edit_file(internal/store/db.go)
  → bash(go test ./internal/store) → ok
  ✓ chapter 2 committed [cost: $0.05 · 42s]

chapter 3: remove cgo build tags and run full test suite
  → edit_file(Makefile)
  → bash(./scripts/test.sh) → 1,385 tests ok
  ✓ chapter 3 committed [cost: $0.04 · 35s]

◆ saga complete: all acceptance criteria verified. Total cost: $0.11 across 3 chapters.
```

#### 0.2 North star rules compliance

| North star rule | How Item 10 complies | Enforced by |
|---|---|---|
| **1. Zero-config is the product** | A normal request containing `/saga` requires zero settings. Default budgets ($5.00, 15 chapters), automatic quality-gate discovery (`go test`, `npm test`, `cargo test`), and progress logging are pre-wired. | `TestSagaZeroConfigLaunch` |
| **2. Every default computed, not asked** | Test and build commands are auto-detected from project files (`go.mod`, `package.json`, `Cargo.toml`, `Makefile`). Verification runs without prompts. | `TestDetectProjectQualityGates` |
| **3. One install command, static binary** | Progress logging uses standard Markdown in `SAGA.md`. Git commits use local git binary via existing `internal/shell`. Zero dependencies added. | `scripts/check-purity.sh` |
| **4. One key command** | Provider keys are shared with the base agent. Model selection defaults to the active `medium` or `high` effort tier. | `TestSagaProviderAgnostic` |
| **5. Complexity ships off, discoverable later** | Custom judge models, webhook notifications, and worktree branching ship off by default. A user appending `/saga` to a normal request gets safe in-place progression. | `TestSagaDefaultsOff` |
| **6. Simple to type beats simple to explain** | Append the four-letter `/saga` marker to any normal request. There is no separate SAGA command family. | `TestSagaCommandGrammar` |

---

### 1. The Chapter Lifecycle State Machine

Each saga iteration executes an atomic loop cycle:

```mermaid
stateDiagram-v2
    [*] --> Plan
    Plan --> Execute: Select next atomic task
    Execute --> Verify: Apply edits & run tools
    Verify --> Checkpoint: Quality gates PASS
    Verify --> Rollback: Quality gates FAIL
    Rollback --> Plan: Strike +1 & Escalate
    Checkpoint --> Judge: Log chapter to SAGA.md
    Judge --> [*]: Goal criteria met
    Judge --> Plan: Next chapter
```

#### 1.1 Step-by-step chapter contract
1. **Plan & Goal Inspection**:
   - Read `SAGA.md`.
   - Read current git status and recent chapter outcomes.
   - Select exactly **one** discrete, manageable task that moves closer to the goal.
2. **Bounded Execution**:
   - Run in `code` mode with `effort` set to the saga's configured level (default: `high`).
   - Modify only files relevant to the active chapter task.
   - Never combine unrelated refactorings or multi-task changes in one chapter.
3. **Quality Gate Verification**:
   - Run auto-detected repository quality gates:
     - Go: `go vet ./... && go test ./...`
     - Node: `npm test`
     - Rust: `cargo test`
     - Make: `make test` or `make check`
   - If tests fail, the chapter receives one internal repair turn to fix the regression.
   - If still failing, the entire chapter's changes are rolled back, and nothing of the person's.
   - The gates also run on what the chapter has committed by itself. A rollback puts the branch
     back to where it was, and the person on it. The commits are named, and none is deleted. When
     the gates pass they stay as they are, and `saga(chapter N)` has only what is left.
   - Unless they have something of the person's, by `git add -A` for one. Then the branch goes
     back all the same, and `saga(chapter N)` has all of the chapter's work and nothing else.
     Commits that are pushed, on a branch that was elsewhere, or mixed with older ones are left
     as they are, and the files are named.
   - The commits that were there before stay on the branch. A chapter that only went back to an
     older one, and has none of its own, has the branch put where it was before `saga(chapter N)`
     is made. One that made others in their place may have been asked to, so that stays, and the
     old ones are named. So is the branch, when the chapter leaves the person on another.
   - A chapter can throw away what the person had changed and not committed, and pass. kolk names
     those files, with the `git restore` that brings them back from the mark. It does not do that
     by itself: a chapter that moves code out of such a file can leave it just like that, and
     what has passed was checked without the old text.
   - `SAGA.md` is written again before the commit, because a chapter can have deleted it.
4. **Checkpoint & Durable Commit**:
   - If quality gates pass, a git commit is created: `git commit -m "saga(chapter N): <summary>"`.
   - It has what the chapter changed and `SAGA.md`, and nothing the person had changed or staged.
     A rollback puts back the files and what was staged. Neither happens while a merge, a
     cherry-pick, a revert, a rebase, a `git am` or a bisect is under way.
   - For both there is a mark: a commit, on no branch, of the files as they are when the chapter
     begins. When git cannot make one, for a conflict that is not resolved, the chapter does not
     begin, and nothing is asked of a model.
   - A repository inside the project, such as a submodule, is in the commit when the chapter
     moved it. A rollback leaves it, because it has a history of its own, and names it.
   - A chapter that was stopped, or whose model failed, leaves its work in the tree. How it left
     it is noted down. The next attempt takes that back first, and nothing that is different
     since. After a kill nothing is known, so all of it stays and is named.
   - A model that waits for a limit has not failed. The chapter stays open and there is no
     strike. No chapter begins while the session waits, or has a request of the person's own that
     is not done. A chapter's own request, left by an attempt, is dropped when the next begins.
   - The other way on is the saved request itself: `/resume`, or the session when the limit
     lifts. Then the same attempt goes on, with its gates and its commit. Its mark is taken
     anew, as if the attempt had done nothing yet, so what the person did meanwhile is in it.
   - The same goes for commits that an attempt made by itself. Its mark says where it left the
     person: the last commit, the branch, and what is pushed. While that is so, they are taken
     back, or go on, with the rest. When it is not, the person has done something with them, and
     they stand. So do those of an attempt that was killed, because nobody noted where it ended.
   - What is not in git when a chapter begins is the person's, also when git ignores it. No
     commit has it and no rollback removes it, whatever the chapter does to the ignore rules or
     stages. A repository of theirs is one such thing, with all that is in it.
   - What git ignores is out of the commit under another name too, because it can be a key. When
     the chapter begins, the size, the date and the hash of the text of those files are noted,
     in memory only: a short key can be guessed from its hash. A file with the same text stays
     out of the commit and is named with the one it is from, unless the last commit from before
     the chapter has that text. Of files above 64 KB, and after the first thousand, the text is
     not read: such a one is known when it was moved, or when the original is still there. What
     a package manager installs does not count, nor a copy of less than 8 bytes. When an
     attempt ends without a commit, its mark has the names of the files that it left like that.
   - When a chapter passes, edits of the person's that it has taken out are named: files that are
     as in a commit again, or as they were staged, with the command that brings them back, and
     files in which it has written after that, with one that shows both. For the second git is
     asked at which lines the texts differ. A change of theirs is gone when the old lines are
     there again and theirs are not. kolk puts none of it back by itself.
   - What a chapter builds is ignored as well, and that is not the person's. So `SAGA.md` says of
     each attempt from when to when it was at work. A file that git ignores and that was last
     written in such a time counts as built, also when the person wrote it just then, and so
     does one that the chapter writes again with the same text.
   - The mark has a copy of the person's files that git does not have and does not ignore, byte
     for byte, up to 10 MB for one and 100 MB for all. Of the others it knows the size and the
     date, so what became of those is said and cannot be put back. A rollback puts those back that the
     chapter deleted or changed, and keeps a copy of what it writes over. When the chapter
     passes they are named, with the command that brings them back. Those that have no copy are
     named when they are gone.
   - How an attempt left those files is noted down as well, and what it did to them is said when
     it ends. The next attempt puts them back, and leaves and names the ones that are different
     since. The mark of an attempt that goes on has them as they were before it began. After a
     kill, or when the person has committed since, none is put back, and they are named.
   - All of that is git objects that nothing in the repository leads to, and git removes those:
     after two weeks, and at once with `git gc --prune=now`. So they are in a pack with a `.keep`
     file beside it, from the mark until the chapter has passed or the saga is blocked, and git
     leaves such a pack alone (2026-12-26). A ref would do it too, but it shows in
     `git log --all`, and `git push --mirror` sends it, with what the person has not committed.
     The last commit is not in the pack: the branch or its log has git keep that.
   - A chapter can also move a file of the person's, or bring one in from outside of the project.
     A file keeps its date then, so one that is older than the chapter is not its text. When
     that text is neither in the mark nor in a file that is still there, a rollback leaves the
     file where it is and names it, and from then on it is the person's. One that is in the
     place of a file which goes back is kept as a copy in git first; without a copy it stays.
     The same goes for a repository with something older in it, and for any that the chapter
     made when one of the person's is gone. What a package manager installs has old dates too,
     and goes. A copy with a new date, of which the original is deleted, is not recognised.
   - A turn snapshot checkpoint is stored in `.kolk/checkpoints/` for independent `/rewind`.
5. **Chapter Log & Stop Decision**:
   - The chapter's result, modified files, cost, and remaining tasks are appended to `SAGA.md`.
   - The completion judge evaluates acceptance criteria against real test output.
   - If complete $\to$ saga finishes successfully.
   - If budget/chapter limits reached $\to$ saga parks with a clear status report.

---

### 2. The Progress Artifact (`SAGA.md`)

`SAGA.md` is committed to the project root and is human-readable, human-editable, and version-controlled:

```markdown
# SAGA: Pure-Go SQLite Migration

- **Goal**: Replace cgo sqlite driver with pure-Go modernc.org/sqlite and ensure zero cgo build.
- **Started**: 2026-08-26 00:40:12
- **Status**: in-progress (Chapter 3 / 15)
- **Cumulative Cost**: $0.07 / $5.00 limit

## Acceptance Criteria
- [x] internal/store compiles without CGO_ENABLED=1
- [x] All unit and integration store tests pass
- [ ] ./scripts/test.sh passes with 0 failures
- [ ] make platforms compiles clean on all 5 targets

## Chapter Log

### Chapter 1: Dependency audit and schema inspection
- **Status**: completed
- **Changes**: Read internal/store/db.go and go.mod. No edits.
- **Verification**: Clean.
- **Cost**: $0.02 · 18s

### Chapter 2: Switch driver to modernc.org/sqlite
- **Status**: completed
- **Changes**: internal/store/db.go, go.mod, go.sum.
- **Verification**: `go test -v ./internal/store` passed (14 tests).
- **Commit**: `a3f912c`
- **Cost**: $0.05 · 42s

## Open Risks & Notes
- Ensure Windows amd64 cross-compilation passes without gcc.
```

The goal, and what a gate said, can have several lines. Those after the first stand four spaces
in, and what stands in is never read as a heading or a field. Of each gate that failed, at most
12,000 bytes are kept, from the beginning and the end. The next attempt at the chapter is told
them; the commit of one that passes does not have them.

What is not the saga's own is a person's, and stays: a line in the header, below a criterion or
in a chapter, and sections of their own, "Open Risks & Notes" too. It can move to the end of its
part of the file. A person can add a chapter while the saga is in progress, and
`### Chapter 4: a login form` is enough: without a status it is pending. The model is told what
stands below it. A status counts in capitals too, and `done` is `completed`. With any other word
kolk cannot tell whether the chapter is to be worked, so a wake ends before a model is asked and
says which chapter it is and what can be written: `pending`, or `completed` or `aborted` to leave
it. The same holds for the status of the saga: `completed` ends it, `in-progress` has it go on,
and with `paused` nothing is worked until a person writes one of the two.

A person can write there while a chapter is at work, too: kolk looks at the file each time
before it writes it. Notes, criteria and chapters are taken. The goal, the limits, which
criteria are met and the status of the saga or a chapter are not, because a chapter could write them as well, and kolk says so. A line
that is only gone comes back. A file that git has put back, with `git checkout` for one, is no
edit. A chapter that was added while the next one was planned comes first.

---

### 3. Stop Conditions & Safety Bounds

A saga halts execution immediately upon hitting any of the following guardrails:

| Condition | Default Threshold | CLI Flag | Action |
|---|:---:|---|---|
| **Goal Complete** | All acceptance criteria verified | — | Exit 0 with summary |
| **Max Chapters** | 15 chapters | `--chapters N`, `-c N` | Park; wait for user |
| **Max Cost Budget** | $5.00 USD | `--budget $X`, `-b $X` | Park; exit 3 (`ExitBudget`) |
| **Max Execution Time**| 60 minutes | `--timeout 1h` | Park; clean interrupt |
| **Doom-Loop Detector**| 3 consecutive failed/no-progress chapters | `--max-failures N` | Stop; alert user |
| **User Interrupt** | SIGINT (Ctrl+C) | — | Finish current command safely; park |

The chapter limit counts the chapters that are over. One that waits to be worked, or that has
failed and is tried again, is not. At the chapter or the cost limit the saga stays in progress,
and a person goes on by raising the limit in `SAGA.md`; the message says in which line.

#### 3.1 The Doom-Loop Detector
If three consecutive chapters produce zero file changes, repeat identical error messages, or fail verification after internal repair attempts:
1. The saga terminates execution to prevent runaway token expenditure.
2. The engine logs: `◆ saga paused: doom-loop detected (3 consecutive chapters without forward progress). Inspect the live session log and SAGA.md for blockers.`
3. Stored state is preserved as `blocked`, so the user can inspect `SAGA.md`. The next `/saga`
   request archives the blocked artifact and starts a new saga with that request as its goal (§4);
   the doom threshold the wake enforces is the artifact's own `Strikes: n / max` line.

---

### 4. Inline Workflow Surface

```console
# Start careful progression from the normal prompt surface
$ kolk "migrate authentication store /saga"
```

Inside the REPL:
- `build the requested feature /saga`
- Esc cancels the active wake, like any other turn.

What a `/saga` request means depends on what `SAGA.md` says (decided 2026-09-02, F1 of
`FABLE_OPTIMIZATION.md`):

| `SAGA.md` | The request text becomes | The wake |
|---|---|---|
| absent | the **goal** of a new saga | plans and works chapter 1 |
| in flight (`in-progress`) | a **note** for this wake — the goal is kept; the note is shown to the planner and the worker (`next chapter /saga`, `focus on the tests /saga`) | asks the planner for the next chapter, or works the pending one |
| finished (`completed` or `blocked`) | the **goal** of a new saga; the old artifact is archived beside it as `SAGA.<started>.md` | plans and works chapter 1 of the new saga |

Restating the goal on an in-flight saga is not a note. A wake never rewrites the goal line: the
goal a saga was started with is the goal its planner is judged against until the artifact reaches
a terminal status. There is no reset subcommand; a finished artifact is reset by the next request,
and the archive keeps the chapter log the new saga's author will want to read.
- The live TUI log shows chapter progress, status, and cost; `SAGA.md` remains the durable artifact.

---

### 5. Saga vs. Agent Mode vs. Plain Loop

| Dimension | Agent Mode (`code` mode delegation) | Plain Loop (`/loop`) | Saga (inline `/saga`) |
|---|---|---|---|
| **Scope** | Single turn / immediate request | Recurring timer / periodic polling | Longitudinal multi-chapter objective |
| **Persistence** | In-memory turn subagents | Transient interval ticks | Durable `SAGA.md` & git commits |
| **Verification** | Model self-synthesis | Shell output echo | Enforced quality gates (test/build/lint) |
| **Duration** | Seconds to minutes | Minutes to hours | Hours to days (resumable across reboots) |
| **Safety** | Turn-level confirmation | Timeout bounds | Per-chapter checkpointing, git rollback, budget caps |

---

## Rationale

1. **Autonomous work requires checkpoints**: Unbounded autonomous loops that edit 50 files in one shot invariably hallucinate, introduce regressions, and become impossible to review. Dividing goals into verified chapters with mandatory git commits isolates blast radius.
2. **`SAGA.md` as human-in-the-loop anchor**: Developers do not want opaque agent loops running in hidden background threads. A committed markdown log allows developers to check git log, read the chapter notes, amend acceptance criteria, and resume seamlessly.
3. **Strict quality gates over model promises**: An agent saying "I have fixed the bug" is insufficient. A chapter only closes when `./scripts/test.sh` exits 0.

---

## Alternatives rejected

- **Unattended auto-push to remote git branches**: Rejected as hazardous. Commits remain local for developer review.
- **Storing progress only in SQLite**: Rejected because developers want to inspect progress using standard `cat`, `git diff`, and editor tools in `SAGA.md`.
- **Calling the loop `vard` or `careful`**: `saga` is 4 letters, memorable, and captures the chapter-by-chapter progression metaphor.

---

## Risks & open questions

- **Risk: Dirty working tree before launch**:
  *Mitigation*: the inline SAGA wake checks `git status -s`. If uncommitted changes exist, it warns the user and applies the normal permission flow before proceeding.
- **Risk: Quality gate false negatives**: Flaky integration tests might fail a valid chapter.
  *Mitigation*: The developer can edit `SAGA.md` or pass `--test-cmd "go test ./pkg/target"` to narrow the gate.

---

## Sources

- `docs/research/ecosystem.md`: Hermes `/goal` completion contracts, Ralph loop hygiene, shadow git checkpoints.
- `docs/plan/02-architecture.md`: Performance and memory bounds.
- `docs/plan/06-modes.md`: Mode boundaries and delegation.
- `docs/plan/07-effort-dial.md`: Dynamic effort escalation.
- `docs/plan/09-command-surface.md`: Command parity and naming rules.

---

## Checkpoint breakdown

Implementation of Item 10 is divided into 4 atomic checkpoints:

- **S10.1 Saga State Machine & Artifact Engine**: Implement `SAGA.md` parser, generator, and chapter lifecycle state machine.
- **S10.2 Quality Gate & Git Checkpointer**: Implement automated test discovery, verification execution, and commit-on-green rollback wrapper.
- **S10.3 Budget & Doom-Loop Guardrails**: Wire chapter limit, dollar budget, timeout, and consecutive failure detection.
- **S10.4 inline workflow surface**: Recognize `/saga` inside a normal prompt and show its progress in the REPL/TUI log; do not add a standalone SAGA command family.
