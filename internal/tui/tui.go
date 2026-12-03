// Package tui is hedgecut's terminal user interface: a tree view of a folder's
// immediate entries, built on Bubble Tea.
package tui

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"gitlab.com/tokenshift/hedgecut/internal/scan"
)

const keyHelp = "↑/↓ pgup/pgdn home/end scroll · q quit"

// Model is the Bubble Tea model for the folder view.
type Model struct {
	root    string
	dir     *os.File
	entries []scan.Entry
	loaded  bool
	err     error
	width   int
	height  int
	offset  int // index of the first visible entry
}

// New returns a model that lists dir, whose absolute path is root. The model
// takes ownership of dir and closes it once the folder has been read.
func New(root string, dir *os.File) Model {
	return Model{root: root, dir: dir}
}

// Err returns the error from reading the folder, if any. The program quits
// when reading fails, so callers check Err after it exits.
func (m Model) Err() error {
	return m.err
}

type loadedMsg struct {
	entries []scan.Entry
	err     error
}

// Init starts reading the folder in the background.
func (m Model) Init() tea.Cmd {
	dir := m.dir
	return func() tea.Msg {
		entries, err := scan.List(dir)
		// The folder was only read, so a close error loses nothing.
		_ = dir.Close()
		return loadedMsg{entries, err}
	}
}

// Update handles terminal resizes, key presses, and the folder's contents
// arriving.
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
	case loadedMsg:
		m.loaded = true
		m.entries, m.err = msg.entries, msg.err
		if m.err != nil {
			return m, tea.Quit
		}
	case tea.KeyPressMsg:
		switch msg.String() {
		case "q", "ctrl+c":
			return m, tea.Quit
		case "up":
			m.offset--
		case "down":
			m.offset++
		case "pgup":
			m.offset -= m.rows()
		case "pgdown":
			m.offset += m.rows()
		case "home":
			m.offset = 0
		case "end":
			m.offset = len(m.entries)
		}
	}
	m.offset = max(0, min(m.offset, len(m.entries)-m.rows()))
	return m, nil
}

// rows returns how many entries fit between the root line and the footer.
func (m Model) rows() int {
	return max(0, m.height-2)
}

// View renders the root path, a screenful of entries, and a footer with the
// scroll position and keys, cut to the terminal's size.
func (m Model) View() tea.View {
	var view tea.View
	view.AltScreen = true
	if m.width == 0 || m.height == 0 {
		return view
	}

	lines := []string{displayName(m.root)}
	rows := m.rows()
	var list []string
	switch {
	case !m.loaded:
		list = []string{"  Loading…"}
	case len(m.entries) == 0:
		list = []string{"  (nothing to show)"}
	default:
		for _, e := range m.entries[m.offset:min(m.offset+rows, len(m.entries))] {
			name := displayName(e.Name)
			if e.IsDir {
				name += "/"
			}
			list = append(list, "  "+name)
		}
	}
	for len(list) < rows {
		list = append(list, "")
	}
	lines = append(lines, list...)

	footer := keyHelp
	if above, below := m.offset, len(m.entries)-m.offset-rows; above > 0 || below > 0 {
		footer = fmt.Sprintf("↑%d ↓%d  %s", above, max(0, below), keyHelp)
	}
	lines = append(lines, footer)

	view.SetContent(lipgloss.NewStyle().
		MaxWidth(m.width).
		MaxHeight(m.height).
		Render(strings.Join(lines, "\n")))
	return view
}

// displayName returns name as is if it is valid UTF-8 and printable, and
// otherwise quoted with Go escapes, so control characters and invalid bytes
// can't corrupt the screen.
func displayName(name string) string {
	if utf8.ValidString(name) && strings.IndexFunc(name, func(r rune) bool { return !unicode.IsPrint(r) }) < 0 {
		return name
	}
	return strconv.Quote(name)
}
