// Command hedgecut is a terminal UI for filesystem cleanup: tree size
// calculation combined with side-by-side comparison of directory trees.
//
// With no arguments it lists the current folder. Path arguments aren't
// supported yet and print usage.
package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"os"
	"runtime/debug"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/term"

	"gitlab.com/tokenshift/hedgecut/internal/tui"
)

const usage = `hedgecut: browse, size, and compare directory trees in the terminal.

Usage:
  hedgecut [options] [path...]

With no path, lists the current folder.

Options:
  -h, --help     show this help and exit
  --version      show the version and exit
`

func main() {
	os.Exit(run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
}

// run executes hedgecut with the given arguments (excluding the program name)
// and returns the process exit code.
func run(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	flags, showVersion := newFlagSet()
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return writeOutput(stdout, stderr, usage)
		}
		reportError(stderr, fmt.Sprintf("%v\nRun 'hedgecut --help' for usage.", err))
		return 2
	}
	if *showVersion {
		return writeOutput(stdout, stderr, versionLine(buildVersion())+"\n")
	}
	if flags.NArg() > 0 {
		// Opening given paths isn't implemented yet.
		return writeOutput(stdout, stderr, usage)
	}
	return runUI(stdin, stdout, stderr)
}

// runUI lists the current folder in the terminal UI until the user quits.
// Anything that would stop the UI from starting is reported before it takes
// over the screen.
func runUI(stdin io.Reader, stdout, stderr io.Writer) int {
	if !isTerminal(stdin) || !isTerminal(stdout) {
		reportError(stderr, "an interactive terminal is required")
		return 1
	}
	path, err := os.Getwd()
	if err != nil {
		reportError(stderr, fmt.Sprintf("cannot read the current folder: %v", err))
		return 1
	}
	dir, err := openFolder(path)
	if err != nil {
		reportError(stderr, err.Error())
		return 1
	}
	final, err := tea.NewProgram(tui.New(path, dir), tea.WithInput(stdin), tea.WithOutput(stdout)).Run()
	if err != nil {
		reportError(stderr, err.Error())
		return 1
	}
	if err := final.(tui.Model).Err(); err != nil {
		reportError(stderr, folderError(path, err).Error())
		return 1
	}
	return 0
}

// openFolder opens the folder at path for listing, so that an unreadable
// folder is reported before the UI starts.
func openFolder(path string) (*os.File, error) {
	dir, err := os.Open(path)
	if err != nil {
		return nil, folderError(path, err)
	}
	return dir, nil
}

// folderError describes a failure to read the folder at path. It names the
// path once, dropping the operation and path that err may already carry.
func folderError(path string, err error) error {
	if pathErr, ok := errors.AsType[*fs.PathError](err); ok {
		err = pathErr.Err
	}
	return fmt.Errorf("cannot read %s: %w", path, err)
}

// isTerminal reports whether f is an interactive terminal.
func isTerminal(f any) bool {
	file, ok := f.(*os.File)
	return ok && term.IsTerminal(file.Fd())
}

// writeOutput writes s to stdout and returns the exit code: 0, or 1 if the
// write failed (e.g. a closed pipe), which is reported on stderr.
func writeOutput(stdout, stderr io.Writer, s string) int {
	if _, err := io.WriteString(stdout, s); err != nil {
		reportError(stderr, fmt.Sprintf("writing output: %v", err))
		return 1
	}
	return 0
}

// reportError writes a hedgecut error message to stderr. A failure to write
// to stderr is ignored, since there is nowhere left to report it.
func reportError(stderr io.Writer, message string) {
	_, _ = fmt.Fprintf(stderr, "hedgecut: %s\n", message)
}

// newFlagSet returns hedgecut's flag set, with its own error and usage output
// silenced so run controls what is written where, and a pointer to the
// --version flag's value.
func newFlagSet() (*flag.FlagSet, *bool) {
	flags := flag.NewFlagSet("hedgecut", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	showVersion := flags.Bool("version", false, "show the version and exit")
	return flags, showVersion
}

// buildVersion returns the main module version the Go toolchain stamped into
// the binary: the release tag for a clean tagged checkout, otherwise a
// pseudo-version or "(devel)".
func buildVersion() string {
	info, ok := debug.ReadBuildInfo()
	if !ok {
		return "(devel)"
	}
	return info.Main.Version
}

func versionLine(version string) string {
	return "hedgecut " + version
}
