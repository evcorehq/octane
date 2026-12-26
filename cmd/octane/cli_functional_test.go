// SPDX-License-Identifier: MIT

//go:build !unit && !integration

package main

import (
	"bytes"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/evcorehq/octane/cmd/octane/internal/exitcode"
	"github.com/evcorehq/octane/pkg/keywords/lifecycle"
	"github.com/evcorehq/octane/pkg/keywords/ocpp16"
	"github.com/evcorehq/octane/pkg/keywords/primitive"
)

// The tests in this file run the octane command tree in process. The
// commands write to os.Stdout and os.Stderr and exit through dieErrf, so
// each test swaps the two files and recovers the exit panic. They do not
// call t.Parallel: Go runs them before every parallel test of the package,
// so no other test writes to the swapped files meanwhile.

// registerOnce registers the keyword packages the way Execute does. The
// registry refuses a second registration of a pattern.
var registerOnce sync.Once

// cliResult is what one in-process run of octane printed and returned.
type cliResult struct {
	stdout string
	stderr string
	code   int
}

// captureFile replaces *target with a pipe and returns a function that
// restores it and returns what was written.
func captureFile(t *testing.T, target **os.File) func() string {
	t.Helper()

	reader, writer, err := os.Pipe()
	if err != nil {
		t.Fatalf("pipe: %v", err)
	}

	saved := *target
	*target = writer

	var buf bytes.Buffer

	done := make(chan struct{})

	go func() {
		_, _ = io.Copy(&buf, reader)

		close(done)
	}()

	return func() string {
		*target = saved
		_ = writer.Close()

		<-done

		_ = reader.Close()

		return buf.String()
	}
}

// runOctane runs the octane command tree with args and returns its output
// and exit code.
func runOctane(t *testing.T, args ...string) cliResult {
	t.Helper()

	registerOnce.Do(func() {
		primitive.Register()
		lifecycle.Register()
		ocpp16.Register()
	})

	stopStdout := captureFile(t, &os.Stdout)
	stopStderr := captureFile(t, &os.Stderr)

	result := cliResult{stdout: "", stderr: "", code: exitcode.OK}

	func() {
		defer func() {
			if recovered := recover(); recovered != nil {
				exit, ok := recovered.(exitPanic)
				if !ok {
					panic(recovered)
				}

				result.code = exit.code
			}
		}()

		root := newRootCmd()
		root.SetArgs(args)

		if err := root.Execute(); err != nil {
			result.code = exitcode.ToolError
		}
	}()

	result.stdout = stopStdout()
	result.stderr = stopStderr()

	return result
}

// writeFile writes content to dir/name and returns the path.
func writeFile(t *testing.T, dir, name, content string) string {
	t.Helper()

	path := filepath.Join(dir, name)

	//nolint:gosec // G306/G703: the path is a test temp directory.
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatalf("write %s: %v", name, err)
	}

	return path
}

// validStoryPath is a story of the scenario library that parses.
const validStoryPath = "../../scenarios/v16/boot_sequence_accepted.story"

//nolint:paralleltest // swaps os.Stdout and os.Stderr
func TestValidateStories(t *testing.T) {
	dir := t.TempDir()

	story, err := os.ReadFile(validStoryPath)
	if err != nil {
		t.Fatalf("read story: %v", err)
	}

	writeFile(t, dir, "ok.story", string(story))
	writeFile(t, dir, "notes.txt", "not a story")

	got := runOctane(t, "validate", "stories", dir)
	if got.code != exitcode.OK {
		t.Fatalf("exit code = %d, want %d; stderr %q", got.code, exitcode.OK, got.stderr)
	}

	if !strings.Contains(got.stdout, "OK: "+filepath.Join(dir, "ok.story")) {
		t.Errorf("stdout = %q, want an OK line for ok.story", got.stdout)
	}

	if strings.Contains(got.stdout, "notes.txt") {
		t.Errorf("stdout = %q, want no line for a file that is not a story", got.stdout)
	}

	bad := writeFile(t, t.TempDir(), "bad.story", "this is not a story\n")

	got = runOctane(t, "validate", "stories", bad)
	if got.code != exitcode.ConfigError {
		t.Errorf("exit code = %d, want %d", got.code, exitcode.ConfigError)
	}

	if !strings.Contains(got.stderr, "ERROR: "+bad) {
		t.Errorf("stderr = %q, want an ERROR line for bad.story", got.stderr)
	}

	got = runOctane(t, "validate", "stories", filepath.Join(dir, "missing"))
	if got.code != exitcode.ToolError {
		t.Errorf("missing path: exit code = %d, want %d", got.code, exitcode.ToolError)
	}
}

//nolint:paralleltest // swaps os.Stdout and os.Stderr
func TestKeywordsCommands(t *testing.T) {
	got := runOctane(t, "keywords", "list")
	if got.code != exitcode.OK || !strings.Contains(got.stdout, "open a WebSocket to {url:string}") {
		t.Errorf("keywords list: code %d, stdout %q", got.code, got.stdout)
	}

	got = runOctane(t, "keywords", "resolve", "open a WebSocket to ws://csms as station CP01")
	if got.code != exitcode.OK || !strings.Contains(got.stdout, "pattern: ") {
		t.Errorf("keywords resolve: code %d, stdout %q", got.code, got.stdout)
	}

	got = runOctane(t, "keywords", "resolve", "open a WebSockets to somewhere")
	if got.code != exitcode.OK || !strings.Contains(got.stdout, "no match for: ") {
		t.Errorf("keywords resolve, no match: code %d, stdout %q", got.code, got.stdout)
	}
}

//nolint:paralleltest // swaps os.Stdout and os.Stderr
func TestCacheCommands(t *testing.T) {
	cacheDir := filepath.Join(t.TempDir(), "cache")

	got := runOctane(t, "--cache-dir", cacheDir, "cache", "info")
	if got.stdout != "cache dir: "+cacheDir+"\n" {
		t.Errorf("cache info: stdout %q", got.stdout)
	}

	got = runOctane(t, "--cache-dir", cacheDir, "cache", "prune", "--max-age", "1h")
	if got.code != exitcode.OK || got.stdout != "pruned cache\n" {
		t.Errorf("cache prune: code %d, stdout %q, stderr %q", got.code, got.stdout, got.stderr)
	}

	got = runOctane(t, "--cache-dir", cacheDir, "cache", "clear")
	if got.code != exitcode.OK || got.stdout != "cache cleared\n" {
		t.Errorf("cache clear: code %d, stdout %q", got.code, got.stdout)
	}

	if info, err := os.Stat(filepath.Join(cacheDir, "results")); err != nil || !info.IsDir() {
		t.Errorf("cache clear: results dir missing: %v", err)
	}

	first := runOctane(t, "cache", "key", "boot_sequence_accepted")
	second := runOctane(t, "cache", "key", "boot_sequence_accepted")

	if first.stdout == "" || first.stdout != second.stdout {
		t.Errorf("cache key: want one stable hash, got %q and %q", first.stdout, second.stdout)
	}
}

//nolint:paralleltest // sets environment variables and swaps os.Stdout
func TestResolveCacheDirForCLI(t *testing.T) {
	t.Setenv("OCTANE_CACHE_DIR", "/tmp/octane-env")

	got, err := resolveCacheDirForCLI(&globalFlagsT{})
	if err != nil || got != "/tmp/octane-env" {
		t.Errorf("from OCTANE_CACHE_DIR: got %q, %v", got, err)
	}

	t.Setenv("OCTANE_CACHE_DIR", "")
	t.Setenv("XDG_CACHE_HOME", "/tmp/xdg")

	got, err = resolveCacheDirForCLI(&globalFlagsT{})
	if err != nil || got != filepath.Join("/tmp/xdg", "octane", cacheDirName) {
		t.Errorf("from XDG_CACHE_HOME: got %q, %v", got, err)
	}

	t.Setenv("XDG_CACHE_HOME", "")
	t.Setenv("HOME", "/tmp/home")

	got, err = resolveCacheDirForCLI(&globalFlagsT{})
	if err != nil || got != filepath.Join("/tmp/home", ".cache", "octane", cacheDirName) {
		t.Errorf("from HOME: got %q, %v", got, err)
	}
}

//nolint:paralleltest // swaps os.Stdout and os.Stderr
func TestCompletionCommand(t *testing.T) {
	for _, shell := range []string{"bash", "zsh", "fish", "powershell"} {
		got := runOctane(t, "completion", shell)
		if got.code != exitcode.OK || got.stdout == "" {
			t.Errorf("completion %s: code %d, %d bytes", shell, got.code, len(got.stdout))
		}
	}

	got := runOctane(t, "completion", "tcsh")
	if got.code == exitcode.OK {
		t.Errorf("completion tcsh: exit code %d, want an error", got.code)
	}
}

//nolint:paralleltest // swaps os.Stdout and os.Stderr
func TestGenManPagesCommand(t *testing.T) {
	outDir := filepath.Join(t.TempDir(), "man")

	got := runOctane(t, "gen-manpages", "--out", outDir)
	if got.code != exitcode.OK {
		t.Fatalf("gen-manpages: code %d, stderr %q", got.code, got.stderr)
	}

	if _, err := os.Stat(filepath.Join(outDir, "octane.1")); err != nil {
		t.Errorf("gen-manpages: octane.1 missing: %v", err)
	}
}

//nolint:paralleltest // swaps os.Stdout and os.Stderr
func TestRunCommand_CSMSUnreachable(t *testing.T) {
	dir := t.TempDir()

	story, err := os.ReadFile(validStoryPath)
	if err != nil {
		t.Fatalf("read story: %v", err)
	}

	storiesDir := filepath.Join(dir, "stories")
	if err := os.Mkdir(storiesDir, 0o700); err != nil {
		t.Fatalf("mkdir: %v", err)
	}

	writeFile(t, storiesDir, "boot.story", string(story))

	config := writeFile(t, dir, "octane.yml", "storiesDir: "+storiesDir+"\n"+
		"ocppVersion: \"1.6\"\nmaxParallel: 1\nparameters:\n  connectionTimeOut: \"2s\"\n")
	reportDir := filepath.Join(dir, "reports")

	// Port 9 (discard) on localhost refuses the connection, so the story
	// fails fast and the run exits with the test-failed code.
	got := runOctane(t,
		"--config", config, "--cache-dir", filepath.Join(dir, "cache"), "--no-cache",
		"run", "--csms-endpoint", "ws://127.0.0.1:9", "--report-dir", reportDir,
		"--shard", "1/1", "--max-parallel", "1", "--param", "connectorId=1",
		"--ocpp-version", "1.6", "--fail-on", "major",
	)
	if got.code != exitcode.TestFailed {
		t.Fatalf("run: exit code %d, want %d; stdout %q; stderr %q",
			got.code, exitcode.TestFailed, got.stdout, got.stderr)
	}

	if !strings.Contains(got.stdout, "passed=0 failed=1") {
		t.Errorf("run: stdout %q, want the summary of one failed story", got.stdout)
	}

	if !strings.Contains(got.stdout, "report-dir="+reportDir) {
		t.Errorf("run: stdout %q, want the report directory", got.stdout)
	}

	// The reports are there although the run failed.
	for _, name := range []string{"octane.json", "junit.xml", "output.xml"} {
		files, err := filepath.Glob(filepath.Join(reportDir, "*", name))
		if err != nil || len(files) != 1 {
			t.Errorf("run: got %d files %s (%v), want one", len(files), name, err)
		}
	}
}

//nolint:paralleltest // swaps os.Stdout and os.Stderr
func TestRunCommand_ConfigErrors(t *testing.T) {
	dir := t.TempDir()

	for _, tc := range []struct {
		name string
		args []string
	}{
		{name: "invalid config", args: []string{"--config", writeFile(t, dir, "bad.yml", "maxParallel: [\n"), "run"}},
		{name: "bad shard", args: []string{
			"--config", writeFile(t, dir, "ok.yml", "ocppVersion: \"1.6\"\n"),
			"run", "--shard", "2/1",
		}},
		{name: "bad param", args: []string{"--config", filepath.Join(dir, "ok.yml"), "run", "--param", "novalue"}},
		{name: "bad report format", args: []string{
			"--config", filepath.Join(dir, "ok.yml"), "run", "--report-format", "junit,pdf",
		}},
	} {
		got := runOctane(t, tc.args...)
		if got.code != exitcode.ConfigError {
			t.Errorf("%s: exit code %d, want %d; stderr %q", tc.name, got.code, exitcode.ConfigError, got.stderr)
		}
	}
}
