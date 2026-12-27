package tui

import (
	"strings"
)

// The serve panel (owner leaf, 2026-10-27): the session's own `ollama serve`,
// started automatically for a host-model session, with its live output in a
// right-side panel — a browser-inspect view of the server kolk started. It is
// a column the transcript shares (the agents window's geometry, docked at the
// bottom instead of the top), never an overlay: the composer keeps every key.

const (
	// maxServePanelLines bounds what the model keeps at all. The ServeLog on
	// the CLI side is already bounded; this is the second wall, so a caller
	// cannot grow the frame's working set by feeding an unbounded slice.
	maxServePanelLines = 50
	// ServePanelMinWidth and ServePanelMinHeight are the smallest terminal with
	// room for the panel beside the conversation.
	ServePanelMinWidth  = agentWindowMinScreen
	ServePanelMinHeight = 8
	// servePanelMaxRows caps the column's share of the screen: a glanceable
	// tail, never a wall of logs over the conversation.
	servePanelMaxRows = 10
)

// ShowServePanel opens or closes the column. Closing keeps the collected
// lines, so reopening shows the server's recent output without waiting for
// more of it.
func (m *Model) ShowServePanel(open bool) { m.serveOpen = open }

// ToggleServePanel flips the column and reports its new state, and whether the
// terminal has room for it. Without room it is open from then on, and shows once
// there is some: a panel that nobody can see is not closed by asking for it.
func (m *Model) ToggleServePanel(width, height int) (open, room bool) {
	room = width >= ServePanelMinWidth && servePanelBudget(height) > 0
	m.serveOpen = !m.serveOpen || !room
	return m.serveOpen, room
}

// SetServeOutput replaces the panel's state header and output tail. Both come
// from a child process's terminal stream — untrusted terminal content — so
// every line is sanitised here, at the model boundary, before it can reach a
// frame. Only the most recent maxServePanelLines lines are kept.
func (m *Model) SetServeOutput(header string, lines []string) {
	m.serveHeader = sanitizeTerminalLine(header)
	if len(lines) > maxServePanelLines {
		lines = lines[len(lines)-maxServePanelLines:]
	}
	m.serveLines = make([]string, 0, len(lines))
	for _, line := range lines {
		m.serveLines = append(m.serveLines, sanitizeTerminalLine(line))
	}
}

// servePanelBudget is how many rows the column may take: enough to read a
// server's tail, never so many that the transcript disappears.
func servePanelBudget(height int) int {
	if height <= 0 {
		return servePanelMaxRows
	}
	if height < ServePanelMinHeight {
		return 0
	}
	return min(servePanelMaxRows, height-6)
}

// transcriptWidth is how wide the conversation is drawn. The panel stays open
// and is beside the newest lines, so they are wrapped beside it. The agents
// window is over the oldest ones, and only for as long as a run takes.
func (m *Model) transcriptWidth(width, height int) int {
	if len(m.servePanelLines(width, height)) == 0 {
		return width
	}
	return width - agentWindowWidth(width) - 1
}

// servePanelLines is the column's rows, boxed and padded to the window width
// so the left border lines up; nil when the panel is closed, the screen is too
// narrow for two columns, or there is no room worth taking.
func (m *Model) servePanelLines(width, height int) []viewRow {
	if !m.serveOpen || width < agentWindowMinScreen {
		return nil
	}
	budget := servePanelBudget(height)
	if budget < 2 {
		return nil
	}
	inner := agentWindowWidth(width) - 2
	box := func(text string, style rowStyle) viewRow {
		text = clipLine(text, inner)
		if pad := inner - cellWidth(text); pad > 0 {
			text += strings.Repeat(" ", pad)
		}
		return viewRow{text: "│ " + text, style: style}
	}
	title := "ollama serve"
	if m.serveHeader != "" {
		title += " — " + m.serveHeader
	}
	lines := []viewRow{box(title, stylePurple)}
	tail := m.serveLines
	if len(tail) > budget-1 {
		tail = tail[len(tail)-(budget-1):]
	}
	if len(tail) == 0 {
		return append(lines, box("(no output yet)", stylePurpleMuted))
	}
	for _, line := range tail {
		lines = append(lines, box(line, styleMeta))
	}
	return lines
}

// ShowServePanel routes the runtime's open/close through the controller, so
// the panel and the rest of the frame repaint under the same lock.
func (c *Controller) ShowServePanel(open bool) {
	c.screen.ShowServePanel(open)
}

// ToggleServePanel flips the panel through the controller and reports its new
// state, and whether there is room for it.
func (c *Controller) ToggleServePanel(width, height int) (open, room bool) {
	return c.screen.ToggleServePanel(width, height)
}

// SetServeOutput routes the serve tail through the controller, which owns the
// model's frame state.
func (c *Controller) SetServeOutput(header string, lines []string) {
	c.screen.SetServeOutput(header, lines)
}
