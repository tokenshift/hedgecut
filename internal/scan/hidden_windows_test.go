package scan

import (
	"path/filepath"
	"slices"
	"syscall"
	"testing"
)

func TestListMarksEntriesWithHiddenAttribute(t *testing.T) {
	t.Parallel()
	root := makeFixture(t, nil, []string{"secret", "visible"})
	path, err := syscall.UTF16PtrFromString(filepath.Join(root, "secret"))
	if err != nil {
		t.Fatal(err)
	}
	if err := syscall.SetFileAttributes(path, syscall.FILE_ATTRIBUTE_HIDDEN); err != nil {
		t.Fatal(err)
	}
	got := listPath(t, root)
	want := []Entry{{Name: "secret", Hidden: true}, {Name: "visible"}}
	if !slices.Equal(got, want) {
		t.Errorf("List = %v; want %v", got, want)
	}
}

func TestHiddenBy(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name  string
		attrs uint32
		want  bool
	}{
		{".git", 0, true},
		{"secret", syscall.FILE_ATTRIBUTE_HIDDEN, true},
		{"secret", syscall.FILE_ATTRIBUTE_HIDDEN | syscall.FILE_ATTRIBUTE_DIRECTORY, true},
		{"visible", syscall.FILE_ATTRIBUTE_DIRECTORY, false},
		{"visible", 0, false},
	} {
		if got := hiddenBy(tc.name, tc.attrs); got != tc.want {
			t.Errorf("hiddenBy(%q, %#x) = %v; want %v", tc.name, tc.attrs, got, tc.want)
		}
	}
}

func TestListMarksHiddenForCount(t *testing.T) {
	t.Parallel()
	root := makeFixture(t, []string{"secret", "visible"}, []string{".env"})
	path, err := syscall.UTF16PtrFromString(filepath.Join(root, "secret"))
	if err != nil {
		t.Fatal(err)
	}
	if err := syscall.SetFileAttributes(path, syscall.FILE_ATTRIBUTE_HIDDEN|syscall.FILE_ATTRIBUTE_DIRECTORY); err != nil {
		t.Fatal(err)
	}
	items, err := list(root)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]bool{"secret": true, "visible": false, ".env": true}
	for _, it := range items {
		if it.hidden != want[it.name] {
			t.Errorf("%s: hidden = %v; want %v", it.name, it.hidden, want[it.name])
		}
	}
	if len(items) != len(want) {
		t.Errorf("listed %d items; want %d", len(items), len(want))
	}
}
