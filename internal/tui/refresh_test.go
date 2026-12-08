package tui

import (
	"fmt"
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

// refreshFixture returns a folder holding:
//
//	a/
//	  .h        24 B (hidden)
//	  b/
//	    g     2048 B
//	  f       1000 B
//	c/
//	  k          7 B
//	z.txt        5 B
func refreshFixture(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	for name, size := range map[string]int{"a/f": 1000, "a/.h": 24, "a/b/g": 2048, "c/k": 7, "z.txt": 5} {
		write(t, root, name, size)
	}
	return root
}

// write creates or replaces the file name under root with size bytes, and
// any folders it needs.
func write(t *testing.T, root, name string, size int) {
	t.Helper()
	path := filepath.Join(root, name)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, make([]byte, size), 0o644); err != nil {
		t.Fatal(err)
	}
}

func remove(t *testing.T, root, name string) {
	t.Helper()
	if err := os.RemoveAll(filepath.Join(root, name)); err != nil {
		t.Fatal(err)
	}
}

// expanded returns a model of the folder at path, at width 60 and height
// 20, with the folders named expanded in turn.
func expanded(t *testing.T, path string, folders ...string) Model {
	t.Helper()
	m := open(t, path, width, 20)
	for _, name := range folders {
		m = press(moveCursor(t, m, name), "right")
	}
	return m
}

// pressed sends key k to m at the entry named at, runs the work it starts to
// completion, and returns m and the messages that work sent.
func pressed(t *testing.T, m Model, at, k string) (Model, []tea.Msg) {
	t.Helper()
	m, cmd := send(moveCursor(t, m, at), key(k))
	return drain(m, cmd)
}

// listedPaths returns the folders msgs listed, relative to root, in order.
func listedPaths(root string, msgs []tea.Msg) []string {
	var paths []string
	for _, msg := range msgs {
		if l, ok := msg.(loadedMsg); ok {
			paths = append(paths, rel(root, l.folder.path))
		}
	}
	return paths
}

// countedPaths returns the folders whose sizes msgs reported, relative to
// root, sorted.
func countedPaths(root string, msgs []tea.Msg) []string {
	var paths []string
	for _, msg := range msgs {
		if p, ok := msg.(progressMsg); ok {
			for path := range p.progress.Done {
				paths = append(paths, rel(root, path))
			}
		}
	}
	slices.Sort(paths)
	return slices.Compact(paths)
}

// stoppedRuns returns how many counter runs in msgs were cancelled.
func stoppedRuns(msgs []tea.Msg) int {
	n := 0
	for _, msg := range msgs {
		if p, ok := msg.(progressMsg); ok && p.final && p.stopped {
			n++
		}
	}
	return n
}

func rel(root, path string) string {
	r, err := filepath.Rel(root, path)
	if err != nil {
		panic(err)
	}
	return filepath.ToSlash(r)
}

// assertFresh checks that m's view and sizes are those of a fresh run with
// the same folders expanded and nothing left of the refresh.
func assertFresh(t *testing.T, m Model, path string, folders ...string) {
	t.Helper()
	fresh := expanded(t, path, folders...)
	fresh.cursor, fresh.offset = m.cursor, m.offset
	if !maps.Equal(m.sizes, fresh.sizes) {
		t.Errorf("sizes = %v; want %v, as a fresh run", m.sizes, fresh.sizes)
	}
	if len(m.stale) != 0 || m.counting != counted {
		t.Errorf("old sizes %v, state %v; want none, counted", m.stale, m.counting)
	}
	got, want := strings.Join(viewLines(m), "\n"), strings.Join(viewLines(fresh), "\n")
	if got != want {
		t.Errorf("view =\n%s\nwant, as a fresh run,\n%s", got, want)
	}
}

func TestRefreshFolderRereadsOnlyIt(t *testing.T) {
	t.Parallel()
	path := refreshFixture(t)
	m := open(t, path, width, 20)
	write(t, path, "a/new", 100)
	remove(t, path, "a/f")
	write(t, path, "z.txt", 50)
	m, msgs := pressed(t, m, "a", "r")
	if got := listedPaths(path, msgs); len(got) != 0 {
		t.Errorf("listed %v; want nothing, a being collapsed", got)
	}
	for _, p := range countedPaths(path, msgs) {
		if p != "a" && !strings.HasPrefix(p, "a/") {
			t.Errorf("counted %s, outside a", p)
		}
	}
	if got := m.sizes[filepath.Join(path, "a")]; got != (scan.Size{Bytes: 24 + 2048 + 100}) {
		t.Errorf("a = %+v; want 2172 bytes", got)
	}
	if got := m.sizes[path]; got != (scan.Size{Bytes: 24 + 2048 + 100 + 7 + 5}) {
		t.Errorf("root = %+v; want 2184 bytes, changed by as much as a, z.txt not reread", got)
	}
	if got := sizeCellOf(t, m, "z.txt"); got != "5 B" {
		t.Errorf("z.txt = %q; want 5 B, not reread", got)
	}

	m = press(moveCursor(t, m, "a"), "right")
	m, msgs = pressed(t, m, "a", "r")
	if got := listedPaths(path, msgs); !slices.Equal(got, []string{"a"}) {
		t.Errorf("expanded a: listed %v; want [a]", got)
	}
}

func TestRefreshFileRefreshesItsFolder(t *testing.T) {
	t.Parallel()
	path := refreshFixture(t)
	m := expanded(t, path, "a")
	m, msgs := pressed(t, m, "f", "r")
	if got := listedPaths(path, msgs); !slices.Equal(got, []string{"a"}) {
		t.Errorf("r on a/f listed %v; want [a]", got)
	}
	_, msgs = pressed(t, m, "z.txt", "r")
	if got := listedPaths(path, msgs); !slices.Equal(got, []string{".", "a"}) {
		t.Errorf("r on z.txt listed %v; want the root, then expanded a", got)
	}
	if got := countedPaths(path, msgs); !slices.Contains(got, ".") {
		t.Errorf("r on z.txt counted %v; want the root", got)
	}
}

func TestRefreshEverything(t *testing.T) {
	t.Parallel()
	path := refreshFixture(t)
	m := expanded(t, path, "a")
	write(t, path, "c/new", 300)
	m, msgs := pressed(t, m, "f", "R")
	if got := listedPaths(path, msgs); !slices.Equal(got, []string{".", "a"}) {
		t.Errorf("R listed %v; want the root, then expanded a", got)
	}
	assertFresh(t, m, path, "a")
}

func TestRefreshMatchesFreshRun(t *testing.T) {
	t.Parallel()
	path := refreshFixture(t)
	setUp := func(m Model) Model {
		m = press(moveCursor(t, m, "a"), ">")
		return pressAll(m, "2", "2")
	}
	m := setUp(expanded(t, path, "a", "b"))
	write(t, path, "a/new.txt", 300)
	remove(t, path, "a/f")
	if err := os.Rename(filepath.Join(path, "a/b/g"), filepath.Join(path, "a/b/g2")); err != nil {
		t.Fatal(err)
	}
	write(t, path, "a/.h", 500)
	old := time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC)
	if err := os.Chtimes(filepath.Join(path, "a/b/g2"), old, old); err != nil {
		t.Fatal(err)
	}
	write(t, path, "a/newdir/x", 10)
	m, _ = pressed(t, m, "a", "r")

	fresh := setUp(expanded(t, path, "a", "b"))
	fresh.cursor, fresh.offset = m.cursor, m.offset
	if got, want := strings.Join(viewLines(m), "\n"), strings.Join(viewLines(fresh), "\n"); got != want {
		t.Errorf("view =\n%s\nwant, as a fresh run,\n%s", got, want)
	}
	if !maps.Equal(m.sizes, fresh.sizes) || len(m.stale) != 0 {
		t.Errorf("sizes = %v, old %v; want %v, as a fresh run", m.sizes, m.stale, fresh.sizes)
	}
	a := child(m.tree, "a")
	if b := child(a, "b"); !a.expanded || !b.expanded || a.own == inherit {
		t.Errorf("a expanded %v with setting %v, b expanded %v; want both expanded, a's setting kept", a.expanded, a.own, b.expanded)
	}
	if child(a, "newdir").expanded {
		t.Error("new folder newdir is expanded; want collapsed")
	}
}

func TestRefreshKeepsView(t *testing.T) {
	t.Parallel()
	path := refreshFixture(t)
	m := hideColumns(pressAll(expanded(t, path, "a"), "2", "?"), "Modified")
	m = pressAll(m, "c", "left", "+", "esc")
	before := m
	m, _ = pressed(t, m, "a", "R")
	if !slices.Equal(m.sort, before.sort) || !maps.Equal(m.widths, before.widths) ||
		!maps.Equal(m.hiddenColumns, before.hiddenColumns) || m.helpOpen != before.helpOpen || m.showHidden != before.showHidden {
		t.Errorf("after R: sort %v, widths %v, hidden %v, help %v; want %v, %v, %v, %v unchanged",
			m.sort, m.widths, m.hiddenColumns, m.helpOpen, before.sort, before.widths, before.hiddenColumns, before.helpOpen)
	}
}

// relisted returns the message for folder having been listed again with
// entries.
func relisted(folder *node, entries ...scan.Entry) loadedMsg {
	return loadedMsg{folder: folder, gen: folder.gen, entries: entries}
}

// refreshedWith sends key k to m, then the message for folder having been
// listed again with entries.
func refreshedWith(m Model, k string, folder *node, entries ...scan.Entry) Model {
	m, _ = send(m, key(k))
	m, _ = send(m, relisted(folder, entries...))
	return m
}

func TestRefreshKeepsCursorOnItsEntry(t *testing.T) {
	t.Parallel()
	m := loaded(t, width, 8, numbered(20)...)
	for range 10 {
		m, _ = send(m, key("down"))
	}
	n, row := m.cursor, screenRow(m)
	entries := append(numbered(20), scan.Entry{Name: "file00a"})
	slices.SortFunc(entries, scan.Compare)
	m = refreshedWith(m, "R", m.tree, entries...)
	if m.cursor != n || screenRow(m) != row {
		t.Errorf("cursor on %q at screen row %d; want %q at %d", cursorName(m), screenRow(m), n.entry.Name, row)
	}
}

func TestRefreshMovesCursorFromRemovedEntry(t *testing.T) {
	t.Parallel()
	d, a, b, c := scan.Entry{Name: "d", IsDir: true}, scan.Entry{Name: "a"}, scan.Entry{Name: "b"}, scan.Entry{Name: "c"}
	setUp := func() Model {
		m := loaded(t, width, 12, d, a, b, c)
		return expandWith(m, "d", []scan.Entry{{Name: "x"}, {Name: "y"}}, []scan.Details{{}, {}})
	}
	at := func(m Model, name string) Model {
		for _, r := range m.list {
			if r.node != nil && r.node.entry.Name == name {
				m.cursor = r.node
			}
		}
		return m
	}

	m := at(setUp(), "b")
	m = refreshedWith(m, "R", m.tree, d, a, c)
	if cursorName(m) != "c" {
		t.Errorf("b removed: cursor on %q; want c, which took its place", cursorName(m))
	}
	m = refreshedWith(m, "R", m.tree, d, a)
	if cursorName(m) != "a" {
		t.Errorf("c, the last, removed: cursor on %q; want a, the one before it", cursorName(m))
	}

	m = at(setUp(), "y")
	m, _ = send(m, key("r"))
	m, _ = send(m, relisted(child(m.tree, "d")))
	if cursorName(m) != "d" {
		t.Errorf("d emptied: cursor on %q; want d", cursorName(m))
	}

	m = at(setUp(), "x")
	m = refreshedWith(m, "R", m.tree, a, b, c)
	if cursorName(m) != "a" {
		t.Errorf("d, holding the cursor, removed: cursor on %q; want a, which took d's place", cursorName(m))
	}
}

func TestRefreshMissingFolder(t *testing.T) {
	t.Parallel()
	path := refreshFixture(t)
	m := expanded(t, path, "a", "b")
	remove(t, path, "a/b")
	m, _ = pressed(t, m, "b", "r")
	if got := names(m); !slices.ContainsFunc(got, func(s string) bool { return strings.Contains(s, "(cannot read:") }) {
		t.Errorf("rows = %v; want b's reason", got)
	}
	if got := sizeCellOf(t, m, "b/"); got != "0 B" {
		t.Errorf("b = %q; want 0 B", got)
	}
	if got := m.sizes[filepath.Join(path, "a")]; got != (scan.Size{Bytes: 1024}) {
		t.Errorf("a = %+v; want 1024 bytes, complete", got)
	}
}

func TestRefreshUnreadableFolder(t *testing.T) {
	t.Parallel()
	if runtime.GOOS == "windows" || os.Geteuid() == 0 {
		t.Skip("permissions don't stop reading here")
	}
	path := refreshFixture(t)
	m := expanded(t, path, "a", "b")
	b := filepath.Join(path, "a/b")
	if err := os.Chmod(b, 0); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(b, 0o755) })
	m, _ = pressed(t, m, "b", "r")
	if got := names(m); !slices.ContainsFunc(got, func(s string) bool { return strings.Contains(s, "(cannot read: permiss") }) {
		t.Errorf("rows = %v; want b's reason", got)
	}
	if got := sizeCellOf(t, m, "b/"); got != "≥0 B" {
		t.Errorf("b = %q; want ≥0 B", got)
	}
	if got := sizeCellOf(t, m, "a/"); got != "≥1.0 KiB" {
		t.Errorf("a = %q; want ≥1.0 KiB", got)
	}
}

func TestRefreshMissingRoot(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "root")
	write(t, path, "f", 10)
	m := open(t, path, width, 20)
	remove(t, path, "")
	m, cmd := send(m, key("R"))
	m, msgs := drain(m, cmd)
	if slices.ContainsFunc(msgs, func(msg tea.Msg) bool { _, ok := msg.(tea.QuitMsg); return ok }) || m.Err() != nil {
		t.Fatal("root gone after startup quit; want the UI kept running")
	}
	lines := viewLines(m)
	if !strings.HasPrefix(strings.TrimSpace(lines[headerLines+1]), "(cannot read:") || !strings.HasSuffix(lines[0], " — 0 B") {
		t.Errorf("view =\n%s\nwant the reason in place of the entries, total 0 B", strings.Join(lines, "\n"))
	}
	write(t, path, "g", 20)
	m, cmd = send(m, key("R"))
	m, _ = drain(m, cmd)
	if got := names(m); !slices.Equal(got, []string{"  g"}) || !strings.HasSuffix(viewLines(m)[0], " — 20 B") {
		t.Errorf("after the root came back: rows %v, path line %q; want g, 20 B", got, viewLines(m)[0])
	}
}

func TestRefreshCountsHardLinksOnce(t *testing.T) {
	t.Parallel()
	path := refreshFixture(t)
	if err := os.Link(filepath.Join(path, "a/f"), filepath.Join(path, "c/f-link")); err != nil {
		t.Skipf("cannot create hard links here: %v", err)
	}
	m := open(t, path, width, 20)
	for _, name := range []string{"a", "c", "a"} {
		m, _ = pressed(t, m, name, "r")
		assertFresh(t, m, path)
	}

	m, cmd := listedOnly(t, path, width, 20)
	m, cmd2 := send(m, key("r"))
	m, _ = drain(m, tea.Batch(cmd, cmd2))
	assertFresh(t, m, path)
}

func TestRefreshLeavesCollapsedFoldersUnlisted(t *testing.T) {
	t.Parallel()
	path := refreshFixture(t)
	m := expanded(t, path, "a", "b")
	m = press(moveCursor(t, m, "b"), "left")
	write(t, path, "a/b/g", 4096)
	write(t, path, "a/b/new", 1)
	m, msgs := pressed(t, m, "a", "r")
	if got := listedPaths(path, msgs); !slices.Equal(got, []string{"a"}) {
		t.Errorf("listed %v; want only a, b being collapsed", got)
	}
	if got := m.sizes[filepath.Join(path, "a/b")]; got.Bytes != 4097 {
		t.Errorf("b = %+v; want 4097 bytes, counted again", got)
	}
	m, msgs = pressed(t, m, "b", "right")
	if got := listedPaths(path, msgs); !slices.Equal(got, []string{"a/b"}) {
		t.Errorf("expanding b listed %v; want b, being out of date", got)
	}
	assertFresh(t, m, path, "a", "b")
}

// refreshing returns a model of refreshFixture with a expanded, its folder
// at path, and the refresh of a started, with the command doing its work not
// yet run.
func refreshing(t *testing.T) (Model, string, tea.Cmd) {
	t.Helper()
	path := refreshFixture(t)
	m := expanded(t, path, "a")
	m, cmd := send(moveCursor(t, m, "a"), key("r"))
	return m, path, cmd
}

func TestRefreshShowsOldValues(t *testing.T) {
	t.Parallel()
	m, path, _ := refreshing(t)
	m, _ = send(m, progress(nil, scan.Running{Path: path, Bytes: 1}, scan.Running{Path: filepath.Join(path, "a"), Bytes: 1}))
	s := m.spinner()
	for name, want := range map[string]string{"a/" + s: "3.0 KiB" + s, "b/": "2.0 KiB" + s, "c/": "7 B", "z.txt": "5 B"} {
		if got := sizeCellOf(t, m, name); got != want {
			t.Errorf("%s = %q; want %q", name, got, want)
		}
	}
	if got := viewLines(m)[0]; !strings.HasSuffix(got, " — 3.0 KiB"+s) {
		t.Errorf("path line = %q; want the old total with the indicator", got)
	}
	if got, want := footerLine(m), "hidden: off · counting: 12,345 items "+s; !strings.HasPrefix(got, want) {
		t.Errorf("footer = %q; want it to start with %q", got, want)
	}
	if !m.busy() {
		t.Error("not busy while refreshing; want the indicator moving")
	}
}

func TestInputWhileRefreshing(t *testing.T) {
	t.Parallel()
	m, _, _ := refreshing(t)
	start := m.cursor
	for _, k := range []string{"down", "up", ".", ">", "2", "c", "esc", "?", "left"} {
		m, _ = send(m, key(k))
	}
	if m.cursor.expanded {
		t.Error("left didn't collapse a")
	}
	if m, _ = send(m, key("right")); !m.cursor.expanded {
		t.Error("right didn't expand a")
	}
	if m.cursor != start || !m.helpOpen || !m.showHidden || len(m.sort) != 1 {
		t.Errorf("keys while refreshing: cursor %q, help %v, hidden %v, sort %v; want each to take effect",
			cursorName(m), m.helpOpen, m.showHidden, m.sort)
	}
	if _, cmd := send(m, key("q")); !isQuit(cmd) {
		t.Error("q while refreshing didn't quit at once")
	}
}

func TestEscStopsRefresh(t *testing.T) {
	t.Parallel()
	m, path, _ := refreshing(t)
	b := filepath.Join(path, "a/b")
	m, _ = send(m, key("esc"))
	if m.counting != stopping {
		t.Fatalf("esc while refreshing: state %v; want stopping", m.counting)
	}
	m, _ = send(m, progressMsg{progress: scan.Progress{Done: map[string]scan.Size{b: {Bytes: 2048}}}, final: true, stopped: true})
	s := m.spinner()
	for name, want := range map[string]string{"a/" + s: "≥3.0 KiB", "b/": "2.0 KiB"} {
		if got := sizeCellOf(t, m, name); got != want {
			t.Errorf("stopped: %s = %q; want %q", name, got, want)
		}
	}
	if got := footerLine(m); !strings.HasPrefix(got, "hidden: off · counting stopped") {
		t.Errorf("stopped footer = %q", got)
	}
	m, cmd := send(m, key("esc"))
	m, msgs := drain(m, cmd)
	if slices.Contains(countedPaths(path, msgs), "a/b") {
		t.Error("resuming counted b again; want only unfinished folders counted")
	}
	if got := sizeCellOf(t, m, "a/"+s); got != "3.0 KiB" || m.counting != counted {
		t.Errorf("after resuming, a = %q, state %v; want 3.0 KiB, counted", got, m.counting)
	}

	m, path, cmd = refreshing(t)
	m, _ = send(m, key("esc"))
	m, _ = drain(m, cmd)
	m, cmd = send(m, key("esc"))
	m, _ = drain(m, cmd)
	assertFresh(t, m, path, "a")
}

func TestRefreshWhileCountingStopped(t *testing.T) {
	t.Parallel()
	path := refreshFixture(t)
	stoppedCount := func() Model {
		m, cmd := listedOnly(t, path, width, 20)
		m, _ = send(m, key("esc"))
		m, _ = drain(m, cmd)
		return m
	}

	m, msgs := pressed(t, stoppedCount(), "a", "r")
	for _, p := range countedPaths(path, msgs) {
		if p != "a" && !strings.HasPrefix(p, "a/") {
			t.Errorf("counted %s; want only a counted", p)
		}
	}
	if got := sizeCellOf(t, m, "a/"); got != "3.0 KiB" {
		t.Errorf("a = %q; want 3.0 KiB", got)
	}
	if got := sizeCellOf(t, m, "c/"); got != unreportedCell {
		t.Errorf("c = %q; want %q, still stopped", got, unreportedCell)
	}
	if got := footerLine(m); !strings.HasPrefix(got, "hidden: off · counting stopped") {
		t.Errorf("footer = %q; want counting stopped again", got)
	}
	m, cmd := send(m, key("esc"))
	m, _ = drain(m, cmd)
	assertFresh(t, m, path)

	m, cmd = send(moveCursor(t, stoppedCount(), "a"), key("r"))
	m, _ = send(m, key("esc"))
	m, _ = drain(m, cmd)
	if m.counting != stopped {
		t.Errorf("esc during the refresh: state %v; want stopped", m.counting)
	}
	m, cmd = send(m, key("esc"))
	m, _ = drain(m, cmd)
	assertFresh(t, m, path)

	m, _ = pressed(t, stoppedCount(), "a", "R")
	assertFresh(t, m, path)
}

func TestRefreshReplacesRefresh(t *testing.T) {
	t.Parallel()
	for _, tt := range []struct{ name, first, second, secondKey string }{
		{"same folder", "a", "a", "r"},
		{"folder inside", "a", "b", "r"},
		{"folder containing", "b", "a", "r"},
		{"everything", "a", "a", "R"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			path := refreshFixture(t)
			m := expanded(t, path, "a")
			write(t, path, "a/b/g", 4096)
			write(t, path, "a/f", 10)
			m, cmd := send(moveCursor(t, m, tt.first), key("r"))
			m, cmd2 := send(moveCursor(t, m, tt.second), key(tt.secondKey))
			m, msgs := drain(m, tea.Batch(cmd, cmd2))
			if stoppedRuns(msgs) != 1 {
				t.Errorf("%d runs cancelled; want the first", stoppedRuns(msgs))
			}
			assertFresh(t, m, path, "a")
		})
	}
}

func TestUnrelatedRefreshesBothRun(t *testing.T) {
	t.Parallel()
	path := refreshFixture(t)
	m := open(t, path, width, 20)
	write(t, path, "a/f", 10)
	write(t, path, "c/k", 70)
	m, cmd := send(moveCursor(t, m, "a"), key("r"))
	m, cmd2 := send(moveCursor(t, m, "c"), key("r"))
	m, msgs := drain(m, tea.Batch(cmd, cmd2))
	if stoppedRuns(msgs) != 0 {
		t.Errorf("%d runs cancelled; want none", stoppedRuns(msgs))
	}
	assertFresh(t, m, path)
}

func TestRefreshDuringFirstCount(t *testing.T) {
	t.Parallel()
	path := refreshFixture(t)
	m, cmd := listedOnly(t, path, width, 20)
	m, cmd2 := send(m, key("r"))
	m, _ = drain(m, tea.Batch(cmd, cmd2))
	assertFresh(t, m, path)
}

func TestRefreshInColumnMode(t *testing.T) {
	t.Parallel()
	m := pressAll(open(t, refreshFixture(t), width, 20), "c", "left", "-")
	before := maps.Clone(m.widths)
	if m, cmd := send(m, key("R")); cmd != nil || !m.columnMode || !maps.Equal(m.widths, before) || m.tree.relisting {
		t.Error("R in column mode did something; want nothing")
	}
	if m, cmd := send(m, key("r")); cmd != nil || m.widths != nil || m.tree.relisting {
		t.Error("r in column mode didn't just restore defaults")
	}
}

func TestRefreshIsReadOnly(t *testing.T) {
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
	m := expanded(t, path, "a")
	m, _ = pressed(t, m, "a", "r")
	_, _ = pressed(t, m, "a", "R")
	for _, p := range paths {
		info, err := os.Stat(p)
		if err != nil {
			t.Fatal(err)
		}
		if !info.ModTime().Equal(old) {
			t.Errorf("%s modified at %v after refreshing; want %v", p, info.ModTime(), old)
		}
	}
}

// largeTreeWithFolder returns a model listing 100,000 files and an expanded
// folder dir of 10 files, with every size counted and detail read.
func largeTreeWithFolder() (Model, *node) {
	m := New(root, nil)
	entries := []scan.Entry{{Name: "dir", IsDir: true}}
	for i := range 100_000 {
		entries = append(entries, scan.Entry{Name: fmt.Sprintf("file%06d", i)})
	}
	m, _ = send(m, tea.WindowSizeMsg{Width: sortWidth, Height: 40}, listed(m, false, entries...),
		looked(m, make([]scan.Details, len(entries))...), finished(m))
	dir := child(m.tree, "dir")
	m = expandWith(m, "dir", numbered(10), make([]scan.Details, 10))
	return m, dir
}

func TestRefreshSmallFolderInLargeTree(t *testing.T) {
	t.Parallel()
	m, dir := largeTreeWithFolder()
	m, _ = send(m, key("r"))
	if !dir.relisting || m.tree.relisting || m.run == nil || m.run.path != dir.path {
		t.Errorf("r on dir: dir relisting %v, root relisting %v; want only dir reread and counted", dir.relisting, m.tree.relisting)
	}
}

// BenchmarkRefreshSmallFolderLargeTree measures refreshing a folder of 10
// entries beside 100,000 others, up to its new contents and size showing.
func BenchmarkRefreshSmallFolderLargeTree(b *testing.B) {
	m, dir := largeTreeWithFolder()
	for b.Loop() {
		m, _ = send(m, key("r"))
		m, _ = send(m, relisted(dir, numbered(10)...),
			detailsMsg{folder: dir, gen: dir.gen, details: make([]scan.Details, 10)},
			progressMsg{progress: scan.Progress{Done: map[string]scan.Size{dir.path: {}}}, final: true})
	}
}
