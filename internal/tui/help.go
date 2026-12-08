package tui

import (
	"strconv"
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

const (
	helpTitle   = "─── help "
	helpGutter  = "   "
	helpKeyGap  = "  "
	helpMore    = "…"
	helpText    = "? help"
	closeText   = "? close help"
	footerSep   = " · "
	minListRows = 5
)

var helpDescStyle = lipgloss.NewStyle().Faint(true)

// helpEntry is a key or mouse action and what it does.
type helpEntry struct{ key, desc string }

// helpGroup is a headed group of related entries in the help panel.
type helpGroup struct {
	heading string
	entries []helpEntry
}

// listHelp is the help shown outside column mode. Keys are named as in the
// README's Usage section.
var listHelp = []helpGroup{
	{"Moving", []helpEntry{
		{"Up/Down", "move"},
		{"Page Up/Page Down", "page"},
		{"Shift+Up/Shift+Down", "page"},
		{"Home/End", "first/last"},
	}},
	{"Folders", []helpEntry{
		{"Right", "expand"},
		{"Left", "collapse, or go up"},
		{"Enter", "expand/collapse"},
		{"Shift+Left/Right", "scroll names"},
		{"]", "make folder the root"},
		{"Backspace/[", "go up a folder"},
		{"Enter on ..", "go up a folder"},
	}},
	{"Hidden entries", []helpEntry{
		{".", "show/hide everywhere"},
		{">", "show/hide in folder"},
	}},
	{"Sorting", []helpEntry{
		{"1–5", "sort by column"},
		{"0", "default order"},
	}},
	{"Other", []helpEntry{
		{"Esc", "stop/resume counting"},
		{"r", "refresh folder"},
		{"R", "refresh everything"},
		{"c", "column mode"},
		{"?", "show/hide help"},
		{"q/Ctrl+C", "quit"},
	}},
	{"Mouse", []helpEntry{
		{"click", "select"},
		{"click ▸/▾", "expand/collapse"},
		{"double-click", "expand/collapse"},
		{"double-click ..", "go up a folder"},
		{"click path", "go up to that folder"},
		{"wheel", "scroll"},
		{"Shift+wheel", "scroll names"},
	}},
	{"Mouse on columns", []helpEntry{
		{"click heading", "sort by column"},
		{"drag border", "resize or hide"},
		{"drag ║", "resize or show"},
		{"double-click ║", "show column"},
	}},
	{"Mouse on footer", []helpEntry{
		{"click hidden:", "as ."},
		{"right-click hidden:", "as >"},
		{"click counting", "as Esc"},
		{"click " + helpText, "as ?"},
	}},
}

// columnModeHelp is the help shown in column mode.
var columnModeHelp = []helpGroup{
	{"Column mode", []helpEntry{
		{"Left/Right", "choose column"},
		{"+/-", "widen/narrow"},
		{"Space", "hide/show"},
		{"s", "sort by it"},
		{"r", "restore defaults"},
		{"Esc/Enter/c", "leave column mode"},
		{"?", "show/hide help"},
	}},
}

// helpGroups returns the rendered groups of help for what the user is
// doing.
func (m Model) helpGroups() [][]string {
	groups := listHelp
	if m.columnMode {
		groups = columnModeHelp
	}
	lines := make([][]string, len(groups))
	for i, g := range groups {
		lines[i] = g.lines()
	}
	return lines
}

// lines renders g as its heading followed by its entries, with keys padded
// to the widest.
func (g helpGroup) lines() []string {
	keyWidth := 0
	for _, e := range g.entries {
		keyWidth = max(keyWidth, ansi.StringWidth(e.key))
	}
	lines := []string{headingStyle.Render(g.heading)}
	for _, e := range g.entries {
		pad := strings.Repeat(" ", keyWidth-ansi.StringWidth(e.key))
		lines = append(lines, e.key+pad+helpKeyGap+helpDescStyle.Render(e.desc))
	}
	return lines
}

// packHelp places rendered groups in order into columns of at most height
// lines, starting a new column when the next group doesn't fit under the
// last. Only a group taller than height is split across columns.
func packHelp(groups [][]string, height int) [][]string {
	var columns [][]string
	var column []string
	for _, lines := range groups {
		if len(column) > 0 && len(column)+1+len(lines) > height {
			columns, column = append(columns, column), nil
		}
		if len(column) > 0 {
			column = append(column, "")
		}
		for _, line := range lines {
			if len(column) == height {
				columns, column = append(columns, column), nil
			}
			column = append(column, line)
		}
	}
	return append(columns, column)
}

// joinColumns lays columns side by side, each as wide as its widest line,
// and returns the lines and their total width.
func joinColumns(columns [][]string) ([]string, int) {
	var lines []string
	total := 0
	for i, column := range columns {
		w := 0
		for _, line := range column {
			w = max(w, ansi.StringWidth(line))
		}
		if i > 0 {
			total += len(helpGutter)
		}
		for j, line := range column {
			if j == len(lines) {
				lines = append(lines, strings.Repeat(" ", total))
			}
			lines[j] += line
			if i < len(columns)-1 {
				lines[j] += strings.Repeat(" ", w-ansi.StringWidth(line)) + helpGutter
			}
		}
		for j := len(column); j < len(lines) && i < len(columns)-1; j++ {
			lines[j] += strings.Repeat(" ", w) + helpGutter
		}
		total += w
	}
	return lines, total
}

// helpContent returns the shortest arrangement of the help that fits the
// terminal's width, or a single column if none does.
func (m Model) helpContent() []string {
	groups := m.helpGroups()
	tallest, total := 0, -1
	for _, g := range groups {
		n := len(g)
		tallest, total = max(tallest, n), total+n+1
	}
	for h := tallest; h < total; h++ {
		if lines, w := joinColumns(packHelp(groups, h)); w <= m.width {
			return lines
		}
	}
	lines, _ := joinColumns(packHelp(groups, total))
	return lines
}

// helpHeight returns the panel's height, its title included, when it's
// open, or 0.
func (m Model) helpHeight() int {
	if !m.helpOpen {
		return 0
	}
	return 1 + len(m.help)
}

// helpTakesOver reports whether the panel is open but too tall to leave the
// listing its minimum rows, so it replaces the header and listing.
func (m Model) helpTakesOver() bool {
	return m.helpOpen && m.height-headerLines-1-m.helpHeight() < minListRows
}

// helpLines renders the panel in at most height lines: its title, then as
// much of the help as fits, ending in helpMore if some is left out.
func (m Model) helpLines(height int) []string {
	title := helpTitle + strings.Repeat("─", max(0, m.width-ansi.StringWidth(helpTitle)))
	content := m.help
	if len(content) > height-1 && height > 1 {
		columns := packHelp(m.helpGroups(), max(1, height-2))
		var kept [][]string
		for _, c := range columns {
			if _, w := joinColumns(append(kept, c)); w > m.width && len(kept) > 0 {
				break
			}
			kept = append(kept, c)
		}
		content, _ = joinColumns(kept)
		content = append(content[:min(len(content), height-2)], helpMore)
	}
	return append([]string{headingStyle.Render(title)}, content...)
}

// inHelp reports whether screen row y is part of the open help panel.
func (m Model) inHelp(y int) bool {
	switch {
	case !m.helpOpen:
		return false
	case m.helpTakesOver():
		return y >= 1 && y < m.height-1
	}
	return y >= headerLines+m.rows() && y < m.height-1
}

// footerParts returns the footer's status parts, then its reminder, and the
// index of the reminder's help toggle.
func (m Model) footerParts() ([]string, int) {
	parts := []string{m.indicator()}
	if text := m.countText(); text != "" {
		parts = append(parts, text)
	}
	if above, below := m.offset, len(m.list)-m.offset-m.rows(); above > 0 || below > 0 {
		parts = append(parts, "↑"+strconv.Itoa(above)+" ↓"+strconv.Itoa(max(0, below)))
	}
	toggle := helpText
	if m.helpOpen {
		toggle = closeText
	}
	if m.columnMode {
		parts = append(parts, m.columnHelp(), toggle, "esc done")
	} else {
		parts = append(parts, toggle, "q quit")
	}
	return parts, len(parts) - 2
}

// onHelpToggle reports whether cell x of the footer is on its help toggle.
func (m Model) onHelpToggle(x int) bool {
	parts, i := m.footerParts()
	start := ansi.StringWidth(strings.Join(parts[:i], footerSep) + footerSep)
	return x >= start && x < start+ansi.StringWidth(parts[i])
}
