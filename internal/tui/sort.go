package tui

import (
	"cmp"
	"slices"
	"strconv"
	"strings"

	"github.com/charmbracelet/x/ansi"

	"github.com/tokenshift/hedgecut/internal/scan"
)

// sortKey is one column the listing is sorted by.
type sortKey struct {
	title      string
	descending bool
}

// sortValue is what an entry sorts by in a column: text, or a number such as
// bytes or a time in nanoseconds. A column sets only one of them.
type sortValue struct {
	text   string
	number int64
}

func (a sortValue) compare(b sortValue) int {
	return cmp.Or(strings.Compare(a.text, b.text), cmp.Compare(a.number, b.number))
}

// allColumns is every column that can be sorted by, whether or not it's
// shown.
var allColumns = []column{nameColumn, typeColumn, sizeColumn, createdColumn, modifiedColumn}

// hasDetails reports whether d has arrived and could be read.
func hasDetails(d *scan.Details) bool {
	return d != nil && d.Err == nil
}

// sizeSortValue returns what the folder at path sorts by in the Size column:
// its total, its old total while being counted again, or its running total
// while being counted.
func (m Model) sizeSortValue(path string) (sortValue, bool) {
	size, ok := m.sizes[path]
	if !ok {
		size, ok = m.stale[path]
	}
	if ok {
		return sortValue{number: size.Bytes}, !size.Elsewhere
	}
	bytes, ok := m.running[path]
	return sortValue{number: bytes}, ok
}

// chooseSort cycles the column titled title through the sort: added last,
// ascending; then descending; then removed.
func (m *Model) chooseSort(title string) {
	// The slice is copied first, since earlier models may share it.
	m.sort = slices.Clone(m.sort)
	i := slices.IndexFunc(m.sort, func(k sortKey) bool { return k.title == title })
	switch {
	case i < 0:
		m.sort = append(m.sort, sortKey{title: title})
	case !m.sort[i].descending:
		m.sort[i].descending = true
	default:
		m.sort = slices.Delete(m.sort, i, i+1)
	}
}

// sortByKey chooses the column for digit key, counting the columns shown
// from 1 for Name. It reports whether key was such a digit.
func (m *Model) sortByKey(key string) bool {
	n, err := strconv.Atoi(key)
	if err != nil || len(key) != 1 {
		return false
	}
	if n == 0 {
		m.sort = nil
		return true
	}
	columns, _ := m.layout()
	shown := []column{nameColumn}
	for _, c := range columns {
		if !c.placeholder {
			shown = append(shown, c)
		}
	}
	if n <= len(shown) {
		m.chooseSort(shown[n-1].title)
	}
	return true
}

// sortOrder returns the order to list entries in under the sort, placing
// values that aren't known last in either direction and falling back to the
// default order, or nil for the default order itself.
func (m Model) sortOrder() func(a, b *node) int {
	if len(m.sort) == 0 {
		return nil
	}
	values := make([]func(*node, Model) (sortValue, bool), len(m.sort))
	for i, k := range m.sort {
		values[i] = allColumns[slices.IndexFunc(allColumns, func(c column) bool { return c.title == k.title })].sortValue
	}
	return func(a, b *node) int {
		for i, k := range m.sort {
			va, okA := values[i](a, m)
			vb, okB := values[i](b, m)
			switch {
			case okA && okB:
				c := va.compare(vb)
				if k.descending {
					c = -c
				}
				if c != 0 {
					return c
				}
			case okA:
				return -1
			case okB:
				return 1
			}
		}
		return scan.Compare(a.entry, b.entry)
	}
}

// sortMarker returns the mark shown after the title of a column in the sort,
// or "": its direction, and its priority when there's more than one.
func (m Model) sortMarker(title string) string {
	i := slices.IndexFunc(m.sort, func(k sortKey) bool { return k.title == title })
	if i < 0 {
		return ""
	}
	marker := " ▲"
	if m.sort[i].descending {
		marker = " ▼"
	}
	if len(m.sort) > 1 {
		marker += strconv.Itoa(i + 1)
	}
	return marker
}

// headerTitle returns title with its sort marker, cut to width by
// truncating the title, never the marker.
func (m Model) headerTitle(title string, width int) string {
	marker := m.sortMarker(title)
	return ansi.Truncate(title, max(0, width-ansi.StringWidth(marker)), ellipsis) + marker
}
