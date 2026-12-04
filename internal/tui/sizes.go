package tui

import (
	"context"
	"maps"
	"strconv"

	tea "charm.land/bubbletea/v2"

	"gitlab.com/tokenshift/hedgecut/internal/scan"
)

const (
	partialMark = "≥"
	countKeys   = " (esc) · "
)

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

// startCounting starts counting the sizes of folders not yet finished, and
// returns the commands that run the counter and pass on its reports.
func (m *Model) startCounting() tea.Cmd {
	ctx, cancel := context.WithCancel(context.Background())
	m.cancel, m.counting, m.resumeQueued = cancel, counting, false
	ch := make(chan progressMsg)
	root, done, links := m.tree.path, maps.Clone(m.sizes), m.links
	run := func() tea.Msg {
		defer close(ch)
		// Each report is held until the next arrives, so the last can be
		// marked final.
		var held *scan.Progress
		stopped := scan.Count(ctx, root, done, links, func(p scan.Progress) {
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
// waiting for the next one.
func (m *Model) applyProgress(msg progressMsg) tea.Cmd {
	maps.Copy(m.sizes, msg.progress.Done)
	clear(m.running)
	for _, r := range msg.progress.Running {
		m.running[r.Path] = r.Bytes
	}
	m.items = m.itemsBefore + msg.progress.Items
	if !msg.final {
		return next(msg.ch)
	}
	m.itemsBefore = m.items
	if !msg.stopped {
		m.counting = counted
		clear(m.running)
		return nil
	}
	m.counting = stopped
	if m.resumeQueued {
		return m.startCounting()
	}
	return nil
}

// toggleCounting stops counting, or resumes it once stopped.
func (m *Model) toggleCounting() tea.Cmd {
	switch m.counting {
	case counting:
		m.cancel()
		m.counting = stopping
	case stopping:
		m.resumeQueued = !m.resumeQueued
	case stopped:
		return m.startCounting()
	case notCounting, counted:
	}
	return nil
}

// sizeCell returns the size shown for the folder at path.
func (m Model) sizeCell(path string) string {
	if size, ok := m.sizes[path]; ok {
		switch {
		case size.Elsewhere:
			return unreportedCell
		case size.Partial:
			return partialMark + formatSize(size.Bytes)
		}
		return formatSize(size.Bytes)
	}
	bytes, running := m.running[path]
	switch m.counting {
	case notCounting:
		return ""
	case counting:
		if running {
			return formatSize(bytes) + m.spinner()
		}
		return m.spinner()
	case stopping, stopped:
		if running {
			return partialMark + formatSize(bytes)
		}
	case counted:
	}
	return unreportedCell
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
