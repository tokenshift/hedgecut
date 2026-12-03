package scan

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

func TestLookupReturnsSizeAndModifiedWithoutTouchingFile(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	path := filepath.Join(root, "file")
	if err := os.WriteFile(path, make([]byte, 1234), 0o644); err != nil {
		t.Fatal(err)
	}
	modified := time.Date(2021, 3, 4, 5, 6, 7, 0, time.UTC)
	if err := os.Chtimes(path, modified, modified); err != nil {
		t.Fatal(err)
	}
	got := Lookup(root, "file")
	if got.Err != nil {
		t.Fatal(got.Err)
	}
	if got.Size != 1234 || !got.Modified.Equal(modified) {
		t.Errorf("Lookup = size %d, modified %v; want 1234, %v", got.Size, got.Modified, modified)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if !info.ModTime().Equal(modified) {
		t.Errorf("file modified at %v after Lookup; want %v", info.ModTime(), modified)
	}
}

func TestLookupOfRemovedEntryReportsError(t *testing.T) {
	t.Parallel()
	if got := Lookup(t.TempDir(), "gone"); got.Err == nil {
		t.Errorf("Lookup of a missing entry = %+v; want an error", got)
	}
}

func TestLookupDoesNotFollowLinks(t *testing.T) {
	t.Parallel()
	root := makeFixture(t, []string{"target"}, nil)
	link := filepath.Join(root, "link")
	if err := os.Symlink(filepath.Join(root, "target"), link); err != nil {
		t.Skipf("cannot create symlinks here: %v", err)
	}
	want, err := os.Lstat(link)
	if err != nil {
		t.Fatal(err)
	}
	got := Lookup(root, "link")
	if got.Err != nil {
		t.Fatal(got.Err)
	}
	if got.Size != want.Size() || !got.Modified.Equal(want.ModTime()) {
		t.Errorf("Lookup = size %d, modified %v; want the link's own %d, %v", got.Size, got.Modified, want.Size(), want.ModTime())
	}
}

func TestCreationTimeMatchesFolderSupport(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	dir, err := os.Open(root)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = dir.Close() }()
	records := RecordsCreation(dir)
	if !records && runtime.GOOS != "linux" {
		t.Errorf("RecordsCreation = false on %s; want true", runtime.GOOS)
	}
	before := time.Now().Add(-time.Second)
	if err := os.WriteFile(filepath.Join(root, "new"), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	got := Lookup(root, "new")
	if got.Err != nil {
		t.Fatal(got.Err)
	}
	if records && got.Created.Before(before) {
		t.Errorf("Created = %v; want no earlier than %v", got.Created, before)
	}
	if !records && !got.Created.IsZero() {
		t.Errorf("Created = %v on a folder without creation times; want zero", got.Created)
	}
}
