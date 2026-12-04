# 0011. Configurable sorting

- **Status:** Done
- **Created:** 2026-12-04

## Problem

The listing is always sorted by name, folders before files ([spec 0002](../0002-list-current-folder/spec.md)). Cleanup questions are mostly about other columns: which folders are biggest, which files haven't been touched in years, what's piled up of one type. Today users have to scan every row, or leave Hedgecut for another tool, to answer them. Folder sizes ([spec 0008](../0008-folder-sizes/spec.md)) made "what's biggest?" answerable but not findable at a glance. Users also need to combine orders (e.g. by type, then largest first within each type) and to get back to the default order without restarting.

## Principles

- **I (never block the user):** changing the sort is instant, also in large trees and while sizes or details are still being read; the UI keeps responding throughout.
- **II (cheapest work first):** sorting uses only what's already been read; it never reads, counts, or expands anything itself.
- **III (standalone and portable):** sorting behaves the same on Windows, macOS, and Linux.
- **IV (explicit, previewed changes):** read-only; sorting changes only the view.
- **Terminal UI rules (constitution):** sort order is a view preference with a sensible default (name, folders first), changed from within the running UI with no command-line option or other startup configuration. Every sort action is on the keyboard, with its keys shown in the key help, and also works by clicking column headers. The current sort is visible without color, and the layout still adapts to narrow terminals.

## User stories

1. As a user, I want to sort by any visible column, ascending or descending, so I can bring the largest, oldest, or newest entries to the top.
2. As a user, I want to sort by several columns at once, in an order I choose, so I can group entries by one column and order them by another within each group.
3. As a user, I want to remove a column from the sort, or remove all sorting, so I can undo a choice without starting over; with no sorting left I get the default order back.
4. As a user, I want to see at a glance which columns the listing is sorted by, in which direction, and in which order of priority, without relying on color.
5. As a user, I want sorting to work by keyboard and by clicking column headers.

## Acceptance criteria

The sort:

- [x] Given no sort has been chosen (at startup, or after every sort column has been removed), then entries are in the default order of spec 0002: folders before files and links, each group by name, case-insensitively.
- [x] Given a sort is chosen, then it is an ordered list of one or more visible columns, each ascending or descending. Entries are ordered by the first column; entries equal on it by the second, and so on; entries equal on every chosen column fall back to the default order.
- [x] Given a sort, then it applies within every listed folder at every depth (the root and every expanded folder), and to folders expanded later. Entries never move out of their folder; a folder's contents stay directly beneath it.
- [x] Given a sort by Name or Type, then values compare as text, case-insensitively. Given a sort by Size, then values compare as byte counts, with each folder's size its total (spec 0008). Given a sort by Created or Modified, then values compare as times.
- [x] Given a sort is chosen, then folders, files, and links are ordered together by the chosen columns, not grouped folders first (e.g. sorted by Size `▼`, the largest entry comes first, folder or file). Folders come before files only in the default order, including as its tie-break.
- [x] Given entries whose sorted value isn't available (still loading, unreadable `?`, unknown `—`, blank Size or Created), then they are placed after all entries with a value, in both ascending and descending order, ordered among themselves by the remaining sort columns and then the default order. A folder size that is still being counted sorts by its running total, and one that is a lower bound (`≥`) by its known total.
- [x] Given a sort that depends on values still arriving (details being read, sizes being counted), when those values change, then entries re-sort at once to match, with no key needed.
- [x] Given entries are reordered for any reason (values arriving, the sort changing, hidden entries toggled), then the cursor stays on the same entry, and that entry stays on the same screen row, so the row being looked at doesn't jump while others move around it. Where the list can't scroll far enough for that (near its top or bottom), the entry moves only as far as needed to stay visible.
- [x] Given hidden entries are shown or hidden (spec 0007), then they take their sorted place by the same rules, and the sort is unchanged.

Changing the sort:

- [x] Given a column that isn't in the sort, when it is chosen, then it is added as the last (lowest-priority) sort column, ascending.
- [x] Given a column sorted ascending, when it is chosen again, then it becomes descending and keeps its priority.
- [x] Given a column sorted descending, when it is chosen again, then it is removed from the sort; the columns after it move up one in priority. Removing the last sort column returns to the default order.
- [x] Given any sort, when the reset key is pressed, then every column is removed from the sort and the default order returns.
- [x] Given the keyboard, then each visible column can be chosen with a key: `1` for the first visible column (Name), `2` for the second, and so on, counting only columns currently shown. `0` is the reset key. Keys for columns not currently shown do nothing.
- [x] Given the mouse, when a column's header is clicked with the left button, then that column is chosen exactly as with its key. Clicking a header border or the space past the last column does nothing. (This replaces spec 0006 placing header clicks out of scope.)
- [x] Given the sort changes, then the listing reorders at once, the cursor stays as described above, and expanded folders stay expanded.

Showing the sort:

- [x] Given a column in the sort, then its header shows its direction, `▲` ascending or `▼` descending, readable without color. Given more than one sort column, then each also shows its priority (e.g. `Size ▼1`, `Type ▲2`). Given the default order, then no header shows a sort marker.
- [x] Given the header markers, then the column-hiding rules of specs 0004 and 0005 still hold, and the markers are part of each header's text, not extra columns; if a header is too narrow for its marker, the name is truncated before the marker is.
- [x] Given the Name column is scrolled sideways (spec 0006), then its sort marker is still shown alongside the scroll indicator.
- [x] Given a sort column is hidden because the terminal became too narrow, then the sort still applies and keeps its place; it shows again when the column returns. The column can still be removed with the reset key.
- [x] Given the key help, then it shows the keys to sort by a column and to reset sorting.

General:

- [x] Given a tree with 100,000 listed entries, when the sort changes, or entries re-sort while sizes are counted, then the cursor, scrolling, and keys respond with no noticeable delay, and sizes and details keep arriving.
- [x] Given a sort, then nothing is read, counted, or expanded because of it; folder sizes not yet counted are not counted early.
- [x] Given specs 0002 to 0010, then their criteria still hold, except that this replaces spec 0002's fixed sort order with the default described above, and spec 0006's "clicking column headings" being out of scope.
- [x] Given any run, then no file or folder is created, modified, or deleted.
- [x] Given this feature, then the README's Usage section says how to sort by columns, sort by several, remove a column from the sort, and reset to the default order.

## Out of scope

- Remembering the sort between runs, or setting it from the command line (the constitution reserves the command line for what must be known at startup).
- A different sort per folder.
- Sorting by values not shown as columns (e.g. extension, accessed time, item count).
- Natural ("version-aware") ordering of names, such as `file2` before `file10`.
- Choosing which columns are shown, or reordering them; that's the movable-columns roadmap item.
- Sorting in comparison panes, which don't exist yet.

## Open questions

None.
