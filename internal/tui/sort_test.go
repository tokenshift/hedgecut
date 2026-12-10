package tui

import (
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/tokenshift/hedgecut/internal/scan"
)

// sortWidth fits every column, numbered 1 Name, 2 Type, 3 Size, 4 Created,
// 5 Modified.
const sortWidth = 100

func at(year int) time.Time {
	return time.Date(year, 1, 1, 0, 0, 0, 0, time.Local)
}

// sortable returns a model at sortWidth×height listing, in default order:
//
//	Docs/   100 B   Folder
//	src/   5000 B   Folder
//	A.go   1024 B   Code      modified 2021
//	b.txt     9 B   Document  modified 2023
//	c.png   500 B   Image     modified 2020
//	d.txt     9 B   Document  modified 2022
//
// with every size counted and every detail read.
func sortable(t *testing.T, height int) Model {
	t.Helper()
	m := New(root, nil)
	m, _ = send(m, tea.WindowSizeMsg{Width: sortWidth, Height: height},
		listed(m, true,
			scan.Entry{Name: "Docs", IsDir: true}, scan.Entry{Name: "src", IsDir: true},
			scan.Entry{Name: "A.go"}, scan.Entry{Name: "b.txt"}, scan.Entry{Name: "c.png"}, scan.Entry{Name: "d.txt"}),
		looked(m,
			scan.Details{Modified: at(2024), Created: at(2019)}, scan.Details{Modified: at(2024), Created: at(2019)},
			scan.Details{Size: 1024, Modified: at(2021), Created: at(2019)}, scan.Details{Size: 9, Modified: at(2023), Created: at(2019)},
			scan.Details{Size: 500, Modified: at(2020), Created: at(2019)}, scan.Details{Size: 9, Modified: at(2022), Created: at(2019)}),
		progressMsg{progress: scan.Progress{Done: map[string]scan.Size{
			root: {Bytes: 6642}, inRoot("Docs"): {Bytes: 100}, inRoot("src"): {Bytes: 5000},
		}}, final: true})
	return m
}

var defaultOrder = []string{"Docs", "src", "A.go", "b.txt", "c.png", "d.txt"}

func inRoot(name string) string {
	return filepath.Join(root, name)
}

// order returns the paths, relative to root, of the listed entries in order.
func order(m Model) []string {
	var paths []string
	for _, r := range m.list {
		if r.node != nil && r.node != m.up {
			rel, _ := filepath.Rel(root, r.node.path)
			paths = append(paths, filepath.ToSlash(rel))
		}
	}
	return paths
}

func assertOrder(t *testing.T, m Model, want ...string) {
	t.Helper()
	if got := order(m); !slices.Equal(got, want) {
		t.Errorf("order = %v; want %v", got, want)
	}
}

func pressAll(m Model, keys ...string) Model {
	for _, k := range keys {
		m, _ = send(m, key(k))
	}
	return m
}

func headerLine(m Model) string {
	return viewLines(m)[1]
}

func child(folder *node, name string) *node {
	for _, c := range folder.children {
		if c.entry.Name == name {
			return c
		}
	}
	panic("no child " + name)
}

// expandWith expands the root's folder named name, as if it held entries
// with details.
func expandWith(m Model, name string, entries []scan.Entry, details []scan.Details) Model {
	folder := child(m.tree, name)
	m.cursor = folder
	m, _ = send(m, key("right"))
	m, _ = send(m, loadedMsg{folder: folder, gen: folder.gen, entries: entries})
	m, _ = send(m, detailsMsg{folder: folder, gen: folder.gen, details: details})
	return m
}

func TestDefaultOrderWithoutSort(t *testing.T) {
	t.Parallel()
	m := sortable(t, 12)
	assertOrder(t, m, defaultOrder...)
	if strings.ContainsAny(headerLine(m), "▲▼") {
		t.Errorf("header %q has a sort marker without a sort", headerLine(m))
	}
}

func TestRemovingLastSortRestoresDefault(t *testing.T) {
	t.Parallel()
	m := pressAll(sortable(t, 12), "3", "3", "3")
	assertOrder(t, m, defaultOrder...)
	if len(m.sort) != 0 {
		t.Errorf("sort = %v; want none", m.sort)
	}
}

func TestSortByTwoColumns(t *testing.T) {
	t.Parallel()
	m := pressAll(sortable(t, 12), "2", "3", "3")
	// Type ascending; within Folder, Size descending; b.txt and d.txt tie on
	// both and fall back to name order.
	assertOrder(t, m, "A.go", "b.txt", "d.txt", "src", "Docs", "c.png")
}

func TestSortAppliesInEveryFolder(t *testing.T) {
	t.Parallel()
	m := expandWith(sortable(t, 20), "src",
		[]scan.Entry{{Name: "y"}, {Name: "z"}},
		[]scan.Details{{Size: 1}, {Size: 100}})
	m = pressAll(m, "3", "3")
	assertOrder(t, m, "src", "src/z", "src/y", "A.go", "c.png", "Docs", "b.txt", "d.txt")

	m = expandWith(m, "Docs",
		[]scan.Entry{{Name: "p"}, {Name: "q"}},
		[]scan.Details{{Size: 1}, {Size: 2}})
	assertOrder(t, m, "src", "src/z", "src/y", "A.go", "c.png", "Docs", "Docs/q", "Docs/p", "b.txt", "d.txt")
}

func TestSortValueKinds(t *testing.T) {
	t.Parallel()
	m := sortable(t, 12)
	// Name ignores case: Docs among the lowercase names.
	assertOrder(t, pressAll(m, "1"), "A.go", "b.txt", "c.png", "d.txt", "Docs", "src")
	// Size compares bytes, not text ("9 B" > "1.0 KiB"), with folder totals.
	assertOrder(t, pressAll(m, "3"), "b.txt", "d.txt", "Docs", "c.png", "A.go", "src")
	assertOrder(t, pressAll(m, "5"), "c.png", "A.go", "d.txt", "b.txt", "Docs", "src")
}

func TestSortMixesFoldersAndFiles(t *testing.T) {
	t.Parallel()
	m := pressAll(sortable(t, 12), "3", "3")
	assertOrder(t, m, "src", "A.go", "c.png", "Docs", "b.txt", "d.txt")
}

func TestUnknownValuesSortLast(t *testing.T) {
	t.Parallel()
	m := New(root, nil)
	m, _ = send(m, tea.WindowSizeMsg{Width: sortWidth, Height: 12},
		listed(m, true,
			scan.Entry{Name: "mnt", IsDir: true}, scan.Entry{Name: "sub", IsDir: true},
			scan.Entry{Name: "big"}, scan.Entry{Name: "broken"}, scan.Entry{Name: "small"}, scan.Entry{Name: "waiting"}),
		looked(m,
			scan.Details{Created: at(2020)}, scan.Details{Created: at(2021)},
			scan.Details{Size: 900}, scan.Details{Err: fmt.Errorf("denied")}, scan.Details{Size: 1, Created: at(2022)}),
		progress(map[string]scan.Size{inRoot("mnt"): {Elsewhere: true}, inRoot("sub"): {Bytes: 50}}))

	assertOrder(t, pressAll(m, "3"), "small", "sub", "big", "mnt", "broken", "waiting")
	assertOrder(t, pressAll(m, "3", "3"), "big", "sub", "small", "mnt", "broken", "waiting")
	assertOrder(t, pressAll(m, "4"), "mnt", "sub", "small", "big", "broken", "waiting")
	assertOrder(t, pressAll(m, "4", "4"), "small", "sub", "mnt", "big", "broken", "waiting")
}

func TestRunningAndPartialSizesSort(t *testing.T) {
	t.Parallel()
	m := synthetic(t)
	m, _ = send(m, progress(map[string]scan.Size{inRoot("a"): {Bytes: 10, Unread: 1}}, scan.Running{Path: inRoot("b"), Bytes: 20}))
	m = pressAll(m, "2", "2")
	assertOrder(t, m, "b", "a")
	m, _ = send(m, progress(nil, scan.Running{Path: inRoot("b"), Bytes: 5}))
	assertOrder(t, m, "a", "b")
}

func TestResortsAsValuesArrive(t *testing.T) {
	t.Parallel()
	m := pressAll(sortable(t, 12), "3", "3")
	m, _ = send(m, key("R"), progress(map[string]scan.Size{inRoot("Docs"): {Bytes: 10000}}))
	assertOrder(t, m, "Docs", "src", "A.go", "c.png", "b.txt", "d.txt")

	m = New(root, nil)
	m, _ = send(m, tea.WindowSizeMsg{Width: sortWidth, Height: 12},
		listed(m, false, scan.Entry{Name: "a"}, scan.Entry{Name: "b"}))
	m = pressAll(m, "4")
	assertOrder(t, m, "a", "b")
	m, _ = send(m, looked(m, scan.Details{Modified: at(2024)}, scan.Details{Modified: at(2020)}))
	assertOrder(t, m, "b", "a")
}

// folders returns a model at width 60 (Name, Size, Modified), with 6 rows
// on screen, listing
// folders f00 to f29, each of size 10 times its number, sorted by Size
// descending.
func folders(t *testing.T) Model {
	t.Helper()
	m := New(root, nil)
	entries := make([]scan.Entry, 30)
	done := make(map[string]scan.Size)
	for i := range entries {
		entries[i] = scan.Entry{Name: fmt.Sprintf("f%02d", i), IsDir: true}
		done[inRoot(entries[i].Name)] = scan.Size{Bytes: int64(10 * i)}
	}
	m, _ = send(m, tea.WindowSizeMsg{Width: width, Height: 10}, listed(m, false, entries...), progress(done))
	return pressAll(m, "2", "2")
}

func screenRow(m Model) int {
	return m.cursorIndex() - m.offset
}

func TestCursorKeepsScreenRowOnResort(t *testing.T) {
	t.Parallel()
	m := pressAll(folders(t), "pgdown", "pgdown", "up", "up")
	name, row := cursorName(m), screenRow(m)
	if m.offset == 0 || row == 0 {
		t.Fatalf("setup: offset %d, row %d; want the cursor mid-screen in a scrolled list", m.offset, row)
	}
	// f29, at the top, becomes the smallest and moves to the bottom.
	m, _ = send(m, progress(map[string]scan.Size{inRoot("f29"): {Bytes: 0}}))
	if cursorName(m) != name || screenRow(m) != row {
		t.Errorf("cursor on %q at row %d; want %q at row %d", cursorName(m), screenRow(m), name, row)
	}
}

func TestCursorRowClampedAtEnds(t *testing.T) {
	t.Parallel()
	m := pressAll(folders(t), "home", "down")
	// The cursor's entry, f29 at the top, moves to the bottom.
	m, _ = send(m, progress(map[string]scan.Size{inRoot("f29"): {Bytes: 0}}))
	i := m.cursorIndex()
	if cursorName(m) != "f29" || i < m.offset || i >= m.offset+m.rows() {
		t.Errorf("cursor on %q at index %d, view %d+%d; want f29 visible", cursorName(m), i, m.offset, m.rows())
	}
}

func TestCursorKeepsScreenRowOnHiddenToggle(t *testing.T) {
	t.Parallel()
	entries := append([]scan.Entry{{Name: ".a", Hidden: true}, {Name: ".b", Hidden: true}}, numbered(20)...)
	m := loaded(t, width, 10, entries...)
	m = pressAll(m, "pgdown", "pgdown", "up")
	name, row := cursorName(m), screenRow(m)
	m = pressAll(m, ".")
	if cursorName(m) != name || screenRow(m) != row {
		t.Errorf("cursor on %q at row %d; want %q at row %d", cursorName(m), screenRow(m), name, row)
	}
}

func TestHiddenEntriesSorted(t *testing.T) {
	t.Parallel()
	m := New(root, nil)
	m, _ = send(m, tea.WindowSizeMsg{Width: sortWidth, Height: 12},
		listed(m, false, scan.Entry{Name: ".big", Hidden: true}, scan.Entry{Name: "a"}, scan.Entry{Name: "b"}),
		looked(m, scan.Details{Size: 900}, scan.Details{Size: 1}, scan.Details{Size: 2}))
	m = pressAll(m, "3", "3")
	header := headerLine(m)
	m = pressAll(m, ".")
	assertOrder(t, m, ".big", "b", "a")
	if headerLine(m) != header {
		t.Errorf("header %q changed to %q by showing hidden entries", header, headerLine(m))
	}
}

func TestChooseSortCycle(t *testing.T) {
	t.Parallel()
	m := pressAll(sortable(t, 12), "3", "2", "3")
	if h := headerLine(m); !strings.Contains(h, "Size ▼1") || !strings.Contains(h, "Type ▲2") {
		t.Errorf("header %q; want Size ▼1 and Type ▲2", h)
	}
	m = pressAll(m, "3")
	if h := headerLine(m); strings.Contains(h, "Size ▼") || !strings.Contains(h, "Type ▲ ") {
		t.Errorf("header %q; want only Type ▲, without a priority", h)
	}
}

func TestResetKey(t *testing.T) {
	t.Parallel()
	m := sortable(t, 12)
	header := headerLine(m)
	m = pressAll(m, "3", "2", "0")
	assertOrder(t, m, defaultOrder...)
	if headerLine(m) != header {
		t.Errorf("header after reset = %q; want %q", headerLine(m), header)
	}
}

func TestDigitKeysFollowVisibleColumns(t *testing.T) {
	t.Parallel()
	m := sortable(t, 12)
	m, _ = send(m, tea.WindowSizeMsg{Width: width, Height: 12})
	if got := pressAll(m, "2").sort; !slices.Equal(got, []sortKey{{title: "Size"}}) {
		t.Errorf("2 with Name, Size, Modified shown: sort = %v; want Size", got)
	}
	if got := pressAll(m, "4").sort; len(got) != 0 {
		t.Errorf("4 with three columns shown: sort = %v; want none", got)
	}
	if got := pressAll(sortable(t, 12), "5").sort; !slices.Equal(got, []sortKey{{title: "Modified"}}) {
		t.Errorf("5 with every column shown: sort = %v; want Modified", got)
	}
}

func TestHeaderClickSorts(t *testing.T) {
	t.Parallel()
	m := sortable(t, 12)
	header := headerLine(m)
	cell := func(s string) int {
		i := strings.Index(header, s)
		return len([]rune(header[:i]))
	}
	if got, _ := send(m, leftClick(cell("Size")+1, 1)); !slices.Equal(got.sort, []sortKey{{title: "Size"}}) {
		t.Errorf("click on Size: sort = %v; want Size", got.sort)
	}
	if got, _ := send(m, leftClick(cell("Name"), 1)); !slices.Equal(got.sort, []sortKey{{title: "Name"}}) {
		t.Errorf("click on Name: sort = %v; want Name", got.sort)
	}
	for _, x := range []int{cell("│"), sortWidth + 5} {
		if got, _ := send(m, leftClick(x, 1)); len(got.sort) != 0 {
			t.Errorf("click at %d: sort = %v; want none", x, got.sort)
		}
	}
}

func TestSortChangeKeepsExpansion(t *testing.T) {
	t.Parallel()
	m := expandWith(sortable(t, 20), "src", []scan.Entry{{Name: "y"}}, []scan.Details{{Size: 1}})
	m.cursor = child(m.tree, "A.go")
	m = pressAll(m, "3")
	if src := child(m.tree, "src"); !src.expanded || !slices.Contains(order(m), "src/y") {
		t.Errorf("src expanded %v, order %v; want src expanded with y shown", src.expanded, order(m))
	}
	if cursorName(m) != "A.go" {
		t.Errorf("cursor on %q; want A.go", cursorName(m))
	}
}

func TestRightMovesToFirstShownChild(t *testing.T) {
	t.Parallel()
	m := expandWith(sortable(t, 20), "src",
		[]scan.Entry{{Name: "y"}, {Name: "z"}},
		[]scan.Details{{Size: 100}, {Size: 1}})
	m = pressAll(m, "3")
	m.cursor = child(m.tree, "src")
	if m = pressAll(m, "right"); cursorName(m) != "z" {
		t.Errorf("right on src sorted by size: cursor on %q; want z", cursorName(m))
	}
}

func TestHeaderMarkersKeepLayout(t *testing.T) {
	t.Parallel()
	for _, w := range []int{sortWidth, width, 25} {
		m := sortable(t, 12)
		m, _ = send(m, tea.WindowSizeMsg{Width: w, Height: 12})
		before := viewLines(m)
		m = pressAll(m, "1", "1", "2", "3", "5")
		after := viewLines(m)
		for i := range before {
			if !slices.Equal(positions(before[i], '│'), positions(after[i], '│')) {
				t.Errorf("width %d, line %d: borders moved from %q to %q", w, i, before[i], after[i])
			}
		}
	}
}

func TestHeaderTitleKeepsMarker(t *testing.T) {
	t.Parallel()
	m := pressAll(sortable(t, 12), "5", "5")
	if got := m.headerTitle("Modified", 5); got != "Mo… ▼" {
		t.Errorf("headerTitle(Modified, 5) = %q; want %q", got, "Mo… ▼")
	}
}

func TestNameMarkerWhenScrolled(t *testing.T) {
	t.Parallel()
	m := pressAll(longNames(t), "shift+right", "1")
	if h := headerLine(m); !strings.HasPrefix(h, scrolledNameMarker+"Name ▲") {
		t.Errorf("header = %q; want it to start %q", h, scrolledNameMarker+"Name ▲")
	}
}

func TestSortOnHiddenColumnPersists(t *testing.T) {
	t.Parallel()
	m := pressAll(sortable(t, 12), "2")
	byType := order(m)
	m, _ = send(m, tea.WindowSizeMsg{Width: width, Height: 12})
	if strings.Contains(headerLine(m), "Type") {
		t.Fatalf("setup: Type shown at width %d", width)
	}
	assertOrder(t, m, byType...)
	if wide, _ := send(m, tea.WindowSizeMsg{Width: sortWidth, Height: 12}); !strings.Contains(headerLine(wide), "Type ▲") {
		t.Errorf("header back at full width = %q; want Type ▲", headerLine(wide))
	}
	if m = pressAll(m, "0"); len(m.sort) != 0 {
		t.Errorf("0 with Type hidden: sort = %v; want none", m.sort)
	}
}

func TestHelpShowsSortKeys(t *testing.T) {
	t.Parallel()
	help := helpPanel(pressAll(loaded(t, 200, 40), "?"))
	if !strings.Contains(help, "1–5  sort by column") || !strings.Contains(help, "0    default order") {
		t.Errorf("help panel lacks the sort keys:\n%s", help)
	}
}

func TestSortStartsNoWork(t *testing.T) {
	t.Parallel()
	m := sortable(t, 12)
	for _, msg := range []tea.Msg{key("1"), key("3"), key("0"), leftClick(sortWidth-3, 1)} {
		if _, cmd := send(m, msg); cmd != nil {
			if got := cmd(); got != nil {
				t.Errorf("%v returned a command producing %T; want none", msg, got)
			}
		}
	}
}

// largeTree returns a model listing 100,000 files with details, in an order
// unrelated to their sizes.
func largeTree() Model {
	m := New(root, nil)
	entries := make([]scan.Entry, 100_000)
	details := make([]scan.Details, len(entries))
	for i := range entries {
		entries[i] = scan.Entry{Name: fmt.Sprintf("file%06d", i)}
		details[i] = scan.Details{Size: int64(i * 7919 % 100_003)}
	}
	m, _ = send(m, tea.WindowSizeMsg{Width: sortWidth, Height: 40}, listed(m, false, entries...), looked(m, details...))
	return m
}

// BenchmarkResortLargeTree measures an update while sorted by size, which
// sorts again, as when counting reports progress.
func BenchmarkResortLargeTree(b *testing.B) {
	m := pressAll(largeTree(), "3")
	msg := progress(nil)
	for b.Loop() {
		m, _ = send(m, msg)
	}
}

// BenchmarkFirstSortLargeTree measures choosing a sort and resetting it.
func BenchmarkFirstSortLargeTree(b *testing.B) {
	m := largeTree()
	for b.Loop() {
		m.tree.sorted = nil
		m = pressAll(m, "3", "0")
	}
}
