package tui

import (
	"slices"
	"time"

	tea "charm.land/bubbletea/v2"
)

// spinnerFrames are the animated progress indicator's frames, each one cell
// wide like the "…" it replaces. Braille, unlike a |/-\ spinner, can't be
// mistaken for the column separator beside the Size cell.
var spinnerFrames = []string{"⠋", "⠙", "⠹", "⠸", "⠼", "⠴", "⠦", "⠧", "⠇", "⠏"}

const frameInterval = 100 * time.Millisecond

// frameMsg advances the progress indicator to its next frame.
type frameMsg struct{}

// tick returns the command that sends the next frameMsg. Tests replace it so
// they never wait on a timer.
var tick = func() tea.Cmd {
	return tea.Tick(frameInterval, func(time.Time) tea.Msg { return frameMsg{} })
}

// spinner returns the progress indicator's current frame.
func (m Model) spinner() string {
	return spinnerFrames[m.frame%len(spinnerFrames)]
}

// busy reports whether anything on the listing or in the footer is in
// progress, and so shows the indicator.
func (m Model) busy() bool {
	return m.counting == counting || m.tree.relisting || slices.ContainsFunc(m.list, func(r listRow) bool {
		return r.loading || r.node != nil && r.node != m.up && (r.node.details == nil || r.node.relisting)
	})
}

// animate returns a command for the next frame if anything is in progress
// and none is pending, so the indicator moves only while there's work.
func (m *Model) animate() tea.Cmd {
	if m.ticking || !m.busy() {
		return nil
	}
	m.ticking = true
	return tick()
}
