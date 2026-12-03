package scan

import (
	"os"
	"path/filepath"
	"time"
)

// Details is the metadata of one folder entry.
type Details struct {
	// Size is the entry's length in bytes. For a link, it is the link's own
	// size, not its target's.
	Size     int64
	Modified time.Time
	// Created is zero when the platform or filesystem doesn't report a
	// creation time for the entry.
	Created time.Time
	// Err is set, and the other fields are zero, if the entry's metadata
	// couldn't be read, for example because it was removed after its folder
	// was listed.
	Err error
}

// Lookup returns the details of the entry name in the folder dir with one
// metadata lookup. It follows links in dir but not name itself, and opens
// nothing, so file contents and access times are untouched.
func Lookup(dir, name string) Details {
	return lookup(filepath.Join(dir, name))
}

// RecordsCreation reports whether the open folder dir itself reports a
// creation time, which shows whether its filesystem records them.
func RecordsCreation(dir *os.File) bool {
	return recordsCreation(dir)
}
