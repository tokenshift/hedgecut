//go:build !linux

package scan

import "os"

func lookup(path string) Details {
	info, err := os.Lstat(path)
	if err != nil {
		return Details{Err: err}
	}
	return Details{Size: info.Size(), Modified: info.ModTime(), Created: created(info)}
}

func recordsCreation(dir *os.File) bool {
	info, err := dir.Stat()
	return err == nil && !created(info).IsZero()
}
