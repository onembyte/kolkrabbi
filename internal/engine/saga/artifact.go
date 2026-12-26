package saga

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io/fs"
	"path"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

type ChapterStatus string

const (
	StatusPending   ChapterStatus = "pending"
	StatusPlanning  ChapterStatus = "planning"
	StatusExecuting ChapterStatus = "executing"
	StatusVerifying ChapterStatus = "verifying"
	StatusDone      ChapterStatus = "completed"
	StatusFailed    ChapterStatus = "failed"
	StatusBlocked   ChapterStatus = "blocked"
	StatusAborted   ChapterStatus = "aborted"
)

// readStatus reads the status of a chapter, which a person can have written. A word that kolk
// does not know stays as it is.
func readStatus(word string) ChapterStatus {
	status := ChapterStatus(strings.ToLower(word))
	switch {
	case status == "done":
		return StatusDone
	case status == StatusVerifying: // it was stopped in the middle, and the work is not checked
		return StatusExecuting
	case status.known():
		return status
	}
	return ChapterStatus(word)
}

func (s ChapterStatus) known() bool {
	switch s {
	case StatusPending, StatusPlanning, StatusExecuting, StatusVerifying, StatusDone, StatusFailed, StatusBlocked, StatusAborted:
		return true
	}
	return false
}

// Saga status values describe the lifecycle of the whole progression. Budget
// limits are pauses, so they intentionally keep the resumable in-progress
// value; completed and blocked are terminal and must not be reopened by a
// later wake.
const (
	SagaStatusInProgress = "in-progress"
	SagaStatusCompleted  = "completed"
	SagaStatusBlocked    = "blocked"
)

// readSagaStatus is readStatus for the whole saga.
func readSagaStatus(words string) string {
	switch status := strings.ToLower(words); status {
	case SagaStatusCompleted, SagaStatusBlocked, SagaStatusInProgress:
		return status
	case "done":
		return SagaStatusCompleted
	case "in progress", "in_progress":
		return SagaStatusInProgress
	}
	return words
}

// ValidateTransition enforces valid chapter lifecycle progression per
// docs/plan/10-saga-loop.md §1.
func ValidateTransition(from, to ChapterStatus) error {
	switch from {
	case StatusPending:
		if to == StatusPlanning || to == StatusAborted {
			return nil
		}
	case StatusPlanning:
		if to == StatusExecuting || to == StatusBlocked || to == StatusAborted {
			return nil
		}
	case StatusExecuting:
		if to == StatusVerifying || to == StatusFailed || to == StatusAborted {
			return nil
		}
	case StatusVerifying:
		if to == StatusDone || to == StatusFailed || to == StatusAborted {
			return nil
		}
	case StatusFailed:
		if to == StatusPlanning || to == StatusAborted || to == StatusBlocked {
			return nil
		}
	case StatusDone, StatusAborted:
		return fmt.Errorf("cannot transition terminal chapter status %q to %q", from, to)
	}
	return fmt.Errorf("illegal chapter status transition from %q to %q", from, to)
}

type Chapter struct {
	Number       int           `json:"number"`
	Title        string        `json:"title"`
	Status       ChapterStatus `json:"status"`
	Changes      []string      `json:"changes,omitempty"`
	Verification string        `json:"verification,omitempty"`
	Commit       string        `json:"commit,omitempty"`
	CostUSD      float64       `json:"cost_usd,omitempty"`
	DurationSec  int           `json:"duration_sec,omitempty"`
	// Mark is where the tree stood when the chapter began: what a rollback
	// restores to, so the user's own uncommitted work survives it (V34.3c).
	Mark *ChapterMark `json:"mark,omitempty"`
	// Worked says when the chapter was at work, each attempt for itself. What git ignores and
	// was written then is what it has built, and not the person's.
	Worked []span `json:"worked,omitempty"`
	// Again says that this is not the first attempt, and GoesOn that it is the last one, which
	// goes on where it stopped. They are for the worker, and in no file.
	Again  bool `json:"-"`
	GoesOn bool `json:"-"`
	// below is what a person has written about it in SAGA.md.
	below notes
}

// ChapterMark records the worktree at chapter start. Snapshot is a commit
// object made by `git stash create` -- the tree as it was, including the
// user's uncommitted edits, without touching their history; empty when the
// tree was clean, meaning HEAD. Untracked lists the untracked files that
// already existed, so a rollback knows which untracked files are the
// chapter's to remove. See remember for how a name is written there.
type ChapterMark struct {
	Snapshot  string   `json:"snapshot,omitempty"`
	Untracked []string `json:"untracked,omitempty"`
	// Kept is a tree of git with the text of those, but for what is large. No commit has it.
	// KeptAfter has them as an attempt left them, like After.
	Kept      string `json:"kept,omitempty"`
	KeptAfter string `json:"keptAfter,omitempty"`
	// Head is the commit the tree stood on when the mark was taken. A resume
	// that finds HEAD elsewhere knows the chapter was committed and only its
	// record was lost; rolling back to the snapshot then would revert the
	// committed work in the worktree (V34.3e.3).
	Head string `json:"head,omitempty"`
	// Branch is the one that the person was on, by its full name, or noBranch.
	Branch string `json:"branch,omitempty"`
	// At is when the mark was taken, in seconds. A commit from before is not the chapter's.
	At int64 `json:"at,omitempty"`
	// Since is when the chapter began, in nanoseconds, also in the mark of one that goes on.
	// What was last written before that is not its text. Marks up to 1.3.7 do not say it.
	Since int64 `json:"since,omitempty"`
	// Exact says that Untracked has every name as it is. In a mark of 1.3.7 or before
	// the names have no spaces around them, and the list can end at a megabyte.
	Exact bool `json:"exact,omitempty"`
	// After is the tree as an attempt left it that did not become a commit, and Staged
	// what was staged then. They are empty while it runs, and when it was killed.
	After  string `json:"after,omitempty"`
	Staged string `json:"staged,omitempty"`
	// Ended is where an attempt left the person that had made commits, or had changed to
	// another branch: see commandCheckpointer.place. As long as they are there, and nobody
	// has done anything with those commits, they are the attempt's to take back.
	Ended string `json:"ended,omitempty"`
	// Request is what the session has saved of the attempt, to go on with: it waits for a
	// limit, or its model failed. It is the ID of a continuity.Run.
	Request string `json:"request,omitempty"`
	// FromIgnored are files that an attempt left with the text of one that git ignored. That
	// can be gone, and then nothing else says so when the attempt goes on.
	FromIgnored []string `json:"fromIgnored,omitempty"`
	// ignored are the files that git ignored then. They are the person's, also when the
	// chapter has git see them. There can be very many, so they are in no file: when an
	// attempt has ended they are not in After, which says the same to the next one.
	ignored []string
	// uncopied are the untracked files that Kept does not have, as they were on disk. It is in
	// no file: when an attempt has ended, that was said.
	uncopied map[string]fs.FileInfo
	// texts is what kolk knows of those by, under another name. It is in no file either.
	texts []ignoredText
	// waited are the chapter's files that the person may have changed while it waited, when
	// it had made commits before that. Those files can be in them.
	waited map[string]bool
}

// remember notes down the untracked files. JSON has only text, so a name that is not is
// written in quotes, with numbers. So is one that begins with a quote itself. Git wrote
// those the same way in the marks of earlier versions, and more names besides.
func (m *ChapterMark) remember(untracked []string) {
	m.Untracked = nil
	for _, name := range untracked {
		if strings.HasPrefix(name, `"`) || !utf8.ValidString(name) {
			name = strconv.Quote(name)
		}
		m.Untracked = append(m.Untracked, name)
	}
}

// untracked is the list that remember was given.
func (m *ChapterMark) untracked() []string {
	names := slices.Clone(m.Untracked)
	for i, name := range names {
		if real, err := strconv.Unquote(name); err == nil && strings.HasPrefix(name, `"`) {
			names[i] = real
		}
	}
	return names
}

// outside are files of the person's that are not in git, and the folders that those are in.
type outside struct{ names, folders map[string]bool }

func outsideOf(names []string) outside {
	t := outside{make(map[string]bool, len(names)), map[string]bool{}}
	for _, name := range names {
		t.names[name] = true
		for in := path.Dir(name); in != "." && !t.folders[in]; in = path.Dir(in) {
			t.folders[in] = true
		}
	}
	return t
}

// has reports whether a file is one of them. A repository inside the project is one name
// with a slash behind it, and the index has it without. What is in it is theirs as well,
// and git sees that when it is no repository any more.
func (t outside) has(name string) bool {
	for on := strings.TrimSuffix(name, "/"); on != "."; on = path.Dir(on) {
		if t.names[on+"/"] {
			return true
		}
	}
	return t.names[name]
}

// theirs are those that were there at the mark.
func (m *ChapterMark) theirs() outside { return outsideOf(append(m.untracked(), m.ignored...)) }

// madeSince returns those of the files that were not there at the mark, out of git. A
// folder with files of the person's that has become a repository is in around: it is one
// name for git, and not the chapter's to commit or to remove.
func (m *ChapterMark) madeSince(repoDir string, files []string) (made, around []string) {
	theirs, size := m.theirs(), 0
	for _, name := range m.Untracked {
		size += len(name) + 1
	}
	if !m.Exact && size >= 1<<20-1<<10 {
		return nil, nil // the list was cut, and nobody knows whose the others are
	}
	for _, name := range files {
		if theirs.has(name) || !m.Exact && theirs.names[strings.TrimSpace(name)] {
			continue
		}
		if theirs.folders[strings.TrimSuffix(name, "/")] {
			if on, _ := onDisk(repoDir, name); strings.HasSuffix(on, "/") {
				around = append(around, on)
				continue
			}
		}
		made = append(made, name)
	}
	return made, around
}

type AcceptanceCriterion struct {
	Description string `json:"description"`
	Done        bool   `json:"done"`
	below       notes
}

type SagaState struct {
	Goal           string                `json:"goal"`
	Started        time.Time             `json:"started"`
	Status         string                `json:"status"`
	ActiveChapter  int                   `json:"active_chapter"`
	MaxChapters    int                   `json:"max_chapters"`
	CumulativeCost float64               `json:"cumulative_cost"`
	CostLimit      float64               `json:"cost_limit"`
	Strikes        int                   `json:"strikes,omitempty"`
	MaxStrikes     int                   `json:"max_strikes,omitempty"`
	Criteria       []AcceptanceCriterion `json:"criteria"`
	Chapters       []Chapter             `json:"chapters"`
	// notes is what else a person has written into SAGA.md, by section: "" is what comes before
	// the first.
	notes map[string]*sectionNotes
}

const DefaultMaxStrikes = 3

// RecordGateFailure accounts for one consecutive failed chapter gate and
// blocks the saga when the bounded doom-loop threshold is reached.
func RecordGateFailure(s *SagaState) error {
	if s == nil {
		return fmt.Errorf("saga: state is required")
	}
	max := s.MaxStrikes
	if max <= 0 {
		max = DefaultMaxStrikes
		s.MaxStrikes = max
	}
	s.Strikes++
	if s.Strikes >= max {
		s.Status = SagaStatusBlocked
	}
	return nil
}

// RecordChapterSuccess clears consecutive failures after a verified chapter.
func RecordChapterSuccess(s *SagaState) error {
	if s == nil {
		return fmt.Errorf("saga: state is required")
	}
	s.Strikes = 0
	return nil
}

const timeFormat = "2006-01-02 15:04:05"

// gatesPassed is what a chapter says that is done.
const gatesPassed = "quality gates passed"

// The sections of SAGA.md.
const (
	sectionCriteria = "Acceptance Criteria"
	sectionChapters = "Chapter Log"
	sectionRisks    = "Open Risks & Notes" // it is all theirs
)

func FormatSagaMarkdown(s *SagaState) string {
	var b strings.Builder

	title, _, _ := strings.Cut(s.Goal, "\n")
	fmt.Fprintf(&b, "# SAGA: %s\n\n", title)
	fmt.Fprintf(&b, "- **Goal**: %s\n", textLines(s.Goal))
	if !s.Started.IsZero() {
		fmt.Fprintf(&b, "- **Started**: %s\n", s.Started.Format(timeFormat))
	}
	status := s.Status
	if status == "" {
		status = SagaStatusInProgress
	}
	maxChap := s.MaxChapters
	if maxChap == 0 {
		maxChap = 15
	}
	fmt.Fprintf(&b, "- **Status**: %s (Chapter %d / %d)\n", status, s.ActiveChapter, maxChap)

	costLimit := s.CostLimit
	if costLimit == 0 {
		costLimit = 5.00
	}
	fmt.Fprintf(&b, "- **Cumulative Cost**: $%.2f / $%.2f limit\n\n", s.CumulativeCost, costLimit)
	if s.Strikes > 0 || s.MaxStrikes > 0 {
		maxStrikes := s.MaxStrikes
		if maxStrikes <= 0 {
			maxStrikes = DefaultMaxStrikes
		}
		fmt.Fprintf(&b, "- **Strikes**: %d / %d\n\n", s.Strikes, maxStrikes)
	}

	head := s.notesIn("")
	head.below.write(&b, true, "\n")
	head.after.write(&b, true, "\n")

	theirs := s.notesIn(sectionCriteria)
	if len(s.Criteria)+len(theirs.below) > 0 {
		b.WriteString("## " + sectionCriteria + "\n")
		theirs.below.write(&b, false, "")
		for i, c := range s.Criteria {
			if i == 0 && len(theirs.below) > 0 {
				b.WriteString("\n")
			}
			mark := " "
			if c.Done {
				mark = "x"
			}
			fmt.Fprintf(&b, "- [%s] %s\n", mark, c.Description)
			c.below.write(&b, false, "")
		}
		b.WriteString("\n")
	}
	theirs.after.write(&b, true, "\n")

	theirs = s.notesIn(sectionChapters)
	if len(s.Chapters)+len(theirs.below) > 0 {
		b.WriteString("## " + sectionChapters + "\n\n")
		theirs.below.write(&b, true, "\n")
		for _, ch := range s.Chapters {
			fmt.Fprintf(&b, "### Chapter %d: %s\n", ch.Number, ch.Title)
			fmt.Fprintf(&b, "- **Status**: %s\n", ch.Status)
			if len(ch.Changes) > 0 {
				fmt.Fprintf(&b, "- **Changes**: %s\n", strings.Join(ch.Changes, ", "))
			}
			if ch.Verification != "" {
				fmt.Fprintf(&b, "- **Verification**: %s\n", textLines(ch.Verification))
			}
			if ch.Commit != "" {
				fmt.Fprintf(&b, "- **Commit**: `%s`\n", ch.Commit)
			}
			if ch.Mark != nil {
				if encoded, err := json.Marshal(ch.Mark); err == nil {
					fmt.Fprintf(&b, "- **Mark**: %s\n", encoded)
				}
			}
			if len(ch.Worked) > 0 {
				if encoded, err := json.Marshal(ch.Worked); err == nil {
					fmt.Fprintf(&b, "- **At Work**: %s\n", encoded)
				}
			}
			if ch.CostUSD > 0 || ch.DurationSec > 0 {
				fmt.Fprintf(&b, "- **Cost**: $%.2f · %ds\n", ch.CostUSD, ch.DurationSec)
			}
			ch.below.write(&b, false, "")
			b.WriteString("\n")
		}
	}
	theirs.after.write(&b, true, "\n")

	return b.String()
}

func ParseSagaMarkdown(data string) (*SagaState, error) {
	s := &SagaState{
		MaxChapters: 15,
		CostLimit:   5.00,
	}

	scanner := bufio.NewScanner(strings.NewReader(data))
	scanner.Buffer(nil, len(data)+1) // a mark is one line, however many files it names
	var section, title string
	var chapter *Chapter
	var text textReader
	titled, inTheirs := false, false // whether the title was there, and a section of theirs has begun
	closeChapter := func() {
		if chapter != nil {
			if chapter.Status == "" { // a person has added it
				chapter.Status = StatusPending
			}
			s.Chapters = append(s.Chapters, *chapter)
			chapter = nil
		}
	}
	// take keeps a line of a person's where it stands.
	blank, apart := 0, false
	take := func(line string) {
		at := &s.place(section).below
		switch {
		case inTheirs:
			at = &s.place(section).after
		case chapter != nil:
			at = &chapter.below
		case section == sectionCriteria && len(s.Criteria) > 0:
			at = &s.Criteria[len(s.Criteria)-1].below
		}
		at.add(line, blank, apart)
		blank, apart = 0, false
	}

	for scanner.Scan() {
		line := scanner.Text()
		if text.goesOn(line) {
			continue
		}
		if strings.TrimSpace(line) == "" {
			blank++
			continue
		}
		heading, isSection := strings.CutPrefix(line, "## ")
		heading = strings.TrimSpace(heading)
		own := true // the saga's
		switch {
		case strings.HasPrefix(line, "# SAGA:") && !titled:
			titled, inTheirs = true, false
			text.begin(&title, strings.TrimPrefix(line, "# SAGA:"))
		case isSection && (heading == sectionCriteria || heading == sectionChapters):
			closeChapter()
			section, inTheirs = heading, false
		case isSection:
			inTheirs, own = true, false
		case strings.HasPrefix(line, "### Chapter ") && (!inTheirs || section == sectionChapters):
			closeChapter()
			section, inTheirs = sectionChapters, false
			number, name, _ := strings.Cut(strings.TrimPrefix(line, "### Chapter "), ":")
			chapter = &Chapter{Title: strings.TrimSpace(name)}
			chapter.Number, _ = strconv.Atoi(strings.TrimSpace(number))
		default:
			own = !inTheirs && s.readField(line, section, chapter, &text)
		}
		if own {
			blank, apart = 0, true
		} else {
			take(line)
		}
	}

	text.end()
	closeChapter()
	s.takeTitle(title)
	return s, scanner.Err()
}

// takeTitle has the goal from the title of a file that says it nowhere else. Up to 1.3.7 all
// of a goal's lines were in both.
func (s *SagaState) takeTitle(title string) {
	if s.Goal == "" {
		s.Goal = title
	} else if _, more, _ := strings.Cut(title, "\n"); more != "" && title != s.Goal {
		below := &s.place("").below
		*below = append(strings.Split(more, "\n"), *below...)
	}
}

// readField takes a line that is the saga's own, and reports whether it was.
func (s *SagaState) readField(line, section string, chapter *Chapter, text *textReader) bool {
	field := func(name string) (value string, is bool) {
		value, is = strings.CutPrefix(line, "- **"+name+"**:")
		return strings.TrimSpace(value), is
	}
	switch {
	case section == "":
		if value, is := field("Goal"); is {
			text.begin(&s.Goal, value)
		} else if value, is := field("Started"); is {
			if at, err := time.Parse(timeFormat, value); err == nil {
				s.Started = at
			}
		} else if value, is := field("Status"); is {
			status, inner, _ := strings.Cut(value, "(")
			s.Status = readSagaStatus(strings.TrimSpace(status))
			if i := strings.Index(inner, "Chapter "); i >= 0 {
				setInts(numbersIn(inner[i:], "Chapter", "/"), &s.ActiveChapter, &s.MaxChapters)
			}
		} else if value, is := field("Cumulative Cost"); is {
			setFloats(numbersIn(value, "$", "/ $"), &s.CumulativeCost, &s.CostLimit)
		} else if value, is := field("Strikes"); is {
			setInts(numbersIn(value, "", "/"), &s.Strikes, &s.MaxStrikes)
		} else {
			return false
		}
		return true
	case section == sectionCriteria:
		if !strings.HasPrefix(line, "- [") || len(line) <= 5 {
			return false
		}
		s.Criteria = append(s.Criteria, AcceptanceCriterion{
			Description: strings.TrimSpace(line[5:]),
			Done:        line[3] == 'x' || line[3] == 'X',
		})
		return true
	case chapter == nil:
		return false
	}
	if value, is := field("Status"); is {
		chapter.Status = readStatus(value)
	} else if value, is := field("Changes"); is {
		for _, change := range strings.Split(value, ",") {
			if change = strings.TrimSpace(change); change != "" {
				chapter.Changes = append(chapter.Changes, change)
			}
		}
	} else if value, is := field("Verification"); is {
		if value == gatesPassed {
			chapter.Verification = value // there is nothing more of it
		} else {
			text.begin(&chapter.Verification, value)
		}
	} else if value, is := field("Commit"); is {
		chapter.Commit = strings.Trim(value, "`")
	} else if value, is := field("Mark"); is {
		var mark ChapterMark
		if err := json.Unmarshal([]byte(value), &mark); err == nil {
			chapter.Mark = &mark
		}
	} else if value, is := field("At Work"); is {
		var worked []span
		if err := json.Unmarshal([]byte(value), &worked); err == nil {
			chapter.Worked = worked
		}
	} else if value, is := field("Cost"); is {
		found := numbersIn(value, "$", "·")
		setFloats(found[:min(1, len(found))], &chapter.CostUSD)
		setInts(found[min(1, len(found)):], &chapter.DurationSec)
	} else {
		return false
	}
	return true
}
