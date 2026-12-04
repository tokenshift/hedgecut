# 0006. Expand and collapse folders: plan

- **Spec:** [spec.md](spec.md)
- **Created:** 2026-12-03

## Constraints

- [ADR 0003](../../decisions/0003-use-bubble-tea-for-the-tui-and-the-standard-flag-package-for-arguments.md): the tree, cursor, and scroll state change only in `Update`; background folder reads and detail lookups only return messages. Mouse input uses Bubble Tea's own mouse mode and messages. No new dependencies.
- [ADR 0004](../../decisions/0004-keep-a-changelog-generated-by-changie-from-per-change-fragments.md): two `Added` fragments.
- Constitution, Terminal UI rules: keyboard and mouse both supported, keys shown on screen, no meaning by color alone (cursor is reverse video, markers are characters), adapts to resizing, tested by feeding events without a terminal.
- Constitution, Testing: tests are hermetic, so folder reads in tests use `t.TempDir()` trees and double-click timing uses an injected clock, never sleeps.

No new ADR: concurrent background reads reporting through messages, and Hedgecut timing its own double-clicks, stay within ADR 0003.

## Approach

**Tree.** The model holds a tree of `node`s instead of a flat entry slice. The root node is the listed folder; every other node is one entry with its `scan.Entry`, its details (nil until looked up), its parent, its depth (top-level entries are 0), and, for folders, whether it is expanded and its load state: not loaded, loading, loaded, or failed (with the error). A folder's children are kept after it's collapsed, so re-expanding shows them, and their own expanded state, without re-reading. Links are never expandable, since `scan.Entry.IsDir` is already false for them.

**Rows.** After every `Update`, the visible tree is flattened into `[]listRow`: each row is either an entry (a node) or a placeholder under an expanded folder (`Loading…`, `(nothing to show)`, or `(cannot read: <reason>)`), with its depth. The root's own loading and empty messages become placeholders at depth 0, replacing today's special cases in `View`. Flattening is linear in the expanded part of the tree, which is only what the user opened.

**Cursor.** The cursor is a `*node`, not an index, so it stays on the same entry when rows are inserted or removed above it by an expand, collapse, or a load finishing; its row index is found after flattening. Moving it skips placeholder rows. Page Up/Down move by `rows()` and settle on the nearest entry row. `offset` (first visible row) is then adjusted just enough to keep the cursor visible, which replaces the current direct scrolling. Once the root loads, the cursor goes to the first entry; an empty root has no cursor.

**Expanding.** Right/Enter on a collapsed folder (or a click on its marker, or a double-click) sets it expanded. If it isn't loaded, it starts loading: its load generation is incremented and a command lists it in the background with `scan.ListAt(path)` and returns `loadedMsg{folder, generation, entries, err}`. Details then fill in per folder, in chunks as today, with `detailsMsg{folder, generation, details}`, each message asking for the next chunk. A message whose generation doesn't match its folder's current one, or whose folder is no longer loading, is dropped and requests nothing more. Collapsing a loading (or failed) folder resets it to not loaded and bumps the generation, so the read already under way is abandoned: its result is ignored and no further detail lookups are issued for it, and expanding again starts a fresh read. The messages carry the node only as an identifier; workers get just the path and names. Once a folder's names have been read, collapsing it keeps them, and its detail lookups carry on, so expanding it again shows them without reading again. A failed read is shown under the folder and stays failed until it's collapsed and expanded again; the root failing still quits as today.

**Names, indentation, and the marker.** The 2-cell gutter at the start of each row becomes the marker slot, and part of the Name cell: `▸ ` or `▾ ` for folders, blank for files, links, and placeholders. Each level adds 2 cells of indentation before it. So the Name cell's full text is `indentation + marker + name` (plus `/` for folders), always padded to the column's width so the cursor row spans the whole line, and `layout` and its breakpoints are unchanged: Name, including the gutter, keeps at least 22 cells, which meets the spec's 20-cell minimum including markers. Deeper indentation takes cells from the name.

**Horizontal scroll.** The model holds `nameScroll`, a cell offset into every row's full Name text. Each Name cell shows the window `[nameScroll, nameScroll+width)` of that text, with the last cell replaced by `…` (or the last two by `…/` for folders) when the text continues past the window; at `nameScroll == 0` this is today's truncation. Shift+Right/Left, the horizontal wheel, and Shift+wheel change it by 4 cells, clamped between 0 and the widest full Name text among all rows minus the column width. It is re-clamped after resizes, expands, and collapses. While it's above 0 the header reads `‹ Name`.

**Cursor row.** The cursor row is drawn in reverse video across its full width. Since an inner style's reset would end the reverse partway along the row, the row builder takes a base style and applies it to every segment (gutter, padding, separators, cells), with the folder name rendered in `folderStyle` combined with the base.

**Mouse.** `View` sets `MouseModeCellMotion`. A left click's row is `offset + y - 3` (path, header, and rule come first); clicks outside the list rows, on placeholders, or on a column separator do nothing. A click on an entry moves the cursor to it. A click whose x is the marker cell (`2·depth - nameScroll`) toggles the folder. Otherwise, if the previous left click was on the same node within 400 ms, it toggles and forgets the previous click, so a third click starts a new pair. The model holds the last click's node and time, and a `now func() time.Time` (set to `time.Now` by `New`, replaced in tests). The vertical wheel moves `offset` by 3 rows, clamped, and then moves the cursor to the nearest entry row on screen if it scrolled out of view.

**Keys and footer.** Up/Down, Page Up/Down, Home/End move the cursor. Right expands, or moves to the first child of an expanded folder. Left collapses an expanded folder, or moves to the parent unless the parent is the root. Enter toggles a folder. The footer's key help becomes `↑↓ move · ←→ open/close · shift+←→ scroll · q quit`, short enough to fit beside the scroll position at 60 columns (cut to width as today), and its `↑n ↓n` counts rows.

## Changes

- `internal/scan/scan.go`: add `ListAt(path string) ([]Entry, error)`, which opens the folder, calls `List`, and closes it. `List` and `Lookup` are unchanged.
- `internal/tui/tree.go` (new): `node`, `row`, flattening, cursor movement over rows, expand/collapse, and the load and detail commands and messages for any folder. `Init`'s root load becomes the root node's load; `lookUpDetails` moves here and takes the folder.
- `internal/tui/tui.go`: `Model` replaces `entries`, `details`, and `loaded` with the root node, rows, cursor, `nameScroll`, last click, and `now`. `Update` handles the new keys, mouse messages, and per-folder load messages. `View` draws rows, the cursor row, `‹ Name`, and sets the mouse mode. `keyHelp` updated.
- `internal/tui/columns.go`: `nameCell` takes the node's depth and `nameScroll` and builds the windowed `indentation + marker + name` cell; `tableRow` takes whether the row is the cursor's, and draws every segment of it in reverse video.
- `internal/tui/tree_test.go`, `internal/tui/mouse_test.go` (new): tests below. Existing tests are updated for folder markers in the gutter, the cursor row, and the new key help; `TestScrollKeys` becomes cursor-movement tests.
- `internal/scan/scan_test.go`: test for `ListAt`, and the read-only test also runs it.
- `internal/tui/style_test.go`: `assertBorders` accepts the path and footer cut to width, and compares against the model's own root.
- `README.md`: Usage describes the cursor, expanding and collapsing with keys and mouse, scrolling the Name column, and holding Shift (Option in some macOS terminals) to select text while the mouse is in use.
- `.changes/unreleased/`: two `Added` fragments, e.g. "Expand and collapse folders in place to browse the tree." and "Select and expand entries with the mouse, and scroll with the wheel."

## Interface

No commands, flags, exit codes, or errors change. In the UI: new keys (Right, Left, Enter, Shift+Right/Left), cursor keys now move a cursor rather than the view, and mouse clicks and wheel are handled. While the UI runs, the terminal's own text selection needs a modifier key.

## Testing

Tree tests build real folders under `t.TempDir()`, run the commands `Update` returns, and feed their messages back, so ordering is explicit and no timing is involved. Rendering tests compare stripped text at fixed sizes as today; style tests compare against the package's styles.

| Acceptance criterion | Test |
| --- | --- |
| Cursor on first entry, reverse video, visible with `NO_COLOR` | `TestCursorStartsOnFirstEntry`; `TestCursorRowIsReversed` checks the cursor row is the base style's rendering across the full width; `TestNoColorKeepsAttributes` extended to require reverse under the `ASCII` profile. |
| Up/Down, PgUp/PgDn, Home/End; stops at ends; view follows | `TestCursorKeys` (replaces `TestScrollKeys`): table of key sequences over 50 entries checking cursor entry and `offset`, including at both ends. |
| Resize keeps cursor on entry and visible | `TestResizeKeepsCursorVisible`. |
| `▸`/`▾` markers; files and links aligned | `TestMarkers`: collapsed, expanded, file, and link rows at depths 0 and 1. |
| Right/Enter expands with same rules as 0002/0004 | `TestExpandListsChildren` (rows, hidden entries left out, details), `TestExpandFollowsSpec0002Rules` (order and an unprintable name; skipped on Windows, which forbids such names), `TestEnterExpands`. |
| Left/Enter collapses, cursor stays | `TestCollapseHidesDescendants`. |
| Left moves to parent; nothing at top level | `TestLeftMovesToParent`. |
| Right on expanded moves to first entry | `TestRightMovesToFirstChild`, including an expanded empty folder (cursor stays). |
| Links to folders not expandable | `TestLinkIsNotExpandable`: Right, Enter, and a marker-position click on a link row do nothing and return no command. |
| Re-expanding keeps subfolder state and doesn't re-read | `TestReexpandRestoresState`: expand returns no command the second time, and the nested folder is still expanded. |
| 2 cells per level, other columns aligned | `TestNestedIndentation` at depths 0–3; `assertBorders` from `style_test.go` run on a nested tree. |
| Root always expanded | `TestLeftMovesToParent`: Left on top-level entries, including a collapsed folder, changes nothing. |
| `Loading…` at once; UI keeps working | `TestExpandShowsLoading`: before running the command, a `Loading…` row is under the folder, and cursor keys, another expand, and `q` all work. |
| Collapsing while loading abandons; re-expand restarts | `TestCollapseAbandonsLoad`: the stale `loadedMsg` and `detailsMsg` are ignored and return no command; the new expand's command is a fresh read whose result is shown. |
| Several loads, any finish order | `TestLoadsFinishOutOfOrder`: two folders expanded, second's message fed first. |
| Empty or all-hidden folder shows `(nothing to show)` | `TestExpandEmptyFolder`. |
| Unreadable folder shows reason, not fatal | `TestExpandUnreadableFolder`: folder removed after listing (portable); plus permission-denied on Unix only, skipped on Windows and as root. The program doesn't quit. |
| Placeholders indented; cursor can't rest on them | `TestExpandShowsLoading` (Down skips `Loading…`), `TestClicksOutsideEntriesIgnored` (click on it), and indentation checks in the three tests above. |
| Cursor stays on entry when rows change above it | `TestCursorStaysOnEntry`: expand, collapse, and a load finishing above the cursor. |
| Left click moves cursor | `TestClickMovesCursor`, with scrolled `offset`. |
| Marker click or double-click toggles; single click doesn't; third click doesn't | `TestMarkerClickToggles`; `TestDoubleClickToggles` with an injected clock: two clicks 300 ms apart toggle, 500 ms apart don't, on different rows don't, and a third click 100 ms later doesn't. |
| Wheel scrolls 3 rows, cursor follows | `TestWheelScrolls`: offset changes by 3, clamps at both ends, cursor moved into view only when needed. |
| Clicks on path, header, borders, footer, placeholders, past last row do nothing | `TestClicksOutsideEntriesIgnored`: table of coordinates; model unchanged. |
| Mouse actions also on keyboard | Covered by the keyboard tests above (cursor move, toggle, vertical and horizontal scroll). `TestViewEnablesMouse` checks mouse reporting is on; `TestDoubleClickCollapses` and `TestMarkerClickWhileScrolledSideways` cover the remaining click cases. |
| README mentions mouse and text selection | Checked in review; README updated in the same change. |
| Deep name truncated with `…`, marker and indentation kept | `TestDeepNameTruncated`, including a folder keeping `…/`. |
| Shift+arrows and horizontal/Shift wheel scroll Name; clamped | `TestNameScroll`: all four inputs, both bounds, other columns unchanged, every row shifted together. |
| `‹ Name` while scrolled | `TestNameScrollIndicator`. |
| Scroll re-clamped on resize, expand, collapse | `TestNameScrollReclamped`. |
| Column hiding with 20-cell minimum including indentation | `TestLayoutDropsColumnsByPriority` unchanged (Name including the marker gutter is ≥22). |
| Key help lists the new keys | `TestFooterShowsKeys`. |
| Specs 0002–0005 still hold | Full existing suite passes, updated only for folder markers, the cursor row, the key help, and cursor movement replacing scrolling. |
| Nothing modified; only expanded folders read | `TestOnlyExpandedFoldersAreRead`: no command is returned except for the root load, expands, and detail chunks, and each read command's path is the expanded folder's. Existing read-only checks in `scan` tests extended to `ListAt`. |
| README Usage describes expanding | Checked in review. |

All of `go build`, `go vet`, `go test -race`, `golangci-lint fmt --diff`, and `golangci-lint run` pass.

## Risks

- **Shared tree between model copies.** Nodes are pointers, so copies of `Model` share the tree. Bubble Tea only uses the latest model, so this is safe in the program, but tests must not reuse one model as the base of several independent sequences; helpers build a fresh model each time.
- **Abandoned reads still finish.** A collapsed folder's `ReadDir` can't be interrupted, so its goroutine runs to completion and its result is dropped. Detail lookups, the bulk of the work, do stop after the current chunk. A very slow read (e.g. a hung network share) leaves a goroutine behind until it returns; acceptable, since the UI isn't affected.
- **Mouse reporting varies by terminal.** Some terminals send Shift+wheel as horizontal wheel, some reserve Shift for their own selection and don't report it. Supporting both inputs covers most; the keyboard always works.
- **Double-click timing in the UI goroutine.** Click times are taken when the message is handled, not when the click happened, so a busy `Update` could stretch the interval. `Update` does no slow work, so this is negligible.
- **Cursor row styling.** Nested Lip Gloss styles reset attributes; the base-style approach must cover every segment, or the reverse video breaks partway along the row. `TestCursorRowIsReversed` catches it.
- **Large expanded trees.** Flattening on every message is linear in the expanded tree. Fine for what a person expands by hand; if expand-all is added later, rows may need to be maintained incrementally.
