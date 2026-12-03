package scan

import (
	"io/fs"
	"strings"
	"syscall"
)

// isHidden reports whether e is hidden: a dot name, or the hidden attribute.
// The attributes come from the directory read, so Info makes no extra call.
func isHidden(e fs.DirEntry) bool {
	if strings.HasPrefix(e.Name(), ".") {
		return true
	}
	info, err := e.Info()
	if err != nil {
		// The entry was removed after the folder was read; there is no
		// attribute to check, and showing a stale name is harmless.
		return false
	}
	attrs, ok := info.Sys().(*syscall.Win32FileAttributeData)
	return ok && attrs.FileAttributes&syscall.FILE_ATTRIBUTE_HIDDEN != 0
}
