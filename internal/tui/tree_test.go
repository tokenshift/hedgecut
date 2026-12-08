package tui

import (
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"unicode/utf8"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"gitlab.com/tokenshift/hedgecut/internal/scan"
)

// fixture creates this tree in a temporary folder and returns its path, and
// whether the link could be made here:
//
//	alpha/beta/deep.txt
//	alpha/.hidden
//	alpha/Zed.txt
//	empty/
//	hidden-only/.x
//	link -> alpha
//	top.txt
func fixture(t *testing.T) (string, bool) {
	t.Helper()
	root := t.TempDir()
	for _, d := range []string{"alpha/beta", "empty", "hidden-only"} {
		if err := os.MkdirAll(filepath.Join(root, d), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	for _, f := range []string{"alpha/beta/deep.txt", "alpha/.hidden", "alpha/Zed.txt", "hidden-only/.x", "top.txt"} {
		if err := os.WriteFile(filepath.Join(root, f), nil, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	hasLink := os.Symlink(filepath.Join(root, "alpha"), filepath.Join(root, "link")) == nil
	return root, hasLink
}

// open returns a model at width×height that has listed the folder at path
// and looked up its entries' details.
func open(t *testing.T, path string, width, height int) Model {
	t.Helper()
	dir, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	m, _ := send(New(path, dir), tea.WindowSizeMsg{Width: width, Height: height})
	m, _ = drain(m, m.Init())
	return m
}

// drain runs cmd and feeds its message back into m, repeating with each
// resulting command until there is none, and returns m and the messages.
// As in Bubble Tea, commands run concurrently, batches are split up, and
// messages are fed to m one at a time.
func drain(m Model, cmd tea.Cmd) (Model, []tea.Msg) {
	var msgs []tea.Msg
	results := make(chan tea.Msg)
	running := 0
	run := func(cmd tea.Cmd) {
		if cmd != nil {
			running++
			go func() { results <- cmd() }()
		}
	}
	run(cmd)
	for running > 0 {
		msg := <-results
		running--
		if batch, ok := msg.(tea.BatchMsg); ok {
			for _, cmd := range batch {
				run(cmd)
			}
			continue
		}
		if msg == nil {
			continue
		}
		msgs = append(msgs, msg)
		m, cmd = send(m, msg)
		run(cmd)
	}
	return m, msgs
}

// press sends key k to m and runs any reads it starts to completion.
func press(m Model, k string) Model {
	m, cmd := send(m, key(k))
	m, _ = drain(m, cmd)
	return m
}

// names returns the Name cells of the rows on screen, without trailing
// spaces, stopping at the first blank row. The .. row, which root_test.go
// checks, is left out.
func names(m Model) []string {
	lines := viewLines(m)
	start := headerLines
	if m.offset == 0 && len(m.list) > 0 && m.list[0].node == m.up {
		start++
	}
	var cells []string
	for _, line := range lines[start : len(lines)-1] {
		cell := strings.TrimRight(strings.SplitN(line, " │ ", 2)[0], " ")
		if cell == "" {
			break
		}
		cells = append(cells, cell)
	}
	return cells
}

// cursorName returns the name of the entry under the cursor.
func cursorName(m Model) string {
	if m.cursor == nil {
		return ""
	}
	return m.cursor.entry.Name
}

// moveCursor moves m's cursor down to the entry named name.
func moveCursor(t *testing.T, m Model, name string) Model {
	t.Helper()
	m = press(m, "home")
	for range m.list {
		if cursorName(m) == name {
			return m
		}
		m = press(m, "down")
	}
	t.Fatalf("no entry %q in %v", name, names(m))
	return m
}

func assertNames(t *testing.T, m Model, want ...string) {
	t.Helper()
	if got := names(m); !slices.Equal(got, want) {
		t.Errorf("names =\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

// topLevel returns the root's rows as they appear collapsed, with or
// without the link.
func topLevel(hasLink bool) []string {
	rows := []string{"▸ alpha/", "▸ empty/", "▸ hidden-only/"}
	if hasLink {
		rows = append(rows, "  link")
	}
	return append(rows, "  top.txt")
}

func TestCursorStartsOnFirstEntry(t *testing.T) {
	t.Parallel()
	if m := loaded(t, width, 8, numbered(3)...); m.cursor != m.tree.children[0] {
		t.Errorf("cursor on %q; want the first entry", cursorName(m))
	}
	if m := loaded(t, width, 8); m.cursor != nil {
		t.Errorf("cursor on %q in an empty folder; want none", cursorName(m))
	}
}

// reversedThroughout reports whether every character of line is drawn in
// reverse video.
func reversedThroughout(line string) bool {
	reversed := false
	for len(line) > 0 {
		if loc := sgr.FindStringSubmatchIndex(line); loc != nil && loc[0] == 0 {
			params := strings.FieldsFunc(line[loc[2]:loc[3]], func(r rune) bool { return r == ';' })
			if len(params) == 0 {
				reversed = false
			}
			for _, p := range params {
				switch p {
				case "0", "27":
					reversed = false
				case "7":
					reversed = true
				}
			}
			line = line[loc[1]:]
			continue
		}
		if !reversed {
			return false
		}
		_, size := utf8.DecodeRuneInString(line)
		line = line[size:]
	}
	return true
}

func TestCursorRowIsReversed(t *testing.T) {
	t.Parallel()
	entries := []scan.Entry{{Name: "src", IsDir: true}, {Name: "main.go"}}
	details := []scan.Details{{Modified: modified}, {Size: 1, Modified: modified}}
	for _, w := range []int{width, 25} {
		m := detailed(t, w, 6, false, entries, details)
		for _, k := range []string{"home", "down"} {
			m, _ = send(m, key(k))
			line := rawLines(m)[headerLines+m.cursorIndex()]
			if !reversedThroughout(line) {
				t.Errorf("width %d: cursor row %q is not reversed throughout", w, line)
			}
			if got := ansi.StringWidth(line); got != w {
				t.Errorf("width %d: cursor row is %d cells; want the full width", w, got)
			}
			other := rawLines(m)[headerLines+1-m.cursorIndex()]
			if strings.Contains(other, "\x1b[7m") || strings.Contains(other, ";7m") {
				t.Errorf("width %d: row %q off the cursor is reversed", w, other)
			}
		}
	}
}

func TestResizeKeepsCursorVisible(t *testing.T) {
	t.Parallel()
	m := loaded(t, width, 12, numbered(50)...)
	for range 20 {
		m, _ = send(m, key("down"))
	}
	want := m.cursor
	for _, h := range []int{6, 5, 30, 12} {
		m, _ = send(m, tea.WindowSizeMsg{Width: width, Height: h})
		if i := m.cursorIndex(); m.cursor != want || i < m.offset || i >= m.offset+m.rows() {
			t.Errorf("height %d: cursor on %q at row %d, view %d+%d; want %q visible", h, cursorName(m), i, m.offset, m.rows(), want.entry.Name)
		}
	}
}

func TestMarkers(t *testing.T) {
	t.Parallel()
	path, hasLink := fixture(t)
	m := press(open(t, path, width, 20), "right")
	want := []string{"▾ alpha/", "  ▸ beta/", "    Zed.txt"}
	assertNames(t, m, append(want, topLevel(hasLink)[1:]...)...)
}

func TestExpandListsChildren(t *testing.T) {
	t.Parallel()
	path, _ := fixture(t)
	m := press(open(t, path, 100, 20), "right")
	lines := viewLines(m)
	for _, tt := range []struct {
		row  int
		want []string
	}{
		{1, []string{"  ▸ beta/", "Folder", "2"}},
		{2, []string{"    Zed.txt", "Document", "0 B", "2"}},
	} {
		line := lines[headerLines+1+tt.row]
		for _, w := range tt.want {
			if !strings.Contains(line, w) {
				t.Errorf("row %q lacks %q", line, w)
			}
		}
	}
	if slices.ContainsFunc(names(m), func(n string) bool { return strings.Contains(n, ".hidden") }) {
		t.Errorf("hidden entry listed: %v", names(m))
	}
}

func TestExpandFollowsSpec0002Rules(t *testing.T) {
	t.Parallel()
	if runtime.GOOS == "windows" {
		t.Skip("Windows doesn't allow control characters in names")
	}
	path := t.TempDir()
	for _, f := range []string{"sub/b.txt", "sub/A.txt", "sub/new\nline"} {
		if err := os.MkdirAll(filepath.Dir(filepath.Join(path, f)), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(path, f), nil, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Mkdir(filepath.Join(path, "sub", "z"), 0o755); err != nil {
		t.Fatal(err)
	}
	m := press(open(t, path, width, 10), "right")
	assertNames(t, m, "▾ sub/", "  ▸ z/", "    A.txt", "    b.txt", `    "new\nline"`)
}

func TestCollapseHidesDescendants(t *testing.T) {
	t.Parallel()
	path, hasLink := fixture(t)
	for _, k := range []string{"left", "enter"} {
		m := press(press(open(t, path, width, 20), "right"), k)
		assertNames(t, m, topLevel(hasLink)...)
		if cursorName(m) != "alpha" {
			t.Errorf("%s: cursor on %q; want alpha", k, cursorName(m))
		}
	}
}

func TestEnterExpands(t *testing.T) {
	t.Parallel()
	path, _ := fixture(t)
	if m := press(open(t, path, width, 20), "enter"); !slices.Contains(names(m), "  ▸ beta/") {
		t.Errorf("enter did not expand alpha: %v", names(m))
	}
}

func TestLeftMovesToParent(t *testing.T) {
	t.Parallel()
	path, _ := fixture(t)
	m := press(open(t, path, width, 20), "right")
	for _, name := range []string{"beta", "Zed.txt"} {
		if m = press(moveCursor(t, m, name), "left"); cursorName(m) != "alpha" {
			t.Errorf("left on %s: cursor on %q; want alpha", name, cursorName(m))
		}
	}
	// Top-level entries, including the collapsed alpha, have no parent to
	// move to, and the root can't be collapsed.
	m = press(m, "left")
	for _, name := range []string{"alpha", "top.txt"} {
		m = moveCursor(t, m, name)
		before := names(m)
		if m = press(m, "left"); cursorName(m) != name || !slices.Equal(names(m), before) {
			t.Errorf("left on top-level %s changed the view to %v, cursor %q", name, names(m), cursorName(m))
		}
	}
}

func TestRightMovesToFirstChild(t *testing.T) {
	t.Parallel()
	path, _ := fixture(t)
	if m := press(press(open(t, path, width, 20), "right"), "right"); cursorName(m) != "beta" {
		t.Errorf("right on expanded alpha: cursor on %q; want beta", cursorName(m))
	}
	m := press(press(moveCursor(t, open(t, path, width, 20), "empty"), "right"), "right")
	if cursorName(m) != "empty" {
		t.Errorf("right on expanded empty folder: cursor on %q; want it to stay", cursorName(m))
	}
}

func TestLinkIsNotExpandable(t *testing.T) {
	t.Parallel()
	path, hasLink := fixture(t)
	if !hasLink {
		t.Skip("cannot create symbolic links here")
	}
	m := moveCursor(t, open(t, path, width, 20), "link")
	for _, msg := range []tea.Msg{key("right"), key("enter"), tea.MouseClickMsg{X: 0, Y: headerLines + m.cursorIndex(), Button: tea.MouseLeft}} {
		if next, cmd := send(m, msg); cmd != nil || !slices.Equal(names(next), topLevel(true)) {
			t.Errorf("%v on a link returned %v, view %v; want nothing", msg, cmd, names(next))
		}
	}
}

func TestReexpandRestoresState(t *testing.T) {
	t.Parallel()
	path, hasLink := fixture(t)
	m := press(open(t, path, width, 20), "right")
	m = press(moveCursor(t, m, "beta"), "right")
	m = press(moveCursor(t, m, "alpha"), "left")
	next, cmd := send(m, key("right"))
	if cmd != nil {
		t.Error("expanding alpha again started a read; want the contents read before")
	}
	want := []string{"▾ alpha/", "  ▾ beta/", "      deep.txt", "    Zed.txt"}
	assertNames(t, next, append(want, topLevel(hasLink)[1:]...)...)
}

func TestNestedIndentation(t *testing.T) {
	t.Parallel()
	path, _ := fixture(t)
	m := press(open(t, path, 100, 20), "right")
	m = press(moveCursor(t, m, "beta"), "right")
	got := names(m)[:4]
	want := []string{"▾ alpha/", "  ▾ beta/", "      deep.txt", "    Zed.txt"}
	if !slices.Equal(got, want) {
		t.Errorf("names = %q; want %q", got, want)
	}
	for _, w := range []int{100, 60, 25} {
		m, _ = send(m, tea.WindowSizeMsg{Width: w, Height: 20})
		assertBorders(t, "nested", m)
	}
}

func TestExpandShowsLoading(t *testing.T) {
	t.Parallel()
	path, _ := fixture(t)
	m, cmd := send(open(t, path, width, 20), key("right"))
	if cmd == nil {
		t.Fatal("expanding alpha started no read")
	}
	if got := names(m)[:3]; !slices.Equal(got, []string{"▾ alpha/", "    Loading" + spinnerFrames[0], "▸ empty/"}) {
		t.Errorf("names while loading = %q", got)
	}
	m, _ = send(m, key("down"))
	if cursorName(m) != "empty" {
		t.Errorf("down from loading alpha: cursor on %q; want empty, past the placeholder", cursorName(m))
	}
	if _, cmd := send(m, key("right")); cmd == nil {
		t.Error("expanding another folder while alpha loads started no read")
	}
	if _, cmd := send(m, key("q")); !isQuit(cmd) {
		t.Error("q while a folder loads did not quit")
	}
}

func TestCollapseAbandonsLoad(t *testing.T) {
	t.Parallel()
	path, hasLink := fixture(t)
	m, first := send(open(t, path, width, 20), key("right"))
	alpha := m.cursor
	m, _ = send(m, key("left"))
	stale := first().(loadedMsg)
	if m, cmd := send(m, stale); cmd != nil || !slices.Equal(names(m), topLevel(hasLink)) {
		t.Errorf("abandoned read's result returned %v, view %v; want it ignored", cmd, names(m))
	}
	if _, cmd := send(m, detailsMsg{folder: alpha, gen: stale.gen}); cmd != nil {
		t.Error("abandoned read's details started another lookup")
	}
	m, second := send(m, key("right"))
	if second == nil {
		t.Fatal("expanding alpha again started no read")
	}
	m, _ = send(m, stale)
	if got := names(m)[1]; got != "    Loading"+spinnerFrames[0] {
		t.Errorf("after the stale result, row = %q; want still loading", got)
	}
	m, _ = drain(m, second)
	if got := names(m)[1]; got != "  ▸ beta/" {
		t.Errorf("after the new read, row = %q; want beta", got)
	}
}

func TestLoadsFinishOutOfOrder(t *testing.T) {
	t.Parallel()
	path, _ := fixture(t)
	m, readAlpha := send(open(t, path, width, 20), key("right"))
	m, readEmpty := send(moveCursor(t, m, "empty"), key("right"))
	m, _ = drain(m, readEmpty)
	m, _ = drain(m, readAlpha)
	want := []string{"▾ alpha/", "  ▸ beta/", "    Zed.txt", "▾ empty/", "    (nothing to show)"}
	if got := names(m)[:5]; !slices.Equal(got, want) {
		t.Errorf("names = %q; want %q", got, want)
	}
	if cursorName(m) != "empty" {
		t.Errorf("cursor on %q; want empty", cursorName(m))
	}
}

func TestExpandEmptyFolder(t *testing.T) {
	t.Parallel()
	path, _ := fixture(t)
	m := press(moveCursor(t, open(t, path, width, 20), "empty"), "right")
	m = press(moveCursor(t, m, "hidden-only"), "right")
	want := []string{"▾ empty/", "    (nothing to show)", "▾ hidden-only/", "    (nothing to show)"}
	if got := names(m)[1:5]; !slices.Equal(got, want) {
		t.Errorf("names = %q; want %q", got, want)
	}
}

func TestExpandUnreadableFolder(t *testing.T) {
	t.Parallel()
	path, _ := fixture(t)
	m := open(t, path, width, 20)
	if err := os.RemoveAll(filepath.Join(path, "alpha")); err != nil {
		t.Fatal(err)
	}
	m, cmd := send(m, key("right"))
	m, msgs := drain(m, cmd)
	if m.Err() != nil || slices.ContainsFunc(msgs, func(msg tea.Msg) bool { _, ok := msg.(tea.QuitMsg); return ok }) {
		t.Error("a folder that can't be read quit the program")
	}
	if got := names(m)[1]; !strings.HasPrefix(got, "    (cannot read: ") {
		t.Errorf("row under removed folder = %q; want the reason", got)
	}
	if got := names(m)[2]; got != "▸ empty/" {
		t.Errorf("row after the error = %q; want the rest of the tree", got)
	}

	if runtime.GOOS == "windows" || os.Geteuid() == 0 {
		return
	}
	locked := filepath.Join(path, "hidden-only")
	if err := os.Chmod(locked, 0); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(locked, 0o755) })
	m = press(moveCursor(t, m, "hidden-only"), "right")
	m, _ = send(m, tea.WindowSizeMsg{Width: 100, Height: 20})
	if got := names(m)[slices.Index(names(m), "▾ hidden-only/")+1]; got != "    (cannot read: permission denied)" {
		t.Errorf("row under locked folder = %q", got)
	}
}

func TestCursorStaysOnEntry(t *testing.T) {
	t.Parallel()
	path, _ := fixture(t)
	m, read := send(open(t, path, width, 20), key("right"))
	m, _ = send(m, key("end"))
	m, _ = drain(m, read)
	if cursorName(m) != "top.txt" {
		t.Errorf("after a load above it, cursor on %q; want top.txt", cursorName(m))
	}
	m = press(moveCursor(t, m, "alpha"), "left")
	if cursorName(m) != "alpha" {
		t.Errorf("after collapsing, cursor on %q; want alpha", cursorName(m))
	}
}

func TestOnlyExpandedFoldersAreRead(t *testing.T) {
	t.Parallel()
	path, _ := fixture(t)
	dir, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	m, _ := send(New(path, dir), tea.WindowSizeMsg{Width: width, Height: 20})
	m, msgs := drain(m, m.Init())
	m, cmd := send(m, key("right"))
	_, more := drain(m, cmd)
	read := map[string]bool{}
	for _, msg := range append(msgs, more...) {
		switch msg := msg.(type) {
		case loadedMsg:
			read[msg.folder.path] = true
		case detailsMsg:
			read[msg.folder.path] = true
		}
	}
	if want := map[string]bool{path: true, filepath.Join(path, "alpha"): true}; len(read) != len(want) || !read[path] || !read[filepath.Join(path, "alpha")] {
		t.Errorf("folders read = %v; want only %v", read, want)
	}
}
