# 0015. Move the root: plan

- **Spec:** [spec.md](spec.md)
- **Created:** 2026-12-08

## Constraints

- [ADR 0002](../../decisions/0002-use-go-as-the-implementation-language.md), Go: background work stays goroutines cancelled through `context`.
- [ADR 0003](../../decisions/0003-use-bubble-tea-for-the-tui-and-the-standard-flag-package-for-arguments.md), Bubble Tea: the tree, sizes, and jobs change only in `Update`; listing, details, and counting report only through messages.
- [ADR 0004](../../decisions/0004-keep-a-changelog-generated-by-changie-from-per-change-fragments.md), Changie: one `Added` fragment.
- Constitution Principles I, II, and IV; Terminal UI rules (keys in the help panel, mouse for what's on screen, no reliance on color).

No new ADR: the change stays inside the existing tree, job, and message design.

## Approach

The root is `m.tree`, a `node` with `parent == nil` and `depth == -1`. Moving the root replaces `m.tree` and re-links nodes; nothing new is needed to list, look up details, count, or refresh, since all of that already works on any folder node by path.

**Focusing in (`]`).** Target `f` is `m.hiddenTarget()` (the cursor's folder, or its file's folder); nothing happens if `f == m.tree` or the cursor is on `..`. Then:

- `f.own` becomes the setting that keeps what it shows: `show` or `hide` if `f.showsHidden(m.showHidden)` differs from `m.showHidden`, else `inherit`. Then `f.parent = nil`, and every loaded node beneath `f` has its depth shifted so `f` is at `-1` (`shiftDepth`, a walk of loaded nodes only).
- `m.tree = f`, `f.expanded = true`; if `f.state == notLoaded` (or `stale`), `expand(f)` lists it, which shows `Loading…` as when expanding.
- Results for nodes outside the new tree are ignored: `loadedMsg` and `detailsMsg` handlers check `m.attached(folder)` (walking `parent` up to `m.tree`, O(depth)). Detached nodes are then unreachable and garbage-collected. `ListAt` and `Lookup` aren't cancellable, but each call is one folder or one chunk of 100 entries, so at most a few stray reads finish.
- Sizes: `m.sizes`, `m.stale`, and `m.running` drop every path not `scan.Within` the new root, and `m.links.Retain(f.path)` (new, the complement of `Forget`) drops hard-link records outside it.
- Jobs: a job within `f` is kept. A job containing `f` (e.g. the first count of the old root) is replaced in the same list (active or paused) by one job for `f` with `started: true`, so its sizes aren't set aside and counting resumes beneath `f` from what's finished, as resuming after Esc does. Its `before` is `m.stale[f.path]` (zero if absent). Other jobs are dropped. If `m.run` is dropped or replaced, it's cancelled. `applyProgress` copies only `Done` and `Running` paths within `m.tree.path`, and calls `finish(j)` only if `j` is still in `active` or `paused`; otherwise a cancelled run that finishes anyway would walk `filepath.Dir` up from a path outside the root forever.
- The cursor stays on its node if it's still listed; if it was on `f`, it moves to `f`'s first entry (the normal `m.cursor == nil` fallback in `refresh`, changed to skip `..`).

**Looking out (Backspace, `[`, Enter or double-click on `..`).** Nothing happens if `filepath.Dir(m.tree.path) == m.tree.path` (`/`, `C:\`, `\\server\share\`), or before the root is first listed (as with refresh). Otherwise `climb()`:

- `old := m.tree`. A new node `p` for `filepath.Dir(old.path)` with `depth -1`, `expanded`, `state: ready`, and `children: []*node{old}`. `old` gets `parent = p`, `entry.Name = filepath.Base(old.path)`, and its subtree depths shift by one. `old` stays expanded. `p.own` is `inherit`; `old.own` keeps meaning what it did, since `p` inherits the global setting.
- `m.tree = p`, then `relist(p)`. Because `p` is `ready` with one child, `relist` sets `relisting`, keeping `old` on screen with the progress indicator on the path line, and `setEntries` later merges the listing into it by name and kind, keeping `old` with all its state and looking up its details along with its siblings'. This reuses the refresh path end to end.
- If the parent can't be read, the existing `loadedMsg` error branch makes `p` `failed` and clears its children. For a folder reached by climbing, `old` is kept: `p.climbedFrom` holds `old` until `p` is listed successfully (`setEntries` clears it), and the error branch restores it as `p`'s only child and looks up its details, which `detailsMsg` now accepts for a `failed` folder. `flatten` renders a `failed` folder's reason row followed by its children (for every other failed folder, the children are empty, so nothing changes there). Keeping this on the node, not the model, keeps it right when several climbs (a path click) are in flight.
- Counting: `m.active` gets a job `{path: p.path, started: true}` appended, not set aside and not `Forget`ting links, so `scan.Count` takes `old`'s finished sizes from `done` and counts only `p`'s other entries; hard links already counted in `old` stay counted once. Appended last, it runs after any active job beneath it has finished. If counting is stopped (all jobs paused), the parent job is still active, so it runs alone, as the spec requires.
- A paused job beneath the parent, e.g. the stopped count of `old`, must not be counted into the parent's run. `startCounting` adds every other unfinished job `k` within the job's path to its `done` clone with `k`'s current base size (`k.before` once started, else `m.stale[k.path]` or `m.sizes[k.path]`, as `startCounting` would take it). The parent's total then includes that base; when `k` resumes and finishes, `finish(k)` adjusts the parent by the difference, as it already does for every ancestor. `sizeCell` already marks the parent `≥` while `k` is paused (`jobsAt` finds a paused job beneath it).
- `scan.Count`: when the root can't be listed, its total still includes the folders in `done` directly beneath it. That gives an unreadable parent `old`'s total as a lower bound (`Unread: 1`), and changes nothing for refresh, which sets aside every size beneath the folder it counts.
- The cursor stays on its node; `refresh` already keeps it on the same screen row. If it was on no entry (`..`, or `old` was empty), it moves to `old`.

**The `..` row.** `m.up` is one sentinel `node` (`entry.Name ".."`, not a folder) owned by the model. `refresh` prepends `listRow{node: m.up, depth: 0}` to `flatten`'s rows unless the root is at the top. Since it's outside `flatten`, sorting and both hidden toggles never touch it, it isn't dimmed (it isn't `Hidden`), and an empty root still gets its `(nothing to show)` row beneath it. `tableRow` leaves its cells blank. With the cursor on it, `press` handles only movement and Enter (climb); Right, Left, `]`, `>`, and `r` do nothing (`hiddenTarget` returns nil for it, and `>`/`r`/`]` skip nil). The default cursor (`m.cursor == nil` in `refresh`) is the first entry row after `..`; with no entry (an empty root), it stays unset and Home or Down still reach `..`, since `press` starts from row 0 when there's no cursor. `busy` ignores `..`, whose details are never looked up, so it doesn't keep the indicator ticking. A double-click on it climbs; its Name has no marker, so a marker click can't hit it.

**Path click.** In `click`, `y == 0` hits the path line. If `displayName(m.tree.path) == m.tree.path` (not quoted), the target is the shortest proper ancestor `a` (walking `filepath.Dir`) whose display width is greater than `x`; clicks past the last ancestor's text (the root's own name, the total, the symbol), past the shown part of a path cut to fit, or on a quoted path do nothing. `pathParts` (split out of `pathLine`) gives the shown path. Climbing to `a` calls `climb()` until `m.tree.path == a`, batching the commands: each intermediate folder is listed as the parent of the one below it, with only the chain between them expanded, and each gets its parent job, which run in order.

**Column mode.** `columnKey` treats `[`, `]`, and `backspace` as column-mode keys that do nothing (as it does `R`), so they don't fall through.

## Changes

- `internal/tui/root.go` (new): `focus()`, `climb()`, `climbTo(path)`, `activate(n)`, `clickPath(x)`, `shiftDepth`, `attached`, `pruneOutside` (sizes, stale, running, links, jobs), `queued`, `forgetOutside`, `atTop`.
- `internal/tui/tree.go`: `node` gains `climbedFrom`, cleared by `setEntries`.
- `internal/tui/spinner.go`: `busy` ignores `..`.
- `internal/tui/tui.go`: `Model` gains `up *node`; `pathLine` split into `pathParts`; keys `]`, `[`, `backspace`; Enter and double-click on `..`; `y == 0` click; `loadedMsg`/`detailsMsg` ignore detached folders and keep `climbedFrom` on a failed climb; `refresh` prepends `..` and skips it for the default cursor; `tableRow` blanks `..`; `hiddenTarget` returns nil on `..`, and `>`/`r` handle nil.
- `internal/tui/tree.go`: `flatten` renders a failed folder's children after its reason row.
- `internal/tui/sizes.go`: `startCounting` adds placeholders for unfinished jobs beneath the job, through `baseSize`, which also replaces its own computation of `before`; `applyProgress` filters to the root and skips `finish` for dropped jobs.
- `internal/tui/resize.go`: `columnKey` swallows the root keys.
- `internal/tui/help.go`: under Folders, `]` "make root", `Backspace/[` "go up", `Enter on ..` "go up"; under Mouse, `double-click ..` "go up" and `click path` "go up to it".
- `internal/scan/count.go`: `Links.Retain(dir)`; an unlistable root includes `done` folders directly beneath it.
- `README.md`: a paragraph on moving the root in and up, the `..` row, the path click, what's kept, and that what's outside the new root is let go and reread when moving back up.
- `.changes/unreleased/`: `Added` "Move the root into a folder or up to its parent without restarting."

## Interface

No command-line, exit code, or output-format change. New keys: `]` (make the folder the root), Backspace and `[` (move the root up); new mouse actions: double-click `..`, click an ancestor in the path line.

## Testing

Tests in `internal/tui/root_test.go` use the existing fixture and helpers (`fixture`, `press`, `pressed`, `send`), feeding keys and messages and checking the model and rendered output, as the refresh tests do; `internal/scan/count_test.go` covers the two `scan` changes.

Focusing in:

- `TestFocusMakesFolderRoot`: `]` on a folder: path line shows its path and total; its entries are at depth 0, unindented in the render.
- `TestFocusMakesFolderRoot` also: `]` on a nested file applies to its folder; `TestFocusOnTopLevelFileDoesNothing`.
- `TestFocusOnLinkUsesItsFolder`: `]` on a link to a folder applies to its containing folder.
- `TestFocusReusesWhatsListed`: focusing an expanded, counted folder issues no `ListAt` or `Lookup` commands (no commands returned besides animation), keeps its expanded subfolders and their own hidden settings, and shows the same sizes; with counting under way beneath it, counting continues (`TestFocusKeepsCountingBeneath`).
- `TestFocusListsUnlistedFolder`: focusing a never-expanded folder shows `Loading…` then its entries.
- `TestFocusMakesFolderRoot` also checks the cursor: on an entry beneath it stays; on the folder it moves to its first entry.
- `TestFocusKeepsCountingBeneath`: focusing during the first count cancels it and counts the new root on from there; afterwards `m.sizes`, `m.stale`, and `m.running` hold nothing outside, and a `loadedMsg`/`detailsMsg` for an outside folder changes nothing.

Looking out:

- `TestClimbShowsParent`: Backspace and `[`: the parent is the root, the old root is an expanded folder in its sorted place, nothing beneath it is listed or counted again (job's `done` holds its sizes; no `ListAt` for it).
- `TestClimbCountsHardLinksOnce`: after counting finishes, the parent's total equals a fresh count of the parent, including with a file hard-linked inside and outside the old root.
- `TestClimbUsesGivenPath`: a root given through a symbolic link climbs to the link's folder, not the target's parent.
- `TestClimbAtTopDoesNothing`: at `/` (and, by `filepath.Dir` table test, `C:\` and `\\server\share\` on Windows) nothing happens and there's no `..` row.
- `TestClimbToUnreadableParent`: parent without read permission (Unix only, skipped when running as root): reason row beneath `..`, then the old root unchanged; parent total is the old root's with `≥`; climbing again works.
- `TestClimbCursor`: on `..` or an empty old root, the cursor moves to the old root, which stays expanded; `TestClimbShowsParent` checks it stays on its entry otherwise.

The `..` row:

- `TestUpRow`: present at top whatever the sort (sorted by each column, ascending and descending); absent at the top of paths; Name `..`, other cells blank.
- `TestUpRowClimbs`: Enter and a double-click go through `activate`, which climbs on `..` and toggles a folder otherwise.
- `TestUpRowIgnoresOtherKeys`: Right, Left, `]`, `>`, `r` on `..` change nothing.
- `TestUpRowIgnoresHiddenToggles`: both toggles leave it shown and undimmed; an empty root renders `..` then `(nothing to show)`.
- `TestUpRowReachable` and `TestCursorKeys`: the cursor starts on a real entry; Up from the first entry, Home, Page Up, the wheel, and a click reach `..`.

Mouse:

- `TestPathClickClimbs`: clicking an ancestor's name climbs to it with only the chain expanded; clicking the root's name, its total, or past the path does nothing.

View settings:

- `TestMoveKeepsViewSettings`: sort, widths, hidden columns, show-hidden setting, and help panel unchanged after `]` and Backspace; name scroll clamped.
- `TestHiddenRootFollowsSettingsOnceBeneath`: a hidden root given on the command line stays listed while root; after climbing with hidden entries off, it's hidden and the cursor moves to the nearest visible entry.

While work is under way:

- `TestClimbWhileCountingStopped`: after Esc, Backspace counts only the parent's other folders; the old root's job stays paused, the parent shows `≥`; Esc resumes it and the parent's total ends correct.
- `TestMovingAgainCancelsWithoutWaiting`: during the parent's listing and counting, keys act at once (every `Update` returns without waiting); `]` then works at once, and results for what it discards are ignored.
- `TestRefreshAfterClimb`: `r` and `R` act within the new root.

General:

- `TestRootKeysInColumnMode`: `]`, `[`, Backspace do nothing in column mode.
- `TestMoveInLargeTree`: with a synthetic tree of 100,000 listed entries (built through `loadedMsg`s, as `TestRefreshSmallFolderInLargeTree` does), `]` and Backspace return without reading the old root's entries again.
- `TestFocusLetsGoOfOutside`: after `]`, no node outside is reachable from the model (walk `m.tree`), and the maps hold only paths within it; repeated `]`/Backspace don't grow them beyond the tree.
- `TestMoveIsReadOnly`: fixture modification times, contents, and access times unchanged after moving in and out (as `TestRefreshIsReadOnly`).
- Existing tests for specs 0002 to 0014 pass, updated only where the new `..` row shifts rows: expected views gain the `..` row (`upRow`), with the height raised by one where the entries shown were the point; screen-row indexes and click rows move down one; `TestCursorKeys` expects indexes one higher and Up, Home, and Page Up reaching `..`; tests that pressed Home to reach the first entry press Down after it. The `names` and `order` helpers leave out the `..` row, which `root_test.go` checks. Clicks on the path line that expected nothing (`TestClicksOutsideEntriesIgnored`, `helpActions`) now click the total, since a click on an ancestor climbs; climbing tests start in a subfolder of a temporary folder, so they never read outside it.
- `TestHelpListsRootKeys`: help panel contains the new entries; README checked in review.

`scan`:

- `TestLinksRetain`: records outside the folder are forgotten, inside kept.
- `TestCountUnreadableRootKeepsDone`: an unlistable root's total is the sum of its `done` children, with `Unread: 1`; a missing root still counts as empty.

## Risks

- **Existing tests and the `..` row.** Most fixtures have a root that isn't the top of the filesystem, so every render and every test that assumes the first row is the first entry shifts by one. Expect many mechanical updates; helpers that find rows by name keep this small.
- **Hard links across the new root's edge.** Focusing in keeps sizes counted while the wider tree was the root. A file hard-linked inside and outside the new root, first met outside, isn't counted in the new root's total, where a fresh run of that folder would count it. Spec 0008 already lets the attribution depend on counting order; refreshing the new root (`R`) recounts it as a fresh run would.
- **Mount points.** Climbing from a root that's a mount point (e.g. `/Volumes/X` to `/Volumes`) includes the old root's total in the parent's, because `Count` takes it from `done` before checking the device. A fresh run of the parent would show it as `—` and leave it out. Left as is; `R` gives the fresh-run result.
- **Stray reads after focusing in.** Uncancellable `ListAt`/`Lookup` calls already started for folders outside finish in the background and are ignored. They're bounded (one folder or one 100-entry chunk each), so this costs little.
- **Re-linking depths.** `depth` is stored per node, so every loaded node beneath a moved folder is touched on each move. With 100,000 nodes this is a few milliseconds; if it shows up in `TestMoveInLargeTree`, depth can be computed from the parent chain instead.
