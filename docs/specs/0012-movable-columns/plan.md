# 0012. Movable columns: plan

- **Spec:** [spec.md](spec.md)
- **Created:** 2026-12-04

## Constraints

- [ADR 0002](../../decisions/0002-use-go-as-the-implementation-language.md): Go, standard library only (`maps`, `slices`); no new dependency.
- [ADR 0003](../../decisions/0003-use-bubble-tea-for-the-tui-and-the-standard-flag-package-for-arguments.md): column widths, hidden columns, column mode, and the drag in progress are UI state on `Model`, changed only in `Update`, from key and mouse messages. No background work and no new messages. Drags use Bubble Tea's own `MouseClickMsg`, `MouseMotionMsg`, and `MouseReleaseMsg`, which the existing `MouseModeCellMotion` already reports while a button is held.
- Constitution, Terminal UI rules: no flag or startup configuration. Column mode's keys are shown in the key help, and every mouse action has a keyboard equivalent. The selected column and hidden columns are marked with text (`║`, `·`, and the key help naming the selected column), not color.
- Constitution, Principle II: column changes touch only layout state. They never return a command, apart from the animation tick that every update already returns.

No new ADR: everything stays inside ADR 0003's model.

## Approach

**State.** `Model` gains:

- `widths map[string]int`: user-set widths by column title. A column without an entry uses its default width from `columns.go`.
- `hiddenColumns map[string]bool`: columns the user has hidden.
- `columnMode bool` and `selectedColumn string`: column mode, and the selected detail column's title.
- `drag columnDrag`: the border drag in progress, if any: the column being resized (or, on a doubled border, the hidden column to reveal), the pointer's x where the drag started, and the column's width and maximum width at that point.

Both maps are cloned before every write, as `chooseSort` does with `m.sort`, since earlier models may share them. Reset (`r`) sets both to nil.

**Layout.** Today `layout(width, showCreated)` picks from fixed columns. It becomes `layout(width int, candidates []column)`, with the same priority-order dropping. `Model.layout` builds the candidates in display order (Type, Size, Created only if `showCreated`, Modified), applying `widths`. It treats hidden columns as follows:

- Outside column mode, a hidden column is left out. The next shown column gets `doubled: true`, so its left border is drawn `║` (with `╫` on the rule), and `reveal` set to the first hidden column of the group. If the group comes after the last column, a zero-width end marker column carries the doubled border and `reveal` instead.
- In column mode, a hidden column is a 1-cell placeholder headed `·`, with blank cells and normal borders, so it can be selected.

Placeholders and the end marker are flagged `placeholder: true`. Sort digit keys (`sortByKey`), header clicks (`clickHeader`), and cell values (`Model.tableRow`) skip them, so the digits count only real shown columns. Since `refresh` already clamps `nameScroll` from `m.layout()`, the Name scroll stays in bounds without changes.

`column` gains `doubled bool`, `reveal string`, and `placeholder bool`. `tableRow` and `ruleRow` choose `gap` or `doubleGap` (`" ║ "`), and `cross` or `doubleCross` (`╫`), per column.

**Mouse.** In `Update`:

- `MouseClickMsg`, left button, on a border (`borderAt` gives the column and how many cells into ` │ ` or ` ║ ` the press is) on any row from the header down to the last listed row, including the rule and placeholder rows. A `│`'s line, or a `║`'s line or right cell, starts resizing the column after it. A `║`'s left cell, or any cell of a trailing `║` after the last column, starts a reveal. Either way nothing changes yet and the cursor doesn't move. Clicks elsewhere on the header still sort, and clicks elsewhere on rows (including beside a `│`) still move the cursor.
- A click on any cell of a `║` is recorded in `lastClick` (its `reveal` field, alongside the existing `node` used for double-clicking entries). A second click on the same `║` within `doubleClickInterval` shows the first hidden column there at its stored width (`clickDoubledBorder`) and starts no drag.
- `MouseMotionMsg` during a drag: the new width is `startWidth + startX - x`, since the column's right edge stays put while Name absorbs the change.
  - At `<= 0` (the pointer has reached the column's right edge), hide the column.
  - Otherwise, clamp it to `[3, maxWidth]` and unhide it if this drag hid it. `maxWidth` is the start width plus Name's width beyond `minNameWidth` when the drag starts, so Name keeps 20 cells and dragging never triggers space-based hiding.
  - For a doubled-border drag, the first leftward motion shows the reveal column at 3 cells, if Name keeps 20 cells after it. The drag then continues as a normal resize of that column, starting from that point.
- `MouseReleaseMsg` (or any new click) ends the drag.

**Keyboard.** `c` toggles column mode. While column mode is on, `Update` routes keys through `columnKey` before the usual handling:

- Left/Right step `selectedColumn` through the available detail columns (hidden ones included; Created only if `showCreated`), without wrapping.
- `+`/`=` and `-` change its width by 1 within `[3, maxWidth]` (`growColumn`, `shrinkColumn`). `+` stops when Name would fall below 20 cells. `-` at 3 cells hides the column instead, and does nothing to a hidden one. `+` on a hidden column shows it at 3 cells, mirroring a reveal drag, if Name keeps 20 cells once the placeholder is replaced. Space still restores the width the column had before it was hidden. A column hidden only for lack of space isn't hidden by the user, so `-` shrinks its stored width, and hides it at 3 cells.
- `space` toggles it in `hiddenColumns`.
- `s` calls `chooseSort` with it, as its digit key or heading click would, so a hidden column can be sorted by too.
- `r` resets both maps.
- `esc`, `enter`, and `c` end column mode.

Every other key, including the cursor keys, digits, `.`, `>`, and `q`, goes through as usual. Esc ends column mode instead of stopping counting while column mode is on. Entering column mode selects the first shown detail column, or Type if none is shown.

**Showing column mode.** The selected column's heading is drawn in `cursorStyle` (reverse). The footer's key help is replaced by `columnKeyHelp`, prefixed with the selected column's name and `(hidden)` when it's hidden, e.g. `Size (hidden): ←→ choose · +- width · space hide · s sort · r reset · esc done`. The name in the key help keeps the selection readable with no color or reverse video.

## Changes

- `internal/tui/columns.go`:
  - `column` gets `doubled`, `reveal`, and `placeholder`.
  - New constants `doubleGap`, `doubleCross`, `minColumnWidth = 3`, and `placeholderTitle = "·"`.
  - `layout` takes its candidate columns.
  - New `detailColumns(showCreated)` returns the default candidates.
  - `tableRow` and `ruleRow` draw doubled borders.
- `internal/tui/resize.go` (new):
  - `columnDrag`.
  - `Model.columns()`, which builds the candidates from `widths`, `hiddenColumns`, and `columnMode`.
  - `startDrag`, `dragTo`, and `endDrag`.
  - `columnKey` (column mode's keys), `setWidth`, `toggleColumn`, `resetColumns`, and `maxColumnWidth`.
- `internal/tui/style_test.go`: the footer check in `TestHeadingStyles` expects the footer cut to width before styling is stripped, since the longer key help now ends on a space at width 100.
- `internal/tui/tui.go`:
  - New `Model` fields.
  - `Model.layout` uses `m.columns()`.
  - `Update` handles `c`, routes column mode's keys, and handles `MouseMotionMsg` and `MouseReleaseMsg`. A header click on a border starts a drag.
  - `clickHeader` and `View` skip placeholders, and `View` marks the selected heading and swaps the key help.
  - `keyHelp` gains `c columns`.
- `internal/tui/sort.go`: `sortByKey` counts only non-placeholder columns.
- `README.md`: a Usage paragraph on resizing (dragging a header border), hiding and showing (dragging to the edge, the `║` mark, and column mode's keys), and `r` to reset.
- `.changes/unreleased/`: `changie new --kind Added --body "Resize, hide, and show columns."`

## Interface

No flags, exit codes, or machine-readable output change. In the UI:

- New key: `c` for column mode, which has its own keys (←→, `+`/`=`, `-`, Space, `s`, `r`, Esc/Enter/`c`).
- New mouse actions: drag a header border to resize, drag to the column's edge to hide, and drag a `║` border to show.
- New marks: `║`/`╫` where columns are hidden, `·` placeholders in column mode, and a reversed selected heading.

## Testing

Tests are in `internal/tui/resize_test.go`. They feed `key`, `leftClick`, `tea.MouseMotionMsg`, and `tea.MouseReleaseMsg` values through `send`, and check `viewLines`/`headerLine` and `│`/`║` positions (`positions` from `style_test.go`). They reuse the `detailed` and `sortable` fixtures. A small `drag(m, fromX, toX)` helper sends the press, motions, and release. Tests are hermetic, with no timing.

| Criterion | Test |
|---|---|
| Defaults unchanged | Existing `columns_test.go`, `style_test.go`, and `tui_test.go` pass unchanged. `TestLayoutHidesColumnsByPriority` is updated only to call `layout(w, detailColumns(true))`. |
| Name always first and fills the rest | `TestDragBorderResizes`: Name narrows by as much as Size widens, and the rule still spans the terminal width. |
| Drag left widens, right narrows, Name compensates, rows stay aligned | `TestDragBorderResizes`: drag Size's left border 4 left, then 2 right, checking the width after each motion (before release) and `assertBorders` throughout. |
| Drag from any row | `TestDragBorderOnAnyRow`: a drag from the rule, the first entry row, and the last entry row resizes Size without moving the cursor; a press below the last row doesn't; a `║` dragged from an entry row reveals. |
| 3-cell minimum and Name's 20-cell minimum | `TestDragClampsWidth`: dragging far left stops where Name has 20 cells; dragging right short of the column's right edge stops at 3. |
| Narrow columns truncate with `…`; Size stays right-aligned; sort marker survives | `TestNarrowColumnTruncates`: Type at 3 cells shows `Ar…`, a Size cell ends at the border, and a sorted Size heading keeps `▲`. |
| Press without moving, or not on a border, resizes nothing; header clicks still sort | `TestBorderPressWithoutMoveDoesNothing`: press and release on a border leaves the view unchanged. `TestHeaderClickStillSorts`: a click in a heading still sorts after column changes. |
| Hide frees width; show restores its place and width | `TestHideAndShowColumn`: in column mode, widen Size to 14, press Space (Name grows by 17), then Space again (back at 14, between Type and Modified). |
| User-hidden stays hidden at any width | `TestHiddenColumnStaysHiddenWhenWider`: hide Type, resize to 200 wide, and Type is still absent. |
| Created unavailable can't be shown or offered | `TestCreatedNotOfferedWithoutCreationTimes`: with `showCreated` false, Right in column mode steps Type → Size → Modified, and no `·` appears for Created. |
| All detail columns hidden leaves Name, header, and rule | `TestAllColumnsHidden`: hide all four. The header, rule, and Name are shown, with one trailing `║` marker. |
| `c` starts column mode; selected heading marked; key help swapped | `TestColumnModeStarts`: after `c`, the footer contains `Type: ←→ choose`, and Type's heading is reversed (`sgrParams` shows reverse). |
| Column mode keys: ←→, `+`/`=`, `-`, Space, `r`, Esc/Enter/`c` | `TestColumnModeKeys`: a table-driven walk through each key and its effect on widths, hidden state, and the selected column. Hidden columns appear as `·` placeholders while column mode is on and can be selected. Each of Esc, Enter, and `c` ends it. |
| `-` hides at the minimum; `+` shows a hidden column | `TestPlusMinusHideAndShow`: `-` from 10 to 3, then once more hides Size; `-` again changes nothing; `+` shows it at 3 and another `+` widens it. A Size hidden by Space at 12 comes back at 3 with `+`. With no room for Name, `+` leaves a hidden column hidden. |
| `s` sorts by the selected column | `TestColumnModeSorts`: `s` cycles Size ▲, ▼, off; `s` on Type in between adds it second; `s` on a hidden Type sorts by it; the key help lists `s sort`. |
| Other keys still work in column mode | `TestColumnModeKeepsOtherKeys`: in column mode, Down moves the cursor, `3` sorts, `.` toggles hidden entries, and `q` quits. |
| Drag to the edge hides; drag back in the same drag shows | `TestDragToEdgeHides`: dragging Size's border to its right edge removes Size. Continuing back left shows it at 3 cells. |
| `║` marks hidden columns on every row; trailing; groups share one; space-hidden unmarked | `TestDoubledBorderMarksHidden`: hide Size → `║` between Type and Modified on the header, rule (`╫`), and entry rows. Hide Modified → `║` after the last column. Hide Size and Created → one `║`. A narrow terminal hiding Created shows no `║`. |
| Double-clicking `║` shows the first hidden column | `TestDoubleClickDoubledBorderReveals`: with Size (widened to 12) and Created hidden, a double-click on each cell of `║`, on the header and an entry row, shows Size at 12 and keeps Created marked; the cursor doesn't move and a later move resizes nothing. Two slow clicks do nothing. A trailing `║` reveals Modified. |
| `║`'s line and right cell resize the column after it | `TestDragDoubledBorderResizesNextColumn`: with Size hidden, dragging from either cell widens Created and keeps Size hidden; a press beside `║` doesn't move the cursor. |
| Dragging `║` left reveals the first hidden column at 3, then widens; others stay hidden | `TestDragDoubledBorderReveals`: pressing the cell left of `║`; with Size and Created hidden, dragging the `║` left by 6 shows Size and keeps `║` before Modified for Created. A press on `║` with no motion changes nothing. A trailing `║`'s line reveals Modified. |
| Narrow terminal hides by priority using current widths, and restores them | `TestNarrowTerminalUsesCurrentWidths`: widen Type to 20, shrink the terminal, and Type drops at the expected width. Widen it back, and Type returns at 20. |
| Terminal resize keeps user widths and hidden columns | Covered by the two tests above, plus `assertBorders` after each resize. |
| Sort on hidden column persists; digits renumber | `TestSortOnUserHiddenColumn`: sort by Type, hide Type, and the order still follows Type. `2` now chooses Size. Show Type, and `Type ▲` is back. |
| Name scroll stays in bounds | `TestNameScrollClampedAfterColumnChange`: scroll Name sideways, hide every column, and the scroll stays within the new bound. Then narrow it by widening a column. |
| Widths and visibility survive expand, re-sort, sizes, hidden toggle | `TestColumnLayoutSurvivesUpdates`: after custom widths and a hidden column, expand a folder, send `progress`, press `3` and `.`, and the border positions are unchanged. |
| 100,000 entries stay responsive | `BenchmarkColumnChangeLargeTree`: drag motion and Space on `largeTree()`. No timing assertion; run manually and reported in the merge request. Layout is O(columns), so the cost should match an ordinary update. |
| Nothing read, counted, or expanded | `TestColumnChangesStartNoWork`: the commands returned by `c`, column mode keys, and drag messages are nil apart from the animation tick. |
| `NO_COLOR` readable | `TestColumnModeWithoutColor`: under `NO_COLOR`, the key help names the selected column and `(hidden)`, and `·`/`║` are present. |
| Specs 0002–0011 still hold | The full suite passes. |
| No file created, modified, or deleted | Column changes add no I/O. `TestColumnChangesStartNoWork` covers it. |
| README describes it | Reviewed in the merge request. |

## Risks

- **Terminals without drag reporting.** Some terminals or multiplexers drop motion events with a button held. The mouse then can't resize, but column mode still covers everything, as the spec allows.
- **Doubled-border reveal jump.** The revealed column appears 6 cells (3 wide plus its border) left of the `║` under the pointer, so the new border isn't exactly under the pointer. The spec only requires that it starts at 3 cells and widens as the drag continues. If it feels wrong, offsetting `startX` is a local fix.
- **Esc in column mode.** Esc normally stops or resumes counting. While column mode is on, it ends column mode instead, so a user who expects to stop counting must press it again. The key help shows Esc's meaning in each mode.
- **Placeholders consume width.** In column mode, each hidden column's `·` placeholder takes 4 cells, which on a narrow terminal can push another column out by priority while column mode is on. This is acceptable per the narrow-terminal rule, and the layout returns once column mode ends.
- **Copy-on-write maps.** Forgetting to clone before writing would let earlier models in tests see the change. Every write goes through `setWidth`, `toggleColumn`, and `resetColumns`.
