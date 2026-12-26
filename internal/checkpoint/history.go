package checkpoint

import (
	"context"
	"errors"
	"maps"
	"path"
	"path/filepath"
	"slices"
)

// stretch is the time from one snapshot to the next, or to now, and what changed
// in it.
type stretch struct {
	from string
	turn int // the turn that ran; 0 when none did, and the changes are not kolk's
	// open is set when the turn did not say when it stopped, or when it went on,
	// so that some of the time may have been no turn's.
	open  bool
	files []heldFile
}

// timeline puts the snapshots of all turns in a row, without what changed.
func (s *Store) timeline() []stretch {
	var all []stretch
	add := func(next stretch) {
		// A turn that began inside another ended that one with the same snapshot.
		if n := len(all); n > 0 && all[n-1].from == next.from {
			all = all[:n-1]
		}
		all = append(all, next)
	}
	for _, turn := range slices.Sorted(maps.Keys(s.snapshots)) {
		spans := s.spans[turn]
		if len(spans) == 0 { // recorded before turns said when they ended
			spans = []Span{{From: s.snapshots[turn]}}
		}
		for i, span := range spans {
			running := s.running && turn == s.turn && i == len(spans)-1
			if span.From != "" {
				add(stretch{from: span.From, turn: turn, open: span.To == "" && !running})
			} else if n := len(all); n > 0 {
				// It went on at a moment that was not recorded.
				all[n-1].turn, all[n-1].open = turn, true
			}
			if span.To != "" {
				add(stretch{from: span.To})
			}
		}
	}
	return all
}

// stretches is the timeline with what changed in each part of it.
func (s *Store) stretches(ctx context.Context) ([]stretch, error) {
	all := s.timeline()
	if len(all) == 0 {
		return nil, nil
	}
	if s.shadow == nil {
		return nil, errors.New("checkpoint: this session has whole-tree snapshots, and the store that holds them can no longer be read")
	}
	commits := make([]string, len(all))
	for i, part := range all {
		commits[i] = part.from
	}
	between, err := s.shadow.between(ctx, commits)
	if err != nil {
		return nil, err
	}
	now, err := s.shadow.since(ctx, commits[len(commits)-1])
	if err != nil {
		return nil, err
	}
	for i, files := range append(between, now) {
		all[i].files = files
		if all[i].turn == 0 {
			continue
		}
		if all[i].files, err = s.withoutRevealed(ctx, all[i].from, files); err != nil {
			return nil, err
		}
	}
	return all, nil
}

// withoutRevealed leaves out what a turn let git see by changing the ignore
// rules. It was there before, for all a snapshot knows, and is not new.
func (s *Store) withoutRevealed(ctx context.Context, from string, files []heldFile) ([]heldFile, error) {
	var made []string
	rules := false
	for _, f := range files {
		rules = rules || path.Base(f.name) == ".gitignore"
		if f.kind == Created {
			made = append(made, f.name)
		}
	}
	if !rules || len(made) == 0 {
		return files, nil
	}
	ignored, err := s.shadow.ignoredAt(ctx, from, made)
	return slices.DeleteFunc(files, func(f heldFile) bool { return ignored[f.name] }), err
}

// trail is what became of one file, from the first turn that changed it on.
type trail struct {
	first heldFile // how that turn found it
	turn  int
	from  string // the snapshot before the change
	left  string // how it was left, as heldFile.left
	last  string // the snapshot before the last change
	also  bool   // it changed when no turn ran, too
	open  int    // a turn it changed in that has no known end, or 0
}

func (t *trail) kind() string {
	switch {
	case t.first.before() == "":
		return Created
	case t.left == "":
		return Deleted
	}
	return Edited
}

// follow tells what became of every file that a turn changed. A file that only
// changed when none ran is not in it.
func follow(parts []stretch) map[string]*trail {
	trails := map[string]*trail{}
	for _, part := range parts {
		for _, f := range part.files {
			t := trails[f.name]
			if t == nil {
				if part.turn == 0 {
					continue
				}
				t = &trail{first: f, turn: part.turn, from: part.from}
				trails[f.name] = t
			}
			t.left, t.last = f.left, part.from
			t.also = t.also || part.turn == 0
			if part.open {
				t.open = part.turn
			}
		}
	}
	return trails
}

// inTurns is what each turn changed, by file name. What a turn that waited did
// before the wait and undid after it is not a change.
func inTurns(parts []stretch) map[int][]Change {
	own := map[int][]stretch{}
	for _, part := range parts {
		if part.turn != 0 {
			own[part.turn] = append(own[part.turn], part)
		}
	}
	turns := map[int][]Change{}
	for turn, parts := range own {
		trails := follow(parts)
		for _, name := range slices.Sorted(maps.Keys(trails)) {
			if t := trails[name]; t.first.before() != t.left {
				turns[turn] = append(turns[turn], t.change())
			}
		}
	}
	return turns
}

func (t *trail) change() Change {
	return Change{Turn: t.turn, Kind: t.kind(), Unended: t.open, held: t.first}
}

// sinceFirst is what is left now of all that the turns changed, by file name.
func (s *Store) sinceFirst(ctx context.Context) ([]Change, error) {
	parts, err := s.stretches(ctx)
	if err != nil || len(parts) == 0 {
		return nil, err
	}
	trails := follow(parts)
	// The snapshots tell how a file was left, unless it changed after the last of
	// them. Then it is compared with the tree, all files of one turn at once.
	last := parts[len(parts)-1].from
	now := map[string]map[string]bool{}
	for _, t := range trails {
		if t.last != last || t.from == last || now[t.from] != nil {
			continue
		}
		files, err := s.shadow.since(ctx, t.from)
		if err != nil {
			return nil, err
		}
		now[t.from] = map[string]bool{}
		for _, f := range files {
			now[t.from][f.name] = true
		}
	}
	copied := map[string]bool{} // in a turn without a snapshot, which is no other hand
	for _, e := range s.entries {
		if _, snapshot := s.snapshots[e.Turn]; !snapshot {
			copied[s.nameOf(e.Path)] = true
		}
	}
	var changes []Change
	for _, name := range slices.Sorted(maps.Keys(trails)) {
		t := trails[name]
		if t.first.before() == t.left || t.last == last && t.from != last && !now[t.from][name] {
			continue
		}
		c := t.change()
		if t.also && !copied[name] {
			c.Also = ByAnother
			if slices.ContainsFunc(s.standing, func(turn int) bool { return turn > t.turn && s.snapshots[turn] == "" }) {
				c.Also = BySomethingElse // that turn ran commands, for all anybody knows
			}
		}
		changes = append(changes, c)
	}
	return changes, nil
}

// sinceCopy is the change of a file that is known from its copies, the oldest
// first. Each says how its turn left the file, and the next one how it was found.
func (s *Store) sinceCopy(copies []*Entry) Change {
	c := fromCopy(copies[0])
	for i, e := range copies {
		found := ""
		if i+1 == len(copies) {
			found = fingerprint(e.Path)
		} else if next := copies[i+1]; next.Existed {
			found = fingerprint(filepath.Join(s.dir, next.Backup))
		} else {
			found = missing
		}
		switch {
		case s.running && e.Turn == s.turn:
		case e.After == "" || e.After == afterUnknown:
			c.Unended = e.Turn
		case e.After != found:
			c.Also = BySomethingElse
		}
	}
	return c
}
