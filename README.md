# Hedgecut

Hedgecut (`hedgecut`) is a terminal-based UI for filesystem cleanup, combining tree size calculation (ala Disk Inventory X or WinDirStat) with left-right comparison and reconciliation (ala WinMerge).

Hedgecut is in early development: it can browse a folder tree with each entry's details and each folder's total size, but comparison isn't implemented yet; see the [roadmap](docs/ROADMAP.md) for what's planned.

## Installation

With [Homebrew](https://brew.sh) (macOS or Linux), run:

```sh
brew install tokenshift/tap/hedgecut
```

With [Go](https://go.dev/dl/) installed, run:

```sh
go install github.com/tokenshift/hedgecut/cmd/hedgecut@latest
```

This puts `hedgecut` in `$(go env GOPATH)/bin`, which needs to be on your `PATH`.

Otherwise, download the binary for your platform from the [releases page](https://github.com/tokenshift/hedgecut/releases).

## Usage

```sh
hedgecut             # browse the current folder
hedgecut <folder>    # browse that folder
hedgecut --help      # show usage
hedgecut --version   # show the installed version
```

Each folder shows the total size of everything beneath it, counted in the background. Use the arrow keys or the mouse to move around and expand folders, press a column's number or click its heading to sort by it, and press `q` to quit. Press `?` to see every key and mouse action, and see the [guide](docs/guide.md) for what the screen shows and how Hedgecut behaves.

## License

Hedgecut is released under the [MIT License](LICENSE).
