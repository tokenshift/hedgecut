# Hedgecut Constitution

<!--
Template from the project-init skill. Fill in every [PLACEHOLDER], then delete
the guidance comments. Optional sections (languages, CLI, TUI, ...) were kept or
removed when the project was initialized; copy others in by hand from the
skill's templates/CONSTITUTION.md if the project later needs them.
-->

Ground rules for everyone who contributes to Hedgecut, human or AI agent. AI agents also follow [AGENTS.md](AGENTS.md), which adds agent-specific instructions. See [Governance](#governance) for how this document relates to others and how it changes.

## Purpose

Hedgecut is a terminal UI for filesystem cleanup, combining tree size calculation (à la Disk Inventory X or WinDirStat) with left-right comparison and reconciliation (à la WinMerge). It installs as an executable named `hedgecut`; that is also its name in package managers and similar.

<!-- Two or three sentences: what the project is, who uses it (people, agents, other programs), and what for. -->

## Core principles

Core principles are what Hedgecut exists to do: fundamental, rarely changing, and independent of how it's implemented. Cite them by number, e.g. "Principle I". Each is a rule and a one-sentence why.

<!--
Three to five principles. Each is a MUST / MUST NOT rule about what the project
does or guarantees for its users, not how it's built: languages, libraries, and
formats belong under Constraints, backed by ADRs. Add or remove principles as
needed. Example:

### I. Local data

The tool MUST store its data locally, in the filesystem, not on an external
service. It needs no network connection, account, or hosted backend to work.

*Why:* project data stays on the user's machine and under their control, with
no outside service to depend on.
-->

### I. Never block the user

The interface MUST stay responsive while crawling trees or comparing files. All slow work runs in the background, shows per-file/folder progress, and is cancellable. Changing the comparison mode MUST cleanly cancel the current run and start the new one immediately, without waiting for the old one to finish.

*Why:* responsiveness is the tool's defining requirement; a cleanup tool that freezes on a large tree gets abandoned.

### II. Cheapest work first, deeper only on request

By default Hedgecut MUST do the least work that gives a useful view: crawling the tree and matching by name. Costlier comparisons (timestamps, size, partial hash, full hash) MUST run only when the user asks for them, and only over the scope they choose: all trees, one folder, or one file.

*Why:* the first view should appear fast even on huge trees, and the user, not the tool, decides when a slow comparison is worth the wait.

### III. Standalone and portable

Hedgecut MUST be self-contained: once installed, it runs on Windows, macOS, and Linux, across common processor architectures, without relying on external services, network access, separately installed runtimes, or other tools.

*Why:* users should be able to put it on any machine they're cleaning up and run it, with nothing else to install or reach.

### IV. Explicit, previewed changes

Hedgecut MUST NOT modify, move, or delete anything on disk except as the direct result of an explicit user action, and MUST show what that action will do before doing it. Crawling and comparison are always read-only.

*Why:* a cleanup and reconciliation tool can destroy data; users must be able to browse and compare with complete confidence that nothing changes until they say so.

## Constraints

Project-wide rules that follow from architectural decisions. Each is a rule, a one-sentence why, and a link to the ADR with the full reasoning.

<!--
Starts empty. When an accepted ADR sets a rule contributors follow day to day,
add a bullet here (the adr-accept skill does this):

- **Short name:** the rule, using MUST / MUST NOT. *Why:* one sentence. See [ADR NNNN](docs/decisions/NNNN-title.md).
-->

- **Go:** Hedgecut MUST be implemented in Go, following the Go [language rules](#go). *Why:* goroutines and `context` cancellation fit the always-responsive, cancellable background work at the core of the tool, and the standard toolchain cross-compiles self-contained binaries for every target platform. See [ADR 0002](docs/decisions/0002-use-go-as-the-implementation-language.md).
- **Bubble Tea TUI:** The terminal UI MUST be built on Bubble Tea v2 (with Lip Gloss v2 for styling) following the Elm architecture: UI state changes only in `Update`, and background workers report to the UI only through messages, never by touching UI state directly. Command-line arguments MUST be parsed with the standard `flag` package in `cmd/hedgecut` before the UI starts. *Why:* a single goroutine owning UI state keeps the interface responsive and race-free while background work streams progress, and makes UI behavior testable as pure functions. See [ADR 0003](docs/decisions/0003-use-bubble-tea-for-the-tui-and-the-standard-flag-package-for-arguments.md).
- **Changie changelog:** User-visible changes MUST be recorded as Changie fragments, as described in [Changelog](#changelog). *Why:* per-change fragment files let many branches add entries at once without merge conflicts, and keep each entry reviewed with its change. See [ADR 0004](docs/decisions/0004-keep-a-changelog-generated-by-changie-from-per-change-fragments.md).
- **MIT license:** Hedgecut is licensed under the MIT License, and contributions are accepted under it. Dependencies linked into the binary MUST have licenses compatible with distributing it under MIT (no GPL or AGPL), and their notices MUST accompany released binaries. *Why:* a permissive, familiar license keeps contributing, packaging, and reuse free of friction, and relicensing later needs every affected contributor's agreement. See [ADR 0005](docs/decisions/0005-license-hedgecut-under-the-mit-license.md).

## Development workflow

### Architecture decisions

Significant architectural decisions are recorded as Architecture Decision Records (ADRs) in [`docs/decisions/`](docs/decisions/) (see [ADR 0001](docs/decisions/0001-record-architecture-decisions.md)). Accepted and amended ADRs are binding: read the relevant ones before architectural work and follow them.

A decision needs an ADR if it is hard to reverse, affects more than one component, or is a choice a future contributor would reasonably ask "why did we do it this way?" about. For example:

- Implementation language, major frameworks, and significant dependencies (i.e. those that define or constrain the structure of the rest of the project)
- Storage formats, on-disk layout, and data model
- Concurrency, locking, and multi-process behavior
- Public interfaces and their compatibility guarantees
- Security and authentication model

Routine bug fixes, refactors, and changes that stay inside existing decisions don't need an ADR. Implementation details that would go in specific documentation or features don't go in ADRs. Keep ADRs high-level, focusing on broad decisions and tradeoffs and not individual feature-level details.

- Only a human maintainer decides to accept or amend an ADR. Acceptance is recorded by changing the ADR's status to `Accepted`.
- Accepted ADRs change only by amendment. If the core decision still holds but some embedded decisions or direction change, amend it in place: status `Amended (date)`, with the rationale in a dated Retrospective entry. If the core decision changes, write a new ADR that supersedes it. To retract a decision without replacing it, mark it `Deprecated`.

The full process is in [`docs/decisions/README.md`](docs/decisions/README.md).

### Feature specs

Non-trivial features are specified before they're built, in [`docs/specs/`](docs/specs/): a `spec.md` that says what the feature does and why, and a `plan.md` that says how it will be built. A spec's acceptance criteria are the definition of done. Architectural decisions a plan needs go into ADRs, not the plan. The workflow is in [`docs/specs/README.md`](docs/specs/README.md).

### Code style

- **Write idiomatic code.** Follow the language's established conventions (see [Language rules](#language-rules)). Code should look like what an experienced developer in the language, or an agent trained on typical code in it, expects to find.
- **Use libraries the way they're designed.** Use a library's documented API and defaults, and configure it only through its documented settings. Don't replace, wrap, or work around its built-in behavior when that significantly increases the size or complexity of the code. If a requirement can only be met by fighting a library's defaults, change the requirement, or record in an ADR why the extra code is worth it.
- **Prefer the obvious, conventional solution.** When the common approach is good enough, use it, even if a custom one would be marginally better. Prefer the standard library to a new dependency.
- **Code is formatted by tools, not by hand.** Each language's formatter is mandatory and CI fails unformatted code. Don't hand-align code, override the formatter, or reformat code a change doesn't otherwise touch.
- **Comments explain why.** Comment only what the code can't say itself: why it's written this way, invariants, and non-obvious constraints. Don't restate what the code does, and delete comments that no longer match it.

*Why:* conventional code is smaller, easier for humans to review and agents to change correctly, and survives library upgrades; one mechanical format keeps diffs limited to real changes.

### Design and maintainability

Code is written to be maintained for years by people and agents who didn't write it. Follow the widely accepted practices of high-quality human-written code, as described in *The Pragmatic Programmer* (Hunt and Thomas) and *Clean Code* (Martin). Where a general guideline conflicts with the language's own idioms (see [Language rules](#language-rules)), the idioms win; for example, Go favors short names in small scopes and explicit error returns.

- **Names reveal intent.** Names say what something is or does in the problem's terms, so the code reads without comments. Avoid abbreviations, encodings, and vague names like `data`, `info`, `manager`, or `helper`.
- **Small, focused units.** A function does one thing at one level of abstraction; a type or module has one reason to change. Split code when it does several things, not to hit a line count.
- **Don't repeat knowledge (DRY).** Every fact, rule, or decision has one authoritative place in the code. Before writing something new, look for an existing function or type that already does it. Don't merge code that only looks alike but represents different things.
- **Orthogonal, decoupled design.** Components depend on narrow, explicit interfaces, not on each other's internals. Avoid global mutable state and hidden side effects; pass dependencies in.
- **Build only what's needed (YAGNI).** No speculative abstractions, options, extension points, or generality for requirements that don't exist yet. Make the code easy to change instead.
- **Handle errors deliberately.** Never ignore or silently swallow an error. Handle it where there's enough context to act, and otherwise pass it up with that context added. Fail fast on states that indicate a bug ("crash early") rather than continuing with bad data.
- **No broken windows.** Don't leave dead code, commented-out code, debugging output, or unexplained `TODO`s. When a change touches code with a small, related problem, fix it; record larger problems as issues rather than expanding the change.
- **Refactor as you go, in small steps.** Improve structure when a change reveals the need, keeping behavior unchanged and tests passing at each step, and keep refactoring separate from behavior changes in review where practical.
- **Tests are code too.** Tests are held to the same standard: readable, one behavior per test, named for the behavior they check, and free of duplication that hides intent.

*Why:* most of a codebase's cost is in reading and changing it later; these practices keep it understandable and safe to change no matter who, or what, wrote it.

### Project README

- **The root README is the front door.** [README.md](README.md) MUST cover, briefly:
  - **Overview:** what Hedgecut is and what to use it for.
  - **Installation:** how to install it. Leave this out until an installation method is decided.
  - **Usage:** enough to get started: how to run it, its few most important actions, and where to find more. It MUST NOT try to be complete.
- **Details go under `docs/`.** Fuller documentation (the user guide, references, formats) goes in files under [`docs/`](docs/), linked from the README.
- **Don't repeat the built-in help.** Keys, mouse actions, and options are documented by `--help` and the in-app help panel, which MUST list every one. The README and `docs/` refer readers to them instead of listing them again, and explain only what the help can't, such as what the screen shows.
- **Keep it current.** A change that adds, removes, or changes user-facing behavior, or how Hedgecut is installed, MUST update the documentation that covers it in the same change. It changes the README only if what a new user needs to get started has changed, or if the README has become wrong.

*Why:* the README is the first thing humans and agents read to learn what the project does, so it must be short enough to read at a glance and never out of date. A document that grows with every feature stops being read, and a second list of keys falls out of step with the help.

### Changelog

- **Every user-visible change is logged.** A change that adds, changes, deprecates, removes, or fixes user-facing behavior (including how Hedgecut is installed), or fixes a security problem, MUST add a changelog entry in the same change. Changes with nothing user-visible, such as refactors, tests, CI, and contributor docs, don't.
- **Managed with Changie.** Entries are [Changie](https://changie.dev/) fragments: each change adds its own fragment files to `.changes/unreleased/`, so concurrent changes never conflict. [CHANGELOG.md](CHANGELOG.md) is generated from them when releasing and MUST NOT be edited by hand. Changie may be installed on the system or as a project tool dependency.
- **Keep a Changelog format.** The changelog follows [Keep a Changelog](https://keepachangelog.com/): newest release first, entries grouped as Added, Changed, Deprecated, Removed, Fixed, and Security, with versions as described in [Versioning](#versioning).
- **Short and high-level.** An entry is one line in the user's terms that names what changed (a feature, command, option, or behavior), not how to use it or how it was built. Leave details such as keys, flags, defaults, ordering, and edge cases to the README, `--help`, and other docs, and leave out implementation details (files, functions, libraries) and internal refactors. Breaking changes say so and briefly say what users must do. For example, "List the current folder when run with no arguments.", not a description of its sorting, markers, and scroll keys.
- **Checked in CI.** CI fails a change that adds no fragment unless it is explicitly marked as needing none.

*Why:* users need to know what changed between versions, and per-change fragments keep each entry next to the change it describes, reviewed with it, and free of merge conflicts when many changes are in flight at once.

### Versioning

- **Semantic Versioning.** Releases MUST be numbered by [Semantic Versioning 2.0.0](https://semver.org/spec/v2.0.0.html) and tagged `vMAJOR.MINOR.PATCH`. A release that breaks compatibility bumps MAJOR, one that adds functionality compatibly bumps MINOR, and one with only fixes bumps PATCH.
- **What compatibility covers.** Everything users, scripts, or other programs rely on: commands and options, exit codes, machine-readable output, file formats, configuration, documented behavior, and any public API. Human-readable output wording and internal code are not covered.
- **Before 1.0.0,** anything may change in any release. Breaking changes then bump MINOR instead of MAJOR, and the changelog still calls them out.
- **Reviewed before published.** A release's version and changelog MUST be reviewed as a change of their own before the release is published, and its tag MUST point at the commit that contains that reviewed changelog. Release binaries are built from that tag.

*Why:* a version number should tell users and tools whether upgrading is safe without reading the changelog first.

### Testing

- **Changes come with tests.** Every change to behavior MUST include automated tests for it. A bug fix MUST include a test that fails without the fix. Each acceptance criterion in a feature spec MUST be covered by at least one test.
- **All tests pass before merging.** The full suite runs in CI on every change. Don't delete, skip, or loosen a failing test to get a change through. Fix the code, or change the test in the same change and say why.
- **Tests are hermetic.** Tests MUST NOT use the network, MUST NOT write outside their own temporary directories or read files outside the repository (fixtures live next to the tests), and MUST NOT depend on the machine they run on, the order they run in, or sleeps and timing. They must be safe to run in parallel.

*Why:* agents write much of the code here and rely on tests to know their changes work, and the project's principles hold only if tests check them on every change.

### Terminal user interface

A terminal UI stays running and is used interactively, so its contract is how it behaves on screen and how it leaves the terminal, not exit codes and output streams.

- **Startup errors fail fast and plainly.** If the UI can't start (invalid arguments, unreadable paths, no interactive terminal), it MUST write a clear error to standard error before taking over the screen, and exit non-zero. Quitting normally exits `0`. Non-interactive options such as `--help` and `--version` write to standard output and exit `0` without starting the UI.
- **Nothing is written outside the UI while it runs.** While the UI owns the terminal, nothing MUST be printed to standard output or standard error. Diagnostics go to a log file, and only when the user turns logging on.
- **The terminal is always restored.** On every exit, whether a normal quit, an error, a crash, or an interrupt or termination signal, the terminal MUST be returned to its original state (screen, input mode, cursor). A crash report is written to standard error after the terminal is restored, so it can be read.
- **Keyboard and mouse.** Every action MUST be reachable from the keyboard, with the available keys discoverable from within the UI. The UI MUST also support the mouse for what's on screen: clicking to select or activate, and the wheel to scroll. No action may require the mouse.
- **Sane defaults, changed interactively.** View preferences (sort order, showing hidden files, and the like) MUST have sensible defaults and be quick to change from within the running UI. Don't add command-line options or other startup configuration for them; reserve the command line for what must be known before the UI starts, such as which paths to open.
- **Adapts to the terminal.** The UI MUST handle resizing while running, stay usable at small sizes, and convey meaning without relying on color alone (and honor `NO_COLOR`).
- **Tested without a real terminal.** UI behavior is tested by feeding keyboard and mouse events to the UI's state and checking the result, and rendering by comparing against expected output at fixed terminal sizes. Startup failures are tested for their exit code and standard-error message.

*Why:* people interact with a running program rather than parse its output, so what matters is that it starts or fails clearly, never corrupts the screen, and always gives the terminal back intact; scripts and agents only see startup failures.

### Language rules

<!-- Rules for each language the project uses. Add a subsection for any language without one. -->

#### Go

- **Idiomatic Go.** Follow [Effective Go](https://go.dev/doc/effective_go) and [Go Code Review Comments](https://go.dev/wiki/CodeReviewComments): plain functions and structs over frameworks, small interfaces defined where they're used, errors returned and wrapped with `%w` rather than panics.
- **Formatting.** All Go code MUST be formatted with `gofmt`, with imports grouped by `goimports` (standard library first, then other modules).
- **Checks.** `go vet ./...` and `go test -race ./...` MUST pass, along with the linters configured for the project (at minimum: ignored errors, non-exhaustive switches, nil dereferences).
- **Doc comments** follow [Go Doc Comments](https://go.dev/doc/comment):
  - Every package and every exported name MUST have a doc comment directly above its declaration. Unexported names get one when their purpose isn't obvious.
  - Doc comments are complete sentences whose first sentence starts with the name it documents: `// Open opens the store at path.` A package comment starts with `Package name`, appears in exactly one file of the package (a `doc.go` if it's long), and gives an overview.
  - Say what the code does and what callers must know (errors, edge cases, concurrency safety, ownership of returned values), not how it's implemented.
  - Use only syntax `go doc` understands (paragraphs, `# Headings`, indented lists and code blocks, `[Name]` links), not Markdown. Mark deprecated APIs with a `Deprecated: ` paragraph naming the replacement.
- **Tests** use the standard `testing` package, live next to the code (`_test.go`), write only under `t.TempDir()`, and keep fixtures in `testdata/`.
- **Module layout** follows the Go team's [Organizing a Go module](https://go.dev/doc/modules/layout). [golang-standards/project-layout](https://github.com/golang-standards/project-layout), a community convention rather than an official standard, is used only for naming non-Go directories, and only the parts the project needs.
  - One module per repository, with `go.mod` at the root. Splitting into multiple modules requires an ADR.
  - Each executable lives in `cmd/<name>/`, where `<name>` is the executable's name. Its `main` package stays thin: it parses arguments, wires dependencies, and calls into packages.
  - Code goes in `internal/` by default, so it can change freely. Make a package importable by other modules (at the module root or in a top-level directory) only when that is a deliberate goal, because its API becomes a compatibility commitment.
  - Packages are named for what they provide (e.g. `internal/scan`, `internal/compare`), one package per directory, nested only when a sub-package is a distinct concept. Don't create `pkg/` or `src/` directories, catch-all packages like `util`, `common`, or `helpers`, or layer packages like `models`, `services`, or `controllers`.
  - Tests live next to the code they test, with fixtures in a `testdata/` directory in that package. A top-level `test/` is only for external test programs and shared test data.
  - Non-Go directories are added only when needed, using the conventional names: `docs/`, `scripts/` (build, install, and analysis scripts), `build/` (packaging and CI), `configs/`, `tools/`, `examples/`, `assets/`. Don't commit `vendor/` unless an ADR decides to vendor dependencies.

## Governance

- **Precedence:** this constitution overrides [AGENTS.md](AGENTS.md) and all other project documentation. Accepted ADRs are binding too; if an accepted ADR and this document disagree, fix the discrepancy rather than picking one.
- **Amending:** a human maintainer approves every change to this document, and agents never amend it on their own initiative. Core principles change only when Hedgecut's fundamental purpose does, and only at a human maintainer's direction; accepting an ADR never adds one by itself. Constraints may be added or changed directly, or as part of accepting an ADR (the `adr-accept` skill does this), but most ADRs need no constitution change at all.
- **Keeping it in step with ADRs:** a constraint that comes from an ADR links to it. When that ADR is amended, superseded, or deprecated, update or remove the rule in the same change.
- **Keep it short:** this document holds rules contributors follow day to day. Detailed reasoning belongs in ADRs, and agent-specific instructions belong in AGENTS.md.
