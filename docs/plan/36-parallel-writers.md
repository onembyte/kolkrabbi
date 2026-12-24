# 36. Parallel writers — one tree each, landed in order

Status: drafted 2026-09-06 · supersedes: — · PLAN.md item 36

## Decision (the short version)

Agent mode queues. The owner watched a four-task plan run one agent, then two, with the rest
`waiting`, on a width of three. The cause is not the width and not the vendor: it is the
scheduler's shared-tree rule in `internal/engine/orchestrator.go`, which starts a second
file-writing task only after the first has returned, because "one working tree, two agents
editing it at once is how a run produces a state neither of them intended". Every kind but
`research` and `explain` writes, so a plan of edits is a queue by construction, and `agents 2`
appears only when a read-only task overlaps a writer.

The rule is right for one tree. The fix is more trees. **A writing task runs in its own git
worktree, seeded from `HEAD` plus the user's uncommitted changes, and its result is landed into
the user's tree when it finishes, under the same per-task snapshot `/undo` already keeps.**
Writers then wait only for the width. Wherever git cannot do this — not a repository, no `git`,
a worktree that will not add, a patch that will not apply — the run falls back to today's rule
for that task and says so on its status row. A run never fails because isolation failed.

The task carries no list of paths and the vendor's own tool loop cannot be confined to one, so
"writers with disjoint paths may overlap" was considered and refused: it would be parallelism by
hope. A worktree is parallelism by construction.

## Spec

### 1. Where a task runs

| Tree | Writer task | Read-only task |
| --- | --- | --- |
| git repository, `git` present, worktree adds | its own worktree | the user's tree |
| anything else | the user's tree, serialised as today | the user's tree |

The worktree lives under the data directory, `<data>/worktrees/<session>/<task>`, never inside
the project, detached at `HEAD`. It is seeded with the user's uncommitted state — staged,
unstaged and untracked, as one binary patch — so a subagent sees the tree the user sees. Ignored
files are not there: a `node_modules` or a build directory has to be rebuilt by the task that
needs it, and the briefing says so. The subagent's tools and its vendor child both take the
worktree as their workspace; that is one field, `SubagentCapabilities.Workspace`, already read by
both.

*Amended 2026-12-23.* For kolk's own tools that field was only the line a path may not cross: a
relative path and a command still started in the folder kolk was started in, which is the user's
tree. `tools.Options` has two more fields for a task with a worktree. `Dir` is where a relative path
and a command start: the worktree, in the folder of it that the user started kolk in. `Project` is
the tree the worktree is a copy of: a file named by its place in the project is the one in the
worktree, and the permission rules and the preview use its name in the project, because that is
where the change lands. The sandbox's writable root is the worktree. A vendor's own program still
starts at the top of the worktree.

### 2. Landing

When a writer finishes, its worktree's difference from its seed — again staged, unstaged and
untracked, one binary patch — is applied to the user's tree, one task at a time under a lock, in
finish order. The per-task snapshot (`Ckpt.BeginTask`/`EndTask`) moves from around the task's
run to around its landing: the user's tree changes only at landing, and that keeps the promise
that a snapshot means "this task alone". A patch that does not apply cleanly is not forced: the
task is reported `did not land`, its patch is kept at a named path under the data directory, and
the reason names the earlier task it collided with when git can tell. The worktree is removed
after landing, and on every failure path, including a cancelled run. V43.3b supersedes that rule
for an allowance pause: the unfinished tree is retained and its task identity, directory and git
registration are verified before resumption. `/resume discard` keeps the tree for inspection.

*Amended 2026-12-23.* The difference was taken from the worktree's `HEAD`, so a commit made there
was in no patch and went with the tree. It is taken from the seed now, which the worktree remembers
as `refs/worktree/kolk/seed`, a ref git keeps to that worktree. The index it is read through begins
as the seed, so tracked files that an ignore rule covers are in it. `Land` returns a `Landing`: how
many commits the task made, what git ignores, and the folders git takes for repositories of their
own. The person and the models that read the result are told. A tree that holds work which is
nowhere else, a repository or one git can no longer read, is not removed, and is named.

*Amended 2026-12-24.* Git passes over a folder that it may not read, so what a task did in one
that it had closed was in no patch. The folders of a tree are opened before it is landed and before
it is removed. One that stays closed, because it is somebody else's, is in the `Landing`, and the
tree stays for it.

The same holds for a file that the task moved in from outside the tree (2026-12-23), because that
can be the only one. A move keeps the date of the last write, so it is a file older than the tree's
`.git`, which git writes before all others. When the patch brings it over, it gets that date in the
person's tree again, and an undo can tell that the task did not write it. When git ignores it, when
the patch did not fit, or when the run was cancelled, the tree stays and is named. What npm, Python
or Composer installed has old dates too and does not keep a tree, and neither does a file that the
project has under the same name with the same size and date. A tree that stays is the person's to
remove; kolk does not come back to it.

None of this follows the person's git settings (2026-12-23). They are for the commits a person makes
and the diffs a person reads. The patch comes from `git diff-index`, because `git diff` writes it the
way they have set for reading: with `diff.noprefix` it applied to the file of the same name one
folder up, and with a `textconv` it carried the converted text. The seed commit is not signed, and
no hook runs, `post-checkout` included: one that failed kept the task from its own tree, and what one
wrote arrived as the task's work. Someone who prepares worktrees with that hook has to do it in
another way for a subagent's.

**Byte for byte, since 2026-12-23.** `.gitattributes` and `core.autocrlf` have git hold a file in
another form than the tree has it. The tree gets the bytes that the person's files have, before its
own `git add`. What the task began with is noted down unconverted in `kolk/`, in the folder that git
keeps for the worktree and removes with it, and so is what it left. The patch between the two is
applied with that folder as the repository, because its `info/attributes` turn every conversion off,
and those of the person's repository are theirs. A file of `git-lfs` stays the few lines that name
it, and its part of the patch is applied in the person's repository, where `git-lfs` finds the file.
A worktree without that note is from an earlier version, and lands as it did there.

### 3. The setting

`orchestration.isolation`: `worktree` (default) or `shared`. `shared` is today's behaviour, for a
user who wants every subagent in the one tree. The plan print names the choice once per run
("each writer in its own tree" or "one tree, writers one at a time"), and a status row of a task
that fell back says `shared tree: <why>`.

### 4. Not in scope

Worktrees for the main session, a `kolk worktree` verb (reserved in plan 02 and still
unimplemented), merging by any means other than `git apply`, and any path-based confinement of
a vendor child.

## Leaves

- V36.2a — the finding above, recorded; this document; item 36 in PLAN.md.
- V36.2b — `internal/shell` owns the git plumbing: add a detached worktree, take a binary patch of
  a tree's difference from `HEAD` including untracked files, apply a patch, remove a worktree,
  each under a deadline, tested against a real repository in a temp directory.
- V36.2c — the engine: a writer task gets a worktree when it can, the scheduler no longer holds
  writers for one another when it did, landing under the snapshot in finish order, fallback and
  status rows, `-race` on the scheduler.
- V36.2d — the setting, the plan print, the settings table, docs, and the site's claim, which may
  say "several writers" only once V36.2c is on main.
