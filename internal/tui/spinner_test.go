package tui

import (
	"io/fs"
	"slices"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/colorprofile"
	"github.com/charmbracelet/x/ansi"

	"gitlab.com/tokenshift/hedgecut/internal/scan"
)

// busyModel returns a model at width w and height h with everything in
// progress at once: counting, with a running total for folder a and the
// root; folder a expanded and being listed; and no details yet for a, b, or
// file c.
func busyModel(t *testing.T, w, h int) Model {
	t.Helper()
	m := New(root, nil)
	m, _ = send(m, tea.WindowSizeMsg{Width: w, Height: h},
		listed(m, false, scan.Entry{Name: "a", IsDir: true}, scan.Entry{Name: "b", IsDir: true}, scan.Entry{Name: "c"}),
		progress(nil, scan.Running{Path: root + "/a", Bytes: 340 << 20}, scan.Running{Path: root, Bytes: 340 << 20}),
		key("right"))
	return m
}

// frames returns how many times each frame appears in m's view.
func frames(m Model) map[string]int {
	view := strings.Join(viewLines(m), "\n")
	counts := make(map[string]int)
	for _, f := range spinnerFrames {
		if n := strings.Count(view, f); n > 0 {
			counts[f] = n
		}
	}
	return counts
}

func TestIndicatorsAnimateTogether(t *testing.T) {
	t.Parallel()
	m := busyModel(t, width, 9)
	for i := range 2*len(spinnerFrames) + 1 {
		f := spinnerFrames[i%len(spinnerFrames)]
		want := []string{
			root + " — 340 MiB" + f,
			upRow,
			"▾" + row("a/", "340 MiB"+f, f)[1:],
			row("  Loading"+f, "", ""),
			collapsedRow(row("b/", f, f)),
			row("c", f, f),
		}
		lines := viewLines(m)
		for j, line := range []string{lines[0], lines[3], lines[4], lines[5], lines[6], lines[7]} {
			if line != want[j] {
				t.Errorf("frame %d: line %q; want %q", i, line, want[j])
			}
		}
		if got, want := footerLine(m), "hidden: off · counting: 12,345 items "+f+" · "; !strings.HasPrefix(got, want) {
			t.Errorf("frame %d: footer %q; want it to start with %q", i, got, want)
		}
		if got := frames(m); len(got) != 1 {
			t.Errorf("frame %d: view shows frames %v; want only %q", i, got, f)
		}
		m, _ = send(m, frameMsg{})
	}
}

func TestIndicatorStopsWhenCountingEnds(t *testing.T) {
	t.Parallel()
	settled := func(t *testing.T) Model {
		t.Helper()
		m := synthetic(t)
		m, _ = send(m, looked(m, scan.Details{}, scan.Details{}), progress(nil, scan.Running{Path: root + "/a", Bytes: 1}))
		if !m.ticking || len(frames(m)) == 0 {
			t.Fatalf("while counting: ticking %v, frames %v; want ticking and a frame", m.ticking, frames(m))
		}
		return m
	}
	countStart := ansi.StringWidth("hidden: off" + footerSep)
	for name, msg := range map[string]tea.Msg{
		"finished": progressMsg{progress: scan.Progress{Done: map[string]scan.Size{root: {}, root + "/a": {}, root + "/b": {}}}, final: true},
		"esc":      key("esc"),
		"click":    leftClick(countStart, 7),
	} {
		m, _ := send(settled(t), msg)
		if got := frames(m); len(got) != 0 {
			t.Errorf("%s: view shows frames %v; want none\n%s", name, got, strings.Join(viewLines(m), "\n"))
		}
		m, cmd := send(m, frameMsg{})
		if cmd != nil || m.ticking {
			t.Errorf("%s: frame after work ended returned %v, ticking %v; want no command, not ticking", name, cmd, m.ticking)
		}
	}
}

func TestIndicatorLeavesFinishedRows(t *testing.T) {
	t.Parallel()
	m := busyModel(t, width, 9)
	m, _ = send(m, loadedMsg{folder: m.tree.children[0], gen: m.tree.children[0].gen, err: &fs.PathError{Op: "open", Path: root + "/a", Err: fs.ErrPermission}})
	if got := names(m)[1]; strings.ContainsAny(got, strings.Join(spinnerFrames, "")) {
		t.Errorf("failed listing row = %q; want no indicator", got)
	}
	m, _ = send(m, looked(m, scan.Details{Modified: modified}, scan.Details{Modified: modified}, scan.Details{Size: 1, Modified: modified}))
	if got, want := viewLines(m)[7], row("c", "1 B", formatTime(modified)); got != want {
		t.Errorf("row once details arrived = %q; want %q", got, want)
	}
}

func TestIdleDoesNotTick(t *testing.T) {
	t.Parallel()
	m := loaded(t, width, 6)
	m, cmd := send(m, frameMsg{})
	if cmd != nil || m.ticking {
		t.Fatalf("frame when idle returned %v, ticking %v; want no command, not ticking", cmd, m.ticking)
	}
	for _, msg := range []tea.Msg{key("down"), key("."), tea.WindowSizeMsg{Width: 40, Height: 6}, frameMsg{}} {
		if m, cmd = send(m, msg); cmd != nil || m.ticking {
			t.Errorf("%v when idle returned %v, ticking %v; want no command, not ticking", msg, cmd, m.ticking)
		}
	}
	if got := frames(m); len(got) != 0 {
		t.Errorf("idle view shows frames %v", got)
	}
}

func TestIndicatorRestartsWithNewWork(t *testing.T) {
	t.Parallel()
	stoppedModel := func(t *testing.T) Model {
		t.Helper()
		m := synthetic(t)
		m, _ = send(m, looked(m, scan.Details{}, scan.Details{}), key("esc"), progressMsg{final: true, stopped: true}, frameMsg{})
		if m.ticking {
			t.Fatal("still ticking after counting stopped")
		}
		return m
	}
	for name, msg := range map[string]tea.Msg{"resume": key("esc"), "expand": key("right")} {
		if m, _ := send(stoppedModel(t), msg); !m.ticking || len(frames(m)) == 0 {
			t.Errorf("%s: ticking %v, frames %v; want ticking and a frame", name, m.ticking, frames(m))
		}
	}
}

func TestFrameRate(t *testing.T) {
	t.Parallel()
	if frameInterval.Milliseconds() != 100 {
		t.Errorf("frameInterval = %v; want 100ms (10 frames a second)", frameInterval)
	}
}

func TestIndicatorWithoutColor(t *testing.T) {
	t.Parallel()
	m := busyModel(t, width, 9)
	render := func(m Model) string {
		var b strings.Builder
		w := &colorprofile.Writer{Forward: &b, Profile: colorprofile.ASCII}
		if _, err := w.WriteString(m.View().Content); err != nil {
			t.Fatal(err)
		}
		return b.String()
	}
	first := render(m)
	m, _ = send(m, frameMsg{})
	second := render(m)
	if !strings.Contains(first, spinnerFrames[0]) || !strings.Contains(second, spinnerFrames[1]) || strings.Contains(second, spinnerFrames[0]) {
		t.Errorf("without color, frames don't change by character:\n%s\n---\n%s", first, second)
	}
}

func TestIndicatorKeepsLayout(t *testing.T) {
	t.Parallel()
	m := busyModel(t, width, 9)
	layoutOf := func(m Model) []int {
		var widths []int
		for _, line := range strings.Split(ansi.Strip(m.View().Content), "\n") {
			widths = append(widths, ansi.StringWidth(line), strings.Index(line, "│"))
		}
		return widths
	}
	want := layoutOf(m)
	for i, f := range spinnerFrames {
		if ansi.StringWidth(f) != 1 {
			t.Errorf("frame %q is %d cells wide; want 1", f, ansi.StringWidth(f))
		}
		if r := []rune(f); len(r) != 1 || r[0] < 0x2800 || r[0] > 0x28ff {
			t.Errorf("frame %q isn't a single Braille pattern", f)
		}
		if got := layoutOf(m); !slices.Equal(got, want) {
			t.Errorf("frame %d: line widths and separator positions %v; want %v", i, got, want)
		}
		m, _ = send(m, frameMsg{})
	}
}

func TestFramesDontDisturbInput(t *testing.T) {
	t.Parallel()
	inputs := []tea.Msg{key("down"), key("right"), key("pgdown"), key("up"), key("shift+right"), key("."), key(">"), wheel(tea.MouseWheelDown, 0), key("left"), key("esc"), key("esc")}
	state := func(m Model) [5]any {
		return [5]any{m.cursor.path, m.offset, m.nameScroll, m.showHidden, m.counting}
	}
	without, with := busyModel(t, width, 6), busyModel(t, width, 6)
	for _, msg := range inputs {
		without, _ = send(without, msg)
		before := state(with)
		with, _ = send(with, frameMsg{})
		if got := state(with); got != before {
			t.Errorf("frame changed cursor, offset, scroll, or settings: %v; want %v", got, before)
		}
		with, _ = send(with, msg, frameMsg{})
		if got, want := state(with), state(without); got != want {
			t.Errorf("after %v with frames: %v; want %v", msg, got, want)
		}
	}
}

func TestIndicatorInNarrowTerminal(t *testing.T) {
	t.Parallel()
	const w, h = 20, 5
	m := busyModel(t, w, h)
	for i := range spinnerFrames {
		lines := strings.Split(ansi.Strip(m.View().Content), "\n")
		if len(lines) != h {
			t.Errorf("frame %d: %d lines; want %d", i, len(lines), h)
		}
		for _, line := range lines {
			if ansi.StringWidth(line) > w {
				t.Errorf("frame %d: line %q is wider than %d", i, line, w)
			}
		}
		m, _ = send(m, frameMsg{})
	}
}
