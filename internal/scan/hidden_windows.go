package scan

import (
	"io/fs"
	"strings"
	"syscall"
)

// isHidden reports whether e is hidden: a dot name, or the hidden attribute.
// The attributes come from the directory read, so Info makes no extra call.
func isHidden(e fs.DirEntry) bool {
	info, err := e.Info()
	if err != nil {
		// The entry was removed after the folder was read; there is no
		// attribute to check, and showing a stale name is harmless.
		return hiddenBy(e.Name(), 0)
	}
	var attrs uint32
	if data, ok := info.Sys().(*syscall.Win32FileAttributeData); ok {
		attrs = data.FileAttributes
	}
	return hiddenBy(e.Name(), attrs)
}

// hiddenBy reports whether an entry with the given name and file attributes
// is hidden: a dot name, or the hidden attribute.
func hiddenBy(name string, attrs uint32) bool {
	return strings.HasPrefix(name, ".") || attrs&syscall.FILE_ATTRIBUTE_HIDDEN != 0
}
