# 0004. Show file details in columns

- **Status:** Done
- **Created:** 2026-12-03

## Problem

The listing ([specs 0002](../0002-list-current-folder/spec.md) and [0003](../0003-open-a-folder-given-on-the-command-line/spec.md)) shows only names. Deciding what to clean up needs more than a name: users want to see what kind of file something is, how big it is, and how old it is, so they can spot large, stale, or unexpected files at a glance. Today they have to leave Hedgecut and run `ls -l`, Finder, or Explorer to find out. The README's Goals call for a table with size and timestamp columns; this is the first step, for the immediate entries of the folder already listed.

## Principles

- **I (never block the user):** reading entry details happens in the background. The UI and the names don't wait for it: rows appear as soon as names are known, details fill in as they arrive, and quit works throughout.
- **II (cheapest work first):** details come from one metadata lookup per immediate entry. No file contents are opened or read, nothing is recursed into, and folder totals are not computed.
- **III (standalone and portable):** works on Windows, macOS, and Linux, with the same columns and type categories on each. Where a detail can't be read, the cell says so instead of showing a wrong or made-up value.
- **IV (explicit, previewed changes):** read-only. Looking up details doesn't modify anything, including access times as far as the platform allows.
- **Terminal UI rules (constitution):** the table adapts to the terminal width and stays usable when narrow; meaning doesn't rely on color.

## User stories

1. As a user, I want each entry's type, size, and timestamps in aligned columns beside its name, so I can spot what's large, old, or out of place without leaving Hedgecut.
2. As a user, I want sizes in readable units, so I don't have to count digits.
3. As a user on a narrow terminal, I want the most useful columns kept and the name still readable, rather than a garbled table.
4. As a user, I want the listing to stay quick and responsive in a folder with many entries or on a slow drive, with details filling in rather than holding everything up.

## Acceptance criteria

Columns:

- [x] Given the listing has loaded, then each entry is one row with these columns, left to right: Name, Type, Size, Created, Modified, where Created is shown only as described below. A header row names each column and stays visible while scrolling.
- [x] Given a regular file, then Type is a category derived from its name's extension, matched case-insensitively: `Image`, `Video`, `Audio`, `Archive`, `Document`, `Code`, and the like (e.g. `photo.JPG` → `Image`, `backup.tar.gz` → `Archive`). An unrecognized extension shows the extension itself, uppercased (e.g. `notes.xyz` → `XYZ`); a file with no extension shows `File`.
- [x] Given a folder, then Type is `Folder` and Size is blank. Given a symbolic link (or Windows junction), then Type is `Link` and its details are the link's own, not its target's, consistent with spec 0002 not following links.
- [x] Given a file, then Size is its length in bytes, shown right-aligned in human-readable units based on 1024 with IEC labels (`B`, `KiB`, `MiB`, `GiB`, `TiB`), e.g. `512 B`, `1.2 KiB`, `340 MiB`. Sizes in the same unit line up.
- [x] Given a creation or modification time, then it is shown in the local time zone as `YYYY-MM-DD HH:MM` (24-hour), the same width on every row.
- [x] Given the listed folder itself reports a creation time (as on Windows, macOS, and most current Linux filesystems), then the Created column is shown. Given it doesn't (e.g. ext3, many network shares on Linux), then the Created column is not shown at all, rather than a column of blanks.
- [x] Given the Created column is shown, when an entry doesn't report a creation time (e.g. a mount point of another filesystem), then its Created cell shows `—`, distinct from `?` for details that couldn't be read.

Loading and errors:

- [x] Given a folder is being listed, then rows appear as soon as names are known, before their details; cells still loading show a placeholder distinct from the `?` used for unreadable details, and quit responds immediately.
- [x] Given an entry whose details can't be read (e.g. permission denied, or it was deleted after the folder was read), then its row is still shown with `?` in the cells that couldn't be read, and the rest of the listing is unaffected; this is not a startup error.
- [x] Given any run, then no file contents are read, nothing below the immediate entries is visited, and no file or folder is created, modified, or deleted.

Layout:

- [x] Given the terminal is too narrow for every column with at least 20 cells left for Name, then columns are hidden lowest-priority first, Created, then Type, then Modified, then Size, until Name gets 20 cells or is the only column left. Name is always shown.
- [x] Given a name too long for its column, then it is truncated with a trailing `…`, keeping the folder marker from spec 0002 visible; other columns stay aligned.
- [x] Given the terminal is resized, then columns are shown or hidden to fit, without crashing or misaligned rows.
- [x] Given `NO_COLOR` is set, or color is unavailable, then every column is fully readable; color, if used, is extra.
- [x] Given all spec 0002 and 0003 criteria for listing, sorting, hidden entries, scrolling, quitting, and startup errors, then they still hold.
- [x] Given this feature, then the README's Usage section mentions the columns shown.

## Out of scope

- Total sizes of folders (recursive tree size); that's its own feature, and the most expensive one.
- Sorting by a column, choosing which columns to show, showing the raw extension instead of a type category, or changing units and date formats. These are planned view preferences, changed from within the UI per the constitution; the choices here are only defaults.
- Size on disk (allocated space, which differs from length for sparse, compressed, or cloud-placeholder files).
- Details deliberately not shown by default, and why:
  - Accessed time: often disabled or updated lazily by the OS, so it's unreliable and mostly noise.
  - Unix change time (ctime): commonly mistaken for creation time; rarely useful for cleanup.
  - Permissions, owner, and group: useful for diagnosing why something can't be deleted, but noise for most browsing, and different in kind on Windows.
  - Item count of folders, and link targets: plausible later columns, but each needs extra reads per entry.
- Content-based type detection (looking inside files).
- Refreshing details when files change.

## Open questions

None.
