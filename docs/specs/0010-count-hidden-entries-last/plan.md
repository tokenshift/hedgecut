# 0010. Count hidden entries last: plan

- **Spec:** [spec.md](spec.md)
- **Created:** 2026-12-04

## Constraints

- [ADR 0002](../../decisions/0002-use-go-as-the-implementation-language.md): Go, standard library only; no new dependency.
- [ADR 0003](../../decisions/0003-use-bubble-tea-for-the-tui-and-the-standard-flag-package-for-arguments.md): untouched. The change is inside the counter, `internal/scan`, and the UI's messages don't change.
- Constitution, Principle II: what is counted stays the same, only the order changes.
- Constitution, Principle III: "hidden" is decided per platform exactly as for the listing (spec 0007).
- Constitution, Testing: tests are hermetic, and the order is checked with a fake folder lister, not timing.

No new ADR. This is an ordering detail inside existing decisions.

## Approach

`count` (in `internal/scan/count.go`) walks the tree depth first with an explicit stack. Each folder's items are taken in the order `list` returns them:
- On Unix, `os.ReadDir` order, which is sorted by name byte by byte, so dot names come first.
- On Windows, the filesystem's directory order.

Going into a subfolder happens when its turn comes among its folder's items, and the folder is finished before its next sibling starts. So putting hidden items last in each folder's list is enough to meet every ordering criterion:
- every non-hidden subfolder is finished before any hidden sibling is listed, in every folder at any depth, inside hidden folders too;
- a stable sort keeps the existing relative order within each group;
- a resumed run goes through the same `push`, so it follows the same order, and folders in `done` are still skipped;
- nothing is added or dropped, so every total, marking, and the item count stay the same.

1. `item` gains `hidden bool`, set by each platform's `list`, using the same rule as the listing:
   - on Unix, `isHidden(e)` on the `fs.DirEntry` that `list` already has;
   - on Windows, a dot name or `FILE_ATTRIBUTE_HIDDEN` in the attributes `parseRecord` already decodes.

   To keep the Windows rule in one place, `hidden_windows.go` gains `hiddenBy(name string, attrs uint32) bool`, which both `isHidden` and `parseRecord` call.
2. `push` in `count` sorts the listed items with `slices.SortStableFunc`, putting non-hidden before hidden.
   - This is O(n log n) comparisons on two booleans per folder and allocates nothing, which is negligible next to reading each entry's metadata.
   - Files are sorted along with folders. Their order doesn't matter, since each counts instantly, and leaving them in keeps the code to one line.

The UI is untouched. Whether hidden entries are shown never reaches the counter, so the order can't depend on it.

## Changes

- `internal/scan/count.go`: `item.hidden` field with a comment, and the stable sort in `push`. Expand `Count`'s doc comment: within each folder, hidden entries are counted after the others.
- `internal/scan/count_unix.go`: `list` sets `items[i].hidden = isHidden(e)`, before the `Info` error check, so an entry removed during listing is still ordered.
- `internal/scan/count_windows.go`: `parseRecord` sets `it.hidden = hiddenBy(it.name, attrs)`.
- `internal/scan/hidden_windows.go`: extract `hiddenBy` from `isHidden`, with no behavior change.
- `README.md`: in Usage's folder-sizes paragraph, add that hidden folders are counted after the visible folders beside them, so visible sizes show up sooner.
- Changelog fragment: `changie new --kind Changed --body "Hidden folders are now counted after the visible folders beside them, so the sizes you can see appear sooner."`

## Interface

No commands, flags, output formats, or exit codes change. `scan.Count`'s signature is unchanged. Only the order in which folders finish, and so the order in which sizes appear on screen, changes.

## Testing

Ordering tests use `countWith` with a fake `listFolder` that serves a fixed tree from a map and records each path it's asked to list. Counting goes into a folder exactly when it lists it, so the recorded order is the counting order. Every criterion maps to a test:

| Criterion | Test |
|---|---|
| Non-hidden subfolders finish before any hidden sibling is entered, in every folder at any depth, including inside hidden folders | `TestCountHiddenLast` (scan): fake root with items `.b/`, `a/`, `.c/`, `d/`, where `.b` holds `.x/` and `y/`, and `a` holds `.p/` and `q/`. Expected listing order: root, `a`, `a/q`, `a/.p`, `d`, `.b`, `.b/y`, `.b/.x`, `.c`. Progress reports are batched, so finishing order isn't observed directly. Counting finishes a folder before it takes the next item beside it, so the listing order implies the finishing order. |
| Windows hidden attribute orders like a dot name | `TestHiddenBy` (in `hidden_windows_test.go`): `hiddenBy` is true for a dot name and for `FILE_ATTRIBUTE_HIDDEN`, and false otherwise. `TestListMarksHiddenForCount` (Windows): a real folder with the attribute set on `secret` gives an `item` with `hidden` set from `list`. Built in CI only by cross-compiling (`GOOS=windows go vet ./...`, `go test -c`); run on Windows as a manual check. |
| Same relative order within each group as before | `TestCountHiddenLast`: the fake's non-hidden and hidden items appear in their given order within each group. `TestListMarksDotNamesHidden` (Unix, in `count_unix_test.go`): a real folder's dot entries come back from `list` with `hidden` set and the others without. |
| A visible folder's size still includes its hidden contents and finishes after them | `TestCountHiddenLast`: `a`'s size includes `.p`, and `a/.p` is listed before `a`'s next sibling `d`, so `a` finishes after it. The existing `TestCountSumsEverythingBeneath` with dot files is unchanged. |
| Order is independent of whether hidden entries are shown | The counter takes no display setting, which the unchanged `Count` signature shows. The existing tui test `TestSizesSurviveToggles` shows toggles start no counting. |
| Resuming follows the same order and skips finished folders | `TestCountHiddenLastOnResume`: cancel while listing `d`, then resume with the first run's `Done`. The second run lists root, `d`, `.b`, `.b/y`, `.b/.x`, `.c`, in that order, and never `a` or `a/q`. |
| Totals, markings, root total, and item count are unchanged | `TestCountHiddenOrderKeepsTotals`: on a real fixture with hidden and visible folders, an unreadable hidden folder, and dot files, every `Size` (bytes and `Partial`) and the final `Items` equal the expected values, which are computed independently of order. The existing `count_test.go` suite passes unchanged, including the hard-link and other-filesystem tests. |
| Specs 0002 to 0009 still hold | Full suite passes. |

## Risks

- **Windows is tested only by cross-compiling.** CI has no Windows runner, so the attribute path is compiled and vetted but not run. A manual run of `go test ./internal/scan` on Windows is needed before marking the spec done.
- **Hard-link attribution may move.** When a visible folder and a hidden one share a hard-linked file, the visible folder may now be the one charged. Spec 0008 already allows this, and no test depends on it.
- **Large hidden folders still hold the root total.** The root, and any visible folder holding a large hidden one, finish no sooner than before. That is inherent, since totals include hidden contents, and the spec accepts it.
