package saga

import "strings"

// People can edit SAGA.md: a note, a list below a criterion, a section with links. What is not
// the saga's own is theirs. It stays, line by line, in the part of the file that it is in.

// notes are lines of a person, with the empty ones before the first.
type notes []string

// sectionNotes is what they wrote in one section: below its heading, or in the header when there is
// none yet, and the sections of their own that come after it.
type sectionNotes struct{ below, after notes }

// add takes a line. Blank is how many empty ones stood before it, and apart says that something
// of the saga's stood between it and the last.
func (t *notes) add(line string, blank int, apart bool) {
	if apart && len(*t) > 0 {
		blank = 1
	}
	for range blank {
		*t = append(*t, "")
	}
	*t = append(*t, line)
}

// write writes them, and then end. Spaced says that there is an empty line before them already.
func (t notes) write(b *strings.Builder, spaced bool, end string) {
	if len(t) == 0 {
		return
	}
	if spaced && t[0] == "" {
		t = t[1:]
	}
	b.WriteString(strings.Join(t, "\n") + "\n" + end)
}

// notesIn is what they wrote in a section.
func (s *SagaState) notesIn(section string) *sectionNotes {
	if notes := s.notes[section]; notes != nil {
		return notes
	}
	return &sectionNotes{}
}

// place is where that is kept.
func (s *SagaState) place(section string) *sectionNotes {
	if s.notes == nil {
		s.notes = map[string]*sectionNotes{}
	}
	if s.notes[section] == nil {
		s.notes[section] = &sectionNotes{}
	}
	return s.notes[section]
}
