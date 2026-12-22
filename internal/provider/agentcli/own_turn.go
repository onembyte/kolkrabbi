package agentcli

import (
	"encoding/json"
	"slices"

	"github.com/onembyte/kolkrabbi/internal/provider"
)

// Claude starts turns of its own. When a command it left running ends, or one
// it was waiting for runs out of time and goes on in the background, the process
// answers that with a turn like any other: replies, tools and a result frame,
// whether or not somebody is asking something at that moment. On a process that
// serves many prompts, the next result is then not the next answer.
//
// The vendor's way to tell them apart is an id on each prompt. A turn that
// answers a prompt names it on its first reply and on its result; a turn nobody
// asked for names none, and its result says what started it.

// frameTag is what one frame says about whose turn it is part of.
type frameTag struct {
	answers []string // the prompts its turn answers
	origin  string   // what started its turn
}

// tag reads the frame's own words for whose turn it is. A field in a shape
// nobody documented reads as not there: it must never cost the frame.
func (f *wireFrame) tag() frameTag {
	var tag frameTag
	var last string
	var origin struct {
		Kind string `json:"kind"`
	}
	if json.Unmarshal(f.UserMessageUUIDs, &tag.answers) != nil {
		tag.answers = nil
	}
	if json.Unmarshal(f.UserMessageUUID, &last) == nil && last != "" {
		tag.answers = append(tag.answers, last)
	}
	if json.Unmarshal(f.Origin, &origin) == nil {
		tag.origin = origin.Kind
	}
	return tag
}

// ownTurn sorts the frames that arrive while one prompt waits for its answer.
type ownTurn struct {
	prompt string // the id the prompt was sent with
	// names is that this process names the prompts it answers. Until it has
	// done so, a frame without a name is taken for the prompt's, as it is with
	// a Claude too old to name any.
	names bool
	ours  bool // the prompt has been named: what comes now is its answer
	held  []Event
}

// take returns which events belong to the prompt's turn, and which to one
// Claude started by itself. Both are empty while that cannot be told yet, which
// is never so for a turn of the prompt's own: its first reply names it.
func (o *ownTurn) take(events []Event, tag frameTag) (own, others []Event) {
	named := o.prompt != "" && slices.Contains(tag.answers, o.prompt)
	o.names = o.names || len(tag.answers) > 0
	switch {
	case named:
		o.ours = true
		own, others = o.release()
		return append(own, events...), others
	case endsTurn(events):
		held := o.held
		o.held = nil
		if len(tag.answers) > 0 || tag.origin != "" && tag.origin != "human" {
			return nil, append(held, events...)
		}
		// It names nobody and nothing started it: an older Claude, or a failure
		// outside any turn. Another result may never come, so this one counts.
		return append(held, events...), nil
	case o.ours || !o.names:
		return events, nil
	default:
		o.held = append(o.held, events...)
		return nil, nil
	}
}

// release sorts what waited when the prompt is named at last. Claude names it on
// the first reply, so the replies and tools before that are of the turn the
// prompt was picked up in.
func (o *ownTurn) release() (own, others []Event) {
	for _, event := range o.held {
		if event.Kind == EventInit || event.Kind == EventLimit {
			own = append(own, event)
		} else {
			others = append(others, event)
		}
	}
	o.held = nil
	return own, others
}

func endsTurn(events []Event) bool {
	return slices.ContainsFunc(events, func(event Event) bool { return event.Kind == EventMessageCompleted })
}

// tellOwnTurn reports a turn Claude started by itself. Its tools go on record
// like any others. What it said is shown as what it is, never as an answer; a
// turn with nobody to show it to, such as the one that names the session or one
// that was cancelled, leaves it for the next. Called with s.mu held.
func (s *ClaudeSession) tellOwnTurn(events []Event, show func(string), observe func(provider.ProgressEvent), toolsOnRecord bool) {
	if len(events) == 0 && len(s.untold) == 0 {
		return // as good as every frame
	}
	recorded := make(map[string]string)
	for _, event := range events {
		switch {
		case event.Kind == EventTool && observe != nil:
			observeProviderEvent(observe, event, recorded)
			if !toolsOnRecord {
				s.untold = append(s.untold, event)
			}
		case event.Kind == EventInit || event.Kind == EventLimit || event.Kind == EventUsage:
		default:
			s.untold = append(s.untold, event)
		}
	}
	if show == nil {
		return
	}
	untold := s.untold
	s.untold = nil
	said := false
	say := func(text string) {
		if text == "" {
			return
		}
		if !said {
			said = true
			show("\n· something claude had left running ended, and it went on by itself:\n")
		}
		show(text)
	}
	reply, tools := "", make(map[string]string)
	for _, event := range untold {
		switch event.Kind {
		case EventMessageDelta:
			reply = event.Text
			say(event.Text + "\n")
		case EventMessageCompleted:
			// The result repeats the last reply, when there was one.
			if event.Text != "" && reply == "" {
				say(event.Text + "\n")
			}
			reply = ""
		case EventError:
			say("→ error: " + oneLine(event.Error, 100) + "\n")
		case EventTool:
			say(toolTrail(event, tools))
		}
	}
	if said {
		show("\n")
	}
}
