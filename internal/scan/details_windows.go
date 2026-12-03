package scan

import (
	"io/fs"
	"syscall"
	"time"
)

// created returns info's creation time, which every Windows filesystem
// records.
func created(info fs.FileInfo) time.Time {
	attrs, ok := info.Sys().(*syscall.Win32FileAttributeData)
	if !ok {
		return time.Time{}
	}
	return time.Unix(0, attrs.CreationTime.Nanoseconds())
}
