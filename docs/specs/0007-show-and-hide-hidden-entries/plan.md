# 0007. Show and hide hidden entries: plan

- **Spec:** [spec.md](spec.md)
- **Created:** 2026-12-04

## Constraints

- [ADR 0003](../../decisions/0003-use-bubble-tea-for-the-tui-and-the-standard-flag-package-for-arguments.md): settings change only in `Update`; no command-line flag (also the constitution's "Sane defaults, changed interactively"). No new dependencies.
- [ADR 0004](../../decisions/0004-keep-a-changelog-generated-by-changie-from-per-change-fragments.md): one `Added` fragment.
- Constitution, Terminal UI rules: keys shown on screen, mouse reaches both toggles, no meaning by color alone (faint, `•`/`◦`, and indicator text), tested by feeding events without a terminal.
- Constitution, Principle II: toggling reads nothing; folders are still read only when expanded.

No new ADR: this stays within ADR 0003 and the existing scan/TUI split.

## Approach

**Read once, filter in the view.** `scan.List` stops dropping hidden entries and marks them instead, with a new `Entry.Hidden` field set by the existing per-platform `isHidden`. The tree keeps every entry; whether a hidden one appears is decided when rows are built. So toggling never touches disk or returns a command, and a folder still loading simply follows whatever the setting is when its rows are next built. Details are looked up for hidden entries too, in the same chunks, so they're ready when shown.

**Settings.** The model holds `showHidden bool` (the setting everywhere, false at start). Each folder node holds `own setting`, one of `inherit`, `show`, `hide`. A folder's effective setting is its own, if set, else its parent's effective setting, the root's parent being the setting everywhere. `flatten` takes the effective setting of the folder it walks and passes each subfolder's down, skipping hidden children when it's false; a folder with no rows left shows `(nothing to show)`.

**`.` (or left-click on the indicator)** flips `showHidden` and resets `own` to `inherit` on every node in the tree, collapsed subtrees included.

**`>` (or right-click on the indicator)** targets the cursor's folder, or the folder containing the cursor's file or link (the root node for a top-level entry). It flips the target's effective setting; if the new value equals what the target would inherit, `own` becomes `inherit`, otherwise it becomes `show` or `hide`. With no cursor (empty root), it targets the root.

**Symbol.** A folder shows ` •` (own `show`) or ` ◦` (own `hide`) after its name and `/` when its own setting is set and differs from `showHidden`. For the root, the symbol follows the path on the first line, since the path is the root's name; when it has one, a long path is cut with `…` so the symbol stays on screen. The symbol is part of the row's tail with `/`, so truncation keeps both (`…/ •`), and it counts toward the widest Name text for sideways scrolling.

**Dimmed names.** The Name cell's text style is built up: folder style for folders, `Faint(true)` for hidden entries, `Reverse(true)` on the cursor row; the indentation and marker get only the reverse. This replaces the separate `folderStyle`/`cursorFolderStyle` branches in `nameCell`, and `cursorFolderStyle` is removed.

**Cursor.** Rows are rebuilt after every update as today. If the cursor's node is no longer in the rows after a toggle, the cursor moves to its nearest ancestor that is, if any; otherwise, using the previous rows, to the nearest entry still visible, searching outward from its old position (below first, then above, alternating). Offset and sideways scroll are then clamped as today.

**Footer.** The footer starts with the indicator `hidden: off` or `hidden: on`, then ` (./>) · `, then the scroll position and key help as today. A left or right click on the footer row within the indicator's cells toggles everywhere or for the selected folder. At narrow widths the footer is cut from the right as today, so the indicator stays visible longest.

## Changes

- `internal/scan/scan.go`: `Entry.Hidden`; `List` keeps hidden entries, marking them; doc comments updated (it no longer "leaves out hidden ones"). `hidden_*.go` unchanged.
- `internal/scan/scan_test.go`, `hidden_windows_test.go`: tests that hidden entries were omitted now check they're listed with `Hidden` set, and sorted among the rest.
- `internal/tui/tree.go`: `setting` type and `node.own`; `flatten` takes the effective setting and filters; helpers for a node's effective and inherited setting, flipping `>`'s target, and clearing every node's own setting.
- `internal/tui/tui.go`: `Model.showHidden`; `.` and `>` keys; left/right click on the footer indicator; cursor fallback in `refresh`; footer indicator; root symbol on the path line.
- `internal/tui/columns.go`: `nameCell` builds its style from folder, hidden, and selected, and adds the symbol to the tail; `listRow.width` includes the symbol.
- `internal/tui/hidden_test.go` (new): tests below. Existing tests updated for the footer indicator, through a `footer` test helper.
- `cmd/hedgecut/main_test.go`: `TestOpenFolderListsHiddenFolder` now expects the hidden child to be returned (marked), since the UI does the filtering; `TestHiddenRootListed` covers what's shown.
- `README.md`: Usage says hidden entries are left out by default, and covers `.`, `>`, the indicator's left and right clicks, dimmed names, and `•`/`◦`.
- `.changes/unreleased/`: one `Added` fragment, e.g. "Show or hide hidden files and folders everywhere with `.`, or in the selected folder with `>`."

## Interface

No commands, flags, exit codes, or errors change. New UI keys `.` and `>`, a clickable footer indicator (left and right click), and the footer gains the indicator ahead of the scroll position and key help.

`scan.List` (internal) now returns hidden entries, marked `Hidden`; its only callers are the TUI's root read and `ListAt`.

## Testing

Tests use temporary folder trees with hidden files and folders (dot names everywhere; the Windows hidden attribute in the existing Windows-only test), run returned commands, and feed messages back, as spec 0006's tests do.

| Acceptance criterion | Test |
| --- | --- |
| Hidden not shown at start | `TestHiddenNotShownAtStart`. |
| `.` shows hidden in every listed folder, sorted, with details | `TestDotShowsHiddenEverywhere`: root and an expanded subfolder both gain their dot entries in sorted place, with details after the lookups run. |
| `.` again hides | `TestDotShowsHiddenEverywhere`. |
| Immediate, no `Loading…`, nothing read | `TestToggleReadsNothing`: both keys and both clicks return no command, and no placeholder appears. |
| Folder loading during toggle follows the setting at load time | `TestToggleWhileLoading`. |
| First expand after showing shows hidden | `TestExpandWhileShown`. |
| `>` on folder toggles it and its subtree only | `TestGreaterTogglesSubtree`: a subfolder follows, and a sibling folder and the root are unchanged. |
| `>` on file/link applies to containing folder (root at top level) | `TestGreaterOnFileTargetsParent`, including a top-level file and an empty root. |
| Nearest own setting wins | `TestNestedOwnSettings`. |
| `>` back to inherited clears own | `TestGreaterClearsOwnWhenMatching`. |
| `.` clears all own settings | `TestDotClearsOwnSettings`, including a collapsed folder's. |
| `>` on collapsed folder records, doesn't read or expand | `TestGreaterOnCollapsedFolder`: no command, still collapsed, applies on expand. |
| Own setting kept across collapse/expand | `TestOwnSettingSurvivesCollapse`. |
| Left-click indicator = `.`; right-click = `>` | `TestIndicatorClicks`; clicks beside the indicator on the footer do nothing. |
| Indicator always shown, readable without color | `TestIndicatorText`: `hidden: off` and `hidden: on` in stripped footer text, at widths 60 and 25. |
| (all toggles change something) | `TestToggleReadsNothing` also checks each input has an effect. |
| Hidden names dimmed; bold kept for folders; `NO_COLOR`; cursor row | `TestHiddenNamesFaint`: hidden file and folder rendered with the composed styles, other columns unstyled; `TestNoColorKeepsAttributes` extended with a shown hidden entry; `TestCursorRowIsReversed` run on a hidden entry. |
| Symbol `•`/`◦` only when own differs from everywhere; updates; kept when truncated | `TestGreaterTogglesSubtree`, `TestGreaterOnFileTargetsParent` (root symbol on the path line), `TestNestedOwnSettings` (no symbol when own matches everywhere), `TestGreaterClearsOwnWhenMatching`, `TestDotClearsOwnSettings`, and `TestOwnSettingSymbolKeptWhenTruncated` (`…/ •`). |
| Key help includes `.` and `>` | `TestFooterShowsHiddenKeys`: the footer shows `(./>)` beside the indicator. |
| Expanded folders stay expanded across toggles, hidden ones restored | `TestToggleKeepsExpansion`. |
| Cursor stays on visible entry | `TestToggleKeepsCursor`. |
| Cursor on hidden entry moves to ancestor, else nearest | `TestCursorLeavesHiddenEntry`: inside a hidden folder with a visible ancestor (goes to it), inside a hidden top-level folder (goes to the next visible entry), and on a top-level hidden file (goes to the entry below). |
| Only-hidden folder: `(nothing to show)` or lists | `TestOnlyHiddenFolder`. |
| Scroll and sideways scroll in bounds, cursor visible | `TestToggleKeepsScrollInBounds`: long hidden name scrolled sideways then hidden; scrolled to the end then entries removed. |
| Hidden root listed whatever the toggle | `TestHiddenRootListed`: open a `.hidden` folder; listed with both settings. Spec 0003's existing test still passes. |
| Specs 0002–0006 hold with hidden not shown; with shown, as ordinary entries | Full existing suite, updated only for the footer indicator; `TestOnlyHiddenFolder` covers an empty folder with hidden shown. |
| Nothing modified | `scan` read-only test unchanged; no write paths added. |
| README | Checked in review. |

All of `go build`, `go vet`, `go test -race`, `golangci-lint fmt --diff`, and `golangci-lint run` pass.

## Risks

- **Detail lookups for hidden entries.** Folders with many hidden entries (e.g. a home folder) now get those entries' details looked up even while they're hidden. It's one metadata call each, in background chunks, so the UI isn't affected; looking them up only when first shown would add state for little gain.
- **Footer width.** The indicator and `(./>)` add about 20 cells, so on terminals narrower than about 80 columns the end of the key help, including `q quit`, is cut off. The indicator is kept first because it must stay clickable.
- **Cursor fallback order.** Searching the previous rows needs them kept until the new rows are built; easy to get wrong when the cursor's whole subtree disappears. `TestCursorLeavesHiddenEntry` covers both cases.
- **Symbol and truncation.** Adding ` •` to the tail makes truncation and the widest-name calculation depend on one more piece; `TestOwnSettingSymbol` and the existing truncation tests catch regressions.
