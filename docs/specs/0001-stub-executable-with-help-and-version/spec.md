# 0001. Stub executable with help and version

- **Status:** Ready
- **Created:** 2026-12-02

## Problem

Hedgecut has no code yet. Contributors and agents need a buildable, installable `hedgecut` executable to grow the real features from, and the build, test, lint, and release checks need something to run against. The smallest useful starting point is an executable that only answers the non-interactive questions any command-line tool must answer: how do I use it, and which version is this.

## Principles

- **III (standalone and portable):** the executable must build and run on Windows, macOS, and Linux across common architectures, with nothing else installed.
- **IV (explicit, previewed changes):** the stub must not read, create, modify, or delete anything on disk.
- **Terminal UI rules (constitution):** `--help` and `--version` write to standard output and exit `0` without starting the UI; invalid arguments produce a clear error on standard error and a non-zero exit, before anything takes over the screen.

## User stories

1. As a user who just installed Hedgecut, I want `hedgecut --help` to tell me what it is and how to run it, so I can get started.
2. As a user or bug reporter, I want `hedgecut --version` to tell me exactly which version I'm running, so I can check for updates or report it.
3. As a script or agent, I want help and version to exit `0` and bad arguments to exit non-zero with a message on standard error, so I can rely on exit codes.
4. As a contributor, I want a minimal executable in place, so feature work and CI have something to build on.

## Acceptance criteria

- [ ] Given the executable, when run with `--help` or `-h`, then it writes usage text to standard output that names the program, gives a one-line description, shows the invocation form `hedgecut [options] [path...]`, and lists every supported option; it writes nothing to standard error and exits `0`.
- [ ] Given the executable, when run with `--version`, then it writes a single line containing `hedgecut` and its version to standard output, writes nothing to standard error, and exits `0`.
- [ ] Given a build made from a release tag, when run with `--version`, then the version shown is that release's version.
- [ ] Given a build not made from a release tag (e.g. a local `go build`), when run with `--version`, then it shows a version that identifies it as a development build rather than failing or printing nothing.
- [ ] Given the executable, when run with an unknown option, then it writes an error naming the option, plus a hint to use `--help`, to standard error, writes nothing to standard output, and exits with a non-zero code.
- [ ] Given the executable, when run with no arguments, then it writes the same usage text as `--help` to standard output, writes nothing to standard error, and exits `0`. (Temporary: once the tree view exists, no arguments opens it.)
- [ ] Given the executable, when run with one or more path arguments (existing or not), then it behaves exactly as with no arguments. Paths aren't validated yet.
- [ ] Given the executable, when run with the bare words `help` or `version`, then they are treated as path arguments, not as commands.
- [ ] Given any invocation, then the executable does not take over the terminal, and does not create, modify, or delete any file.
- [ ] Given the release build process, then the executable builds for Windows, macOS, and Linux on amd64 and arm64 without a C toolchain.

## Out of scope

- The terminal UI, tree crawling, comparison, and any file operations.
- Options other than help and version (logging, etc.).
- Installation methods, packaging, and release automation.
- Shell completions and man pages.

## Open questions

None.
