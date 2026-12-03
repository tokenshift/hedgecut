# 0002. List the current folder

- **Status:** Done
- **Created:** 2026-12-02

## Problem

Running `hedgecut` with no arguments only prints usage ([spec 0001](../0001-stub-executable-with-help-and-version/spec.md)). The core of the product is a tree view of a folder, and there is no interactive UI yet. Users can't see anything of their files, and contributors have no running UI to grow navigation, sizes, and comparison from. The smallest useful step is to open the UI on the current folder and list what's directly inside it.

## Principles

- **I (never block the user):** reading the folder happens in the background. The UI appears and responds to keys (including quit) while the listing loads, and shows that loading is underway.
- **II (cheapest work first):** read only the folder's immediate entries and their names and kinds (folder or not). Nothing is recursed into, sized, or stat'ed for timestamps.
- **III (standalone and portable):** works the same on Windows, macOS, and Linux.
- **IV (explicit, previewed changes):** listing is read-only; nothing on disk is created, modified, or deleted.
- **Terminal UI rules (constitution):** startup errors go to standard error before the screen is taken over; nothing is printed while the UI runs; the terminal is restored on every exit; quitting is keyboard-reachable and discoverable; the UI handles resizes and small sizes and doesn't rely on color alone.

## User stories

1. As a user, I want `hedgecut` with no arguments to open a tree view of my current folder, so I can see what's in it.
2. As a user, I want folders told apart from files without relying on color, so I can read the listing on any terminal.
3. As a user, I want to scroll through a folder too long for my screen.
4. As a user, I want to quit with a key shown on screen, and get my terminal back exactly as it was.
5. As a script or agent, I want `hedgecut` to fail fast with a message on standard error and a non-zero exit when it can't start (no interactive terminal, unreadable folder), so I don't hang on a UI I can't use.

## Acceptance criteria

- [x] Given an interactive terminal, when `hedgecut` is run with no arguments, then it takes over the screen and shows a single tree view whose root is the current folder's absolute path.
- [x] Given the current folder contains files and folders, when the listing has loaded, then every immediate entry appears exactly once beneath the root, showing only its name; nothing below the immediate entries is shown.
- [x] Given the listing, then folders are distinguished from files by a non-color marker (a trailing `/` after the name). Color, if used, is extra and is omitted when `NO_COLOR` is set.
- [x] Given the listing, then all folders are listed before all files, and each group is sorted by name, case-insensitively.
- [x] Given hidden entries (names starting with `.`, or marked hidden by the OS, e.g. the Windows hidden attribute), then they are not listed.
- [x] Given a symbolic link (or Windows junction) among the entries, then it is listed by its own name, is not followed, has no folder marker, and is sorted with the files, whatever it points to.
- [x] Given an entry name containing control characters, newlines, or invalid UTF-8, then it is displayed with those characters escaped or replaced, and the screen layout is not corrupted.
- [x] Given a current folder that is empty or contains only hidden entries, when the listing has loaded, then the view shows the root and a message that there is nothing to show.
- [x] Given the folder is still being read, then the UI is already showing, indicates that loading is in progress, and responds to the quit key immediately, abandoning the read.
- [x] Given the folder has more entries than fit on screen, then the view shows a screenful, indicates that more entries exist above or below, and scrolls with Up/Down (one line), Page Up/Page Down (one screen), and Home/End (top/bottom); scrolling stops at the first and last entries. The scroll keys are shown on screen.
- [x] Given the view is scrolled, when the terminal is resized, then the view stays scrolled within bounds, with no blank space past the last entry while entries remain above.
- [x] Given the UI is running, then the quit key(s) are shown on screen; pressing `q` or `Ctrl+C` exits with code `0` and restores the terminal's screen, input mode, and cursor.
- [x] Given the UI is running, when the terminal is resized, including to very small sizes, then the view redraws to fit without crashing or leaving garbage on screen.
- [x] Given the UI is running, then nothing is written to standard output or standard error until it exits.
- [x] Given standard input or output is not an interactive terminal, when `hedgecut` is run with no arguments, then it writes an error saying an interactive terminal is required to standard error, does not take over the screen, and exits non-zero.
- [x] Given the current folder cannot be read (e.g. permission denied, or it was deleted), when `hedgecut` is run with no arguments, then it writes an error naming the folder and the reason to standard error before taking over the screen, and exits non-zero.
- [x] Given `hedgecut` is run with one or more path arguments, then it behaves as in spec 0001: it prints usage to standard output, exits `0`, and does not start the UI.
- [x] Given any run, then no file or folder is created, modified, or deleted.
- [x] Given `--help`, `--version`, and unknown options, then they behave as in spec 0001.
- [x] Given this feature, then the README's Usage section says that running `hedgecut` with no arguments opens a listing of the current folder, and `--help` text is consistent with that.

This replaces spec 0001's temporary criterion that no arguments prints usage.

## Out of scope

- Expanding, collapsing, or descending into folders; a cursor, selection, and any navigation beyond scrolling the list.
- Opening a path given on the command line (path arguments still print usage).
- Sizes, timestamps, or any other metadata; columns.
- Letting the user change the defaults: sort order, mixing folders with files, or showing hidden entries. These are planned, so the defaults here are only defaults.
- Multi-pane comparison and opening more than one path.
- Richer link handling: link markers, showing targets, following links, or letting the user choose among these.
- Watching the folder for changes or refreshing the listing.
- Logging options and any file operations.

## Open questions

None.
