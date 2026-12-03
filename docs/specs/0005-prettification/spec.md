# 0005. Prettification

- **Status:** Done
- **Created:** 2026-12-03

## Problem

The listing ([specs 0002](../0002-list-current-folder/spec.md) to [0004](../0004-show-file-details-in-columns/spec.md)) is plain text throughout. Columns are separated only by blank space, so on a wide terminal or with short values it's hard to follow a row across to its size or date, or to tell which column a value belongs to. The header row looks like just another entry, and so does the folder path above it. Folders differ from files only by a trailing `/` and the word `Folder` in the Type column, so users have to read each name to pick out folders rather than seeing them at a glance. The table works, but it takes more effort to scan than it should.

## Principles

- **III (standalone and portable):** the result looks the same on Windows, macOS, and Linux terminals, and needs no special fonts, themes, or terminal settings.
- **Terminal UI rules (constitution):** meaning doesn't rely on color alone, `NO_COLOR` is honored, and the table still adapts to resizing and stays usable at small sizes; borders count against the width available.
- Principles I, II, and IV are unaffected: this changes only how the listing is drawn.

## User stories

1. As a user, I want visible borders between columns, so I can follow a row across and see which column a value is in.
2. As a user, I want the column headings and the folder path to look like headings, so I can tell them apart from entries at a glance.
3. As a user, I want folders to stand out from files without reading each name, so I can pick them out when scanning.
4. As a user with `NO_COLOR` set, a monochrome terminal, or a light or dark theme, I want all of the above to remain readable.

## Acceptance criteria

Borders:

- [x] Given the listing, then adjacent columns are separated by a vertical line, on the header row and on every entry row, at the same position on each row, so each column's border forms one unbroken vertical line.
- [x] Given the listing, then the header row is separated from the entries by a horizontal line spanning the table's width, which meets the vertical lines where they cross.
- [x] Given the listing, then the table has no outer frame: the borders are only between columns and under the header, leaving the full width for content.
- [x] Given a row that is loading, empty, or shows the `Loading…` or `(nothing to show)` message, then the borders still line up with the rows around it.

Headings:

- [x] Given the listing, then the column headings are shown in bold, distinct from entry text.
- [x] Given the listing, then the folder path at the top is shown in bold and in an accent color, distinct from the column headings (bold, normal color) and entries. Without color, it is told apart by its position above the headings and the line under them.
- [x] Given the listing, then the key help and scroll indicators at the bottom are shown de-emphasized (dimmed), so they don't compete with the entries.

Folders:

- [x] Given a folder entry, then its name is shown in bold and in a color distinct from files, in addition to the trailing `/` from spec 0002. Links and files keep the normal style. No symbol is added before folder names.
- [x] Given a folder name truncated to fit, then the style and the `/` marker are kept.

Color and terminals:

- [x] Given colors are used, then they come from the terminal's own basic palette, so they follow the user's theme and are readable on both light and dark backgrounds.
- [x] Given `NO_COLOR` is set, or the terminal doesn't support color, then no color is used; borders, bold, and dimming are still shown, and every criterion above that doesn't name color still holds.
- [x] Given a terminal that doesn't support bold or dimming, then the listing is still fully readable: borders, the `/` marker, and the Type column still convey everything.

Layout:

- [x] Given the terminal is narrow, then the column-hiding rules of spec 0004 still hold, counting the borders against the width, so Name still gets at least 20 cells before another column is hidden.
- [x] Given the terminal is resized, then the borders are redrawn to fit, without crashing, wrapping, or misaligned rows.
- [x] Given all criteria of specs 0002, 0003, and 0004, then they still hold.

## Out of scope

- Coloring or styling entries by file type, size, age, hidden status, or link status.
- File-type icons, which need special fonts and aren't portable.
- A symbol before folder names (e.g. `▸`). It may come with folder navigation and expand/collapse, where it would also show a folder's state.
- Row striping, row separators, or a highlighted cursor row (there is no cursor yet).
- Letting the user choose colors, themes, or border styles. These would be view preferences, changed from within the UI per the constitution; the choices here are only defaults.
- ASCII-only borders for terminals that can't show line-drawing characters; the listing already relies on non-ASCII characters (`…`, `—`).

## Open questions

None.
