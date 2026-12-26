package checkpoint

import "slices"

// SawAll says that nothing ran in this turn that can have changed files but the edits
// that were recorded. It comes before EndTurn, which keeps it. Of a turn that has no
// snapshot this is the only way to know: a store has nothing of what a command does.
func (s *Store) SawAll() { s.seen = append(s.seen, s.turn) }

// LastTurnUnseen reports whether the turn that UndoLastTurn takes back may have changed
// files that nothing is known of, so that they stay as they are.
func (s *Store) LastTurnUnseen() bool { return s.unseenSince(s.lastStanding()) }

// Unseen reports the same of any turn of the conversation.
func (s *Store) Unseen() bool { return s.unseenSince(0) }

func (s *Store) unseenSince(first int) bool {
	return slices.ContainsFunc(s.standing, func(turn int) bool {
		return turn >= first && s.snapshots[turn] == "" && !slices.Contains(s.seen, turn)
	})
}
