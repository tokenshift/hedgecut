# 0013. Help panel: plan

- **Spec:** [spec.md](spec.md)
- **Created:** 2026-12-07

## Constraints

- [ADR 0002](../../decisions/0002-use-go-as-the-implementation-language.md): Go, standard library only; no new dependency.
- [ADR 0003](../../decisions/0003-use-bubble-tea-for-the-tui-and-the-standard-flag-package-for-arguments.md): whether help is open is UI state on `Model`, changed only in `Update` from key and mouse messages. No new messages, commands, or background work.
- Constitution, Terminal UI rules: every key discoverable in the UI (this feature is how); no flag or startup configuration; meaning carried by text and bold/faint, not color, so it survives `NO_COLOR`; tested by feeding events and comparing rendered output at fixed sizes.
- Principle I: help changes only what `View` draws and where clicks land; it never touches counting, listing, or details.
- Principle IV: nothing in this feature reads or writes the filesystem.

No new ADR: this stays inside ADR 0003's model and adds no dependency or contract.

## Approach

**State.** `Model` gets one field, `helpOpen bool`. `?` toggles it in `Update`'s main key switch. `columnKey` doesn't handle `?`, so it falls through in column mode too and column mode is untouched. Esc keeps its current meanings.

**Contents.** A new `help.go` holds the panel's text as data: two `[]helpGroup` tables, `listHelp` and `columnModeHelp`, where `helpGroup` is a heading and a list of `helpEntry{key, desc}`. Groups for the listing: Moving, Folders, Hidden entries, Sorting, Other (Esc, `c`, `?`, `q`/Ctrl+C), and the mouse split into Mouse, Mouse on columns, and Mouse on footer, so no group is much taller than the others. Column mode: one Column mode group, `?` included. `Model.helpGroups()` picks the table by `columnMode` and renders it, so entering or leaving column mode switches the contents.

**Layout.** `packHelp(groups, width, height)` returns the panel's lines and whether everything fit:

- Each group renders as its heading (bold) followed by `key  desc` lines, the key column padded to the group's widest key, descriptions faint. A panel column is as wide as the widest rendered line plus a 3-cell gutter; `k = max(1, width / columnWidth)` columns fit.
- Groups are placed in order, top to bottom, starting a new column when the next group doesn't fit under `height`. A group is split only if it's taller than `height` on its own.
- The layout is computed once per update, in `refresh`, and kept in `Model.help`, so `rows()`, `View`, and click handling don't repeat it.
- Unbounded: try `height` from the tallest group upward and keep the first that uses at most `k` columns. That gives the shortest panel.
- Bounded (take-over): place at the given `height` until `k` columns are full; if entries are left over, the last line becomes `…`.

The panel is a rule line, `─── help ` followed by `─` to the width, then the packed lines. The rule separates it from the listing without color.

**Where it goes.** `rows()`, the listing's row count, loses the panel's height only when the panel is docked:

- `helpHeight()` is the panel's height (rule included), from `Model.help`, or 0 when closed.
- **Docked:** when `m.height - headerLines - 1 - helpHeight() >= 5`, `rows()` returns that, and `View` draws the panel between the last listing row and the footer.
- **Take-over:** otherwise `rows()` returns the closed-panel count (`m.height - headerLines - 1`). The listing is laid out and scrolled as though the panel were closed, so PgUp/PgDn, wheel scroll, and cursor-follow behave exactly as with help closed, and closing help shows that listing as-is. `View` draws the path line, then the bounded panel in the `m.height - 2` rows below it, then the footer.

Opening the docked panel shrinks `rows()`; `refresh` already scrolls only as far as needed to keep the cursor in view. Closing grows it; `refresh` keeps the cursor's screen row, except that its existing clamp pulls the listing down when the end of the list comes into view, which keeps the listing free of blank rows below its last entry. That's the one gap from the spec's criterion; see Risks.

**Mouse.** `Update` computes `inHelp(y)`: docked, the panel's rows; take-over, everything between the path line and the footer. Clicks and wheel events on those rows are ignored before any other handling. The wheel currently ignores `Y`, so this adds a check there. Listing clicks already use `rows()`, so they're bounded correctly when docked. In take-over, `inHelp` covers the header rows too, so no heading or border click reaches the hidden listing.

**Footer.** `View` builds the footer from status and a reminder only:

Its parts are joined by ` · ` (`footerSep`):

- the indicator;
- `countText()`, when counting or stopped;
- the scroll position, when scrolled (`↑3 ↓10`);
- the reminder: `? help · q quit` (`? close help · q quit` while open), or, in column mode, the selected column's name (with ` (hidden)`) then ` · ? help · esc done`.

`keyHelp`, `columnKeyHelp`, `indicatorKeys`'s `(./>)`, and `countKeys`'s `(esc)` go: those keys are now in the panel. That also lets the footer fit 80 columns: with `hidden: off`, a six-digit item count, and a three-digit scroll position it's about 70 cells. The footer's click handling gets one more target, `? help`/`? close help`, found by its start offset the way `onCountText` is now. The two existing offsets are recomputed from the new separators.

## Changes

- `internal/tui/help.go` (new):
  - `helpEntry`, `helpGroup`, `listHelp`, `columnModeHelp`, and `helpGroup.lines()`.
  - `Model.helpGroups()`, `packHelp`, `joinColumns`, `Model.helpContent()`, `Model.helpHeight()`, `Model.helpTakesOver()`, `Model.helpLines(height)`, `Model.inHelp(y)`.
  - `Model.footerParts()` (the footer's parts and which one is the help toggle) and `Model.onHelpToggle(x)`.
- `internal/tui/tui.go`:
  - `Model.helpOpen`, and `Model.help`, the panel's lines, set in `refresh`.
  - `Update`: `?` toggles it; clicks and wheel events where `inHelp(y)` are dropped; footer click on the reminder toggles it.
  - `rows()` subtracts the docked panel's height.
  - `View` draws the panel docked or taken over, and the new footer.
  - `keyHelp` and the `(./>)` hint removed.
- `internal/tui/sizes.go`: `countKeys` removed.
- `internal/tui/resize.go`: `columnKeyHelp` removed; `columnHelp` returns just the name and ` (hidden)`.
- Existing tests that compare footers or click footer offsets (`tui_test.go`, `hidden_test.go`, `sizes_test.go`, `spinner_test.go`, `resize_test.go`, `style_test.go`) get the new footer text and offsets. Tests that checked the footer listed a key (`.`/`>`, the sort keys, column mode's `s`, and the footer key list in `mouse_test.go`) now check the help panel lists it instead. No assertion is loosened.
- `cmd/hedgecut/main.go`: the usage text gains `Press ? while running to show keys and mouse actions.`, with a test in `main_test.go`.
- `README.md`: Usage gains a paragraph on `?`, clicking `? help`, the panel staying open while you work, and taking over short terminals. Mentions of the footer's `(./>)`/`(esc)` hints, if any, are updated.
- `docs/specs/0013-help-panel/spec.md`: the closing criterion is reworded to say the entry keeps its screen row unless the list's end comes into view (see Risks).
- `.changes/unreleased/`: `changie new --kind Added --body "Press ? to show every key and mouse action in a help panel beneath the listing."` and `changie new --kind Changed --body "The footer shows status and a short reminder instead of a list of keys."`

## Interface

- New key `?` (both outside and in column mode); new footer click target `? help` / `? close help`.
- The footer's text changes as described above.
- `hedgecut --help` gains one line. No flags, exit codes, or error messages change.

## Testing

All in `internal/tui` (`help_test.go`, new) except where noted. They use the existing helpers (`send`, `key`, `press`, `pressAll`) at fixed sizes.

Opening and closing:

- `?` opens: the panel's rule appears just above the footer, and the listing has `rows()` fewer rows by the panel height. `?` again restores the earlier view exactly.
- Left-clicking `? help` in the footer opens, and clicking `? close help` closes. The footer reads `? close help` while open.
- In column mode, `?` toggles the panel and column mode stays on with the same selected column.
- With the panel open, Esc stops and resumes counting (outside column mode) and leaves column mode (in it); the panel stays open both times.

Not interrupting:

- A table of every key from specs 0002–0012, plus representative clicks (row, marker, heading, border drag, doubled border, footer indicator, count text) with coordinates inside the listing. Each runs on two models, one with the panel open, and the resulting `Model` state (cursor, expanded folders, sort, hidden settings, widths, hidden columns, name scroll, column mode, counting) must match.
- Clicks and wheel events on panel rows change nothing.
- Open then close from a state with every kind of state set: the rendered view is identical to before.
- Cursor near the bottom: opening scrolls just enough to keep it in the last listing row. Mid-list: closing keeps it on the same screen row. At the list's end: closing fills the listing as the reworded criterion says.
- With counting in progress, `progressMsg`, `frameMsg`, and `detailsMsg` while the panel is open update the footer and the listing (or, in take-over, the state shown after closing) as with it closed.

Contents:

- Outside column mode, the panel contains every listing key and mouse action the spec names. In column mode it contains every column-mode key and none of the listing-only groups. Toggling `c` with the panel open switches the contents in the next view.
- Every `helpEntry.key` appears in `README.md`'s Usage section (read from the repository, which hermetic tests allow).
- Golden render at 120×40 and 80×40, with `NO_COLOR` styling stripped: headings, keys, descriptions, and the rule are present and readable as text. A styled render checks headings are bold and descriptions faint.

Footer:

- Footers outside column mode and in column mode, closed and open, contain no key lists beyond the reminder.
- At 80 columns with counting at 123,456 items and scrolled `↑100 ↓999`, the footer is not cut off.

Sizes:

- At 160 columns the panel uses more columns and fewer rows than at 80; groups aren't split when they fit.
- Resizing with the panel open (wide → narrow → short → tall) relays it with no panic, every line within the width, and the header and rows aligned.
- At heights where docking would leave 4 listing rows, the panel takes over: no header or rows drawn; path line and footer kept. With 5 rows left it docks. Keys pressed during take-over (Down, Right, `1`) show their effect once it closes, identical to the same keys with help closed.
- At a height too short for every entry even after take-over, the panel's last line is `…` and the entries before it are in order.

General:

- Opening and closing help returns no command (`cmd == nil` apart from the spinner's tick), so nothing is read from disk.
- A 100,000-entry tree: `BenchmarkHelpToggleLargeTree`, alongside spec 0012's `BenchmarkColumnChangeLargeTree` (benchmarks, since tests can't depend on timing).
- The existing suite still passes, with only the footer expectations updated.
- `cmd/hedgecut`: `--help` output contains the new `?` line.

## Risks

- **Closing at the list's end.** Keeping the entry's screen row exactly would leave blank rows below the last entry, which the listing never does elsewhere. The plan keeps the existing clamp and rewords the spec's criterion to match. If the screen row matters more, `refresh` needs a special case for growing `rows()`.
- **Help drifting from the keys.** The help text is a table separate from the key handling, so a future key can be added without a help entry. The README test catches the README side; a test checking every key `Update` handles has an entry would need a hand-kept list of those keys, which is the same drift risk. Reviewers must check new keys against `help.go`.
- **Packing edge cases.** Very narrow terminals (narrower than one panel column) and very short ones need clipping that doesn't misalign the footer. The resize test sweeps sizes down to 1×1.
- **Footer test churn.** Many existing tests compare the footer text or click by footer offset; they all change in this one change.
