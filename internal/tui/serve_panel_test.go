package tui

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

// The serve panel (owner leaf, 2026-10-27): the session's own `ollama serve`,
// started automatically, with its live output in a right-side panel like a
// browser's inspect view. It is not an overlay — the composer stays live —
// it is a column the transcript shares, exactly the way the agents window is.

func servePanelModel(header string, lines ...string) *Model {
	m := New(Status{})
	m.ShowServePanel(true)
	m.SetServeOutput(header, lines)
	return m
}

func TestServePanelRendersHeaderAndTailInTheRightColumn(t *testing.T) {
	m := servePanelModel("running on 127.0.0.1:43111 · pid 7",
		"listening on 127.0.0.1:43111", "GET /api/tags 200")
	rows := m.viewRows(100, 24, 0)
	if len(rows) == 0 {
		t.Fatal("no rows")
	}
	inner := 100 - agentWindowWidth(100) - 1
	sawHeader, sawLine := false, false
	for index, row := range rows {
		if row.right == "" {
			continue
		}
		if !strings.HasPrefix(row.right, "│ ") {
			t.Fatalf("panel row %d is not boxed: %q", index, row.right)
		}
		if cellWidth(row.text) > inner {
			t.Fatalf("transcript row %d not clipped for the panel: %q", index, row.text)
		}
		if strings.Contains(row.right, "ollama serve — running on 127.0.0.1:43111") {
			sawHeader = true
		}
		if strings.Contains(row.right, "GET /api/tags 200") {
			sawLine = true
		}
	}
	if !sawHeader || !sawLine {
		t.Fatalf("panel missing header=%v line=%v", sawHeader, sawLine)
	}
	// The panel is a console: the newest line sits at its bottom — the
	// lowest row the panel occupies.
	lowest := -1
	for index, row := range rows {
		if row.right != "" {
			lowest = index
		}
	}
	if lowest < 0 || !strings.Contains(rows[lowest].right, "GET /api/tags 200") {
		t.Fatalf("newest output is not at the panel's bottom: %q", rows[max(lowest, 0)].right)
	}
}

func TestServePanelIsAbsentUntilOpenedAndHidesWhenClosed(t *testing.T) {
	shut := New(Status{})
	shut.SetServeOutput("running", []string{"a line"})
	if rows := shut.viewRows(100, 24, 0); panelRowCount(rows) != 0 {
		t.Fatal("a panel that was never opened rendered rows")
	}
	closed := servePanelModel("running", "a line")
	closed.ShowServePanel(false)
	if rows := closed.viewRows(100, 24, 0); panelRowCount(rows) != 0 {
		t.Fatal("ShowServePanel(false) left the panel on screen")
	}
	open := servePanelModel("running", "a line")
	if rows := open.viewRows(100, 24, 0); panelRowCount(rows) == 0 {
		t.Fatal("an open panel rendered nothing")
	}
	// Below the two-column width the panel stays out of the way, exactly as
	// the agents window does.
	if rows := open.viewRows(60, 24, 0); panelRowCount(rows) != 0 {
		t.Fatal("the panel rendered on a narrow screen")
	}
}

func TestSetServeOutputSanitizesChildTextAndKeepsTheRecentTail(t *testing.T) {
	m := New(Status{})
	m.ShowServePanel(true)
	m.SetServeOutput("running\x1b[2m dim", []string{"clean line", "\x1b]52;c;abc\x07 injection attempt", "\x00control"})
	rows := m.viewRows(100, 24, 0)
	joined := ""
	for _, row := range rows {
		joined += row.right
	}
	if strings.Contains(joined, "\x1b") || strings.Contains(joined, "\x00") {
		t.Fatalf("unsanitized server output reached the frame: %q", joined)
	}
	if !strings.Contains(joined, "clean line") {
		t.Fatal("the clean line is missing from the panel")
	}

	m.SetServeOutput("running", make([]string, 60))
	many := make([]string, 60)
	for index := range many {
		many[index] = "log line " + strconv.Itoa(index)
	}
	m.SetServeOutput("running", many)
	lines := serveTailLines(t, m)
	if len(lines) > maxServePanelLines {
		t.Fatalf("kept %d lines, want at most %d", len(lines), maxServePanelLines)
	}
	if len(lines) == 0 || !strings.Contains(lines[len(lines)-1], "log line 59") {
		t.Fatalf("the newest line did not survive the bound: %v", lines)
	}
}

func serveTailLines(t *testing.T, m *Model) []string {
	t.Helper()
	rows := m.viewRows(100, 24, 0)
	lines := make([]string, 0, len(rows))
	for _, row := range rows {
		if strings.HasPrefix(row.right, "│ ") {
			lines = append(lines, row.right)
		}
	}
	return lines
}

func TestServePanelSharesTheColumnWithTheAgentsWindowWithoutOverlap(t *testing.T) {
	m := servePanelModel("running", "line one", "line two")
	m.SetAgentStatuses([]AgentStatus{{ID: "a", Index: 1, Total: 1, Summary: "task", State: "working", Model: "ollama/x:7b"}})
	rows := m.viewRows(100, 40, 0)
	agentRows, panelRows := 0, 0
	for _, row := range rows {
		if strings.Contains(row.right, "agents ") {
			agentRows++
		}
		if strings.Contains(row.right, "ollama serve") {
			panelRows++
		}
	}
	if agentRows == 0 || panelRows == 0 {
		t.Fatalf("agents rows %d, serve rows %d: both windows must render", agentRows, panelRows)
	}
}

func TestServePanelCollapsesWhenThereIsNoRoomForTwoColumns(t *testing.T) {
	m := servePanelModel("running", "line")
	rows := m.viewRows(100, 6, 0)
	for _, row := range rows {
		if strings.Contains(row.right, "ollama serve") && strings.Contains(row.right, "│ ") {
			// Present only if it fits; what must never happen is a broken
			// frame: no negative indexes, no row wider than the screen.
			if cellWidth(row.right) > 100 {
				t.Fatalf("panel row wider than the screen: %q", row.right)
			}
		}
	}
}

func TestControllerShowsAndHidesTheServePanel(t *testing.T) {
	c := NewController(Status{}, defaultDraftSize)
	c.ShowServePanel(true)
	rows := c.screen.viewRows(100, 24, 0)
	if panelRowCount(rows) == 0 {
		t.Fatal("the controller did not open the serve panel")
	}
	c.ShowServePanel(false)
	if rows := c.screen.viewRows(100, 24, 0); panelRowCount(rows) != 0 {
		t.Fatal("the controller did not close the serve panel")
	}
}

func panelRowCount(rows []viewRow) int {
	count := 0
	for _, row := range rows {
		if strings.HasPrefix(row.right, "│ ") {
			count++
		}
	}
	return count
}

// told is a conversation in which each word has a number, in every shape that an answer has.
func told(blocks int) (text string, words int) {
	next := func(count int) string {
		row := make([]string, count)
		for i := range row {
			row[i] = fmt.Sprintf("w%d", words)
			words++
		}
		return strings.Join(row, " ")
	}
	var b strings.Builder
	for range blocks {
		fmt.Fprintf(&b, "%s\n\n- %s\n- %s\n\n1. %s\n\n> %s\n\n%s\n", next(40), next(30), next(3), next(25), next(30), next(1))
	}
	return b.String(), words
}

var numbered = regexp.MustCompile(`\bw(\d+)\b`)

// inOrder fails unless rows have each word of the conversation once, one after another.
func inOrder(t *testing.T, rows []string, words int) {
	t.Helper()
	var seen []string
	for _, row := range rows {
		for _, word := range numbered.FindAllStringSubmatch(stripANSI(row), -1) {
			seen = append(seen, word[1])
		}
	}
	for want := range max(words, len(seen)) {
		if want >= len(seen) || seen[want] != strconv.Itoa(want) {
			t.Fatalf("word %d of %d is missing or out of place, %d were shown", want, words, len(seen))
		}
	}
}

// The panel opens by itself, stays, and is beside the newest lines. They are wrapped there: when
// they were cut, what kolk had just said could not be read.
func TestTheServePanelHidesNothingOfTheConversation(t *testing.T) {
	text, words := told(1)
	for _, width := range []int{80, 100, 140, 220} {
		t.Run(strconv.Itoa(width), func(t *testing.T) {
			m := servePanelModel("running", "one", "two", "three")
			// A word without end fills its rows to the last cell.
			m.AppendTranscript(text + strings.Repeat("x", 3*width) + "\n")
			rows := m.viewRows(width, 60, 0)
			if panelRowCount(rows) != 4 {
				t.Fatalf("the panel has %d rows", panelRowCount(rows))
			}
			var shown []string
			for _, row := range rows {
				if row.right != "" && cellWidth(row.text)+1+cellWidth(row.right) > width {
					t.Errorf("no room for the panel beside %q", row.text)
				}
				shown = append(shown, row.text)
			}
			inOrder(t, shown, words)
		})
	}
}

// What has left the frame is in the scrollback, where there is no panel: it has the whole width
// there, and it is there once.
func TestWhatScrollsAwayFromTheServePanelIsWholeAndWide(t *testing.T) {
	const width, height = 100, 24
	text, words := told(4)
	whole := NewController(Status{}, defaultDraftSize)
	whole.AppendTranscript(text)
	want := whole.Remaining(width)

	c := NewController(Status{}, defaultDraftSize)
	c.ShowServePanel(true)
	c.screen.SetServeOutput("running", []string{"one", "two"})
	var gone []string
	for _, line := range strings.SplitAfter(text, "\n") {
		c.AppendTranscript(line)
		gone = append(gone, c.CommitOverflow(width, height)...)
		view := strings.Split(c.RenderView(width, height), "\n")
		if len(view) != height {
			t.Fatalf("the frame has %d rows", len(view))
		}
	}
	if len(gone) == 0 {
		t.Fatal("nothing left the frame")
	}
	inOrder(t, append(append([]string{}, gone...), strings.Split(c.RenderView(width, height), "\n")...), words)
	if got := append(gone, c.Remaining(width)...); strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("the scrollback has\n%s\nwant\n%s", stripANSI(strings.Join(got, "\n")), stripANSI(strings.Join(want, "\n")))
	}
}

// Without a panel on the screen the conversation has all of it.
func TestTheConversationIsAsWideAsTheScreenWithoutAPanel(t *testing.T) {
	text, _ := told(1)
	for name, tc := range map[string]struct {
		width, height int
		open          bool
	}{
		"closed":        {100, 60, false},
		"narrow screen": {70, 60, true},
		"short screen":  {100, 7, true},
	} {
		t.Run(name, func(t *testing.T) {
			m := servePanelModel("running", "one")
			m.ShowServePanel(tc.open)
			m.AppendTranscript(text)
			rows, _, composer := m.layoutWithComposer(tc.width, tc.height, 0)
			want := renderMarkdownStyled(text, tc.width)
			for index := 1; index <= min(composer, len(want)); index++ {
				if got := rows[composer-index]; got.text != want[len(want)-index].text || got.right != "" {
					t.Fatalf("%d rows above the composer: %q, %q; want %q", index, got.text, got.right, want[len(want)-index].text)
				}
			}
		})
	}
}

// Where there is no room for the panel, asking for it never closes one that nobody can see.
func TestThePanelIsNotClosedWhereItCannotBeSeen(t *testing.T) {
	for name, tc := range map[string]struct {
		width, height int
		was           bool
		open, room    bool
	}{
		"opens":                 {80, 8, false, true, true},
		"closes":                {80, 8, true, false, true},
		"too narrow, closed":    {79, 24, false, true, false},
		"too narrow, open":      {79, 24, true, true, false},
		"too short, open":       {100, 7, true, true, false},
		"no height, so all fit": {100, 0, true, false, true},
	} {
		t.Run(name, func(t *testing.T) {
			c := NewController(Status{}, defaultDraftSize)
			c.screen.SetServeOutput("running", []string{"one"})
			c.ShowServePanel(tc.was)
			open, room := c.ToggleServePanel(tc.width, tc.height)
			if open != tc.open || room != tc.room {
				t.Errorf("open %v, room %v", open, room)
			}
			if shown := panelRowCount(c.screen.viewRows(tc.width, max(tc.height, 0), 0)) > 0; shown != (tc.open && tc.room) {
				t.Errorf("shown: %v", shown)
			}
			// It is there as soon as there is room for it.
			if shown := panelRowCount(c.screen.viewRows(100, 24, 0)) > 0; shown != tc.open {
				t.Errorf("shown on a larger screen: %v", shown)
			}
		})
	}
}

func TestTheRuntimeKnowsWhetherThereIsRoomForThePanel(t *testing.T) {
	for _, tc := range []struct {
		width, height int
		room          bool
	}{{79, 24, false}, {100, 7, false}, {100, 24, true}, {0, 0, true}} {
		r := NewRuntime(RuntimeOptions{Width: func() int { return tc.width }, Height: func() int { return tc.height }})
		if open, room := r.ToggleServePanel(); !open || room != tc.room {
			t.Errorf("%dx%d: open %v, room %v", tc.width, tc.height, open, room)
		}
	}
}
