# Roadmap

Planned work that isn't specced yet. This is a list of intentions, not commitments, and isn't normative: the [constitution](../CONSTITUTION.md), [ADRs](decisions/), and [specs](specs/) govern. When an item is picked up, create a spec for it (`spec-create`) and remove it from here.

## Next

- **Comparison view.** Running `hedgecut` with more than one folder opens a pane per folder, each showing the same tree view as above. Entries with matching names line up side by side, with a blank row where an entry exists in one tree but not another. Expanding or collapsing a folder applies across all panes so rows stay lined up. At startup this matches by name only, with no file-by-file comparison.

## Later
 
- **Reorder columns.** Move a column to a new position, by dragging its heading or from the keyboard.
- **Comparison modes.** Choose how files are compared across panes:
  - Names only (the default)
  - Name and creation/modification times
  - Size
  - Short hash (a fast hash of only the beginning and/or end of each file)
  - Full contents (a complete hash)
- **Comparison scope.** Run a deeper comparison over just a selected folder or file rather than the whole tree.
- **Progress indicators.** Show per-file/folder progress while a comparison runs, and use the same indicator while the tree is being crawled.
- **Cancellable comparisons.** Changing the comparison mode while one is running cleanly stops it and starts the new one, without waiting for the first to finish.
- **File/folder deletion**. Delete selected files and folders, either completely or through system-defined recycle bin. Potentially with comparison-based options (e.g. "delete older").
- **Add comparisons at runtime.** Add additional folders to be compared while `hedgecut` is running, rather than just at startup.

## Maybe

- **Zoom.** Focus the view on one folder while the wider tree stays loaded and counted, so zooming back out is instant, unlike moving the root ([spec 0015](specs/0015-move-the-root/spec.md)), which discards everything outside the new root.

- **Open in.** Open a selected file in a chosen application or in whatever the OS' default application is for that file type.
- **Built-in text diffs.** Get an in-application diff between two files under comparison (if they're in a text-based format).
