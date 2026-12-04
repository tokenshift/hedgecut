# 0011. Configurable sorting: plan

- **Spec:** [spec.md](spec.md)
- **Created:** 2026-12-04

## Constraints

- [ADR 0002](../../decisions/0002-use-go-as-the-implementation-language.md): Go, standard library only (`slices`, `cmp`, `strings`); no new dependency.
- [ADR 0003](../../decisions/0003-use-bubble-tea-for-the-tui-and-the-standard-flag-package-for-arguments.md): the sort is UI state on `Model`, changed only in `Update` (keys and header clicks), and applied when rows are rebuilt. No background work, and no new messages.
- Constitution, Terminal UI rules: no flag or startup configuration. Keys are shown in the key help. Header clicks have keyboard equivalents. Markers are text (`▲`/`▼`, digits), not color.
- Constitution, Principle II: sorting reads only values already on the model (`node.details`, `Model.sizes`, `Model.running`). It never starts a read or a count.

No new ADR. The change stays inside the TUI package and existing decisions.

## Approach

**Sort state.** `Model.sort` is a `[]sortKey`, each holding a column title and `descending bool`, in priority order. It starts empty (default order). Choosing a column (`m.chooseSort(title)`) cycles it through absent → appended ascending → descending (same position) → removed. `0` sets the slice to nil.

**Sort values per column.** `column` gains `sortValue func(n *node, m Model) (sortValue, bool)`, which returns false when the value isn't available. `sortValue` is `struct{ text string; number int64 }`, compared with `cmp.Or(strings.Compare(text), cmp.Compare(number))`, so one comparison covers text, sizes, and times:

- Name: lowercased name, always known.
- Type: lowercased `typeLabel`, always known.
- Size: a folder uses `m.sizes[path].Bytes` (unknown if `Elsewhere`; a `≥` total uses its known bytes), then `m.running[path]` while counting, and otherwise is unknown. A file or link uses its details' `Size` once read without error.
- Created: the details' `Created`, in Unix nanoseconds. Unknown while loading, if unreadable, or if zero (`—`).
- Modified: the details' `Modified`, under the same rules.

Name is not a `column` today (the header writes `"Name"` literally). A `nameColumn` value is added so that it has a title and a `sortValue` like the others. It is used for the header title and for sort lookup, not for layout.

**Comparator.** `m.sortOrder()` returns nil for the default order, or a comparator that walks `m.sort`. It looks up each key's column by title among all five columns once per call, not only the visible ones, so a sort on a column hidden by width keeps applying. A known value comes before an unknown one in either direction. Two known values compare by `sortValue`, negated for descending. Two unknown values go on to the next key. When every key ties, it falls back to the default order, `scan.Compare(a.entry, b.entry)`. `scan.compare` is exported as `scan.Compare` for this, so the default order has one definition. Folders aren't grouped first under a chosen sort, because grouping lives only in that fallback.

**Where sorting happens.** `flatten` takes the comparator. When it isn't nil, `flatten` iterates over a sorted copy of each listed folder's `children` instead of `children` itself, and `children` keeps scan order. The copy is kept on the folder (`node.sorted`, reset by `setEntries`) and sorted again in place on each update. Values change little between updates, so the next sort starts from nearly sorted entries, which `slices.SortFunc` handles in close to linear time. Benchmarks showed that sorting a fresh clone each time took about 65 ms per update with 100,000 entries, against about 6 ms with the kept copy. This leaves the detail lookup alone, since it indexes `children` by position (`folder.detailed`). It also means an empty sort is the existing code path exactly, and removing the last key needs no re-sort. `refresh` already runs `flatten` after every `Update`. That gives the live re-sort for free: values arriving in `detailsMsg` and `progressMsg`, sort changes, hidden toggles, and folders expanded later. Entries never leave their folder, because each folder's children are sorted separately and recursion stays as it is.

**Right key.** Right on an expanded folder moves to `children[0]`, which is no longer the first row shown under a sort. It changes to the row after the cursor, when that row is an entry whose parent is the folder. That is the first entry shown, whatever the sort and hidden settings.

**Cursor keeps its screen row.** At the start of `refresh`, record the cursor's entry and its screen row (`cursorIndex() - offset`). After rebuilding, if the cursor is still on that entry and the view wasn't wheeled, set `offset = newIndex - screenRow`. The existing clamps then bound it to the list and keep the cursor visible, which covers the spec's top/bottom exception. Cursor movement keys change the entry, so they keep today's scroll-to-visible behavior. Resizes and expand/collapse below the cursor already leave its row in place, so their behavior doesn't change. A hidden toggle above the cursor now keeps the cursor's row instead of letting it drift down. The spec requires this.

**Keys.** In `press`, `"1"`…`"5"` choose `[nameColumn] + layout columns`, by index among those currently shown. An out-of-range digit does nothing. `"0"` resets. `keyHelp` gains `1-5 sort · 0 unsort`.

**Header clicks.** `click` handles `y == 1` (the header line) before the entry-row checks. It walks the same column borders as the existing row hit test: `x` inside the Name region chooses Name, inside a detail column's cells chooses that column, and on a `│` border or past the last column does nothing.

**Header markers.** A column in the sort gets a marker after its title: ` ▲` or ` ▼`, plus the 1-based priority when `len(m.sort) > 1` (e.g. `Size ▼1`). Each column's title and marker fit its width with room to spare: `Modified ▼5` is 11 cells, and the narrowest columns, Type and Size, are 10. Name has at least 20 cells, including the `‹ ` scroll marker. Still, `fit` is called on the title alone, cut to the width minus the marker's width, before the marker is appended. That way the spec's "name truncated before marker" holds even if the widths change. The Name header becomes `scroll marker + "Name" + sort marker`.

## Changes

- `internal/scan/scan.go`: rename `compare` to `Compare` and give it a doc comment (folders first, then name ignoring case, then exact name).
- `internal/tui/sort.go` (new): `sortKey`, `sortValue`, `allColumns`, `chooseSort`, `sortOrder`, `sortMarker`, `headerTitle`, and the digit-to-column lookup (`sortByKey`).
- `internal/tui/columns.go`: add the `sortValue` field to `column`, a `sortValue` for each column, and `nameColumn`.
- `internal/tui/tree.go`: `flatten` takes `order func(a, b *node) int` (nil for default) and, when it's set, iterates over the folder's kept sorted copy (`node.sorted`), which it sorts again first.
- `internal/tui/tui.go`: add the `sort` field. `press` handles digits, `0`, and the new Right. `click` handles header clicks. `refresh` passes the comparator and keeps the cursor's screen row. `View` adds header markers. `keyHelp` gains the sort keys.
- `README.md`: a Usage paragraph on sorting covering keys, header clicks, multi-column priority, the ▲→▼→off cycle, `0`, mixed folders/files, unknown values last, and live re-sorting.
- `.changes/unreleased/`: an `Added` fragment, "Sort the listing by any column, or several, ascending or descending."
- `docs/specs/0011-configurable-sorting/spec.md`: tick the criteria and set status `Done` when they pass.

## Interface

No commands, flags, exit codes, or machine-readable output change. In the UI:

- Keys: `1`–`5` choose the nth visible column (Name is `1`). `0` resets to the default order.
- Mouse: a left click on a column header chooses that column.
- Header: ` ▲`/` ▼` after sorted columns' titles, with a priority digit when more than one column is sorted.
- Footer key help: `1-5 sort · 0 unsort` added.
- `scan.Compare` is exported within the module's `internal/` tree, so it isn't a public API.

## Testing

Tests are in `internal/tui/sort_test.go`. They feed key, mouse, `detailsMsg`, and `progressMsg` values to `Update` and check `View` or the row order, using the existing helpers (`detailed`, `loaded`, `send`, `key`, `progress`, `viewLines`). Tests are hermetic and have no timing.

| Criterion | Test |
|---|---|
| No sort, or all removed → default order | `TestDefaultOrderWithoutSort`: folders first, then case-insensitive name. `TestRemovingLastSortRestoresDefault`: press `3` three times (Size ▲, ▼, off) and get the original order. |
| Ordered list of columns; ties go to the next key, then the default order | `TestSortByTwoColumns`: Type ▲ then Size ▼ over mixed types gives the expected order. Two entries tied on both columns fall back to name order. |
| Applies at every depth, including to folders expanded later, and entries stay in their folder | `TestSortAppliesInEveryFolder`: expand a folder, sort by Size ▼, and check that each folder's children are ordered under it. Then expand another folder and check that it is sorted too. |
| Text case-insensitive; Size in bytes (folder totals); times as times | `TestSortValueKinds`: `b.txt`/`A.txt` by Name. `9 B` vs `1 KiB` by Size (numeric, not text). A folder's total from `progress` sorts against files. Modified times that sort differently as text and as times (different years). |
| Folders and files mixed under a sort | `TestSortMixesFoldersAndFiles`: a large file sorts above a smaller folder by Size ▼. |
| Unknown values last in both directions; running totals and `≥` totals sort by bytes | `TestUnknownValuesSortLast`: entries with no details yet, an `Err`, a zero Created, and an `Elsewhere` folder come after known values under ▲ and ▼. `TestRunningAndPartialSizesSort`: a running total and a `Partial` size sort by their bytes. |
| Live re-sort as values arrive | `TestResortsAsValuesArrive`: sort by Size ▼, then send a `progress` that makes a later folder the largest. It moves to the top with no key pressed. The same check covers details arriving through `looked`. |
| Cursor keeps its entry and screen row on reorder; moves only as needed near the ends | `TestCursorKeepsScreenRowOnResort`: a tall list with the cursor mid-screen. A progress update reorders entries around it, and the cursor's entry stays on the same view line. `TestCursorRowClampedAtEnds`: when the reorder would need scrolling past the list's start or end, the cursor stays visible. `TestCursorKeepsScreenRowOnHiddenToggle`: same check for `.`. |
| Hidden entries take their sorted place; the sort is unchanged | `TestHiddenEntriesSorted`: toggle `.` under Size ▼. A hidden file lands in size order, and the header markers are unchanged. |
| Choose: add as last ▲, then ▼ in the same priority, then remove so later keys move up | `TestChooseSortCycle`: `3`, `2`, `3` gives Size ▼1, Type ▲2. Another `3` leaves Type ▲ alone, with no digit. |
| `0` resets | `TestResetKey`: after two keys, `0` restores the default order and clears the markers. |
| Digit keys count only shown columns; out-of-range digits do nothing | `TestDigitKeysFollowVisibleColumns`: at a width that hides Created and Type, `2` chooses Size and `4` does nothing. With all columns shown, `5` chooses Modified. |
| Header click chooses like the key; border and past the end do nothing | `TestHeaderClickSorts`: a click inside the Size header equals `3`. Clicks on a `│` and past the last column change nothing. A click on the Name header chooses Name. |
| Sort change reorders at once and keeps expanded folders expanded | `TestSortChangeKeepsExpansion`: expand a folder, press `3`, and check that it is still expanded, its children are shown, and the cursor is on the same entry. `TestRightMovesToFirstShownChild`: Right on an expanded folder moves to the first child shown under the sort. |
| ▲/▼ and priority markers without color, and none by default | `TestHeaderMarkers`: under `NO_COLOR` (as in the existing style tests), the header shows `Size ▼1` and `Type ▲2`. A single key shows no digit. The default order shows no marker. |
| Markers don't break column hiding; title truncated before marker | `TestHeaderMarkersKeepLayout`: column positions (`│`) are identical with and without a sort at several widths. `TestHeaderTitleKeepsMarker`: `headerTitle` with a too-narrow width keeps the marker and truncates the title. |
| Name marker shown with the scroll indicator | `TestNameMarkerWhenScrolled`: after `shift+right`, the Name header shows `‹ Name ▲`. |
| A sort on a hidden column keeps applying and shows when the column returns | `TestSortOnHiddenColumnPersists`: sort by Type at full width, then resize so Type is hidden. The order is still by Type. Resize back and `Type ▲` returns. `0` clears it while hidden. |
| Key help shows sort keys | `TestKeyHelpShowsSortKeys`: the footer contains `1-5 sort · 0 unsort`. |
| 100,000 entries stay responsive | `BenchmarkResortLargeTree`: an update while sorted by Size, as counting reports progress. `BenchmarkFirstSortLargeTree`: choosing a sort and resetting it, from unsorted entries. Neither has a timing assertion, per the hermetic rule; they're run manually. Results on an Apple M3 Pro: re-sorting adds about 6 ms to an update, on top of about 19 ms that rebuilding 100,000 rows already took before this feature. The first sort of 100,000 unsorted entries adds about 40 ms, once, on the key press. |
| Sorting reads, counts, and expands nothing | `TestSortStartsNoWork`: the command returned by pressing `1`–`5`/`0` and by header clicks is nil, apart from the animation tick. |
| Specs 0002–0010 still hold | Full suite passes. Existing tests that relied on Right going to `children[0]`, or on offsets after a hidden toggle, are checked and kept unchanged where the behavior is the same. |
| No file created, modified, or deleted | Sorting adds no I/O. `TestSortStartsNoWork` covers it. |
| README describes sorting | Reviewed in the merge request. |

## Risks

- **Re-sorting on every update.** `refresh` runs after every message, including spinner frames, so every listed folder is sorted again each time. Keeping each folder's sorted order between updates makes that nearly linear (see Testing). Rebuilding all rows on every update already costs about 19 ms with 100,000 listed entries, independent of sorting. If that becomes a problem, it's a separate fix, e.g. rebuilding rows only on messages that change them.
- **Rows moving under the user.** Live re-sorting while counting moves rows around the cursor constantly. Pinning the cursor's screen row keeps the row being looked at still, but the rest may churn. The spec chose this. Throttling would be a spec change.
- **Changed scroll behavior on hidden toggles.** Keeping the cursor's screen row changes where the view lands after `.`/`>` when rows appear above the cursor. Spec 0007 tests that pin exact offsets may need their expectations updated, with the reason given in the merge request.
- **Digit keys shift with width.** `2` means Type at full width and Size when Type is hidden. The spec accepts this, but it may surprise users. The header markers show what was chosen.
