# 0009. Animated progress indicators: plan

- **Spec:** [spec.md](spec.md)
- **Created:** 2026-12-04

## Constraints

- [ADR 0002](../../decisions/0002-use-go-as-the-implementation-language.md): Go; no new dependency is needed.
- [ADR 0003](../../decisions/0003-use-bubble-tea-for-the-tui-and-the-standard-flag-package-for-arguments.md): Bubble Tea v2 and Lip Gloss v2. Animation frames arrive as messages and change state only in `Update`. `View` reads the current frame and nothing else.
- Constitution, Testing: tests are hermetic and don't depend on sleeps or timing, so tests never wait on the real frame timer.
- Constitution, Terminal user interface: the indicator works without color and with `NO_COLOR`, and fits at every size the UI supports.

No new ADR. This is a display detail inside existing decisions.

## Approach

All indicators share one frame counter on the `Model`, advanced by a timer message, so they always show the same frame.

- **Frames.** The frames are the ten-frame Braille "dots" spinner (`⠋⠙⠹⠸⠼⠴⠦⠧⠇⠏`), shown at 100 ms a frame (10 fps).
  - Each frame is one column wide, like the `…` it replaces, so alignment doesn't change.
  - It shows motion by shape, not color.
  - It can't be mistaken for the column separator `│` next to the Size cell, as a `|/-\` spinner could.
  - The default fonts include Braille: Windows Terminal's Cascadia Mono (Windows 11's default), macOS Terminal's SF Mono/Menlo with system fallback, and DejaVu Sans Mono and similar on Linux.
- **Ticking only while busy.** At the end of each `Update`, after `refresh`, the model checks whether anything is in progress:
  - counting is `counting`; or
  - `m.list` has a `Loading…` row; or
  - `m.list` has an entry whose details haven't arrived.

  If so, and no tick is pending, it schedules one. On a tick it advances the frame and schedules the next tick only if it's still busy. Otherwise it records that no tick is pending. So an idle UI schedules nothing and redraws nothing, and new work restarts ticking on the next message.

  Only rows in `m.list` count, so work in a collapsed folder, which has nothing on screen to animate, doesn't keep ticking going. `m.list` is already rebuilt on every message, so scanning it adds no new order of cost.
- **Stopping.** `counting stopped` and `≥` cells are only shown once counting isn't `counting`, so they never include the frame. The last tick sees nothing busy and stops ticking. No cancellation is needed.
- **Injectable timer.** The tick command comes from a package variable, `tick`, built on `tea.Tick`. `TestMain` replaces it once, before any test runs, with a stub returning nil, so `drain` never sleeps whichever way a test builds its model. Tests drive frames by sending the tick message themselves.

## Changes

- `internal/tui/spinner.go` (new):
  - `spinnerFrames`, `frameInterval`, and the `frameMsg` type.
  - `(m Model) spinner() string` returns the current frame.
  - `(m Model) busy() bool` implements the check above.
  - `(m *Model) animate() tea.Cmd` schedules a tick when busy and none is pending.
  - `tick`, the timer command.
- `internal/tui/tui.go`:
  - `Model` gains `frame int` and `ticking bool`.
  - `Update` handles `frameMsg` by advancing the frame and clearing `ticking`, and batches `m.animate()` with its command after `refresh`, which schedules the next frame only if still busy.
  - `pathLine` needs no change, since it uses `sizeCell`.
  - `refresh` passes the frame to `flatten` (see `tree.go`).
- `internal/tui/sizes.go`:
  - `sizeCell` returns `formatSize(bytes) + m.spinner()` in place of `+ ellipsis`, and `m.spinner()` in place of `loadingCell`.
  - `countText` returns `"counting: N items " + m.spinner()`. The click hit test already measures `countText`, and its width is the same in every frame.
- `internal/tui/columns.go`:
  - `detailsState` becomes a `Model` method returning `m.spinner()` for details that haven't arrived. The Size, Created, and Modified columns call it through the `Model` they already receive.
  - The now-unused `loadingCell` is removed. `ellipsis` stays for truncation, so a cut-off name's `…` and the indicator no longer look alike.
- `internal/tui/tree.go`: `flatten` takes the current frame and makes a folder being listed a `"Loading" + frame` placeholder. `listRow` gains a `loading bool` marking it, which `busy` checks. `refresh` already re-flattens on every message, so the row follows the frame, and `width()` stays constant because every frame is one column.
- `README.md`: in Usage, replace "followed by `…`" with the moving indicator, and say that it shows on folders being listed, details being read, and counting, and stops when the work is done or stopped.
- Changelog fragment: `changie new --kind Changed --body "Progress markers (loading rows, unfinished sizes and details, the counting footer) now animate while work is under way."`

## Interface

No commands, flags, or exit codes change. Only on-screen output changes: the static `…` progress markers in the places the spec names become a one-column animated indicator, and the footer's counting text gains the indicator after it.

## Testing

`TestMain` stubs `tick` to return nil. A scheduled tick shows as `ticking` set. Frames advance only when a test sends `frameMsg` itself, so nothing sleeps, and existing `drain` helpers terminate as before. Existing expectations of `Loading…` and `…` (e.g. `tui_test.go`, `tree_test.go`, `hidden_test.go`) change to `"Loading" + frame 0`, and `"MiB" + frame 0` for running totals.

New tests in `internal/tui/spinner_test.go`, by criterion:

- **Footer animates:** while counting, the footer contains `counting: N items` followed by frame 0. After a `frameMsg` it shows frame 1, with `N` unchanged.
- **Root total animates:** while counting, before and after a `frameMsg`, `pathLine` ends with the running total plus the current frame.
- **Loading row animates:** a folder being listed renders `Loading` plus the current frame, and the frame advances on `frameMsg`.
- **Size cells animate:** a folder with a running total shows it followed by the frame, and a folder with nothing counted shows the frame alone.
- **Detail cells animate:** before `detailsMsg` arrives, an entry's Size (for files), Created, and Modified cells show the frame.
- **Same frame everywhere:** in a view with a loading row, pending details, running sizes, and counting, every indicator shows the same frame, after zero and several `frameMsg`s.
- **Stops on finish or stop:**
  - after the last `progressMsg`, or after Esc and a click on the counting text, the view has no frame glyph, and the next `frameMsg` returns no command and clears `ticking`;
  - a listing arriving or failing removes the loading row's glyph;
  - details arriving remove the glyph from their cells.
- **Idle does nothing:** with everything loaded and counted, `Update` of any message leaves `ticking` unset, and a stray `frameMsg` returns no command.
- **Restarts:** after counting stops, pressing Esc to resume, or expanding a folder, sets `ticking` again.
- **Rate:** `frameInterval` is 100 ms. This is checked as a value; no timer is run.
- **NO_COLOR:** rendered under the ASCII color profile (as in `style_test.go`), the frame glyphs are present and differ between frames.
- **Constant width:** every frame has `ansi.StringWidth == 1`, and rendering at a fixed size gives identical line widths and column positions across all ten frames.
- **Glyphs render:** every frame is in the Braille Patterns block (U+2800 to U+28FF), which the default fonts above include. A manual check on Windows Terminal, macOS Terminal, and a Linux terminal confirms it before marking the spec done.
- **Responsive:** with ticking under way, the key and mouse sequences from the spec 0008 responsiveness test give the same results with `frameMsg`s interleaved, and a `frameMsg` never moves the cursor, offset, or name scroll.
- **Narrow terminal:** at small widths (e.g. 20×5), every line of the view is at most the terminal width in every frame, and the line count equals the height.
- **Earlier specs still hold:** the full existing suite passes, with only the expectations listed above changed.
- **README:** reviewed in the merge request (as for earlier specs' README criteria).

## Risks

- **Braille on older Windows consoles.** Windows 10's legacy console host with Consolas has no Braille, and frames would show as boxes. Windows 10 is past end of support, and Windows Terminal is the default on Windows 11. If this turns out to matter, switch `spinnerFrames` to characters Consolas has. That is a one-line change.
- **Redraw cost while counting a large tree.** Ten extra `Update`/`View` passes a second add to the progress messages already arriving. `View` renders only a screenful, and `refresh`'s `flatten` is O(listed rows), which existing tests already treat as acceptable. Watch for it in the 1,000,000-file check from spec 0008.
- **Ambiguous-width terminals.** Some East Asian locale settings render certain symbols two columns wide. Braille patterns are narrow in Unicode's width tables, unlike `…`, so this is no worse than today.
