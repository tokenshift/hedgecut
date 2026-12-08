package tui

import (
	"maps"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"

	"gitlab.com/tokenshift/hedgecut/internal/scan"
)

// rootWidth fits the temporary folders' paths on the path line.
const rootWidth = 200

// within reports whether every key of sizes is at or beneath dir.
func within[V any](sizes map[string]V, dir string) bool {
	for path := range sizes {
		if !scan.Within(path, dir) {
			return false
		}
	}
	return true
}

// sent sends msg to m and runs the work it starts to completion.
func sent(m Model, msg tea.Msg) (Model, []tea.Msg) {
	m, cmd := send(m, msg)
	return drain(m, cmd)
}

func TestFocusMakesFolderRoot(t *testing.T) {
	t.Parallel()
	path := refreshFixture(t)
	m, _ := pressed(t, expanded(t, path, "a"), "b", "]")
	m, _ = send(m, tea.WindowSizeMsg{Width: rootWidth, Height: 20})
	b := filepath.Join(path, "a", "b")
	if m.tree.path != b || viewLines(m)[0] != b+" — 2.0 KiB" {
		t.Errorf("root %s, path line %q; want b with its total", m.tree.path, viewLines(m)[0])
	}
	assertNames(t, m, "  g")
	if cursorName(m) != "g" {
		t.Errorf("cursor on %q; want b's first entry, g", cursorName(m))
	}

	m, _ = pressed(t, expanded(t, path, "a"), "f", "]")
	if m.tree.path != filepath.Join(path, "a") || cursorName(m) != "f" {
		t.Errorf("] on a/f: root %s, cursor %q; want a, cursor kept on f", m.tree.path, cursorName(m))
	}
	assertNames(t, m, "▸ b/", "  f")
}

func TestFocusOnTopLevelFileDoesNothing(t *testing.T) {
	t.Parallel()
	path := refreshFixture(t)
	m, msgs := pressed(t, open(t, path, width, 20), "z.txt", "]")
	if m.tree.path != path || len(msgs) != 0 {
		t.Errorf("] on a top-level file: root %s, messages %v; want nothing done", m.tree.path, msgs)
	}
}

func TestFocusOnLinkUsesItsFolder(t *testing.T) {
	t.Parallel()
	path := refreshFixture(t)
	if err := os.Symlink(filepath.Join(path, "c"), filepath.Join(path, "a", "link")); err != nil {
		t.Skipf("cannot create links here: %v", err)
	}
	m, _ := pressed(t, expanded(t, path, "a"), "link", "]")
	if m.tree.path != filepath.Join(path, "a") {
		t.Errorf("] on a link: root %s; want the folder containing it", m.tree.path)
	}
}

func TestFocusReusesWhatsListed(t *testing.T) {
	t.Parallel()
	path := refreshFixture(t)
	m := expanded(t, path, "a", "b")
	m = press(moveCursor(t, m, "a"), ">")
	before := maps.Clone(m.sizes)
	m, msgs := pressed(t, m, "a", "]")
	if len(msgs) != 0 {
		t.Errorf("] on a listed, counted folder sent %v; want nothing read or counted", msgs)
	}
	assertNames(t, m, "▾ b/", "    g", "  .h", "  f")
	a := filepath.Join(path, "a")
	for p, size := range before {
		if scan.Within(p, a) && m.sizes[p] != size {
			t.Errorf("%s = %+v; want %+v as before", p, m.sizes[p], size)
		}
	}
	if !child(m.tree, "b").expanded || m.tree.own != show {
		t.Errorf("b expanded %v, a's setting %v; want b kept expanded and a showing hidden entries", child(m.tree, "b").expanded, m.tree.own)
	}
}

func TestFocusKeepsCountingBeneath(t *testing.T) {
	t.Parallel()
	path := refreshFixture(t)
	m, count := listedOnly(t, path, width, 20)
	cOld := child(m.tree, "c")
	m, focus := send(moveCursor(t, m, "a"), key("]"))
	m, _ = drain(m, tea.Batch(count, focus))
	a := filepath.Join(path, "a")
	if got := m.sizes[a]; got != (scan.Size{Bytes: 1000 + 24 + 2048}) || m.counting != counted {
		t.Errorf("a = %+v, state %v; want 3072 bytes, counted", got, m.counting)
	}
	if !within(m.sizes, a) || !within(m.stale, a) || !within(m.running, a) {
		t.Errorf("sizes %v, old %v, running %v; want nothing outside a", m.sizes, m.stale, m.running)
	}

	view := strings.Join(viewLines(m), "\n")
	m, _ = send(m, loadedMsg{folder: cOld, gen: cOld.gen, entries: []scan.Entry{{Name: "x"}}},
		detailsMsg{folder: cOld, gen: cOld.gen})
	if got := strings.Join(viewLines(m), "\n"); got != view {
		t.Errorf("results for a folder outside the root changed the view to\n%s", got)
	}
}

func TestFocusListsUnlistedFolder(t *testing.T) {
	t.Parallel()
	path := refreshFixture(t)
	m, cmd := send(moveCursor(t, open(t, path, width, 20), "c"), key("]"))
	if got := names(m); len(got) != 1 || !strings.HasPrefix(strings.TrimSpace(got[0]), "Loading") {
		t.Errorf("names = %v; want Loading… until c is listed", got)
	}
	m, _ = drain(m, cmd)
	assertNames(t, m, "  k")
}

func TestFocusLetsGoOfOutside(t *testing.T) {
	t.Parallel()
	path := refreshFixture(t)
	m := expanded(t, path, "a", "b", "c")
	m, _ = pressed(t, m, "b", "]")
	b := filepath.Join(path, "a", "b")
	walk(m.tree, func(n *node) {
		if !scan.Within(n.path, b) {
			t.Errorf("node %s outside the root is still in the tree", n.path)
		}
	})
	if !within(m.sizes, b) || len(m.active)+len(m.paused) != 0 {
		t.Errorf("sizes %v, jobs %v %v; want only b's sizes and no jobs", m.sizes, m.active, m.paused)
	}
	for range 3 {
		m, _ = sent(m, key("backspace"))
		m, _ = pressed(t, m, "g", "]")
	}
	if len(m.sizes) != 1 {
		t.Errorf("after moving in and out, sizes = %v; want only b's", m.sizes)
	}
}

func TestClimbShowsParent(t *testing.T) {
	t.Parallel()
	for _, k := range []string{"backspace", "["} {
		path := refreshFixture(t)
		m := open(t, filepath.Join(path, "a"), width, 20)
		m, msgs := sent(m, key(k))
		if got := listedPaths(path, msgs); !slices.Equal(got, []string{"."}) {
			t.Errorf("%s listed %v; want only the parent", k, got)
		}
		if got := countedPaths(path, msgs); !slices.Equal(got, []string{".", "c"}) {
			t.Errorf("%s counted %v; want the parent and c, not a again", k, got)
		}
		if m.tree.path != path || cursorName(m) != "b" {
			t.Errorf("%s: root %s, cursor %q; want the parent, cursor kept on b", k, m.tree.path, cursorName(m))
		}
		assertFresh(t, m, path, "a")
	}
}

func TestClimbCountsHardLinksOnce(t *testing.T) {
	t.Parallel()
	path := refreshFixture(t)
	if err := os.Link(filepath.Join(path, "a/f"), filepath.Join(path, "c/f-link")); err != nil {
		t.Skipf("cannot create hard links here: %v", err)
	}
	m, _ := sent(open(t, filepath.Join(path, "a"), width, 20), key("backspace"))
	assertFresh(t, m, path, "a")
}

func TestClimbUsesGivenPath(t *testing.T) {
	t.Parallel()
	path := refreshFixture(t)
	link := filepath.Join(path, "c", "to-b")
	if err := os.Symlink(filepath.Join(path, "a", "b"), link); err != nil {
		t.Skipf("cannot create links here: %v", err)
	}
	m, _ := sent(open(t, link, width, 20), key("backspace"))
	if want := filepath.Join(path, "c"); m.tree.path != want {
		t.Errorf("root = %s; want %s, the folder holding the link", m.tree.path, want)
	}
}

func TestClimbAtTopDoesNothing(t *testing.T) {
	t.Parallel()
	top := "/"
	if runtime.GOOS == "windows" {
		top = `C:\`
	}
	m := New(top, nil)
	m, _ = send(m, tea.WindowSizeMsg{Width: width, Height: 10}, listed(m, false, scan.Entry{Name: "x"}), finished(m))
	for _, k := range []string{"backspace", "["} {
		if next, cmd := send(m, key(k)); next.tree.path != top || cmd != nil {
			t.Errorf("%s at %s moved the root to %s", k, top, next.tree.path)
		}
	}
	if m.list[0].node == m.up {
		t.Error("the top of the filesystem has a .. row")
	}
	if runtime.GOOS == "windows" {
		for _, p := range []string{`C:\`, `\\server\share\`} {
			if filepath.Dir(p) != p {
				t.Errorf("%s isn't treated as the top", p)
			}
		}
	}
}

func TestClimbToUnreadableParent(t *testing.T) {
	t.Parallel()
	if runtime.GOOS == "windows" || os.Geteuid() == 0 {
		t.Skip("permissions don't stop reading here")
	}
	path := refreshFixture(t)
	a := filepath.Join(path, "a")
	m := open(t, filepath.Join(a, "b"), rootWidth, 20)
	if err := os.Chmod(a, 0o300); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(a, 0o755) })
	m, _ = sent(m, key("backspace"))
	if got := names(m); len(got) != 3 || !strings.Contains(got[0], "(cannot read: permiss") || got[1] != "▾ b/" {
		t.Errorf("names = %v; want the reason, then b with its contents", got)
	}
	if got := viewLines(m)[0]; got != a+" — ≥2.0 KiB" {
		t.Errorf("path line = %q; want b's total as a lower bound", got)
	}
	if got := viewLines(m)[headerLines+2]; !strings.Contains(got, "│    2.0 KiB │") {
		t.Errorf("b's row = %q; want 2.0 KiB, unchanged, and its details", got)
	}
	m, _ = sent(m, key("backspace"))
	if m.tree.path != path {
		t.Errorf("climbing again: root %s; want %s", m.tree.path, path)
	}
}

func TestClimbCursor(t *testing.T) {
	t.Parallel()
	path := refreshFixture(t)
	m := press(open(t, filepath.Join(path, "a"), width, 20), "home")
	m, _ = sent(m, key("backspace"))
	if cursorName(m) != "a" || !child(m.tree, "a").expanded {
		t.Errorf("climbing from ..: cursor on %q; want the old root a, expanded", cursorName(m))
	}

	if err := os.Mkdir(filepath.Join(path, "e"), 0o755); err != nil {
		t.Fatal(err)
	}
	m, _ = sent(open(t, filepath.Join(path, "e"), width, 20), key("backspace"))
	if cursorName(m) != "e" {
		t.Errorf("climbing from an empty root: cursor on %q; want e", cursorName(m))
	}
}

func TestUpRow(t *testing.T) {
	t.Parallel()
	m := open(t, refreshFixture(t), width, 20)
	for _, keys := range [][]string{nil, {"1"}, {"1", "1"}, {"2"}, {"2", "2"}, {"3"}, {"3", "3"}} {
		sorted := pressAll(m, keys...)
		if sorted.list[0].node != sorted.up || viewLines(sorted)[headerLines] != upRow {
			t.Errorf("sorted by %v: first row %q; want ..", keys, viewLines(sorted)[headerLines])
		}
	}
}

func TestUpRowClimbs(t *testing.T) {
	t.Parallel()
	path := refreshFixture(t)
	m, _ := sent(press(open(t, filepath.Join(path, "a"), width, 20), "home"), key("enter"))
	if m.tree.path != path {
		t.Errorf("Enter on ..: root %s; want %s", m.tree.path, path)
	}

	now := time.Date(2026, 12, 8, 9, 0, 0, 0, time.UTC)
	m = withClock(open(t, filepath.Join(path, "a"), width, 20), &now)
	m = clicked(clicked(m, 5, headerLines), 5, headerLines)
	if m.tree.path != path {
		t.Errorf("double-click on ..: root %s; want %s", m.tree.path, path)
	}
}

func TestUpRowIgnoresOtherKeys(t *testing.T) {
	t.Parallel()
	path := refreshFixture(t)
	m := press(open(t, filepath.Join(path, "a"), width, 20), "home")
	before, folder := state(m), m.tree.path
	for _, k := range []string{"right", "left", "]", ">", "r"} {
		next, cmd := send(m, key(k))
		if state(next) != before || next.tree.path != folder || next.cursor != m.up || cmd != nil {
			t.Errorf("%s on .. changed something", k)
		}
	}
}

func TestUpRowIgnoresHiddenToggles(t *testing.T) {
	t.Parallel()
	path := refreshFixture(t)
	if err := os.Mkdir(filepath.Join(path, "e"), 0o755); err != nil {
		t.Fatal(err)
	}
	m := open(t, filepath.Join(path, "e"), width, 20)
	for _, k := range []string{"", ".", "."} {
		if k != "" {
			m = press(m, k)
		}
		lines := rawLines(m)
		if viewLines(m)[headerLines] != upRow || !strings.HasPrefix(lines[headerLines], noMarker+upName) {
			t.Errorf("after %q: first row %q; want .., unstyled", k, lines[headerLines])
		}
		assertNames(t, m, "  (nothing to show)")
	}
}

func TestUpRowReachable(t *testing.T) {
	t.Parallel()
	m := loaded(t, width, 12, numbered(50)...)
	if cursorName(m) != "file00" {
		t.Errorf("cursor starts on %q; want the first entry", cursorName(m))
	}
	m, _ = send(m, key("pgdown"), wheel(tea.MouseWheelUp, 0))
	if m, _ := send(m, leftClick(5, headerLines)); m.cursor != m.up {
		t.Errorf("click on ..: cursor on %q", cursorName(m))
	}
}

func TestPathClickClimbs(t *testing.T) {
	t.Parallel()
	path := refreshFixture(t)
	b := filepath.Join(path, "a", "b")
	m := open(t, b, rootWidth, 20)
	for _, x := range []int{len(b) - 1, len(b) + 3} {
		if next, cmd := send(m, leftClick(x, 0)); next.tree.path != b || cmd != nil {
			t.Errorf("click at %d, on the root's name or its total: root %s", x, next.tree.path)
		}
	}
	m, _ = sent(m, leftClick(len(path)+1, 0))
	if m.tree.path != filepath.Join(path, "a") {
		t.Errorf("click on a in the path: root %s; want a", m.tree.path)
	}
	m, _ = sent(m, leftClick(len(path)-1, 0))
	if m.tree.path != path {
		t.Errorf("click on the last folder above a: root %s; want %s", m.tree.path, path)
	}
	assertNames(t, m, "▾ a/", "  ▾ b/", "      g", "    f", "▸ c/", "  z.txt")
}

func TestMoveKeepsViewSettings(t *testing.T) {
	t.Parallel()
	path := refreshFixture(t)
	m := pressAll(expanded(t, path, "a"), "2", ".", "?")
	m = hideColumns(m, "Modified")
	m.widths = map[string]int{"Size": 12}
	settings := func(m Model) string {
		return strings.Join([]string{headerLine(m), footerLine(m)}, "\n")
	}
	before := settings(m)
	m, _ = pressed(t, m, "a", "]")
	if got := settings(m); got != before {
		t.Errorf("after ]: %s\nwant %s", got, before)
	}
	m, _ = sent(m, key("backspace"))
	if got := settings(m); got != before || !m.helpOpen || !m.showHidden {
		t.Errorf("after Backspace: %s\nwant %s", got, before)
	}
}

func TestHiddenRootFollowsSettingsOnceBeneath(t *testing.T) {
	t.Parallel()
	path := t.TempDir()
	write(t, path, ".hid/x", 1)
	write(t, path, "seen", 1)
	m := open(t, filepath.Join(path, ".hid"), width, 20)
	assertNames(t, m, "  x")
	m, _ = sent(m, key("backspace"))
	assertNames(t, m, "  seen")
	if m.cursor == nil || m.cursor.entry.Hidden || m.cursor.path == filepath.Join(path, ".hid", "x") {
		t.Errorf("cursor on %q; want a visible entry", cursorName(m))
	}
}

func TestClimbWhileCountingStopped(t *testing.T) {
	t.Parallel()
	path := refreshFixture(t)
	m, cmd := listedOnly(t, filepath.Join(path, "a"), width, 20)
	m, _ = send(m, key("esc"))
	m, _ = drain(m, cmd)
	m, msgs := sent(m, key("backspace"))
	if got := countedPaths(path, msgs); !slices.Equal(got, []string{".", "c"}) {
		t.Errorf("counted %v; want the parent and c, a's count left stopped", got)
	}
	if m.counting != stopped || !strings.Contains(viewLines(m)[0], " — ≥") {
		t.Errorf("state %v, path line %q; want stopped, with a lower bound", m.counting, viewLines(m)[0])
	}
	m, _ = sent(m, key("esc"))
	assertFresh(t, m, path, "a")
}

func TestMovingAgainCancelsWithoutWaiting(t *testing.T) {
	t.Parallel()
	path := refreshFixture(t)
	m := open(t, filepath.Join(path, "a"), width, 20)
	m, climb := send(m, key("backspace"))
	for _, k := range []string{"down", "right", ".", "2", "c", "c", "?", "?", "r"} {
		var cmd tea.Cmd
		m, cmd = send(m, key(k))
		climb = tea.Batch(climb, cmd)
	}
	m, focus := send(moveCursor(t, m, "a"), key("]"))
	m, _ = drain(m, tea.Batch(climb, focus))
	a := filepath.Join(path, "a")
	if m.tree.path != a || !within(m.sizes, a) || m.counting != counted {
		t.Errorf("root %s, sizes %v, state %v; want a, its sizes, counted", m.tree.path, m.sizes, m.counting)
	}
	if got := m.sizes[a]; got != (scan.Size{Bytes: 1000 + 24 + 2048}) {
		t.Errorf("a = %+v; want 3072 bytes", got)
	}
}

func TestRefreshAfterClimb(t *testing.T) {
	t.Parallel()
	path := refreshFixture(t)
	m, _ := sent(open(t, filepath.Join(path, "a"), width, 20), key("backspace"))
	write(t, path, "c/new", 300)
	m, _ = pressed(t, m, "c", "R")
	assertFresh(t, m, path, "a")
}

func TestRootKeysInColumnMode(t *testing.T) {
	t.Parallel()
	path := refreshFixture(t)
	m := press(moveCursor(t, open(t, filepath.Join(path, "a"), width, 20), "b"), "c")
	for _, k := range []string{"]", "[", "backspace"} {
		if next, cmd := send(m, key(k)); next.tree.path != m.tree.path || !next.columnMode || cmd != nil {
			t.Errorf("%s in column mode moved the root to %s", k, next.tree.path)
		}
	}
}

func TestMoveInLargeTree(t *testing.T) {
	t.Parallel()
	m, dir := largeTreeWithFolder()
	m = moveCursor(t, m, "dir")
	m, _ = send(m, key("]"))
	if m.tree != dir || dir.relisting || m.run != nil {
		t.Errorf("] on dir: root %s, relisting %v; want dir as is, nothing read or counted", m.tree.path, dir.relisting)
	}
	// The climb's command, which would read the parent, isn't run.
	m, _ = send(m, key("backspace"))
	if m.tree.children[0] != dir || !dir.expanded || len(m.list) != 12 {
		t.Errorf("Backspace: %d rows; want .., dir, and its 10 entries at once", len(m.list))
	}
}

func TestMoveIsReadOnly(t *testing.T) {
	t.Parallel()
	path := refreshFixture(t)
	old := time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC)
	var paths []string
	err := filepath.WalkDir(path, func(p string, _ os.DirEntry, err error) error {
		paths = append(paths, p)
		if err != nil {
			return err
		}
		return os.Chtimes(p, old, old)
	})
	if err != nil {
		t.Fatal(err)
	}
	m := open(t, filepath.Join(path, "a"), width, 20)
	m, _ = sent(m, key("backspace"))
	_, _ = pressed(t, m, "b", "]")
	for _, p := range paths {
		info, err := os.Stat(p)
		if err != nil {
			t.Fatal(err)
		}
		if !info.ModTime().Equal(old) {
			t.Errorf("%s modified at %v after moving the root; want %v", p, info.ModTime(), old)
		}
	}
}

func TestHelpListsRootKeys(t *testing.T) {
	t.Parallel()
	panel := helpPanel(press(helpFixture(t, 160, 50), "?"))
	for _, want := range []string{"]", "make folder the root", "Backspace/[", "Enter on ..", "double-click ..", "click path"} {
		if !strings.Contains(panel, want) {
			t.Errorf("help panel lacks %q:\n%s", want, panel)
		}
	}
}
