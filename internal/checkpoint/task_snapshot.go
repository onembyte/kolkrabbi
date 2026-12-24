package checkpoint

import (
	"context"
	"fmt"
	"maps"
	"path"
	"slices"
	"strings"
)

// TaskSnapshot is the tree as it stood before one writing subagent started,
// together with the paths that subagent went on to change.
//
// Both halves are needed, and for different reasons. The commit says what to
// put back. The paths say how much to put back — because restoring the whole
// tree to that commit would also discard every task that ran after it, which is
// the opposite of taking one task back on its own.
type TaskSnapshot struct {
	Title  string   `json:"title"`
	Turn   int      `json:"turn"`
	Commit string   `json:"commit"`
	Paths  []string `json:"paths,omitempty"`
	// Consumed is set once the snapshot has been restored. A spent snapshot is
	// listed so the numbering stays stable, refused if asked again, and no
	// longer counts as later work when an earlier task is taken back.
	Consumed bool `json:"consumed,omitempty"`
	// Moved are the files that git ignores which it gave another name.
	Moved []movedFile `json:"moved,omitempty"`
}

// TaskRewind is what taking one task back did: the paths restored, and those
// that were left alone, with the reason. Most of them changed again later, by a
// task that still stands or after the turn, and taking them back would erase that
// work too. A path that is as it was before the task is in neither.
type TaskRewind struct {
	Restored []string
	Kept     map[string]string
}

const (
	changedAgain = "changed again later, by another subagent or after the turn"
	ignoredSince = "git ignores it now, so what changed it last is not known"
)

// BeginTask snapshots the tree before a writing subagent starts and returns a
// handle for EndTask. The handle is -1 when nothing was captured: no shadow
// store, or a snapshot that failed. Nothing here can fail a run — a subagent
// that cannot be rewound individually still runs, and the turn's own snapshot
// still covers it.
//
// Only writing subagents are worth this. Research and explain change no files,
// so a snapshot for one would record a tree identical to the last.
func (s *Store) BeginTask(ctx context.Context, title string) int {
	if s.shadow == nil {
		return -1
	}
	commit, err := s.shadow.Snapshot(ctx, s.turn)
	if err != nil {
		return -1
	}
	s.tasks = append(s.tasks, TaskSnapshot{Title: title, Turn: s.turn, Commit: commit})
	s.atTask = s.shadow.ignored(ctx, s.ignored, commit)
	// The unfinished task may outlive this process while allowance resets.
	// Its handle must refer to the same snapshot after reopening the session.
	_ = s.saveManifest()
	return len(s.tasks) - 1
}

// EndTask records which paths the subagent changed, read now rather than later:
// the scheduler will not start another writer until this one returns, so this
// is the only moment when "what changed" means this task and nothing else.
func (s *Store) EndTask(ctx context.Context, handle int) {
	if s.shadow == nil || handle < 0 || handle >= len(s.tasks) {
		return
	}
	paths, err := s.shadow.ChangedSince(ctx, s.tasks[handle].Commit)
	if err != nil {
		return
	}
	s.tasks[handle].Paths = paths
	s.tasks[handle].Moved = s.shadow.movedSince(ctx, s.atTask, s.tasks[handle].Commit)
	// A task that changed nothing is still worth keeping in the list: it is an
	// answer to "which subagent touched my file", and the answer is "not that
	// one".
	_ = s.saveManifest()
}

// TaskSnapshots lists this session's per-subagent snapshots in the order they
// were taken, which is the order the run reported them.
func (s *Store) TaskSnapshots() []TaskSnapshot {
	out := make([]TaskSnapshot, len(s.tasks))
	copy(out, s.tasks)
	return out
}

// RewindTask takes back one subagent's file changes and nothing else. n is
// 1-based, matching the "subagent 2/5" the run already printed.
//
// Only the paths that task changed are restored, so the work of every task
// before and after it stays where it is. A path the task created is removed,
// because putting it "back" to a state where it did not exist means deleting
// it.
func (s *Store) RewindTask(ctx context.Context, n int) (TaskRewind, error) {
	if s.shadow == nil {
		return TaskRewind{}, fmt.Errorf("checkpoint: this session snapshots single files rather than the whole tree, " +
			"so it cannot take back one subagent on its own; `/undo` still takes back the turn")
	}
	if n < 1 || n > len(s.tasks) {
		if len(s.tasks) == 0 {
			return TaskRewind{}, fmt.Errorf("checkpoint: no subagent in this session has a snapshot to take back")
		}
		return TaskRewind{}, fmt.Errorf("checkpoint: there is no subagent %d. This session recorded:\n%s", n, s.taskTitles())
	}
	snapshot := s.tasks[n-1]
	if snapshot.Consumed {
		return TaskRewind{}, fmt.Errorf("checkpoint: subagent %d (%s) was already taken back", n, snapshot.Title)
	}
	// Causality (V34.2c): a path a later task also changed carries that task's
	// work on top of this one's. Restoring it to before this task would erase
	// both, so it is kept and named; only still-standing later tasks count. What
	// changed after the turn is somebody's work in the same way.
	later := map[string]bool{}
	var after []string
	if !s.running {
		if !s.ended(snapshot.Turn) {
			return TaskRewind{}, &UnknownEnd{Files: snapshot.Paths}
		}
		if spans := s.spans[snapshot.Turn]; len(spans) > 0 {
			after = append(after, spans[len(spans)-1].To)
			since, err := s.shadow.since(ctx, spans[len(spans)-1].To)
			if err != nil {
				return TaskRewind{}, err
			}
			for _, f := range since {
				later[f.name] = true
			}
		}
		// Taking it back is one more thing the turn does, for the undo that may
		// take back the rest of it.
		if snapshot.Turn == s.turn {
			s.ResumeTurn(ctx)
			defer s.EndTurn(ctx)
		}
	}
	for _, other := range s.tasks[n:] {
		if other.Turn == snapshot.Turn {
			after = append(after, other.Commit)
		}
		if other.Consumed {
			continue
		}
		for _, path := range other.Paths {
			later[path] = true
		}
	}
	closed, err := s.shadow.closedSince(ctx, after...)
	if err != nil {
		return TaskRewind{}, err
	}
	result, err := s.taskBack(ctx, snapshot, later, closed)
	if err != nil {
		return result, err
	}
	// Spent, and durably so: the manifest is the record a reopened session
	// reads, and an undo that could be re-applied after a restart would put
	// old bytes over whatever has happened since.
	s.tasks[n-1].Consumed = true
	if err := s.saveManifest(); err != nil {
		return result, fmt.Errorf("checkpoint: the task was taken back but the record of it was not saved: %w", err)
	}
	return result, nil
}

// taskBack puts back what the task changed, but for what is in later. In closed is what
// kolk could not read at a snapshot after it.
func (s *Store) taskBack(ctx context.Context, task TaskSnapshot, later map[string]bool, closed closedNames) (TaskRewind, error) {
	back, kept, modes := s.bringBack(task.Turn, task.Moved, false, later)
	defer s.shadow.reapplyModes(modes)
	stays := slices.Sorted(maps.Keys(kept))
	result := TaskRewind{Restored: back, Kept: kept}
	since, err := s.shadow.since(ctx, task.Commit)
	if err != nil {
		return result, err
	}
	differs := map[string]heldFile{}
	rules, made := false, []string(nil)
	for _, f := range since {
		differs[f.name] = f
	}
	for _, name := range task.Paths {
		rules = rules || path.Base(name) == ".gitignore"
		if differs[name].kind == Created {
			made = append(made, name)
		}
	}
	// What the task let git see by changing the ignore rules was there before, for
	// all a snapshot knows, so it is not the task's to remove.
	var revealed map[string]bool
	if rules && len(made) > 0 {
		if revealed, err = s.shadow.ignoredAt(ctx, task.Commit, made); err != nil {
			return result, err
		}
	}
	var differ []heldFile
	removed := map[string]bool{}
	for _, name := range task.Paths {
		f, changed := differs[name]
		switch {
		case revealed[name], isOrIn(name, stays):
		case !changed:
			// It is as it was before the task, unless git does not look at it any
			// more. Then what is there may be somebody's work.
			if s.shadow.reachable(name) && isThere(s.shadow.absolute(name)) && !s.shadow.holds(ctx, task.Commit, name) {
				result.Kept[name] = ignoredSince
			}
		case isClosed(s.shadow.absolute(name)), closed.has(name) && isThere(s.shadow.absolute(name)):
			result.Kept[name] = Closed
		case later[name]:
			result.Kept[name] = changedAgain
		case f.mode == "160000" || isRepository(s.shadow.absolute(name)):
			result.Kept[name] = repository
		default:
			differ = append(differ, f)
			removed[name] = f.kind == Deleted
		}
	}
	elsewhere, err := s.shadow.fromElsewhere(ctx, task.Commit, differ)
	if err != nil {
		return result, err
	}
	maps.Copy(result.Kept, elsewhere)
	differ = slices.DeleteFunc(differ, func(f heldFile) bool { return elsewhere[f.name] != "" })
	if len(differ) > 0 {
		done, blocked, failed := s.shadow.putBack(ctx, task.Commit, differ, removed)
		result.Restored, err = append(result.Restored, done...), failed
		for _, name := range blocked {
			result.Kept[name] = inTheWay
		}
	}
	slices.Sort(result.Restored)
	return result, err
}

// taskTitles is the one-line summary a surface prints when asked what there is
// to take back.
func (s *Store) taskTitles() string {
	titles := make([]string, 0, len(s.tasks))
	for i, snapshot := range s.tasks {
		titles = append(titles, fmt.Sprintf("%d. %s", i+1, snapshot.Title))
	}
	return strings.Join(titles, "\n")
}
