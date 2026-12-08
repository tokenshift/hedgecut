package scan

import (
	"context"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"
)

// writeSized creates files of the given sizes under root, with any folders
// they need.
func writeSized(t testing.TB, root string, files map[string]int) {
	t.Helper()
	for name, size := range files {
		path := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, make([]byte, size), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

// counted is everything a count reported, merged.
type counted struct {
	sizes   map[string]Size
	last    Progress
	stopped bool
}

// countWith runs count, listing folders with listFolder, and merges its
// reports.
func countWith(ctx context.Context, root string, done map[string]Size, links *Links, listFolder func(string) ([]item, error)) counted {
	c := counted{sizes: make(map[string]Size)}
	c.stopped = count(ctx, root, done, links, func(p Progress) {
		maps.Copy(c.sizes, p.Done)
		c.last = p
	}, listFolder)
	return c
}

func countAll(root string) counted {
	return countWith(context.Background(), root, nil, &Links{}, list)
}

// bytesOf returns the sizes' bytes at the given paths under root.
func bytesOf(sizes map[string]Size, root string, rels ...string) []int64 {
	got := make([]int64, len(rels))
	for i, rel := range rels {
		got[i] = sizes[filepath.Join(root, rel)].Bytes
	}
	return got
}

func TestCountSumsEverythingBeneath(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	writeSized(t, root, map[string]int{"a/b/f": 100, "a/.h": 10, ".hid/x": 5, "top": 1})
	if err := os.Mkdir(filepath.Join(root, "empty"), 0o755); err != nil {
		t.Fatal(err)
	}
	c := countAll(root)
	got := bytesOf(c.sizes, root, ".", "a", "a/b", ".hid", "empty")
	want := []int64{116, 110, 100, 5, 0}
	if fmt.Sprint(got) != fmt.Sprint(want) {
		t.Errorf("sizes of root, a, a/b, .hid, empty = %v; want %v", got, want)
	}
	for path, size := range c.sizes {
		if size.Partial() || size.Elsewhere {
			t.Errorf("%s = %+v; want complete", path, size)
		}
	}
	if c.stopped || c.last.Items != 8 || len(c.last.Running) != 0 {
		t.Errorf("stopped %v, items %d, running %v; want false, 8, none", c.stopped, c.last.Items, c.last.Running)
	}
}

func TestCountDoesNotFollowLinks(t *testing.T) {
	t.Parallel()
	target := t.TempDir()
	writeSized(t, target, map[string]int{"big": 10000})
	root := t.TempDir()
	link := filepath.Join(root, "link")
	if err := os.Symlink(target, link); err != nil {
		t.Skipf("cannot create symlinks here: %v", err)
	}
	info, err := os.Lstat(link)
	if err != nil {
		t.Fatal(err)
	}
	if got := countAll(root).sizes[root].Bytes; got != info.Size() {
		t.Errorf("root = %d; want the link's own size %d", got, info.Size())
	}
}

func TestCountHardLinksOnce(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	writeSized(t, root, map[string]int{"a/f": 1000, "b/other": 1})
	if err := os.Link(filepath.Join(root, "a/f"), filepath.Join(root, "b/g")); err != nil {
		t.Skipf("cannot create hard links here: %v", err)
	}
	c := countAll(root)
	got := bytesOf(c.sizes, root, ".", "a", "b")
	if got[0] != 1001 || got[1]+got[2] != 1001 {
		t.Errorf("sizes of root, a, b = %v; want root 1001 and the file in only one of a and b", got)
	}
}

func TestCountForgetsLinksOfUnfinishedFolders(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	writeSized(t, root, map[string]int{"z/f": 1000, "b/c/x": 1})
	// b's entries are counted in name order: the hard link, then c, whose
	// listing stops the count, so b is unfinished.
	if err := os.Link(filepath.Join(root, "z/f"), filepath.Join(root, "b/a-link")); err != nil {
		t.Skipf("cannot create hard links here: %v", err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	links := &Links{}
	first := countWith(ctx, root, nil, links, func(path string) ([]item, error) {
		if path == filepath.Join(root, "b", "c") {
			cancel()
		}
		return list(path)
	})
	if !first.stopped {
		t.Fatal("count wasn't stopped")
	}
	second := countWith(context.Background(), root, first.sizes, links, list)
	if got := second.sizes[root].Bytes; got != 1001 {
		t.Errorf("root after resuming = %d; want 1001", got)
	}
}

func TestCountSkipsOtherFilesystems(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	writeSized(t, root, map[string]int{"mnt/big": 5000, "local/f": 10})
	c := countWith(context.Background(), root, nil, &Links{}, func(path string) ([]item, error) {
		items, err := list(path)
		for i := range items {
			if items[i].name == "mnt" {
				items[i].device++
			}
		}
		return items, err
	})
	if got := c.sizes[filepath.Join(root, "mnt")]; !got.Elsewhere {
		t.Errorf("mnt = %+v; want Elsewhere", got)
	}
	if _, ok := c.sizes[filepath.Join(root, "mnt", "big")]; ok {
		t.Error("counted into mnt")
	}
	if got := c.sizes[root]; got.Bytes != 10 || got.Partial() {
		t.Errorf("root = %+v; want 10 bytes, complete", got)
	}
}

func TestCountUnreadableFolder(t *testing.T) {
	t.Parallel()
	if runtime.GOOS == "windows" || os.Geteuid() == 0 {
		t.Skip("permissions don't stop this user reading folders")
	}
	root := t.TempDir()
	writeSized(t, root, map[string]int{"a/locked/x": 50, "a/f": 3, "sibling/g": 7})
	locked := filepath.Join(root, "a", "locked")
	if err := os.Chmod(locked, 0); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(locked, 0o755) })
	c := countAll(root)
	for _, rel := range []string{"a/locked", "a", "."} {
		if !c.sizes[filepath.Join(root, rel)].Partial() {
			t.Errorf("%s = %+v; want Partial", rel, c.sizes[filepath.Join(root, rel)])
		}
	}
	if got := c.sizes[filepath.Join(root, "sibling")]; got.Bytes != 7 || got.Partial() {
		t.Errorf("sibling = %+v; want 7 bytes, complete", got)
	}
	if got := c.sizes[root].Bytes; got != 10 {
		t.Errorf("root = %d; want 10", got)
	}
}

func TestCountEntryRemoved(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	writeSized(t, root, map[string]int{"a/gone": 5, "a/kept": 2})
	c := countWith(context.Background(), root, nil, &Links{}, func(path string) ([]item, error) {
		items, err := list(path)
		for i := range items {
			if items[i].name == "gone" {
				items[i] = item{name: "gone", err: os.ErrNotExist}
			}
		}
		return items, err
	})
	for _, rel := range []string{"a", "."} {
		if got := c.sizes[filepath.Join(root, rel)]; got.Bytes != 2 || !got.Partial() {
			t.Errorf("%s = %+v; want 2 bytes, Partial", rel, got)
		}
	}
}

func TestCountStopsOnCancel(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	writeSized(t, root, map[string]int{"a/f": 1})
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	c := countWith(ctx, root, nil, &Links{}, list)
	if !c.stopped || len(c.sizes) != 0 {
		t.Errorf("stopped %v, finished %v; want stopped with nothing finished", c.stopped, c.sizes)
	}
	if len(c.last.Running) != 1 || c.last.Running[0].Path != root {
		t.Errorf("running = %v; want the root", c.last.Running)
	}
}

func TestCountSkipsDone(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	writeSized(t, root, map[string]int{"a/f": 100, "b/g": 1})
	done := map[string]Size{filepath.Join(root, "a"): {Bytes: 7, Unread: 1}}
	var listed []string
	c := countWith(context.Background(), root, done, &Links{}, func(path string) ([]item, error) {
		listed = append(listed, path)
		return list(path)
	})
	for _, path := range listed {
		if path == filepath.Join(root, "a") {
			t.Error("listed a, which was done")
		}
	}
	if got := c.sizes[root]; got.Bytes != 8 || !got.Partial() {
		t.Errorf("root = %+v; want 8 bytes, Partial from a", got)
	}
}

func TestCountReportsProgress(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	writeSized(t, root, map[string]int{"a/f": 1})
	var reports []Progress
	ctx := context.Background()
	count(ctx, root, nil, &Links{}, func(p Progress) { reports = append(reports, p) }, func(path string) ([]item, error) {
		if path != root {
			time.Sleep(reportInterval)
		}
		return list(path)
	})
	if len(reports) < 2 {
		t.Fatalf("got %d reports; want one during the count and one at the end", len(reports))
	}
	first := reports[0]
	if len(first.Running) != 2 || first.Running[0].Path != root || first.Running[1].Path != filepath.Join(root, "a") {
		t.Errorf("first report's running = %v; want root then a", first.Running)
	}
}

func TestCountReadsOnlyMetadata(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	writeSized(t, root, map[string]int{"a/f": 10})
	path := filepath.Join(root, "a", "f")
	old := time.Date(2020, 1, 2, 3, 4, 5, 0, time.UTC)
	if err := os.Chtimes(path, old, old); err != nil {
		t.Fatal(err)
	}
	countAll(root)
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if !info.ModTime().Equal(old) || info.Size() != 10 {
		t.Errorf("file now modified %v, size %d; want %v, 10", info.ModTime(), info.Size(), old)
	}
}

func BenchmarkCount(b *testing.B) {
	root := b.TempDir()
	files := make(map[string]int)
	for i := range 10000 {
		files[fmt.Sprintf("d%d/f%d", i%100, i)] = 1
	}
	writeSized(b, root, files)
	b.ReportAllocs()
	for b.Loop() {
		if c := countAll(root); c.sizes[root].Bytes != 10000 {
			b.Fatalf("root = %d; want 10000", c.sizes[root].Bytes)
		}
	}
}

// fakeTree serves a tree of folders, given by their items' names relative to
// root (a trailing "/" marks a folder, a leading "." a hidden entry), and
// records the order count lists them in, which is the order it goes into
// them.
type fakeTree struct {
	root    string
	device  uint64
	folders map[string][]string
	listed  []string
}

func newFakeTree(t *testing.T, folders map[string][]string) *fakeTree {
	root := t.TempDir()
	return &fakeTree{root: root, device: rootDevice(root), folders: folders}
}

func (f *fakeTree) list(path string) ([]item, error) {
	rel, err := filepath.Rel(f.root, path)
	if err != nil {
		return nil, err
	}
	f.listed = append(f.listed, filepath.ToSlash(rel))
	var items []item
	for _, name := range f.folders[filepath.ToSlash(rel)] {
		dir := strings.HasSuffix(name, "/")
		name = strings.TrimSuffix(name, "/")
		it := item{name: name, dir: dir, device: f.device, hidden: strings.HasPrefix(name, ".")}
		if !dir {
			it.size = 1
		}
		items = append(items, it)
	}
	return items, nil
}

// hiddenTree has hidden and visible folders at every level, with hidden
// ones listed first, as a name-sorted listing returns them, and a file in
// each folder so every total is distinct.
var hiddenTree = map[string][]string{
	".":     {".b/", ".c/", "a/", "d/", "f"},
	"a":     {".p/", "q/", "f"},
	"a/.p":  {"f", "g"},
	"a/q":   {"f"},
	".b":    {".x/", "y/"},
	".b/.x": {"f"},
	".b/y":  {"f"},
	".c":    {"f"},
	"d":     {"f"},
}

func TestCountHiddenLast(t *testing.T) {
	t.Parallel()
	tree := newFakeTree(t, hiddenTree)
	c := countWith(context.Background(), tree.root, nil, &Links{}, tree.list)
	// Counting finishes a folder before taking the next item beside it, so
	// this order also means each visible folder finished before any hidden
	// sibling was entered.
	want := []string{".", "a", "a/q", "a/.p", "d", ".b", ".b/y", ".b/.x", ".c"}
	if !slices.Equal(tree.listed, want) {
		t.Errorf("listed %v; want %v", tree.listed, want)
	}
	if got := bytesOf(c.sizes, tree.root, "a", "a/.p", ".b", "."); !slices.Equal(got, []int64{4, 2, 2, 9}) {
		t.Errorf("sizes of a, a/.p, .b, root = %v; want [4 2 2 9]", got)
	}
}

func TestCountHiddenLastOnResume(t *testing.T) {
	t.Parallel()
	tree := newFakeTree(t, hiddenTree)
	ctx, cancel := context.WithCancel(context.Background())
	links := &Links{}
	first := countWith(ctx, tree.root, nil, links, func(path string) ([]item, error) {
		if path == filepath.Join(tree.root, "d") {
			cancel()
		}
		return tree.list(path)
	})
	if !first.stopped {
		t.Fatal("count wasn't stopped")
	}
	tree.listed = nil
	second := countWith(context.Background(), tree.root, first.sizes, links, tree.list)
	want := []string{".", "d", ".b", ".b/y", ".b/.x", ".c"}
	if !slices.Equal(tree.listed, want) {
		t.Errorf("resumed run listed %v; want %v", tree.listed, want)
	}
	if got := second.sizes[tree.root]; got.Bytes != 9 || got.Partial() {
		t.Errorf("root after resuming = %+v; want 9 bytes, complete", got)
	}
}

func TestCountHiddenOrderKeepsTotals(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	writeSized(t, root, map[string]int{
		".cache/a/x": 100, ".cache/b": 20, ".locked/y": 1000, ".z": 3,
		"Docs/.git/obj": 40, "Docs/readme": 5, "src/main": 7, "top": 1,
	})
	locked := filepath.Join(root, ".locked")
	unreadable := runtime.GOOS != "windows" && os.Geteuid() != 0
	unread := 0
	if unreadable {
		unread = 1
		if err := os.Chmod(locked, 0); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = os.Chmod(locked, 0o755) })
	}
	c := countAll(root)
	lockedBytes := int64(1000)
	if unreadable {
		lockedBytes = 0
	}
	want := map[string]Size{
		".cache":    {Bytes: 120},
		".cache/a":  {Bytes: 100},
		".locked":   {Bytes: lockedBytes, Unread: unread},
		"Docs":      {Bytes: 45},
		"Docs/.git": {Bytes: 40},
		"src":       {Bytes: 7},
		".":         {Bytes: 120 + lockedBytes + 3 + 45 + 7 + 1, Unread: unread},
	}
	for rel, size := range want {
		if got := c.sizes[filepath.Join(root, rel)]; got != size {
			t.Errorf("%s = %+v; want %+v", rel, got, size)
		}
	}
	// Every entry beneath the root is examined once: 13 without the locked
	// folder's contents, which a readable one adds.
	wantItems := 13
	if !unreadable {
		wantItems++
	}
	if c.last.Items != wantItems {
		t.Errorf("items = %d; want %d", c.last.Items, wantItems)
	}
}

func TestForgetRecountsSubtreeAsFresh(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	writeSized(t, root, map[string]int{"a/f": 1000, "a/inner/g": 10, "b/other": 1})
	if err := os.Link(filepath.Join(root, "a/f"), filepath.Join(root, "a/inner/f2")); err != nil {
		t.Skipf("cannot create hard links here: %v", err)
	}
	if err := os.Link(filepath.Join(root, "b/other"), filepath.Join(root, "a/other2")); err != nil {
		t.Fatal(err)
	}
	links := &Links{}
	first := countWith(context.Background(), root, nil, links, list)
	a := filepath.Join(root, "a")
	links.Forget(a)
	second := countWith(context.Background(), a, nil, links, list)
	if got, want := second.sizes[a], first.sizes[a]; got != want {
		t.Errorf("a recounted after Forget = %+v; want %+v, as first counted", got, want)
	}
}

func TestForgetKeepsOtherFolders(t *testing.T) {
	t.Parallel()
	var l Links
	ids := map[string]fileID{"/r/a": {file: [2]uint64{1}}, "/r/ab": {file: [2]uint64{2}}, "/r/a/b": {file: [2]uint64{3}}}
	for path, id := range ids {
		l.add(id, path)
	}
	l.Forget("/r/a")
	for path, id := range ids {
		_, kept := l.ids[id]
		if want := path == "/r/ab"; kept != want {
			t.Errorf("after Forget(/r/a), %s kept = %v; want %v", path, kept, want)
		}
	}
}

func TestCountMissingRootIsEmpty(t *testing.T) {
	t.Parallel()
	gone := filepath.Join(t.TempDir(), "gone")
	if got := countAll(gone).sizes[gone]; got != (Size{}) {
		t.Errorf("missing root = %+v; want empty and complete", got)
	}
}

func TestLinksRetain(t *testing.T) {
	t.Parallel()
	var l Links
	ids := map[string]fileID{"/r/a": {file: [2]uint64{1}}, "/r/ab": {file: [2]uint64{2}}, "/r/a/b": {file: [2]uint64{3}}}
	for path, id := range ids {
		l.add(id, path)
	}
	l.Retain("/r/a")
	for path, id := range ids {
		_, kept := l.ids[id]
		if want := path != "/r/ab"; kept != want {
			t.Errorf("after Retain(/r/a), %s kept = %v; want %v", path, kept, want)
		}
	}
}

func TestCountUnreadableRootKeepsDone(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	done := map[string]Size{
		filepath.Join(root, "sub"):         {Bytes: 40, Unread: 1},
		filepath.Join(root, "sub", "deep"): {Bytes: 30},
	}
	c := countWith(context.Background(), root, done, &Links{}, func(string) ([]item, error) {
		return nil, fs.ErrPermission
	})
	if got, want := c.sizes[root], (Size{Bytes: 40, Unread: 2}); got != want {
		t.Errorf("unreadable root = %+v; want %+v, its finished folder's size as a lower bound", got, want)
	}
}
