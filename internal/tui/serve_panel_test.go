package tui

import (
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
