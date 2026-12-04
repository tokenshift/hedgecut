// Package scan reads folders from disk for display.
package scan

import (
	"cmp"
	"io/fs"
	"os"
	"slices"
	"strings"
)

// Entry is one item in a folder listing.
type Entry struct {
	Name string
	// IsDir reports whether the entry is a folder. It is false for symbolic
	// links and junctions, whatever they point to, since links are not followed.
	IsDir bool
	// IsLink reports whether the entry is a symbolic link or a Windows
	// junction, which Go reports as an irregular file.
	IsLink bool
}

// List reads the immediate entries of dir, leaving out hidden ones, and
// returns them with folders first, each group sorted by name ignoring case.
// It reads the folder once and does not follow links or recurse.
func List(dir *os.File) ([]Entry, error) {
	dirEntries, err := dir.ReadDir(-1)
	if err != nil {
		return nil, err
	}
	entries := make([]Entry, 0, len(dirEntries))
	for _, e := range dirEntries {
		if isHidden(e) {
			continue
		}
		entries = append(entries, Entry{
			Name:   e.Name(),
			IsDir:  e.IsDir(),
			IsLink: e.Type()&(fs.ModeSymlink|fs.ModeIrregular) != 0,
		})
	}
	slices.SortFunc(entries, compare)
	return entries, nil
}

// ListAt lists the folder at path as List does.
func ListAt(path string) ([]Entry, error) {
	dir, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	// The folder is only read, so a close error loses nothing.
	defer func() { _ = dir.Close() }()
	return List(dir)
}

func compare(a, b Entry) int {
	if a.IsDir != b.IsDir {
		if a.IsDir {
			return -1
		}
		return 1
	}
	return cmp.Or(
		strings.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name)),
		strings.Compare(a.Name, b.Name),
	)
}
