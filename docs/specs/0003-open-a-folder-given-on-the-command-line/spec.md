# 0003. Open a folder given on the command line

- **Status:** Done
- **Created:** 2026-12-03

## Problem

`hedgecut` can only list the current folder ([spec 0002](../0002-list-current-folder/spec.md)). To look at any other folder, users must `cd` there first, and scripts or agents launching it for a user must change the working directory before starting it. A path argument currently just prints usage, which the help text's own invocation form (`hedgecut [options] [path...]`) suggests should do something. Accepting a single folder path is the smallest step towards that form, and leaves multiple paths for the comparison view.

## Principles

- **I (never block the user):** the given folder is read in the background exactly as the current folder is in spec 0002; the UI appears and responds to quit while it loads.
- **II (cheapest work first):** checking the argument costs no more than confirming it names a readable folder; the listing reads only immediate entries, as in spec 0002.
- **III (standalone and portable):** relative and absolute paths work on Windows, macOS, and Linux, in each platform's native form (e.g. `C:\Users`, `..\x`, `/home/x`).
- **IV (explicit, previewed changes):** read-only; nothing on disk is created, modified, or deleted.
- **Terminal UI rules (constitution):** an unusable path is a startup error, reported on standard error before the screen is taken over, with a non-zero exit.

## User stories

1. As a user, I want `hedgecut <folder>` to open the listing on that folder, so I don't have to `cd` there first.
2. As a user, I want a clear error if the path doesn't exist, isn't a folder, or can't be read, so I can fix my typo without a blank screen.
3. As a script or agent, I want a bad path, or more paths than are supported, to fail fast with a message on standard error and a non-zero exit, so I don't launch a UI that can't show anything.

## Acceptance criteria

- [x] Given an interactive terminal and a path to a readable folder, when `hedgecut <path>` is run, then it shows the same view as spec 0002 with that folder as the root instead of the current folder, and every spec 0002 criterion about the listing, loading, scrolling, quitting, resizing, and output holds for it.
- [x] Given a relative path (e.g. `..`, `sub`, `./sub/`), then it is resolved against the current folder, and the root is shown as the resulting absolute path, without redundant separators, `.` or `..` components.
- [x] Given an absolute path, then the root is shown as that path, cleaned the same way.
- [x] Given a path that is, or passes through, a symbolic link (or Windows junction) to a folder, then the folder it points to is listed, and the root is shown as the path the user gave (cleaned), not the link's target.
- [x] Given a path to a hidden folder, then it is listed; only its hidden entries are left out, as in spec 0002.
- [x] Given `.` as the path, then the result is the same as running `hedgecut` with no arguments.
- [x] Given a path that does not exist, when `hedgecut <path>` is run, then it writes an error naming the path and saying it does not exist to standard error, does not take over the screen, and exits non-zero.
- [x] Given a path to something that is not a folder (e.g. a regular file), then it writes an error naming the path and saying it is not a folder to standard error, does not take over the screen, and exits non-zero.
- [x] Given a path to a folder that cannot be read (e.g. permission denied), then it writes an error naming the path and the reason to standard error, does not take over the screen, and exits non-zero.
- [x] Given an empty path argument (`hedgecut ""`), then it writes an error saying the path is empty to standard error and exits non-zero.
- [x] Given a path that starts with `-`, when it follows `--` (e.g. `hedgecut -- -old`), then it is treated as a path, not an option.
- [x] Given standard input or output is not an interactive terminal, when `hedgecut <path>` is run, then it behaves as spec 0002 does with no arguments: an error on standard error saying an interactive terminal is required, no screen takeover, non-zero exit.
- [x] Given two or more path arguments, then it writes an error saying only one path is supported to standard error, writes nothing to standard output, does not take over the screen, and exits non-zero.
- [x] Given running with no arguments, `--help`, `--version`, and unknown options, then they behave as in specs 0001 and 0002.
- [x] Given any run, then no file or folder is created, modified, or deleted.
- [x] Given this feature, then the README's Usage section shows `hedgecut <folder>` opening a listing of that folder, and `--help` text is consistent with that.

This replaces spec 0002's criterion that path arguments print usage.

## Out of scope

- Opening two or more paths, and the multi-pane comparison view the README's Goals describe for them.
- Opening a file's parent folder when given a file, or highlighting the file.
- Expanding `~`, environment variables, or wildcards; that's the shell's job.
- Changing the root after startup (navigating up or into another folder).
- Options placed after the path (e.g. `hedgecut dir --help`); argument parsing stops at the first path, as it does today.

## Open questions
