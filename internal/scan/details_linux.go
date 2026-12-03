package scan

import (
	"errors"
	"io/fs"
	"os"
	"time"

	"golang.org/x/sys/unix"
)

// lookup uses statx, the only Linux call that reports creation time. The
// creation time counts only if the filesystem filled it in, as the returned
// mask says.
func lookup(path string) Details {
	var st unix.Statx_t
	err := unix.Statx(unix.AT_FDCWD, path, unix.AT_SYMLINK_NOFOLLOW,
		unix.STATX_SIZE|unix.STATX_MTIME|unix.STATX_BTIME, &st)
	if errors.Is(err, unix.ENOSYS) || errors.Is(err, unix.EPERM) {
		// statx is missing before Linux 4.11 and blocked by some container
		// sandboxes; lstat still gives everything but creation time.
		info, err := os.Lstat(path)
		if err != nil {
			return Details{Err: err}
		}
		return Details{Size: info.Size(), Modified: info.ModTime()}
	}
	if err != nil {
		return Details{Err: &fs.PathError{Op: "statx", Path: path, Err: err}}
	}
	d := Details{Size: int64(st.Size), Modified: statxTime(st.Mtime)}
	if st.Mask&unix.STATX_BTIME != 0 {
		d.Created = statxTime(st.Btime)
	}
	return d
}

func recordsCreation(dir *os.File) bool {
	var st unix.Statx_t
	err := unix.Statx(int(dir.Fd()), "", unix.AT_EMPTY_PATH, unix.STATX_BTIME, &st)
	return err == nil && st.Mask&unix.STATX_BTIME != 0
}

func statxTime(ts unix.StatxTimestamp) time.Time {
	return time.Unix(ts.Sec, int64(ts.Nsec))
}
