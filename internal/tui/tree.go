package tui

import (
	"errors"
	"io/fs"
	"path/filepath"
	"slices"
	"strings"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/tokenshift/hedgecut/internal/scan"
)

const (
	collapsedMarker = "▸ "
	expandedMarker  = "▾ "
	noMarker        = "  "
)

// setting is a folder's own choice about showing hidden entries in it and
// beneath it.
type setting int

const (
	inherit setting = iota
	show
	hide
)

// resolve returns whether hidden entries are shown under s, given whether
// they would be shown by inheritance.
func (s setting) resolve(inherited bool) bool {
	if s == inherit {
		return inherited
	}
	return s == show
}

type loadState int

const (
	notLoaded loadState = iota
	loading
	ready
	failed
)

// node is a folder or an entry in the tree. The root node is the listed
// folder itself; every other node is one entry of its parent.
type node struct {
	entry scan.Entry
	// details is nil until the entry's details have been looked up.
	details *scan.Details
	parent  *node
	// depth is 0 for the root folder's entries, and -1 for the root itself.
	depth int
	path  string

	// The fields below apply to folders only.
	expanded bool
	state    loadState
	// gen identifies the current read of the folder, so results of a read
	// abandoned by collapsing it are ignored.
	gen      int
	err      error
	children []*node
	// detailed is how many children have their details.
	detailed int
	// sorted is children in the order they were last listed in under a
	// sort, kept so that sorting again starts from nearly sorted entries.
	sorted []*node
	own    setting
	// stale reports that the folder's contents are out of date, to be read
	// again when it's next shown; relisting that they're being read again
	// while the old ones are still shown.
	stale, relisting bool
	// removed reports that the entry was gone when its folder was relisted.
	removed bool
	// climbedFrom is the old root, for a folder made the root by moving up
	// from it, until the folder is listed. It stays the folder's entry if the
	// folder can't be read.
	climbedFrom *node
}

// showsHidden reports whether hidden entries are shown in folder n, where
// global is the setting everywhere.
func (n *node) showsHidden(global bool) bool {
	if n == nil {
		return global
	}
	return n.own.resolve(n.parent.showsHidden(global))
}

// toggleHidden flips whether hidden entries are shown in folder n and
// beneath it. The folder keeps a setting of its own only if it differs from
// what it would inherit.
func (n *node) toggleHidden(global bool) {
	want, inherited := !n.showsHidden(global), n.parent.showsHidden(global)
	switch {
	case want == inherited:
		n.own = inherit
	case want:
		n.own = show
	default:
		n.own = hide
	}
}

// clearHidden removes the settings of n and every folder beneath it.
func (n *node) clearHidden() {
	n.own = inherit
	for _, child := range n.children {
		child.clearHidden()
	}
}

// symbol returns the mark shown after folder n's name when its own setting
// differs from the setting everywhere, or "".
func (n *node) symbol(global bool) string {
	switch {
	case n.own == inherit || (n.own == show) == global:
		return ""
	case n.own == show:
		return " •"
	}
	return " ◦"
}

// listRow is one line of the listing: an entry, or a placeholder beneath an
// expanded folder while it loads, when it's empty, or when it can't be read.
type listRow struct {
	node        *node // nil for a placeholder
	placeholder string
	loading     bool // the placeholder for a folder being listed
	depth       int
	// tail follows the name and is kept when it is truncated: a folder's "/"
	// and its symbol.
	tail string
}

// prefix returns the indentation and marker that precede r's name.
func (r listRow) prefix() string {
	marker := noMarker
	switch {
	case r.node == nil || !r.node.entry.IsDir:
	case r.node.expanded:
		marker = expandedMarker
	default:
		marker = collapsedMarker
	}
	return strings.Repeat(indent, r.depth) + marker
}

// text returns r's name or placeholder message, safe to display.
func (r listRow) text() string {
	if r.node == nil {
		return r.placeholder
	}
	return displayName(r.node.entry.Name)
}

// width returns the cells r's full Name text takes, with its tail.
func (r listRow) width() int {
	return ansi.StringWidth(r.prefix() + r.text() + r.tail)
}

// flatten appends the rows for folder's contents, and those of its expanded
// subfolders, to rows. Hidden entries are left out where they aren't shown;
// shown says whether they are in folder, global is the setting everywhere,
// spinner the progress indicator for folders being listed, and order, if not
// nil, the order to list each folder's entries in instead of the default.
func flatten(rows []listRow, folder *node, shown, global bool, spinner string, order func(a, b *node) int) []listRow {
	depth := folder.depth + 1
	if folder.state == loading {
		return append(rows, listRow{placeholder: "Loading" + spinner, loading: true, depth: depth})
	}
	if folder.state == failed {
		rows = append(rows, listRow{placeholder: "(cannot read: " + reason(folder.err) + ")", depth: depth})
		if len(folder.children) == 0 {
			return rows
		}
	}
	children := folder.children
	if order != nil {
		// Sorting a copy keeps children in listing order, which looking up
		// details relies on.
		if folder.sorted == nil {
			folder.sorted = slices.Clone(folder.children)
		}
		slices.SortFunc(folder.sorted, order)
		children = folder.sorted
	}
	empty := true
	for _, child := range children {
		if child.entry.Hidden && !shown {
			continue
		}
		empty = false
		r := listRow{node: child, depth: depth}
		if child.entry.IsDir {
			r.tail = "/" + child.symbol(global)
			if child.relisting {
				r.tail = "/" + spinner + child.symbol(global)
			}
		}
		rows = append(rows, r)
		if child.expanded {
			rows = flatten(rows, child, child.own.resolve(shown), global, spinner, order)
		}
	}
	if empty && folder.state != failed {
		rows = append(rows, listRow{placeholder: "(nothing to show)", depth: depth})
	}
	return rows
}

// reason returns why a folder couldn't be read, without the path, which the
// tree already shows.
func reason(err error) string {
	if pathErr, ok := errors.AsType[*fs.PathError](err); ok {
		err = pathErr.Err
	}
	return displayName(err.Error())
}

type loadedMsg struct {
	folder      *node
	gen         int
	entries     []scan.Entry
	showCreated bool
	err         error
}

type detailsMsg struct {
	folder  *node
	gen     int
	details []scan.Details
}

// expand shows folder's contents, and returns a command reading them if they
// haven't been read or are out of date.
func expand(folder *node) tea.Cmd {
	folder.expanded = true
	if folder.state != notLoaded && !folder.stale {
		return nil
	}
	return relist(folder)
}

// relist returns a command reading folder's contents. Contents already read
// stay shown until the new ones arrive; a folder that couldn't be read shows
// that it's loading.
func relist(folder *node) tea.Cmd {
	folder.stale = false
	if folder.state == ready {
		folder.relisting = true
	} else {
		folder.state = loading
	}
	folder.gen++
	path, gen := folder.path, folder.gen
	return func() tea.Msg {
		entries, err := scan.ListAt(path)
		return loadedMsg{folder: folder, gen: gen, entries: entries, err: err}
	}
}

// markStale marks folder and every folder beneath it whose contents have
// been read as out of date.
func markStale(folder *node) {
	if folder.state == notLoaded {
		return
	}
	folder.stale = true
	for _, child := range folder.children {
		markStale(child)
	}
}

// collapse hides folder's contents. A read under way is abandoned, and a
// failed one forgotten, so expanding again reads the folder afresh.
func collapse(folder *node) {
	folder.expanded = false
	if folder.state == loading || folder.state == failed {
		folder.state, folder.err = notLoaded, nil
		folder.gen++
	}
}

// toggle expands or collapses n if it is a folder.
func toggle(n *node) tea.Cmd {
	switch {
	case !n.entry.IsDir:
	case n.expanded:
		collapse(n)
	default:
		return expand(n)
	}
	return nil
}

// setEntries makes entries folder's children. A child already there, with
// the same name and kind, is kept with its state and details, which are
// looked up again; the others are marked removed.
func (folder *node) setEntries(entries []scan.Entry) {
	type key struct {
		name  string
		isDir bool
	}
	old := make(map[key]*node, len(folder.children))
	for _, child := range folder.children {
		old[key{child.entry.Name, child.entry.IsDir}] = child
	}
	folder.state, folder.relisting, folder.err, folder.climbedFrom = ready, false, nil, nil
	folder.sorted, folder.detailed = nil, 0
	folder.children = make([]*node, len(entries))
	for i, e := range entries {
		k := key{e.Name, e.IsDir}
		child, ok := old[k]
		if ok {
			delete(old, k)
			child.entry = e
		} else {
			child = &node{entry: e, parent: folder, depth: folder.depth + 1, path: filepath.Join(folder.path, e.Name)}
		}
		folder.children[i] = child
	}
	for _, child := range old {
		child.removed = true
	}
}

// relistStale returns the commands relisting folder's expanded children that
// are out of date.
func relistStale(folder *node) tea.Cmd {
	var cmds []tea.Cmd
	for _, child := range folder.children {
		if child.expanded && child.stale {
			cmds = append(cmds, relist(child))
		}
	}
	return tea.Batch(cmds...)
}

// lookUpDetails returns a command that looks up the next chunk of folder's
// children's details, or nil once every child has them.
func lookUpDetails(folder *node) tea.Cmd {
	start := folder.detailed
	if start == len(folder.children) {
		return nil
	}
	chunk := folder.children[start:min(start+detailsChunk, len(folder.children))]
	names := make([]string, len(chunk))
	for i, child := range chunk {
		names[i] = child.entry.Name
	}
	path, gen := folder.path, folder.gen
	return func() tea.Msg {
		details := make([]scan.Details, len(names))
		for i, name := range names {
			details[i] = scan.Lookup(path, name)
		}
		return detailsMsg{folder: folder, gen: gen, details: details}
	}
}
