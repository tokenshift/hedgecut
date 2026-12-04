# Hedgecut

Hedgecut (`hedgecut`) is a terminal-base UI for filesystem cleanup, combining tree size calculation (ala Disk Inventory X or WinDirStat) with left-right comparison and reconciliation (ala WinMerge).

## Usage

Hedgecut is in early development: it can browse a folder tree with each entry's details, but folder sizes and comparison aren't implemented yet; see the [roadmap](docs/ROADMAP.md) for what's planned.

```sh
hedgecut             # list the current folder
hedgecut <folder>    # list that folder
hedgecut --help      # show usage
hedgecut --version   # show the installed version
```

Running `hedgecut` with no arguments lists the immediate contents of the current folder, folders first, with hidden files and folders left out by default. Give it a folder path to list that folder instead; it accepts one path for now. Each entry shows its type (from its extension, e.g. Image or Archive), size, and modification time, plus its creation time when the folder's filesystem records one; on a narrow terminal, the less important columns are hidden. Quit with `q` or `Ctrl+C`.

Move the cursor with the arrow keys, Page Up/Page Down, and Home/End, or click an entry. Folders are marked `▸` when collapsed and `▾` when expanded: press Right or Enter to expand one in place and show what's inside, and Left or Enter to collapse it; Left on any other entry moves to its folder. With the mouse, click a folder's marker or double-click its row. The mouse wheel scrolls the listing. When names are too long for the Name column, scroll it sideways with Shift+Left/Right, the horizontal wheel, or Shift+wheel.

Hidden entries are those whose names start with `.`, plus, on Windows, those with the hidden attribute. Press `.` to show or hide them everywhere, or `>` to show or hide them in the selected folder and everything beneath it (for a file, the folder containing it). The footer's `hidden: off`/`hidden: on` indicator shows the setting everywhere: left-click it to do what `.` does, right-click it to do what `>` does. When shown, hidden entries' names are dimmed. A folder whose own setting differs from the setting everywhere is marked `•` after its name when its hidden entries are shown, or `◦` when they're hidden; pressing `.` clears every folder's own setting.

While Hedgecut is running it receives mouse clicks, so to select text with your terminal's own selection, hold Shift while dragging; some terminals use another key, such as Option in iTerm2.
