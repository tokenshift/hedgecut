// Package tui is hedgecut's terminal user interface: a table of a folder's
// immediate entries and their details, built on Bubble Tea.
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

// Styles use the terminal's basic colors, so they follow its theme. Bubble
// Tea drops the colors, keeping bold and faint, when NO_COLOR is set or the
// terminal has no color.
var (
	pathStyle    = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Cyan)
	headingStyle = lipgloss.NewStyle().Bold(true)
	folderStyle  = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Blue)
	footerStyle  = lipgloss.NewStyle().Faint(true)
)

// detailsChunk is how many entries' details are looked up per message, so
// they fill in progressively in a large folder.
const detailsChunk = 100

// Model is the Bubble Tea model for the folder view.
type Model struct {
	root    string
	dir     *os.File
	entries []scan.Entry
	// details holds the details of entries[:len(details)]; the rest are still
	// being looked up.
	details     []scan.Details
	showCreated bool
	loaded      bool
	err         error
	width       int
	height      int
	offset      int // index of the first visible entry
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
	entries     []scan.Entry
	showCreated bool
	err         error
}

type detailsMsg struct {
	details []scan.Details
}

// Init starts reading the folder in the background.
func (m Model) Init() tea.Cmd {
	dir := m.dir
	return func() tea.Msg {
		entries, err := scan.List(dir)
		showCreated := err == nil && scan.RecordsCreation(dir)
		// The folder was only read, so a close error loses nothing.
		_ = dir.Close()
		return loadedMsg{entries, showCreated, err}
	}
}

// lookUpDetails returns a command that looks up the next chunk of entries'
// details, or nil once every entry has them.
func (m Model) lookUpDetails() tea.Cmd {
	start := len(m.details)
	if start == len(m.entries) {
		return nil
	}
	root, chunk := m.root, m.entries[start:min(start+detailsChunk, len(m.entries))]
	return func() tea.Msg {
		details := make([]scan.Details, len(chunk))
		for i, e := range chunk {
			details[i] = scan.Lookup(root, e.Name)
		}
		return detailsMsg{details}
	}
}

// Update handles terminal resizes, key presses, and the folder's contents
// and details arriving.
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
	case loadedMsg:
		m.loaded = true
		m.entries, m.showCreated, m.err = msg.entries, msg.showCreated, msg.err
		if m.err != nil {
			return m, tea.Quit
		}
		cmd = m.lookUpDetails()
	case detailsMsg:
		m.details = append(m.details, msg.details...)
		cmd = m.lookUpDetails()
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
	return m, cmd
}

// rows returns how many entries fit between the header, the rule under it,
// and the footer.
func (m Model) rows() int {
	return max(0, m.height-4)
}

// View renders the root path, a header and a rule under it, a screenful of
// entries with the columns that fit, and a footer with the scroll position
// and keys, cut to the terminal's size. Separators run down from the header
// through every row, including messages and blank rows.
func (m Model) View() tea.View {
	var view tea.View
	view.AltScreen = true
	if m.width == 0 || m.height == 0 {
		return view
	}

	columns, nameWidth := layout(m.width, m.showCreated)
	titles := make([]string, len(columns))
	for i, c := range columns {
		titles[i] = headingStyle.Render(c.title)
	}
	blanks := make([]string, len(columns))
	lines := []string{
		pathStyle.Render(displayName(m.root)),
		tableRow(headingStyle.Render("Name"), nameWidth, columns, titles),
		ruleRow(nameWidth, columns),
	}
	rows := m.rows()
	var list []string
	switch {
	case !m.loaded:
		list = []string{tableRow("Loading…", nameWidth, columns, blanks)}
	case len(m.entries) == 0:
		list = []string{tableRow("(nothing to show)", nameWidth, columns, blanks)}
	default:
		for i := m.offset; i < min(m.offset+rows, len(m.entries)); i++ {
			list = append(list, m.entryRow(i, nameWidth, columns))
		}
	}
	for len(list) < rows {
		list = append(list, tableRow("", nameWidth, columns, blanks))
	}
	lines = append(lines, list...)

	footer := keyHelp
	if above, below := m.offset, len(m.entries)-m.offset-rows; above > 0 || below > 0 {
		footer = fmt.Sprintf("↑%d ↓%d  %s", above, max(0, below), keyHelp)
	}
	lines = append(lines, footerStyle.Render(footer))

	view.SetContent(lipgloss.NewStyle().
		MaxWidth(m.width).
		MaxHeight(m.height).
		Render(strings.Join(lines, "\n")))
	return view
}

// entryRow renders entry i's name and its cells in columns.
func (m Model) entryRow(i, nameWidth int, columns []column) string {
	e := m.entries[i]
	var d *scan.Details
	if i < len(m.details) {
		d = &m.details[i]
	}
	cells := make([]string, len(columns))
	for j, c := range columns {
		cells[j] = c.value(e, d)
	}
	return tableRow(nameCell(e, nameWidth), nameWidth, columns, cells)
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
