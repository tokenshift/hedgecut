package tui

import (
	"maps"
	"slices"

	"github.com/charmbracelet/x/ansi"
)

const columnKeyHelp = ": ←→ choose · +- width · space hide · s sort · r reset · esc done"

// columnDrag is a header border being dragged with the mouse.
type columnDrag struct {
	// title is the column being resized, or "" when there's no drag or it
	// is still to reveal a column.
	title string
	// reveal is the hidden column to show on the first move left, when the
	// drag started on a doubled border.
	reveal string
	// startX is the pointer's cell where the drag started, and startWidth
	// and maxWidth the column's width then and the most it may grow to.
	startX, startWidth, maxWidth int
}

func (d columnDrag) active() bool {
	return d.title != "" || d.reveal != ""
}

// columns returns the detail columns to lay out, in display order: at the
// user's widths, without the columns the user has hidden, which are marked
// by doubled borders or, in column mode, shown as placeholders.
func (m Model) columns() []column {
	var columns []column
	reveal := ""
	for _, c := range detailColumns(m.showCreated) {
		c.width = m.columnWidth(c)
		switch {
		case m.hiddenColumns[c.title] && m.columnMode:
			c.width, c.placeholder = ansi.StringWidth(placeholderTitle), true
		case m.hiddenColumns[c.title]:
			if reveal == "" {
				reveal = c.title
			}
			continue
		case reveal != "":
			c.doubled, c.reveal, reveal = true, reveal, ""
		}
		columns = append(columns, c)
	}
	if reveal != "" {
		columns = append(columns, column{doubled: true, reveal: reveal, placeholder: true})
	}
	return columns
}

// columnWidth returns c's width: the user's, if they've set one, or its
// default.
func (m Model) columnWidth(c column) int {
	if w, ok := m.widths[c.title]; ok {
		return w
	}
	return c.width
}

// spareWidth returns how many cells the Name column has beyond its minimum.
func (m Model) spareWidth() int {
	_, nameWidth := m.layout()
	return nameWidth - len(indent) - minNameWidth
}

// setWidth sets the width of the column titled title.
func (m *Model) setWidth(title string, width int) {
	// The maps are copied first, since earlier models may share them.
	m.widths = maps.Clone(m.widths)
	if m.widths == nil {
		m.widths = make(map[string]int)
	}
	m.widths[title] = width
}

// setHidden hides or shows the column titled title.
func (m *Model) setHidden(title string, hidden bool) {
	if m.hiddenColumns[title] == hidden {
		return
	}
	m.hiddenColumns = maps.Clone(m.hiddenColumns)
	if m.hiddenColumns == nil {
		m.hiddenColumns = make(map[string]bool)
	}
	m.hiddenColumns[title] = hidden
}

// clickDoubledBorder records a click on c's doubled border, and on the
// second click of a double-click shows the first hidden column it marks, at
// the width it had before it was hidden, reporting whether it did.
func (m *Model) clickDoubledBorder(c column) bool {
	now := m.now()
	if m.lastClick.reveal == c.reveal && now.Sub(m.lastClick.at) <= doubleClickInterval {
		m.setHidden(c.reveal, false)
		m.lastClick = click{}
		return true
	}
	m.lastClick = click{reveal: c.reveal, at: now}
	return false
}

// startDrag starts a drag from cell x on c's left border, offset cells into
// the border (0 to 2, the line being 1). A doubled border's left cell, or
// any of its cells after the last column, shows the first hidden column
// before c; otherwise the border's line, or a doubled border's right cell,
// resizes c.
func (m *Model) startDrag(c column, x, offset int) {
	switch {
	case c.doubled && (offset == 0 || c.placeholder):
		m.drag = columnDrag{reveal: c.reveal, startX: x}
	case offset == 1 || c.doubled && offset == 2:
		m.drag = columnDrag{title: c.title, startX: x, startWidth: c.width, maxWidth: c.width + m.spareWidth()}
	}
}

// dragTo moves the dragged border to cell x. The column's right edge stays
// put, so it widens as the border moves left; it stops at its minimum and
// maximum widths, and is hidden once the border reaches its right edge.
func (m *Model) dragTo(x int) {
	d := m.drag
	if d.reveal != "" {
		if x >= d.startX || m.spareWidth() < ansi.StringWidth(gap)+minColumnWidth {
			return
		}
		m.setHidden(d.reveal, false)
		m.setWidth(d.reveal, minColumnWidth)
		m.drag = columnDrag{title: d.reveal, startX: x, startWidth: minColumnWidth, maxWidth: minColumnWidth + m.spareWidth()}
		return
	}
	width := d.startWidth + d.startX - x
	m.setHidden(d.title, width <= 0)
	if width > 0 {
		m.setWidth(d.title, min(max(width, minColumnWidth), d.maxWidth))
	}
}

// startColumnMode starts column mode with the first shown detail column
// selected.
func (m *Model) startColumnMode() {
	m.columnMode = true
	m.selectedColumn = typeColumn.title
	columns, _ := m.layout()
	if i := slices.IndexFunc(columns, func(c column) bool { return !c.placeholder }); i >= 0 {
		m.selectedColumn = columns[i].title
	}
}

// columnKey handles key in column mode, reporting whether it is one of
// column mode's keys.
func (m *Model) columnKey(key string) bool {
	titles := []string{}
	for _, c := range detailColumns(m.showCreated) {
		titles = append(titles, c.title)
	}
	i := slices.Index(titles, m.selectedColumn)
	switch key {
	case "esc", "enter", "c":
		m.columnMode = false
	case "left":
		m.selectedColumn = titles[max(0, i-1)]
	case "right":
		m.selectedColumn = titles[min(len(titles)-1, i+1)]
	case "+", "=":
		m.growColumn()
	case "-":
		m.shrinkColumn()
	case "s":
		m.chooseSort(m.selectedColumn)
	case "space":
		m.setHidden(m.selectedColumn, !m.hiddenColumns[m.selectedColumn])
	case "r":
		m.widths, m.hiddenColumns = nil, nil
	default:
		return false
	}
	return true
}

// growColumn widens the selected column by a cell, if Name keeps its
// minimum width. A hidden column is shown instead, at its minimum width, in
// place of its placeholder.
func (m *Model) growColumn() {
	title := m.selectedColumn
	switch c, shown := m.shownColumn(title); {
	case m.hiddenColumns[title]:
		if m.spareWidth() >= minColumnWidth-ansi.StringWidth(placeholderTitle) {
			m.setHidden(title, false)
			m.setWidth(title, minColumnWidth)
		}
	case shown && m.spareWidth() > 0:
		m.setWidth(title, c.width+1)
	}
}

// shrinkColumn narrows the selected column by a cell, hiding it once it's
// at its minimum width. A hidden column is left as it is.
func (m *Model) shrinkColumn() {
	title := m.selectedColumn
	if m.hiddenColumns[title] {
		return
	}
	c := allColumns[slices.IndexFunc(allColumns, func(c column) bool { return c.title == title })]
	if width := m.columnWidth(c); width > minColumnWidth {
		m.setWidth(title, width-1)
	} else {
		m.setHidden(title, true)
	}
}

// shownColumn returns the column titled title as laid out, and whether it is
// shown with its values.
func (m Model) shownColumn(title string) (column, bool) {
	columns, _ := m.layout()
	i := slices.IndexFunc(columns, func(c column) bool { return c.title == title && !c.placeholder })
	if i < 0 {
		return column{}, false
	}
	return columns[i], true
}

// columnHelp returns the key help shown in column mode, naming the selected
// column.
func (m Model) columnHelp() string {
	name := m.selectedColumn
	if m.hiddenColumns[name] {
		name += " (hidden)"
	}
	return name + columnKeyHelp
}
