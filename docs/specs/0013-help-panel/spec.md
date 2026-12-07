# 0013. Help panel

- **Status:** Done
- **Created:** 2026-12-07

## Problem

The footer is the only place in the UI that lists keys, and it no longer fits: at 100 columns the key help is already cut off, and it says nothing about the mouse (clicking headings to sort, dragging borders, clicking the footer's indicators). Every feature since spec 0006 has added keys, and the roadmap adds more (refresh, comparison modes, deletion). Users who don't read the README can't find most of what Hedgecut does, which breaks the constitution's rule that the available keys be discoverable from within the UI.

Moving help into a separate full-screen view would fix the space problem but take the listing away while the user reads it: they'd have to memorise a key, close help, and try it, and lose sight of the effect.

## Approach

A **help panel** that opens beneath the listing, above the footer, and stays open while the user keeps working:

- `?` opens and closes it; so does clicking `? help` in the footer.
- On a terminal too short for both, it takes over the listing area until it's closed or the terminal grows.
- It isn't a mode. While it's open, every key and click works exactly as when it's closed, so the user can read a key and try it with the help still in view. The only change to the listing is that it has fewer rows.
- It shows the keys and mouse actions for what the user is doing: the ordinary listing, or column mode (spec 0012). Entering or leaving column mode with the panel open switches its contents.
- With help moved out, the footer keeps only status (the hidden-entries indicator, counting progress, scroll position) and a short reminder: `? help` and `q quit` normally, and the selected column with `esc done` in column mode.

## Principles

- **I. Never block the user:** opening, closing, or reading help never pauses or delays listing, counting, or reading details, and never takes keys or clicks away from the listing.
- **IV. Explicit, previewed changes:** help reads nothing from disk and changes nothing.
- **TUI rules (constitution):** every action reachable from the keyboard has its key in the panel, so the keys are discoverable in the UI; the panel adapts to resizing and small terminals and works with `NO_COLOR`.

## User stories

1. As a new user, I want to see every key and mouse action from within Hedgecut so that I can use its features without reading the README.
2. As a user partway through a cleanup, I want to look up a key without losing my place, my expanded folders, my sort, or my column layout, so that checking help costs me nothing.
3. As a user learning a key, I want help to stay visible while I try it, so that I can read and act at once.
4. As a user on a narrow terminal, I want the footer to show its status in full instead of a key list cut off mid-word.

## Acceptance criteria

Opening and closing:

- [x] Given the listing, when `?` is pressed, then the help panel appears between the last listing row and the footer, and the listing shrinks by the panel's height. Pressing `?` again closes it and the listing regains those rows.
- [x] Given the footer, when `? help` is left-clicked, then the panel opens or closes as with `?`.
- [x] Given the panel is open, then the footer's reminder reads `? close help` instead of `? help`.
- [x] Given column mode, when `?` is pressed, then the panel opens or closes and column mode stays active with the same column selected; `?` isn't treated as a column-mode key.
- [x] Given the panel is open, then Esc does what it does with the panel closed (stops or resumes counting, or leaves column mode); it doesn't close the panel.

Not interrupting:

- [x] Given the panel is open, then every key and mouse action in specs 0002 to 0012 behaves exactly as with the panel closed, including clicks on listing rows, headings, borders, and the footer's indicators.
- [x] Given the panel is open, when the listing area is clicked or scrolled with the wheel, then it acts on the listing; clicks and wheel events on the panel itself do nothing.
- [x] Given any state (cursor position, expanded folders, sort, hidden-entry settings, column widths and visibility, sideways scroll, column mode and its selected column, counting in progress or stopped), when the panel is opened and then closed, then that state is unchanged.
- [x] Given the cursor is on an entry, when the panel opens, then the cursor stays on the same entry and the listing scrolls only as far as needed to keep it in view; when the panel closes, the entry stays where it is on screen, unless the end of the list comes into view, in which case the listing fills its rows as it does after any resize.
- [x] Given folders are being listed or counted, or details read, when the panel is opened, read, or closed, then that work continues without pause, and its progress keeps updating in the listing and footer.

Contents:

- [x] Given the panel is open outside column mode, then it lists every key that acts outside column mode (movement, paging, Home/End, expand and collapse, sideways scroll, `.` and `>`, Esc for counting, sort keys `1`–`5` and `0`, `c`, `?`, and `q`/Ctrl+C) and every mouse action (click to select, click a marker or double-click a folder to expand, wheel and sideways scroll, click a heading to sort, drag a border to resize or hide, the doubled border's drag and double-click, and the footer's clickable indicators), each with a short description.
- [x] Given the panel is open in column mode, then it lists every column-mode key (Left/Right, `+`/`-`, Space, `s`, `r`, Esc/Enter/`c`, and `?`) instead, each with a short description.
- [x] Given column mode is entered or left with the panel open, then the panel's contents switch at once.
- [x] Given the panel's entries, then each key and mouse action is named as it's written in the README's Usage section.
- [x] Given entries are grouped (e.g. Moving, Folders, Hidden entries, Sorting, Columns, Mouse), then each group has a heading, distinguishable from entries without color.

Footer:

- [x] Given the panel is closed or open, then the footer no longer lists keys beyond its reminder: outside column mode it shows the hidden-entries indicator, counting progress when present, the scroll position when scrolled, and `? help · q quit`; in column mode it shows the selected column (with `(hidden)` if hidden) and `? help · esc done` in place of the column-mode key list.
- [x] Given a terminal 80 columns wide while counting is under way and the listing is scrolled, then the footer fits on one line without being cut off.

Sizes:

- [x] Given the terminal is wide enough, then the panel lays its entries out in as many side-by-side columns as fit, so it takes as few rows as it can.
- [x] Given the panel is open and the terminal is resized, then the panel relays its entries to fit the new size, with no crash or misaligned rows.
- [x] Given the panel is open and showing all its entries would leave fewer than 5 listing rows, then the panel takes over the column header, the rule under it, and the listing area, leaving only the path line above it and the footer below; the listing reappears as soon as the panel closes or the terminal grows tall enough for both.
- [x] Given the panel has taken over the listing area, then keys still act on the listing as with the panel closed (e.g. moving the cursor, expanding, sorting), and their effect is visible when the listing reappears; clicks and wheel events on the panel do nothing.
- [x] Given the panel has taken over and its entries still don't fit, then it shows as many as fit, in order, and its last line is `…`; the rest are in the README.
- [x] Given `NO_COLOR` is set, then the panel's headings, keys, and descriptions are still distinguishable and the panel is visibly separate from the listing.

General:

- [x] Given any run, then opening or closing help reads nothing from disk, and no file or folder is created, modified, or deleted.
- [x] Given a tree with 100,000 listed entries, when the panel is opened or closed, then it appears or disappears with no noticeable delay.
- [x] Given specs 0002 to 0012, then their criteria still hold, except that the footer's key help is replaced as described here.
- [x] Given this feature, then the README's Usage section says how to open and close help, and `hedgecut --help` mentions that `?` shows keys in the UI.

## Out of scope

- Running an action by clicking its entry in the panel.
- Scrolling, searching, or filtering the panel.
- Remembering whether the panel was open between runs, or opening it from the command line.
- Rebinding keys.
- A full-screen help view or tutorial.
- Help for features that don't exist yet; they add their own entries when they're specced.

## Open questions

None.
