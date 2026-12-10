// Package tui is hedgecut's terminal user interface: a tree of a folder's
// entries and their details, built on Bubble Tea.
package tui

import (
	"context"
	"os"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/tokenshift/hedgecut/internal/scan"
)

// Styles use the terminal's basic colors, so they follow its theme. Bubble
// Tea drops the colors, keeping bold, faint, and reverse, when NO_COLOR is set
// or the terminal has no color.
var (
	pathStyle    = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Cyan)
	headingStyle = lipgloss.NewStyle().Bold(true)
	folderStyle  = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Blue)
	footerStyle  = lipgloss.NewStyle().Faint(true)
	cursorStyle  = lipgloss.NewStyle().Reverse(true)
)

const (
	scrolledNameMarker  = "‹ "
	headerLines         = 3 // the path, the header, and the rule under it
	wheelRows           = 3
	nameScrollStep      = 4
	doubleClickInterval = 400 * time.Millisecond
)

// detailsChunk is how many entries' details are looked up per message, so
// they fill in progressively in a large folder.
const detailsChunk = 100

// Model is the Bubble Tea model for the folder view.
type Model struct {
	dir  *os.File
	tree *node
	// up is the .. row's node, standing for the root's parent.
	up *node
	// list is the tree's visible rows, rebuilt after every update.
	list        []listRow
	cursor      *node
	showCreated bool
	// showHidden is whether hidden entries are shown everywhere, except in
	// folders with settings of their own.
	showHidden bool
	// sort is the columns entries are sorted by, highest priority first, or
	// empty for the default order.
	sort []sortKey
	// widths holds the column widths the user has set, and hiddenColumns
	// the columns they've hidden, by title.
	widths        map[string]int
	hiddenColumns map[string]bool
	// columnMode is whether column mode is on, and selectedColumn the title
	// of the column it acts on.
	columnMode     bool
	selectedColumn string
	// helpOpen is whether the help panel is shown, and help its lines,
	// laid out for the terminal's width after every update.
	helpOpen bool
	help     []string
	drag     columnDrag
	// sizes holds the finished folders' sizes by path, and running the
	// bytes counted so far in unfinished ones.
	sizes    map[string]scan.Size
	running  map[string]int64
	counting countState
	// items is how many entries have been counted, itemsBefore how many of
	// them by earlier runs, before counting was stopped.
	items, itemsBefore int
	cancel             context.CancelFunc
	// links is handed to one counter run at a time.
	links *scan.Links
	// active holds the folders to count, in order, and paused those whose
	// counting is stopped; run is the one being counted, if any.
	active, paused []*job
	run            *job
	// stale holds the sizes from before a refresh, shown until the folders'
	// new sizes are counted.
	stale      map[string]scan.Size
	err        error
	width      int
	height     int
	offset     int // index of the first visible row
	nameScroll int // cells the Name column is scrolled sideways
	lastClick  click
	// frame is the progress indicator's frame, and ticking whether the next
	// one is pending.
	frame   int
	ticking bool
	now     func() time.Time
}

// click is a left click on an entry, kept to recognize a double-click.
type click struct {
	node *node
	// reveal is the first hidden column marked by a clicked doubled border.
	reveal string
	at     time.Time
}

// New returns a model that lists dir, whose absolute path is root. The model
// takes ownership of dir and closes it once the folder has been read.
func New(root string, dir *os.File) Model {
	return Model{
		dir:     dir,
		tree:    &node{path: root, depth: -1, entry: scan.Entry{IsDir: true}, expanded: true, state: loading},
		up:      &node{entry: scan.Entry{Name: upName}},
		now:     time.Now,
		sizes:   make(map[string]scan.Size),
		stale:   make(map[string]scan.Size),
		running: make(map[string]int64),
		links:   &scan.Links{},
	}
}

// Err returns the error from reading the folder, if any. The program quits
// when reading fails, so callers check Err after it exits.
func (m Model) Err() error {
	return m.err
}

// Init starts reading the folder in the background.
func (m Model) Init() tea.Cmd {
	dir, folder, gen := m.dir, m.tree, m.tree.gen
	return func() tea.Msg {
		entries, err := scan.List(dir)
		showCreated := err == nil && scan.RecordsCreation(dir)
		// The folder was only read, so a close error loses nothing.
		_ = dir.Close()
		return loadedMsg{folder: folder, gen: gen, entries: entries, showCreated: showCreated, err: err}
	}
}

// Update handles terminal resizes, keys, the mouse, folders' contents and
// details arriving, and the progress indicator's frames.
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd
	// wheeled is set when the view scrolled by itself, so the cursor follows
	// the view rather than the view following the cursor.
	wheeled := false
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
	case loadedMsg:
		folder := msg.folder
		if folder.gen != msg.gen || folder.state != loading && !folder.relisting || !m.attached(folder) {
			break
		}
		first := folder == m.tree && m.counting == notCounting
		switch {
		case msg.err != nil && first:
			m.err = msg.err
			return m, tea.Quit
		case msg.err != nil:
			folder.state, folder.err, folder.relisting = failed, msg.err, false
			folder.children, folder.sorted, folder.detailed = nil, nil, 0
			if old := folder.climbedFrom; old != nil {
				folder.children = []*node{old}
				cmd = lookUpDetails(folder)
			}
		default:
			folder.setEntries(msg.entries)
			cmd = tea.Batch(lookUpDetails(folder), relistStale(folder))
			if first {
				m.showCreated = msg.showCreated
				m.active = []*job{{path: folder.path}}
				cmd = tea.Batch(cmd, m.startCounting())
			}
		}
	case progressMsg:
		cmd = m.applyProgress(msg)
	case frameMsg:
		m.frame++
		m.ticking = false
	case detailsMsg:
		folder := msg.folder
		if folder.gen != msg.gen || folder.state != ready && folder.state != failed || !m.attached(folder) {
			break
		}
		for i := range msg.details {
			folder.children[folder.detailed+i].details = &msg.details[i]
		}
		folder.detailed += len(msg.details)
		cmd = lookUpDetails(folder)
	case tea.KeyPressMsg:
		if m.columnMode && m.columnKey(msg.String()) {
			break
		}
		switch msg.String() {
		case "c":
			m.startColumnMode()
		case "?":
			m.helpOpen = !m.helpOpen
		case "q", "ctrl+c":
			return m, tea.Quit
		case ".":
			m.toggleHiddenEverywhere()
		case ">":
			m.toggleHiddenInFolder()
		case "esc":
			cmd = m.toggleCounting()
		case "r", "R":
			cmd = m.refreshFolder(msg.String() == "R")
		case "]":
			cmd = m.focus()
		case "[", "backspace":
			cmd = m.climb()
		default:
			if !m.sortByKey(msg.String()) {
				cmd = m.press(msg.String())
			}
		}
	case tea.MouseClickMsg:
		m.drag = columnDrag{}
		if m.inHelp(msg.Y) {
			break
		}
		onFooter := m.height > headerLines && msg.Y == m.height-1
		onIndicator := onFooter && msg.X < ansi.StringWidth(m.indicator())
		countStart := ansi.StringWidth(m.indicator() + footerSep)
		onCountText := onFooter && m.countText() != "" && msg.X >= countStart && msg.X < countStart+ansi.StringWidth(m.countText())
		switch {
		case onFooter && m.onHelpToggle(msg.X) && msg.Button == tea.MouseLeft:
			m.helpOpen = !m.helpOpen
		case onCountText && msg.Button == tea.MouseLeft:
			cmd = m.toggleCounting()
		case onIndicator && msg.Button == tea.MouseLeft:
			m.toggleHiddenEverywhere()
		case onIndicator && msg.Button == tea.MouseRight:
			m.toggleHiddenInFolder()
		case msg.Button == tea.MouseLeft:
			cmd = m.click(msg.X, msg.Y)
		}
	case tea.MouseMotionMsg:
		if m.drag.active() {
			m.dragTo(msg.X)
		}
	case tea.MouseReleaseMsg:
		m.drag = columnDrag{}
	case tea.MouseWheelMsg:
		if m.inHelp(msg.Y) {
			break
		}
		shift := msg.Mod.Contains(tea.ModShift)
		switch {
		case msg.Button == tea.MouseWheelLeft || msg.Button == tea.MouseWheelUp && shift:
			m.nameScroll -= nameScrollStep
		case msg.Button == tea.MouseWheelRight || msg.Button == tea.MouseWheelDown && shift:
			m.nameScroll += nameScrollStep
		case msg.Button == tea.MouseWheelUp:
			m.offset -= wheelRows
			wheeled = true
		case msg.Button == tea.MouseWheelDown:
			m.offset += wheelRows
			wheeled = true
		}
	}
	m.refresh(wheeled)
	return m, tea.Batch(cmd, m.animate())
}

// press handles a key other than quit.
func (m *Model) press(key string) tea.Cmd {
	i := m.cursorIndex()
	if i < 0 {
		// With no entry to start from, the cursor can still move to the ..
		// row.
		if m.cursor != nil || len(m.list) == 0 {
			return nil
		}
		i = 0
	}
	n := m.cursor
	switch key {
	case "right", "left", "enter":
		if n == nil {
			return nil
		}
	}
	switch key {
	case "up":
		m.moveTo(m.entryFrom(i-1, -1))
	case "down":
		m.moveTo(m.entryFrom(i+1, 1))
	case "pgup", "shift+up":
		m.moveTo(m.nearestEntry(i - m.rows()))
	case "pgdown", "shift+down":
		m.moveTo(m.nearestEntry(i + m.rows()))
	case "home":
		m.moveTo(m.entryFrom(0, 1))
	case "end":
		m.moveTo(m.entryFrom(len(m.list)-1, -1))
	case "right":
		if n.entry.IsDir && !n.expanded {
			return expand(n)
		}
		if n.expanded && i+1 < len(m.list) && m.list[i+1].node != nil && m.list[i+1].node.parent == n {
			m.cursor = m.list[i+1].node
		}
	case "left":
		switch {
		case n.expanded:
			collapse(n)
		case n.parent != nil && n.parent != m.tree:
			m.cursor = n.parent
		}
	case "enter":
		return m.activate(n)
	case "shift+right":
		m.nameScroll += nameScrollStep
	case "shift+left":
		m.nameScroll -= nameScrollStep
	}
	return nil
}

// click handles a left click at cell x, y: on an entry it moves the cursor
// there, and on a folder's marker, or as the second click of a double-click,
// it also expands or collapses the folder.
func (m *Model) click(x, y int) tea.Cmd {
	if y == 0 {
		return m.clickPath(x)
	}
	i := m.offset + y - headerLines
	if c, offset, ok := m.borderAt(x); ok && y >= 1 && y-headerLines < m.rows() && i < len(m.list) {
		if c.doubled && m.clickDoubledBorder(c) {
			return nil
		}
		m.startDrag(c, x, offset)
		if m.drag.active() || c.doubled {
			return nil
		}
	}
	if y == 1 {
		m.clickHeader(x)
		return nil
	}
	if y < headerLines || y-headerLines >= m.rows() || i >= len(m.list) || m.list[i].node == nil {
		return nil
	}
	n := m.list[i].node
	m.cursor = n
	if n.entry.IsDir && x == len(indent)*n.depth-m.nameScroll {
		m.lastClick = click{}
		return toggle(n)
	}
	now := m.now()
	if m.lastClick.node == n && now.Sub(m.lastClick.at) <= doubleClickInterval {
		m.lastClick = click{}
		return m.activate(n)
	}
	m.lastClick = click{node: n, at: now}
	return nil
}

// borderAt returns the column whose left border covers cell x, if any, and
// how many cells into the border x is.
func (m Model) borderAt(x int) (column, int, bool) {
	columns, border := m.layout()
	for _, c := range columns {
		if offset := x - border; offset >= 0 && offset < ansi.StringWidth(gap) {
			return c, offset, true
		}
		border += ansi.StringWidth(gap) + c.width
	}
	return column{}, 0, false
}

// clickHeader chooses the column whose heading is at cell x to sort by. A
// border, a placeholder's heading, and the space past the last column do
// nothing.
func (m *Model) clickHeader(x int) {
	columns, border := m.layout()
	if x < border {
		m.chooseSort(nameColumn.title)
		return
	}
	for _, c := range columns {
		start := border + ansi.StringWidth(gap)
		if x >= start && x < start+c.width && !c.placeholder {
			m.chooseSort(c.title)
			return
		}
		border = start + c.width
	}
}

// refresh rebuilds the visible rows after an update and brings the cursor,
// scroll offset, and Name scroll back within bounds. Normally the view
// scrolls to keep the cursor visible, and keeps its entry on the same screen
// row when rows move around it; when wheeled, the cursor moves to stay in
// view instead.
func (m *Model) refresh(wheeled bool) {
	m.help = nil
	if m.helpOpen {
		m.help = m.helpContent()
	}
	old, oldCursor, screenRow := m.list, m.cursor, m.cursorIndex()-m.offset
	m.list = nil
	if !m.atTop() {
		m.list = []listRow{{node: m.up}}
	}
	first := len(m.list)
	m.list = flatten(m.list, m.tree, m.tree.showsHidden(m.showHidden), m.showHidden, m.spinner(), m.sortOrder())
	if i := m.cursorIndex(); !wheeled && i >= 0 && m.cursor == oldCursor {
		m.offset = i - screenRow
	}
	if m.cursor != nil && m.cursorIndex() < 0 {
		m.cursor = m.listedNear(old)
	}
	if m.cursor == nil {
		m.moveTo(m.entryFrom(first, 1))
	}
	rows := m.rows()
	m.offset = max(0, min(m.offset, len(m.list)-rows))
	if i := m.cursorIndex(); i >= 0 && rows > 0 {
		switch {
		case !wheeled:
			m.offset = max(min(m.offset, i), i-rows+1)
		case i < m.offset:
			m.moveTo(m.entryFrom(m.offset, 1))
		case i >= m.offset+rows:
			m.moveTo(m.entryFrom(m.offset+rows-1, -1))
		}
	}
	widest := 0
	for _, r := range m.list {
		widest = max(widest, r.width())
	}
	_, nameWidth := m.layout()
	m.nameScroll = max(0, min(m.nameScroll, widest-nameWidth))
}

// listedNear returns the entry to move the cursor to when its own entry is
// no longer listed: its nearest listed ancestor, or else the listed entry
// nearest its row in old, the rows before the update.
func (m Model) listedNear(old []listRow) *node {
	listed := make(map[*node]bool)
	for _, r := range m.list {
		listed[r.node] = r.node != nil
	}
	if n := m.replacement(old, listed); n != nil {
		return n
	}
	for n := m.cursor.parent; n != nil; n = n.parent {
		if listed[n] {
			return n
		}
	}
	i := slices.IndexFunc(old, func(r listRow) bool { return r.node == m.cursor })
	for d := 1; d < len(old); d++ {
		for _, j := range []int{i + d, i - d} {
			if j >= 0 && j < len(old) && listed[old[j].node] {
				return old[j].node
			}
		}
	}
	return nil
}

// replacement returns the entry that takes the place of the cursor's entry,
// or of the folder containing it, when a refresh found it gone: the next
// entry after it in old, the rows before the update, in the same folder and
// still listed, or else the one before it. It returns nil if the cursor's
// entry wasn't removed or no other entry of its folder is listed.
func (m Model) replacement(old []listRow, listed map[*node]bool) *node {
	var gone *node
	for n := m.cursor; n != nil; n = n.parent {
		if n.removed {
			gone = n
		}
	}
	i := slices.IndexFunc(old, func(r listRow) bool { return r.node == gone })
	if gone == nil || i < 0 {
		return nil
	}
	sibling := func(j int) bool {
		return old[j].node != nil && old[j].node.parent == gone.parent && listed[old[j].node]
	}
	for j := i + 1; j < len(old); j++ {
		if sibling(j) {
			return old[j].node
		}
	}
	for j := i - 1; j >= 0; j-- {
		if sibling(j) {
			return old[j].node
		}
	}
	return nil
}

// refreshFolder reads again the folder the per-folder hidden toggle applies
// to, or the whole tree if everything, with its expanded folders, and counts
// its size again. Nothing is refreshed before the tree is first listed.
func (m *Model) refreshFolder(everything bool) tea.Cmd {
	if m.counting == notCounting {
		return nil
	}
	folder := m.tree
	if !everything {
		folder = m.hiddenTarget()
	}
	if folder == nil {
		return nil
	}
	markStale(folder)
	var cmd tea.Cmd
	if folder.expanded {
		cmd = relist(folder)
	}
	return tea.Batch(cmd, m.refreshSizes(folder.path))
}

// toggleHiddenEverywhere flips whether hidden entries are shown, and clears
// every folder's own setting, so the whole tree follows it.
func (m *Model) toggleHiddenEverywhere() {
	m.showHidden = !m.showHidden
	m.tree.clearHidden()
}

// toggleHiddenInFolder flips whether hidden entries are shown in the folder
// the per-folder hidden toggle applies to, if any.
func (m *Model) toggleHiddenInFolder() {
	if folder := m.hiddenTarget(); folder != nil {
		folder.toggleHidden(m.showHidden)
	}
}

// hiddenTarget returns the folder the per-folder hidden toggle applies to:
// the cursor's folder, or the folder containing the cursor's entry. It
// returns nil on the .. row.
func (m Model) hiddenTarget() *node {
	switch {
	case m.cursor == nil:
		return m.tree
	case m.cursor == m.up:
		return nil
	case m.cursor.entry.IsDir:
		return m.cursor
	}
	return m.cursor.parent
}

// indicator returns the footer's clickable hidden-entries setting.
func (m Model) indicator() string {
	if m.showHidden {
		return "hidden: on"
	}
	return "hidden: off"
}

// cursorIndex returns the cursor's row, or -1 if there is no cursor.
func (m Model) cursorIndex() int {
	if m.cursor == nil {
		return -1
	}
	for i, r := range m.list {
		if r.node == m.cursor {
			return i
		}
	}
	return -1
}

// entryFrom returns the first entry row from row i on, going in direction
// step (1 or -1), or -1 if there is none.
func (m Model) entryFrom(i, step int) int {
	for ; i >= 0 && i < len(m.list); i += step {
		if m.list[i].node != nil {
			return i
		}
	}
	return -1
}

// nearestEntry returns the entry row nearest row i, clamped to the list.
func (m Model) nearestEntry(i int) int {
	i = max(0, min(i, len(m.list)-1))
	for d := 0; d < len(m.list); d++ {
		for _, j := range []int{i + d, i - d} {
			if j >= 0 && j < len(m.list) && m.list[j].node != nil {
				return j
			}
		}
	}
	return -1
}

// moveTo puts the cursor on row i, if it is a row.
func (m *Model) moveTo(i int) {
	if i >= 0 {
		m.cursor = m.list[i].node
	}
}

// rows returns how many listing rows fit between the header, the rule under
// it, and the footer, less the help panel when it's docked beneath them. When
// the panel takes over, the listing is kept as though it were closed.
func (m Model) rows() int {
	rows := max(0, m.height-headerLines-1)
	if h := m.helpHeight(); rows-h >= minListRows {
		return rows - h
	}
	return rows
}

// layout returns the detail columns that fit and the Name column's width,
// including the indentation and markers.
func (m Model) layout() ([]column, int) {
	columns, nameWidth := layout(m.width, m.columns())
	return columns, len(indent) + nameWidth
}

// View renders the root path, a header and a rule under it, a screenful of
// rows with the columns that fit, and a footer with the scroll position and
// keys, cut to the terminal's size. Separators run down from the header
// through every row, including placeholders and blank rows.
func (m Model) View() tea.View {
	var view tea.View
	view.AltScreen = true
	view.MouseMode = tea.MouseModeCellMotion
	if m.width == 0 || m.height == 0 {
		return view
	}

	columns, nameWidth := m.layout()
	titles := make([]string, len(columns))
	for i, c := range columns {
		title, style := m.headerTitle(c.title, c.width), headingStyle
		if c.placeholder {
			title = placeholderTitle
		}
		if m.columnMode && c.title == m.selectedColumn {
			style = style.Inherit(cursorStyle)
		}
		titles[i] = style.Render(title)
	}
	nameTitle := noMarker
	if m.nameScroll > 0 {
		nameTitle = scrolledNameMarker
	}
	nameTitle += headingStyle.Render(m.headerTitle(nameColumn.title, nameWidth-ansi.StringWidth(nameTitle)))
	blanks := make([]string, len(columns))
	lines := []string{
		m.pathLine(),
		tableRow(nameTitle, nameWidth, columns, titles, false),
		ruleRow(nameWidth, columns),
	}
	rows := m.rows()
	for i := m.offset; i < min(m.offset+rows, len(m.list)); i++ {
		lines = append(lines, m.tableRow(m.list[i], nameWidth, columns))
	}
	for len(lines) < headerLines+rows {
		lines = append(lines, tableRow("", nameWidth, columns, blanks, false))
	}

	switch {
	case m.helpTakesOver():
		lines = append(lines[:1], m.helpLines(m.height-2)...)
		for len(lines) < m.height-1 {
			lines = append(lines, "")
		}
	case m.helpOpen:
		lines = append(lines, m.helpLines(m.helpHeight())...)
	}
	parts, _ := m.footerParts()
	footer := strings.Join(parts, footerSep)
	lines = append(lines, footerStyle.Render(footer))

	view.SetContent(lipgloss.NewStyle().
		MaxWidth(m.width).
		MaxHeight(m.height).
		Render(strings.Join(lines, "\n")))
	return view
}

// pathLine renders the root path, followed by its total size, if any, and
// its symbol, if it has its own hidden-entries setting; a long path is cut to
// keep both on screen.
func (m Model) pathLine() string {
	path, tail := m.pathParts()
	return pathStyle.Render(path) + tail
}

// pathParts returns the path line's root path, cut to fit, and what follows
// it.
func (m Model) pathParts() (path, tail string) {
	tail = m.tree.symbol(m.showHidden)
	if m.tree.relisting {
		tail = m.spinner() + tail
	}
	if cell := m.sizeCell(m.tree.path); cell != "" {
		tail = " — " + cell + tail
	}
	return ansi.Truncate(displayName(m.tree.path), max(0, m.width-ansi.StringWidth(tail)), ellipsis), tail
}

// tableRow renders r's Name cell and, for an entry, its cells in columns.
func (m Model) tableRow(r listRow, nameWidth int, columns []column) string {
	cells := make([]string, len(columns))
	if r.node != nil && r.node != m.up {
		for j, c := range columns {
			if c.placeholder {
				continue
			}
			cells[j] = c.value(r.node, m)
		}
	}
	selected := r.node != nil && r.node == m.cursor
	return tableRow(nameCell(r, m.nameScroll, nameWidth, selected), nameWidth, columns, cells, selected)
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
