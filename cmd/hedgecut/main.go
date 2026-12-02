// Command hedgecut is a terminal UI for filesystem cleanup: tree size
// calculation combined with side-by-side comparison of directory trees.
//
// Only --help and --version are implemented so far.
package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"runtime/debug"
)

const usage = `hedgecut: browse, size, and compare directory trees in the terminal.

Usage:
  hedgecut [options] [path...]

Options:
  -h, --help     show this help and exit
  --version      show the version and exit
`

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

// run executes hedgecut with the given arguments (excluding the program name)
// and returns the process exit code.
func run(args []string, stdout, stderr io.Writer) int {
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
	// Browsing isn't implemented yet, so paths are accepted and ignored.
	return writeOutput(stdout, stderr, usage)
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
