# 0004. Show file details in columns: plan

- **Spec:** [spec.md](spec.md)
- **Created:** 2026-12-03

## Constraints

- [ADR 0002](../../decisions/0002-use-go-as-the-implementation-language.md): Go. It already anticipates this feature: creation time isn't in the portable `os.FileInfo` API and needs per-platform files using `golang.org/x/sys`. That module moves from indirect to direct; it's already in `go.mod` through Bubble Tea.
- [ADR 0003](../../decisions/0003-use-bubble-tea-for-the-tui-and-the-standard-flag-package-for-arguments.md): details are looked up by background `tea.Cmd`s that report through messages; only `Update` changes the model.
- [ADR 0004](../../decisions/0004-keep-a-changelog-generated-by-changie-from-per-change-fragments.md): one `Added` fragment.
- Constitution, Terminal UI rules: adapts to width, no meaning by color alone, rendering tested at fixed sizes without a terminal.
- Constitution, Testing: hermetic. Timestamps are formatted in `time.Local` from times the test builds in `time.Local`, so results don't depend on the machine's zone.

No new ADR. `golang.org/x/sys` is the dependency ADR 0002 names for this, and `github.com/charmbracelet/x/ansi` (promoted from indirect for display-width-aware truncation) is Lip Gloss's own dependency, used as Lip Gloss uses it.

## Approach

Reading stays in two steps so names never wait for details (Principle I):

1. **Names** (unchanged step, extended): the `Init` command lists the folder as today, and also asks `scan.RecordsCreation(dir)` whether the listed folder itself reports a creation time. Both results arrive in `loadedMsg`; the folder is closed afterwards as now.
2. **Details**: when `loadedMsg` arrives, `Update` starts a command that looks up the next chunk of 100 entries with `scan.Lookup(root, name)` and returns a `detailsMsg`. `Update` appends the chunk and starts the next one until every entry has details. Rows show a placeholder until their chunk arrives, so details fill in top to bottom. Quitting doesn't wait: a chunk in flight is abandoned, as the folder read is in spec 0002.

One metadata lookup per entry, never following the entry itself (Principle II, and spec 0002's "links are not followed"):

- **Linux:** `unix.Statx` with `AT_SYMLINK_NOFOLLOW` and mask `STATX_SIZE|STATX_MTIME|STATX_BTIME`. Creation time counts only if the returned mask includes `STATX_BTIME`. If `statx` itself is unavailable (`ENOSYS` on kernels before 4.11, `EPERM` under some container seccomp profiles), fall back to `os.Lstat` with no creation time. `RecordsCreation` calls `statx` on the open folder's descriptor with `AT_EMPTY_PATH`, which follows the root path the user gave even when it's a link (spec 0003).
- **macOS and Windows:** `os.Lstat`, with creation time from `Sys()`: `Stat_t.Birthtimespec` on macOS (zero means not reported) and `Win32FileAttributeData.CreationTime` on Windows. `RecordsCreation` uses `dir.Stat()` the same way.

The path looked up is `filepath.Join(root, name)`; the lookup doesn't follow the last component, so a linked root is followed and the entry isn't. No file is opened, so no contents are read and access times aren't touched.

`scan.Entry` gains `IsLink`, true for symbolic links and, on Windows, junctions (which Go reports as irregular files). Sorting and hidden-entry rules are unchanged; links still sort with files.

**Columns.** The table is rendered by hand, as the list is today:

| Column | Width | Content |
| --- | --- | --- |
| Name | the rest, at least 20 | display name, `/` marker for folders, truncated with `…` keeping the marker |
| Type | 10, left | `Folder`, `Link`, or the extension's category; longer values truncated with `…` |
| Size | 8, right | blank for folders; otherwise human-readable |
| Created | 16, left | only when `RecordsCreation` was true |
| Modified | 16, left | |

Columns are separated by two spaces, after the existing two-space indent. Before rendering, columns are dropped in the order Created, Type, Modified, Size while Name would get fewer than 20 cells. A header row under the root line names the visible columns; it's drawn on every frame, so it stays put while scrolling, and `rows()` shrinks by one to make room.

**Cell values:**

- Size: under 1024 bytes, `512 B`. Otherwise divide by 1024 until under 1024, through `KiB`, `MiB`, `GiB`, `TiB`; show one decimal below 10 (`1.2 KiB`) and none from 10 (`340 MiB`). Pick the unit after rounding, so 1023.9 KiB shows `1.0 MiB`, not `1024 KiB`.
- Timestamps: `t.Local().Format("2006-01-02 15:04")`.
- Not loaded yet: `…`. Lookup failed: `?` in Size, Created, and Modified (Type comes from the name and kind, so it's always known). Created not reported for this entry: `—`.
- Type category: `filepath.Ext` of the name, lowercased, looked up in a fixed map to `Image`, `Video`, `Audio`, `Archive`, `Document`, `Code`, `Data`, or `Executable` (e.g. `.jpg .png .heic` → Image, `.mp4 .mkv .mov` → Video, `.mp3 .flac .wav` → Audio, `.zip .gz .7z .tar .iso .dmg` → Archive, `.pdf .docx .xlsx .txt .md` → Document, `.go .py .js .c .sh` → Code, `.json .csv .xml .db .sqlite` → Data, `.exe .dll .so .dylib .msi` → Executable). Not in the map: the extension without its dot, uppercased. No extension (including a trailing dot): `File`.

## Changes

- `internal/scan/scan.go`: `Entry.IsLink`, set from `DirEntry.Type()`.
- `internal/scan/details.go` (new): `Details` (`Size int64`, `Modified`, `Created time.Time`, `Err error`; zero `Created` means not reported), and the doc comments for `Lookup(dir, name string) Details` and `RecordsCreation(dir *os.File) bool`, which call the per-platform implementations.
- `internal/scan/details_linux.go` (new): `statx` lookups and the `os.Lstat` fallback.
- `internal/scan/details_stat.go` (new, `!linux`): `os.Lstat` and `dir.Stat()` lookups, taking creation time from `created(info)`.
- `internal/scan/details_darwin.go`, `internal/scan/details_windows.go` (new): `created(fs.FileInfo) time.Time` for each platform. Linux, macOS, and Windows are the only build targets, so there's no fallback for other systems.
- `internal/tui/tui.go`: `loadedMsg` gains `showCreated`; new `detailsMsg` and chunked lookup command; `Model` gains `details []scan.Details` and `showCreated`; `View` renders the header and columns; `rows()` accounts for the header.
- `internal/tui/columns.go` (new): column layout and dropping, `formatSize`, `formatTime`, and type labels, including the category map.
- `go.mod`: `golang.org/x/sys` and `github.com/charmbracelet/x/ansi` become direct requirements.
- `README.md`, Usage: say each entry shows its type, size, and modification time, and creation time where the filesystem records it.
- `.changes/unreleased/`: `changie new --kind Added --body "Show each entry's type, size, and timestamps in columns."`

## Interface

No command-line or exit-code changes. The screen gains a header row and columns:

```
/home/user/project
  Name                Type        Size  Created           Modified
  src/                Folder            2026-11-02 09:14  2026-12-01 17:40
  photo.JPG           Image    1.2 MiB  2026-10-30 12:00  2026-10-30 12:00
  notes.xyz           XYZ        512 B  —                 2026-12-03 08:05
↑0 ↓12  ↑/↓ pgup/pgdn home/end scroll · q quit
```

## Testing

`tui` tests drive the model with messages at fixed sizes, as today; `scan` tests use `t.TempDir()` fixtures.

| Criterion | Test |
| --- | --- |
| Columns in order with header, header stays while scrolling | View with entries and details at a width fitting all columns, with and without `showCreated`; after `pgdown`, line 2 is still the header. |
| Type from extension, case-insensitive; unknown → uppercased extension; none → `File` | Table test of the type label: `a.JPG`, `a.jpg`, `b.tar.gz`, `c.xyz`, `Makefile`, `d.`. |
| Folder → `Folder`, blank Size; link → `Link`, link's own details | View test for a folder and a link entry. `scan` test: `List` sets `IsLink` for a symlink to a folder (skipped where symlinks can't be created), and `Lookup` of it returns the same size and modification time as `os.Lstat` of the link, which differ from the target folder's. |
| Size units, right-aligned | Table test of `formatSize`: `0`, `512`, `1023`, `1024`, `1229`, `10*1024`, `1024*1024-1`, `340 MiB`, `5 TiB`; view test that sizes end in the same column. |
| Timestamp format, fixed width | `formatTime` of a `time.Date(…, time.Local)` value; view test that rows align. |
| Created shown only when the folder reports it | `tui`: `showCreated` false hides the column and its header. `scan`: if `RecordsCreation(dir)` is true, `Lookup` of a file created in the test has a `Created` no earlier than a timestamp taken before creating it (less one second of filesystem granularity), and zero otherwise; `RecordsCreation` must be true on macOS and Windows. |
| Entry without creation time → `—` | View test with zero `Created` and `showCreated` true. |
| Rows before details; placeholder distinct from `?`; quit immediate | After `loadedMsg` only, rows show names and `…` in detail cells; `q` quits. After one `detailsMsg`, only that chunk is filled. |
| Unreadable details → `?`, rest unaffected | `scan`: `Lookup` of a removed name returns `Err`. `tui`: a `Details` with `Err` shows `?` in its cells; neighbours render normally; the program doesn't quit. |
| No contents read, nothing below entries visited, nothing modified | `scan`: `Lookup` of a file with known size and `os.Chtimes` modification time returns them, and the file's modification time is unchanged afterwards. No `Open` calls on entries; checked in review. |
| Columns hidden by priority at narrow widths | `layout` table test at widths just above and below each threshold (80, 62, 50, 32 cells): Created, then Type, then Modified, then Size disappear; Name alone below 32. |
| Long names truncated with `…`, marker kept, alignment kept | View test with a long file name and a long folder name, including wide (East Asian) characters. |
| Resize shows/hides columns | Resize from wide to narrow and back; columns follow; existing small-size test still passes. |
| `NO_COLOR` | Existing no-color test, extended to the table. |
| Specs 0002/0003 criteria still hold | Existing tests, updated for the header row. |
| README mentions columns | Review. |

## Risks

- **Linux creation time varies.** `statx` needs kernel 4.11 and a filesystem that records it (ext4 with 256-byte inodes, XFS v5, Btrfs, ZFS, tmpfs on newer kernels). The fallback and `—` cover the gaps, but CI's temp filesystem may or may not record it, so the `scan` creation-time test checks consistency rather than a fixed answer.
- **macOS birth time on foreign filesystems.** Some (e.g. network mounts) may report a made-up birth time rather than zero; Hedgecut can only show what the OS returns.
- **Windows junctions and reparse points.** Go reports junctions as irregular files; other reparse points (e.g. cloud placeholders) may be reported the same way and would show as `Link`. Checked on Windows CI; narrowed if it misfires.
- **Large folders.** Chunks of 100 keep messages small, but a folder of hundreds of thousands of entries still holds all details in memory; that's the same order as the names already held.
