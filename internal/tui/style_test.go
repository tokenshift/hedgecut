package tui

import (
	"image/color"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/colorprofile"
	"github.com/charmbracelet/x/ansi"

	"gitlab.com/tokenshift/hedgecut/internal/scan"
)

// positions returns the display columns at which line has r.
func positions(line string, r rune) []int {
	var cols []int
	col := 0
	for _, c := range line {
		if c == r {
			cols = append(cols, col)
		}
		col += ansi.StringWidth(string(c))
	}
	return cols
}

// assertBorders checks that m's separators line up from the header through
// the last row, that the rule under the header spans the width and crosses
// them, and that there is no outer frame.
func assertBorders(t *testing.T, name string, m Model) {
	t.Helper()
	lines := viewLines(m)
	header, ruleRow, rows := lines[1], lines[2], lines[3:len(lines)-1]
	want := positions(header, '│')
	if len(want) == 0 && strings.Contains(header, "Size") {
		t.Errorf("%s: header %q has no separators", name, header)
	}
	for _, line := range rows {
		if got := positions(line, '│'); !slices.Equal(got, want) {
			t.Errorf("%s: row %q has separators at %v; want %v as in header %q", name, line, got, want, header)
		}
	}
	if strings.Trim(ruleRow, "─┼") != "" || ansi.StringWidth(ruleRow) != m.width {
		t.Errorf("%s: rule %q is not a line of ─ and ┼ %d cells wide", name, ruleRow, m.width)
	}
	if got := positions(ruleRow, '┼'); !slices.Equal(got, want) {
		t.Errorf("%s: rule crosses at %v; want %v", name, got, want)
	}
	if len(want) > 0 && (want[0] == 0 || want[len(want)-1] >= m.width-1) {
		t.Errorf("%s: separators at %v form an outer frame at width %d", name, want, m.width)
	}
	path, _, _ := strings.Cut(lines[0], " — ")
	if footer := lines[len(lines)-1]; !strings.HasPrefix(m.tree.path, strings.TrimSuffix(path, ellipsis)) || !strings.HasPrefix(footer, "hidden: ") {
		t.Errorf("%s: want only the path above the header and the footer below the rows, got\n%s", name, strings.Join(lines, "\n"))
	}
}

func TestBordersLineUp(t *testing.T) {
	t.Parallel()
	entries := []scan.Entry{{Name: "src", IsDir: true}, {Name: strings.Repeat("日", 30)}, {Name: "latest", IsLink: true}}
	details := []scan.Details{{Modified: modified, Created: created}, {Size: 1 << 20, Modified: modified}, {Size: 42, Modified: modified, Created: created}}
	loading, _ := send(New(root, nil), tea.WindowSizeMsg{Width: 100, Height: 8})
	resized, _ := send(detailed(t, 100, 8, true, entries, details),
		tea.WindowSizeMsg{Width: 40, Height: 8}, tea.WindowSizeMsg{Width: 100, Height: 8})
	for name, m := range map[string]Model{
		"loading":         loading,
		"empty":           loaded(t, 100, 8),
		"details pending": loaded(t, 100, 8, entries...),
		"all columns":     detailed(t, 100, 8, true, entries, details),
		"some columns":    detailed(t, 60, 8, true, entries, details),
		"name only":       detailed(t, 25, 8, true, entries, details),
		"resized":         resized,
		"scrolled":        detailed(t, 100, 5, true, entries, details),
	} {
		assertBorders(t, name, m)
	}
	if got := positions(viewLines(detailed(t, 25, 8, true, entries, details))[1], '│'); len(got) > 0 {
		t.Errorf("name only: header has separators at %v; want none", got)
	}
}

func TestRuleUnderHeader(t *testing.T) {
	t.Parallel()
	m := detailed(t, 100, 5, true, []scan.Entry{{Name: "a.txt"}}, []scan.Details{{Size: 1, Modified: modified, Created: created}})
	if got, want := viewLines(m)[2], ruleLine(34, 10, 10, 16, 16); got != want {
		t.Errorf("line 3 = %q; want %q", got, want)
	}
}

// rawLines returns m's rendered lines with styling but without trailing
// padding.
func rawLines(m Model) []string {
	lines := strings.Split(m.View().Content, "\n")
	for i, line := range lines {
		lines[i] = strings.TrimRight(line, " ")
	}
	return lines
}

func isBasic(c color.Color) bool {
	_, ok := c.(ansi.BasicColor)
	return ok
}

func TestHeadingStyles(t *testing.T) {
	t.Parallel()
	m := detailed(t, 100, 5, true, []scan.Entry{{Name: "a.txt"}}, []scan.Details{{Size: 1, Modified: modified, Created: created}})
	lines := rawLines(m)
	if want := pathStyle.Render(root) + " — 0 B"; lines[0] != want {
		t.Errorf("path line = %q; want %q", lines[0], want)
	}
	for _, title := range []string{"Name", "Type", "Size", "Created", "Modified"} {
		if want := headingStyle.Render(title); !strings.Contains(lines[1], want) {
			t.Errorf("header %q lacks %q", lines[1], want)
		}
	}
	if !pathStyle.GetBold() || !headingStyle.GetBold() {
		t.Error("path and headings are not both bold")
	}
	if !isBasic(pathStyle.GetForeground()) {
		t.Errorf("path color = %v; want a basic terminal color", pathStyle.GetForeground())
	}
	if _, ok := headingStyle.GetForeground().(lipgloss.NoColor); !ok {
		t.Errorf("heading color = %v; want none, to differ from the path", headingStyle.GetForeground())
	}
	// The footer is styled before it's cut to the width, so a space at the
	// cut is kept inside the style.
	if want := footerStyle.Render(ansi.Truncate("hidden: off"+indicatorKeys+keyHelp, 100, "")); lines[len(lines)-1] != want {
		t.Errorf("footer = %q; want %q", lines[len(lines)-1], want)
	}
	scrolled := rawLines(loaded(t, width, 6, numbered(10)...))
	if want := footerStyle.Render(footer(width, "↑0 ↓8  ")); scrolled[len(scrolled)-1] != want {
		t.Errorf("footer = %q; want %q", scrolled[len(scrolled)-1], want)
	}
	if !footerStyle.GetFaint() {
		t.Error("footer is not faint")
	}
}

func TestFolderNameStyle(t *testing.T) {
	t.Parallel()
	m := detailed(t, width, 8, false,
		[]scan.Entry{{Name: "src", IsDir: true}, {Name: strings.Repeat("d", 40), IsDir: true}, {Name: "latest", IsLink: true}, {Name: "main.go"}},
		[]scan.Details{{Modified: modified}, {Modified: modified}, {Size: 1, Modified: modified}, {Size: 1, Modified: modified}})
	// Move the cursor to the file, so it doesn't style the rows checked.
	m, _ = send(m, key("end"))
	lines := rawLines(m)
	for i, want := range []string{"src/", strings.Repeat("d", 24) + "…/"} {
		if prefix := collapsedMarker + folderStyle.Render(want); !strings.HasPrefix(lines[3+i], prefix) {
			t.Errorf("folder row = %q; want it to start with %q", lines[3+i], prefix)
		}
	}
	if strings.Contains(lines[5], "\x1b") {
		t.Errorf("link row %q is styled; want plain", lines[5])
	}
	if !folderStyle.GetBold() || !isBasic(folderStyle.GetForeground()) {
		t.Error("folders are not bold in a basic terminal color")
	}
}

var sgr = regexp.MustCompile(`\x1b\[([0-9;:]*)m`)

// sgrParams returns the parameters of every SGR sequence in s.
func sgrParams(s string) []int {
	var params []int
	for _, m := range sgr.FindAllStringSubmatch(s, -1) {
		for p := range strings.FieldsFuncSeq(m[1], func(r rune) bool { return r == ';' || r == ':' }) {
			n, _ := strconv.Atoi(p)
			params = append(params, n)
		}
	}
	return params
}

func TestNoColorKeepsAttributes(t *testing.T) {
	t.Parallel()
	if p := colorprofile.Env([]string{"TERM=xterm-256color", "NO_COLOR=1"}); p != colorprofile.ASCII {
		t.Fatalf("profile with NO_COLOR = %v; want %v", p, colorprofile.ASCII)
	}
	m := detailed(t, width, 6, false, []scan.Entry{{Name: "src", IsDir: true}, {Name: "main.go"}},
		[]scan.Details{{Modified: modified}, {Size: 1, Modified: modified}})
	var b strings.Builder
	w := &colorprofile.Writer{Forward: &b, Profile: colorprofile.ASCII}
	if _, err := w.WriteString(m.View().Content); err != nil {
		t.Fatal(err)
	}
	params := sgrParams(b.String())
	for _, p := range params {
		if p >= 30 && p <= 49 && p != 39 && p != 49 || p >= 90 && p <= 107 {
			t.Errorf("output with NO_COLOR has color parameter %d: %q", p, b.String())
		}
	}
	for _, attr := range []int{1, 2, 7} {
		if !slices.Contains(params, attr) {
			t.Errorf("output with NO_COLOR lacks SGR %d (bold/faint/reverse): %q", attr, b.String())
		}
	}
	if ansi.Strip(b.String()) != ansi.Strip(m.View().Content) {
		t.Error("NO_COLOR output text differs from the styled output")
	}
}
