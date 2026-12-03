//go:build !windows

package scan

import (
	"io/fs"
	"strings"
)

func isHidden(e fs.DirEntry) bool {
	return strings.HasPrefix(e.Name(), ".")
}
