package tui

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/colorprofile"
)

// hiddenFixture creates this tree in a temporary folder and returns its path:
//
//	.cache/.deep/
//	.cache/.inner
//	.cache/inner.txt
//	.env
//	hidden-only/.x
//	proj/.git/.keep
//	proj/.git/HEAD
//	proj/.tool
//	proj/main.go
//	void/
//	zeta.txt
func hiddenFixture(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	for _, d := range []string{".cache/.deep", "hidden-only", "proj/.git", "void"} {
		if err := os.MkdirAll(filepath.Join(root, d), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	for _, f := range []string{".cache/.inner", ".cache/inner.txt", ".env", "hidden-only/.x", "proj/.git/.keep", "proj/.git/HEAD", "proj/.tool", "proj/main.go", "zeta.txt"} {
		if err := os.WriteFile(filepath.Join(root, f), nil, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return root
}

var notHidden = []string{"▸ hidden-only/", "▸ proj/", "▸ void/", "  zeta.txt"}

// footerLine returns m's footer without styling.
func footerLine(m Model) string {
	lines := viewLines(m)
	return lines[len(lines)-1]
}

// rightClick returns a right click at x, y.
func rightClick(x, y int) tea.MouseClickMsg {
	return tea.MouseClickMsg{X: x, Y: y, Button: tea.MouseRight}
}

// walk calls f for n and every node beneath it, collapsed or not.
func walk(n *node, f func(*node)) {
	f(n)
	for _, child := range n.children {
		walk(child, f)
	}
}

func TestHiddenNotShownAtStart(t *testing.T) {
	t.Parallel()
	m := open(t, hiddenFixture(t), width, 20)
	assertNames(t, m, notHidden...)
}

func TestDotShowsHiddenEverywhere(t *testing.T) {
	t.Parallel()
	m := press(moveCursor(t, open(t, hiddenFixture(t), 100, 20), "proj"), "right")
	m = press(m, ".")
	assertNames(t, m, "▸ .cache/", "▸ hidden-only/", "▾ proj/", "  ▸ .git/", "    .tool", "    main.go", "▸ void/", "  .env", "  zeta.txt")
	if line := viewLines(m)[headerLines+7]; !strings.Contains(line, "0 B") {
		t.Errorf(".env row %q lacks its details", line)
	}
	m = press(m, ".")
	assertNames(t, m, "▸ hidden-only/", "▾ proj/", "    main.go", "▸ void/", "  zeta.txt")
}

func TestToggleReadsNothing(t *testing.T) {
	t.Parallel()
	path := hiddenFixture(t)
	for _, msg := range []tea.Msg{key("."), key(">"), leftClick(0, 19), rightClick(0, 19)} {
		m := moveCursor(t, open(t, path, width, 20), "proj")
		next, cmd := send(m, msg)
		if cmd != nil {
			t.Errorf("%v returned a command; want none", msg)
		}
		if slices.ContainsFunc(names(next), func(n string) bool { return strings.Contains(n, "Loading") }) {
			t.Errorf("%v shows Loading: %v", msg, names(next))
		}
		if slices.Equal(names(next), names(m)) && next.showHidden == m.showHidden {
			t.Errorf("%v changed nothing", msg)
		}
	}
}

func TestToggleWhileLoading(t *testing.T) {
	t.Parallel()
	m, read := send(moveCursor(t, open(t, hiddenFixture(t), width, 20), "proj"), key("right"))
	m = press(m, ".")
	m, _ = drain(m, read)
	if got := names(m)[3]; got != "  ▸ .git/" {
		t.Errorf("row after loading = %q; want .git, shown under the setting at load time", got)
	}
}

func TestExpandWhileShown(t *testing.T) {
	t.Parallel()
	m := press(press(press(open(t, hiddenFixture(t), width, 20), "."), "home"), "down")
	m = press(m, "right")
	if got, want := names(m)[:4], []string{"▾ .cache/", "  ▸ .deep/", "    .inner", "    inner.txt"}; !slices.Equal(got, want) {
		t.Errorf("names = %q; want %q", got, want)
	}
}

func TestGreaterTogglesSubtree(t *testing.T) {
	t.Parallel()
	m := press(press(moveCursor(t, open(t, hiddenFixture(t), width, 20), "proj"), "right"), ">")
	assertNames(t, m, "▸ hidden-only/", "▾ proj/ •", "  ▸ .git/", "    .tool", "    main.go", "▸ void/", "  zeta.txt")
	m = press(moveCursor(t, m, ".git"), "right")
	if got, want := names(m)[3:5], []string{"      .keep", "      HEAD"}; !slices.Equal(got, want) {
		t.Errorf("inside .git: %q; want %q, following proj", got, want)
	}
	m = press(moveCursor(t, m, "hidden-only"), "right")
	if got := names(m)[1]; got != "    (nothing to show)" {
		t.Errorf("sibling folder shows %q; want its hidden entries still hidden", got)
	}
}

func TestGreaterOnFileTargetsParent(t *testing.T) {
	t.Parallel()
	path := hiddenFixture(t)
	m := press(moveCursor(t, press(moveCursor(t, open(t, path, width, 20), "proj"), "right"), "main.go"), ">")
	if cursorName(m) != "main.go" || names(m)[1] != "▾ proj/ •" {
		t.Errorf("> on main.go: cursor %q, view %v; want proj toggled", cursorName(m), names(m))
	}

	m = press(moveCursor(t, open(t, path, width, 20), "zeta.txt"), ">")
	if names(m)[0] != "▸ .cache/" || !strings.HasSuffix(viewLines(m)[0], " •") {
		t.Errorf("> on a top-level file: path %q, view %v; want the root toggled", viewLines(m)[0], names(m))
	}

	m = press(open(t, t.TempDir(), width, 20), ">")
	if !strings.HasSuffix(viewLines(m)[0], " •") {
		t.Errorf("> with no entries: path %q; want the root toggled", viewLines(m)[0])
	}
}

func TestNestedOwnSettings(t *testing.T) {
	t.Parallel()
	m := press(press(moveCursor(t, open(t, hiddenFixture(t), width, 20), "proj"), "right"), ">")
	m = press(press(moveCursor(t, m, ".git"), "right"), ">")
	if got, want := names(m)[1:5], []string{"▾ proj/ •", "  ▾ .git/", "      HEAD", "    .tool"}; !slices.Equal(got, want) {
		t.Errorf("names = %q; want %q: .git hides its own, proj still shows", got, want)
	}
	if m.cursor.own != hide {
		t.Errorf(".git's own setting = %v; want hide", m.cursor.own)
	}
}

func TestGreaterClearsOwnWhenMatching(t *testing.T) {
	t.Parallel()
	m := press(press(moveCursor(t, open(t, hiddenFixture(t), width, 20), "proj"), ">"), ">")
	if m.cursor.own != inherit || names(m)[1] != "▸ proj/" {
		t.Errorf("> twice: own %v, row %q; want no own setting or symbol", m.cursor.own, names(m)[1])
	}
}

func TestDotClearsOwnSettings(t *testing.T) {
	t.Parallel()
	m := press(press(moveCursor(t, open(t, hiddenFixture(t), width, 20), "proj"), "right"), ">")
	m = press(press(press(moveCursor(t, m, ".git"), ">"), "up"), "left")
	m = press(m, ".")
	walk(m.tree, func(n *node) {
		if n.own != inherit {
			t.Errorf("%s keeps its own setting %v after .", n.path, n.own)
		}
	})
	if names(m)[2] != "▸ proj/" {
		t.Errorf("proj row = %q; want no symbol", names(m)[2])
	}
}

func TestGreaterOnCollapsedFolder(t *testing.T) {
	t.Parallel()
	m, cmd := send(moveCursor(t, open(t, hiddenFixture(t), width, 20), "proj"), key(">"))
	if cmd != nil || m.cursor.expanded || names(m)[1] != "▸ proj/ •" {
		t.Errorf("> on collapsed proj: command %v, view %v; want it marked, not expanded or read", cmd, names(m))
	}
	if m = press(m, "right"); names(m)[2] != "  ▸ .git/" {
		t.Errorf("expanding proj: %v; want its hidden entries shown", names(m))
	}
}

func TestOwnSettingSurvivesCollapse(t *testing.T) {
	t.Parallel()
	m := press(press(moveCursor(t, open(t, hiddenFixture(t), width, 20), "proj"), "right"), ">")
	m = press(press(m, "left"), "right")
	if got := names(m)[1:3]; !slices.Equal(got, []string{"▾ proj/ •", "  ▸ .git/"}) {
		t.Errorf("after collapse and expand: %q; want the setting kept", got)
	}
}

func TestIndicatorClicks(t *testing.T) {
	t.Parallel()
	path := hiddenFixture(t)
	if m, _ := send(open(t, path, width, 20), leftClick(3, 19)); !m.showHidden {
		t.Error("left click on the indicator did not show hidden entries everywhere")
	}
	if m, _ := send(moveCursor(t, open(t, path, width, 20), "proj"), rightClick(3, 19)); m.showHidden || m.cursor.own != show {
		t.Error("right click on the indicator did not toggle the selected folder")
	}
	m := open(t, path, width, 20)
	if next, _ := send(m, leftClick(len("hidden: off"), 19)); next.showHidden || !slices.Equal(names(next), names(m)) {
		t.Error("click beside the indicator toggled hidden entries")
	}
}

func TestIndicatorText(t *testing.T) {
	t.Parallel()
	for _, w := range []int{width, 25} {
		m := open(t, hiddenFixture(t), w, 20)
		if got := footerLine(m); !strings.HasPrefix(got, "hidden: off") {
			t.Errorf("width %d: footer %q; want hidden: off first", w, got)
		}
		if got := footerLine(press(m, ".")); !strings.HasPrefix(got, "hidden: on") {
			t.Errorf("width %d: footer %q after .; want hidden: on first", w, got)
		}
	}
}

func TestHiddenNamesFaint(t *testing.T) {
	t.Parallel()
	m := press(open(t, hiddenFixture(t), width, 20), ".")
	lines := rawLines(m)
	if want := collapsedMarker + folderStyle.Faint(true).Render(".cache/"); !strings.HasPrefix(lines[headerLines+1], want) {
		t.Errorf("hidden folder row = %q; want it to start with %q", lines[headerLines+1], want)
	}
	envRow := lines[headerLines+5]
	if want := noMarker + lipgloss.NewStyle().Faint(true).Render(".env"); !strings.HasPrefix(envRow, want) {
		t.Errorf("hidden file row = %q; want it to start with %q", envRow, want)
	}
	if strings.Count(envRow, "\x1b[") != 2 {
		t.Errorf("hidden file row %q styles more than its name", envRow)
	}

	var b strings.Builder
	w := &colorprofile.Writer{Forward: &b, Profile: colorprofile.ASCII}
	if _, err := w.WriteString(m.View().Content); err != nil {
		t.Fatal(err)
	}
	asciiRow := strings.Split(b.String(), "\n")[headerLines+5]
	if !slices.Contains(sgrParams(asciiRow), 2) {
		t.Errorf("hidden file row with NO_COLOR %q is not faint", asciiRow)
	}

	m = moveCursor(t, m, ".env")
	if line := rawLines(m)[headerLines+m.cursorIndex()]; !reversedThroughout(line) || !slices.Contains(sgrParams(line), 2) {
		t.Errorf("hidden cursor row %q is not reversed and faint", line)
	}
}

func TestOwnSettingSymbolKeptWhenTruncated(t *testing.T) {
	t.Parallel()
	path := t.TempDir()
	if err := os.Mkdir(filepath.Join(path, strings.Repeat("n", 40)), 0o755); err != nil {
		t.Fatal(err)
	}
	m := press(open(t, path, width, 10), ">")
	assertNames(t, m, "▸ "+strings.Repeat("n", 22)+"…/ •")
	m = press(m, ".")
	assertNames(t, m, "▸ "+strings.Repeat("n", 24)+"…/")
}

func TestToggleKeepsExpansion(t *testing.T) {
	t.Parallel()
	m := press(press(moveCursor(t, open(t, hiddenFixture(t), width, 20), "proj"), "right"), ".")
	m = press(press(moveCursor(t, m, ".git"), "right"), ".")
	m = press(m, ".")
	if got := names(m)[2:5]; !slices.Equal(got, []string{"▾ proj/", "  ▾ .git/", "      .keep"}) {
		t.Errorf("after hiding and showing: %q; want proj and .git still expanded", got)
	}
}

func TestToggleKeepsCursor(t *testing.T) {
	t.Parallel()
	m := moveCursor(t, open(t, hiddenFixture(t), width, 20), "zeta.txt")
	for range 2 {
		if m = press(m, "."); cursorName(m) != "zeta.txt" {
			t.Errorf("cursor on %q after .; want zeta.txt", cursorName(m))
		}
	}
}

func TestCursorLeavesHiddenEntry(t *testing.T) {
	t.Parallel()
	path := hiddenFixture(t)
	m := press(press(moveCursor(t, open(t, path, width, 20), "proj"), "right"), ".")
	m = press(press(moveCursor(t, m, ".git"), "right"), "down")
	if m = press(m, "."); cursorName(m) != "proj" {
		t.Errorf("hiding .git with the cursor inside: cursor on %q; want its visible ancestor proj", cursorName(m))
	}

	m = press(press(press(press(open(t, path, width, 20), "."), "home"), "down"), "right")
	m = press(moveCursor(t, m, "inner.txt"), ".")
	if cursorName(m) != "hidden-only" {
		t.Errorf("hiding .cache with the cursor inside: cursor on %q; want the next visible entry", cursorName(m))
	}

	m = press(moveCursor(t, press(open(t, path, width, 20), "."), ".env"), ".")
	if cursorName(m) != "zeta.txt" {
		t.Errorf("hiding .env under the cursor: cursor on %q; want zeta.txt below it", cursorName(m))
	}
}

func TestOnlyHiddenFolder(t *testing.T) {
	t.Parallel()
	m := press(moveCursor(t, open(t, hiddenFixture(t), width, 20), "hidden-only"), "right")
	m = press(moveCursor(t, m, "void"), "right")
	want := []string{"▾ hidden-only/", "    (nothing to show)", "▸ proj/", "▾ void/", "    (nothing to show)"}
	if got := names(m)[:5]; !slices.Equal(got, want) {
		t.Errorf("names = %q; want %q", got, want)
	}
	m = press(m, ".")
	want = []string{"▸ .cache/", "▾ hidden-only/", "    .x", "▸ proj/", "▾ void/", "    (nothing to show)"}
	if got := names(m)[:6]; !slices.Equal(got, want) {
		t.Errorf("names with hidden shown = %q; want %q", got, want)
	}
}

func TestToggleKeepsScrollInBounds(t *testing.T) {
	t.Parallel()
	path := hiddenFixture(t)
	if err := os.WriteFile(filepath.Join(path, "."+strings.Repeat("l", 60)), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	m := press(open(t, path, width, 20), ".")
	for range 10 {
		m = press(m, "shift+right")
	}
	if m.nameScroll == 0 {
		t.Fatal("long hidden name didn't scroll")
	}
	if m = press(m, "."); m.nameScroll != 0 {
		t.Errorf("after hiding the long name, scrolled %d; want 0", m.nameScroll)
	}

	m = press(press(open(t, path, width, 6), "."), "end")
	m = press(press(m, "up"), "up")
	m = press(m, ".")
	if i := m.cursorIndex(); i < m.offset || i >= m.offset+m.rows() || m.offset > max(0, len(m.list)-m.rows()) {
		t.Errorf("after hiding: cursor %d, offset %d of %d rows; want the cursor visible and the view in bounds", i, m.offset, len(m.list))
	}
}

func TestHiddenRootListed(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), ".secret")
	if err := os.Mkdir(path, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(path, "a.txt"), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	m := open(t, path, width, 10)
	assertNames(t, m, "  a.txt")
	assertNames(t, press(m, "."), "  a.txt")
}

func TestHelpShowsHiddenKeys(t *testing.T) {
	t.Parallel()
	help := helpPanel(press(open(t, hiddenFixture(t), 100, 40), "?"))
	if !strings.Contains(help, ".  show/hide everywhere") || !strings.Contains(help, ">  show/hide in folder") {
		t.Errorf("help panel lacks the . and > keys:\n%s", help)
	}
}
