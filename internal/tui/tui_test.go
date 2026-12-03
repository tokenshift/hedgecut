package tui

import (
	"fmt"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"gitlab.com/tokenshift/hedgecut/internal/scan"
)

const root = "/home/user/project"

// width is a terminal width that fits Name, Size, and Modified, with 30
// cells for Name.
const width = 60

// header is the header row at width without Created.
var header = fmt.Sprintf("  %-30s  %8s  %s", "Name", "Size", "Modified")

// pending returns the row for a file named name whose details haven't arrived.
func pending(name string) string {
	return fmt.Sprintf("  %-30s  %8s  %s", name, loadingCell, loadingCell)
}

// pendingFolder returns the row for a folder named name whose details haven't
// arrived.
func pendingFolder(name string) string {
	return fmt.Sprintf("  %-30s  %8s  %s", name+"/", "", loadingCell)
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
	m, _ := send(New(root, nil), tea.WindowSizeMsg{Width: width, Height: height}, loadedMsg{entries: entries})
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

// assertView compares m's rendered lines with want, ignoring the trailing
// spaces Lip Gloss pads lines with.
func assertView(t *testing.T, m Model, want ...string) {
	t.Helper()
	lines := strings.Split(m.View().Content, "\n")
	for i, line := range lines {
		lines[i] = strings.TrimRight(line, " ")
	}
	if got := strings.Join(lines, "\n"); got != strings.Join(want, "\n") {
		t.Errorf("View() =\n%s\nwant\n%s", got, strings.Join(want, "\n"))
	}
}

func TestViewListsEntriesUnderRoot(t *testing.T) {
	t.Parallel()
	m := loaded(t, width, 7, scan.Entry{Name: "docs", IsDir: true}, scan.Entry{Name: "main.go"})
	assertView(t, m,
		root,
		header,
		pendingFolder("docs"),
		pending("main.go"),
		"",
		"",
		keyHelp,
	)
}

func TestViewUsesNoColor(t *testing.T) {
	t.Parallel()
	m := loaded(t, width, 7, scan.Entry{Name: "docs", IsDir: true}, scan.Entry{Name: "main.go"})
	if got := m.View().Content; strings.Contains(got, "\x1b") {
		t.Errorf("View() contains an escape sequence: %q", got)
	}
}

func TestViewShowsLoadingUntilListed(t *testing.T) {
	t.Parallel()
	m, _ := send(New(root, nil), tea.WindowSizeMsg{Width: width, Height: 5})
	assertView(t, m, root, header, "  Loading…", "", keyHelp)
}

func TestQuitWorksWhileLoading(t *testing.T) {
	t.Parallel()
	m, _ := send(New(root, nil), tea.WindowSizeMsg{Width: width, Height: 5})
	if _, cmd := send(m, key("q")); !isQuit(cmd) {
		t.Error("q while loading did not quit")
	}
}

func TestViewShowsMessageForEmptyFolder(t *testing.T) {
	t.Parallel()
	assertView(t, loaded(t, width, 5), root, header, "  (nothing to show)", "", keyHelp)
}

func TestQuitKeys(t *testing.T) {
	t.Parallel()
	for _, k := range []string{"q", "ctrl+c"} {
		if _, cmd := send(loaded(t, width, 7, numbered(3)...), key(k)); !isQuit(cmd) {
			t.Errorf("%s did not quit", k)
		}
	}
	if !strings.Contains(keyHelp, "q quit") {
		t.Errorf("key help %q does not show the quit key", keyHelp)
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
	m, cmd := send(New(root, nil), loadedMsg{err: readErr})
	if !isQuit(cmd) {
		t.Error("read error did not quit")
	}
	if m.Err() != readErr {
		t.Errorf("Err() = %v; want %v", m.Err(), readErr)
	}
}

func TestViewShowsScreenfulWithPosition(t *testing.T) {
	t.Parallel()
	m := loaded(t, width, 7, numbered(10)...)
	assertView(t, m,
		root,
		header,
		pending("file00"),
		pending("file01"),
		pending("file02"),
		pending("file03"),
		"↑0 ↓6  "+keyHelp,
	)
}

func TestScrollKeys(t *testing.T) {
	t.Parallel()
	// 50 entries at height 10: 8 rows, so the last screenful starts at 42.
	tests := []struct {
		keys []string
		want int
	}{
		{[]string{"down"}, 1},
		{[]string{"down", "down", "up"}, 1},
		{[]string{"pgdown"}, 8},
		{[]string{"pgdown", "pgdown", "pgup"}, 8},
		{[]string{"end"}, 42},
		{[]string{"end", "home"}, 0},
		{[]string{"up"}, 0},
		{[]string{"pgup"}, 0},
		{[]string{"end", "down"}, 42},
		{[]string{"end", "pgdown"}, 42},
	}
	for _, tt := range tests {
		t.Run(strings.Join(tt.keys, ","), func(t *testing.T) {
			t.Parallel()
			m := loaded(t, width, 11, numbered(50)...)
			for _, k := range tt.keys {
				m, _ = send(m, key(k))
			}
			if m.offset != tt.want {
				t.Errorf("offset = %d; want %d", m.offset, tt.want)
			}
		})
	}
}

func TestViewAtEndShowsLastEntries(t *testing.T) {
	t.Parallel()
	m, _ := send(loaded(t, width, 6, numbered(10)...), key("end"))
	assertView(t, m,
		root,
		header,
		pending("file07"),
		pending("file08"),
		pending("file09"),
		"↑7 ↓0  "+keyHelp,
	)
}

func TestNoScrollWhenEverythingFits(t *testing.T) {
	t.Parallel()
	m, _ := send(loaded(t, width, 11, numbered(3)...), key("down"), key("end"))
	if m.offset != 0 {
		t.Errorf("offset = %d; want 0", m.offset)
	}
}

func TestResizeKeepsScrollInBounds(t *testing.T) {
	t.Parallel()
	m, _ := send(loaded(t, width, 11, numbered(50)...), key("end"), tea.WindowSizeMsg{Width: width, Height: 31})
	if want := 50 - 28; m.offset != want {
		t.Errorf("offset = %d; want %d so the last entry is on the last row", m.offset, want)
	}
	m, _ = send(m, tea.WindowSizeMsg{Width: width, Height: 101})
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
	m := loaded(t, width, 6, scan.Entry{Name: "new\nline"}, scan.Entry{Name: "esc\x1b[2J"})
	assertView(t, m,
		root,
		header,
		pending(`"new\nline"`),
		pending(`"esc\x1b[2J"`),
		"",
		keyHelp,
	)
}
