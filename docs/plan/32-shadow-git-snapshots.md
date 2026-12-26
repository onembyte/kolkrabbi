# 32. Shadow-git snapshots — checkpoint what `bash` did too

Status: hardened on 2026-08-27 · supersedes: — · PLAN.md item 32

## Decision (the short version)

`/undo` currently restores what kolk's own file tools changed and nothing else. A formatter run
through `bash`, a codegen step, an `rm` — all invisible. The README admits it, which is honest and
not a fix: the user's mental model is "kolk changed my files, kolk can put them back", and the
carve-out is exactly where a destructive turn lands.

**Adopt the shadow store, keep the copy store, and choose between them on whether `git` can do the
job here.** Not "probably both" as the item guesses — definitely both, because each covers a case the
other cannot: the copy store works in a directory that is not a repository and on a machine with no
`git`; the shadow store is the only one that sees what `bash` did.

The mechanism is a git object store outside the work tree, driven with an explicit `GIT_DIR` and
`GIT_WORK_TREE`, so the user's `.git`, index, HEAD, stash stack and reflog are never touched. That
last property was verified rather than assumed (§3).

## Spec

### 1. Which store, when

| Situation | Store | Why |
| --- | --- | --- |
| A git repository, `git` present and able to run the probe | **shadow** | the only one that sees `bash` |
| A git repository, `git` missing or the probe fails | copy | fail closed, never fail the turn |
| Not a repository | copy | there is no object store to be cheap against |
| The shadow store errors, ever | copy, for the rest of the session; the turn says so, and why. What the store has of earlier turns is still read | a snapshot layer that breaks turns is worse than one that misses some |

The repository test is the one item 13's path jail already does to find the project root, so the two
cannot disagree about what the project is.

**No version number is checked.** Everything used here is old — a separate `GIT_DIR` with an explicit
work tree, `objects/info/alternates`, `add -A` — and a version comparison is a guess about which
release added what, made once and never revisited. The probe is the operation itself: create the
store, configure it, take one snapshot. If that succeeds, the strategy is available; if anything in
it fails, on any git, for any reason, the session uses the copy store and says so once. A feature
test cannot be wrong about the machine it is running on.

**`git` does not become a runtime requirement.** It becomes an *upgrade*: present and recent, `/undo`
covers `bash`; absent, `/undo` covers what it covers today, and says so. Anything else would make a
tool that works offline with no dependencies depend on a binary it does not ship.

### 2. Cadence and semantics

**Per turn, not per tool call.** `/rewind`'s unit is a turn, `/undo`'s unit is a turn, and the
existing port already has `BeginTurn()`. A per-tool-call snapshot would multiply the cost by the
number of tools in a turn to record intermediate states nothing can address.

The snapshot happens at **turn start**, capturing the tree as it was before anything in this turn ran
— which is what "take back the last turn" means, and it captures `bash` changes from the previous
turn as a side effect of being a whole-tree snapshot rather than a set of pre-write copies.

`Record(ctx, tool, path)` stays on the port and stays meaningful for the copy store. For the shadow
store it copies only what the turn's snapshot does not hold.

**Amended 2026-12-22.** This section said that `Record` is a no-op under the shadow store because a
whole-tree snapshot contains every path. It contains every path git adds. An ignored file, a file git
tracks against its own ignore rules and a file in a nested repository are not in it, so from v1.2.2 to
v1.3.7 an edit kolk itself made to a `.env` could not be taken back, although §4 promises exactly that.

- The snapshot is asked for the path, not the ignore rules: a turn can change those.
- Taking a turn back restores the copies first and the snapshot last. The snapshot decides whatever it
  holds, and removes what was made in the turn.
- A turn's copies are deleted when the whole turn is back. A rewind that was refused can be run again.
- A file outside the project is not copied under this store, and is never put back.
- What `bash` does to a file the snapshot does not hold stays done. Snapshotting ignored files would put
  build output in the store, and would write an old copy over a database a running server still uses.

**`/changes` and `/diff` read the snapshots, 2026-12-22.** They read only the copies, and under the shadow
store there were none, so from v1.2.2 to v1.3.7 both said that nothing had changed.

- `/changes` lists what changed between the snapshots at a turn's beginning and its end. `/diff` shows every
  file a turn changed, from what the first of them found to how it is now. A file the snapshots do not hold
  comes from its copy, and where both know a file the older state wins.
- What a person did when no turn ran is in neither. When they changed a file that a turn changed too, the
  diff has both and says so. `/undo` takes the two apart where it can.
- A turn that did not say when it ended has everything up to the next snapshot in its list, and both commands
  say which turn that is.
- A turn that takes a rule out of `.gitignore` lets git see files that were there before. They are not listed
  as made by it, as `/undo` does not remove them.
- All the comparisons of a session are one git process: 45 ms for 150 turns in this repository. Nothing is
  written by looking: the comparison does not stage, so it cannot get in the way of a running turn.
- Names are read zero-terminated. Read line by line, git quotes a name that is not plain ASCII, and a quoted
  name is a file that does not exist: `/undo task` reported such a file as restored and left it alone.
- Names are given to git as names. `git checkout <commit> -- <name>` reads a pattern: `[ID].tsx` also put back
  `I.tsx`, which comes before it, and `:x.txt` put back `x.txt` instead. `/undo task` writes files back with
  `git checkout-index --stdin`, as `/undo` does.

**A turn has an end, 2026-12-22.** `/undo` put the whole tree back to where the turn began, so from v1.2.2 to
v1.3.7 whatever the person had changed since went with it: no copy was kept, and the file was listed as
restored. "Kolk changed my files, kolk can put them back" is about kolk's changes.

- A turn is bracketed by two snapshots, and by two more for each time it waited for a limit and went on.
  What changed between them is the turn's. What changed outside them is not touched.
- A file changed by the turn and again after it holds somebody's work. What the turn did is taken out of it
  with a three-way merge, from how the turn left it to how the turn found it, one step for each time the turn
  ran. Where the two changed the same lines, or lines next to each other, nothing is guessed: the file is left
  as it is and named. So is one that is not text, one the turn made, and one known only from its copy, because
  a copy does not say how the turn left the file.
- A change made while the turn runs counts as the turn's, whoever made it.
- A turn that did not say where it ended, because kolk was killed or the session is older than this, is not
  guessed at: `/undo` touches nothing, names the files, and says that `/undo all` puts everything back.
- `/undo all` and `/rewind all` are what `/undo` and `/rewind` did before.
- The store records which turns the conversation still has. The last of those is the turn `/undo` is for: the
  last one with files on record can be an earlier one, after a turn that only talked and has no copies, or
  after a `/rewind`, which takes back files alone. `/undo` took back that one's files, and the last one's
  messages.
- An undo that left files keeps where the turn began until a new turn starts. `/undo all` then finishes that
  undo. After one more plain `/undo` it is where the earlier turn began, because the later one began with
  what the earlier had done.
- Only the files concerned are written, from an index that is thrown away. `git reset --hard` is left to
  `all`. A file the turn made visible by changing the ignore rules was there before, and stays.
- A second snapshot per turn costs 55 ms with 5,000 files and 110 to 135 ms with 30,000.
- What kolk may not read, such as the data of a container that runs as another user, is in no snapshot. The
  snapshot's message lists it, a folder by one name. Of what was closed when a turn began nothing is known,
  so no undo touches it, whatever became of it. What was closed when the turn ended is left and named;
  `all` puts it back or removes it. A file is watched by its size and time, as one that git ignores is.
  Anything else that git does not add still stops the snapshots, because an undo would delete it.
- Outside a repository each copy carries the fingerprint of the file at the turn's end, for the same rule.
- Of a turn without a snapshot the store knows only its copies. The engine says at the end when nothing
  else ran in it, and the store keeps that. Of any other `/undo` and the lists say that it has no snapshot.
- What a subagent did in a tree of its own is written to the project by git. The files that no snapshot
  has are copied before that, all or none, and without the copies nothing is written.

### 3. What it costs, measured

Measured on this repository — 544 tracked files, a 222 MB `.git`, git 2.55.0, with
`objects/info/alternates` pointing at the real object store:

| Operation | Time | Notes |
| --- | --- | --- |
| First snapshot (`add -A` + `commit`) | **63 ms** | 48 ms of it is the initial `add -A` |
| Every snapshot after that | **15 ms** | one file touched |
| Shadow store size after two snapshots | **148 KB** | for a 222 MB repository |

The 148 KB is the alternates trick doing its job: blobs already in the project's object store are
referenced, not rehashed. Without it, the first snapshot would copy the tree.

What is borrowed is git's to remove: `git gc` drops what nothing leads to, after some weeks or, with
`--prune=now`, at once. An edit that was staged when a turn began is such a thing as soon as another
is staged. So the store has a folder of objects of its own, `kept`, with what is in a snapshot and not
in the person's last commit (2026-12-26). That costs some 30 ms at a snapshot after a change, and
nothing when nothing changed; 2,000 staged files took a second, once. What is in the last commit is
still only borrowed. It goes when the branch is moved, the reflog is emptied and `git gc --prune=now`
runs. Before an undo writes over a file it has git read what goes there to its end, and if that is
gone or damaged the file stays and is named. Asking whether git has it is not enough: git answers from
the first line of an object, and a checkout removes the file before it finds the rest cut off.

Two properties were verified rather than assumed, because both are the reason to do this at all:

- **The shadow store sees a change made outside kolk.** A `sed -i` against `README.md` — the shape of
  a formatter or a codegen step — showed up as `M README.md` in the shadow store's status.
- **The user's own git state was untouched.** `git status --short` in the real repository reported
  zero lines throughout: no index entry, no stash, no reflog motion.

15 ms per turn against a turn that takes seconds is not a cost worth discussing. It is worth
*bounding*, which §4 does.

### 4. Retention, disk and garbage

- **A session keeps its snapshots for the session's life**, in a store under the session's data
  directory, keyed by a hash of the work-tree path exactly as the prior art does. Two sessions in one
  project share the store; two projects never collide.
- **Deleting a session deletes its store.** `kolk sessions rm` and `clear` already delete the
  conversation and the compaction archive; the store joins them. Nothing outlives the thing it was a
  snapshot of.
- **`kolk sessions` reports the store's size** next to the session, because a per-turn snapshot layer
  is the first thing to suspect when a data directory grows and the last thing anyone would guess.
- **No background garbage collection.** `git gc` in a store the user cannot see, on a schedule they
  did not choose, is exactly the kind of surprise this project refuses elsewhere. The store is
  bounded by session deletion, and if that turns out not to be enough, the fix is a cap on snapshots
  per session — a number, visible, in config — not a daemon. Git starts one by itself after a commit
  when there are some 6,700 loose objects, and up to 1.3.7 it did so here; the store could then not be
  deleted while it ran. `gc.auto` and `maintenance.auto` are off for what kolk asks git for itself
  (2026-12-26), in this store and for the tree of a subagent. The price is disk, for as long as the
  session is there: 12,000 new files of a few bytes take 49 MB, a block for each, and 1.7 MB in a
  pack. The commits of a person, a model or a saga follow the person's settings.
- **Backups may hold secrets, and this is the policy for them** (V34.1c.3, 2026-09-05). A session
  edits `.env` files and key files like any other, and `/undo` needs their exact bytes, so the store
  keeps them: the copy store's `.bak` files are 0600 inside a 0700 directory, the shadow store's
  objects likewise, and both live under the session and are deleted with it (above). What the store
  never does is *show* them: every line `/diff` renders — the backup's side and the working file's
  side, new files included — passes through `internal/redact.Scrub`, the same scrubber the transcript
  passes through, so the value is replaced and the assignment's name survives. Restores are byte-exact;
  only display is scrubbed. A backup is never copied anywhere else, never published over the protocol
  (item 26 keeps content, checksums, modes and store paths private), and never registered with the
  scrubber as a literal, since a backup is not a credential kolk holds — it is the user's file.

### 5. What it must refuse

- **It never writes to the user's repository.** Not to `.git`, not the index, not a stash, not a
  branch, not the reflog. This is the whole reason for a separate `GIT_DIR`, and it is testable:
  after a snapshot, the user's `git status` must be byte-identical to before.
- **It never commits on the user's behalf.** Item 28 refuses branch-per-session and refuses a
  `/commit` that commits; a snapshot store that quietly made commits in the user's history would
  contradict both. The shadow commits live in an object store the user's git never looks at.
- **It is not exposed as a branch to check out, and `/diff --since` does not read it.** The store
  stays an implementation detail behind `/undo`, `/rewind`, `/changes` and `/diff`. Exposing it makes
  it an interface, and an interface has to keep working after the storage strategy changes for a
  directory that is not a repository — where there is no branch to offer.
- **It refuses to snapshot outside the project root**, on the same resolution rule as item 13's path
  jail, symlinks resolved first.
- **It respects the project's ignore rules.** `git add -A` reads the work tree's `.gitignore`, so
  build output and `node_modules` stay out for free. What the person has git ignore elsewhere, in
  `.git/info/exclude` or with `core.excludesFile`, is written into the store. A snapshot that captured them would be the one
  thing that made this expensive.
- **It never displays a backup unscrubbed**, and **it never writes a restore through a link** — a
  restore resolves the path again, refuses when it resolves elsewhere than it did when recorded or
  outside the root, and writes through a root-anchored `openat`/`renameat` walk that a link cannot
  redirect (V34.1c.2). A restored file gets back the mode it had, under either store (V34.1c.1).

### 6. Migration

There is nothing to migrate and that is deliberate. The copy store's manifest format only gains fields,
existing sessions keep their `NNNNNN.bak` files and keep rewinding from them, and the shadow store
starts empty for sessions created after it lands. `RewindLastTurn` restores from whichever store
recorded the turn, which is decided per turn and written in the manifest — so a session that started
without `git` and gained it halfway through rewinds each turn the way that turn was captured.

## Build leaves

- **L32.1 the shadow store** — create, configure (`core.autocrlf=false`, `core.longpaths=true`,
  `core.symlinks=true`, `core.fsmonitor=false`, `core.compression=0`, `feature.manyFiles=true`),
  point `objects/info/alternates` at the project's object store, snapshot at `BeginTurn`. Since
  2026-12-23 a new store also has `info/attributes`, which turns off every conversion that the
  project's `.gitattributes` ask for: a snapshot holds the bytes of the tree. Files that git keeps in
  another form are therefore copied, and not shared with the project's object store. A file that a
  filter encrypts for git is in the store as it is in the tree, readable for who can read the tree.
  Its `info/exclude` has the person's own ignore rules, those for all projects and then those of the
  repository, as they were when the session began.
- **L32.2 strategy selection and fail-closed** — repository test, `git` presence and version test,
  and the one-way switch to the copy store on any shadow error.
- **L32.3 rewind from either store** — the manifest records which strategy captured each turn.
- **L32.4 the user's git is untouched, as a test** — `git status` byte-identical across a snapshot,
  and no new reflog entry. This is the test that must never be deleted.
- **L32.5 size reporting** in `kolk sessions`, and deletion with the session.

## Open questions

- A cap on snapshots per session, if session-lifetime retention turns out to be too generous in a
  repository with large binary assets that change every turn.
