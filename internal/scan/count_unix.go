//go:build unix

package scan

import (
	"os"
	"syscall"
)

// list reads the entries of the folder at path for Count, with each one's
// size from lstat, so links aren't followed.
func list(path string) ([]item, error) {
	entries, err := os.ReadDir(path)
	if err != nil {
		return nil, err
	}
	items := make([]item, len(entries))
	for i, e := range entries {
		items[i].name = e.Name()
		items[i].hidden = isHidden(e)
		info, err := e.Info()
		if err != nil {
			items[i].err = err
			continue
		}
		st := info.Sys().(*syscall.Stat_t)
		items[i].size = info.Size()
		switch {
		case info.IsDir():
			items[i].dir, items[i].device = true, uint64(st.Dev)
		case info.Mode().IsRegular() && st.Nlink > 1:
			items[i].id, items[i].hasID = fileID{volume: uint64(st.Dev), file: [2]uint64{st.Ino}}, true
		}
	}
	return items, nil
}

// rootDevice returns the device of the folder at path, or 0 if it can't be
// read, in which case listing it fails too.
func rootDevice(path string) uint64 {
	info, err := os.Lstat(path)
	if err != nil {
		return 0
	}
	return uint64(info.Sys().(*syscall.Stat_t).Dev)
}
