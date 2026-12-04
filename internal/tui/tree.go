package tui

import (
	"errors"
	"io/fs"
	"path/filepath"
	"strings"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"gitlab.com/tokenshift/hedgecut/internal/scan"
)

const (
	collapsedMarker = "▸ "
	expandedMarker  = "▾ "
	noMarker        = "  "
)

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
}

// listRow is one line of the listing: an entry, or a placeholder beneath an
// expanded folder while it loads, when it's empty, or when it can't be read.
type listRow struct {
	node        *node // nil for a placeholder
	placeholder string
	depth       int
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

// width returns the cells r's full Name text takes, with a folder's "/".
func (r listRow) width() int {
	w := ansi.StringWidth(r.prefix() + r.text())
	if r.node != nil && r.node.entry.IsDir {
		w++
	}
	return w
}

// flatten appends the rows for folder's contents, and those of its expanded
// subfolders, to rows.
func flatten(rows []listRow, folder *node) []listRow {
	depth := folder.depth + 1
	switch {
	case folder.state == loading:
		return append(rows, listRow{placeholder: "Loading…", depth: depth})
	case folder.state == failed:
		return append(rows, listRow{placeholder: "(cannot read: " + reason(folder.err) + ")", depth: depth})
	case len(folder.children) == 0:
		return append(rows, listRow{placeholder: "(nothing to show)", depth: depth})
	}
	for _, child := range folder.children {
		rows = append(rows, listRow{node: child, depth: depth})
		if child.expanded {
			rows = flatten(rows, child)
		}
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
// haven't been read.
func expand(folder *node) tea.Cmd {
	folder.expanded = true
	if folder.state != notLoaded {
		return nil
	}
	folder.state = loading
	folder.gen++
	path, gen := folder.path, folder.gen
	return func() tea.Msg {
		entries, err := scan.ListAt(path)
		return loadedMsg{folder: folder, gen: gen, entries: entries, err: err}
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

// setEntries makes entries folder's children.
func (folder *node) setEntries(entries []scan.Entry) {
	folder.state = ready
	folder.children = make([]*node, len(entries))
	for i, e := range entries {
		folder.children[i] = &node{entry: e, parent: folder, depth: folder.depth + 1, path: filepath.Join(folder.path, e.Name)}
	}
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
