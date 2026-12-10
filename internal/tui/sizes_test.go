package tui

import (
	"maps"
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/tokenshift/hedgecut/internal/scan"
)

// sizedFixture returns a folder holding:
//
//	a/        3.0 KiB
//	  .h        24 B (hidden)
//	  b/      2.0 KiB
//	    g     2048 B
//	  f       1000 B
//	z.txt        5 B
func sizedFixture(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	for name, size := range map[string]int{"a/f": 1000, "a/.h": 24, "a/b/g": 2048, "z.txt": 5} {
		path := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, make([]byte, size), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return root
}

// listedOnly returns a model at width×height that has listed the folder at
// path, and the command it returned, which looks up details and counts
// sizes, not yet run.
func listedOnly(t *testing.T, path string, width, height int) (Model, tea.Cmd) {
	t.Helper()
	dir, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	m, _ := send(New(path, dir), tea.WindowSizeMsg{Width: width, Height: height})
	return send(m, m.Init()())
}

// sizeCellOf returns the Size cell, trimmed, of the row whose name is name,
// at width 60, where the columns are Name, Size, and Modified.
func sizeCellOf(t *testing.T, m Model, name string) string {
	t.Helper()
	for _, line := range viewLines(m)[headerLines:] {
		cells := strings.Split(line, " │ ")
		if len(cells) == 3 && strings.TrimSpace(strings.TrimLeft(cells[0], "▸▾ ")) == name {
			return strings.TrimSpace(cells[1])
		}
	}
	t.Fatalf("no row named %q in\n%s", name, strings.Join(viewLines(m), "\n"))
	return ""
}

// synthetic returns a model at width 60 listing folders a and b under root,
// with counting started but no progress reported.
func synthetic(t *testing.T) Model {
	t.Helper()
	m := New(root, nil)
	m, _ = send(m, tea.WindowSizeMsg{Width: width, Height: 8},
		listed(m, false, scan.Entry{Name: "a", IsDir: true}, scan.Entry{Name: "b", IsDir: true}))
	return m
}

func progress(done map[string]scan.Size, running ...scan.Running) progressMsg {
	return progressMsg{progress: scan.Progress{Items: 12345, Done: done, Running: running}}
}

func TestFolderSizesShown(t *testing.T) {
	t.Parallel()
	m := open(t, sizedFixture(t), width, 10)
	if got := sizeCellOf(t, m, "a/"); got != "3.0 KiB" {
		t.Errorf("collapsed a = %q; want 3.0 KiB, hidden .h included", got)
	}
	m = press(moveCursor(t, m, "a"), "right")
	if got := sizeCellOf(t, m, "b/"); got != "2.0 KiB" {
		t.Errorf("b = %q; want 2.0 KiB", got)
	}
	if got := sizeCellOf(t, m, "a/"); got != "3.0 KiB" {
		t.Errorf("expanded a = %q; want 3.0 KiB", got)
	}
	if got := sizeCellOf(t, m, "z.txt"); got != "5 B" {
		t.Errorf("file = %q; want 5 B, as before", got)
	}
}

func TestSizesSurviveToggles(t *testing.T) {
	t.Parallel()
	m := open(t, sizedFixture(t), width, 10)
	before := maps.Clone(m.sizes)
	for _, k := range []string{".", ".", ">", ">"} {
		var cmd tea.Cmd
		if m, cmd = send(m, key(k)); cmd != nil {
			t.Errorf("%s returned a command; want sizes not counted again", k)
		}
		if !maps.Equal(m.sizes, before) {
			t.Errorf("after %s, sizes = %v; want %v", k, m.sizes, before)
		}
	}
}

func TestCountingStartsWithRoot(t *testing.T) {
	t.Parallel()
	m, cmd := listedOnly(t, sizedFixture(t), width, 10)
	if len(m.list) == 0 || m.counting != counting {
		t.Fatalf("after listing, %d rows and state %v; want rows shown, counting under way", len(m.list), m.counting)
	}
	m, msgs := drain(m, cmd)
	var reports int
	for _, msg := range msgs {
		if _, ok := msg.(progressMsg); ok {
			reports++
		}
	}
	if reports == 0 || m.counting != counted {
		t.Errorf("%d reports, state %v; want reports and counting finished", reports, m.counting)
	}

	failed := New(root, nil)
	failed, cmd = send(failed, loadedMsg{folder: failed.tree, err: os.ErrPermission})
	if !isQuit(cmd) || failed.counting != notCounting {
		t.Error("failed root read started counting; want only quit")
	}
}

func TestSizeCells(t *testing.T) {
	t.Parallel()
	a, b := filepath.Join(root, "a"), filepath.Join(root, "b")
	m := synthetic(t)
	if got := sizeCellOf(t, m, "a/"); got != spinnerFrames[0] {
		t.Errorf("before progress, a = %q; want %q", got, spinnerFrames[0])
	}
	m, _ = send(m, progress(nil, scan.Running{Path: root, Bytes: 1 << 20}, scan.Running{Path: a, Bytes: 340 << 20}))
	if got, want := sizeCellOf(t, m, "a/"), "340 MiB"+spinnerFrames[0]; got != want {
		t.Errorf("running a = %q; want %q", got, want)
	}
	m, _ = send(m, progress(map[string]scan.Size{a: {Bytes: 1023 << 20, Unread: 1}, b: {Elsewhere: true}}))
	if got := sizeCellOf(t, m, "a/"); got != "≥1023 MiB" {
		t.Errorf("partial a = %q; want ≥1023 MiB", got)
	}
	if got := sizeCellOf(t, m, "b/"); got != unreportedCell {
		t.Errorf("other filesystem b = %q; want %q", got, unreportedCell)
	}
	line := viewLines(m)[headerLines+1]
	if !strings.Contains(line, "│  ≥1023 MiB │") {
		t.Errorf("row = %q; want the size right-aligned in 10 cells", line)
	}
}

func TestRootTotal(t *testing.T) {
	t.Parallel()
	m := synthetic(t)
	for _, tt := range []struct {
		msgs []tea.Msg
		want string
	}{
		{[]tea.Msg{progress(nil)}, root + " — " + spinnerFrames[0]},
		{[]tea.Msg{progress(nil, scan.Running{Path: root, Bytes: 2048})}, root + " — 2.0 KiB" + spinnerFrames[0]},
		{[]tea.Msg{key("esc"), progressMsg{progress: scan.Progress{Running: []scan.Running{{Path: root, Bytes: 2048}}}, final: true, stopped: true}}, root + " — ≥2.0 KiB"},
		{[]tea.Msg{key("esc"), progressMsg{progress: scan.Progress{Done: map[string]scan.Size{root: {Bytes: 12 << 30}}}, final: true}}, root + " — 12 GiB"},
	} {
		m, _ = send(m, tt.msgs...)
		if got := viewLines(m)[0]; got != tt.want {
			t.Errorf("path line = %q; want %q", got, tt.want)
		}
	}
	m.tree.toggleHidden(m.showHidden)
	m, _ = send(m, tea.WindowSizeMsg{Width: 20, Height: 8})
	if got, want := viewLines(m)[0], "/home/us… — 12 GiB •"; got != want {
		t.Errorf("long path = %q; want %q", got, want)
	}
}

func TestProgressKeepsCursorAndScroll(t *testing.T) {
	t.Parallel()
	m := New(root, nil)
	entries := make([]scan.Entry, 20)
	for i := range entries {
		entries[i] = scan.Entry{Name: string(rune('a' + i)), IsDir: true}
	}
	m, _ = send(m, tea.WindowSizeMsg{Width: width, Height: 8}, listed(m, false, entries...), key("pgdown"), key("down"))
	cursor, offset := m.cursor, m.offset
	m, _ = send(m, progress(map[string]scan.Size{filepath.Join(root, "f"): {Bytes: 1}}))
	if m.cursor != cursor || m.offset != offset {
		t.Errorf("cursor %q at offset %d; want %q at %d", cursorName(m), m.offset, cursor.entry.Name, offset)
	}
}

func TestExpandShowsKnownSize(t *testing.T) {
	t.Parallel()
	m := moveCursor(t, open(t, sizedFixture(t), width, 10), "a")
	m, cmd := send(m, key("right"))
	m, msgs := drain(m, cmd)
	for _, msg := range msgs {
		if _, ok := msg.(progressMsg); ok {
			t.Error("expanding counted sizes again")
		}
	}
	if got := sizeCellOf(t, m, "b/"); got != "2.0 KiB" {
		t.Errorf("b = %q; want 2.0 KiB", got)
	}
}

func TestCountingFooter(t *testing.T) {
	t.Parallel()
	m, _ := send(synthetic(t), progress(nil))
	if got, want := footerLine(m), "hidden: off · counting: 12,345 items "+spinnerFrames[0]+" · "; !strings.HasPrefix(got, want) {
		t.Errorf("footer = %q; want it to start with %q", got, want)
	}
	m, _ = send(m, key("esc"))
	if got, want := footerLine(m), "hidden: off · counting stopped · "; !strings.HasPrefix(got, want) {
		t.Errorf("stopping footer = %q; want it to start with %q", got, want)
	}
	m, _ = send(m, progressMsg{final: true, stopped: true})
	if got, want := footerLine(m), "hidden: off · counting stopped · "; !strings.HasPrefix(got, want) {
		t.Errorf("stopped footer = %q; want it to start with %q", got, want)
	}
	m, _ = send(m, key("esc"), progressMsg{final: true})
	if got := footerLine(m); strings.Contains(got, "counting") {
		t.Errorf("finished footer = %q; want no counting text", got)
	}
}

func TestGroupDigits(t *testing.T) {
	t.Parallel()
	for n, want := range map[int]string{0: "0", 999: "999", 1000: "1,000", 12345: "12,345", 1234567: "1,234,567"} {
		if got := groupDigits(n); got != want {
			t.Errorf("groupDigits(%d) = %q; want %q", n, got, want)
		}
	}
}

func TestInputWhileCounting(t *testing.T) {
	t.Parallel()
	m, _ := send(synthetic(t), progress(nil))
	if m, _ = send(m, key("down")); cursorName(m) != "b" {
		t.Errorf("down: cursor on %q; want b", cursorName(m))
	}
	if m, _ = send(m, key(".")); !m.showHidden {
		t.Error(". didn't show hidden entries")
	}
	if m, _ = send(m, key(">")); m.cursor.own == inherit {
		t.Error("> didn't set the folder's own setting")
	}
	if next, cmd := send(m, key("right")); cmd == nil || !next.cursor.expanded {
		t.Error("right didn't expand b")
	}
	if next, _ := send(m, wheel(tea.MouseWheelDown, 0)); next.counting != counting {
		t.Error("wheel changed counting")
	}
	if _, cmd := send(m, key("q")); !isQuit(cmd) {
		t.Error("q while counting didn't quit at once")
	}
}

func TestEscStopsCounting(t *testing.T) {
	t.Parallel()
	path := sizedFixture(t)
	m, cmd := listedOnly(t, path, width, 10)
	// Stopped before the counter starts, it stops at once.
	m, _ = send(m, key("esc"))
	if m.counting != stopping {
		t.Fatalf("after esc, state %v; want stopping", m.counting)
	}
	m, _ = drain(m, cmd)
	if m.counting != stopped {
		t.Fatalf("after the counter ended, state %v; want stopped", m.counting)
	}
	if got := sizeCellOf(t, m, "a/"); got != unreportedCell {
		t.Errorf("uncounted a = %q; want %q", got, unreportedCell)
	}
	if got := viewLines(m)[0]; !strings.HasSuffix(got, " — ≥0 B") {
		t.Errorf("path line = %q; want the root's running total as a lower bound", got)
	}
}

func TestResumeCounting(t *testing.T) {
	t.Parallel()
	path := sizedFixture(t)
	want := open(t, path, width, 10).sizes

	m, cmd := listedOnly(t, path, width, 10)
	m, _ = send(m, key("esc"))
	m, _ = drain(m, cmd)
	m, cmd = send(m, key("esc"))
	if m.counting != counting {
		t.Fatalf("esc when stopped: state %v; want counting", m.counting)
	}
	m, _ = drain(m, cmd)
	if m.counting != counted || !maps.Equal(m.sizes, want) {
		t.Errorf("after resuming, state %v, sizes %v; want counted, %v", m.counting, m.sizes, want)
	}

	m, cmd = listedOnly(t, path, width, 10)
	m, _ = send(m, key("esc"), key("esc"))
	if len(m.active) != 1 || m.counting != stopping {
		t.Fatal("esc while stopping didn't queue a resume")
	}
	m, _ = drain(m, cmd)
	if m.counting != counted || !maps.Equal(m.sizes, want) {
		t.Errorf("after a queued resume, state %v, sizes %v; want counted, %v", m.counting, m.sizes, want)
	}
}

func TestClickCountingText(t *testing.T) {
	t.Parallel()
	m, _ := send(synthetic(t), progress(nil))
	start := ansi.StringWidth(m.indicator() + footerSep)
	if next, _ := send(m, leftClick(start-1, 7)); next.counting != counting {
		t.Error("click before the counting text stopped counting")
	}
	if next, _ := send(m, leftClick(start+ansi.StringWidth(m.countText()), 7)); next.counting != counting {
		t.Error("click after the counting text stopped counting")
	}
	m, _ = send(m, leftClick(start, 7))
	if m.counting != stopping {
		t.Fatalf("click on the counting text: state %v; want stopping", m.counting)
	}
	m, _ = send(m, progressMsg{final: true, stopped: true})
	if m, cmd := send(m, leftClick(start, 7)); cmd == nil || m.counting != counting {
		t.Error("click on the stopped text didn't resume counting")
	}
}
