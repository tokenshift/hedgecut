# Hedgecut

Hedgecut (`hedgecut`) is a terminal-base UI for filesystem cleanup, combining tree size calculation (ala Disk Inventory X or WinDirStat) with left-right comparison and reconciliation (ala WinMerge).

## Usage

Hedgecut is in early development: it can browse a folder tree with each entry's details and each folder's total size, but comparison isn't implemented yet; see the [roadmap](docs/ROADMAP.md) for what's planned.

```sh
hedgecut             # list the current folder
hedgecut <folder>    # list that folder
hedgecut --help      # show usage
hedgecut --version   # show the installed version
```

Running `hedgecut` with no arguments lists the immediate contents of the current folder, folders first, with hidden files and folders left out by default. Give it a folder path to list that folder instead; it accepts one path for now. Each entry shows its type (from its extension, e.g. Image or Archive), size, and modification time, plus its creation time when the folder's filesystem records one; on a narrow terminal, the less important columns are hidden. Quit with `q` or `Ctrl+C`.

Press `?`, or click `? help` in the footer, to show every key and mouse action in a help panel beneath the listing, and again to hide it. The panel isn't a separate mode: everything works as usual while it's open, so you can try a key while reading about it, and opening or closing it changes nothing else. It shows column mode's keys while column mode is on. On a terminal too short for both, the panel takes the listing's place until you close it or make the terminal taller.

Move the cursor with the arrow keys, Page Up/Page Down (or Shift+Up/Shift+Down), and Home/End, or click an entry. Folders are marked `▸` when collapsed and `▾` when expanded: press Right or Enter to expand one in place and show what's inside, and Left or Enter to collapse it; Left on any other entry moves to its folder. With the mouse, click a folder's marker or double-click its row. The mouse wheel scrolls the listing. When names are too long for the Name column, scroll it sideways with Shift+Left/Right, the horizontal wheel, or Shift+wheel.

You can move the folder at the top, the root, without restarting. Press `]` to make the selected folder (for a file, the folder containing it) the root, so its contents are the top level. Press Backspace or `[` to go up a folder: the parent becomes the root, with the folder you were in expanded inside it. A `..` row at the top of the listing stands for the parent: press Enter on it or double-click it to go up, too. Click a folder's name in the path on the first line to go straight up to it. Moving the root keeps your sort, columns, and hidden-entry settings, and what's already been read beneath the new root, expanded folders included; what's outside it is let go, and read and counted again if you go back up to it.

Hidden entries are those whose names start with `.`, plus, on Windows, those with the hidden attribute. Press `.` to show or hide them everywhere, or `>` to show or hide them in the selected folder and everything beneath it (for a file, the folder containing it). The footer's `hidden: off`/`hidden: on` indicator shows the setting everywhere: left-click it to do what `.` does, right-click it to do what `>` does. When shown, hidden entries' names are dimmed. A folder whose own setting differs from the setting everywhere is marked `•` after its name when its hidden entries are shown, or `◦` when they're hidden; pressing `.` clears every folder's own setting.

Each folder's Size is the total of everything beneath it, counted in the background as soon as the folder is listed, and the total for the whole folder follows its path on the first line. Within each folder, hidden folders are counted after the visible ones beside them, so the sizes you can see appear sooner. Totals include hidden entries whether or not they're shown; links count as themselves and aren't followed; a file with several hard links counts once; and folders on another filesystem (another drive, a network share, or a system filesystem such as `/proc`) aren't counted into, and show `—`. While counting, a folder shows its total so far followed by a moving indicator, and the footer shows how many items have been counted. The same indicator marks folders being listed and details being read; it keeps moving while work is under way and goes away as soon as the work is done or stopped, so a still screen means nothing is running. A total marked `≥` is a lower bound: some of the folder's contents couldn't be read, or counting was stopped before it finished. Press Esc, or click the footer's counting text, to stop counting, and again to resume where it left off.

Hedgecut reads each folder once, so after you change files on disk, refresh to see the result. Press `r` to refresh the selected folder (for a file, the folder containing it), or `R` to refresh everything: the folder and its expanded folders are listed again, their details reread, and its size counted again, with its parents' totals updated to match. Folders outside it aren't reread, and a collapsed folder inside it is listed again when you next expand it. Your view stays as it was: the cursor, expanded folders, sort, columns, and hidden-entry settings. Until the new values arrive, the old ones stay shown with the moving indicator. Press Esc to stop a refresh, which leaves the old totals shown as lower bounds (`≥`), and again to resume it.

Entries are listed folders first, by name, until you choose a sort. Press a number (`1`–`5`) to sort by that column, counting the columns shown from `1` for Name, or click the column's heading. Choosing a column once sorts by it ascending (`▲` after its heading), again descending (`▼`), and a third time removes it from the sort. Choose more columns to sort by several: each one breaks ties in the ones before it, and its heading shows its place, e.g. `Size ▼1`, `Type ▲2`. Press `0` to remove all sorting and return to the default order. A sort applies within every folder, mixes folders and files, places entries whose value isn't known yet (or can't be) last, and keeps up as sizes and details arrive, without moving the entry under the cursor on screen.

Drag a column's left border, on any row, to resize that column; Name takes up whatever width is left. Drag it all the way to the column's right edge to hide the column. A `║` border marks where hidden columns are: drag it to resize the column after it, drag from just left of it to show the hidden columns again, or double-click it to show the first of them at once. From the keyboard, press `c` for column mode: Left/Right choose a column (hidden ones show as `·`), `+` and `-` widen and narrow it (narrowing past the minimum hides it, and widening a hidden column shows it), Space hides or shows it, `s` sorts by it (as its number key does), `r` restores every column's default width and shows them all, and Esc, Enter, or `c` leaves column mode. Columns you hide stay hidden until you show them; on a narrow terminal, other columns are still hidden as needed to fit.

While Hedgecut is running it receives mouse clicks, so to select text with your terminal's own selection, hold Shift while dragging; some terminals use another key, such as Option in iTerm2.

## License

Hedgecut is released under the [MIT License](LICENSE).
