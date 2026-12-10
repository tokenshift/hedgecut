package main

import (
	"bytes"
	"errors"
	"flag"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/tokenshift/hedgecut/internal/scan"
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
			for _, want := range []string{"hedgecut", "browse, size, and compare directory trees", "hedgecut [options] [path...]", "With no path, lists the current folder; with one path, lists that folder."} {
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

func TestUsageMentionsHelpKey(t *testing.T) {
	t.Parallel()
	if !strings.Contains(usage, "press ? to show the keys") {
		t.Errorf("usage doesn't mention ?:\n%s", usage)
	}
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

func TestPathArgumentWithoutTerminalFails(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	for name, args := range map[string][]string{
		"folder":        {dir},
		"bare help":     {"help"},
		"bare version":  {"version"},
		"dash after --": {"--", "-old"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			got := runWith(args...)
			if got.code != 1 || got.stdout != "" || !strings.Contains(got.stderr, "an interactive terminal is required") {
				t.Errorf("run(%q) = %+v; want code 1, empty stdout, stderr saying a terminal is required", args, got)
			}
		})
	}
}

func TestInvalidPathArgumentsFailWithHint(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	for name, tc := range map[string]struct {
		args []string
		want string
	}{
		"empty path":    {[]string{""}, "path is empty"},
		"two paths":     {[]string{dir, dir}, "only one path is supported"},
		"several paths": {[]string{dir, filepath.Join(dir, "missing"), "."}, "only one path is supported"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			got := runWith(tc.args...)
			if got.code != 2 || got.stdout != "" {
				t.Fatalf("run(%q) = code %d, stdout %q; want code 2, empty stdout", tc.args, got.code, got.stdout)
			}
			for _, want := range []string{tc.want, "--help"} {
				if !strings.Contains(got.stderr, want) {
					t.Errorf("run(%q) stderr missing %q: %q", tc.args, want, got.stderr)
				}
			}
		})
	}
}

// mustOpenFolder calls openFolder and fails the test on error, returning the
// root path and the names of the visible entries.
func mustOpenFolder(t *testing.T, arg string) (string, []string) {
	t.Helper()
	path, dir, err := openFolder(arg)
	if err != nil {
		t.Fatalf("openFolder(%q): %v", arg, err)
	}
	t.Cleanup(func() { _ = dir.Close() })
	entries, err := scan.List(dir)
	if err != nil {
		t.Fatalf("listing %q: %v", arg, err)
	}
	var names []string
	for _, e := range entries {
		names = append(names, e.Name)
	}
	return path, names
}

func mkdirs(t *testing.T, root string, dirs ...string) {
	t.Helper()
	for _, d := range dirs {
		if err := os.MkdirAll(filepath.Join(root, d), 0o755); err != nil {
			t.Fatal(err)
		}
	}
}

func TestOpenFolderOpensGivenFolder(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	mkdirs(t, dir, "sub/a", "sub/b")
	path, names := mustOpenFolder(t, filepath.Join(dir, "sub"))
	if want := filepath.Join(dir, "sub"); path != want {
		t.Errorf("path = %q; want %q", path, want)
	}
	if want := []string{"a", "b"}; !slices.Equal(names, want) {
		t.Errorf("entries = %q; want %q", names, want)
	}
}

func TestOpenFolderCleansAbsolutePath(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	mkdirs(t, dir, "sub")
	sep := string(filepath.Separator)
	arg := dir + sep + "." + sep + "sub" + sep + sep
	if path, _ := mustOpenFolder(t, arg); path != filepath.Join(dir, "sub") {
		t.Errorf("openFolder(%q) path = %q; want %q", arg, path, filepath.Join(dir, "sub"))
	}
}

// TestOpenFolderResolvesRelativePaths changes the working directory, so it
// can't run in parallel.
func TestOpenFolderResolvesRelativePaths(t *testing.T) {
	dir := t.TempDir()
	mkdirs(t, dir, "sub")
	t.Chdir(dir)
	cwd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	sub := filepath.Join(cwd, "sub")
	for arg, want := range map[string]string{
		"sub":        sub,
		"./sub/":     sub,
		"sub/../sub": sub,
		"..":         filepath.Dir(cwd),
		".":          cwd,
	} {
		if path, _ := mustOpenFolder(t, filepath.FromSlash(arg)); path != want {
			t.Errorf("openFolder(%q) path = %q; want %q", arg, path, want)
		}
	}
}

func TestOpenFolderFollowsSymlinkButShowsGivenPath(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	mkdirs(t, dir, "real/inside")
	link := filepath.Join(dir, "link")
	if err := os.Symlink(filepath.Join(dir, "real"), link); err != nil {
		t.Skipf("cannot create symlinks here: %v", err)
	}
	path, names := mustOpenFolder(t, link)
	if path != link {
		t.Errorf("path = %q; want %q", path, link)
	}
	if want := []string{"inside"}; !slices.Equal(names, want) {
		t.Errorf("entries = %q; want %q", names, want)
	}
}

func TestOpenFolderListsHiddenFolder(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	mkdirs(t, dir, ".hidden/visible", ".hidden/.secret")
	// The UI decides whether hidden entries such as .secret are shown.
	if _, names := mustOpenFolder(t, filepath.Join(dir, ".hidden")); !slices.Equal(names, []string{".secret", "visible"}) {
		t.Errorf("entries = %q; want [.secret visible]", names)
	}
}

func TestOpenFolderReportsMissingPath(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "gone")
	_, _, err := openFolder(path)
	if err == nil || err.Error() != path+" does not exist" {
		t.Errorf("openFolder(%q) error = %v; want %q", path, err, path+" does not exist")
	}
}

func TestOpenFolderReportsNonFolder(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(path, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	_, _, err := openFolder(path)
	if err == nil || err.Error() != path+" is not a folder" {
		t.Errorf("openFolder(%q) error = %v; want %q", path, err, path+" is not a folder")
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
	_, _, err := openFolder(path)
	if err == nil {
		t.Fatalf("openFolder(%q) succeeded; want an error", path)
	}
	if want := "cannot read " + path + ": "; !strings.HasPrefix(err.Error(), want) || strings.Count(err.Error(), path) != 1 {
		t.Errorf("openFolder error = %q; want it to start %q and name the path once", err, want)
	}
}

func TestDoesNotTouchFilesystem(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	for _, args := range [][]string{{}, {dir}, {dir, dir}, {""}, {"--help"}, {"--version"}, {"--bogus"}} {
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
