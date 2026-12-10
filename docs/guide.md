# Using Hedgecut

This guide explains what Hedgecut shows and how it behaves. For keys and mouse actions, press `?` while Hedgecut is running; for command-line options, run `hedgecut --help`.

## The screen

The first line shows the path of the folder at the top of the listing (the root) and its total size. Click a folder's name in the path to go up to it.

Below it, each entry shows its name, type (from its extension, e.g. Image or Archive), size, modification time, and creation time when the filesystem records one. Folders are listed first, by name, until you choose a sort. On a narrow terminal, the less important columns are hidden to fit.

The footer shows whether hidden entries are shown, how many items have been counted while counting runs, and the help toggle.

## Symbols

| Symbol | Meaning |
|--------|---------|
| `▸` / `▾` | A collapsed / expanded folder. |
| `..` | The root's parent: open it to go up a folder. |
| moving indicator | Work under way: listing a folder, reading details, or counting sizes. A still screen means nothing is running. |
| `≥` | A size that's a lower bound: some contents couldn't be read, or counting was stopped before it finished. |
| `—` | A folder on another filesystem, which isn't counted. |
| dimmed name | A hidden entry. |
| `•` / `◦` | After a folder's name: its own hidden-entry setting differs from the setting everywhere, and its hidden entries are shown / hidden. |
| `▲` / `▼` | After a column heading: sorted ascending / descending. With several sorted columns, a number shows each one's place, e.g. `Size ▼1`. |
| `║` | Where hidden columns are. In column mode, hidden columns show as `·`. |

## Folder sizes

Each folder's size is the total of everything beneath it, counted in the background as soon as the folder is listed. Totals include hidden entries whether or not they're shown. Links count as themselves and aren't followed, a file with several hard links counts once, and folders on another filesystem (another drive, a network share, or a system filesystem such as `/proc`) aren't counted into. Within each folder, hidden folders are counted after visible ones, so the sizes you can see appear sooner.

While a folder is being counted, it shows its total so far. You can stop counting and resume it later from where it left off; totals left unfinished are marked `≥`.

## Hidden entries

Hidden entries are those whose names start with `.`, plus, on Windows, those with the hidden attribute. They're left out by default. You can show or hide them everywhere, or in one folder and everything beneath it; showing or hiding them everywhere clears every folder's own setting.

## Sorting

You can sort by several columns: each one breaks ties in the ones before it. A sort applies within every folder and mixes folders and files. Entries whose value isn't known yet, or can't be, go last. The sort keeps up as sizes and details arrive, without moving the entry under the cursor on screen.

## Columns

Drag a column's left border to resize it; Name takes whatever width is left. Dragging it all the way closed hides the column. Columns you hide stay hidden until you show them again; on a narrow terminal, other columns are still hidden as needed to fit.

## Moving the root

You can make any folder the root, or go up to the root's parent, without restarting. Moving the root keeps your sort, columns, and hidden-entry settings, and everything already read beneath the new root, including expanded folders. Anything outside the new root is let go, and read and counted again if you go back up to it.

## Refreshing

Hedgecut reads each folder once, so after you change files on disk, refresh to see the result. Refreshing a folder lists it and its expanded folders again, rereads their details, and counts its size again, updating its parents' totals to match. Folders outside it aren't reread, and a collapsed folder inside it is listed again the next time you expand it. Your view stays as it was, and the old values stay shown until the new ones arrive. Stopping a refresh leaves the old totals marked `≥`.

## Selecting text

Hedgecut receives mouse clicks while it's running. To select text with your terminal's own selection, hold Shift while dragging; some terminals use another key, such as Option in iTerm2.
