# 0006. Expand and collapse folders

- **Status:** Done
- **Created:** 2026-12-03

## Problem

The listing ([specs 0002](../0002-list-current-folder/spec.md) to [0005](../0005-prettification/spec.md)) shows only the immediate entries of one folder. To see what's inside a subfolder, users have to quit and run `hedgecut` again on it, losing their place. Cleanup means looking down into subfolders to find what's taking space or is out of date, and comparing trees later needs the same nested view. There is also no cursor, so there's no way to point at an entry to act on it.

## Principles

- **I (never block the user):** a folder's contents are read in the background when it's expanded. The UI keeps responding (cursor, scrolling, other folders, quit) while it loads, the folder shows that it's loading, and collapsing it or quitting abandons the read.
- **II (cheapest work first):** only folders the user expands are read, one level at a time, with the same per-entry details as spec 0004. Nothing is read ahead, recursed into, or sized.
- **III (standalone and portable):** works the same on Windows, macOS, and Linux.
- **IV (explicit, previewed changes):** read-only; expanding and collapsing change only the view.
- **Terminal UI rules (constitution):** every action is on the keyboard, with its keys shown on screen, and also works with the mouse (clicking and the wheel); the cursor and folder state are visible without color; the tree adapts to resizing and narrow terminals.

## User stories

1. As a user, I want to move a cursor through the listing with the keyboard or the mouse, so I can point at an entry.
2. As a user, I want to expand a folder in place to see its files and folders beneath it, indented, and collapse it again, so I can look into subfolders without losing my place.
3. As a user, I want to see at a glance which folders are expanded, collapsed, or still loading, without relying on color.
4. As a user, I want a large or slow folder to load without freezing the rest of the UI, and to be able to collapse it before it finishes.
5. As a user, I want a folder I can't read to show why, without breaking the rest of the tree.

## Acceptance criteria

Cursor:

- [x] Given the listing has loaded, then a cursor is on the first entry, shown by reverse video across the whole row (still visible with `NO_COLOR`).
- [x] Given the cursor, when Up/Down is pressed, then it moves one row; Page Up/Page Down, or Shift+Up/Shift+Down on keyboards without them, move it one screen; Home/End move it to the first/last row. It stops at the first and last rows, and the view scrolls only as needed to keep it visible.
- [x] Given the terminal is resized, then the cursor stays on the same entry and stays visible.

Expanding and collapsing:

- [x] Given folders in the listing, then each folder's name is preceded by `▸` when collapsed and `▾` when expanded. Files and links get no marker but are indented to line up with folder names at the same level.
- [x] Given the cursor on a collapsed folder, when Right or Enter is pressed, then the folder expands: its immediate entries appear directly beneath it, indented one level (2 cells) further, with the same details, sorting, hidden-entry rules, link handling, and name escaping as specs 0002 and 0004.
- [x] Given the cursor on an expanded folder, when Left or Enter is pressed, then it collapses: everything beneath it is hidden and the cursor stays on it.
- [x] Given the cursor on a file, link, or collapsed folder that is not at the top level, when Left is pressed, then the cursor moves to the folder containing it. Given a top-level entry, then Left does nothing.
- [x] Given the cursor on an expanded folder, when Right is pressed, then the cursor moves to its first entry, if it has one.
- [x] Given a symbolic link (or Windows junction) to a folder, then it is not expandable and has no marker, consistent with spec 0002 not following links.
- [x] Given a collapsed folder containing expanded subfolders, when it is expanded again, then those subfolders are still expanded, and the contents shown are those read the first time; folders are not re-read.
- [x] Given expanded folders at several depths, then each level is indented 2 cells more than its parent, and every column other than Name stays aligned with the header.
- [x] Given the folder at the top of the view (the root path), then it is always expanded and cannot be collapsed.

Mouse:

- [x] Given the UI is running, when an entry row is clicked with the left button, then the cursor moves to that entry.
- [x] Given a folder, when its `▸`/`▾` marker is clicked, or its row is double-clicked (a second left click on the same row within 400 ms of the first), then it expands or collapses exactly as with the keyboard, and the cursor moves to it. A single click elsewhere on the row only moves the cursor, and a third click doesn't toggle again.
- [x] Given the mouse wheel is turned over the listing, then the view scrolls three rows per notch, stopping at the first and last rows, and the cursor moves only as needed to stay visible.
- [x] Given a click on the folder path, header, borders, footer, or a loading, empty, or error row, or past the last row, then nothing happens.
- [x] Given every mouse action above, then the same result is reachable from the keyboard.
- [x] Given the README, then it says that clicking and the wheel work, and how to select text with the terminal's own selection while the mouse is in use (e.g. holding Shift or Option while dragging).

Loading and errors:

- [x] Given a folder is expanded for the first time, then a `Loading…` row appears beneath it at once; the cursor, scrolling, expanding other folders, and quit keep working while it loads.
- [x] Given a folder whose contents are loading, when it is collapsed, then the read is abandoned, and expanding it again starts a new read.
- [x] Given several folders loading at once, then each shows its own contents when ready, in its own place, regardless of the order they finish.
- [x] Given an expanded folder that is empty or contains only hidden entries, then a `(nothing to show)` row appears beneath it.
- [x] Given a folder that can't be read when expanded (e.g. permission denied, or deleted since it was listed), then a row beneath it shows the reason, the rest of the tree is unaffected, and this is not a startup error.
- [x] Given rows that are loading, empty, or show an error, then they are indented as entries at that level would be, and the cursor can't rest on them.
- [x] Given entries are added or removed beneath the cursor's position by an expand, collapse, or a load finishing, then the cursor stays on the same entry.

Layout:

- [x] Given a deep entry whose name doesn't fit in the Name column after its indentation, then it is truncated with `…` as in spec 0004, keeping the marker and indentation; indentation always grows 2 cells per level.
- [x] Given any row's indented name is wider than the Name column, when Shift+Right is pressed, or the mouse's horizontal wheel or Shift+wheel is turned over the listing, then the whole Name column, on every row, scrolls sideways together; Shift+Left (or the opposite wheel direction) scrolls back. The other columns don't move, and the scroll stops at the left edge and once the widest indented name is fully visible.
- [x] Given the Name column is scrolled sideways, then its header shows that it is (e.g. `‹ Name`), without relying on color; scrolled back to the left edge, the indicator disappears.
- [x] Given the Name column is scrolled sideways, when the terminal is resized or folders are expanded or collapsed, then the scroll stays within the new bounds.
- [x] Given the column-hiding rules of specs 0004 and 0005, then they still hold, with Name's 20-cell minimum including indentation and markers.
- [x] Given the key help at the bottom, then it shows the keys to move the cursor, expand and collapse, and scroll the Name column sideways, as well as quit.
- [x] Given all criteria of specs 0002 to 0005, except those this spec replaces, then they still hold. This replaces spec 0002's scroll keys moving the view directly: they now move the cursor.
- [x] Given any run, then no file or folder is created, modified, or deleted, and no folder is read unless the user expanded it.
- [x] Given this feature, then the README's Usage section says folders can be expanded and collapsed and names the keys.

## Out of scope

- Expanding or collapsing all folders, or a whole subtree, at once.
- Other mouse actions: right-click menus, hover effects, dragging (including resizing columns, which belongs to the movable-columns roadmap item), and clicking column headings.
- Refreshing a folder's contents after they were read, or watching for changes.
- Changing the root after startup (moving up to the parent folder, or making a subfolder the root).
- Folder sizes and sorting by column.
- Any action on the entry under the cursor other than expanding and collapsing.
- Expansion across multiple comparison panes.

## Open questions

None.
