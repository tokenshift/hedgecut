package tui

import (
	"maps"
	"path/filepath"
	"slices"
	"strings"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/tokenshift/hedgecut/internal/scan"
)

// upName is the name of the row standing for the root's parent.
const upName = ".."

// atTop reports whether the root is the top of its filesystem's paths, such
// as / or C:\, so it has no parent to move up to.
func (m Model) atTop() bool {
	return filepath.Dir(m.tree.path) == m.tree.path
}

// focus makes the folder the per-folder hidden toggle applies to the root,
// letting go of everything outside it. Nothing happens on the .. row, on a
// top-level file, or before the tree is first listed.
func (m *Model) focus() tea.Cmd {
	f := m.hiddenTarget()
	if f == nil || f == m.tree || m.counting == notCounting {
		return nil
	}
	shown := f.showsHidden(m.showHidden)
	f.own = inherit
	if shown != m.showHidden {
		f.own = hide
		if shown {
			f.own = show
		}
	}
	f.parent = nil
	shiftDepth(f, -1-f.depth)
	m.tree = f
	if m.cursor == f {
		m.cursor = nil
	}
	m.pruneOutside()
	return tea.Batch(expand(f), m.continueCounting())
}

// climb makes the root's parent the root. The old root becomes its parent's
// entry with everything already read about it kept, the parent is listed,
// and its other entries are counted. Nothing happens at the top, or before
// the tree is first listed.
func (m *Model) climb() tea.Cmd {
	if m.atTop() || m.counting == notCounting {
		return nil
	}
	old := m.tree
	parent := &node{
		path:        filepath.Dir(old.path),
		depth:       -1,
		entry:       scan.Entry{IsDir: true},
		expanded:    true,
		state:       ready,
		children:    []*node{old},
		climbedFrom: old,
	}
	old.parent, old.entry.Name = parent, filepath.Base(old.path)
	shiftDepth(old, 1)
	m.tree = parent
	if m.cursor == m.up || m.cursor == nil {
		m.cursor = old
	}
	m.active = append(m.active, &job{path: parent.path, started: true})
	return tea.Batch(relist(parent), m.continueCounting())
}

// climbTo climbs until the root is the folder at path, one of its ancestors.
func (m *Model) climbTo(path string) tea.Cmd {
	var cmds []tea.Cmd
	for m.tree.path != path {
		from := m.tree
		cmds = append(cmds, m.climb())
		if m.tree == from {
			break
		}
	}
	return tea.Batch(cmds...)
}

// activate does what Enter and a double-click do on n: climb on the .. row,
// and expand or collapse a folder.
func (m *Model) activate(n *node) tea.Cmd {
	if n == m.up {
		return m.climb()
	}
	return toggle(n)
}

// clickPath climbs to the root's ancestor whose name is at cell x of the path
// line. A click on the root's own name, past the path, on the ellipsis of a
// path cut to fit, or on a path shown quoted does nothing.
func (m *Model) clickPath(x int) tea.Cmd {
	path := m.tree.path
	shown, _ := m.pathParts()
	if displayName(path) != path || x >= ansi.StringWidth(strings.TrimSuffix(shown, ellipsis)) {
		return nil
	}
	var ancestors []string
	for p := path; filepath.Dir(p) != p; {
		p = filepath.Dir(p)
		ancestors = append([]string{p}, ancestors...)
	}
	for _, a := range ancestors {
		if x < ansi.StringWidth(a) {
			return m.climbTo(a)
		}
	}
	return nil
}

// shiftDepth adds by to the depth of n and every node beneath it that has
// been read.
func shiftDepth(n *node, by int) {
	n.depth += by
	for _, child := range n.children {
		shiftDepth(child, by)
	}
}

// attached reports whether n is in the tree beneath the root, rather than
// let go by moving the root.
func (m Model) attached(n *node) bool {
	for ; n != nil; n = n.parent {
		if n == m.tree {
			return true
		}
	}
	return false
}

// pruneOutside lets go of the sizes, hard-link records, and counting jobs
// outside the root. A job containing the root is replaced by one for the
// root, which goes on from what's been counted, unless the root's count is
// already finished.
func (m *Model) pruneOutside() {
	root := m.tree.path
	forgetOutside(m.sizes, root)
	forgetOutside(m.stale, root)
	forgetOutside(m.running, root)
	m.links.Retain(root)
	replaced := false
	keep := func(jobs []*job) []*job {
		var kept []*job
		for _, j := range jobs {
			switch {
			case scan.Within(j.path, root):
				kept = append(kept, j)
			case scan.Within(root, j.path) && !replaced:
				replaced = true
				if _, done := m.sizes[root]; done && j.started {
					continue
				}
				kept = append(kept, &job{path: root, started: j.started, before: m.stale[root]})
			}
		}
		return kept
	}
	m.active, m.paused = keep(m.active), keep(m.paused)
	if m.run != nil && !m.queued(m.run) {
		m.cancel()
	}
}

// queued reports whether j is still one of the jobs to count.
func (m Model) queued(j *job) bool {
	return slices.Contains(m.active, j) || slices.Contains(m.paused, j)
}

// forgetOutside deletes the entries of sizes not at or beneath dir.
func forgetOutside[V any](sizes map[string]V, dir string) {
	maps.DeleteFunc(sizes, func(path string, _ V) bool { return !scan.Within(path, dir) })
}
