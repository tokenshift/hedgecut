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

	"github.com/tokenshift/hedgecut/internal/scan"
)

const (
	indent       = "  "
	gap          = " │ "
	doubleGap    = " ║ "
	rule         = "─"
	cross        = "┼"
	doubleCross  = "╫"
	minNameWidth = 20
	// minColumnWidth is the narrowest a detail column can be resized to.
	minColumnWidth = 3
	// placeholderTitle heads a hidden column's placeholder in column mode.
	placeholderTitle = "·"
	ellipsis         = "…"

	unreadableCell = "?"
	unreportedCell = "—"
)

// column is one of the detail columns shown beside Name.
type column struct {
	title      string
	width      int
	alignRight bool
	// value returns the cell for n in m.
	value func(n *node, m Model) string
	// sortValue returns what n sorts by in this column, and false while that
	// isn't known.
	sortValue func(n *node, m Model) (sortValue, bool)
	// doubled is set when the user has hidden columns just before this one:
	// its left border is drawn doubled, and dragging it shows reveal, the
	// first of them.
	doubled bool
	reveal  string
	// placeholder marks a column with no values: a hidden column shown in
	// column mode, or the marker after the last column for hidden columns
	// there.
	placeholder bool
}

var (
	// nameColumn is used for its title and sorting; the Name column's layout
	// and cells are drawn separately.
	nameColumn = column{title: "Name", sortValue: func(n *node, _ Model) (sortValue, bool) {
		return sortValue{text: strings.ToLower(n.entry.Name)}, true
	}}
	typeColumn = column{title: "Type", width: 10, value: func(n *node, _ Model) string {
		return typeLabel(n.entry)
	}, sortValue: func(n *node, _ Model) (sortValue, bool) {
		return sortValue{text: strings.ToLower(typeLabel(n.entry))}, true
	}}
	sizeColumn = column{title: "Size", width: 10, alignRight: true, value: func(n *node, m Model) string {
		if n.entry.IsDir {
			return m.sizeCell(n.path)
		}
		d := n.details
		if cell, ok := m.detailsState(d); !ok {
			return cell
		}
		return formatSize(d.Size)
	}, sortValue: func(n *node, m Model) (sortValue, bool) {
		if n.entry.IsDir {
			return m.sizeSortValue(n.path)
		}
		if !hasDetails(n.details) {
			return sortValue{}, false
		}
		return sortValue{number: n.details.Size}, true
	}}
	createdColumn = column{title: "Created", width: 16, value: func(n *node, m Model) string {
		d := n.details
		if cell, ok := m.detailsState(d); !ok {
			return cell
		}
		if d.Created.IsZero() {
			return unreportedCell
		}
		return formatTime(d.Created)
	}, sortValue: func(n *node, _ Model) (sortValue, bool) {
		if !hasDetails(n.details) || n.details.Created.IsZero() {
			return sortValue{}, false
		}
		return sortValue{number: n.details.Created.UnixNano()}, true
	}}
	modifiedColumn = column{title: "Modified", width: 16, value: func(n *node, m Model) string {
		d := n.details
		if cell, ok := m.detailsState(d); !ok {
			return cell
		}
		return formatTime(d.Modified)
	}, sortValue: func(n *node, _ Model) (sortValue, bool) {
		if !hasDetails(n.details) {
			return sortValue{}, false
		}
		return sortValue{number: n.details.Modified.UnixNano()}, true
	}}
)

// detailsState returns the cell to show instead of a value, and false, while
// d hasn't arrived or couldn't be read.
func (m Model) detailsState(d *scan.Details) (string, bool) {
	switch {
	case d == nil:
		return m.spinner(), false
	case d.Err != nil:
		return unreadableCell, false
	}
	return "", true
}

// detailColumns returns the detail columns in display order, at their
// default widths, including Created if showCreated.
func detailColumns(showCreated bool) []column {
	if showCreated {
		return []column{typeColumn, sizeColumn, createdColumn, modifiedColumn}
	}
	return []column{typeColumn, sizeColumn, modifiedColumn}
}

// layout returns those of columns that fit beside a Name of at least
// minNameWidth cells in a terminal width cells wide, in display order, and
// the width left for Name. Columns are dropped lowest-priority first.
func layout(width int, columns []column) ([]column, int) {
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
		b.WriteString(paint(c.separator()+fit(cells[i], c.width, c.alignRight), selected))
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
		crossing := cross
		if c.doubled {
			crossing = doubleCross
		}
		b.WriteString(rule + crossing + strings.Repeat(rule, c.width+1))
	}
	return b.String()
}

// separator returns the border drawn before c.
func (c column) separator() string {
	if c.doubled {
		return doubleGap
	}
	return gap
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
