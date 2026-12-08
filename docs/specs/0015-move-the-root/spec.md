# 0015. Move the root

- **Status:** Done
- **Created:** 2026-12-08

## Problem

The folder at the top of the listing, the root, is fixed for the whole run: it's the folder given on the command line, or the current folder ([specs 0002](../0002-list-current-folder/spec.md), [0003](../0003-open-a-folder-given-on-the-command-line/spec.md)), and changing it is out of scope in [spec 0006](../0006-expand-and-collapse-folders/spec.md). Two common moves in cleanup need it:

- **Focusing in.** After finding where the space goes, users want to work inside one deep folder without the indentation, the Name column's sideways scrolling, and the unrelated rows of everything around it.
- **Looking out.** After starting in the wrong place, or finishing with one folder, users want to see its parent and siblings.

Today both mean quitting and running `hedgecut` again, which loses the expanded folders, cursor, sort, columns, and hidden-entry settings, and recounts sizes that were already counted. On a large tree that recount can take minutes.

## Principles

- **I (never block the user):** moving the root is immediate; anything newly listed or counted loads in the background with the usual progress indicators, the UI keeps responding, and the work can be stopped with Esc.
- **II (cheapest work first):** what's already been read beneath the new root is reused, not reread: focusing in reads nothing new unless the folder was never listed, and looking out lists only the parent and counts only its other entries. Work outside the new root is stopped, since nothing will show it.
- **III (standalone and portable):** works the same on Windows, macOS, and Linux, including at the top of each platform's paths (`/`, a drive such as `C:\`, a network share).
- **IV (explicit, previewed changes):** read-only; moving the root changes only the view.
- **Terminal UI rules (constitution):** both moves are on the keyboard and listed in the help panel; a `..` row at the top of the listing makes moving up discoverable on screen and reachable by the same keys and clicks that open a folder; the path on the first line, which names the folders above the root, is a natural mouse target for moving up several levels; the result is readable without color.

## User stories

1. As a user, I want to make the folder I'm looking at the root, so I can work inside it without the rest of the tree around it.
2. As a user, I want to move the root up to its parent, so I can see the folders beside it without restarting.
3. As a user, I want my view settings (sort, columns, hidden-entry settings, help panel) kept when the root moves.

## Acceptance criteria

Focusing in:

- [x] Given the cursor on a folder, when `]` is pressed, then that folder becomes the root: the first line shows its path and total, and the listing shows its contents as their own top level, unindented.
- [x] Given the cursor on a file or link, when the same key is pressed, then it applies to the folder containing it, as `>` and `r` do ([specs 0007](../0007-show-and-hide-hidden-entries/spec.md), [0014](../0014-refresh/spec.md)); for a top-level entry, whose folder is already the root, nothing happens.
- [x] Given a symbolic link (or Windows junction) to a folder, then it can't become the root, consistent with links not being followed (spec 0006); `]` applies to the folder containing it.
- [x] Given the new root was already listed, then nothing beneath it is reread: its contents, details, and sizes (finished or still counting) are shown as they were, and its expanded folders and their per-folder hidden-entry settings are kept.
- [x] Given the new root was never listed (a collapsed folder never expanded), then it's listed as when expanded (spec 0006), with a `Loading…` row until its contents arrive.
- [x] Given focusing in, then the cursor stays on the entry it was on if that entry is beneath the new root; otherwise (the cursor was on the new root itself) it moves to the new root's first entry.
- [x] Given focusing in, then everything outside the new root is discarded: listing, reading details, and counting outside it stop at once, and moving back up later lists and counts the parent afresh, as on a fresh run.

Looking out:

- [x] Given any root other than the top of its filesystem's paths, when Backspace or `[` is pressed, then its parent becomes the root: it's listed, its entries' details read, and its other folders counted as on a fresh run, with the moving progress indicator while they load (spec 0009). The old root appears as an expanded folder in its sorted place among the parent's entries, with its contents, sizes, and state unchanged and nothing beneath it reread or recounted.
- [x] Given looking out, then the parent's total includes the old root's total without recounting it, and hard links are counted once in every total, as on a fresh run (spec 0008).
- [x] Given the root is shown on the first line as the path the user gave (spec 0003), then its parent is that path with the last component removed (e.g. from `~/link/sub` to `~/link`), not the parent of the folder a link points to.
- [x] Given the root is `/`, a drive root such as `C:\`, or a network share's root, when Backspace or `[` is pressed, then nothing happens.
- [x] Given the parent can't be read (e.g. permission denied), when the root moves up, then the parent still becomes the root: a row beneath `..` shows the reason, as when expanding fails (spec 0006), followed by the old root as its only entry, unchanged; the parent's total is the old root's total shown as a lower bound (`≥`), as spec 0008 counts an unreadable folder. Moving further up, or refreshing once the parent is readable, works as usual.
- [x] Given the root has been moved up, then the cursor stays on the entry it was on, at the same place on screen where possible; if it was on no entry (the old root was empty), it moves to the old root.
- [x] Given the folder that stops being the root when the root moves up, then it stays expanded.

The `..` row:

- [x] Given any root other than the top of its filesystem's paths, then the listing's first row is `..`, standing for the root's parent, above every entry whatever the sort; at `/`, a drive root, or a network share's root, there's no `..` row.
- [x] Given the `..` row, then its Name is `..` at the top level's indentation with no marker, and its other columns are blank.
- [x] Given the cursor on `..`, when Enter is pressed, or when `..` is double-clicked, then the root moves up as with Backspace or `[`.
- [x] Given the cursor on `..`, then Right, Left, `]`, `>`, and `r` do nothing.
- [x] Given the `..` row, then neither hidden-entry toggle hides it, its name isn't dimmed, and it isn't counted as an entry for `(nothing to show)`: an empty root shows `..` and the `(nothing to show)` row beneath it.
- [x] Given the UI starts or the root moves, then the cursor starts as the other criteria say, on a real entry, not on `..`; Up from the first entry, Home, Page Up, the wheel, and a click reach `..` like any row.

Mouse:

- [x] Given the path on the first line, when one of its folder names (one of the root's ancestors) is clicked, then that folder becomes the root, as pressing Backspace enough times would, with only the folders between it and the old root expanded.
- [x] Given a click on the root's own name on the first line, or on its total, then nothing happens.

View settings:

- [x] Given the current sort, column widths, hidden columns, show-hidden-everywhere setting, and help panel state, then moving the root leaves them unchanged. The Name column's sideways scroll stays within its new bounds (spec 0006).
- [x] Given the root was given on the command line as a hidden folder, then it stays listed as in spec 0003 while it's the root; once it's beneath a new root, it follows the hidden-entry settings like any other folder. Given the cursor was on it, then it moves to the nearest visible entry, as when hidden entries are hidden (spec 0007).

While work is under way:

- [x] Given folders beneath the new root are being listed or counted, when the root moves, then that work continues and its results appear when they arrive.
- [x] Given counting was stopped with Esc, when the root moves up, then only the parent's other folders are counted; the stopped count beneath the old root stays stopped. Esc then stops and resumes all counting as in spec 0014.
- [x] Given the root is moving, then the cursor, scrolling, expanding and collapsing, hidden-entry toggles, sorting, column changes, refresh, help, and quit keep working with no noticeable delay, and moving the root again works at once, cancelling any work the new move discards without waiting for it.
- [x] Given `r` or `R` after the root has moved, then they act as in spec 0014, with `R` refreshing everything beneath the current root.

General:

- [x] Given column mode is on, then the root-moving keys do nothing.
- [x] Given a tree with 100,000 listed entries, when the root moves to a folder already listed, or up to a parent, then the new view appears with no noticeable delay (the parent's own entries may still be loading).
- [x] Given a run that moves the root in and out repeatedly, then memory use reflects only what's beneath the current root, not every folder visited.
- [x] Given any move, then no file or folder is created, modified, or deleted, and no file's contents or access time are read or changed.
- [x] Given specs 0002 to 0014, then their criteria still hold, except that this replaces their "changing the root after startup is out of scope" items, and spec 0006's top-level entries being those of the folder given at startup.
- [x] Given this feature, then the help panel lists `]`, Backspace and `[`, Enter and double-click on `..`, and the path click, and the README's Usage section describes moving the root in and up, the `..` row, and what's kept.

## Out of scope

- Focusing the view on a folder while keeping the wider tree loaded and counted (a "zoom"), so moving back out is instant; see the [roadmap](../../ROADMAP.md).
- Going back and forward through a history of roots, or returning straight to the starting root (the path on the first line covers moving up to it).
- Typing a path to move the root to.
- Moving the root to a folder outside the current root's ancestors and descendants in one step.
- Following a link to a folder to make its target the root.
- Moving the root in more than one pane; comparison isn't specced yet.

## Open questions

None.
