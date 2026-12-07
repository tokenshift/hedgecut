package tui

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"

	"gitlab.com/tokenshift/hedgecut/internal/scan"
)

func leftClick(x, y int) tea.MouseClickMsg {
	return tea.MouseClickMsg{X: x, Y: y, Button: tea.MouseLeft}
}

func wheel(button tea.MouseButton, mod tea.KeyMod) tea.MouseWheelMsg {
	return tea.MouseWheelMsg{Button: button, Mod: mod}
}

// clicked sends a left click at x, y to m and runs any read it starts.
func clicked(m Model, x, y int) Model {
	m, cmd := send(m, leftClick(x, y))
	m, _ = drain(m, cmd)
	return m
}

// withClock returns m with its clock set to *now.
func withClock(m Model, now *time.Time) Model {
	m.now = func() time.Time { return *now }
	return m
}

func TestViewEnablesMouse(t *testing.T) {
	t.Parallel()
	if got := loaded(t, width, 7).View().MouseMode; got != tea.MouseModeCellMotion {
		t.Errorf("MouseMode = %v; want cell motion", got)
	}
}

func TestClickMovesCursor(t *testing.T) {
	t.Parallel()
	m, _ := send(loaded(t, width, 12, numbered(50)...), key("end"))
	m, cmd := send(m, leftClick(10, headerLines+2))
	if got := m.cursorIndex(); got != m.offset+2 || cmd != nil {
		t.Errorf("click on the third row: cursor at %d, command %v; want %d and none", got, cmd, m.offset+2)
	}
	if m.offset != 42 {
		t.Errorf("click scrolled the view to %d; want it to stay at 42", m.offset)
	}
}

func TestMarkerClickToggles(t *testing.T) {
	t.Parallel()
	path, hasLink := fixture(t)
	m := moveCursor(t, open(t, path, width, 20), "top.txt")
	m = clicked(m, 0, headerLines)
	if cursorName(m) != "alpha" || names(m)[1] != "  ▸ beta/" {
		t.Errorf("click on alpha's marker: cursor %q, view %v; want alpha expanded with the cursor on it", cursorName(m), names(m))
	}
	m = clicked(m, 2, headerLines+1)
	if cursorName(m) != "beta" || names(m)[2] != "      deep.txt" {
		t.Errorf("click on beta's marker: cursor %q, view %v; want beta expanded", cursorName(m), names(m))
	}
	m = clicked(m, 0, headerLines)
	assertNames(t, m, topLevel(hasLink)...)

	if m, cmd := send(m, leftClick(1, headerLines)); cmd != nil || names(m)[0] != "▸ alpha/" {
		t.Error("a single click beside the marker toggled the folder")
	}
}

func TestMarkerClickWhileScrolledSideways(t *testing.T) {
	t.Parallel()
	path := t.TempDir()
	long := strings.Repeat("n", 40)
	if err := os.MkdirAll(filepath.Join(path, "a", "b", long), 0o755); err != nil {
		t.Fatal(err)
	}
	m := press(open(t, path, width, 10), "right")
	m = press(press(m, "down"), "right")
	m = press(press(m, "shift+right"), "down")
	// The deepest folder's marker is at cell 4 of its Name text.
	if m, cmd := send(m, leftClick(4-m.nameScroll, headerLines+2)); cmd == nil {
		t.Errorf("click on the marker shown at %d did not toggle %v", 4-m.nameScroll, names(m))
	}
}

func TestDoubleClickToggles(t *testing.T) {
	t.Parallel()
	path, _ := fixture(t)
	start := time.Date(2026, 12, 4, 9, 0, 0, 0, time.UTC)
	alphaY, emptyY := headerLines, headerLines+1
	type tap struct {
		after time.Duration
		y     int
	}
	tests := []struct {
		name    string
		clicks  []tap
		toggles []bool
	}{
		{"within 400 ms", []tap{{0, alphaY}, {300 * time.Millisecond, alphaY}}, []bool{false, true}},
		{"at 400 ms", []tap{{0, alphaY}, {400 * time.Millisecond, alphaY}}, []bool{false, true}},
		{"too slow", []tap{{0, alphaY}, {500 * time.Millisecond, alphaY}}, []bool{false, false}},
		{"different rows", []tap{{0, emptyY}, {100 * time.Millisecond, alphaY}}, []bool{false, false}},
		{"third click", []tap{{0, alphaY}, {100 * time.Millisecond, alphaY}, {100 * time.Millisecond, alphaY}}, []bool{false, true, false}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			now := start
			m := withClock(open(t, path, width, 20), &now)
			for i, c := range tt.clicks {
				now = now.Add(c.after)
				var cmd tea.Cmd
				m, cmd = send(m, leftClick(5, c.y))
				if toggled := cmd != nil; toggled != tt.toggles[i] {
					t.Errorf("click %d toggled = %v; want %v", i+1, toggled, tt.toggles[i])
				}
				if row := c.y - headerLines; m.cursorIndex() != row {
					t.Errorf("click %d: cursor at %d; want %d", i+1, m.cursorIndex(), row)
				}
			}
		})
	}
}

func TestDoubleClickCollapses(t *testing.T) {
	t.Parallel()
	path, hasLink := fixture(t)
	now := time.Date(2026, 12, 4, 9, 0, 0, 0, time.UTC)
	m := withClock(press(open(t, path, width, 20), "right"), &now)
	m = clicked(clicked(m, 5, headerLines), 5, headerLines)
	assertNames(t, m, topLevel(hasLink)...)
}

func TestWheelScrolls(t *testing.T) {
	t.Parallel()
	// 50 entries at height 12: 8 rows, so the last screenful starts at 42.
	m := loaded(t, width, 12, numbered(50)...)
	m, _ = send(m, leftClick(5, headerLines+5))
	m, _ = send(m, wheel(tea.MouseWheelDown, 0))
	if m.offset != 3 || m.cursorIndex() != 5 {
		t.Errorf("wheel down: offset %d, cursor %d; want 3 and the cursor left at 5", m.offset, m.cursorIndex())
	}
	m, _ = send(m, wheel(tea.MouseWheelDown, 0))
	if m.offset != 6 || m.cursorIndex() != 6 {
		t.Errorf("wheel down again: offset %d, cursor %d; want 6 and the cursor moved into view", m.offset, m.cursorIndex())
	}
	for range 20 {
		m, _ = send(m, wheel(tea.MouseWheelDown, 0))
	}
	if m.offset != 42 || m.cursorIndex() != 42 {
		t.Errorf("wheel to the end: offset %d, cursor %d; want 42, 42", m.offset, m.cursorIndex())
	}
	for range 20 {
		m, _ = send(m, wheel(tea.MouseWheelUp, 0))
	}
	if m.offset != 0 || m.cursorIndex() != 7 {
		t.Errorf("wheel to the start: offset %d, cursor %d; want 0 and the cursor on the last row in view, 7", m.offset, m.cursorIndex())
	}
}

func TestClicksOutsideEntriesIgnored(t *testing.T) {
	t.Parallel()
	path, _ := fixture(t)
	// Models share their tree, so each starts from its own.
	listed := moveCursor(t, open(t, path, width, 20), "empty")
	loading, _ := send(moveCursor(t, open(t, path, width, 20), "empty"), key("right"))
	loading, _ = send(loading, key("up"))
	// width 60: Name is 28 cells, so separators are at 29 and 42.
	for _, tt := range []struct {
		name string
		m    Model
		x, y int
	}{
		{"path", listed, 3, 0},
		{"header", listed, 3, 1},
		{"rule", listed, 3, 2},
		{"first border", listed, 29, headerLines},
		{"second border", listed, 42, headerLines},
		{"past the last row", listed, 3, headerLines + len(listed.list)},
		{"footer", listed, 3, 19},
		{"loading row", loading, 6, headerLines + 2},
	} {
		next, cmd := send(tt.m, leftClick(tt.x, tt.y))
		if cmd != nil || next.cursor != tt.m.cursor || !slices.Equal(names(next), names(tt.m)) {
			t.Errorf("click on %s moved the cursor to %q or changed the view", tt.name, cursorName(next))
		}
	}
	if next, _ := send(listed, leftClick(30, headerLines)); cursorName(next) != "alpha" {
		t.Errorf("click beside a border: cursor on %q; want alpha", cursorName(next))
	}
}

// longNames is a model at width 60, where Name is 28 cells, whose widest
// Name text is 52 cells.
func longNames(t *testing.T) Model {
	return detailed(t, width, 6, false,
		[]scan.Entry{{Name: strings.Repeat("a", 50)}, {Name: "short"}},
		[]scan.Details{{Size: 1, Modified: modified}, {Size: 2, Modified: modified}})
}

// afterName returns each row's text after its Name column.
func afterName(m Model) []string {
	var rest []string
	for _, line := range viewLines(m)[1:] {
		_, after, _ := strings.Cut(line, " │ ")
		rest = append(rest, after)
	}
	return rest
}

func TestNameScroll(t *testing.T) {
	t.Parallel()
	base := longNames(t)
	for _, tt := range []struct {
		name        string
		right, left tea.Msg
	}{
		{"keys", key("shift+right"), key("shift+left")},
		{"horizontal wheel", wheel(tea.MouseWheelRight, 0), wheel(tea.MouseWheelLeft, 0)},
		{"shift+wheel", wheel(tea.MouseWheelDown, tea.ModShift), wheel(tea.MouseWheelUp, tea.ModShift)},
	} {
		m, _ := send(base, tt.right)
		if m.nameScroll != nameScrollStep {
			t.Errorf("%s: scrolled %d; want %d", tt.name, m.nameScroll, nameScrollStep)
		}
		if got := names(m); !slices.Equal(got, []string{strings.Repeat("a", 27) + "…", "ort"}) {
			t.Errorf("%s: names = %q; want every row shifted by 4", tt.name, got)
		}
		if !slices.Equal(afterName(m), afterName(base)) {
			t.Errorf("%s: columns after Name moved", tt.name)
		}
		for range 10 {
			m, _ = send(m, tt.right)
		}
		if m.nameScroll != 52-28 {
			t.Errorf("%s: scrolled to %d; want it to stop at %d", tt.name, m.nameScroll, 52-28)
		}
		if got := names(m)[0]; got != strings.Repeat("a", 28) {
			t.Errorf("%s: at the end, name = %q; want the end of the name, without …", tt.name, got)
		}
		for range 10 {
			m, _ = send(m, tt.left)
		}
		if m.nameScroll != 0 {
			t.Errorf("%s: scrolled back to %d; want 0", tt.name, m.nameScroll)
		}
	}
	if m, _ := send(loaded(t, width, 6, numbered(3)...), key("shift+right")); m.nameScroll != 0 {
		t.Errorf("names that fit scrolled to %d; want 0", m.nameScroll)
	}
}

func TestNameScrollIndicator(t *testing.T) {
	t.Parallel()
	m, _ := send(longNames(t), key("shift+right"))
	if got := viewLines(m)[1]; !strings.HasPrefix(got, "‹ Name ") {
		t.Errorf("header while scrolled = %q; want it to start with ‹ Name", got)
	}
	m, _ = send(m, key("shift+left"))
	if got := viewLines(m)[1]; !strings.HasPrefix(got, "  Name ") {
		t.Errorf("header scrolled back = %q; want no indicator", got)
	}
}

func TestNameScrollReclamped(t *testing.T) {
	t.Parallel()
	m := longNames(t)
	for range 10 {
		m, _ = send(m, key("shift+right"))
	}
	// At width 75, Name is 30 cells.
	if m, _ = send(m, tea.WindowSizeMsg{Width: 75, Height: 6}); m.nameScroll != 52-30 {
		t.Errorf("after widening, scrolled %d; want %d", m.nameScroll, 52-30)
	}
	if m, _ = send(m, tea.WindowSizeMsg{Width: 100, Height: 6}); m.nameScroll != 0 {
		t.Errorf("after widening until names fit, scrolled %d; want 0", m.nameScroll)
	}

	path := t.TempDir()
	if err := os.MkdirAll(filepath.Join(path, "a", strings.Repeat("n", 50)), 0o755); err != nil {
		t.Fatal(err)
	}
	m = press(press(open(t, path, width, 10), "right"), "shift+right")
	if m.nameScroll == 0 {
		t.Fatal("expanded long name didn't scroll")
	}
	if m = press(m, "left"); m.nameScroll != 0 {
		t.Errorf("after collapsing the long name away, scrolled %d; want 0", m.nameScroll)
	}
}

func TestDeepNameTruncated(t *testing.T) {
	t.Parallel()
	path := t.TempDir()
	if err := os.MkdirAll(filepath.Join(path, "a", strings.Repeat("d", 40)), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(path, "a", strings.Repeat("f", 40)), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	m := press(open(t, path, width, 10), "right")
	assertNames(t, m, "▾ a/", "  ▸ "+strings.Repeat("d", 22)+"…/", "    "+strings.Repeat("f", 23)+"…")
}

func TestFooterShowsKeys(t *testing.T) {
	t.Parallel()
	for _, k := range []string{"↑↓ move", "←→ open/close", "shift+↑↓←→ page/scroll", "q quit"} {
		if !strings.Contains(keyHelp, k) {
			t.Errorf("key help %q lacks %q", keyHelp, k)
		}
	}
}
