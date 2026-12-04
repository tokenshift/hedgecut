# 0008. Folder sizes

- **Status:** Done
- **Created:** 2026-12-04

## Problem

The Size column is blank for folders ([spec 0004](../0004-show-file-details-in-columns/spec.md)), so users can see a file is large but not which folders hold the space, which is the first question in any cleanup. Tree size calculation is half of what Hedgecut is for (constitution, Purpose), and today users have to leave it for `du`, Disk Inventory X, or WinDirStat to find out. A folder's size has to count everything beneath it, including hidden entries the user has chosen not to display ([spec 0007](../0007-show-and-hide-hidden-entries/spec.md)): caches and tool state are often what takes the space, and a total that changed with a view setting would mislead.

## Principles

- **I (never block the user):** sizes are computed in the background; the UI keeps responding (cursor, expanding, toggles, quit) while they are, shows which folders are still being counted, and the work can be stopped.
- **II (cheapest work first):** the listing appears exactly as fast as before; sizes never delay it. Counting starts on its own once the root is listed, since tree size is Hedgecut's core purpose and crawling the tree is its default work; it runs in the background and can be stopped.
- **III (standalone and portable):** sizes are computed the same way on Windows, macOS, and Linux, with no external tool (such as `du`).
- **IV (explicit, previewed changes):** read-only; computing sizes reads metadata only: no file's contents are read and no access times change, and no file is opened.
- **Terminal UI rules (constitution):** progress and partial results are visible without color; stopping is on a key shown in the key help, and reachable with the mouse.

## User stories

1. As a user, I want each folder's Size to show the total of everything beneath it, so I can see where the space goes.
2. As a user, I want the total to include hidden files and folders whether or not they're displayed, so hiding them doesn't make a folder look smaller than it is.
3. As a user, I want to keep browsing while sizes are counted, and to see which ones are still counting, so a large tree doesn't hold me up or mislead me.
4. As a user, I want to know when a size is incomplete (a folder I can't read, or counting I stopped), so I don't trust a number that's too low.
5. As a user, I want the total size of the whole folder I opened, so I know what I'm looking at overall.

## Acceptance criteria

What a size counts:

- [x] Given a folder, then its size is the sum of the sizes (length in bytes, as in spec 0004) of every file and link beneath it, at any depth, including hidden ones, whether or not hidden entries are displayed and whether or not its subfolders are expanded. Folders' own metadata doesn't count.
- [x] Given a symbolic link (or Windows junction) beneath a folder, then its own size counts and it is not followed, consistent with spec 0002.
- [x] Given a file with several hard links beneath the root, it counts once, toward the folder where it's first met, as `du` does, so totals don't overstate space (e.g. package stores and backups). Which folder that is may depend on counting order.
- [x] Given a folder that is a mount point for another filesystem (another volume, a network share, or a system filesystem such as `/proc`), then it is not counted into, and its size is shown as unknown (`—`); its parent's total leaves it out. This keeps a size of `/` from counting every mounted drive.
- [x] Given the toggle for hidden entries (spec 0007) changes, then no size changes.

Showing sizes:

- [x] Given a folder whose size is known, then its Size cell shows it in the same units and alignment as files (spec 0004).
- [x] Given the UI starts, then counting starts on its own once the root is listed, with no key needed.
- [x] Given the root folder, then its total size follows the path on the first line (e.g. `/home/me/project — 12 GiB`), with the same progress and incompleteness markings as a folder's Size cell.
- [x] Given a folder whose size is still being counted, its Size cell shows a running total that grows as counting proceeds, followed by `…` to mark it unfinished (e.g. `340 MiB…`), readable without color; `…` alone until anything beneath it has been counted.
- [x] Given a folder some of whose contents couldn't be read (e.g. permission denied, or removed while counting), then its size, and every ancestor's, is shown as a lower bound, prefixed `≥` (e.g. `≥340 MiB`), once counting is done; this is not an error and doesn't stop counting elsewhere.
- [x] Given a folder's size changes, then its row updates in place without moving the cursor or the view.
- [x] Given folders expanded at any depth, then their subfolders' sizes are shown as soon as they're known, without counting them again.

Progress and stopping:

- [x] Given sizes are being counted, then the footer shows that counting is under way and how much has been counted so far (e.g. `counting: 12,345 items`), readable without color, and the key to stop. Once counting finishes, the progress text goes away.
- [x] Given sizes are being counted, then the cursor, scrolling, expanding and collapsing, both hidden-entry toggles, sideways scrolling, and quit all keep working with no noticeable delay.
- [x] Given sizes are being counted, when Esc is pressed, or the footer's progress text is clicked, then counting stops promptly; sizes already complete stay, and the rest are shown as lower bounds (`≥`), or `—` where nothing was counted. The footer shows that counting is stopped (e.g. `counting stopped`) and the key to resume.
- [x] Given counting is stopped, when Esc is pressed again, or the footer's stopped text is clicked, then counting resumes where it left off: completed sizes are kept and not counted again, unfinished folders go back to running totals, and finishing clears the `≥` markings that stopping caused.
- [x] Given counting is under way, when the user quits, then counting stops and the program exits without waiting for it.
- [x] Given a folder's size has been counted, then expanding it, collapsing it, or toggling hidden entries never counts it again during the run.

General:

- [x] Given a large tree (e.g. 1,000,000 files), then the listing appears and responds as quickly as without this feature, and counting uses bounded memory: it doesn't keep an entry per file, only per file with more than one hard link. On Windows, where a listing reports each file's ID but not its link count, it keeps one file ID per file counted (about 50 MB per million files), the price of finding hard links without opening every file.
- [x] Given specs 0002 to 0007, then their criteria still hold, except that this replaces spec 0004's "Size is blank" for folders.
- [x] Given any run, then no file or folder is created, modified, or deleted, and no file's contents or access time are read or changed.
- [x] Given this feature, then the README's Usage section describes folder sizes, what they count (hidden entries included, links not followed, other filesystems left out), the `≥` and `—` markings, and how to stop counting.

## Out of scope

- Size on disk (allocated space, which differs from length for sparse, compressed, or cloud-placeholder files), as in spec 0004.
- Sorting by size; that's the roadmap's sorting item.
- Refreshing sizes after files change on disk, or watching for changes.
- Counting into other filesystems on request.
- Charts, treemaps, or percentages of the parent.
- File counts per folder.

## Open questions

None.
