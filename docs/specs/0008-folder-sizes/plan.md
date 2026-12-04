# 0008. Folder sizes: plan

- **Spec:** [spec.md](spec.md)
- **Created:** 2026-12-04

## Constraints

- [ADR 0003](../../decisions/0003-use-bubble-tea-for-the-tui-and-the-standard-flag-package-for-arguments.md): the counter is a background worker that reports to the UI only through messages, is cancelled by a `context.Context` from `Update`, and never touches UI state; panics in it must reach the UI (here, by running it as a Bubble Tea command, which Bubble Tea recovers). No command-line flag.
- [ADR 0002](../../decisions/0002-use-go-as-the-implementation-language.md): standard library plus the existing `golang.org/x/sys` for platform calls. No new dependencies.
- [ADR 0004](../../decisions/0004-keep-a-changelog-generated-by-changie-from-per-change-fragments.md): one `Added` fragment.
- Constitution, Principle I: counting runs in the background, shows progress, and is cancellable; Principle II: the listing never waits for it; Principle III: the same results on every platform, without external tools; Principle IV: read-only.
- Constitution, Terminal UI rules: Esc shown on screen, reachable by mouse, nothing conveyed by color alone, tested by feeding messages without a terminal.

No new ADR: one cancellable worker streaming messages is what ADR 0003 already lays down.

## Approach

**Counting (`internal/scan`).** A new `Count(ctx, root, done, links, report)` walks the tree under `root` depth first, synchronously, and returns whether it was stopped. It keeps only a stack of the folders on the current path, each with its running total and its remaining entries (from `os.ReadDir`), so memory grows with depth and folder width, not with the number of files.

- On Unix, each folder is listed with `os.ReadDir` and each entry's size, device, file ID, and link count come from `DirEntry.Info()` (an `lstat`). On Windows, each folder is listed instead with `GetFileInformationByHandleEx(FileIdExtdDirectoryInfo)` on the folder's handle (Windows 8 and later, which Go already requires), which returns every entry's name, attributes, reparse tag, size, and 128-bit file ID in a few calls per folder, with no file opened. Either way links count as themselves and are never followed. Folders' own sizes aren't added.
- A folder whose device differs from its parent's is another filesystem: it isn't entered and is recorded as `Size{Elsewhere: true}`. Device comes from `Stat_t.Dev` on Unix; on Windows, folder mount points are reparse points, which are already links, so no device check is needed there.
- A file is counted only if its ID hasn't been seen. On Unix the ID is device and inode, and only files with a link count above 1 are recorded. On Windows the listing gives no link count, so every file's ID is recorded, with the volume serial number (read once per folder handle) alongside the file ID. IDs met directly in an unfinished folder are kept with that folder's stack frame and moved into `links` only when the folder finishes, so a stop forgets them and a resume counts them again correctly.
- A failure to read a folder or stat an entry, including one removed mid-count, marks that folder and every ancestor `Partial`, and counting goes on.
- Folders already in `done` (an earlier run's finished sizes) aren't entered; their sizes are added to their parents as they are.
- `ctx` is checked between entries. `report` is called at most every 100 ms and once at the end. Each call carries the item count, the folders finished since the last call, and the running totals of the folders on the stack, root first.

```go
type Size struct {
	Bytes     int64
	Partial   bool // some contents couldn't be read
	Elsewhere bool // another filesystem; not counted
}

type Progress struct {
	Items   int             // entries examined in this run
	Done    map[string]Size // folders finished since the last report, by path
	Running []Running       // unfinished folders on the current path, root first
}

type Running struct {
	Path  string
	Bytes int64
}

// Links records hard-linked files already counted. Not safe for concurrent use.
type Links struct{ /* map of file ID */ }

func Count(ctx context.Context, root string, done map[string]Size, links *Links, report func(Progress)) (stopped bool)
```

Platform pieces go in files beside the existing `details_*.go`: `count_unix.go` (`//go:build unix`) for listing with `os.ReadDir` and device, file ID, and link count from `Stat_t`, and `count_windows.go` for listing with `FileIdExtdDirectoryInfo`. Both yield the same per-entry record (name, kind, size, file ID if it must be recorded) to the shared walk. An unexported `count` takes the listing function as an argument, so tests can make a subfolder look like another filesystem, or an entry vanish; `Count` passes the real one. On Windows the root's device is 0, as is every folder's, so no folder is ever on another filesystem there.

**Running it (`internal/tui`).** When the root's `loadedMsg` succeeds, `Update` returns `tea.Batch(lookUpDetails(root), m.startCounting())`.

- `startCounting` makes a `context.WithCancel` and a channel, and returns two commands. One runs `scan.Count`, sending each `Progress` on the channel (holding each one back until the next arrives, so the last can be marked final), then closes the channel. The other, `next`, reads one value, a `progressMsg{progress, final, stopped, ch}`, which carries the channel so `Update` can wait for the next. No run number is needed: a new run starts only after the previous one's final message, so no message is ever stale. Sends block until read, which is safe because `Update` keeps waiting until the final message.
- `Update` applies each `progressMsg` of the current run and returns `next` again until the final one. All messages travel one channel, so they arrive in order.
- Bubble Tea runs both as commands, so a panic in counting is recovered like any other command, and quitting doesn't wait for them.
- `done` is passed as a clone of the model's finished sizes, so the worker never reads a map `Update` writes. `links` lives in the model but is only ever used by one `Count` at a time: resuming waits for the previous run's final message.

**Model state.**
- `sizes map[string]scan.Size`: finished folders, by path, merged from each `Done`.
- `running map[string]int64`: replaced from each `Running`.
- `counting`: one of `active`, `stopping`, `stopped`, `finished`.
- `items int`: shown in the footer. It continues across a resume, so items re-examined in unfinished folders count twice in the progress figure, never in a size.
- `cancel`, `links *scan.Links`, and `resumeQueued bool`.

Sizes are keyed by path, not node, so expanding, collapsing, and hidden toggles neither change nor re-count them, and a folder expanded later finds its size waiting.

**Esc, or a click on the footer's counting text:**
- `active`: cancel, and go to `stopping` (shown as stopped).
- `stopping`: flip `resumeQueued`, so a second Esc cancels the queued resume.
- `stopped`: start a new run with the finished sizes and `links`.
- `finished`: nothing.

When the final message arrives, the state goes to `stopped` or `finished`. In `finished` the running totals are cleared. If `resumeQueued`, the next run starts.

**Size cell.** The Size column is widened from 8 to 10 cells to fit `≥1023 MiB` and `1023 MiB…`. A folder's cell is, in order:
- a finished size: `—` if `Elsewhere`, `≥` + size if `Partial`, else the size;
- a running total: size + `…` while active, `≥` + size once stopped;
- otherwise `…` while active, `—` once stopped or finished.

Sizes use `formatSize`. The cell is computed by the model, since it depends on the model's sizes: `column.value` takes the row's node and the model, replacing `(entry, details)`. Files are unchanged.

**Root total.** The path line becomes `path — <cell>` with the same cell rules, and the root symbol, if any, after it. The path is cut with `…` so the total and symbol stay on screen, extending `pathLine`'s existing truncation.

**Footer.** After the hidden indicator and ` (./>) · ` comes the counting text with ` (esc) · `: `counting: 12,345 items` while active, or `counting stopped` while stopping or stopped. Nothing is shown once finished. Then the scroll position and key help follow as today. A left click within the counting text's cells acts as Esc. Thousands are grouped with a small `groupDigits` helper.

## Changes

- `internal/scan/count.go` (new): `Size`, `Progress`, `Running`, `Links`, `Count`, `count`.
- `internal/scan/count_unix.go`, `count_windows.go` (new): listing a folder with each entry's size and file ID, and the device, per platform.
- `internal/scan/count_test.go` (new): tests below.
- `internal/tui/sizes.go` (new): `progressMsg`, `startCounting`, `next`, applying progress, Esc handling, the size cell, the counting footer text, and `groupDigits`.
- `internal/tui/tui.go`: model fields; start counting with the root; `progressMsg`, Esc, and the click on the counting text in `Update`; the footer; the path line with the total.
- `internal/tui/columns.go`: `column.value` takes the node and model; Size width 10; folders' Size from the size cell.
- `internal/tui/tree_test.go`: `drain` handles `tea.BatchMsg` by running the commands concurrently and feeding messages to `Update` one at a time, as Bubble Tea does.
- `internal/tui/sizes_test.go` (new): tests below. Existing tests updated where they expect a blank folder Size, the old column widths, or the old path line and footer (through the `footer` helper).
- `README.md`: Usage describes folder sizes, what they count, `…`, `≥`, `—`, the root total, and Esc and the footer click to stop and resume; the early-development note no longer says folder sizes are missing.
- `.changes/unreleased/`: one `Added` fragment, e.g. "Show each folder's total size, counted in the background; Esc stops and resumes counting."

## Interface

No commands, flags, exit codes, or errors change.

The UI gains:
- folder sizes in the Size column, which is 2 cells wider;
- the root total on the path line;
- the footer's counting text, clickable;
- the Esc key.

`internal/scan` gains `Count` and its types (internal).

## Testing

`scan` tests build temporary trees and merge every report, so results don't depend on report timing. TUI tests run real counting through `drain` on small trees. For in-progress and stopped states, they feed `progressMsg`s for the model's current run.

| Acceptance criterion | Test |
| --- | --- |
| Size is the sum beneath, at any depth, hidden included, regardless of display or expansion; folders' own sizes excluded | `TestCountSumsEverythingBeneath` (scan): nested folders, dot files, exact totals per folder. `TestFolderSizesShown` (tui): collapsed and expanded folders, hidden entries not shown, show sizes including them. |
| Links count as themselves, not followed | `TestCountDoesNotFollowLinks`: a link to a large folder adds only its own `Lstat` size. |
| Hard links count once, first met | `TestCountHardLinksOnce`: two links in sibling folders; total counts once, and exactly one folder includes it. `TestCountForgetsLinksOfUnfinishedFolders`: stop inside a folder holding a hard link, resume with the same `Links`; total counts it once. |
| Mount point not entered, `—`, left out of parent | `TestCountSkipsOtherFilesystems`: the listing function gives a subfolder another device; it's `Elsewhere` and the parent excludes it. `TestSizeCells` covers `—`. |
| Hidden toggles change no size | `TestSizesSurviveToggles`: sizes identical before and after `.` and `>`, and no counting command returned. |
| Known size in same units and alignment | `TestSizeCells` (formatting, right alignment, width 10). Column tests updated for the width. `TestCountReportsProgress` (scan) checks reports carry the running totals, root first. |
| Counting starts on its own | `TestCountingStartsWithRoot`: the root's `loadedMsg` returns a command that, drained, yields `progressMsg`s; a failing root starts none. |
| Root total after path, same markings; cut to fit | `TestRootTotal`: finished, running, partial, and stopped, and a long path at width 40 keeping the total and symbol. |
| Running total with `…`; `…` alone before anything | `TestSizeCells` with fed `progressMsg`s. |
| Unreadable contents → `≥` up the chain, counting continues | `TestCountUnreadableFolder` (Unix, skipped as root): a `chmod 000` subfolder makes it and its ancestors `Partial`, and a sibling is still counted. `TestCountEntryRemoved`: an entry removed after listing (through the listing function) marks it and its ancestors `Partial`. |
| Row updates in place; cursor and view unchanged | `TestProgressKeepsCursorAndScroll`. |
| Expanded subfolders show sizes as known, not re-counted | `TestExpandShowsKnownSize`: after counting finishes, expanding returns only the listing read, and subfolders show their sizes. |
| Footer progress, readable without color, Esc shown; gone when finished | `TestCountingFooter`: `counting: 12,345 items (esc)` in stripped text, `counting stopped (esc)` when stopped, absent when finished. `TestGroupDigits`. |
| UI responsive while counting | `TestInputWhileCounting`: with counting active, every key and click from the criterion takes effect, and none waits on the worker (each `Update` returns without running commands). `go test -race` covers the worker. |
| Esc or click stops; finished kept; others `≥` or `—`; footer says stopped | `TestEscStopsCounting`: Esc right after the root is listed cancels before the counter starts, so the stop is deterministic; the final message is `stopped`; an uncounted folder shows `—` and the root `≥0 B`. `TestCountStopsOnCancel` (scan): cancelled `ctx` returns `stopped` before the walk completes. `TestClickCountingText`. |
| Esc again or click resumes, keeps finished, clears `≥` | `TestResumeCounting`: stop, resume; finished folders aren't entered again (checked in scan's `TestCountSkipsDone`, which records the folders listed); final sizes equal an uninterrupted count. Also Esc while stopping queues the resume. |
| Quit doesn't wait | `TestInputWhileCounting`: `q` returns `tea.Quit` at once with counting active; the counter runs as a command, which Bubble Tea doesn't wait for on exit. |
| Counted once per run | `TestExpandShowsKnownSize` and `TestSizesSurviveToggles`. |
| Large tree: listing as fast; bounded memory | Listing: `TestCountingStartsWithRoot` shows the root is listed and shown before any counting message. Memory: by design (stack only; per-folder results in the UI; in `Links`, one ID per multi-link file on Unix, per file on Windows), checked in review. `BenchmarkCount` over 10,000 files in 100 folders reports allocations for comparison. |
| Specs 0002–0007 hold, except folder Size | Full existing suite, updated only for folder Size, column width, path line, and footer. |
| Nothing modified; no contents or access times | `TestCountReadsOnlyMetadata`: a file's modification time and size are unchanged after counting. Access times aren't checked, since many systems don't update them reliably; no code path opens a file to change one. No code path opens a file, only folders. |
| README | Checked in review. |

All of `go build`, `go vet` (also with `GOOS=windows` and `GOOS=linux`), `go test -race`, `golangci-lint fmt --diff`, and `golangci-lint run` pass.

## Risks

- **Windows memory.** `Links` holds an ID for every file counted on Windows, about 50 MB per million files, so counting `C:\` may use a few hundred MB. Accepted in the spec as the price of no per-file opens.
- **Windows listing code.** `FileIdExtdDirectoryInfo` means parsing variable-length records from a buffer by hand, with no counterpart in Go's standard library, so it's the riskiest code here. It only builds on Windows, and this repo has no Windows CI runner; `TestCountHardLinksOnce` and the others run there only when tested on a Windows machine. Cross-vet catches compile errors only.
- **File IDs on other filesystems.** FAT and exFAT have no stable file IDs; their IDs may be zero or reused. Files with a zero ID are counted without deduplication.
- **Per-folder results.** `sizes` holds one entry per folder, so memory grows with folders (about 10% of entries in typical trees, tens of MB for millions of folders). The spec only bars an entry per file, but a very folder-heavy tree could use more than expected.
- **Narrower Name column.** Widening Size by 2 cells takes them from Name and moves the widths at which columns are dropped. Column tests catch the change.
- **Test helper concurrency.** `drain` running batched commands concurrently could make existing tests flaky if a message's effect depends on arrival order. Each existing command's messages are ordered by its own gen, so this should hold; `-race -count=10` in development checks it.
- **Report rate.** A report every 100 ms rebuilds the rows each time. Cheap at current sizes, but watch for flicker or CPU use on very wide trees.
- **Device check on unusual filesystems.** Bind mounts and some network filesystems may share or fake device numbers, so they could be counted into, or left out. This is the same rule `du -x` uses.
