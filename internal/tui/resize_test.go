package tui

import (
	"slices"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/colorprofile"
	"github.com/charmbracelet/x/ansi"

	"github.com/tokenshift/hedgecut/internal/scan"
)

// borders returns the cells of the header's single and doubled borders.
func borders(m Model) []int {
	header := headerLine(m)
	return slices.Sorted(slices.Values(append(positions(header, '│'), positions(header, '║')...)))
}

// widthOf returns the laid-out width of the column titled title, or -1 if
// it isn't shown.
func widthOf(m Model, title string) int {
	if c, ok := m.shownColumn(title); ok {
		return c.width
	}
	return -1
}

// nameWidthOf returns the Name column's width, including indentation.
func nameWidthOf(m Model) int {
	_, w := m.layout()
	return w
}

// press presses the border at x on the header row.
func pressBorder(m Model, x int) Model {
	m, _ = send(m, leftClick(x, 1))
	return m
}

func moveTo(m Model, x int) Model {
	m, _ = send(m, tea.MouseMotionMsg{X: x, Y: 1, Button: tea.MouseLeft})
	return m
}

func release(m Model, x int) Model {
	m, _ = send(m, tea.MouseReleaseMsg{X: x, Y: 1, Button: tea.MouseLeft})
	return m
}

// drag drags the header border at from to to.
func drag(m Model, from, to int) Model {
	return release(moveTo(pressBorder(m, from), to), to)
}

// hideColumns hides the columns titled titles in column mode.
func hideColumns(m Model, titles ...string) Model {
	m = pressAll(m, "c")
	for _, title := range titles {
		for m.selectedColumn != typeColumn.title {
			m = pressAll(m, "left")
		}
		for m.selectedColumn != title {
			m = pressAll(m, "right")
		}
		m = pressAll(m, "space")
	}
	return pressAll(m, "esc")
}

// sizeBorder is the cell of the Size column's left border in sortable.
const sizeBorder = 50

func TestDragBorderResizes(t *testing.T) {
	t.Parallel()
	m := sortable(t, 12)
	if got := borders(m)[1]; got != sizeBorder {
		t.Fatalf("Size border at %d; want %d", got, sizeBorder)
	}
	name := nameWidthOf(m)
	m = moveTo(pressBorder(m, sizeBorder), sizeBorder-4)
	if got := widthOf(m, "Size"); got != 14 {
		t.Errorf("dragged 4 left: Size width %d; want 14", got)
	}
	if got := nameWidthOf(m); got != name-4 {
		t.Errorf("dragged 4 left: Name width %d; want %d", got, name-4)
	}
	if got := borders(m)[1]; got != sizeBorder-4 {
		t.Errorf("dragged 4 left: Size border at %d; want under the pointer at %d", got, sizeBorder-4)
	}
	assertBorders(t, "dragged left", m)
	m = moveTo(m, sizeBorder-2)
	if got := widthOf(m, "Size"); got != 12 {
		t.Errorf("dragged back 2 right: Size width %d; want 12", got)
	}
	assertBorders(t, "dragged right", m)
	m = release(m, sizeBorder-2)
	if got, line := ansi.StringWidth(viewLines(m)[2]), viewLines(m)[2]; got != sortWidth {
		t.Errorf("rule %q is %d cells; want the full width %d", line, got, sortWidth)
	}
}

func TestDragBorderOnAnyRow(t *testing.T) {
	t.Parallel()
	base := sortable(t, 12)
	last := headerLines + len(base.list) - 1
	for _, y := range []int{2, headerLines, last} {
		m, _ := send(base, leftClick(sizeBorder, y))
		m, _ = send(m, tea.MouseMotionMsg{X: sizeBorder - 3, Y: y, Button: tea.MouseLeft})
		if got := widthOf(m, "Size"); got != 13 {
			t.Errorf("drag from row %d: Size width %d; want 13", y, got)
		}
		if cursorName(m) != cursorName(base) {
			t.Errorf("drag from row %d moved the cursor to %q", y, cursorName(m))
		}
	}
	m, _ := send(base, leftClick(sizeBorder, last+1))
	if m = moveTo(m, sizeBorder-3); widthOf(m, "Size") != 10 {
		t.Errorf("press below the last row resized Size to %d", widthOf(m, "Size"))
	}
	hidden := hideColumns(base, "Size")
	at := positions(headerLine(hidden), '║')[0]
	m, _ = send(hidden, leftClick(at-1, last))
	if m = moveTo(moveTo(m, at-2), at-4); widthOf(m, "Size") != 5 {
		t.Errorf("drag of ║ from an entry row: Size width %d; want 5", widthOf(m, "Size"))
	}
}

func TestDragClampsWidth(t *testing.T) {
	t.Parallel()
	m := moveTo(pressBorder(sortable(t, 12), sizeBorder), 0)
	if got := nameWidthOf(m) - len(indent); got != minNameWidth {
		t.Errorf("dragged far left: Name width %d; want %d", got, minNameWidth)
	}
	if got := widthOf(m, "Size"); got != 10+34-minNameWidth {
		t.Errorf("dragged far left: Size width %d; want %d", got, 10+34-minNameWidth)
	}
	m = moveTo(m, sizeBorder+9)
	if got := widthOf(m, "Size"); got != minColumnWidth {
		t.Errorf("dragged short of the right edge: Size width %d; want %d", got, minColumnWidth)
	}
}

func TestDragToEdgeHides(t *testing.T) {
	t.Parallel()
	m := moveTo(pressBorder(sortable(t, 12), sizeBorder), sizeBorder+10)
	if strings.Contains(headerLine(m), "Size") {
		t.Errorf("dragged to the right edge: header %q still has Size", headerLine(m))
	}
	m = moveTo(m, sizeBorder+5)
	if got := widthOf(m, "Size"); got != 5 {
		t.Errorf("dragged back in the same drag: Size width %d; want 5", got)
	}
}

func TestNarrowColumnTruncates(t *testing.T) {
	t.Parallel()
	m := pressAll(sortable(t, 12), "3", "c", "-", "-", "-", "-", "-", "-", "-", "right", "-", "-", "-", "-", "-", "-", "esc")
	lines := viewLines(m)
	if !strings.Contains(lines[1], "▲") {
		t.Errorf("header %q lost Size's sort marker", lines[1])
	}
	if got, want := widthOf(m, "Size"), 4; got != want {
		t.Fatalf("Size width %d; want %d", got, want)
	}
	for _, line := range lines {
		if strings.HasPrefix(line, "  b.txt") && !strings.Contains(line, "│ Do… │  9 B │") {
			t.Errorf("row %q; want Type cut to \"Do…\" and Size right-aligned", line)
		}
	}
}

func TestBorderPressWithoutMoveDoesNothing(t *testing.T) {
	t.Parallel()
	m := sortable(t, 12)
	before := viewLines(m)
	m = release(pressBorder(m, sizeBorder), sizeBorder)
	if got := viewLines(m); !slices.Equal(got, before) {
		t.Errorf("press and release on a border changed the view to\n%s", strings.Join(got, "\n"))
	}
	m = hideColumns(m, "Size")
	at := positions(headerLine(m), '║')[0]
	m = drag(m, at, at)
	if !strings.Contains(headerLine(m), "║") || strings.Contains(headerLine(m), "Size") {
		t.Errorf("press on a doubled border changed the header to %q", headerLine(m))
	}
}

func TestHeaderClickStillSorts(t *testing.T) {
	t.Parallel()
	m := hideColumns(sortable(t, 12), "Type")
	m, _ = send(m, leftClick(borders(m)[0]+2, 1))
	if !strings.Contains(headerLine(m), "Size ▲") {
		t.Errorf("clicking the Size heading: header %q; want Size sorted", headerLine(m))
	}
}

func TestHideAndShowColumn(t *testing.T) {
	t.Parallel()
	m := pressAll(sortable(t, 12), "c", "right", "+", "+", "+", "+", "esc")
	name := nameWidthOf(m)
	m = hideColumns(m, "Size")
	if strings.Contains(headerLine(m), "Size") || nameWidthOf(m) != name+14+ansi.StringWidth(gap) {
		t.Errorf("hidden: header %q, Name width %d; want no Size and Name %d", headerLine(m), nameWidthOf(m), name+14+ansi.StringWidth(gap))
	}
	m = pressAll(m, "c", "right", "space", "esc")
	if got := strings.Fields(strings.NewReplacer("│", " ", "║", " ").Replace(headerLine(m))); !slices.Equal(got, []string{"Name", "Type", "Size", "Created", "Modified"}) {
		t.Errorf("shown again: headings %v; want Size back in its place", got)
	}
	if got := widthOf(m, "Size"); got != 14 {
		t.Errorf("shown again: Size width %d; want 14 as before", got)
	}
}

func TestHiddenColumnStaysHiddenWhenWider(t *testing.T) {
	t.Parallel()
	m, _ := send(hideColumns(sortable(t, 12), "Type"), tea.WindowSizeMsg{Width: 200, Height: 12})
	if strings.Contains(headerLine(m), "Type") {
		t.Errorf("header %q at width 200 shows the hidden Type", headerLine(m))
	}
}

func TestCreatedNotOfferedWithoutCreationTimes(t *testing.T) {
	t.Parallel()
	m := detailed(t, 100, 6, false, []scan.Entry{{Name: "a.txt"}}, []scan.Details{{Size: 1, Modified: modified}})
	m = pressAll(m, "c")
	var selected []string
	for range 4 {
		selected = append(selected, m.selectedColumn)
		m = pressAll(m, "right")
	}
	if want := []string{"Type", "Size", "Modified", "Modified"}; !slices.Equal(selected, want) {
		t.Errorf("selected %v; want %v", selected, want)
	}
	if strings.Contains(headerLine(m), placeholderTitle) {
		t.Errorf("header %q has a placeholder for Created", headerLine(m))
	}
}

func TestAllColumnsHidden(t *testing.T) {
	t.Parallel()
	m := hideColumns(sortable(t, 12), "Type", "Size", "Created", "Modified")
	lines := viewLines(m)
	if !strings.HasPrefix(lines[1], "  Name") || len(positions(lines[1], '│')) != 0 || len(positions(lines[1], '║')) != 1 {
		t.Errorf("header %q; want Name alone with one ║ marking the hidden columns", lines[1])
	}
	if strings.Trim(lines[2], "─╫") != "" || ansi.StringWidth(lines[2]) != sortWidth {
		t.Errorf("rule %q; want a full-width line", lines[2])
	}
	if !strings.HasPrefix(lines[4], "▸ Docs/") {
		t.Errorf("first row %q; want Docs", lines[4])
	}
}

func TestColumnModeStarts(t *testing.T) {
	t.Parallel()
	m := sortable(t, 12)
	if slices.Contains(sgrParams(rawLines(m)[1]), 7) {
		t.Fatalf("header %q is reversed before column mode", rawLines(m)[1])
	}
	m = pressAll(m, "c")
	if got := footerLine(m); !strings.HasSuffix(got, "Type · ? help · esc done") || strings.Contains(got, "q quit") {
		t.Errorf("footer %q; want column mode's keys for Type", got)
	}
	if !slices.Contains(sgrParams(rawLines(m)[1]), 7) {
		t.Errorf("header %q doesn't mark the selected column", rawLines(m)[1])
	}
}

func TestColumnModeKeys(t *testing.T) {
	t.Parallel()
	m := pressAll(sortable(t, 12), "c")
	steps := []struct {
		key      string
		selected string
		width    int // Type's width, or -1 if hidden
	}{
		{"right", "Size", 10},
		{"left", "Type", 10},
		{"left", "Type", 10},
		{"+", "Type", 11},
		{"=", "Type", 12},
		{"-", "Type", 11},
		{"space", "Type", -1},
		{"r", "Type", 10},
	}
	for _, s := range steps {
		m = pressAll(m, s.key)
		if m.selectedColumn != s.selected || widthOf(m, "Type") != s.width {
			t.Errorf("after %q: selected %s, Type width %d; want %s, %d", s.key, m.selectedColumn, widthOf(m, "Type"), s.selected, s.width)
		}
	}
	m = pressAll(m, "right", "space")
	if !strings.Contains(headerLine(m), placeholderTitle) || !strings.Contains(footerLine(m), "Size (hidden) · ? help · esc done") {
		t.Errorf("hidden Size in column mode: header %q, footer %q; want a placeholder and Size (hidden)", headerLine(m), footerLine(m))
	}
	m = pressAll(m, "left", "right")
	if m.selectedColumn != "Size" {
		t.Errorf("selected %s; want the hidden Size to be selectable", m.selectedColumn)
	}
	for _, k := range []string{"esc", "enter", "c"} {
		if next := pressAll(m, k); next.columnMode || strings.Contains(footerLine(next), "esc done") {
			t.Errorf("%q didn't end column mode", k)
		}
	}
}

func TestPlusMinusHideAndShow(t *testing.T) {
	t.Parallel()
	m := pressAll(sortable(t, 12), "c", "right")
	for range 10 - minColumnWidth {
		m = pressAll(m, "-")
	}
	if got := widthOf(m, "Size"); got != minColumnWidth {
		t.Fatalf("Size width %d; want %d", got, minColumnWidth)
	}
	m = pressAll(m, "-")
	if !m.hiddenColumns["Size"] || !strings.Contains(footerLine(m), "Size (hidden)") {
		t.Errorf("- at the minimum width: footer %q; want Size hidden", footerLine(m))
	}
	if next := pressAll(m, "-"); !next.hiddenColumns["Size"] || next.widths["Size"] != minColumnWidth {
		t.Errorf("- on hidden Size: hidden %v, width %d; want unchanged", next.hiddenColumns["Size"], next.widths["Size"])
	}
	m = pressAll(m, "+")
	if got := widthOf(m, "Size"); got != minColumnWidth {
		t.Errorf("+ on hidden Size: width %d; want shown at %d", got, minColumnWidth)
	}
	m = pressAll(m, "+")
	if got := widthOf(m, "Size"); got != minColumnWidth+1 {
		t.Errorf("+ again: Size width %d; want %d", got, minColumnWidth+1)
	}
	m = pressAll(m, "esc")
	assertBorders(t, "after +/- hide and show", m)

	wide := pressAll(sortable(t, 12), "c", "right", "+", "+", "space", "+")
	if got := widthOf(wide, "Size"); got != minColumnWidth {
		t.Errorf("+ on Size hidden at width 12: width %d; want shown at %d", got, minColumnWidth)
	}
	full := pressAll(sortable(t, 12), "c", "space", "right")
	for full.spareWidth() > 0 {
		full = pressAll(full, "+")
	}
	full = pressAll(full, "left")
	if next := pressAll(full, "+"); widthOf(next, "Type") != -1 {
		t.Errorf("+ on hidden Type with no room: Type width %d; want still hidden", widthOf(next, "Type"))
	}
}

func TestColumnModeSorts(t *testing.T) {
	t.Parallel()
	m := pressAll(sortable(t, 12), "c", "right", "s")
	if !strings.Contains(headerLine(m), "Size ▲") {
		t.Errorf("s on Size: header %q; want Size ▲", headerLine(m))
	}
	m = pressAll(m, "left", "s", "right", "s")
	if !strings.Contains(headerLine(m), "Size ▼1") || !strings.Contains(headerLine(m), "Type ▲2") {
		t.Errorf("s on Type, then Size again: header %q; want Size ▼1 and Type ▲2", headerLine(m))
	}
	m = pressAll(m, "s")
	if strings.Contains(headerLine(m), "Size ▲") || strings.Contains(headerLine(m), "Size ▼") {
		t.Errorf("s on Size a third time: header %q; want Size removed from the sort", headerLine(m))
	}
	hidden := pressAll(sortable(t, 12), "c", "space", "s")
	if got, want := order(hidden), order(pressAll(sortable(t, 12), "2")); !slices.Equal(got, want) {
		t.Errorf("s on hidden Type: order %v; want sorted by Type, %v", got, want)
	}
	if !strings.Contains(helpPanel(pressAll(m, "?")), "sort by it") {
		t.Errorf("help panel lacks s in column mode:\n%s", helpPanel(pressAll(m, "?")))
	}
}

func TestColumnModeKeepsOtherKeys(t *testing.T) {
	t.Parallel()
	m := pressAll(sortable(t, 12), "c", "down", "3", ".")
	if cursorName(m) != "src" || !strings.Contains(headerLine(m), "Size ▲") || !m.showHidden || !m.columnMode {
		t.Errorf("in column mode: cursor %q, header %q, hidden shown %v; want down, sort, and . to work", cursorName(m), headerLine(m), m.showHidden)
	}
	if _, cmd := send(m, key("q")); !isQuit(cmd) {
		t.Error("q didn't quit in column mode")
	}
}

func TestDoubledBorderMarksHidden(t *testing.T) {
	t.Parallel()
	base := sortable(t, 12)
	m := hideColumns(base, "Size")
	lines := viewLines(m)
	want := positions(lines[1], '║')
	if len(want) != 1 {
		t.Fatalf("header %q; want one ║ for Size", lines[1])
	}
	if got := positions(lines[2], '╫'); !slices.Equal(got, want) {
		t.Errorf("rule %q crosses ║ at %v; want %v", lines[2], got, want)
	}
	for _, line := range lines[3 : len(lines)-1] {
		if got := positions(line, '║'); !slices.Equal(got, want) {
			t.Errorf("row %q has ║ at %v; want %v", line, got, want)
		}
	}
	if header := headerLine(hideColumns(base, "Modified")); !strings.HasSuffix(header, "║") {
		t.Errorf("Modified hidden: header %q; want ║ after the last column", header)
	}
	if got := positions(headerLine(hideColumns(base, "Size", "Created")), '║'); len(got) != 1 {
		t.Errorf("Size and Created hidden: ║ at %v; want one shared", got)
	}
	if narrow, _ := send(base, tea.WindowSizeMsg{Width: 85, Height: 12}); strings.Contains(headerLine(narrow), "║") || strings.Contains(headerLine(narrow), "Created") {
		t.Errorf("Created hidden for lack of space: header %q; want it unmarked", headerLine(narrow))
	}
}

func TestDragDoubledBorderReveals(t *testing.T) {
	t.Parallel()
	m := hideColumns(sortable(t, 12), "Size", "Created")
	at := positions(headerLine(m), '║')[0]
	m = release(moveTo(moveTo(pressBorder(m, at-1), at-2), at-5), at-5)
	if got := widthOf(m, "Size"); got != 6 {
		t.Errorf("Size width %d; want 6: shown at 3, then widened by 3", got)
	}
	if strings.Contains(headerLine(m), "Created") || len(positions(headerLine(m), '║')) != 1 {
		t.Errorf("header %q; want Created still hidden and marked", headerLine(m))
	}
	trailing := hideColumns(sortable(t, 12), "Modified")
	at = positions(headerLine(trailing), '║')[0]
	if m = moveTo(moveTo(pressBorder(trailing, at), at-1), at-4); widthOf(m, "Modified") != 6 {
		t.Errorf("drag of the trailing ║'s line: Modified width %d; want 6", widthOf(m, "Modified"))
	}
}

func TestDoubleClickDoubledBorderReveals(t *testing.T) {
	t.Parallel()
	now := time.Now()
	base := withClock(pressAll(sortable(t, 12), "c", "right", "+", "+", "space", "right", "space", "esc"), &now)
	at := positions(headerLine(base), '║')[0]
	last := headerLines + len(base.list) - 1
	for _, tt := range []struct {
		x, y int
	}{{at - 1, 1}, {at, 1}, {at + 1, last}} {
		m, _ := send(base, leftClick(tt.x, tt.y), tea.MouseReleaseMsg{X: tt.x, Y: tt.y})
		m, _ = send(m, leftClick(tt.x, tt.y), tea.MouseReleaseMsg{X: tt.x, Y: tt.y})
		if got := widthOf(m, "Size"); got != 12 {
			t.Errorf("double-click at (%d, %d): Size width %d; want 12, as before it was hidden", tt.x, tt.y, got)
		}
		if strings.Contains(headerLine(m), "Created") || len(positions(headerLine(m), '║')) != 1 {
			t.Errorf("double-click at (%d, %d): header %q; want Created still hidden and marked", tt.x, tt.y, headerLine(m))
		}
		if cursorName(m) != cursorName(base) {
			t.Errorf("double-click at (%d, %d) moved the cursor to %q", tt.x, tt.y, cursorName(m))
		}
		if m = moveTo(m, tt.x-3); widthOf(m, "Size") != 12 || widthOf(m, "Modified") != 16 {
			t.Errorf("moving after the double-click resized a column: Size %d, Modified %d", widthOf(m, "Size"), widthOf(m, "Modified"))
		}
	}
	m, _ := send(base, leftClick(at, 1))
	now = now.Add(doubleClickInterval + time.Millisecond)
	if m, _ = send(m, leftClick(at, 1)); strings.Contains(headerLine(m), "Size") {
		t.Errorf("two slow clicks showed Size: header %q", headerLine(m))
	}
	trailing := withClock(hideColumns(sortable(t, 12), "Modified"), &now)
	at = positions(headerLine(trailing), '║')[0]
	if m, _ = send(trailing, leftClick(at, 1), leftClick(at, 1)); !strings.Contains(headerLine(m), "Modified") {
		t.Errorf("double-click on the trailing ║: header %q; want Modified shown", headerLine(m))
	}
}

func TestDragDoubledBorderResizesNextColumn(t *testing.T) {
	t.Parallel()
	hidden := hideColumns(sortable(t, 12), "Size")
	at := positions(headerLine(hidden), '║')[0]
	for _, from := range []int{at, at + 1} {
		m := moveTo(pressBorder(hidden, from), from-4)
		if got := widthOf(m, "Created"); got != 20 {
			t.Errorf("drag from %d (║ at %d): Created width %d; want 20", from, at, got)
		}
		if strings.Contains(headerLine(m), "Size") {
			t.Errorf("drag from %d: header %q; want Size still hidden", from, headerLine(m))
		}
	}
	m := release(pressBorder(hidden, at+1), at+1)
	if cursorName(m) != cursorName(hidden) {
		t.Errorf("press beside ║ moved the cursor to %q", cursorName(m))
	}
}

func TestNarrowTerminalUsesCurrentWidths(t *testing.T) {
	t.Parallel()
	m := pressAll(sortable(t, 12), "c")
	for range 10 {
		m = pressAll(m, "+")
	}
	m = pressAll(m, "esc")
	resize := func(width int) Model {
		next, _ := send(m, tea.WindowSizeMsg{Width: width, Height: 12})
		assertBorders(t, "resized", next)
		return next
	}
	if header := headerLine(resize(96)); !strings.Contains(header, "Created") {
		t.Errorf("width 96: header %q; want every column", header)
	}
	if header := headerLine(resize(95)); strings.Contains(header, "Created") || !strings.Contains(header, "Type") {
		t.Errorf("width 95: header %q; want Created dropped first", header)
	}
	if header := headerLine(resize(76)); strings.Contains(header, "Type") {
		t.Errorf("width 76: header %q; want Type dropped at its widened width", header)
	}
	if got := widthOf(resize(sortWidth), "Type"); got != 20 {
		t.Errorf("wide again: Type width %d; want 20", got)
	}
}

func TestSortOnUserHiddenColumn(t *testing.T) {
	t.Parallel()
	m := pressAll(sortable(t, 12), "2")
	sorted := order(m)
	m = hideColumns(m, "Type")
	if got := order(m); !slices.Equal(got, sorted) {
		t.Errorf("Type hidden: order %v; want still by Type, %v", got, sorted)
	}
	m = pressAll(m, "2")
	if !strings.Contains(headerLine(m), "Size ▲2") {
		t.Errorf("header %q; want 2 to choose Size once Type is hidden", headerLine(m))
	}
	m = pressAll(m, "c", "left", "space", "esc")
	if !strings.Contains(headerLine(m), "Type ▲1") {
		t.Errorf("Type shown again: header %q; want its sort marker back", headerLine(m))
	}
}

func TestNameScrollClampedAfterColumnChange(t *testing.T) {
	t.Parallel()
	m := longNames(t)
	for range 10 {
		m = pressAll(m, "shift+right")
	}
	if m.nameScroll == 0 {
		t.Fatal("Name didn't scroll")
	}
	m = hideColumns(m, "Type", "Size", "Modified")
	if m.nameScroll != 0 {
		t.Errorf("every column hidden: Name scroll %d; want 0, since every name fits", m.nameScroll)
	}
}

func TestColumnLayoutSurvivesUpdates(t *testing.T) {
	t.Parallel()
	m := hideColumns(pressAll(sortable(t, 12), "c", "right", "right", "-", "-", "esc"), "Size")
	want := borders(m)
	m = expandWith(m, "src", []scan.Entry{{Name: "main.go"}}, []scan.Details{{Size: 1, Modified: at(2024)}})
	m, _ = send(m, key("R"), progress(nil))
	m = pressAll(m, "3", ".")
	if got := borders(m); !slices.Equal(got, want) {
		t.Errorf("borders at %v after updates; want %v", got, want)
	}
}

func TestColumnChangesStartNoWork(t *testing.T) {
	t.Parallel()
	m := sortable(t, 12)
	msgs := []tea.Msg{
		key("c"), key("right"), key("+"), key("-"), key("space"), key("space"), key("r"), key("esc"),
		leftClick(sizeBorder, 1), tea.MouseMotionMsg{X: sizeBorder - 3, Y: 1, Button: tea.MouseLeft}, tea.MouseReleaseMsg{X: sizeBorder - 3, Y: 1},
	}
	for _, msg := range msgs {
		var cmd tea.Cmd
		m, cmd = send(m, msg)
		if cmd != nil {
			if got := cmd(); got != nil {
				t.Errorf("%v returned a command producing %T; want none", msg, got)
			}
		}
	}
}

func TestColumnModeWithoutColor(t *testing.T) {
	t.Parallel()
	m := pressAll(hideColumns(sortable(t, 12), "Size"), "c", "right")
	var b strings.Builder
	w := &colorprofile.Writer{Forward: &b, Profile: colorprofile.ASCII}
	if _, err := w.WriteString(m.View().Content); err != nil {
		t.Fatal(err)
	}
	text := ansi.Strip(b.String())
	if !strings.Contains(text, "Size (hidden) · ? help · esc done") || !strings.Contains(text, placeholderTitle) {
		t.Errorf("NO_COLOR column mode lacks the selected column's name or placeholder:\n%s", text)
	}
	if !strings.Contains(headerLine(pressAll(m, "esc")), "║") {
		t.Error("NO_COLOR header lacks ║ for the hidden column")
	}
}

// BenchmarkColumnChangeLargeTree measures dragging a border and hiding a
// column in a large tree.
func BenchmarkColumnChangeLargeTree(b *testing.B) {
	m := largeTree()
	border := borders(m)[1]
	m = pressBorder(m, border)
	for i := 0; b.Loop(); i++ {
		m = moveTo(m, border-2-i%2*2)
		m = pressAll(m, "c", "space", "space", "esc")
	}
}
