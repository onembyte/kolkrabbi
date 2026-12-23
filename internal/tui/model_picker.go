package tui

import (
	"sort"
	"strconv"
	"strings"
)

// The /model picker is an overlay over every model the session can reach —
// subscriptions first, then free, then local, then metered — with the effort
// dial of the selected model on the same row. Up and down choose a model;
// left and right turn its effort level, exactly the way the question picker
// lets the number keys pick a row outright.
//
// It reuses the question picker's lifecycle and Effect plumbing rather than
// growing a parallel one: one overlay open at a time, one way to resolve it,
// and the same Escape semantics throughout.

// ModelPickEntry is one row of the picker. ID is both the visible model
// identity and the reference dispatched on Enter. Efforts is the ladder of
// effort levels the model offers, empty for models where effort is not a dial
// kolk sets on the provider.
type ModelPickEntry struct {
	ID   string
	Name string
	// Command and PickerTitle allow host-owned option menus to reuse the same
	// searchable picker. Empty values retain the original model behavior.
	Command     string
	PickerTitle string
	Current     bool
	Draft       string
	// Efforts is ordered least to most. Empty means the row has no effort to
	// cycle, and left and right are dead keys for it.
	Efforts []string
	// Effort is where the dial sits for this entry; an index into Efforts.
	Effort int
}

// ModelPick is the state of the open /model picker, for tests and adapters.
// Entries and Index describe the filtered, ranked view — what is actually on
// screen — not the full catalog the picker was opened with.
type ModelPick struct {
	Entries []ModelPickEntry
	// Index is the highlighted row, 0-based, within Entries.
	Index int
	// Filter is the query typed so far; empty shows every row.
	Filter string
}

// RequestModelPicker opens the picker over the given rows. The first row is
// preselected — subscriptions sort first, so the cheapest working answer is
// already under the marker.
func (c *Controller) RequestModelPicker(entries []ModelPickEntry) {
	if len(entries) == 0 {
		return
	}
	c.modelPicker = make([]ModelPickEntry, len(entries))
	copy(c.modelPicker, entries)
	for index := range c.modelPicker {
		entry := &c.modelPicker[index]
		entry.Efforts = append([]string(nil), entry.Efforts...)
		if entry.Effort < 0 || entry.Effort >= len(entry.Efforts) {
			entry.Effort = 0
		}
	}
	c.modelIndex = 0
	for index, entry := range c.modelPicker {
		if entry.Current {
			c.modelIndex = index
			break
		}
	}
	c.modelFilter = filterBox{}
	c.modelTop = scrollWindow(c.modelIndex, 0, c.windowSize())
	c.beforeQuestion = c.status.Lifecycle
	c.setLifecycle("question")
}

// ModelPicker reports the open picker's filtered rows and where its marker
// sits, for tests and adapters. Nil when no picker is open.
func (c *Controller) ModelPicker() *ModelPick {
	if c.modelPicker == nil {
		return nil
	}
	indices := c.filteredModelIndices()
	entries := make([]ModelPickEntry, len(indices))
	for row, index := range indices {
		entries[row] = c.modelPicker[index]
	}
	return &ModelPick{Entries: entries, Index: c.modelIndex, Filter: c.modelFilter.String()}
}

// filteredModelIndices ranks modelPicker's own indices by how well they match
// the current filter, best first — indices rather than copies, because the
// effort dial mutates a row in modelPicker itself, and a row's position in
// the filtered view must not be confused with its position in the catalog it
// was opened with.
func (c *Controller) filteredModelIndices() []int {
	filter := c.modelFilter.String()
	type scoredIndex struct{ index, score int }
	matches := make([]scoredIndex, 0, len(c.modelPicker))
	for index, entry := range c.modelPicker {
		score, ok := fuzzyScoreFields([]string{entry.ID, entry.Name}, filter)
		if !ok {
			continue
		}
		matches = append(matches, scoredIndex{index: index, score: score})
	}
	sort.SliceStable(matches, func(i, j int) bool { return matches[i].score > matches[j].score })
	indices := make([]int, len(matches))
	for row, match := range matches {
		indices[row] = match.index
	}
	return indices
}

// resolveModelPicker closes the picker. answers == nil is the dismissal; a
// command string is dispatched by the surface like any other submitted line.
func (c *Controller) resolveModelPicker(answer string) Effect {
	c.modelPicker = nil
	c.modelIndex = 0
	c.modelFilter = filterBox{}
	c.modelTop = 0
	c.setLifecycle(c.beforeQuestion)
	c.beforeQuestion = ""
	return Effect{PickModel: answer, PickDismissed: answer == ""}
}

func (c *Controller) handleModelPickerKey(key Key) Effect {
	indices := c.filteredModelIndices()
	count := len(indices)
	switch key.Kind {
	case KeyInterrupt, KeyEOF:
		return c.resolveModelPicker("")
	case KeyEscape:
		// Back out one step at a time, the way fzf and every fuzzy picker this
		// leaf is meant to match does: an active filter is cleared first, and
		// the overlay itself only closes once there is nothing left to clear.
		if c.modelFilter.String() != "" {
			c.modelFilter = filterBox{}
			c.modelIndex = 0
			c.modelTop = 0
			return Effect{}
		}
		return c.resolveModelPicker("")
	case KeyText, KeyPaste:
		// The earlier effort picker accepted 1–5 as immediate choices. Keep
		// those shortcuts while retaining normal text filtering everywhere else.
		if key.Kind == KeyText && c.modelFilter.String() == "" && len(c.modelPicker) > 0 && c.modelPicker[0].PickerTitle == "effort" && len(key.Text) == 1 {
			if index := int(key.Text[0] - '1'); index >= 0 && index < len(indices) {
				return c.resolveModelPicker(modelPickAnswer(c.modelPicker[indices[index]]))
			}
		}
		c.modelFilter.insert(key.Text)
		c.modelIndex = 0
		c.modelTop = 0
		return Effect{}
	case KeyBackspace:
		if c.modelFilter.backspace() {
			c.modelIndex = 0
			c.modelTop = 0
		}
		return Effect{}
	case KeyUp:
		if count == 0 {
			return Effect{}
		}
		c.modelIndex = (c.modelIndex - 1 + count) % count
		c.modelTop = scrollWindow(c.modelIndex, c.modelTop, c.windowSize())
		return Effect{}
	case KeyDown:
		if count == 0 {
			return Effect{}
		}
		c.modelIndex = (c.modelIndex + 1) % count
		c.modelTop = scrollWindow(c.modelIndex, c.modelTop, c.windowSize())
		return Effect{}
	case KeyLeft, KeyRight:
		if count == 0 {
			return Effect{}
		}
		entry := &c.modelPicker[indices[c.modelIndex]]
		if len(entry.Efforts) == 0 {
			return Effect{}
		}
		step := 1
		if key.Kind == KeyLeft {
			step = -1
		}
		entry.Effort = (entry.Effort + step + len(entry.Efforts)) % len(entry.Efforts)
		return Effect{}
	case KeyEnter:
		if count == 0 {
			return Effect{}
		}
		entry := c.modelPicker[indices[c.modelIndex]]
		if entry.Draft != "" {
			if c.editor.Draft() != "" {
				c.AppendTranscript("Finish or clear the current input before inserting a command.\n")
			} else {
				c.editor.setDraft(entry.Draft)
				c.screen.SetDraft(entry.Draft)
			}
			return c.resolveModelPicker("")
		}
		return c.resolveModelPicker(modelPickAnswer(entry))
	}
	return Effect{}
}

// modelPickAnswer is the whole line the selection turns into: one command,
// ready to run, so the picker's answer needs no second interpretation.
func modelPickAnswer(entry ModelPickEntry) string {
	if entry.Command != "" {
		return entry.Command
	}
	command := "/model " + entry.ID
	if len(entry.Efforts) > 0 {
		command += " " + entry.Efforts[entry.Effort]
	}
	return command
}

// noMatch stands where the rows would be when the filter finds none. Enter does
// nothing there, so it says which key does.
func noMatch(what string) string {
	return "no " + what + " match this filter. Esc clears it; Esc again closes the list."
}

// modelPickerLines draws the picker. The hint line names the keys, because
// left and right doing something here — where they do nothing in the rest of
// the composer — is a fact nobody would guess.
func (c *Controller) modelPickerLines(width int) []string {
	title, what := "model", "models"
	hint := "switch model — type to filter, ↑/↓ choose, ←/→ effort, Enter to switch"
	if len(c.modelPicker) > 0 && c.modelPicker[0].PickerTitle != "" {
		title, what = sanitizeTerminalLine(c.modelPicker[0].PickerTitle), "choices"
		hint = "choose " + title + " — type to filter, ↑/↓ navigate, Enter to choose"
	}
	lines := []string{
		horizontalRule(title, width),
		clipLine(hint, width),
	}
	filter := c.modelFilter.String()
	if filter == "" {
		lines = append(lines, clipLine("filter: (type to narrow the list)", width))
	} else {
		lines = append(lines, clipLine("filter: "+sanitizeTerminalLine(filter), width))
	}
	indices := c.filteredModelIndices()
	if len(indices) == 0 {
		lines = append(lines, clipLine(noMatch(what), width))
	}
	// Only the window is drawn, the same rule the suggestion dropdown already
	// follows: a catalog longer than it would otherwise render every row
	// unbounded, which is exactly the defect scrollWindow exists to prevent.
	window := c.windowSize()
	first, last := 0, len(indices)
	if window > 0 && len(indices) > window {
		first = min(max(0, c.modelTop), max(0, len(indices)-1))
		last = min(len(indices), first+window)
	}
	if first > 0 {
		lines = append(lines, clipLine("  ↑", width))
	}
	for row := first; row < last; row++ {
		index := indices[row]
		entry := c.modelPicker[index]
		marker := "  "
		if row == c.modelIndex {
			marker = "> "
		}
		lines = append(lines, modelPickerRow(marker+strconv.Itoa(row+1)+"  ", entry, row == c.modelIndex, width))
	}
	if last < len(indices) {
		lines = append(lines, clipLine("  ↓", width))
	}
	return append(lines, strings.Repeat("─", max(0, width)))
}

// The active effort always has a reserved column. Only the selected model
// expands its ladder, and only when that leaves room for its identity.
func modelPickerRow(prefix string, entry ModelPickEntry, selected bool, width int) string {
	id := sanitizeTerminalLine(entry.ID)
	name := sanitizeTerminalLine(entry.Name)
	dial := ""
	if len(entry.Efforts) > 0 {
		dial = "[" + sanitizeTerminalLine(entry.Efforts[entry.Effort]) + "]"
		if selected && cellWidth(prefix+id+"  "+effortDial(entry)) <= width {
			dial = effortDial(entry)
		}
	}
	tail := ""
	if dial != "" {
		tail = "  " + dial
	}
	room := max(0, width-cellWidth(prefix+tail))
	body := clipLine(id, room)
	if name != "" && name != id && room-cellWidth(id) >= 12 {
		body += "  " + clipLine(name, room-cellWidth(id)-2)
	}
	if tail != "" {
		body += strings.Repeat(" ", max(0, room-cellWidth(body)))
	}
	return clipLine(prefix+body+tail, width)
}

// effortDial renders one row's effort ladder with the active level bracketed:
// [low] medium  high. A row without efforts draws nothing.
func effortDial(entry ModelPickEntry) string {
	if len(entry.Efforts) == 0 {
		return ""
	}
	pieces := make([]string, len(entry.Efforts))
	for index, effort := range entry.Efforts {
		effort = sanitizeTerminalLine(effort)
		if index == entry.Effort {
			pieces[index] = "[" + effort + "]"
		} else {
			pieces[index] = effort
		}
	}
	return strings.Join(pieces, " ")
}
