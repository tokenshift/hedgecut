# 0005. Prettification: plan

- **Spec:** [spec.md](spec.md)
- **Created:** 2026-12-03

## Constraints

- [ADR 0003](../../decisions/0003-use-bubble-tea-for-the-tui-and-the-standard-flag-package-for-arguments.md): styling uses Lip Gloss v2, already a direct dependency. No new dependencies.
- [ADR 0004](../../decisions/0004-keep-a-changelog-generated-by-changie-from-per-change-fragments.md): one `Changed` fragment.
- Constitution, Terminal UI rules: no meaning by color alone, honor `NO_COLOR`, adapt to width, rendering tested at fixed sizes without a terminal.

No new ADR: this stays within ADR 0003.

## Approach

All changes are in how `View` draws the table, in `internal/tui`.

**Borders.** The two-space `gap` between columns becomes ` │ ` (space, U+2502, space: 3 cells). `layout` counts the gap by display width, not bytes, so a wider gap is automatically subtracted from Name's width and the spec 0004 hiding order and 20-cell minimum still hold. A new `ruleRow(nameWidth, columns)` draws the line under the header: `─` (U+2500) across the indent, Name, and each column with its padding spaces, and `┼` (U+253C) where a separator crosses, so it spans exactly the width of a full row. With no detail columns it's a plain line the width of indent plus Name.

The `Loading…` and `(nothing to show)` messages and the blank filler rows below the entries are drawn through `tableRow` with empty cells, rather than as bare strings, so the separators run unbroken from the header to the footer. The extra rule line means `rows()` becomes `height-4`.

**Styles.** A few package-level Lip Gloss styles, applied to the text of a cell after it has been cut to fit and before padding (padding is already computed with `ansi.StringWidth`, which ignores escape codes, so alignment is unaffected):

| Element | Style |
| --- | --- |
| Folder path (top line) | bold, ANSI color 6 (cyan) |
| Column headings | bold |
| Folder names, including the `/` | bold, ANSI color 4 (blue) |
| Footer (scroll position and key help) | faint |
| Borders, files, links, other cells | unstyled |

Colors are ANSI basic colors 0–15, which terminals map through their theme, so they suit light and dark backgrounds. Blue for folders follows the `ls` convention.

**`NO_COLOR` and limited terminals.** `View` always emits the styled content. Bubble Tea's renderer already detects the terminal's color profile, including `NO_COLOR`, and downsamples the output: with `NO_COLOR` set or no color support it drops colors but keeps bold and faint. So no code checks `NO_COLOR` itself. A terminal that ignores bold or faint still shows the borders, the `/` marker, and the Type column.

## Changes

- `internal/tui/columns.go`:
  - `gap` becomes ` │ `; `layout` uses `ansi.StringWidth(gap)` and `ansi.StringWidth(indent)` instead of `len`.
  - New `ruleRow` and the `rule`/`cross` constants.
  - `nameCell` applies the folder style to the truncated name and its `/`.
- `internal/tui/tui.go`:
  - Styles for path, headings, and footer, applied in `View`.
  - `View` adds the rule line under the header, and draws messages and filler rows through `tableRow`.
  - `rows()` subtracts 4 instead of 3; its doc comment mentions the rule.
- `internal/tui/style_test.go` (new): tests for borders, the rule, and styles. Other tests in `tui_test.go` and `columns_test.go` are updated for the separators, the rule line, and one fewer row per screen.
- `go.mod`: `github.com/charmbracelet/colorprofile`, already required through Bubble Tea, becomes a direct requirement because the `NO_COLOR` test uses it.
- `.changes/unreleased/`: one `Changed` fragment, e.g. "The listing now has borders between columns, bold headings, and folders shown in bold and color."

## Interface

None. No commands, flags, exit codes, or errors change. The screen gains one line (the rule), so one fewer entry fits per screenful.

## Testing

Test helpers in `tui_test.go`: `assertView` compares `ansi.Strip` of the view, so layout tests check text only, and existing expected lines are updated for the ` │ ` separators and the rule line. Style tests compare against the package's styles' `Render` output rather than hard-coded escape sequences.

| Acceptance criterion | Test |
| --- | --- |
| Vertical line between adjacent columns, at the same position on every row | `TestBordersLineUp`: at widths with all columns, some hidden, and Name only, every line from the header through the last row has `│` at the same set of display positions (and none when Name is alone). |
| Horizontal line under the header, meeting the vertical lines | `TestRuleUnderHeader`: line 2 (stripped) is only `─` and `┼`, is as wide as the header row, and has `┼` exactly where the header has `│`. |
| No outer frame | `TestBordersLineUp` also checks that no row starts or ends with `│`, and the view has no line above the path or below the footer. |
| Borders line up on loading, empty, and message rows | `TestBordersLineUp` runs on a model still loading (`Loading…`), on an empty folder, with details still loading (`…` cells), and with fewer entries than rows (filler rows). |
| Headings bold | `TestHeadingStyles`: the header row's titles are rendered with the heading style. |
| Folder path bold and accent-colored, distinct from headings | `TestHeadingStyles`: line 1 is the root rendered with the path style, and the path and heading styles differ (path has a foreground color, headings don't). |
| Footer dimmed | `TestHeadingStyles`: the footer, with and without the scroll indicator, is rendered with the faint style. |
| Folder names bold and colored; links and files unstyled; no symbol | `TestFolderNameStyle`: a folder row contains the folder style's rendering of `name/`; file and link rows contain their names with no escape sequences; nothing precedes the folder name but the indent. |
| Truncated folder name keeps style and `/` | `TestFolderNameStyle`: a long folder name at a narrow width renders as the folder style applied to the truncated `…/` name. |
| Colors from the terminal's basic palette | `TestFolderNameStyle` and `TestHeadingStyles` assert the styles' foregrounds are ANSI basic colors (`ansi.BasicColor`). |
| `NO_COLOR` or no color: no color, bold and faint kept | `TestNoColorKeepsAttributes` (replacing `TestViewUsesNoColor` and `TestDetailedViewUsesNoColor`, which assert no escapes at all and no longer hold): the view written through a `colorprofile.Writer` with profile `ASCII` (what Bubble Tea selects for `NO_COLOR`) contains no color SGR parameters but still contains bold and faint. Also check, via `colorprofile.Env`, that `NO_COLOR=1` yields the `ASCII` profile, so the test pins the behavior it relies on. |
| Readable without bold or faint | Covered by the existing stripped-text tests: with all escapes removed, borders, `/`, and Type are all present. |
| Narrow terminal: spec 0004 hiding with borders counted | `TestLayoutDropsColumnsByPriority`: boundary widths for each hiding step recomputed for the 3-cell gap; it already asserts Name ≥ 20. `TestResizeShowsAndHidesColumns` updated likewise. |
| Resize redraws borders without misalignment | `TestBordersLineUp` after a `WindowSizeMsg` from wide to narrow and back; `TestViewFitsSmallTerminals` keeps checking that no line exceeds the width or height at tiny sizes. |
| Specs 0002–0004 still hold | Full existing suite passes, updated only for the separator, the rule line, and one fewer row per screen. |

All of `go build`, `go vet`, `go test -race`, `golangci-lint fmt --diff`, and `golangci-lint run` pass.

## Risks

- **Downsampling assumption.** The plan relies on Bubble Tea keeping bold and faint under the `ASCII` profile. The `NO_COLOR` test pins this, so a dependency upgrade that changes it fails CI rather than silently dropping attributes.
- **Ambiguous-width terminals.** Some East Asian locale settings render `│`, `─`, `┼` as two cells, which would break alignment. The listing already uses `…` and `—`, which have the same issue, so this adds no new class of problem.
- **Faint not supported.** Some terminals (notably older Windows consoles) ignore faint; the footer then just looks normal, which is acceptable.
- **Truncation with styles.** `ansi.Truncate` runs before styling, so escape codes can't be cut in half; keep that order if the code changes later.
