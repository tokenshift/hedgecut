package tui

import (
	"context"
	"maps"
	"path/filepath"
	"slices"
	"strconv"

	tea "charm.land/bubbletea/v2"

	"github.com/tokenshift/hedgecut/internal/scan"
)

const partialMark = "≥"

// countState is how far folder sizes have been counted.
type countState int

const (
	notCounting countState = iota // before the root is listed
	counting
	stopping // cancelled, waiting for the counter to end
	stopped
	counted
)

// progressMsg carries one report from the counter. The last one of a run is
// final, and stopped if the run was cancelled.
type progressMsg struct {
	progress scan.Progress
	final    bool
	stopped  bool
	ch       <-chan progressMsg
}

// job is a folder to count, with everything beneath it. The first count of
// the tree is a job for the root; refreshing a folder adds one for it.
type job struct {
	path string
	// started reports that the folder's sizes from before the job have been
	// set aside, to be counted again.
	started bool
	// before is the folder's size that the finished sizes of its ancestors
	// include, so they can be adjusted by the difference once it's counted.
	before scan.Size
}

// startCounting starts counting the first active job, and returns the
// commands that run the counter and pass on its reports.
func (m *Model) startCounting() tea.Cmd {
	j := m.active[0]
	if m.counting == counted {
		m.items, m.itemsBefore = 0, 0
	}
	forget := false
	if !j.started {
		j.before = m.baseSize(j)
		j.started, forget = true, true
		for path, size := range m.sizes {
			if !scan.Within(path, j.path) {
				continue
			}
			if _, ok := m.stale[path]; !ok {
				m.stale[path] = size
			}
			delete(m.sizes, path)
		}
	}
	ctx, cancel := context.WithCancel(context.Background())
	m.cancel, m.counting, m.run = cancel, counting, j
	ch := make(chan progressMsg)
	path, done, links := j.path, maps.Clone(m.sizes), m.links
	// A folder beneath with a count of its own still to finish, such as the
	// stopped count of a root moved up from, is taken at the size the
	// finished sizes above it include; finishing it adjusts them.
	for _, k := range slices.Concat(m.active, m.paused) {
		if k != j && k.path != j.path && scan.Within(k.path, j.path) {
			done[k.path] = m.baseSize(k)
		}
	}
	run := func() tea.Msg {
		defer close(ch)
		if forget {
			links.Forget(path)
		}
		// Each report is held until the next arrives, so the last can be
		// marked final.
		var held *scan.Progress
		stopped := scan.Count(ctx, path, done, links, func(p scan.Progress) {
			if held != nil {
				ch <- progressMsg{progress: *held, ch: ch}
			}
			held = &p
		})
		ch <- progressMsg{progress: *held, final: true, stopped: stopped, ch: ch}
		return nil
	}
	return tea.Batch(run, next(ch))
}

// baseSize returns the size of job k's folder that the finished sizes of
// its ancestors include: the one set aside when it started, or else the one
// it would set aside.
func (m Model) baseSize(k *job) scan.Size {
	if k.started {
		return k.before
	}
	if old, ok := m.stale[k.path]; ok {
		return old
	}
	return m.sizes[k.path]
}

// next returns a command that waits for the counter's next report.
func next(ch <-chan progressMsg) tea.Cmd {
	return func() tea.Msg {
		if msg, ok := <-ch; ok {
			return msg
		}
		return nil
	}
}

// applyProgress records a report from the counter, and returns the command
// waiting for the next one, or, after the last, starting the next job.
func (m *Model) applyProgress(msg progressMsg) tea.Cmd {
	j := m.run
	// A run cancelled by moving the root may still report folders outside it.
	for path, size := range msg.progress.Done {
		if scan.Within(path, m.tree.path) {
			m.sizes[path] = size
		}
	}
	forgetWithin(m.running, j.path)
	for _, r := range msg.progress.Running {
		if scan.Within(r.Path, m.tree.path) {
			m.running[r.Path] = r.Bytes
		}
	}
	m.items = m.itemsBefore + msg.progress.Items
	if !msg.final {
		return next(msg.ch)
	}
	m.itemsBefore = m.items
	m.run = nil
	if !msg.stopped && m.queued(j) {
		m.finish(j)
	}
	return m.continueCounting()
}

// finish ends job j once its folder is counted: the finished sizes above it
// change by as much as its own did, and its old sizes are dropped.
func (m *Model) finish(j *job) {
	isJ := func(k *job) bool { return k == j }
	m.active, m.paused = slices.DeleteFunc(m.active, isJ), slices.DeleteFunc(m.paused, isJ)
	size := m.sizes[j.path]
	bytes, unread := size.Bytes-j.before.Bytes, size.Unread-j.before.Unread
	adjust := func(s *scan.Size) {
		s.Bytes += bytes
		s.Unread += unread
	}
	for path := j.path; path != m.tree.path; {
		path = filepath.Dir(path)
		if s, ok := m.sizes[path]; ok && !s.Elsewhere {
			adjust(&s)
			m.sizes[path] = s
		}
	}
	// A started job above j has its old size set aside, which the finished
	// sizes above it now include the difference in.
	for _, k := range slices.Concat(m.active, m.paused) {
		if k.started && scan.Within(j.path, k.path) {
			adjust(&k.before)
		}
	}
	forgetWithin(m.stale, j.path)
	forgetWithin(m.running, j.path)
}

// forgetWithin deletes the entries of sizes at or beneath dir.
func forgetWithin[V any](sizes map[string]V, dir string) {
	maps.DeleteFunc(sizes, func(path string, _ V) bool { return scan.Within(path, dir) })
}

// continueCounting starts the next active job if the counter is free, or
// records that counting is stopped or finished when there's none.
func (m *Model) continueCounting() tea.Cmd {
	switch {
	case m.run != nil:
	case len(m.active) > 0:
		return m.startCounting()
	case len(m.paused) > 0:
		m.counting = stopped
	default:
		m.counting = counted
		clear(m.running)
	}
	return nil
}

// refreshSizes counts the folder at path again, cancelling counts it
// replaces: those of folders beneath it, and the one under way if that's
// beneath it or contains it, which resumes afterwards. A folder on another
// filesystem isn't counted.
func (m *Model) refreshSizes(path string) tea.Cmd {
	if m.sizes[path].Elsewhere {
		return nil
	}
	replaced := func(j *job) bool { return scan.Within(j.path, path) }
	if m.run != nil && (replaced(m.run) || scan.Within(path, m.run.path)) {
		m.cancel()
	}
	m.active = slices.Insert(slices.DeleteFunc(m.active, replaced), 0, &job{path: path})
	m.paused = slices.DeleteFunc(m.paused, replaced)
	return m.continueCounting()
}

// toggleCounting stops counting, or resumes it once stopped.
func (m *Model) toggleCounting() tea.Cmd {
	switch {
	case len(m.active) > 0:
		m.paused, m.active = slices.Concat(m.active, m.paused), nil
		if m.run != nil {
			m.cancel()
			m.counting = stopping
		}
	case len(m.paused) > 0:
		m.active, m.paused = m.paused, nil
		return m.continueCounting()
	}
	return nil
}

// sizeCell returns the size shown for the folder at path. A size from before
// a refresh is shown with the progress indicator while it's being counted
// again, and as a lower bound while that's stopped.
func (m Model) sizeCell(path string) string {
	busy, busyOld := jobsAt(m.active, path)
	paused, pausedOld := jobsAt(m.paused, path)
	size, ok := m.sizes[path]
	stale := false
	if !ok {
		size, stale = m.stale[path]
		ok = stale
	}
	if ok {
		if size.Elsewhere {
			return unreportedCell
		}
		busyOld = busyOld || stale && busy
		cell := formatSize(size.Bytes)
		if size.Partial() || (pausedOld || stale) && !busyOld {
			cell = partialMark + cell
		}
		if busyOld {
			cell += m.spinner()
		}
		return cell
	}
	bytes, running := m.running[path]
	switch {
	case busy && running:
		return formatSize(bytes) + m.spinner()
	case busy:
		return m.spinner()
	case paused && running:
		return partialMark + formatSize(bytes)
	case m.counting == notCounting:
		return ""
	}
	return unreportedCell
}

// jobsAt reports whether one of jobs counts the folder at path, and whether
// its size there is an old one: the job contains it but hasn't started, or
// the job is beneath it, so its size will change.
func jobsAt(jobs []*job, path string) (counts, old bool) {
	for _, j := range jobs {
		switch {
		case scan.Within(path, j.path):
			counts, old = true, old || !j.started
		case scan.Within(j.path, path):
			counts, old = true, true
		}
	}
	return counts, old
}

// countText returns the footer's clickable counting progress, or "" when
// there's none to show.
func (m Model) countText() string {
	switch m.counting {
	case counting:
		return "counting: " + groupDigits(m.items) + " items " + m.spinner()
	case stopping, stopped:
		return "counting stopped"
	case notCounting, counted:
	}
	return ""
}

// groupDigits returns n in decimal with commas between groups of three
// digits.
func groupDigits(n int) string {
	s := strconv.Itoa(n)
	for i := len(s) - 3; i > 0; i -= 3 {
		s = s[:i] + "," + s[i:]
	}
	return s
}
