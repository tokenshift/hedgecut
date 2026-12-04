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
