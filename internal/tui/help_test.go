package tui

import (
	"fmt"
	"os"
	"slices"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/colorprofile"
	"github.com/charmbracelet/x/ansi"

	"gitlab.com/tokenshift/hedgecut/internal/scan"
)

// helpPanel returns the lines of m's view from the help panel's title to
// just before the footer, joined, or "" if the panel isn't shown.
func helpPanel(m Model) string {
	lines := viewLines(m)
	i := slices.IndexFunc(lines, func(l string) bool { return strings.HasPrefix(l, helpTitle) })
	if i < 0 {
		return ""
	}
	return strings.Join(lines[i:len(lines)-1], "\n")
}

// view returns m's rendered text without styling.
func view(m Model) string {
	return strings.Join(viewLines(m), "\n")
}

// state describes everything about m that help must leave alone, apart from
// the scroll offset, which depends on how many rows the listing has.
func state(m Model) string {
	rel := func(n *node) string { return strings.TrimPrefix(n.path, m.tree.path) }
	var expanded, listed []string
	walk(m.tree, func(n *node) {
		if n.expanded {
			expanded = append(expanded, rel(n))
		}
	})
	for _, r := range m.list {
		if r.node != nil {
			listed = append(listed, rel(r.node))
		}
	}
	cursor := ""
	if m.cursor != nil {
		cursor = rel(m.cursor)
	}
	return fmt.Sprint(cursor, expanded, listed, m.sort, m.showHidden, m.widths, m.hiddenColumns,
		m.nameScroll, m.columnMode, m.selectedColumn, m.counting, m.items)
}

// helpToggleX returns the footer cell where m's help toggle starts.
func helpToggleX(m Model) int {
	parts, i := m.footerParts()
	return ansi.StringWidth(strings.Join(parts[:i], footerSep) + footerSep)
}

func TestHelpOpensAndCloses(t *testing.T) {
	t.Parallel()
	m := loaded(t, 80, 40, numbered(50)...)
	before := view(m)
	open := pressAll(m, "?")
	lines := viewLines(open)
	panel := len(strings.Split(helpPanel(open), "\n"))
	if panel < 2 || !strings.HasPrefix(lines[len(lines)-1-panel], helpTitle) {
		t.Fatalf("no help panel above the footer:\n%s", view(open))
	}
	if open.rows() != m.rows()-panel {
		t.Errorf("listing has %d rows; want %d less the panel's %d", open.rows(), m.rows(), panel)
	}
	if !strings.HasSuffix(footerLine(open), "? close help · q quit") {
		t.Errorf("footer %q; want ? close help", footerLine(open))
	}
	if got := view(pressAll(open, "?")); got != before {
		t.Errorf("after closing help:\n%s\nwant\n%s", got, before)
	}
}

func TestHelpToggleClick(t *testing.T) {
	t.Parallel()
	m := loaded(t, 80, 40, numbered(50)...)
	y := 39
	if next, _ := send(m, leftClick(helpToggleX(m)-1, y)); next.helpOpen {
		t.Error("click before ? help opened help")
	}
	if next, _ := send(m, leftClick(helpToggleX(m)+len(helpText), y)); next.helpOpen {
		t.Error("click after ? help opened help")
	}
	if next, _ := send(m, tea.MouseClickMsg{X: helpToggleX(m), Y: y, Button: tea.MouseRight}); next.helpOpen {
		t.Error("right click on ? help opened help")
	}
	m, _ = send(m, leftClick(helpToggleX(m), y))
	if !m.helpOpen || !strings.Contains(footerLine(m), closeText) {
		t.Fatalf("click on ? help: open %v, footer %q", m.helpOpen, footerLine(m))
	}
	m, _ = send(m, leftClick(helpToggleX(m)+len(closeText)-1, y))
	if m.helpOpen {
		t.Error("click on ? close help didn't close help")
	}
}

func TestHelpInColumnMode(t *testing.T) {
	t.Parallel()
	m := pressAll(sortable(t, 40), "c", "right", "?")
	if !m.helpOpen || !m.columnMode || m.selectedColumn != "Size" {
		t.Fatalf("? in column mode: help %v, column mode %v, selected %s", m.helpOpen, m.columnMode, m.selectedColumn)
	}
	if m = pressAll(m, "?"); m.helpOpen || !m.columnMode || m.selectedColumn != "Size" {
		t.Errorf("? again: help %v, column mode %v, selected %s", m.helpOpen, m.columnMode, m.selectedColumn)
	}
}

func TestEscWithHelpOpen(t *testing.T) {
	t.Parallel()
	m, _ := send(synthetic(t), progress(nil))
	m = pressAll(m, "?", "esc")
	if !m.helpOpen || m.counting != stopping {
		t.Errorf("esc with help open: help %v, counting %v; want open, stopping", m.helpOpen, m.counting)
	}
	m = pressAll(sortable(t, 40), "c", "?", "esc")
	if !m.helpOpen || m.columnMode {
		t.Errorf("esc in column mode with help open: help %v, column mode %v; want open, off", m.helpOpen, m.columnMode)
	}
}

// helpActions are keys and clicks from specs 0002 to 0012, with clicks
// inside the listing when help is docked beneath it. When help takes over,
// the clicks land on it instead, so only the keys apply.
var helpActions = [][]tea.Msg{
	{key("down"), key("down"), key("right")},
	{key("enter")},
	{key("left")},
	{key("end"), key("home"), key("pgdown"), key("pgup"), key("shift+down"), key("shift+up")},
	{key("shift+right"), key("shift+left")},
	{key("."), key(">")},
	{key("1"), key("2"), key("2"), key("0")},
	{key("c"), key("right"), key("+"), key("-"), key("space"), key("s"), key("r"), key("esc")},
	{key("esc"), key("esc")},
	{leftClick(5, 4), leftClick(5, 4)},
	{leftClick(0, 3)},
	{leftClick(70, 1)},
	{leftClick(99, 0)},
	{wheel(tea.MouseWheelDown, 0), wheel(tea.MouseWheelUp, 0), wheel(tea.MouseWheelDown, tea.ModShift)},
}

// helpFixture returns a model listing a tree with folders, hidden entries,
// and long names, at w by h, with counting finished.
func helpFixture(t *testing.T, w, h int) Model {
	t.Helper()
	path := hiddenFixture(t)
	if err := os.WriteFile(path+"/proj/"+strings.Repeat("n", 120), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	return open(t, path, w, h)
}

func TestHelpLeavesActionsAlone(t *testing.T) {
	t.Parallel()
	for _, size := range [][2]int{{100, 40}, {100, 20}} {
		for _, msgs := range helpActions {
			if _, ok := msgs[0].(tea.KeyPressMsg); !ok && size[1] == 20 {
				continue
			}
			closed := helpFixture(t, size[0], size[1])
			opened := press(helpFixture(t, size[0], size[1]), "?")
			for _, msg := range msgs {
				var cmd tea.Cmd
				closed, cmd = send(closed, msg)
				closed, _ = drain(closed, cmd)
				opened, cmd = send(opened, msg)
				opened, _ = drain(opened, cmd)
			}
			if got, want := state(opened), state(closed); got != want {
				t.Errorf("%dx%d, %v with help open: state\n%s\nwant\n%s", size[0], size[1], msgs, got, want)
			}
			if !opened.helpOpen {
				t.Errorf("%dx%d, %v closed help", size[0], size[1], msgs)
			}
		}
	}
}

func TestHelpIgnoresMouseOnPanel(t *testing.T) {
	t.Parallel()
	for _, size := range [][2]int{{100, 40}, {100, 20}} {
		m := press(helpFixture(t, size[0], size[1]), "?")
		before, offset := state(m), m.offset
		first := headerLines + m.rows()
		if m.helpTakesOver() {
			first = 1
		}
		for y := first; y < size[1]-1; y++ {
			for _, x := range []int{0, size[0] / 2, size[0] - 1} {
				next := clicked(m, x, y)
				next, _ = send(next, tea.MouseWheelMsg{X: x, Y: y, Button: tea.MouseWheelDown})
				if state(next) != before || next.offset != offset || !next.helpOpen {
					t.Fatalf("%dx%d: click and wheel at %d,%d on the panel changed the listing", size[0], size[1], x, y)
				}
			}
		}
	}
}

func TestHelpKeepsState(t *testing.T) {
	t.Parallel()
	m := helpFixture(t, 100, 40)
	m = press(press(press(press(m, "."), "down"), "down"), "right")
	m = pressAll(m, "3", "shift+right", "c", "right", "space", "-")
	before := view(m)
	if got := view(pressAll(m, "?", "?")); got != before {
		t.Errorf("after opening and closing help:\n%s\nwant\n%s", got, before)
	}
}

func TestHelpKeepsCursorInView(t *testing.T) {
	t.Parallel()
	m := loaded(t, 80, 40, numbered(100)...)
	m = pressAll(m, strings.Split(strings.Repeat("down ", 20), " ")[:20]...)
	m = pressAll(m, "?")
	if row := m.cursorIndex() - m.offset; row != m.rows()-1 {
		t.Errorf("opening help put the cursor on row %d; want the last, %d", row, m.rows()-1)
	}
	mid := pressAll(m, "up", "up")
	row := mid.cursorIndex() - mid.offset
	if closed := pressAll(mid, "?"); closed.cursorIndex()-closed.offset != row {
		t.Errorf("closing help moved the cursor from row %d to %d", row, closed.cursorIndex()-closed.offset)
	}
	end := pressAll(m, "end", "?")
	if end.offset != len(end.list)-end.rows() {
		t.Errorf("closing help at the end: offset %d; want the listing filled, %d", end.offset, len(end.list)-end.rows())
	}
}

func TestHelpWhileCounting(t *testing.T) {
	t.Parallel()
	for _, h := range []int{8, 40} {
		msgs := []tea.Msg{
			progress(map[string]scan.Size{inRoot("a"): {Bytes: 2048}}),
			frameMsg{},
			progressMsg{progress: scan.Progress{Items: 12346, Done: map[string]scan.Size{inRoot("a"): {Bytes: 2048}}}},
		}
		closed, _ := send(synthetic(t), tea.WindowSizeMsg{Width: width, Height: h})
		closed, _ = send(closed, msgs...)
		opened, _ := send(synthetic(t), tea.WindowSizeMsg{Width: width, Height: h}, key("?"))
		opened, _ = send(opened, msgs...)
		if !strings.Contains(footerLine(opened), closed.countText()) {
			t.Errorf("height %d: footer %q with help open lacks %q", h, footerLine(opened), closed.countText())
		}
		if got, want := view(pressAll(opened, "?")), view(closed); got != want {
			t.Errorf("height %d: after counting with help open:\n%s\nwant\n%s", h, got, want)
		}
	}
}

func TestHelpListsEveryAction(t *testing.T) {
	t.Parallel()
	help := helpPanel(pressAll(loaded(t, 200, 60), "?"))
	for _, want := range []string{
		"Up/Down", "Page Up/Page Down", "Shift+Up/Shift+Down", "Home/End", "Right", "Left", "Enter", "Shift+Left/Right",
		".  ", ">  ", "Esc", "r  ", "R  ", "1–5", "0  ", "c  ", "?  ", "q/Ctrl+C",
		"click  ", "click ▸/▾", "double-click  ", "wheel", "Shift+wheel", "click heading", "drag border", "drag ║",
		"double-click ║", "click hidden:", "right-click hidden:", "click counting", "click ? help",
	} {
		if !strings.Contains(help, want) {
			t.Errorf("help lacks %q:\n%s", want, help)
		}
	}
	columns := helpPanel(pressAll(loaded(t, 200, 60), "c", "?"))
	for _, want := range []string{"Left/Right", "+/-", "Space", "s  ", "r  ", "Esc/Enter/c", "?  "} {
		if !strings.Contains(columns, want) {
			t.Errorf("column mode's help lacks %q:\n%s", want, columns)
		}
	}
	if strings.Contains(columns, "Moving") || strings.Contains(columns, "Mouse") {
		t.Errorf("column mode's help includes the listing's:\n%s", columns)
	}
}

func TestHelpFollowsColumnMode(t *testing.T) {
	t.Parallel()
	m := pressAll(loaded(t, 100, 40), "?", "c")
	if !strings.Contains(helpPanel(m), "Column mode") {
		t.Errorf("entering column mode didn't switch the help:\n%s", helpPanel(m))
	}
	if m = pressAll(m, "esc"); !strings.Contains(helpPanel(m), "Moving") {
		t.Errorf("leaving column mode didn't switch the help back:\n%s", helpPanel(m))
	}
}

func TestHelpKeysAreInReadme(t *testing.T) {
	t.Parallel()
	readme, err := os.ReadFile("../../README.md")
	if err != nil {
		t.Fatal(err)
	}
	usage := strings.ReplaceAll(strings.ToLower(string(readme)), "`", "")
	for _, g := range slices.Concat(listHelp, columnModeHelp) {
		for _, e := range g.entries {
			for _, word := range strings.FieldsFunc(e.key, func(r rune) bool { return r == ' ' || r == '/' }) {
				if !strings.Contains(usage, strings.ToLower(word)) {
					t.Errorf("README doesn't name %q from %q", word, e.key)
				}
			}
		}
	}
}

func TestHelpStyles(t *testing.T) {
	t.Parallel()
	lines := listHelp[0].lines()
	if !slices.Contains(sgrParams(lines[0]), 1) {
		t.Errorf("heading %q isn't bold", lines[0])
	}
	if !slices.Contains(sgrParams(lines[1]), 2) {
		t.Errorf("entry %q has no faint description", lines[1])
	}
	m := pressAll(loaded(t, 120, 40), "?")
	var b strings.Builder
	w := &colorprofile.Writer{Forward: &b, Profile: colorprofile.ASCII}
	if _, err := w.WriteString(m.View().Content); err != nil {
		t.Fatal(err)
	}
	text := ansi.Strip(b.String())
	for _, want := range []string{helpTitle, "Moving", "Up/Down", "move", "Mouse on footer"} {
		if !strings.Contains(text, want) {
			t.Errorf("NO_COLOR help lacks %q:\n%s", want, text)
		}
	}
}

func TestFooterHasNoKeyList(t *testing.T) {
	t.Parallel()
	m := loaded(t, 100, 40)
	cases := map[string]string{
		"closed":             footerLine(m),
		"open":               footerLine(pressAll(m, "?")),
		"column mode":        footerLine(pressAll(m, "c")),
		"column mode, open":  footerLine(pressAll(m, "c", "?")),
		"hidden column mode": footerLine(pressAll(m, "c", "right", "space")),
	}
	want := map[string]string{
		"closed":             "hidden: off · ? help · q quit",
		"open":               "hidden: off · ? close help · q quit",
		"column mode":        "hidden: off · Type · ? help · esc done",
		"column mode, open":  "hidden: off · Type · ? close help · esc done",
		"hidden column mode": "hidden: off · Size (hidden) · ? help · esc done",
	}
	for name, got := range cases {
		if got != want[name] {
			t.Errorf("%s: footer %q; want %q", name, got, want[name])
		}
	}
}

func TestFooterFits80Columns(t *testing.T) {
	t.Parallel()
	m := New(root, nil)
	m, _ = send(m, tea.WindowSizeMsg{Width: 80, Height: 10}, listed(m, false, numbered(1200)...),
		progressMsg{progress: scan.Progress{Items: 123456}})
	m = pressAll(m, strings.Split(strings.Repeat("pgdown ", 20), " ")[:20]...)
	got := footerLine(m)
	if !strings.Contains(got, "123,456") || !strings.Contains(got, "↑1") || !strings.HasSuffix(got, "? help · q quit") {
		t.Errorf("footer %q at 80 columns is cut off or missing status", got)
	}
}

func TestHelpUsesWidth(t *testing.T) {
	t.Parallel()
	narrow := pressAll(loaded(t, 80, 60), "?").helpContent()
	wide := pressAll(loaded(t, 160, 60), "?").helpContent()
	if len(wide) >= len(narrow) {
		t.Errorf("help is %d lines at 160 columns, %d at 80; want fewer when wider", len(wide), len(narrow))
	}
	for _, w := range []int{80, 120, 160} {
		m := pressAll(loaded(t, w, 60), "?")
		h := len(m.helpContent())
		headings := map[string]bool{}
		for _, g := range listHelp {
			headings[headingStyle.Render(g.heading)] = true
		}
		for i, c := range packHelp(m.helpGroups(), h) {
			if !headings[c[0]] {
				t.Errorf("width %d: column %d starts mid-group with %q", w, i, c[0])
			}
		}
	}
}

func TestHelpFitsEverySize(t *testing.T) {
	t.Parallel()
	m := pressAll(loaded(t, 120, 40, numbered(30)...), "?", "down", "down")
	for w := 1; w <= 120; w += 7 {
		for h := 1; h <= 40; h += 3 {
			m, _ = send(m, tea.WindowSizeMsg{Width: w, Height: h})
			lines := viewLines(m)
			if len(lines) > h {
				t.Errorf("%dx%d: %d lines", w, h, len(lines))
			}
			for _, l := range lines {
				if ansi.StringWidth(l) > w {
					t.Errorf("%dx%d: line %q too wide", w, h, l)
				}
			}
		}
	}
}

func TestHelpTakesOverShortTerminals(t *testing.T) {
	t.Parallel()
	panel := pressAll(loaded(t, 80, 60), "?").helpHeight()
	docks := headerLines + 1 + panel + minListRows
	m := pressAll(loaded(t, 80, docks, numbered(50)...), "?")
	if m.helpTakesOver() || viewLines(m)[1] != viewLines(loaded(t, 80, docks))[1] || m.rows() != minListRows {
		t.Errorf("height %d: want the panel docked under %d listing rows:\n%s", docks, minListRows, view(m))
	}
	m, _ = send(m, tea.WindowSizeMsg{Width: 80, Height: docks - 1})
	lines := viewLines(m)
	if !m.helpTakesOver() || !strings.HasPrefix(lines[1], helpTitle) || lines[0] != viewLines(loaded(t, 80, docks-1, numbered(50)...))[0] {
		t.Errorf("height %d: want the panel under the path line:\n%s", docks-1, view(m))
	}
	keys := []string{"down", "right", "1", "pgdown"}
	closed := pressAll(loaded(t, 80, docks-1, numbered(50)...), keys...)
	if got := view(pressAll(pressAll(m, keys...), "?")); got != view(closed) {
		t.Errorf("keys during take-over, then closing:\n%s\nwant\n%s", got, view(closed))
	}
}

func TestHelpCutOffWhenTooShort(t *testing.T) {
	t.Parallel()
	m := pressAll(loaded(t, 60, 20), "?")
	lines := viewLines(m)
	panel := lines[1 : len(lines)-1]
	for panel[len(panel)-1] == "" {
		panel = panel[:len(panel)-1]
	}
	if panel[len(panel)-1] != helpMore {
		t.Fatalf("panel's last line %q; want %s:\n%s", panel[len(panel)-1], helpMore, view(m))
	}
	var all []string
	for _, g := range listHelp {
		all = append(all, g.lines()...)
		all = append(all, "")
	}
	for i, l := range panel[1 : len(panel)-1] {
		if want := strings.TrimRight(ansi.Strip(all[i]), " "); l != want {
			t.Errorf("line %d = %q; want %q, in order", i, l, want)
		}
	}
}

func TestHelpStartsNoWork(t *testing.T) {
	t.Parallel()
	m := loaded(t, 80, 40)
	for _, msg := range []tea.Msg{key("?"), key("?"), leftClick(helpToggleX(m), 39)} {
		var cmd tea.Cmd
		if m, cmd = send(m, msg); cmd != nil {
			t.Errorf("%v returned a command", msg)
		}
	}
}

// BenchmarkHelpToggleLargeTree measures opening and closing help in a large
// tree.
func BenchmarkHelpToggleLargeTree(b *testing.B) {
	m := largeTree()
	for b.Loop() {
		m = pressAll(m, "?")
	}
}
