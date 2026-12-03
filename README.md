# Hedgecut

Hedgecut (`hedgecut`) is a terminal-base UI for filesystem cleanup, combining tree size calculation (ala Disk Inventory X or WinDirStat) with left-right comparison and reconciliation (ala WinMerge).

## Usage

Hedgecut is in early development: it can list a folder with each entry's details, but navigation, folder sizes, and comparison aren't implemented yet; see the [roadmap](docs/ROADMAP.md) for what's planned.

```sh
hedgecut             # list the current folder
hedgecut <folder>    # list that folder
hedgecut --help      # show usage
hedgecut --version   # show the installed version
```

Running `hedgecut` with no arguments lists the immediate contents of the current folder, folders first, with hidden files left out. Give it a folder path to list that folder instead; it accepts one path for now. Each entry shows its type (from its extension, e.g. Image or Archive), size, and modification time, plus its creation time when the folder's filesystem records one; on a narrow terminal, the less important columns are hidden. Scroll with the arrow keys, Page Up/Page Down, and Home/End, and quit with `q` or `Ctrl+C`.
