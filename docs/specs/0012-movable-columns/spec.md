# 0012. Movable columns

- **Status:** Done
- **Created:** 2026-12-04

## Problem

Column widths are fixed ([spec 0004](../0004-show-file-details-in-columns/spec.md)): Type, Size, Created, and Modified always take the same width, and Name gets whatever is left. Columns disappear only when the terminal is too narrow, in a fixed priority order. Users can't give long names more room by dropping a column they don't care about (e.g. Created, or Type when the extension is in the name anyway), can't widen Type to read a long uppercased extension that's cut off with `…`, and can't narrow a column to fit more in a small terminal. Today the only way to change what's shown is to resize the whole terminal.

## Principles

- **I (never block the user):** resizing, hiding, and showing columns are instant, also in large trees and while sizes or details are still being read, and never wait for background work.
- **II (cheapest work first):** column changes affect only the view; they never read, count, or expand anything. Showing a hidden column doesn't start any work that wasn't already running.
- **III (standalone and portable):** behaves the same on Windows, macOS, and Linux, in any terminal that reports mouse drags; with one that doesn't, everything still works from the keyboard.
- **IV (explicit, previewed changes):** read-only; column changes affect only the view.
- **Terminal UI rules (constitution):** column widths and visibility are view preferences with sensible defaults (those of specs 0004 and 0005), changed from within the running UI, with no command-line option or other startup configuration. Every column action is on the keyboard, with its keys shown in the key help, and also works with the mouse. Hidden columns and the column being changed are shown without relying on color. The layout still adapts to resizing and narrow terminals.

## User stories

1. As a user, I want to widen or narrow a column by dragging its border, so I can give room to what I'm reading.
2. As a user, I want to hide columns I don't need, so Name gets more room, and show them again later.
3. As a keyboard user, I want to do all of the above without the mouse.
4. As a user, I want my column choices kept while I work (expanding folders, sorting, resizing the terminal), and an easy way back to the default layout.

## Acceptance criteria

Defaults:

- [x] Given no column has been changed, then the columns, their widths, and the narrow-terminal hiding of specs 0004 and 0005 are exactly as before.
- [x] Given any column changes, then Name is still always shown, first, and fills the width the other columns leave, as before.

Resizing:

- [x] Given the border to the left of a detail column (Type, Size, Created, Modified), on the header row, the line under it, or any entry or placeholder row, when it is dragged with the left mouse button, then that column's width follows the pointer as it moves: dragging left widens the column, dragging right narrows it, and Name shrinks or grows by the same amount. Every row, the header, and the line under it stay aligned throughout the drag.
- [x] Given a resize, then a column can't be made narrower than 3 cells, nor wide enough to leave Name fewer than 20 cells (spec 0004's minimum); dragging past either limit stops the column at it, except as described under mouse hiding below.
- [x] Given a column narrower than its values or heading, then they are cut with `…` as in spec 0004; right-aligned Size values stay right-aligned. Sort markers (spec 0011) keep their priority over the heading text.
- [x] Given a press on a border released without moving, or a press anywhere other than a border (including below the last row), then no column is resized and the cursor doesn't move; header clicks still sort as in spec 0011.

Hiding and showing:

- [x] Given a detail column, when it is hidden, then it disappears and Name takes its width. Given a hidden column, when it is shown, then it returns in its usual place, at the width it had before it was hidden.
- [x] Given a column the user has hidden, then it stays hidden however wide the terminal becomes, until the user shows it.
- [x] Given the Created column isn't available because the folder's filesystem doesn't report creation times (spec 0004), then it can't be shown, and isn't offered as a hidden column.
- [x] Given every detail column hidden, then the listing shows Name alone, still with the header and the line under it.

Keyboard:

- [x] Given the listing, when `c` is pressed, then column mode starts: one detail column's heading is marked as selected, readable without color, and the key help shows column mode's keys instead of the usual ones.
- [x] Given column mode, then Left and Right select the previous or next detail column, including hidden ones, which are shown while column mode is on as a marked placeholder in their place so they can be selected; `+` (or `=`) widens the selected column by 1 cell and `-` narrows it, within the limits above; `-` on a column at its 3-cell minimum hides it, and does nothing to a hidden column; `+` on a hidden column shows it at 3 cells, if Name keeps at least 20 cells, and otherwise does nothing; Space hides or shows it; `s` chooses it to sort by, cycling it through the sort exactly as its digit key or a click on its heading does (spec 0011), even while it's hidden; `r` restores every column to its default width and shows every hidden column; and Esc, Enter, or `c` ends column mode.
- [x] Given column mode, then the cursor, scrolling, quitting, and other keys that don't conflict with column mode's keys still work.

Mouse hide and show:

- [x] Given a column being dragged narrower, when the pointer reaches the column's right edge (past where the column stopped at 3 cells), then the column is hidden at once, as with Space in column mode. Dragging back left in the same drag shows it again at 3 cells and resizes it as before.
- [x] Given a column the user has hidden, then its place is marked by a doubled border (`║`) instead of the usual `│`, on the header row and every entry row, so it forms one unbroken line. A hidden column after the last shown column is marked by a doubled border after that column. Several hidden columns next to each other share one doubled border. Columns hidden only for lack of space (see below) aren't marked.
- [x] Given a doubled border before a shown column, on any row where it's drawn, then the doubled line and the cell to its right resize that column like any border, and the cell to its left reveals: when it is dragged left, the first hidden column the border marks is shown at 3 cells and widens as the drag continues, exactly as a resize; any other hidden columns it marked stay hidden, still marked by a doubled border after it. A doubled border after the last column reveals from any of its cells, since there's no column after it to resize. A press on a doubled border released without moving does nothing.
- [x] Given a doubled border, on any row where it's drawn, when any of its cells is double-clicked, then the first hidden column it marks is shown at once, at the width it had before it was hidden, as with Space in column mode; any other hidden columns it marked stay hidden, still marked by a doubled border after it. The cursor doesn't move, and moving the pointer afterwards resizes nothing. Two clicks further apart than a double-click (spec 0006) change nothing.

Narrow terminals:

- [x] Given the terminal is too narrow for the shown columns at their current widths with at least 20 cells for Name, then columns are hidden for lack of space in spec 0004's priority order, using their current widths, and return, at those widths, when there's room again. A column hidden for lack of space is still counted as shown by the user.
- [x] Given the terminal is resized, then user-set widths and hidden columns are kept, with no crash or misaligned rows.

Interaction with other features:

- [x] Given a sort by a column that is hidden (by the user or for lack of space), then the sort still applies and keeps its place, as spec 0011 describes for narrow terminals. The sort keys `1` to `5` count only columns currently shown, so hiding a column renumbers the keys after it.
- [x] Given the Name column is scrolled sideways (spec 0006), when columns are resized, hidden, or shown, then the scroll stays within the new bounds.
- [x] Given folders are expanded or collapsed, the listing re-sorts, sizes arrive, or hidden entries are toggled, then column widths and visibility are unchanged.

General:

- [x] Given a tree with 100,000 listed entries, when a column is dragged, resized by key, hidden, or shown, then the change appears with no noticeable delay, and sizes and details keep arriving.
- [x] Given any column change, then nothing is read, counted, or expanded because of it.
- [x] Given `NO_COLOR` is set, then column mode's selected column and hidden placeholders are still readable.
- [x] Given specs 0002 to 0011, then their criteria still hold, except that column widths and which columns are shown can now be changed as described here, and dragging a border (which specs 0006 and 0011 say does nothing when clicked) resizes a column.
- [x] Given any run, then no file or folder is created, modified, or deleted.
- [x] Given this feature, then the README's Usage section says how to resize, hide, and show columns, with the mouse and the keyboard, and how to restore the default layout.

## Out of scope

- Remembering column widths or visibility between runs, or setting them from the command line.
- Resizing Name directly; it always fills what the other columns leave.
- Double-clicking a border to fit a column to its contents.
- Adding columns not in spec 0004 (e.g. accessed time, permissions, item count).
- Different layouts per folder, or per comparison pane (which don't exist yet).
- Reordering columns; it's a separate roadmap item.

## Open questions

None.
