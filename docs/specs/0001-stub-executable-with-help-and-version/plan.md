# 0001. Stub executable with help and version: plan

- **Spec:** [spec.md](spec.md)
- **Created:** 2026-12-02

## Constraints

- [ADR 0002](../../decisions/0002-use-go-as-the-implementation-language.md): Go, one module, `cmd/<name>/` layout, `CGO_ENABLED=0` cross-compilation.
- [ADR 0003](../../decisions/0003-use-bubble-tea-for-the-tui-and-the-standard-flag-package-for-arguments.md): arguments parsed with the standard `flag` package in `cmd/hedgecut`, before any UI starts; flags only, no subcommands. Bubble Tea isn't used yet, since there is no UI.
- Constitution, *Terminal user interface*: help and version go to standard output with exit `0`; startup errors go to standard error with a non-zero exit; tested by exit code and output.
- Constitution, *Go* language rules: `gofmt`/`goimports`, `go vet`, `go test -race`, and linters for ignored errors, non-exhaustive switches, and nil dereferences.
- No new ADR needed: no dependencies are added, the version scheme below uses the Go toolchain's standard behavior, and GitLab CI follows from where the repository is hosted and only runs the checks AGENTS.md already defines. The build/release ADR that ADR 0002 calls for must keep VCS stamping enabled (no `-buildvcs=false`) for release versions to show.

## Approach

A single `main` package in `cmd/hedgecut`. `main` calls `run(args, stdout, stderr) int` and exits with its result, so all behavior is testable in-process without a subprocess or real terminal.

`run` builds a `flag.FlagSet` with `ContinueOnError`, defines one bool flag, `version`, and silences the flag set's own output (`SetOutput(io.Discard)`), so the program decides what goes where:

- `flag.ErrHelp` (from `-h`, `-help`, `--help`): print usage to stdout, return `0`.
- Any other parse error (unknown option): print `hedgecut: <error>` and `Run 'hedgecut --help' for usage.` to stderr, return `2` (the conventional usage-error code, matching `flag.ExitOnError`).
- `--version`: print the version line to stdout, return `0`.
- Otherwise, with or without positional arguments: print usage to stdout, return `0`. Positional arguments are accepted and ignored, so bare `help`/`version` are just paths.

Usage text is a hand-written constant rather than `PrintDefaults` output, because `PrintDefaults` shows single-dash names (`-version`) and omits the implicit `-h`/`--help`. With two options, a hand-written block is shorter and clearer; a test keeps it in step with the defined flags.

**Version:** read from `runtime/debug.ReadBuildInfo()`'s main module version, printed as `hedgecut <version>`. Since Go 1.24, `go build` stamps the main module version from VCS: a clean checkout at tag `v1.2.3` reports `v1.2.3`; an untagged or dirty checkout reports a pseudo-version (`v0.0.0-…-<hash>`, `+dirty` suffix when modified); `go run` and builds outside a VCS checkout report `(devel)`. All of these identify a development build. No `-ldflags` stamping is needed. The version lookup is a small function taking the version string, so formatting is unit-tested without a real build.

## Changes

- `go.mod`: new, module `gitlab.com/tokenshift/hedgecut` (matching the repository's remote), `go` directive from the current toolchain. No requirements.
- `cmd/hedgecut/main.go`: package doc comment, `main`, `run`, usage text, version lookup.
- `cmd/hedgecut/main_test.go`: tests below.
- `.golangci.yml`: new, golangci-lint v2 config enabling the constitution's minimum linters (`errcheck`, `exhaustive`, `govet` with `nilness`) on top of the defaults, and `gofmt`/`goimports` formatters, so the AGENTS.md checks have something to run.
- `.gitlab-ci.yml`: new. Runs on merge requests and on pushes to the default branch (`workflow: rules`), with three jobs:
  - `test` (image `golang:1.27`): `go build ./...`, `go vet ./...`, `go test -race ./...`. The race detector needs cgo, which the Debian-based image provides.
  - `lint` (image `golangci/golangci-lint:v2.15`): `golangci-lint fmt --diff` and `golangci-lint run ./...`. The image tag matches the locally installed version so CI and local results agree.
  - `cross-build` (image `golang:1.27`, `parallel: matrix` over `GOOS` ∈ {linux, darwin, windows} × `GOARCH` ∈ {amd64, arm64}): `CGO_ENABLED=0 go build ./cmd/hedgecut`. Build only, no artifacts; publishing binaries is release work, out of scope.
- `AGENTS.md`: change "CI runs the same checks" to name `.gitlab-ci.yml`, so agents know where to keep them in step.
- `.gitignore`: new, ignores the `hedgecut`/`hedgecut.exe` binary that `go build ./cmd/hedgecut` drops in the repository root. Untracked files make the Go toolchain stamp `+dirty` on the version, so a stray binary would spoil the next tagged build.
- `README.md`: add a short *Usage* section (`hedgecut --help`, `hedgecut --version`; browsing isn't implemented yet), as the constitution requires for user-facing changes.

## Interface

```
hedgecut [options] [path...]
```

| Invocation | stdout | stderr | Exit |
| --- | --- | --- | --- |
| `-h`, `-help`, `--help` | usage | nothing | `0` |
| `--version` (also `-version`) | `hedgecut <version>` | nothing | `0` |
| no arguments, or only paths | usage | nothing | `0` |
| unknown option | nothing | `hedgecut: flag provided but not defined: -x` and `Run 'hedgecut --help' for usage.` | `2` |
| any, if writing to stdout fails (e.g. closed pipe) | partial or nothing | `hedgecut: writing output: <error>` | `1` |

Usage text names the program, gives a one-line description, shows the invocation form, and lists `-h, --help` and `--version`. Flags must precede paths (standard `flag` behavior).

## Testing

All tests call `run` with `bytes.Buffer` writers, are table-driven where cases share a shape, and run in parallel.

| Acceptance criterion | Test |
| --- | --- |
| `--help` / `-h`: usage on stdout, nothing on stderr, exit `0` | Cases `-h`, `-help`, `--help`: assert exit `0`, empty stderr, stdout contains `hedgecut`, the description, `hedgecut [options] [path...]`. |
| Usage lists every supported option | Test walks the flag set (`VisitAll`) and asserts each flag's `--name` appears in the usage text, plus `-h, --help`. Requires extracting flag-set construction into a function the test can call. |
| `--version`: one line with `hedgecut` and version, exit `0` | Assert exit `0`, empty stderr, stdout is exactly one line starting `hedgecut `. |
| Release build shows release version | Unit test: version formatting given `v1.2.3` yields `hedgecut v1.2.3`. The tag→version mapping is Go toolchain behavior; verify once by hand during implementation (tag a scratch clone, `go build`, run `--version`). |
| Non-release build shows a development version | Unit test: `(devel)` and a pseudo-version are printed as-is (non-empty, no failure). |
| (Plan detail) Output write failure exits `1` with an error on stderr | `TestOutputWriteFailureExitsOne` with a failing stdout writer. |
| Unknown option: error naming it and `--help` hint on stderr, nothing on stdout, non-zero exit | Case `--bogus`: exit `2`, empty stdout, stderr contains `-bogus` and `--help`. |
| No arguments: same usage as `--help`, exit `0` | Assert stdout equals the `--help` stdout, empty stderr, exit `0`. |
| Path arguments behave as no arguments | Cases: an existing directory (`t.TempDir()`), a nonexistent path, several paths; each output equals the no-argument output. |
| Bare `help` / `version` are paths | Cases `help`, `version`: output equals the no-argument output (not the version line). |
| No terminal takeover; no file changes | `run` only writes to the given writers; the path case on `t.TempDir()` asserts the directory is still empty afterward. Terminal takeover can't happen because nothing in the package touches the terminal (no UI dependency yet). |
| Builds for Windows/macOS/Linux × amd64/arm64 without a C toolchain | The `cross-build` CI job builds all six targets with `CGO_ENABLED=0`. Run the same loop locally once during implementation, before CI first runs. |

Then the AGENTS.md checks: `go build ./...`, `go vet ./...`, `go test -race ./...`, `golangci-lint fmt --diff`, `golangci-lint run ./...`. Check `.gitlab-ci.yml` with GitLab's CI Lint (`glab ci lint`) before pushing, and confirm the pipeline passes on the first merge request.

## Risks

- **Release versions depend on build settings.** VCS stamping needs a clean checkout at the tag with `git` available, and is skipped by `-buildvcs=false` or source archives without `.git`; those builds would show `(devel)`. Any untracked, non-ignored file in the checkout makes it `vX.Y.Z+dirty`. The release ADR needs to account for this, or switch to `-ldflags -X` stamping.
- **CI can't be verified locally.** The pipeline only proves itself on GitLab; the first push may need fixes (runner availability, image tags).
- **CI's Go and linter versions are pinned by hand** (`golang:1.27`, `golangci-lint:v2.15`) and can drift from `go.mod` and contributors' local installs; bump them together.
- **No-arguments behavior is temporary.** When the tree view lands, no arguments will open the UI instead of printing usage, which changes the exit/output contract; the spec already says so.
