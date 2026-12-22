// Package subagent is what a run's children look like from outside: the states
// and phases a task goes through, which moves between them are allowed, and the
// board that remembers where each one is.
//
// It knows nothing of the engine, which runs the tasks and tells the observer and
// the bus what the board says changed.
package subagent

import (
	"fmt"
	"strings"
	"unicode/utf8"
)

// State is the observed lifecycle vocabulary exposed to interactive surfaces and
// the durable work ledger. It deliberately describes facts, not guessed progress:
// there is no percentage or ETA state.
type State string

const (
	Queued  State = "queued"
	Waiting State = "waiting"
	Working State = "working"
	Done    State = "done"
	Failed  State = "failed"
	Blocked State = "blocked"
)

// Phase says which part of a task owns its latest observed step. The
// vocabulary is intentionally broad enough for every provider: provider-owned
// tools and Kolkrabbi-owned tools both map to tool.
type Phase string

const (
	PhaseSchedule   Phase = "schedule"
	PhaseProvider   Phase = "provider"
	PhaseTool       Phase = "tool"
	PhaseCheckpoint Phase = "checkpoint"
	PhaseComplete   Phase = "complete"
)

// Status is one presentation-safe task update. Sequence is monotonic within the
// task and lets concurrent consumers reject stale replacements. Step is a
// bounded, whitespace-folded preview; complete provider output stays in the task
// report and event journal instead of entering this row.
type Status struct {
	ID        string
	ChildTurn string
	Index     int
	Total     int
	Model     string
	Effort    string
	Summary   string
	State     State
	Phase     Phase
	Step      string
	Sequence  uint64
}

// MaxStepRunes is the longest a step can be once it has been compacted.
const MaxStepRunes = 160

// Advance applies one observed transition, and returns the input unchanged when
// the move is refused. Repeated non-terminal states are valid: several provider
// or tool steps can happen while a task remains working.
func Advance(current Status, state State, phase Phase, step string) (Status, error) {
	if !validState(state) {
		return current, fmt.Errorf("unknown subagent state %q", state)
	}
	if !validPhase(phase) {
		return current, fmt.Errorf("unknown subagent phase %q", phase)
	}
	if (state == Done || state == Failed || state == Blocked) != (phase == PhaseComplete) {
		return current, fmt.Errorf("subagent state %q is incompatible with phase %q", state, phase)
	}
	step = CompactStep(step)
	if step == "" {
		return current, fmt.Errorf("subagent step must be non-empty")
	}
	if !validTransition(current.State, state) {
		return current, fmt.Errorf("invalid subagent transition %q -> %q", current.State, state)
	}

	next := current
	next.State = state
	next.Phase = phase
	next.Step = step
	next.Sequence++
	return next, nil
}

func validState(state State) bool {
	switch state {
	case Queued, Waiting, Working, Done, Failed, Blocked:
		return true
	default:
		return false
	}
}

func validPhase(phase Phase) bool {
	switch phase {
	case PhaseSchedule, PhaseProvider, PhaseTool, PhaseCheckpoint, PhaseComplete:
		return true
	default:
		return false
	}
}

func validTransition(from, to State) bool {
	switch from {
	case "":
		return to == Queued || to == Working
	case Queued:
		return to == Queued || to == Waiting || to == Working ||
			to == Failed || to == Blocked
	case Waiting:
		return to == Waiting || to == Working || to == Failed || to == Blocked
	case Working:
		return to == Working || to == Waiting || to == Done || to == Failed
	default:
		return false // terminal states never reopen
	}
}

// CompactStep makes any text fit to be a step: one line, no terminal controls,
// and no longer than MaxStepRunes.
func CompactStep(value string) string {
	value = strings.Join(strings.Fields(stripControls(value)), " ")
	runes := []rune(value)
	if len(runes) <= MaxStepRunes {
		return value
	}
	return string(runes[:MaxStepRunes-1]) + "…"
}

// stripControls removes terminal control input before a concurrent
// producer can hand it to any surface. CSI and OSC sequences are consumed as
// units so an ANSI colour does not degrade into visible "[31m" text.
func stripControls(value string) string {
	var safe strings.Builder
	for index := 0; index < len(value); {
		if value[index] == 0x1b {
			index = skipEscape(value, index)
			continue
		}
		if value[index] < 0x20 || value[index] == 0x7f {
			safe.WriteByte(' ')
			index++
			continue
		}
		r, size := utf8.DecodeRuneInString(value[index:])
		if r == utf8.RuneError && size == 1 {
			safe.WriteRune(utf8.RuneError)
			index++
			continue
		}
		safe.WriteRune(r)
		index += size
	}
	return safe.String()
}

func skipEscape(value string, start int) int {
	next := start + 1
	if next >= len(value) {
		return next
	}
	switch value[next] {
	case '[': // CSI: parameters/intermediates followed by one final byte.
		next++
		for next < len(value) {
			final := value[next]
			next++
			if final >= 0x40 && final <= 0x7e {
				break
			}
		}
		return next
	case ']': // OSC: BEL or ST terminates the string.
		next++
		for next < len(value) {
			if value[next] == 0x07 {
				return next + 1
			}
			if value[next] == 0x1b && next+1 < len(value) && value[next+1] == '\\' {
				return next + 2
			}
			next++
		}
		return next
	default:
		for next < len(value) && value[next] >= 0x20 && value[next] <= 0x2f {
			next++
		}
		if next < len(value) {
			next++
		}
		return next
	}
}
