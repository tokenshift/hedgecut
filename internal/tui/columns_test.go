package tui

import (
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/tokenshift/hedgecut/internal/scan"
)

var (
	created  = time.Date(2026, 10, 30, 12, 0, 0, 0, time.Local)
	modified = time.Date(2026, 12, 1, 17, 40, 0, 0, time.Local)
)

// detailed returns a model at width×height listing entries with details,
// as if the folder recorded creation times when showCreated is true.
func detailed(t *testing.T, width, height int, showCreated bool, entries []scan.Entry, details []scan.Details) Model {
	t.Helper()
	m := New(root, nil)
	m, _ = send(m, tea.WindowSizeMsg{Width: width, Height: height}, listed(m, showCreated, entries...), looked(m, details...), finished(m))
	return m
}

func TestViewShowsAllColumnsInOrderWhenWide(t *testing.T) {
	t.Parallel()
	m := detailed(t, 100, 8, true,
		[]scan.Entry{{Name: "src", IsDir: true}, {Name: "photo.JPG"}, {Name: "notes.xyz"}},
		[]scan.Details{
			{Modified: modified, Created: created},
			{Size: 1258291, Modified: modified, Created: created},
			{Size: 512, Modified: modified},
		})
	row := func(name, kind, size, created string) string {
		return fmt.Sprintf("  %-34s │ %-10s │ %10s │ %-16s │ %s", name, kind, size, created, "2026-12-01 17:40")
	}
	assertView(t, m,
		rootLine,
		fmt.Sprintf("  %-34s │ %-10s │ %10s │ %-16s │ %s", "Name", "Type", "Size", "Created", "Modified"),
		ruleLine(34, 10, 10, 16, 16),
		strings.TrimRight(fmt.Sprintf("  %-34s │ %-10s │ %10s │ %-16s │", upName, "", "", ""), " "),
		collapsedRow(row("src/", "Folder", unreportedCell, "2026-10-30 12:00")),
		row("photo.JPG", "Image", "1.2 MiB", "2026-10-30 12:00"),
		row("notes.xyz", "XYZ", "512 B", "—"),
		footer(100, ""),
	)
}

func TestViewHidesCreatedWhenFolderDoesNotRecordIt(t *testing.T) {
	t.Parallel()
	m := detailed(t, 100, 6, false, []scan.Entry{{Name: "a.txt"}}, []scan.Details{{Size: 1, Modified: modified, Created: created}})
	assertView(t, m,
		rootLine,
		fmt.Sprintf("  %-53s │ %-10s │ %10s │ %s", "Name", "Type", "Size", "Modified"),
		ruleLine(53, 10, 10, 16),
		strings.TrimRight(fmt.Sprintf("  %-53s │ %-10s │ %10s │", upName, "", ""), " "),
		fmt.Sprintf("  %-53s │ %-10s │ %10s │ %s", "a.txt", "Document", "1 B", "2026-12-01 17:40"),
		footer(100, ""),
	)
}

func TestHeaderStaysWhileScrolling(t *testing.T) {
	t.Parallel()
	m, _ := send(loaded(t, width, 6, numbered(20)...), key("pgdown"))
	if got := viewLines(m)[1]; strings.TrimRight(got, " ") != header {
		t.Errorf("line 2 after pgdown = %q; want the header %q", got, header)
	}
}

func TestTypeLabel(t *testing.T) {
	t.Parallel()
	tests := []struct {
		entry scan.Entry
		want  string
	}{
		{scan.Entry{Name: "photo.JPG"}, "Image"},
		{scan.Entry{Name: "photo.jpg"}, "Image"},
		{scan.Entry{Name: "backup.tar.gz"}, "Archive"},
		{scan.Entry{Name: "main.go"}, "Code"},
		{scan.Entry{Name: "notes.xyz"}, "XYZ"},
		{scan.Entry{Name: "Makefile"}, "File"},
		{scan.Entry{Name: "trailing."}, "File"},
		{scan.Entry{Name: "src.go", IsDir: true}, "Folder"},
		{scan.Entry{Name: "link.jpg", IsLink: true}, "Link"},
	}
	for _, tt := range tests {
		if got := typeLabel(tt.entry); got != tt.want {
			t.Errorf("typeLabel(%+v) = %q; want %q", tt.entry, got, tt.want)
		}
	}
}

func TestLinkRowShowsItsOwnDetails(t *testing.T) {
	t.Parallel()
	m := detailed(t, 100, 5, false, []scan.Entry{{Name: "latest", IsLink: true}}, []scan.Details{{Size: 42, Modified: modified}})
	if got, want := viewLines(m)[3], fmt.Sprintf("  %-53s │ %-10s │ %10s │ %s", "latest", "Link", "42 B", "2026-12-01 17:40"); strings.TrimRight(got, " ") != want {
		t.Errorf("link row = %q; want %q", got, want)
	}
}

func TestFormatSize(t *testing.T) {
	t.Parallel()
	tests := []struct {
		size int64
		want string
	}{
		{0, "0 B"},
		{512, "512 B"},
		{1023, "1023 B"},
		{1024, "1.0 KiB"},
		{1229, "1.2 KiB"},
		{10 * 1024, "10 KiB"},
		{1024*1024 - 1, "1.0 MiB"},
		{340 << 20, "340 MiB"},
		{5 << 40, "5.0 TiB"},
		{2000 << 40, "2000 TiB"},
	}
	for _, tt := range tests {
		if got := formatSize(tt.size); got != tt.want {
			t.Errorf("formatSize(%d) = %q; want %q", tt.size, got, tt.want)
		}
	}
}

func TestSizesAreRightAligned(t *testing.T) {
	t.Parallel()
	m := detailed(t, width, 7, false, []scan.Entry{{Name: "a"}, {Name: "b"}},
		[]scan.Details{{Size: 1229, Modified: modified}, {Size: 340 << 20, Modified: modified}})
	lines := viewLines(m)
	for _, want := range []string{"1.2 KiB │ 2026", "340 MiB │ 2026"} {
		found := false
		for _, line := range lines[4:6] {
			if i := strings.Index(line, want); i >= 0 {
				found = true
				if i != strings.Index(lines[4], "2026")-len("1.2 KiB │ ") {
					t.Errorf("%q starts at %d in %q; sizes not right-aligned", want, i, line)
				}
			}
		}
		if !found {
			t.Errorf("no row contains %q in\n%s", want, m.View().Content)
		}
	}
}

func TestFormatTime(t *testing.T) {
	t.Parallel()
	if got := formatTime(time.Date(2026, 1, 2, 3, 4, 59, 0, time.Local)); got != "2026-01-02 03:04" {
		t.Errorf("formatTime = %q; want %q", got, "2026-01-02 03:04")
	}
}

func TestDetailsArriveInChunksAfterNames(t *testing.T) {
	t.Parallel()
	m := New(root, nil)
	m, cmd := send(m, tea.WindowSizeMsg{Width: width, Height: 7}, listed(m, false, numbered(150)...))
	if cmd == nil {
		t.Fatal("loadedMsg started no details lookup")
	}
	m, _ = send(m, finished(m))
	assertView(t, m, rootLine, header, underHeader, upRow, pending("file00"), pending("file01"), footer(width, "↑0 ↓148"))
	if _, cmd := send(m, key("q")); !isQuit(cmd) {
		t.Error("q while details load did not quit")
	}

	m, cmd = send(m, looked(m, make([]scan.Details, detailsChunk)...))
	if cmd == nil {
		t.Fatal("first chunk started no further lookup")
	}
	if m.tree.detailed != detailsChunk {
		t.Errorf("detailed = %d; want %d", m.tree.detailed, detailsChunk)
	}
	m, _ = send(m, key("end"))
	if got := viewLines(m)[5]; !strings.Contains(got, spinnerFrames[0]) {
		t.Errorf("last row = %q; want placeholders before its chunk arrives", got)
	}

	if _, cmd = send(m, looked(m, make([]scan.Details, 50)...)); cmd != nil {
		t.Error("last chunk started another lookup; want none")
	}
}

func TestLookUpDetailsLooksUpTheNextChunk(t *testing.T) {
	t.Parallel()
	folder := &node{path: t.TempDir()}
	folder.setEntries(numbered(150))
	folder.detailed = detailsChunk
	msg, ok := lookUpDetails(folder)().(detailsMsg)
	if !ok || len(msg.details) != 50 {
		t.Fatalf("lookUpDetails() = %#v; want details for the last 50 entries", msg)
	}
	if msg.details[0].Err == nil {
		t.Error("details of a missing entry have no error")
	}
}

func TestUnreadableDetailsShowQuestionMark(t *testing.T) {
	t.Parallel()
	m := New(root, nil)
	m, cmd := send(m,
		tea.WindowSizeMsg{Width: 100, Height: 7},
		listed(m, true, scan.Entry{Name: "gone.txt"}, scan.Entry{Name: "ok.txt"}),
		looked(m, scan.Details{Err: errors.New("no such file")}, scan.Details{Size: 3, Modified: modified, Created: created}))
	if isQuit(cmd) || m.Err() != nil {
		t.Error("an unreadable entry quit the program")
	}
	lines := viewLines(m)
	want := []string{
		fmt.Sprintf("  %-34s │ %-10s │ %10s │ %-16s │ %s", "gone.txt", "Document", "?", "?", "?"),
		fmt.Sprintf("  %-34s │ %-10s │ %10s │ %-16s │ %s", "ok.txt", "Document", "3 B", "2026-10-30 12:00", "2026-12-01 17:40"),
	}
	for i, w := range want {
		if got := strings.TrimRight(lines[4+i], " "); got != w {
			t.Errorf("row %d = %q; want %q", i, got, w)
		}
	}
}

func TestLayoutDropsColumnsByPriority(t *testing.T) {
	t.Parallel()
	tests := []struct {
		width int
		want  string
	}{
		{86, "Type Size Created Modified"},
		{85, "Type Size Modified"},
		{67, "Type Size Modified"},
		{66, "Size Modified"},
		{54, "Size Modified"},
		{53, "Size"},
		{35, "Size"},
		{34, ""},
		{1, ""},
	}
	for _, tt := range tests {
		columns, nameWidth := layout(tt.width, detailColumns(true))
		var titles []string
		for _, c := range columns {
			titles = append(titles, c.title)
		}
		if got := strings.Join(titles, " "); got != tt.want {
			t.Errorf("layout(%d) = %q; want %q", tt.width, got, tt.want)
		}
		if len(columns) > 0 && nameWidth < minNameWidth {
			t.Errorf("layout(%d) leaves %d cells for Name; want at least %d", tt.width, nameWidth, minNameWidth)
		}
	}
}

func TestLongNamesAreTruncatedKeepingAlignment(t *testing.T) {
	t.Parallel()
	m := detailed(t, width, 8, false,
		[]scan.Entry{{Name: strings.Repeat("d", 40), IsDir: true}, {Name: strings.Repeat("f", 40)}, {Name: strings.Repeat("日", 20)}},
		[]scan.Details{{Modified: modified}, {Size: 1, Modified: modified}, {Size: 1, Modified: modified}})
	assertView(t, m,
		rootLine,
		header,
		underHeader,
		upRow,
		fmt.Sprintf("▸ %s…/ │ %10s │ %s", strings.Repeat("d", 24), unreportedCell, "2026-12-01 17:40"),
		fmt.Sprintf("  %s… │ %10s │ %s", strings.Repeat("f", 25), "1 B", "2026-12-01 17:40"),
		// 12 double-width characters and "…" fill 25 of Name's 26 cells.
		fmt.Sprintf("  %s…  │ %10s │ %s", strings.Repeat("日", 12), "1 B", "2026-12-01 17:40"),
		footer(width, ""),
	)
}

func TestResizeShowsAndHidesColumns(t *testing.T) {
	t.Parallel()
	m := detailed(t, 100, 4, true, []scan.Entry{{Name: "a.txt"}}, []scan.Details{{Size: 1, Modified: modified, Created: created}})
	for _, tt := range []struct {
		width   int
		present []string
		absent  []string
	}{
		{40, []string{"Size"}, []string{"Type", "Created", "Modified"}},
		{100, []string{"Type", "Size", "Created", "Modified"}, nil},
		{20, nil, []string{"Type", "Size", "Created", "Modified"}},
	} {
		m, _ = send(m, tea.WindowSizeMsg{Width: tt.width, Height: 4})
		header := viewLines(m)[1]
		for _, title := range tt.present {
			if !strings.Contains(header, title) {
				t.Errorf("width %d: header %q lacks %s", tt.width, header, title)
			}
		}
		for _, title := range tt.absent {
			if strings.Contains(header, title) {
				t.Errorf("width %d: header %q shows %s", tt.width, header, title)
			}
		}
	}
}
