package tui

import (
	"fmt"
	"os"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"gitlab.com/tokenshift/hedgecut/internal/scan"
)

const root = "/home/user/project"

// rootLine is the path line once the root has been listed and found empty.
const rootLine = root + " — 0 B"

// width is a terminal width that fits Name, Size, and Modified, with 26
// cells for Name.
const width = 60

// row returns a row at width, without trailing spaces.
func row(name, size, modified string) string {
	return strings.TrimRight(fmt.Sprintf("  %-26s │ %10s │ %s", name, size, modified), " ")
}

var (
	// header is the header row at width without Created.
	header = row("Name", "Size", "Modified")
	// underHeader is the line under the header at width.
	underHeader = ruleLine(26, 10, 16)
	// blank is an empty row at width.
	blank = row("", "", "")
	// upRow is the .. row at width.
	upRow = row(upName, "", "")
)

// ruleLine returns the expected line under the header for a Name of
// nameWidth cells and detail columns of the given widths.
func ruleLine(nameWidth int, widths ...int) string {
	line := strings.Repeat("─", 2+nameWidth)
	for _, w := range widths {
		line += "─┼" + strings.Repeat("─", w+1)
	}
	return line
}

// footer returns the footer at width w with hidden entries not shown, the
// help panel closed, and the scroll position position (e.g. "↑0 ↓6", or ""
// when not scrolled), as cut to the terminal.
func footer(w int, position string) string {
	parts := []string{"hidden: off"}
	if position != "" {
		parts = append(parts, position)
	}
	parts = append(parts, "? help", "q quit")
	return strings.TrimRight(ansi.Truncate(strings.Join(parts, " · "), w, ""), " ")
}

// pending returns the row for a file named name whose details haven't arrived.
func pending(name string) string {
	return row(name, spinnerFrames[0], spinnerFrames[0])
}

// pendingFolder returns the row for a collapsed folder named name whose
// details haven't arrived, and that counting didn't reach.
func pendingFolder(name string) string {
	return collapsedRow(row(name+"/", unreportedCell, spinnerFrames[0]))
}

// collapsedRow returns line, a row at depth 0, with a collapsed folder's
// marker.
func collapsedRow(line string) string {
	return strings.TrimSpace(collapsedMarker) + line[1:]
}

// listed returns the message for m's root folder having been listed.
func listed(m Model, showCreated bool, entries ...scan.Entry) loadedMsg {
	return loadedMsg{folder: m.tree, gen: m.tree.gen, entries: entries, showCreated: showCreated}
}

// looked returns the message for the details of m's root folder's first
// entries having been looked up.
func looked(m Model, details ...scan.Details) detailsMsg {
	return detailsMsg{folder: m.tree, gen: m.tree.gen, details: details}
}

// finished returns the final message from counting m's folder sizes having
// found the root empty and reached no other folder.
func finished(m Model) progressMsg {
	return progressMsg{progress: scan.Progress{Done: map[string]scan.Size{m.tree.path: {}}}, final: true}
}

// send feeds msgs to m in order and returns the resulting model and the
// command from the last message.
func send(m Model, msgs ...tea.Msg) (Model, tea.Cmd) {
	var cmd tea.Cmd
	for _, msg := range msgs {
		var next tea.Model
		next, cmd = m.Update(msg)
		m = next.(Model)
	}
	return m, cmd
}

func loaded(t *testing.T, width, height int, entries ...scan.Entry) Model {
	t.Helper()
	m := New(root, nil)
	m, _ = send(m, tea.WindowSizeMsg{Width: width, Height: height}, listed(m, false, entries...), finished(m))
	return m
}

func numbered(n int) []scan.Entry {
	entries := make([]scan.Entry, n)
	for i := range entries {
		entries[i] = scan.Entry{Name: fmt.Sprintf("file%02d", i)}
	}
	return entries
}

func key(s string) tea.KeyPressMsg {
	switch s {
	case "up":
		return tea.KeyPressMsg{Code: tea.KeyUp}
	case "down":
		return tea.KeyPressMsg{Code: tea.KeyDown}
	case "pgup":
		return tea.KeyPressMsg{Code: tea.KeyPgUp}
	case "pgdown":
		return tea.KeyPressMsg{Code: tea.KeyPgDown}
	case "home":
		return tea.KeyPressMsg{Code: tea.KeyHome}
	case "end":
		return tea.KeyPressMsg{Code: tea.KeyEnd}
	case "right":
		return tea.KeyPressMsg{Code: tea.KeyRight}
	case "left":
		return tea.KeyPressMsg{Code: tea.KeyLeft}
	case "shift+right":
		return tea.KeyPressMsg{Code: tea.KeyRight, Mod: tea.ModShift}
	case "shift+left":
		return tea.KeyPressMsg{Code: tea.KeyLeft, Mod: tea.ModShift}
	case "shift+up":
		return tea.KeyPressMsg{Code: tea.KeyUp, Mod: tea.ModShift}
	case "shift+down":
		return tea.KeyPressMsg{Code: tea.KeyDown, Mod: tea.ModShift}
	case "enter":
		return tea.KeyPressMsg{Code: tea.KeyEnter}
	case "backspace":
		return tea.KeyPressMsg{Code: tea.KeyBackspace}
	case "ctrl+c":
		return tea.KeyPressMsg{Code: 'c', Mod: tea.ModCtrl}
	}
	return tea.KeyPressMsg{Code: rune(s[0]), Text: s}
}

func isQuit(cmd tea.Cmd) bool {
	if cmd == nil {
		return false
	}
	_, ok := cmd().(tea.QuitMsg)
	return ok
}

// viewLines returns m's rendered lines without styling or the trailing
// spaces Lip Gloss pads lines with.
func viewLines(m Model) []string {
	lines := strings.Split(ansi.Strip(m.View().Content), "\n")
	for i, line := range lines {
		lines[i] = strings.TrimRight(line, " ")
	}
	return lines
}

// assertView compares m's rendered text, without styling, with want.
func assertView(t *testing.T, m Model, want ...string) {
	t.Helper()
	if got := strings.Join(viewLines(m), "\n"); got != strings.Join(want, "\n") {
		t.Errorf("View() =\n%s\nwant\n%s", got, strings.Join(want, "\n"))
	}
}

func TestViewListsEntriesUnderRoot(t *testing.T) {
	t.Parallel()
	m := loaded(t, width, 8, scan.Entry{Name: "docs", IsDir: true}, scan.Entry{Name: "main.go"})
	assertView(t, m,
		rootLine,
		header,
		underHeader,
		upRow,
		pendingFolder("docs"),
		pending("main.go"),
		blank,
		footer(width, ""),
	)
}

func TestViewShowsLoadingUntilListed(t *testing.T) {
	t.Parallel()
	m, _ := send(New(root, nil), tea.WindowSizeMsg{Width: width, Height: 6})
	assertView(t, m, root, header, underHeader, upRow, row("Loading"+spinnerFrames[0], "", ""), footer(width, ""))
}

func TestQuitWorksWhileLoading(t *testing.T) {
	t.Parallel()
	m, _ := send(New(root, nil), tea.WindowSizeMsg{Width: width, Height: 6})
	if _, cmd := send(m, key("q")); !isQuit(cmd) {
		t.Error("q while loading did not quit")
	}
}

func TestViewShowsMessageForEmptyFolder(t *testing.T) {
	t.Parallel()
	assertView(t, loaded(t, width, 6), rootLine, header, underHeader, upRow, row("(nothing to show)", "", ""), footer(width, ""))
}

func TestQuitKeys(t *testing.T) {
	t.Parallel()
	for _, k := range []string{"q", "ctrl+c"} {
		if _, cmd := send(loaded(t, width, 7, numbered(3)...), key(k)); !isQuit(cmd) {
			t.Errorf("%s did not quit", k)
		}
	}
	if got := footerLine(loaded(t, width, 6)); !strings.Contains(got, "q quit") {
		t.Errorf("footer %q does not show the quit key", got)
	}
}

func TestOtherKeysDoNotQuit(t *testing.T) {
	t.Parallel()
	if _, cmd := send(loaded(t, width, 7, numbered(3)...), key("x")); cmd != nil {
		t.Error("x returned a command; want none")
	}
}

func TestReadErrorQuitsAndIsReported(t *testing.T) {
	t.Parallel()
	readErr := fmt.Errorf("permission denied")
	m := New(root, nil)
	m, cmd := send(m, loadedMsg{folder: m.tree, gen: m.tree.gen, err: readErr})
	if !isQuit(cmd) {
		t.Error("read error did not quit")
	}
	if m.Err() != readErr {
		t.Errorf("Err() = %v; want %v", m.Err(), readErr)
	}
}

func TestViewShowsScreenfulWithPosition(t *testing.T) {
	t.Parallel()
	m := loaded(t, width, 8, numbered(10)...)
	assertView(t, m,
		rootLine,
		header,
		underHeader,
		upRow,
		pending("file00"),
		pending("file01"),
		pending("file02"),
		footer(width, "↑0 ↓7"),
	)
}

func TestCursorKeys(t *testing.T) {
	t.Parallel()
	// .. and 50 entries at height 12: 8 rows, so the last screenful starts
	// at 43. The cursor starts on the first entry, after ..
	tests := []struct {
		keys           []string
		cursor, offset int
	}{
		{nil, 1, 0},
		{[]string{"down"}, 2, 0},
		{[]string{"down", "down", "up"}, 2, 0},
		{[]string{"pgdown"}, 9, 2},
		{[]string{"pgdown", "pgdown", "pgup"}, 9, 9},
		{[]string{"end"}, 50, 43},
		{[]string{"end", "home"}, 0, 0},
		{[]string{"up"}, 0, 0},
		{[]string{"pgup"}, 0, 0},
		{[]string{"end", "down"}, 50, 43},
		{[]string{"end", "pgdown"}, 50, 43},
	}
	for _, tt := range tests {
		t.Run(strings.Join(tt.keys, ","), func(t *testing.T) {
			t.Parallel()
			m := loaded(t, width, 12, numbered(50)...)
			for _, k := range tt.keys {
				m, _ = send(m, key(k))
			}
			if got := m.cursorIndex(); got != tt.cursor || m.offset != tt.offset {
				t.Errorf("cursor, offset = %d, %d; want %d, %d", got, m.offset, tt.cursor, tt.offset)
			}
		})
	}
}

func TestViewAtEndShowsLastEntries(t *testing.T) {
	t.Parallel()
	m, _ := send(loaded(t, width, 7, numbered(10)...), key("end"))
	assertView(t, m,
		rootLine,
		header,
		underHeader,
		pending("file07"),
		pending("file08"),
		pending("file09"),
		footer(width, "↑8 ↓0"),
	)
}

func TestShiftArrowsPage(t *testing.T) {
	t.Parallel()
	base := loaded(t, width, 12, numbered(50)...)
	for _, tt := range []struct{ page, shift string }{{"pgdown", "shift+down"}, {"pgup", "shift+up"}} {
		paged, shifted := pressAll(base, "pgdown", "pgdown", tt.page), pressAll(base, "pgdown", "pgdown", tt.shift)
		if cursorName(shifted) != cursorName(paged) || shifted.offset != paged.offset {
			t.Errorf("%s: cursor %q, offset %d; want %q, %d as with %s", tt.shift, cursorName(shifted), shifted.offset, cursorName(paged), paged.offset, tt.page)
		}
	}
}

func TestNoScrollWhenEverythingFits(t *testing.T) {
	t.Parallel()
	m, _ := send(loaded(t, width, 12, numbered(3)...), key("down"), key("end"))
	if m.offset != 0 {
		t.Errorf("offset = %d; want 0", m.offset)
	}
}

func TestResizeKeepsScrollInBounds(t *testing.T) {
	t.Parallel()
	m, _ := send(loaded(t, width, 12, numbered(50)...), key("end"), tea.WindowSizeMsg{Width: width, Height: 32})
	if want := 1 + 50 - 28; m.offset != want {
		t.Errorf("offset = %d; want %d so the last entry is on the last row", m.offset, want)
	}
	m, _ = send(m, tea.WindowSizeMsg{Width: width, Height: 102})
	if m.offset != 0 {
		t.Errorf("offset = %d; want 0 once everything fits", m.offset)
	}
}

func TestViewFitsSmallTerminals(t *testing.T) {
	t.Parallel()
	for _, size := range [][2]int{{1, 1}, {5, 2}, {80, 3}, {3, 10}} {
		for _, m := range []Model{
			loaded(t, size[0], size[1], numbered(50)...),
			loaded(t, size[0], size[1]),
		} {
			got := m.View().Content
			if lines := strings.Count(got, "\n") + 1; lines > size[1] {
				t.Errorf("%dx%d: %d lines; want at most %d", size[0], size[1], lines, size[1])
			}
			if w := lipgloss.Width(got); w > size[0] {
				t.Errorf("%dx%d: width %d; want at most %d", size[0], size[1], w, size[0])
			}
		}
	}
}

func TestViewIsEmptyBeforeSizeIsKnown(t *testing.T) {
	t.Parallel()
	if got := New(root, nil).View().Content; got != "" {
		t.Errorf("View() = %q before any WindowSizeMsg; want empty", got)
	}
}

func TestViewUsesAltScreen(t *testing.T) {
	t.Parallel()
	if !loaded(t, width, 7).View().AltScreen {
		t.Error("View().AltScreen = false; want true")
	}
}

func TestDisplayNameEscapesUnprintable(t *testing.T) {
	t.Parallel()
	tests := map[string]string{
		"plain.txt":    "plain.txt",
		"with space":   "with space",
		"café 日本":      "café 日本",
		"new\nline":    `"new\nline"`,
		"esc\x1b[31m":  `"esc\x1b[31m"`,
		"bad\xffbytes": `"bad\xffbytes"`,
		"tab\there":    `"tab\there"`,
	}
	for name, want := range tests {
		if got := displayName(name); got != want {
			t.Errorf("displayName(%q) = %q; want %q", name, got, want)
		}
	}
}

func TestViewKeepsLayoutWithUnprintableNames(t *testing.T) {
	t.Parallel()
	m := loaded(t, width, 7, scan.Entry{Name: "new\nline"}, scan.Entry{Name: "esc\x1b[2J"})
	assertView(t, m,
		rootLine,
		header,
		underHeader,
		upRow,
		pending(`"new\nline"`),
		pending(`"esc\x1b[2J"`),
		footer(width, ""),
	)
}

// TestMain stubs the progress indicator's timer, so no test waits on it;
// tests advance frames by sending frameMsg themselves.
func TestMain(m *testing.M) {
	tick = func() tea.Cmd { return nil }
	os.Exit(m.Run())
}
