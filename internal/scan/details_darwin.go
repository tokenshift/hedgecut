package scan

import (
	"io/fs"
	"syscall"
	"time"
)

// created returns info's birth time, or zero if the filesystem doesn't report
// one.
func created(info fs.FileInfo) time.Time {
	st, ok := info.Sys().(*syscall.Stat_t)
	if !ok || st.Birthtimespec.Sec == 0 && st.Birthtimespec.Nsec == 0 {
		return time.Time{}
	}
	return time.Unix(st.Birthtimespec.Unix())
}
