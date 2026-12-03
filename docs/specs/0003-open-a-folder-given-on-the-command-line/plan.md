# 0003. Open a folder given on the command line: plan

- **Spec:** [spec.md](spec.md)
- **Created:** 2026-12-03

## Constraints

- [ADR 0002](../../decisions/0002-use-go-as-the-implementation-language.md): Go, standard library first.
- [ADR 0003](../../decisions/0003-use-bubble-tea-for-the-tui-and-the-standard-flag-package-for-arguments.md): arguments are parsed by the standard `flag` package. It already handles `--` and stops at the first non-flag argument, which is what the spec asks for.
- [ADR 0004](../../decisions/0004-keep-a-changelog-generated-by-changie-from-per-change-fragments.md): one `Added` changelog fragment.
- Constitution, Terminal UI rules: argument and path errors go to stderr before the screen is taken over, with a non-zero exit.

No new ADR. The change stays inside `cmd/hedgecut` and doesn't add a dependency or a new CLI-wide contract: it fills in the `[path...]` form that spec 0001 already defined.

## Approach

The no-argument case becomes the one-argument case with an argument of `.`, so both run through the same code.

1. `run` checks the positional arguments after parsing flags. Two or more is an argument error. An empty string is too. Both write `hedgecut: <message>` to stderr and return `2`, like unknown options. Otherwise the argument is `flags.Arg(0)`, or `.` if there isn't one.
2. `runUI(arg, …)` keeps its current order. It checks for a terminal first, then opens the folder, then starts the program. The `os.Getwd` call is replaced by `openFolder(arg)`.
3. `openFolder(arg)` returns the root path to show, the open folder, and an error:
   - `filepath.Abs(arg)` resolves the argument against the current folder and cleans it. It doesn't resolve symlinks, so the root shows the path the user gave, and `.` gives the same path as the old `Getwd` call. If `Abs` fails, which happens only when the current folder can't be found, the error stays `cannot read the current folder: <reason>`.
   - `os.Open(path)` follows links. If it fails with `fs.ErrNotExist`, the error is `<path> does not exist`. Any other failure goes through the existing `folderError`: `cannot read <path>: <reason>`.
   - `dir.Stat()` checks the opened target. If it isn't a folder, the file is closed and the error is `<path> is not a folder`.

   Errors name the absolute path, which is the same path the UI would show as the root.

`internal/tui` and `internal/scan` don't change. A hidden folder given as the argument is opened like any other, because `scan` filters only the entries inside it.

## Changes

- `cmd/hedgecut/main.go`
  - `run`: handle the argument count and an empty argument as described, and pass the argument to `runUI`.
  - `runUI`: take the argument and call `openFolder` instead of `os.Getwd`.
  - `openFolder`: the new signature and the checks above.
  - Usage text: replace "With no path, lists the current folder." with "With no path, lists the current folder; with one path, lists that folder. Comparing several paths isn't supported yet." Keep the `hedgecut [options] [path...]` line that spec 0001 requires.
  - Package doc comment: describe the new behavior.
- `cmd/hedgecut/main_test.go`: replace `TestPathArgumentsPrintUsage` and extend the `openFolder` tests (see Testing).
- `README.md`, Usage section: add `hedgecut <folder>   # list that folder` and a sentence about it.
- `.changes/unreleased/`: `changie new --kind Added --body "Open a folder given on the command line: hedgecut <folder>."`

## Interface

| Invocation | stdout | stderr | Exit |
| --- | --- | --- | --- |
| `hedgecut <folder>`, interactive terminal | UI | nothing after restore | `0` on quit |
| `hedgecut <path>`, no terminal | nothing | `hedgecut: an interactive terminal is required` | `1` |
| `hedgecut <missing>` | nothing | `hedgecut: <abs path> does not exist` | `1` |
| `hedgecut <file>` | nothing | `hedgecut: <abs path> is not a folder` | `1` |
| `hedgecut <unreadable>` | nothing | `hedgecut: cannot read <abs path>: <reason>` | `1` |
| `hedgecut ""` | nothing | `hedgecut: path is empty` + `--help` hint | `2` |
| `hedgecut a b …` | nothing | `hedgecut: only one path is supported` + `--help` hint | `2` |
| `hedgecut -- -name` | as for a path `-name` | | |
| No arguments, `--help`, `--version`, unknown options | unchanged | unchanged | unchanged |

The `--help` hint is the same `Run 'hedgecut --help' for usage.` line that unknown options get.

## Testing

`run` tests use the existing `runWith` helper, which has no terminal. `openFolder` tests use `t.TempDir()` fixtures and run in parallel, except for the one that needs `t.Chdir`.

| Acceptance criterion | Test |
| --- | --- |
| Opens the given folder as root; spec 0002 behavior holds | `openFolder(dir)` returns `dir` and an open folder whose `scan.List` contains the fixture's entries. The UI is unchanged and already covered by spec 0002's `tui` tests. Check `run`'s wiring by hand once in a real terminal, with a relative path and an absolute one. |
| Relative paths resolved and cleaned | A non-parallel test calls `t.Chdir(tmp)`. `openFolder` on `sub`, `./sub/`, and `sub/../sub` each return `filepath.Join(tmp, "sub")`, and `..` returns `filepath.Dir(tmp)`. `tmp` is compared after `filepath.EvalSymlinks`, because the macOS temp directory is itself a symlink and `Getwd` may return either form. |
| Absolute paths cleaned | `openFolder(dir + "/./sub//")` returns `filepath.Join(dir, "sub")`. |
| Symlinks to folders followed; root is the given path | Skipped where symlinks can't be created. Given `link → real/`, `openFolder(link)` returns the `link` path, and listing it shows `real`'s entries. |
| Hidden folder listed | `openFolder(dir/.hidden)` succeeds, and listing it shows its visible entries but not its hidden ones. |
| `.` same as no arguments | In the `t.Chdir` test, `openFolder(".")` returns the same path as `os.Getwd()`. `run` with no arguments uses `.` by construction. |
| Missing path | `openFolder(dir/gone)` returns an error equal to `<dir/gone> does not exist`. |
| Not a folder | `openFolder(file)` returns an error equal to `<file> is not a folder`. |
| Unreadable folder | Existing `chmod 000` test, updated for the new signature. |
| Empty path | `runWith("")`: exit `2`, empty stdout, stderr contains `path is empty`. |
| `--` before a path starting with `-` | `runWith("--", "-old")` reports the terminal requirement (exit `1`), not an unknown option. |
| No terminal | `runWith(dir)`, `runWith("help")`, and `runWith("version")` each exit `1`, with empty stdout and stderr saying a terminal is required. |
| Two or more paths | `runWith(dir, dir)` and `runWith(dir, missing, ".")`: exit `2`, empty stdout, stderr contains `only one path is supported`. |
| No arguments, `--help`, `--version`, unknown options unchanged | Existing tests pass. |
| Nothing created, modified, or deleted | Add `{dir, dir}` and `{""}` to `TestDoesNotTouchFilesystem`'s cases. Without a terminal no run reaches `openFolder`, which only opens and stats; checked in review. |
| README and `--help` updated | The `--help` test checks for the new "with one path" sentence. The README is checked in review. |

Then run the AGENTS.md checks (`go build ./...`, `go vet ./...`, `go test -race ./...`, `golangci-lint fmt --diff`, `golangci-lint run ./...`), and a local `CGO_ENABLED=0` build for every target.

## Risks

- **Windows paths aren't tested in CI.** `filepath.Abs` handles drive-relative forms (`C:foo`) and UNC paths, but CI runs tests only on Linux. Check by hand on Windows if possible, including a junction as the argument.
- **macOS temp-directory symlink.** `/var` is a link to `/private/var`. The relative-path test has to allow for either form, or it will fail locally while passing on Linux.
- **Error wording varies by OS.** The "does not exist" and "is not a folder" messages are written by Hedgecut, so they're the same everywhere. The "cannot read" reason comes from the OS and isn't checked word for word.
