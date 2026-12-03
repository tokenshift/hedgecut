# 0002. List the current folder: plan

- **Spec:** [spec.md](spec.md)
- **Created:** 2026-12-02

## Constraints

- [ADR 0002](../../decisions/0002-use-go-as-the-implementation-language.md): Go, one module, `cmd/hedgecut` stays thin, code in `internal/`, `CGO_ENABLED=0` builds for every target.
- [ADR 0003](../../decisions/0003-use-bubble-tea-for-the-tui-and-the-standard-flag-package-for-arguments.md): Bubble Tea v2 (`charm.land/bubbletea/v2`) and Lip Gloss v2 (`charm.land/lipgloss/v2`). UI state changes only in `Update`, background work reports through messages, and arguments are parsed with `flag` before the UI starts. The tree pane is our own component, not a Bubbles widget.
- Constitution, *Terminal user interface*: startup errors go to stderr before the screen is taken over; nothing is printed while the UI runs; the terminal is restored on exit; the UI is keyboard first, handles resizes, and doesn't rely on color; it is tested by feeding messages to the model and comparing `View` output at fixed sizes.
- Constitution, *Sane defaults, changed interactively*: folders first, hidden entries off, and name order are hard-coded defaults, with no flags for them.
- Principles I, II, IV: the folder is read in the background, read only once (one directory read, no recursion and no per-entry stat), and never modified.
- No new ADR is needed. The only new modules are the ones ADR 0003 chose, plus `github.com/charmbracelet/x/term`. Bubble Tea already depends on x/term, so it is promoted from indirect to direct and adds nothing to the build.

## Approach

**Startup (`cmd/hedgecut`).** `run` keeps its flag handling. `--help`, `--version`, unknown options, and path arguments behave as before (path arguments still print usage). With no arguments, `run`:

1. Checks that stdin and stdout are terminals (an `*os.File` for which `term.IsTerminal(f.Fd())` is true). If not, it writes `hedgecut: an interactive terminal is required` and returns `1`. The check is needed because Bubble Tea would otherwise open `/dev/tty` on its own when stdin isn't a terminal.
2. Calls `os.Getwd`, then `openFolder(path)`, which opens the folder with `os.Open`. On failure it writes `hedgecut: cannot read <folder>: <reason>` and returns `1`. `folderError` builds that message, naming the path once by unwrapping any `*fs.PathError`. If `Getwd` itself fails, which macOS does for a folder with no permissions, there is no path to name, so the message says `the current folder`. A deleted current folder fails at `Getwd`, and permission denied fails at `Open`. Both happen before the screen is taken over, and opening is a single cheap call.
3. Runs `tea.NewProgram(tui.New(path, dir))`. If `Run` returns an error, or the final model reports a read error, `run` writes it to stderr (after Bubble Tea has restored the terminal) and returns `1`. Otherwise it returns `0`.

The no-argument path lives in `runUI`, so `run` stays focused on flags. `run` gains a `stdin io.Reader` parameter so the terminal check can be tested with non-file readers and writers.

**Reading (`internal/scan`).** `scan.List(dir *os.File) ([]Entry, error)` calls `dir.ReadDir(-1)` once. It drops hidden entries and sorts the rest: folders before non-folders, then by `strings.ToLower(name)`, with ties broken by the raw name so the order is deterministic.
- `Entry` is `{Name string; IsDir bool}`.
- `IsDir` comes from `DirEntry.IsDir()`, which is false for symlinks and junctions. Links therefore sort as files and are never followed, with no extra call.
- An entry is hidden if its name starts with `.`. On Windows it is also hidden if `FILE_ATTRIBUTE_HIDDEN` is set on `DirEntry.Info().Sys().(*syscall.Win32FileAttributeData)`. On Windows those attributes come from the directory read itself, so no extra call is made.
- The Windows check lives in `hidden_windows.go`, with a `hidden_other.go` counterpart that has the `!windows` build tag.

**UI (`internal/tui`).** One Bubble Tea model:

- State: `root` (absolute path), `dir`, `entries`, `loaded`, `err`, `width`, `height`, `offset` (index of the first visible entry).
- `Init` returns a command that runs `scan.List(dir)`, closes `dir`, and returns a `loadedMsg{entries, err}`. Bubble Tea runs commands off the UI goroutine and recovers panics in them, which covers ADR 0003's worker-panic consequence. Quitting doesn't wait for the command; the read is abandoned when the process exits.
- `Update`:
  - `tea.WindowSizeMsg` stores the size and clamps `offset`.
  - `loadedMsg` stores the result. On error it records `err` and returns `tea.Quit`.
  - `tea.KeyPressMsg`:
    - `q` and `ctrl+c` return `tea.Quit`.
    - `up`/`down` move `offset` by 1, `pgup`/`pgdown` by a screenful, and `home`/`end` jump to the first or last screenful.
    - `offset` is always clamped to `[0, max(0, len(entries)-rows)]`, where `rows = max(0, height-2)`.
- `View` returns a `tea.View` with `AltScreen` set and these lines:
  1. The root path.
  2. Rows: `Loading…` before the result arrives, `(nothing to show)` for an empty list, otherwise `rows` entries starting at `offset`. Each entry is indented two spaces, and folders get a trailing `/`.
  3. A footer. When entries are cut off it starts with `↑N ↓M` (counts above and below). It always lists the keys: `↑/↓ pgup/pgdn home/end scroll · q quit`.

  Rows below the last entry are left blank, so the footer stays on the bottom line. The joined lines are rendered through `lipgloss.NewStyle().MaxWidth(width).MaxHeight(height)`, so small terminals truncate cleanly. Lip Gloss pads every line to the block's width, so view tests ignore trailing spaces. `View` returns empty content until the first `WindowSizeMsg` arrives. No colors are used, so `NO_COLOR` is honored trivially.
- `displayName(s)` returns `s` unchanged if it is valid UTF-8 and every rune is printable (`unicode.IsPrint`). Otherwise it returns `strconv.Quote(s)`, which escapes control characters, newlines, and invalid bytes. It is applied to entry names and the root path.
- `Err()` exposes the read error so `run` can report it after the program exits.

## Changes

- `cmd/hedgecut/main.go`:
  - The no-argument path opens the UI as described above.
  - `run` takes `stdin`.
  - The usage text gains the line `With no path, lists the current folder.`
  - The package comment drops "Only --help and --version are implemented so far".
- `cmd/hedgecut/main_test.go`: pass `stdin`. Replace the no-arguments-prints-usage test with the terminal-required test. Path-argument tests compare against `--help` output instead of the no-argument output.
- `internal/scan/scan.go`, `hidden_windows.go`, `hidden_other.go`, `scan_test.go`: new.
- `internal/tui/tui.go`, `tui_test.go`: new.
- `go.mod`/`go.sum`: add `charm.land/bubbletea/v2`, `charm.land/lipgloss/v2`, and `github.com/charmbracelet/x/term`.
- `README.md` *Usage*: running `hedgecut` with no arguments lists the current folder, with the keys to scroll and quit.
- `docs/specs/0001-.../spec.md`: no edit. Spec 0002 already records that it replaces 0001's temporary no-argument criterion.

## Interface

| Invocation | Stdout | Stderr | Exit |
| --- | --- | --- | --- |
| `hedgecut` in a terminal | the UI (alternate screen), then nothing | nothing on a normal quit | `0` |
| `hedgecut` without a terminal on stdin or stdout | nothing | `hedgecut: an interactive terminal is required` | `1` |
| `hedgecut` in an unreadable or deleted folder | nothing | `hedgecut: cannot read <folder>: <reason>` | `1` |
| `hedgecut`, folder read fails after the UI starts | nothing after restore | `hedgecut: cannot read <folder>: <reason>` | `1` |
| `hedgecut <path...>`, `--help`, `--version`, unknown options | unchanged from spec 0001 | unchanged | unchanged |

Keys in the UI: `q`/`Ctrl+C` quit; `↑`/`↓`, `PgUp`/`PgDn`, and `Home`/`End` scroll.

## Testing

`scan` tests build fixtures in `t.TempDir()`. `tui` tests construct the model directly, send it messages, and compare `View().Content` with expected strings at fixed sizes. `cmd/hedgecut` tests call `run` with buffers. All tests run in parallel.

| Acceptance criterion | Test |
| --- | --- |
| Opens a tree view rooted at the current folder's absolute path | `tui`: after `WindowSizeMsg` and `loadedMsg`, the first line is the root path. `run`'s wiring (Getwd → open → program) is checked by hand once in a real terminal. |
| Every immediate entry once, name only, nothing deeper | `scan`: a fixture with files and folders, one folder containing a file, yields exactly the immediate entries. `tui`: rendered rows match. |
| Folders marked with a trailing `/`; no color | `tui`: folder rows end in `/` and file rows don't; rendered output contains no ANSI escape sequences. |
| Folders first, each group sorted case-insensitively | `scan`: names such as `b/ A/ c a B` sort to `A/ b/ a B c`, and a case-only tie (`a`, `A`) sorts deterministically. |
| Hidden entries not listed | `scan`: `.hidden` file and `.git/` folder are excluded. `scan` (Windows only, build-tagged): a file with the hidden attribute set via `syscall.SetFileAttributes` is excluded. |
| Symlinks listed by name, not followed, no folder marker, sorted with files | `scan` (skipped where symlinks can't be created): a link to a folder has `IsDir == false` and sorts among the files. |
| Odd names escaped; layout intact | `tui`: `displayName` cases for a newline, `\x1b`, and invalid UTF-8 return quoted, single-line strings; a rendered view with such a name has the expected line count. |
| Empty or only-hidden folder shows a message | `scan`: an only-hidden fixture yields no entries. `tui`: an empty `loadedMsg` renders `(nothing to show)`. |
| Loading indicator; quit works during loading | `tui`: before `loadedMsg`, the view shows `Loading…`, and `q` returns `tea.Quit`. |
| Overflow: screenful, more-indicator, scroll keys, bounds, keys shown | `tui`: 50 entries at height 10. Check the initial view (`↓42`); `down`, `pgdown`, `end`, `up`, `pgup`, and `home` each move `offset` as specified; `up` at the top and `down` at the bottom don't move; the footer lists the keys. |
| Stays in bounds on resize | `tui`: after `end` at height 10, a resize to height 30 clamps `offset` so the last entry is on the last row. |
| Quit keys shown; `q`/`Ctrl+C` exit `0`; terminal restored | `tui`: footer contains `q quit`; `q` and `ctrl+c` return `tea.Quit`. Exit `0` follows from `run` returning `0` when `Run` succeeds without a read error. Terminal restore is Bubble Tea's guarantee, checked by hand once (quit, `Ctrl+C`, and `kill -TERM`). |
| Resize, including tiny sizes, without crashing | `tui`: views at 1×1, 5×2, and 80×3 produce no more lines than the height and no line wider than the width; no panic. |
| Nothing written to stdout/stderr while running | By construction: `tui` and `scan` take no writers and never print. `run` writes to stderr only after `Run` returns. Checked in review. |
| No terminal → error on stderr, no takeover, non-zero | `run` with no arguments and buffers for stdin/stdout: exit `1`, empty stdout, stderr names the terminal requirement. |
| Unreadable or deleted folder → error before takeover | Test `openFolder` (split into a helper that takes a path) directly. A nonexistent path, and a `chmod 000` folder (skipped on Windows and when run as root), each return an error that names the path. The order in `run` (open before `tea.NewProgram`) is checked in review. |
| Path arguments print usage, exit `0`, no UI | Existing table test, now comparing against `--help` output. |
| No files created, modified, or deleted | Existing filesystem test, plus a `scan` test that the fixture's entries and modification times are unchanged after `List`. |
| `--help`, `--version`, unknown options unchanged | Existing 0001 tests, still passing. |
| README and `--help` updated | `--help` test checks for the new usage line. The README is checked in review. |

Then run the AGENTS.md checks: `go build ./...`, `go vet ./...`, `go test -race ./...`, `golangci-lint fmt --diff`, and `golangci-lint run ./...`. Also run a local `CGO_ENABLED=0` build for all six targets, which also compiles the Windows-only hidden-attribute code.

## Risks

- **Windows behavior isn't exercised in CI.** CI cross-builds for Windows but runs tests only on Linux, so neither the hidden-attribute check nor the junction-as-file behavior is tested there. Verify by hand on Windows once if possible.
- **Huge folders.** `ReadDir(-1)` loads and sorts all entries before anything shows. For folders with millions of entries this can take seconds, during which the UI shows `Loading…` with no count. Principle I asks for progress, but this spec only requires a loading indicator. Streaming batches can come with the crawler.
- **Bubble Tea v2 is new** (v2.2.0 at the time of writing). Use the v2 API (`tea.View`, `tea.KeyPressMsg`, `View.AltScreen`), not v1 examples.
- **Signal handling.** Terminal restore on `SIGTERM` relies on Bubble Tea's signal handling. If the manual check finds a gap, it is a bug to fix in this feature, not a later one.
