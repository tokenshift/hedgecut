package tui

import (
	"fmt"
	"math"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"gitlab.com/tokenshift/hedgecut/internal/scan"
)

const (
	indent       = "  "
	gap          = " │ "
	rule         = "─"
	cross        = "┼"
	minNameWidth = 20
	ellipsis     = "…"

	loadingCell    = "…"
	unreadableCell = "?"
	unreportedCell = "—"
)

// column is one of the detail columns shown beside Name.
type column struct {
	title      string
	width      int
	alignRight bool
	// value returns the cell for e; d is nil until e's details have arrived.
	value func(e scan.Entry, d *scan.Details) string
}

var (
	typeColumn = column{title: "Type", width: 10, value: func(e scan.Entry, _ *scan.Details) string {
		return typeLabel(e)
	}}
	sizeColumn = column{title: "Size", width: 8, alignRight: true, value: func(e scan.Entry, d *scan.Details) string {
		if e.IsDir {
			return ""
		}
		if cell, ok := detailsState(d); !ok {
			return cell
		}
		return formatSize(d.Size)
	}}
	createdColumn = column{title: "Created", width: 16, value: func(_ scan.Entry, d *scan.Details) string {
		if cell, ok := detailsState(d); !ok {
			return cell
		}
		if d.Created.IsZero() {
			return unreportedCell
		}
		return formatTime(d.Created)
	}}
	modifiedColumn = column{title: "Modified", width: 16, value: func(_ scan.Entry, d *scan.Details) string {
		if cell, ok := detailsState(d); !ok {
			return cell
		}
		return formatTime(d.Modified)
	}}
)

// detailsState returns the cell to show instead of a value, and false, while
// d hasn't arrived or couldn't be read.
func detailsState(d *scan.Details) (string, bool) {
	switch {
	case d == nil:
		return loadingCell, false
	case d.Err != nil:
		return unreadableCell, false
	}
	return "", true
}

// layout returns the detail columns that fit beside a Name of at least
// minNameWidth cells in a terminal width cells wide, in display order, and
// the width left for Name. Columns are dropped lowest-priority first.
func layout(width int, showCreated bool) ([]column, int) {
	columns := []column{typeColumn, sizeColumn, modifiedColumn}
	if showCreated {
		columns = []column{typeColumn, sizeColumn, createdColumn, modifiedColumn}
	}
	for _, drop := range []string{createdColumn.title, typeColumn.title, modifiedColumn.title, sizeColumn.title} {
		nameWidth := width - ansi.StringWidth(indent)
		for _, c := range columns {
			nameWidth -= ansi.StringWidth(gap) + c.width
		}
		if nameWidth >= minNameWidth {
			return columns, nameWidth
		}
		columns = slices.DeleteFunc(columns, func(c column) bool { return c.title == drop })
	}
	return nil, width - ansi.StringWidth(indent)
}

// tableRow joins the Name cell name and the cells into one line, fitting
// each to its column. A selected row is drawn in reverse video throughout.
func tableRow(name string, nameWidth int, columns []column, cells []string, selected bool) string {
	var b strings.Builder
	b.WriteString(name)
	b.WriteString(paint(strings.Repeat(" ", max(0, nameWidth-ansi.StringWidth(name))), selected))
	for i, c := range columns {
		b.WriteString(paint(gap+fit(cells[i], c.width, c.alignRight), selected))
	}
	return b.String()
}

// paint returns s in the cursor style if selected.
func paint(s string, selected bool) string {
	if !selected || s == "" {
		return s
	}
	return cursorStyle.Render(s)
}

// ruleRow returns the line under the header: as wide as a row, with a
// cross where each column separator meets it.
func ruleRow(nameWidth int, columns []column) string {
	var b strings.Builder
	b.WriteString(strings.Repeat(rule, nameWidth))
	for _, c := range columns {
		b.WriteString(rule + cross + strings.Repeat(rule, c.width+1))
	}
	return b.String()
}

// nameCell returns r's Name cell: its indentation, a folder's marker, and its
// name, scrolled scroll cells to the left and cut to width with a trailing
// "…", keeping its tail. Folder names are styled with folderStyle, hidden
// entries' names are faint, and the cursor row is reversed.
func nameCell(r listRow, scroll, width int, selected bool) string {
	prefix := r.prefix()
	full := prefix + r.text()
	visible := ansi.Truncate(ansi.Cut(full, scroll, ansi.StringWidth(full)), max(0, width-ansi.StringWidth(r.tail)), ellipsis)
	visiblePrefix := ansi.TruncateLeft(prefix, scroll, "")
	if !strings.HasPrefix(visible, visiblePrefix) {
		visiblePrefix = visible
	}
	name := visible[len(visiblePrefix):] + r.tail
	isDir, hidden := r.node != nil && r.node.entry.IsDir, r.node != nil && r.node.entry.Hidden
	style := lipgloss.NewStyle()
	if isDir {
		style = folderStyle
	}
	if hidden {
		style = style.Faint(true)
	}
	if selected {
		style = style.Inherit(cursorStyle)
	}
	if isDir || hidden || selected {
		name = style.Render(name)
	}
	return paint(visiblePrefix, selected) + name
}

func fit(s string, width int, alignRight bool) string {
	s = ansi.Truncate(s, width, ellipsis)
	pad := strings.Repeat(" ", max(0, width-ansi.StringWidth(s)))
	if alignRight {
		return pad + s
	}
	return s + pad
}

// formatSize returns n bytes in units of 1024 with IEC labels: one decimal
// below 10, whole numbers from 10. The unit is picked after rounding, so a
// value never shows as 1024 of a unit.
func formatSize(n int64) string {
	if n < 1024 {
		return fmt.Sprintf("%d B", n)
	}
	units := []string{"KiB", "MiB", "GiB", "TiB"}
	v := float64(n)
	for i, unit := range units {
		v /= 1024
		if math.Round(v) < 1024 || i == len(units)-1 {
			precision := 0
			if v < 9.95 {
				precision = 1
			}
			return strconv.FormatFloat(v, 'f', precision, 64) + " " + unit
		}
	}
	panic("unreachable")
}

func formatTime(t time.Time) string {
	return t.Local().Format("2006-01-02 15:04")
}

// typeLabel returns Folder or Link for those kinds, and otherwise the
// category of e's extension, the extension itself uppercased if it has no
// category, or File if there is none.
func typeLabel(e scan.Entry) string {
	switch {
	case e.IsLink:
		return "Link"
	case e.IsDir:
		return "Folder"
	}
	ext := strings.ToLower(strings.TrimPrefix(filepath.Ext(e.Name), "."))
	if ext == "" {
		return "File"
	}
	if category, ok := categories[ext]; ok {
		return category
	}
	return strings.ToUpper(ext)
}

// categories maps lowercase extensions to the type shown for them.
var categories = func() map[string]string {
	byCategory := map[string][]string{
		"Image":      {"jpg", "jpeg", "png", "gif", "bmp", "tif", "tiff", "webp", "heic", "heif", "svg", "ico", "raw", "cr2", "nef", "arw", "dng", "psd"},
		"Video":      {"mp4", "m4v", "mkv", "mov", "avi", "wmv", "webm", "flv", "mpg", "mpeg", "3gp"},
		"Audio":      {"mp3", "m4a", "aac", "flac", "wav", "ogg", "opus", "wma", "aiff", "alac"},
		"Archive":    {"zip", "gz", "tgz", "bz2", "xz", "zst", "7z", "rar", "tar", "iso", "dmg", "img", "cab", "jar"},
		"Document":   {"pdf", "doc", "docx", "odt", "rtf", "txt", "md", "xls", "xlsx", "ods", "ppt", "pptx", "odp", "pages", "numbers", "key", "epub"},
		"Code":       {"go", "py", "js", "ts", "jsx", "tsx", "c", "h", "cpp", "hpp", "cc", "cs", "java", "kt", "rs", "rb", "php", "swift", "sh", "bash", "zsh", "ps1", "bat", "html", "css", "scss", "sql", "lua", "pl"},
		"Data":       {"json", "csv", "tsv", "xml", "yaml", "yml", "toml", "ini", "db", "sqlite", "sqlite3", "parquet", "log"},
		"Executable": {"exe", "dll", "so", "dylib", "msi", "app", "apk", "deb", "rpm", "pkg", "bin"},
	}
	m := make(map[string]string)
	for category, exts := range byCategory {
		for _, ext := range exts {
			m[ext] = category
		}
	}
	return m
}()
