# 0002. Use Go as the implementation language

- **Status:** Accepted (2026-12-02)

## Context

Hedgecut is a terminal UI for filesystem cleanup: it crawls one or more directory trees, computes sizes and timestamps, and compares trees side by side using progressively costlier methods (names, timestamps, size, partial hash, full hash). Nothing has been implemented yet, so the language choice is unconstrained by existing code.

The forces from [CONSTITUTION.md](../../CONSTITUTION.md) and the [README](../../README.md):

- **Principle I (never block the user)** and **Principle II (cheapest work first)** make concurrency the core of the program. Crawling and comparison are I/O- and hash-bound background work that must run in parallel with an always-responsive UI, report fine-grained progress, and be cancelled cleanly and immediately when the user changes comparison mode.
- **Principle III (standalone and portable)** requires running on Windows, macOS, and Linux across common processor architectures with no separately installed runtime or external tools. Building and releasing for all of those targets should be routine, not a project.
- **Principle IV (explicit, previewed changes)** means correctness around file operations matters more than raw throughput.
- The constitution's code style asks for idiomatic, conventional code that humans can review and agents can change correctly, preferring the standard library to new dependencies.
- The tool needs a mature terminal UI library, efficient directory walking, fast hashing, and access to per-platform file metadata (including creation time, which operating systems expose differently).
- Trees may contain millions of entries, so per-entry memory cost and crawl throughput matter, though disk I/O, not CPU, usually bounds both crawling and hashing.

## Decision

We will implement Hedgecut in Go.

## Considered options

- **Go.** Goroutines, channels, and `context` cancellation map directly onto Principle I: each crawl or comparison runs as cancellable background work that streams progress to the UI. Cross-compiling static binaries for every OS/architecture pair is built in (`GOOS`/`GOARCH`, no C toolchain with `CGO_ENABLED=0`). Mature TUI ecosystem (e.g. Bubble Tea, tview). Large standard library covers filesystem walking, hashing, and concurrency. Simple, uniform language that agents write idiomatically and humans review easily; fast builds. Cons: garbage-collected, with higher per-node memory than a hand-tuned layout, which matters for multi-million-entry trees; creation time isn't in the portable `os.FileInfo` API and needs per-platform code via `golang.org/x/sys`; less expressive type system for modelling states.
- **Rust.** Best raw performance and memory control, so the most compact tree representation. Strong TUI ecosystem (ratatui with crossterm) and fast parallel walkers (e.g. `jwalk`, `ignore`); `std::fs::Metadata::created()` exposes creation time portably. Cons: cooperative cancellation and progress reporting across threads or async tasks take noticeably more code and design effort than in Go; cross-compiling to macOS and Windows from one host needs extra tooling (`cross`, `cargo-zigbuild`, or per-OS CI runners); slower builds and a steeper learning curve, which raises the cost of review and of agent-written changes. Its main advantages (CPU speed, memory control) matter less for a workload bound by disk I/O.
- **C# / .NET with Native AOT.** Excellent async and cancellation model (`CancellationToken`) and good cross-platform file APIs, including creation time. Cons: Native AOT cross-compilation is limited (generally built per OS), binaries are large, TUI libraries (Terminal.Gui, Spectre.Console) are less widely used for this kind of app, and the trimming/AOT restrictions constrain reflection-heavy libraries.
- **Zig, C, or C++.** Full control over memory and portable static binaries (Zig cross-compiles especially well). Cons: manual memory management and hand-built concurrency put correctness, especially around file operations (Principle IV), at higher risk; thin TUI ecosystems (Zig) or heavy build complexity (C++); Zig is pre-1.0 with an unstable language and standard library.
- **Python or TypeScript (bundled).** Fast to prototype, rich TUI libraries (Textual, Ink). Cons: they meet Principle III only by bundling an interpreter (PyInstaller, Node SEA, Bun/Deno compile), which brings large binaries, slow startup, and per-platform packaging quirks; CPU-bound hashing and multi-million-entry trees strain an interpreted runtime and Python's GIL works against Principle I.

## Consequences

- Concurrency and cancellation (Principle I) use Go's standard idioms: goroutines, channels, and `context.Context`. Release builds for all targets come from a single host with the standard toolchain.
- Memory use for very large trees must be watched. If per-entry overhead becomes a problem, the tree's in-memory representation gets compacted (e.g. fewer pointers, interned names) rather than the language being changed; revisit this ADR only if that fails.
- Creation-time support needs small per-platform files (build tags plus `golang.org/x/sys`), and some filesystems don't record it at all, so the UI must handle a missing value.
- Follow-up ADRs: the TUI framework, and the build/release strategy (including whether to allow cgo).
- **CONSTITUTION.md and AGENTS.md:** on acceptance, remove the Rust language rules, code layout, and build commands, and the "language not yet chosen" notes, leaving the Go sections as the binding rules.

## References

- [Go: cross-compilation targets (`go tool dist list`)](https://go.dev/doc/install/source#environment)
- [Go Concurrency Patterns: Context](https://go.dev/blog/context)
- [golang.org/x/sys](https://pkg.go.dev/golang.org/x/sys)
