# Hedgecut

Hedgecut (`hedgecut`) is a terminal-base UI for filesystem cleanup, combining tree size calculation (ala Disk Inventory X or WinDirStat) with left-right comparison and reconciliation (ala WinMerge).

## Usage

Hedgecut is in early development: it can list a folder with each entry's details, but navigation, folder sizes, and comparison aren't implemented yet.

```sh
hedgecut             # list the current folder
hedgecut <folder>    # list that folder
hedgecut --help      # show usage
hedgecut --version   # show the installed version
```

Running `hedgecut` with no arguments lists the immediate contents of the current folder, folders first, with hidden files left out. Give it a folder path to list that folder instead; it accepts one path for now. Each entry shows its type (from its extension, e.g. Image or Archive), size, and modification time, plus its creation time when the folder's filesystem records one; on a narrow terminal, the less important columns are hidden. Scroll with the arrow keys, Page Up/Page Down, and Home/End, and quit with `q` or `Ctrl+C`.

## Goals

<!-- THIS SECTION IS NOT NORMATIVE, AND IS PROVIDED FOR INFORMATION ONLY. This is a high-level description of the project goals on origination, and will be replaced/updated when implementation gets started. -->

Just running `hedgecut` should open a tree navigation view (table) that lets you expand and collapse specific folders. Columns should include total size (of folders) and file size (of individual files), as well as timestamps (creation, modification times). You should be able to pick which column to sort by (default is name).

Hedgecut should be built as a single, self-contained executable, that can run on Windows, Mac, or Linux (multiple processor architectures), without relying on any external services or tools.

Running `hedgecut` with one or more folder names should open a multi-pane comparison view. At startup / by default, it should just show a similar tree navigation view as above, so that it doesn't spend additional time on file-by-file comparisons (yet). Files should be lined up side by side if they match in filename. There should be blank rows where a file or folder exists in one tree but not another. Expanding and collapsing folders should apply across all tree panes, so that the files/folders stay lined up.

With multiple trees open at the same time for comparison, the user can then choose how to compare the files between them. Examples:

- Names only (the default)
- Name and creation / modification times
- Size
- Short hash (fast hash of only the beginning and/or end of the files)
- Full contents (complete hash)

They can also do this per-folder or per-file, if they want to perform a more in-depth comparison of only a particular, selected folder or file.


The interface should never hang or freeze up while recomputing these details (such as when switching between comparison modes or selecting a slower comparison like full contents). It should have some kind of per-file/folder progress indicator showing that the comparison is underway (and probably using the same thing to show that tree crawling is underway). And while that's happening, you could still change the comparison mode, and that should cleanly terminate the current comparison and start a new one without having to wait for the current comparison to complete first.

The key is for the interface to remain as fast and responsive as possible, even while tree crawling and comparison is running, without hanging or becoming unresponsive.