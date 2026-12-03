package main

import (
	"bytes"
	"errors"
	"flag"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

type result struct {
	code   int
	stdout string
	stderr string
}

func runWith(args ...string) result {
	var stdout, stderr bytes.Buffer
	code := run(args, strings.NewReader(""), &stdout, &stderr)
	return result{code, stdout.String(), stderr.String()}
}

func TestHelpPrintsUsageAndExitsZero(t *testing.T) {
	t.Parallel()
	for _, arg := range []string{"-h", "-help", "--help"} {
		t.Run(arg, func(t *testing.T) {
			t.Parallel()
			got := runWith(arg)
			if got.code != 0 || got.stderr != "" {
				t.Fatalf("run(%q) = code %d, stderr %q; want code 0, empty stderr", arg, got.code, got.stderr)
			}
			for _, want := range []string{"hedgecut", "browse, size, and compare directory trees", "hedgecut [options] [path...]", "With no path, lists the current folder."} {
				if !strings.Contains(got.stdout, want) {
					t.Errorf("usage missing %q:\n%s", want, got.stdout)
				}
			}
		})
	}
}

func TestUsageListsEveryOption(t *testing.T) {
	t.Parallel()
	if !strings.Contains(usage, "-h, --help") {
		t.Errorf("usage missing -h, --help:\n%s", usage)
	}
	flags, _ := newFlagSet()
	flags.VisitAll(func(f *flag.Flag) {
		if !strings.Contains(usage, "--"+f.Name) {
			t.Errorf("usage missing --%s:\n%s", f.Name, usage)
		}
	})
}

func TestVersionPrintsOneLineAndExitsZero(t *testing.T) {
	t.Parallel()
	got := runWith("--version")
	if got.code != 0 || got.stderr != "" {
		t.Fatalf("run(--version) = code %d, stderr %q; want code 0, empty stderr", got.code, got.stderr)
	}
	if !strings.HasPrefix(got.stdout, "hedgecut ") || strings.Count(got.stdout, "\n") != 1 || !strings.HasSuffix(got.stdout, "\n") {
		t.Errorf("run(--version) stdout = %q; want one line starting %q", got.stdout, "hedgecut ")
	}
}

func TestVersionLineShowsBuildVersion(t *testing.T) {
	t.Parallel()
	for _, version := range []string{"v1.2.3", "(devel)", "v0.0.0-20261202120000-abcdef123456+dirty"} {
		if got, want := versionLine(version), "hedgecut "+version; got != want {
			t.Errorf("versionLine(%q) = %q; want %q", version, got, want)
		}
	}
}

func TestUnknownOptionFailsWithHint(t *testing.T) {
	t.Parallel()
	got := runWith("--bogus")
	if got.code != 2 || got.stdout != "" {
		t.Fatalf("run(--bogus) = code %d, stdout %q; want code 2, empty stdout", got.code, got.stdout)
	}
	for _, want := range []string{"-bogus", "--help"} {
		if !strings.Contains(got.stderr, want) {
			t.Errorf("stderr missing %q: %q", want, got.stderr)
		}
	}
}

func TestNoArgumentsWithoutTerminalFails(t *testing.T) {
	t.Parallel()
	got := runWith()
	if got.code != 1 || got.stdout != "" {
		t.Fatalf("run() = code %d, stdout %q; want code 1, empty stdout", got.code, got.stdout)
	}
	if !strings.Contains(got.stderr, "an interactive terminal is required") {
		t.Errorf("stderr = %q; want it to say a terminal is required", got.stderr)
	}
}

func TestOpenFolderReportsMissingFolder(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "gone")
	_, err := openFolder(path)
	if err == nil {
		t.Fatalf("openFolder(%q) succeeded; want an error", path)
	}
	if want := "cannot read " + path + ": "; !strings.HasPrefix(err.Error(), want) || strings.Count(err.Error(), path) != 1 {
		t.Errorf("openFolder error = %q; want it to start %q and name the path once", err, want)
	}
}

func TestOpenFolderReportsUnreadableFolder(t *testing.T) {
	t.Parallel()
	if runtime.GOOS == "windows" || os.Geteuid() == 0 {
		t.Skip("permission bits don't stop this user from reading folders")
	}
	path := t.TempDir()
	if err := os.Chmod(path, 0); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(path, 0o755) })
	_, err := openFolder(path)
	if err == nil {
		t.Fatalf("openFolder(%q) succeeded; want an error", path)
	}
	if want := "cannot read " + path + ": "; !strings.HasPrefix(err.Error(), want) {
		t.Errorf("openFolder error = %q; want it to start %q", err, want)
	}
}

func TestPathArgumentsPrintUsage(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	help := runWith("--help")
	for name, args := range map[string][]string{
		"existing dir":  {dir},
		"missing path":  {filepath.Join(dir, "missing")},
		"several paths": {dir, filepath.Join(dir, "missing"), "."},
		"bare help":     {"help"},
		"bare version":  {"version"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			if got := runWith(args...); got != help {
				t.Errorf("run(%q) = %+v; want same as run(--help) = %+v", args, got, help)
			}
		})
	}
}

func TestDoesNotTouchFilesystem(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	for _, args := range [][]string{{}, {dir}, {"--help"}, {"--version"}, {"--bogus"}} {
		runWith(args...)
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 0 {
		t.Errorf("directory %s has %d entries after run; want none", dir, len(entries))
	}
}

type failingWriter struct{}

func (failingWriter) Write([]byte) (int, error) { return 0, errors.New("closed pipe") }

func TestOutputWriteFailureExitsOne(t *testing.T) {
	t.Parallel()
	var stderr bytes.Buffer
	if code := run([]string{"--version"}, strings.NewReader(""), failingWriter{}, &stderr); code != 1 {
		t.Errorf("run with failing stdout = code %d; want 1", code)
	}
	if !strings.Contains(stderr.String(), "closed pipe") {
		t.Errorf("stderr = %q; want it to report the write error", stderr.String())
	}
}
