package scan

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"
)

func makeFixture(t *testing.T, dirs, files []string) string {
	t.Helper()
	root := t.TempDir()
	for _, d := range dirs {
		if err := os.MkdirAll(filepath.Join(root, d), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	for _, f := range files {
		if err := os.WriteFile(filepath.Join(root, f), nil, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return root
}

func listPath(t *testing.T, path string) []Entry {
	t.Helper()
	dir, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = dir.Close() })
	entries, err := List(dir)
	if err != nil {
		t.Fatal(err)
	}
	return entries
}

func TestListReturnsOnlyImmediateEntries(t *testing.T) {
	t.Parallel()
	root := makeFixture(t, []string{"docs", "docs/deep"}, []string{"main.go", "docs/readme.md"})
	got := listPath(t, root)
	want := []Entry{{Name: "docs", IsDir: true}, {Name: "main.go"}}
	if !slices.Equal(got, want) {
		t.Errorf("List = %v; want %v", got, want)
	}
}

func TestListSortsFoldersFirstThenNameIgnoringCase(t *testing.T) {
	t.Parallel()
	// Names differ beyond case, since the test may run on a case-insensitive
	// filesystem.
	root := makeFixture(t, []string{"beta", "Alpha"}, []string{"charlie", "apple", "Banana"})
	got := listPath(t, root)
	want := []Entry{{Name: "Alpha", IsDir: true}, {Name: "beta", IsDir: true}, {Name: "apple"}, {Name: "Banana"}, {Name: "charlie"}}
	if !slices.Equal(got, want) {
		t.Errorf("List = %v; want %v", got, want)
	}
}

func TestCompareBreaksCaseOnlyTiesDeterministically(t *testing.T) {
	t.Parallel()
	upper, lower := Entry{Name: "A"}, Entry{Name: "a"}
	if compare(upper, lower) >= 0 || compare(lower, upper) <= 0 {
		t.Errorf("compare(A, a) = %d, compare(a, A) = %d; want A before a", compare(upper, lower), compare(lower, upper))
	}
}

func TestListOmitsDotEntries(t *testing.T) {
	t.Parallel()
	root := makeFixture(t, []string{".git", "src"}, []string{".hidden", "visible"})
	got := listPath(t, root)
	want := []Entry{{Name: "src", IsDir: true}, {Name: "visible"}}
	if !slices.Equal(got, want) {
		t.Errorf("List = %v; want %v", got, want)
	}
}

func TestListOfOnlyHiddenEntriesIsEmpty(t *testing.T) {
	t.Parallel()
	root := makeFixture(t, []string{".cache"}, []string{".profile"})
	if got := listPath(t, root); len(got) != 0 {
		t.Errorf("List = %v; want no entries", got)
	}
}

func TestListDoesNotFollowSymlinks(t *testing.T) {
	t.Parallel()
	root := makeFixture(t, []string{"real", "zdir"}, []string{"file"})
	if err := os.Symlink(filepath.Join(root, "real"), filepath.Join(root, "link")); err != nil {
		t.Skipf("cannot create symlinks here: %v", err)
	}
	got := listPath(t, root)
	want := []Entry{{Name: "real", IsDir: true}, {Name: "zdir", IsDir: true}, {Name: "file"}, {Name: "link", IsLink: true}}
	if !slices.Equal(got, want) {
		t.Errorf("List = %v; want %v", got, want)
	}
}

func TestListDoesNotModifyFolder(t *testing.T) {
	t.Parallel()
	root := makeFixture(t, []string{"dir"}, []string{"file"})
	old := time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC)
	for _, p := range []string{root, filepath.Join(root, "dir"), filepath.Join(root, "file")} {
		if err := os.Chtimes(p, old, old); err != nil {
			t.Fatal(err)
		}
	}
	listPath(t, root)
	if _, err := ListAt(root); err != nil {
		t.Fatal(err)
	}
	for _, p := range []string{root, filepath.Join(root, "dir"), filepath.Join(root, "file")} {
		info, err := os.Stat(p)
		if err != nil {
			t.Fatal(err)
		}
		if !info.ModTime().Equal(old) {
			t.Errorf("%s modified at %v after List; want %v", p, info.ModTime(), old)
		}
	}
	if got := listPath(t, root); len(got) != 2 {
		t.Errorf("List = %v after listing; want the same 2 entries", got)
	}
}

func TestListAtListsTheFolderAtPath(t *testing.T) {
	t.Parallel()
	root := makeFixture(t, []string{"dir"}, []string{"file", ".hidden"})
	got, err := ListAt(root)
	if err != nil {
		t.Fatal(err)
	}
	if want := listPath(t, root); !slices.Equal(got, want) {
		t.Errorf("ListAt = %v; want %v as from List", got, want)
	}
	if _, err := ListAt(filepath.Join(root, "missing")); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("ListAt(missing) error = %v; want not exist", err)
	}
}
