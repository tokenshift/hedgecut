# 0014. Refresh: plan

- **Spec:** [spec.md](spec.md)
- **Created:** 2026-12-07

## Constraints

- [ADR 0002](../../decisions/0002-use-go-as-the-implementation-language.md), Go: background work is goroutines cancelled through `context`.
- [ADR 0003](../../decisions/0003-use-bubble-tea-for-the-tui-and-the-standard-flag-package-for-arguments.md), Bubble Tea: tree and size state change only in `Update`; relisting and counting report back only through messages.
- [ADR 0004](../../decisions/0004-keep-a-changelog-generated-by-changie-from-per-change-fragments.md), Changie: one `Added` fragment.
- Constitution Principles I, II, and IV; Terminal UI rules (keys listed in the help panel, no reliance on color).

No new ADR. The design stays inside existing decisions: no new dependency, format, or contract.

## Approach

A refresh has two independent halves, run side by side: **relisting** the tree (nodes, details) and **recounting** sizes. Both keep showing the old values until new ones arrive.

### Relisting

Each folder node gets a `stale` flag and a `relisting` flag.

- `r` on folder P (`hiddenTarget()`, the same target as `>`) marks P and every loaded folder beneath it `stale`, then relists P. `R` does the same for the root.
- Relisting a folder: `gen++`, `relisting = true`. The folder stays in the `ready` state (or `loading` if it was `failed`), so its rows stay on screen, and a command runs `scan.ListAt`. A `ready` folder being relisted shows the progress indicator after its name, in the row's tail (the root shows it after its path). `busy()` counts relisting folders, so the indicator moves.
- When the list arrives (`loadedMsg` with a matching `gen`, accepted while `relisting`), `setEntries`, which now merges into the existing children, replaces them:
  - A child with the same name and kind (`IsDir`) keeps its node, which keeps `expanded`, `own`, its own children, and its old `details` until new ones arrive.
  - Other entries get new nodes, collapsed.
  - Removed children are marked `removed`.
  - Then `detailed = 0` and `sorted = nil`, and `lookUpDetails` rereads every child's details. Old details are overwritten chunk by chunk, so nothing goes blank.
  - Finally, `relistStale` relists each surviving child that is `expanded` and `stale`. The refresh walks down the visible tree one level at a time and never relists a folder its parent just dropped.
- A collapsed `stale` folder isn't relisted until it's expanded. `expand` then relists and merges it instead of showing the old children.
- If the relist fails, the folder becomes `failed` and shows its reason row, as in spec 0006. Today a root read error quits the program. That now happens only before the root was first listed (`m.counting == notCounting`). Afterwards the root becomes `failed` like any other folder, and the UI keeps running.
- **Cursor.** `listedNear` first tries a new `replacement` rule, used when the cursor's entry, or one of its ancestors, is `removed`. Take the topmost removed node d. The cursor moves to the next entry after d in the old rows that has the same parent and is still listed; failing that, the previous one; failing that, d's parent. Otherwise `refresh()` already keeps the cursor's entry on the same screen row.

Sort, column widths, hidden columns, the help panel, and `showHidden` aren't touched. Sorting already keeps up as entries and details change.

### Recounting

Today one counter run covers the whole tree. That becomes a queue of **jobs**, each a folder to count with `scan.Count`, run one at a time, so `scan.Links` keeps its single owner.

```go
type job struct {
	path    string
	started bool        // its old sizes have been set aside and its links forgotten
	before  *scan.Size  // its finished size when it started, for adjusting ancestors
}
```

`Model` replaces `resumeQueued` with `active` and `paused []*job`, and `run *job`, the job the counter is running.

- **Start.** The initial count is `active = [root]`. `startCounting` runs `active[0]`. If the job hasn't started yet, it first:
  1. Moves every `m.sizes` entry at or beneath its path into `m.stale`, keeping any value already there, since that's the one on screen.
  2. Records `before` from `m.sizes[path]`.
  3. Has the counter goroutine call `links.Forget(path)` before `Count`. That happens off the UI goroutine, because it walks every recorded file.

  `done` is still a clone of `m.sizes`, so a resumed job skips what it finished.
- **Refresh request for P.** If `m.sizes[P]` is `Elsewhere`, P is only relisted. Otherwise:
  - Jobs at or beneath P are dropped from `active` and `paused`.
  - If the running job is one of them, or contains P, it's cancelled (`stopping`). A job that contains P stays queued.
  - P is pushed to the front of `active`, so a broader job resumes after P and finds P's new size in `done`.
  - If no run is under way, P starts at once.
  - Pending refreshes of unrelated folders just wait their turn.
- **Run ends.** `applyProgress` copies `Done` into `m.sizes`, as now, even from a cancelled run: what it finished is correct.
  - On a **completed** final message, the job is removed from `active` and finishes:
    - If `before` is set, the change in size (new minus `before`, in bytes and in unread entries) is added to every ancestor that has a finished size in `m.sizes`. Ancestors still unfinished get it from the broader job that's still queued: a folder finishes only after everything beneath it, so these two cases cover every ancestor.
    - `m.stale` entries at or beneath the job are deleted.
  - Then: if `active` isn't empty, the next job starts; if `paused` isn't empty, `stopped`; otherwise `counted`.
- **Esc** while `counting`: cancel, move `active` to the front of `paused`, `stopping`. Esc while `stopping` or `stopped` moves `paused` back to `active`, which replaces `resumeQueued`. While a refresh runs on a stopped count, its job is the only one in `active`. When it finishes, `paused` is left, so the footer goes back to `counting stopped`. Esc during it pauses it as well, and Esc again resumes them all.
- **Footer and items.** `countText` is unchanged. `items` resets to 0 when a run starts from `counted`.

Exact ancestor adjustment needs `Size` to say how many entries couldn't be read, not just whether any couldn't. `scan.Size.Partial bool` becomes `Unread int`, with `Partial()` reporting `Unread > 0`.

**Hard links.** `scan.Links` records, for each file ID, which folder it was counted in: an index into a slice of folder paths, added once per folder that has such files. That costs 4 bytes more per ID than today's set. `Forget(dir)` deletes the IDs counted at or beneath `dir`. After that, the job counts each hard-linked file exactly as a fresh run would: in P if P was where it was counted before, and not at all if it was counted outside P.

**A folder that no longer exists.** If a run's root can't be listed because it doesn't exist (the listing's error is `fs.ErrNotExist`), `Count` reports it as empty and complete (`Size{}`), not as unread. Its ancestors then drop its bytes without becoming `≥`, as on a fresh run, where it wouldn't be there at all. An unreadable folder counts as spec 0008 counts one: `≥0 B`. The spec's criterion is updated to say this (see Changes).

### Size cells

`sizeCell(path)` adds these rules to its existing ones:

- **Finished size** (in `m.sizes`): shown as now. A spinner follows it if `path` is an ancestor of an active job, or at or beneath an active job that hasn't started (whose `m.sizes` values are still the old ones).
- **Old value** (in `m.stale`, not yet in `m.sizes`): shown with a spinner while its job is active, or with `≥` while it's paused, as the spec says.
- **Neither:** as now.
- **Paused, not started:** a finished size at or beneath a paused job that hasn't started, or above a paused job, is shown with `≥`, like `m.stale`.
- `jobsAt(jobs, path)` reports both whether a job covers `path` and whether `path`'s value there is old (beneath an unstarted job, or above any job); `sizeCell` calls it for `active` and for `paused`.
- `scan.Within(path, dir)` is exported for these path checks, and `sizeSortValue` falls back to `m.stale`, so sorting by size doesn't move refreshed folders while they're recounted.
- **Running totals:** `m.running` is consulted only for paths with no old value, so a refreshed folder never shows a running total.

### Keys

`r` and `R` are handled in `Update`'s key switch. `columnKey` keeps `r` and adds a `"R"` case that does nothing, so `R` does nothing in column mode.

## Changes

- `internal/scan/count.go`:
  - `Size.Partial` becomes `Size.Unread`, with a `Partial()` method; frames count unread entries.
  - `Links` maps each ID to a folder index and gains `Forget(dir string)`.
  - When `count`'s root listing fails with `fs.ErrNotExist`, the root's size is `Size{}`.
- `internal/scan/count_test.go`: existing tests use `Unread`. New tests cover `Forget`, recounting a subtree after `Forget` (hard links inside and outside it), and a missing root.
- `internal/tui/tree.go`:
  - `node.stale`, `node.relisting`, `node.removed`.
  - `relist(folder) tea.Cmd`, `markStale(folder)`, `relistStale(folder)`; `setEntries` merges into the existing children.
  - `expand` relists a stale folder.
  - `flatten` adds the spinner to a relisting folder's tail.
- `internal/tui/sizes.go`:
  - `job`; `active`, `paused`, `run`, and `stale` replace `resumeQueued`.
  - `startCounting`, `applyProgress`, and `toggleCounting` work on the queue, with new `finish(job)`, `continueCounting()`, and `forgetWithin(sizes, dir)`.
  - New `refreshSizes(path)` and `jobsAt(jobs, path)`.
  - `sizeCell` follows the rules above.
  - Uses of `size.Partial` become `size.Partial()`.
- `internal/tui/tui.go`:
  - `r`/`R` in `Update` call new `Model.refreshFolder(n)`, which marks the folder stale, relists it, and calls `refreshSizes`.
  - `loadedMsg` accepts relists; a root read error quits only before the first listing.
  - `listedNear` gains the removed-node rule (`replacement`).
  - `pathLine` shows the root's relisting spinner.
- `internal/tui/spinner.go`: `busy()` includes relisting folders and active jobs.
- `internal/tui/resize.go`: `columnKey` swallows `R`.
- `internal/tui/sort.go`: `sizeSortValue` uses an old size while one is being recounted.
- `internal/tui/help.go`: under "Other", `{"r", "refresh folder"}` and `{"R", "refresh everything"}`.
- Tests: new `internal/tui/refresh_test.go`; `help_test.go` updated for the new entries. Four existing tests sent counter reports after counting had finished, or a stopped report without Esc, which the queue doesn't expect. They now send the report the real flow would: after `R` (`TestColumnLayoutSurvivesUpdates`, `TestResortsAsValuesArrive`), before counting finishes (`TestFooterFits80Columns`), or after Esc (`TestCountingFooter`, `TestRootTotal`). `TestResumeCounting` checks the queued resume through `active` instead of `resumeQueued`. No assertion is loosened.
- `README.md`: a Usage paragraph on `r`/`R`, what's kept, and stopping with Esc.
- `docs/specs/0014-refresh/spec.md`: the "no longer exists or can't be read" criterion says a folder that's gone counts as empty (`0 B`) and an unreadable one as in spec 0008 (`≥0 B`), instead of `—`.
- `.changes/unreleased/`: `changie new --kind Added --body "Press r to refresh the selected folder, or R to refresh everything, keeping the view as it is."`

## Interface

- New keys `r` (refresh folder) and `R` (refresh everything) outside column mode; `R` does nothing in column mode.
- After startup, a root that can't be read no longer quits: the listing shows why. Startup errors are unchanged.
- `scan.Size.Partial` (an internal package) becomes `Unread` plus `Partial()`.
- No flags, exit codes, or `--help` text change.

## Testing

Most UI tests use the existing helpers: `open` and `drain` over a temp-folder fixture for end-to-end runs, and synthetic `loadedMsg`/`progressMsg` messages for exact states. What was reread is checked from the messages `drain` returns: the folders in `loadedMsg`s, and the folders in each report's `Done`. No package variable is replaced for this. The tests are in `internal/tui/refresh_test.go` unless noted.

Scope:
- `r` on a folder: change the fixture inside and outside it, refresh, drain. The folder's listing and sizes change; outside rows and sizes don't. The messages show nothing outside it was listed or counted.
- `r` on a file refreshes its parent; `r` on a top-level file refreshes the root.
- `R` from any cursor position refreshes everything.
- In column mode, `r` restores defaults and `R` changes nothing (`resize_test.go`).

Result:
- **Fresh-run equivalence:** add, remove, rename, resize, and touch files in a folder; refresh it; drain. Compare the rendered view with a new model opened on the same fixture with the same expansions and sort.
- **Ancestor delta:** synthetic progress with known sizes; `r` on a subfolder; its final `Done` changes ancestors and the root total by exactly the difference, without `Count` being called on them.
- **Kept state:** expanded folders stay expanded and are relisted; new entries are collapsed and in sorted order; removed ones are gone; `own` settings are kept.
- **Sort, widths, hidden columns, and help panel** are unchanged (compare the fields before and after).
- **Cursor:** stays on a surviving entry at the same screen row; moves to the next surviving sibling, else the previous one, else the folder; also when its parent folder is removed.
- **Missing or unreadable:** refreshing a folder deleted on disk shows the reason row and `0 B`, and its ancestors drop its size; a permission-denied folder (Unix only, skipped as root) shows `≥0 B`; a deleted root shows the reason in place of the entries, doesn't quit, and recovers on `R` after the folder is recreated.
- **Hard links** (`count_test.go` and Unix TUI test): a file linked inside and outside the folder counts once in every total after refresh, matching a fresh run.
- **Collapsed subfolders:** a collapsed subfolder isn't relisted until expanded (call counter), but its size is recounted.

While refreshing:
- **Old values stay:** with a blocked fake counter, old entries and sizes render with the spinner on the folder, its subfolders, and ancestors; no running total appears (render comparison at a fixed size, with `NO_COLOR`).
- **Footer** shows `counting: N items`.
- **Input:** cursor, expand/collapse, `.`/`>`, sort keys, column mode, `?`, and `q` all work during a refresh. Each completes in `Update` without waiting on the counter (the fake counter stays blocked).
- **Esc:** stops the refresh; finished values stay and unfinished ones show `≥old`. Esc again resumes, and only unfinished folders are recounted (call counter).
- **Stopped count:** after Esc, `r` counts only that folder; the footer goes back to `counting stopped` when it finishes; Esc during it pauses it, Esc again resumes everything. `R` on a stopped count counts everything.
- **Superseding:** a second `r` on the same folder, a folder inside it, a folder containing it, or `R` cancels the old job's context and starts the new one with no wait (the fake counter records cancellation). The result matches a single refresh.
- **Unrelated folders:** `r` on two unrelated folders runs both; each matches what it would be alone.
- **During the initial count:** `r` during the initial count ends with totals equal to a fresh run's: nothing double-counted, including hard links.
- **Quit** during a refresh returns `tea.Quit` at once.

General:
- **Performance:** a 100,000-entry synthetic tree; refresh a 10-entry folder. Only that folder is relisting and its job is the one running (`TestRefreshSmallFolderInLargeTree`). `BenchmarkRefreshSmallFolderLargeTree` measures the four updates up to its new values showing, alongside the existing large-tree benchmarks.
- **Read-only:** the existing read-only fixture check (modification and access times unchanged) also runs across a refresh.
- **Regression:** the whole existing suite passes, with only the `Partial` field change.
- **Help panel** lists `r` and `R` (`help_test.go`); the README is checked in review.

## Risks

- **Job queue.** The queue with superseding and pausing is the subtle part: a mistake double-counts or leaves `≥` behind. The fresh-run comparison tests are the guard. They should cover each of the job-relation cases (same, inside, containing, unrelated, and with a paused count) as well as the plain one.
- **Old values as lower bounds.** When a refresh is stopped, its old values are shown with `≥` as the spec says. After deletions an old value is really an upper bound, so the mark can mislead. Worth revisiting in the spec if it confuses.
- **Cost of invalidating.** Moving entries from `m.sizes` to `m.stale` walks every finished folder on the UI goroutine: about a millisecond per 100,000 folders. `Forget` walks every recorded file ID; that runs on the counter goroutine, because on Windows it can be millions of IDs.
- **Windows memory.** On Windows each file ID costs about 4 bytes more (one per file), so roughly 54 MB per million files rather than 50. That's within spec 0008's figure being approximate.
- **Removed-node bookkeeping.** `removed` is only set by `mergeEntries`; cursor recovery relies on it being set before `refresh()` runs in the same `Update`.
- **Relists in flight.** A folder whose parent drops it while its own relist is in flight gets a message for a detached node. That message is ignored because the node isn't reachable, and `mergeEntries` doesn't relist dropped children.
