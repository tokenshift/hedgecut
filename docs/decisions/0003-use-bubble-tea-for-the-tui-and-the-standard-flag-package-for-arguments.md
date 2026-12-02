# 0003. Use Bubble Tea for the TUI and the standard flag package for arguments

- **Status:** Accepted (2026-12-02)

## Context

[ADR 0002](0002-use-go-as-the-implementation-language.md) chose Go and left the terminal UI framework as a follow-up. Some Go TUI stacks also come with an argument parser (Charm's Fang wraps Cobra for Bubble Tea apps), so both choices are made together here.

Forces on the TUI library, from [CONSTITUTION.md](../../CONSTITUTION.md) and the [README](../../README.md):

- **Principle I (never block the user):** crawling and comparison run in background goroutines that stream progress into the UI and get cancelled when the user changes mode. The library must accept updates from other goroutines safely and make it hard to block or race with the render loop.
- **Principle III (standalone and portable):** pure Go (no cgo), working in Windows Console/Windows Terminal, macOS, and Linux terminals.
- **The main view is custom.** It is a tree-table (expand/collapse, sortable size and timestamp columns) shown in one or more side-by-side panes whose rows stay aligned, with blank rows for entries missing from a tree, and per-row progress. No library ships this widget; whichever is chosen, we build it ourselves. Trees can have millions of entries, so it must render only visible rows.
- **Terminal UI rules:** the terminal is restored on every exit including panics and signals; nothing is printed while the UI runs; resize handling; `NO_COLOR`; keyboard first. UI behavior is tested by feeding input events to UI state and checking the result, and rendering by comparing output at fixed sizes, without a real terminal.

Forces on argument parsing: the command line is small. `hedgecut [path...]` opens one tree or a comparison, plus a few non-interactive options (`--help`, `--version`) and settings such as turning on a log file. There are no subcommands. Invalid arguments must be reported on standard error before the UI starts. The constitution prefers the standard library to a new dependency.

## Decision

We will build the terminal UI on **Bubble Tea v2** (`charm.land/bubbletea/v2`), with **Lip Gloss v2** for styling and layout. Bubbles components (text input, help, key bindings, spinner) are used where they fit; the tree-table panes are our own component.

We will parse command-line arguments with the standard library's **`flag`** package, in `cmd/hedgecut`'s `main`, before the UI starts. The parsed configuration is passed into the UI as plain values; the UI does not know about the command line.

## Considered options

TUI library:

- **Bubble Tea v2 (Charm).** The Elm architecture (`Update(msg) → model`, `View() → content`) keeps all UI state in one goroutine. Background work reports back as messages (`Program.Send` or commands), which is exactly the shape Principle I needs and rules out data races on UI state by construction. Pure functions of state make the required tests direct: call `Update` with key and progress messages, compare `View` output at a fixed size against golden files. Recovers panics in the event loop and restores the terminal; v2's cell-based renderer only redraws changed cells. The most widely used Go TUI framework, with active maintenance and a large body of examples agents know well. Cons: no virtualized table or tree widget (`bubbles/table` is too simple), so scrolling, column layout, and row virtualization are ours to write; we also own focus handling and layout between panes, which a widget toolkit gives for free. Heavy per-frame string building could get slow if `View` isn't kept to visible rows. v2 is recent, so some third-party components and examples still target v1.
- **tview (on tcell).** Retained-mode widget toolkit with `Table`, `TreeView`, `Flex`, `Grid`, and forms. `Table` supports virtual content, which suits very large trees. Mature and stable. Cons: widgets hold mutable state that background goroutines must update through `QueueUpdateDraw`, which is easy to get wrong (deadlocks if called from the UI goroutine, races if forgotten). No tree-table widget either, so we would still customize `Table` heavily, fighting its built-in behavior, which the constitution discourages. Testing goes through tcell's simulation screen, so it is less direct than calling pure functions. Panic recovery and terminal restore are left to the application.
- **tcell directly.** Full control over cells and events, minimal dependencies. Cons: we would write the event loop, layout, focus, and every widget, i.e. our own framework, for little gain over Bubble Tea.
- **gocui and others.** Smaller, less maintained, and with fewer users; no advantage that offsets that.

Argument parsing:

- **Standard `flag`.** No dependency, always available, generates usage text, accepts both `-name` and `--name`. Cons: no combined short/long aliases without defining each name, no subcommands, and flags must come before positional paths (`hedgecut --log x.log a b`, not `hedgecut a b --log x.log`). None of these matter for a single command with a handful of options.
- **Cobra (optionally with Charm's Fang).** The de facto standard for multi-command Go CLIs, POSIX flags via pflag, completions, and (with Fang) styled help that matches a Charm UI. Cons: built around subcommands that Hedgecut doesn't have; a substantial dependency tree for a single command.
- **Kong.** Declarative struct-tag CLIs, POSIX flags, small. Cons: still a dependency, and its strength (larger command grammars) isn't needed.
- **pflag alone.** POSIX/GNU-style flags with the standard `flag` API. A reasonable later step if the standard library's flag syntax becomes a real annoyance.

Bubble Tea takes no position on argument parsing, so the two choices are independent. Fang's styled help isn't needed, since `--help` writes plain usage to standard output.

## Consequences

- UI code follows the Elm architecture: one model owned by the Bubble Tea event loop, background crawl and comparison workers that report through messages, and cancellation via `context.Context` triggered from `Update`. Workers never touch UI state directly.
- We write and maintain the tree-table pane component (virtualized rows, column layout, aligned multi-pane scrolling). This is the core of the product and would be custom in any library.
- UI tests call `Update` and `View` directly with fixed sizes and golden output; startup tests run the binary and check exit code and standard error.
- Bubble Tea recovers panics only in its own event loop. A panic in a background worker goroutine would kill the process without restoring the terminal, so worker goroutines must recover and report panics to the UI as messages, which then quits cleanly and prints the report after the terminal is restored.
- Bubble Tea v2's API is newer than most published examples; contributors and agents must use the v2 import paths and API (`tea.View`, `tea.KeyPressMsg`), not v1's.
- Flags must precede paths on the command line. If that, or a need for subcommands, becomes a real problem, switching to pflag or Kong is a contained change in `cmd/hedgecut`.
- **CONSTITUTION.md:** on acceptance, add a constraint that the TUI is built on Bubble Tea following the Elm architecture, with UI state changed only in `Update`.

## References

- [Bubble Tea](https://github.com/charmbracelet/bubbletea) and its [v2 upgrade guide](https://github.com/charmbracelet/bubbletea/blob/main/UPGRADE_GUIDE_V2.md)
- [Lip Gloss](https://github.com/charmbracelet/lipgloss), [Bubbles](https://github.com/charmbracelet/bubbles)
- [tview](https://github.com/rivo/tview), [tcell](https://github.com/gdamore/tcell)
- [Go `flag` package](https://pkg.go.dev/flag)
- [Cobra](https://github.com/spf13/cobra), [Fang](https://github.com/charmbracelet/fang), [Kong](https://github.com/alecthomas/kong), [pflag](https://github.com/spf13/pflag)
