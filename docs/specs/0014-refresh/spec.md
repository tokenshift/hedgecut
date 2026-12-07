# 0014. Refresh

- **Status:** Done
- **Created:** 2026-12-07

## Problem

Hedgecut reads each folder once and never again during a run: listings, details, and folder sizes are all out of scope for updating once read (specs [0002](../0002-list-current-folder/spec.md), [0004](../0004-show-file-details-in-columns/spec.md), [0006](../0006-expand-and-collapse-folders/spec.md), [0008](../0008-folder-sizes/spec.md)). Cleanup is a loop: find what takes the space, delete or move it (today in another terminal or file manager), then check the result. Users can't do the last step without quitting and restarting, which throws away their expanded folders, cursor, sort, columns, and hidden-entry settings, and recounts the whole tree when only one folder changed. On a large tree that recount can take minutes.

## Principles

- **I (never block the user):** refreshing runs in the background like the first read; the UI keeps responding while it runs, shows what's being refreshed, and the work can be stopped. Refreshing again, or refreshing something else, cancels what it replaces without waiting for it.
- **II (cheapest work first):** the user chooses the scope: one folder, or everything. Refreshing a folder rereads only that folder and what's beneath it.
- **III (standalone and portable):** works the same on Windows, macOS, and Linux.
- **IV (explicit, previewed changes):** read-only, like the first read. Refreshing happens only when the user asks; nothing is reread on its own.
- **Terminal UI rules (constitution):** both refresh keys are listed in the help panel; progress is readable without color; the view (cursor, expansion, sort, columns, hidden-entry settings) is kept.

## User stories

1. As a user who just deleted or moved files outside Hedgecut, I want to refresh the folder I changed, so I can see its new contents and size, and its parents' new totals, without recounting everything.
2. As a user, I want to refresh the whole tree, so I can see the current state after changes I didn't track.
3. As a user, I want my view kept as it was (cursor, expanded folders, sort, columns, hidden-entry settings), so refreshing doesn't cost me my place.
4. As a user, I want to keep working while a refresh runs, and stop it if it takes too long.

## Acceptance criteria

Scope:

- [x] Given the cursor on a folder, when `r` is pressed, then that folder and everything beneath it are refreshed: its contents, and those of every expanded folder beneath it, are listed again, their details are read again, and its size and every subfolder's size are counted again. Nothing outside it is reread.
- [x] Given the cursor on a file or link, when `r` is pressed, then it applies to the folder containing it (the root, for a top-level entry), as `>` does ([spec 0007](../0007-show-and-hide-hidden-entries/spec.md)).
- [x] Given any cursor position, when `R` (Shift+`r`) is pressed, then everything is refreshed, as `r` on the root would.
- [x] Given column mode is on, then `r` keeps its column-mode meaning (restore defaults, [spec 0012](../0012-movable-columns/spec.md)) and `R` does nothing.

Result:

- [x] Given files were added, removed, renamed, resized, or modified on disk in a folder, when it's refreshed and the refresh finishes, then its listing, details, and sizes, its ancestors' sizes, and the root's total match what a fresh run of `hedgecut` would show with the same view settings.
- [x] Given a refreshed folder's size changes, then every ancestor's size and the root's total change by the same amount, without the ancestors being recounted.
- [x] Given a refresh finishes, then entries that no longer exist are gone, new entries appear in their sorted place, collapsed, and entries that still exist keep their state: expanded folders stay expanded (and are themselves relisted), and each folder's own hidden-entry setting is kept.
- [x] Given the current sort, column widths, hidden columns, and help panel state, then a refresh leaves them unchanged.
- [x] Given the entry under the cursor still exists after a refresh, then the cursor stays on it, at the same place on screen where possible. If it no longer exists, the cursor moves to the entry that took its place in the list, or the one before it if none did, or its folder if the folder is now empty.
- [x] Given a refreshed folder that no longer exists or can't be read, then it shows the reason in a row beneath it, as when expanding fails ([spec 0006](../0006-expand-and-collapse-folders/spec.md)). One that no longer exists counts as empty (`0 B`), and its ancestors' sizes drop by its old size without becoming lower bounds, as on a fresh run; one that can't be read is counted as spec 0008 counts an unreadable folder (`≥0 B`, and its ancestors become lower bounds). If it's the root, the listing shows the reason in place of the entries; the UI keeps running, and a later refresh that succeeds restores the listing.
- [x] Given a file with several hard links, inside and outside the refreshed folder, then after the refresh it is still counted once in every total, as on a fresh run.
- [x] Given a collapsed folder beneath the refreshed one, then it isn't relisted until expanded, but its size is counted again.

While refreshing:

- [x] Given a refresh is under way, then entries and sizes from before it stay shown until their new values arrive, and each folder still being relisted or recounted shows the moving progress indicator ([spec 0009](../0009-animated-progress-indicators/spec.md)), readable without color. No size drops to a partial running total and grows back.
- [x] Given a refresh is under way, then the footer shows that counting is under way and how much has been counted, as in [spec 0008](../0008-folder-sizes/spec.md).
- [x] Given a refresh is under way, then the cursor, scrolling, expanding and collapsing, both hidden-entry toggles, sorting, column changes, help, and quit all keep working with no noticeable delay.
- [x] Given a refresh is under way, when Esc is pressed or the footer's counting text is clicked, then it stops promptly, as counting does in spec 0008: values already refreshed stay, folders whose new count didn't finish show their previous size as a lower bound (`≥`), and pressing Esc again resumes the refresh where it left off.
- [x] Given counting is stopped (by Esc), when `r` is pressed, then only the refreshed folder is counted; the rest of the stopped count stays stopped. The footer shows the refresh's progress while it runs, then `counting stopped` again once it finishes; Esc stops the refresh as above, and resumes all stopped counting. When `R` is pressed, everything is counted afresh.
- [x] Given a refresh is under way, when `r` is pressed on the same folder, a folder inside it, or a folder containing it, or `R` is pressed, then the work it replaces is cancelled without waiting for it and the new refresh starts at once; the result is as if only the new refresh had been asked for.
- [x] Given a refresh is under way, when `r` is pressed on a folder outside it, then both run, and each finishes as it would alone.
- [x] Given the initial count is still under way, when `r` or `R` is pressed, then the refreshed folder's counting starts again from its current contents and the rest of the initial count carries on; nothing is counted twice into any total.
- [x] Given a refresh is under way, when the user quits, then the program exits without waiting for it.

General:

- [x] Given a tree with 100,000 listed entries, when one folder of 10 entries is refreshed, then only that folder is reread, and its new values appear with no noticeable delay.
- [x] Given any refresh, then no file or folder is created, modified, or deleted, and no file's contents or access time are read or changed.
- [x] Given specs 0002 to 0013, then their criteria still hold, except that this replaces their "refreshing is out of scope" items.
- [x] Given this feature, then the help panel lists `r` (refresh folder) and `R` (refresh everything), and the README's Usage section describes both, what's kept, and that refreshing is stopped with Esc.

## Out of scope

- Refreshing on its own: watching for changes, or refreshing on a timer or when the terminal regains focus.
- A mouse action for refreshing; both keys are listed in the help panel, and no on-screen element is a natural target for it.
- Refreshing a single file's details without its folder.
- Refreshing comparisons; comparison isn't specced yet.
- Showing what changed since the last read (e.g. highlighting new or shrunken entries).

## Open questions

None.
