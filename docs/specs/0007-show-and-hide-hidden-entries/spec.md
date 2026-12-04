# 0007. Show and hide hidden entries

- **Status:** Done
- **Created:** 2026-12-04

## Problem

Hidden entries (names starting with `.`, or marked hidden by the OS) are always left out of the listing ([spec 0002](../0002-list-current-folder/spec.md)). Hidden entries are often exactly what cleanup is about: caches (`.cache`, `.npm`, `.gradle`), tool state (`.git`, `.venv`, `node_modules/.cache`), and leftovers (`.DS_Store`, `.Trash`). Today users can't see them at all in Hedgecut. Spec 0002 deliberately made hiding a default to be changed later, and the constitution requires view preferences like this to be quick to change from within the running UI, not from the command line.

## Principles

- **I (never block the user):** toggling takes effect at once; the UI never waits on disk to show or hide entries.
- **II (cheapest work first):** toggling doesn't re-read folders that have already been read, and doesn't read any folder the user hasn't expanded.
- **III (standalone and portable):** what counts as hidden is the same as spec 0002 on each platform; the toggle works the same on Windows, macOS, and Linux.
- **IV (explicit, previewed changes):** read-only; toggling changes only the view.
- **Terminal UI rules (constitution):** the toggle is a key shown in the key help, and also reachable with the mouse; whether hidden entries are shown is visible on screen without relying on color; no command-line option (view preferences are changed interactively).

## User stories

1. As a user, I want to press one key to show hidden files and folders everywhere, and again to hide them, so I can find space used by caches and tool state.
2. As a user, I want to show or hide hidden entries in just the selected folder, so I can look inside one project's `.git` or `.cache` without cluttering the rest of the tree.
3. As a user, I want to see at a glance whether hidden entries are currently shown, so I don't mistake a filtered view for the whole folder.
4. As a user, I want to tell hidden entries apart from the others when they're shown, so I know which ones are normally out of sight.
5. As a user, I want the tree to stay as I left it (expanded folders, cursor) when I toggle either way, so I don't lose my place.

## Acceptance criteria

Toggling everywhere:

- [x] Given the UI starts, then hidden entries are not shown, as in spec 0002.
- [x] Given hidden entries are not shown, when `.` is pressed, then hidden entries appear in every listed folder (the root and every folder that has been expanded), in their sorted place among the others, with their details, as in specs 0002 and 0004.
- [x] Given hidden entries are shown, when `.` is pressed, then they disappear again.
- [x] Given a toggle, then it takes effect immediately, with no `Loading…` for folders already read, and no folder is read that wasn't already read or being read.
- [x] Given a folder that is still loading when the toggle changes, then once it loads, it shows or hides hidden entries according to the toggle at that time.
- [x] Given hidden entries are shown, when a folder is expanded for the first time, then its hidden entries are shown too.

Toggling in the selected folder:

- [x] Given the cursor on a folder, when `>` (Shift+`.`) is pressed, then hidden entries in that folder and everything beneath it are shown if they were hidden there, or hidden if they were shown, regardless of the setting everywhere; nothing outside that folder changes.
- [x] Given the cursor on a file or link, when `>` is pressed, then it applies to the folder containing it (the root, for a top-level entry).
- [x] Given a folder with its own setting, and a subfolder beneath it with a different setting of its own, then the subfolder's setting applies to the subfolder and everything beneath it; the nearest folder with its own setting wins.
- [x] Given a folder with its own setting, when `>` is pressed on it again, so its setting matches what it would inherit, then it no longer has its own setting and follows its parent's (or the everywhere setting) again.
- [x] Given folders with their own settings, when `.` changes the setting everywhere, then every folder's own setting is cleared, so the whole tree follows the new setting.
- [x] Given a collapsed folder, when `>` is pressed on it, then the setting is recorded and applies when it's expanded; it isn't expanded or read by this.
- [x] Given a folder with its own setting is collapsed and expanded again, then it keeps its setting for the rest of the run.

Mouse:

- [x] Given the footer's hidden-entries indicator, when it is clicked with the left button, then it toggles the setting everywhere, exactly as `.` does.
- [x] Given the footer's hidden-entries indicator, when it is clicked with the right button, then it toggles the setting for the selected folder, exactly as `>` does.

Indication:

- [x] Given the UI is running, then the footer always shows the setting everywhere as a clickable indicator (`hidden: off` or `hidden: on`), readable without color, so it can be clicked whatever the state.
- [x] Given hidden entries are shown, then each hidden entry's name is dimmed (faint), including hidden folders, whose bold folder style is kept alongside; this holds with `NO_COLOR`, and on the cursor row together with reverse video. Their other columns are unchanged.
- [x] Given a folder with its own setting that differs from the setting everywhere, then a symbol follows its name: `•` when hidden entries are shown beneath it, `◦` when they're hidden. Folders that only inherit a setting, or whose own setting matches the setting everywhere (possible beneath a folder with a different setting), have no symbol. The symbol appears, changes, and disappears as soon as the settings change, and is kept, with the `/`, when the name is truncated.
- [x] Given the key help, then it includes the `.` and `>` keys and what they do.

Tree and cursor:

- [x] Given expanded folders, including hidden ones, when the toggle changes, then every folder that was expanded stays expanded; a hidden folder that was expanded is expanded again when hidden entries are shown again, with the contents read before.
- [x] Given the cursor on a visible entry, when the toggle changes, then the cursor stays on that entry.
- [x] Given the cursor on a hidden entry, or inside a hidden folder, when that entry stops being shown (by either toggle), then the cursor moves to the nearest entry that stays visible, preferring the entry's nearest visible ancestor if it has one, otherwise the next visible entry above or below.
- [x] Given a folder whose only entries are hidden, then it shows `(nothing to show)` while they're not shown there, and lists them while they are.
- [x] Given the toggle changes, then the scroll position and the Name column's sideways scroll stay within bounds, and the cursor stays visible.

General:

- [x] Given the root folder given on the command line is itself hidden, then it is listed as in spec 0003, whatever the toggle.
- [x] Given every criterion of specs 0002 to 0006, then they still hold with hidden entries not shown; with them shown, they hold with hidden entries counted as ordinary entries. This replaces spec 0002's criterion that hidden entries are never listed.
- [x] Given any run, then no file or folder is created, modified, or deleted.
- [x] Given this feature, then the README's Usage section says hidden entries are left out by default, names the `.` and `>` keys and the footer indicator's left and right clicks, and explains the `•`/`◦` symbols and dimmed names.

## Out of scope

- A command-line option or config file for showing hidden entries (the constitution reserves the command line for what must be known at startup).
- Remembering either toggle between runs.
- Changing what counts as hidden (e.g. adding macOS's hidden file flag, or user-defined patterns).
- Other filters, such as hiding by name pattern or type.
- Changing indicators while a modifier key is held to preview what the modified action does.

## Open questions

None.
