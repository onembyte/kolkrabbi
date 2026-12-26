package saga

import (
	"bufio"
	"encoding/json"
	"fmt"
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

// Saga status values describe the lifecycle of the whole progression. Budget
// limits are pauses, so they intentionally keep the resumable in-progress
// value; completed and blocked are terminal and must not be reopened by a
// later wake.
const (
	SagaStatusInProgress = "in-progress"
	SagaStatusCompleted  = "completed"
	SagaStatusBlocked    = "blocked"
)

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
	OpenRisks      []string              `json:"open_risks,omitempty"`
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

// The sections of SAGA.md.
const (
	sectionCriteria = "Acceptance Criteria"
	sectionChapters = "Chapter Log"
	sectionRisks    = "Open Risks & Notes"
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

	if len(s.Criteria) > 0 {
		b.WriteString("## " + sectionCriteria + "\n")
		for _, c := range s.Criteria {
			mark := " "
			if c.Done {
				mark = "x"
			}
			fmt.Fprintf(&b, "- [%s] %s\n", mark, c.Description)
		}
		b.WriteString("\n")
	}

	if len(s.Chapters) > 0 {
		b.WriteString("## " + sectionChapters + "\n\n")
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
			b.WriteString("\n")
		}
	}

	if len(s.OpenRisks) > 0 {
		b.WriteString("## " + sectionRisks + "\n")
		for _, r := range s.OpenRisks {
			fmt.Fprintf(&b, "- %s\n", r)
		}
		b.WriteString("\n")
	}

	return b.String()
}

func ParseSagaMarkdown(data string) (*SagaState, error) {
	s := &SagaState{
		MaxChapters: 15,
		CostLimit:   5.00,
	}

	scanner := bufio.NewScanner(strings.NewReader(data))
	scanner.Buffer(nil, len(data)+1) // a mark is one line, however many files it names
	var currentSection string
	var currentChapter *Chapter
	var text textReader

	for scanner.Scan() {
		if text.goesOn(scanner.Text()) {
			continue
		}
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}

		if strings.HasPrefix(line, "# SAGA:") {
			text.begin(&s.Goal, strings.TrimPrefix(line, "# SAGA:"))
			continue
		}

		if strings.HasPrefix(line, "## ") {
			if currentChapter != nil {
				s.Chapters = append(s.Chapters, *currentChapter)
				currentChapter = nil
			}
			currentSection = strings.TrimPrefix(line, "## ")
			continue
		}

		if strings.HasPrefix(line, "### Chapter ") {
			if currentChapter != nil {
				s.Chapters = append(s.Chapters, *currentChapter)
			}
			chHeader := strings.TrimPrefix(line, "### Chapter ")
			parts := strings.SplitN(chHeader, ":", 2)
			num, _ := strconv.Atoi(strings.TrimSpace(parts[0]))
			title := ""
			if len(parts) > 1 {
				title = strings.TrimSpace(parts[1])
			}
			currentChapter = &Chapter{
				Number: num,
				Title:  title,
			}
			continue
		}

		switch currentSection {
		case "":
			if strings.HasPrefix(line, "- **Goal**:") {
				text.begin(&s.Goal, strings.TrimPrefix(line, "- **Goal**:"))
			} else if strings.HasPrefix(line, "- **Started**:") {
				val := strings.TrimSpace(strings.TrimPrefix(line, "- **Started**:"))
				if t, err := time.Parse(timeFormat, val); err == nil {
					s.Started = t
				}
			} else if strings.HasPrefix(line, "- **Status**:") {
				val := strings.TrimSpace(strings.TrimPrefix(line, "- **Status**:"))
				if idx := strings.Index(val, "("); idx != -1 {
					s.Status = strings.TrimSpace(val[:idx])
					inner := val[idx+1:]
					if cidx := strings.Index(inner, "Chapter "); cidx != -1 {
						setInts(numbersIn(inner[cidx:], "Chapter", "/"), &s.ActiveChapter, &s.MaxChapters)
					}
				} else {
					s.Status = val
				}
			} else if strings.HasPrefix(line, "- **Cumulative Cost**:") {
				val := strings.TrimSpace(strings.TrimPrefix(line, "- **Cumulative Cost**:"))
				setFloats(numbersIn(val, "$", "/ $"), &s.CumulativeCost, &s.CostLimit)
			} else if strings.HasPrefix(line, "- **Strikes**:") {
				val := strings.TrimSpace(strings.TrimPrefix(line, "- **Strikes**:"))
				setInts(numbersIn(val, "", "/"), &s.Strikes, &s.MaxStrikes)
			}
		case sectionCriteria:
			if strings.HasPrefix(line, "- [") && len(line) > 5 {
				done := line[3] == 'x' || line[3] == 'X'
				desc := strings.TrimSpace(line[5:])
				s.Criteria = append(s.Criteria, AcceptanceCriterion{
					Description: desc,
					Done:        done,
				})
			}
		case sectionChapters:
			if currentChapter != nil {
				if strings.HasPrefix(line, "- **Status**:") {
					currentChapter.Status = ChapterStatus(strings.TrimSpace(strings.TrimPrefix(line, "- **Status**:")))
				} else if strings.HasPrefix(line, "- **Changes**:") {
					changesStr := strings.TrimSpace(strings.TrimPrefix(line, "- **Changes**:"))
					for _, c := range strings.Split(changesStr, ",") {
						if tr := strings.TrimSpace(c); tr != "" {
							currentChapter.Changes = append(currentChapter.Changes, tr)
						}
					}
				} else if strings.HasPrefix(line, "- **Verification**:") {
					text.begin(&currentChapter.Verification, strings.TrimPrefix(line, "- **Verification**:"))
				} else if strings.HasPrefix(line, "- **Commit**:") {
					val := strings.TrimSpace(strings.TrimPrefix(line, "- **Commit**:"))
					currentChapter.Commit = strings.Trim(val, "`")
				} else if strings.HasPrefix(line, "- **Mark**:") {
					var mark ChapterMark
					if err := json.Unmarshal([]byte(strings.TrimSpace(strings.TrimPrefix(line, "- **Mark**:"))), &mark); err == nil {
						currentChapter.Mark = &mark
					}
				} else if at, is := strings.CutPrefix(line, "- **At Work**:"); is {
					var worked []span
					if err := json.Unmarshal([]byte(at), &worked); err == nil {
						currentChapter.Worked = worked
					}
				} else if strings.HasPrefix(line, "- **Cost**:") {
					val := strings.TrimSpace(strings.TrimPrefix(line, "- **Cost**:"))
					found := numbersIn(val, "$", "·")
					setFloats(found[:min(1, len(found))], &currentChapter.CostUSD)
					setInts(found[min(1, len(found)):], &currentChapter.DurationSec)
				}
			}
		case sectionRisks:
			if strings.HasPrefix(line, "- ") {
				s.OpenRisks = append(s.OpenRisks, strings.TrimSpace(strings.TrimPrefix(line, "- ")))
			}
		}
	}

	text.end()
	if currentChapter != nil {
		s.Chapters = append(s.Chapters, *currentChapter)
	}

	return s, scanner.Err()
}
