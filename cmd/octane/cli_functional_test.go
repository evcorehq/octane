// SPDX-License-Identifier: MIT

//go:build !unit && !integration

package main

import (
	"bytes"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/evcorehq/octane/cmd/octane/internal/exitcode"
	"github.com/evcorehq/octane/pkg/runner"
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

	registerOnce.Do(registerKeywords)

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

		result.code = exitCode(root, root.Execute)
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

	got = runOctane(t, "validate", "stories", t.TempDir())
	if got.code != exitcode.ConfigError || !strings.Contains(got.stderr, "no .story file") {
		t.Errorf("no story: exit code %d, stderr %q", got.code, got.stderr)
	}

	link := filepath.Join(t.TempDir(), "link")
	if err := os.Symlink(dir, link); err != nil {
		t.Fatal(err)
	}

	if got = runOctane(t, "validate", "stories", link); !strings.Contains(got.stdout, filepath.Join(link, "ok.story")) {
		t.Errorf("link to a folder: stdout %q", got.stdout)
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

// A step of one OCPP version resolves without the version.
//
//nolint:paralleltest // swaps os.Stdout and os.Stderr
func TestKeywordsResolve_versions(t *testing.T) {
	got := runOctane(t, "keywords", "resolve", `station "CP01" sends Heartbeat`)
	for _, want := range []string{"version: 1.6\n", "version: 2.0.1\n", "version: 2.1\n"} {
		if strings.Count(got.stdout, want) != 1 {
			t.Errorf("stdout %q, want %q once", got.stdout, want)
		}
	}

	got = runOctane(t, "keywords", "resolve", "the CSMS refused the connection")
	if want := "closest: \"the CSMS refuses the connection\"\n"; strings.Count(got.stdout, want) != 1 {
		t.Errorf("stdout %q, want a suggestion", got.stdout)
	}

	got = runOctane(t, "keywords", "resolve", "open a WebSocket to ws://csms as station CP01")
	if strings.Count(got.stdout, "pattern: ") != 1 {
		t.Errorf("stdout %q, want one keyword of every version", got.stdout)
	}
}

// The cache commands use the cache directory of the configuration, as
// "octane run" does.
//
//nolint:paralleltest // sets environment variables and swaps os.Stdout
func TestCacheInfo_configFile(t *testing.T) {
	dir := t.TempDir()
	file := writeFile(t, dir, "octane.yml", "cacheDir: /file/cache\n")

	t.Setenv("OCTANE_CACHE_DIR", "")

	if got := runOctane(t, "--config", file, "cache", "info"); got.stdout != "cache dir: /file/cache\n" {
		t.Errorf("from octane.yml: stdout %q", got.stdout)
	}

	t.Setenv("OCTANE_CACHE_DIR", "/env/cache")

	if got := runOctane(t, "--config", file, "cache", "info"); got.stdout != "cache dir: /env/cache\n" {
		t.Errorf("from the environment: stdout %q", got.stdout)
	}

	bad := writeFile(t, dir, "bad.yml", "cacheDir: [\n")
	if got := runOctane(t, "--config", bad, "cache", "clear"); got.code != exitcode.ConfigError {
		t.Errorf("wrong octane.yml: code %d, stdout %q", got.code, got.stdout)
	}
}

// The help of --max-age gives examples that the flag takes.
func TestCachePrune_examplesOfHelp(t *testing.T) {
	t.Parallel()

	usage := newCachePruneCmd(&globalFlagsT{}).Flags().Lookup("max-age").Usage
	_, examples, _ := strings.Cut(strings.TrimSuffix(usage, ")"), "e.g. ")

	for example := range strings.SplitSeq(examples, ", ") {
		if _, err := time.ParseDuration(example); err != nil {
			t.Errorf("--max-age %s: %v", example, err)
		}
	}
}

// A flag also turns off what octane.yml turns on.
//
//nolint:paralleltest // swaps os.Stdout and os.Stderr
func TestRunCommand_flagTurnsOff(t *testing.T) {
	config := writeFile(t, t.TempDir(), "octane.yml", "insecureSkipVerify: true\n")

	got := runOctane(t, "--config", config, "run", "--insecure-skip-verify=false", "--story", "none",
		"--csms-endpoint", "ws://127.0.0.1:9", validStoryPath)
	if got.code != exitcode.ConfigError || strings.Contains(got.stderr, "TLS") {
		t.Errorf("code %d, stderr %q, want no warning about TLS", got.code, got.stderr)
	}
}

// A name with glob characters is not a pattern.
func TestReportFile_globCharacters(t *testing.T) {
	t.Parallel()

	dir := filepath.Join(t.TempDir(), "reports [1]")
	run := filepath.Join(dir, "run-1")

	if err := os.MkdirAll(run, 0o700); err != nil {
		t.Fatal(err)
	}

	want := writeFile(t, run, reportFileName, "{}")

	if got, err := reportFile(dir); err != nil || got != want {
		t.Errorf("reportFile = %q, %v, want %q", got, err, want)
	}

	if got, err := runDirs(dir); err != nil || !slices.Equal(got, []string{run}) {
		t.Errorf("runDirs = %q, %v, want %q", got, err, run)
	}
}

// A report that could not be written has no directory to show.
func TestWriteReports_failure(t *testing.T) {
	t.Parallel()

	file := writeFile(t, t.TempDir(), "file", "")

	got, err := writeReports(
		&runner.RunResult{RunID: "r1"},
		&runFlagsT{reportDir: file, reportFormats: []string{"json"}},
	)
	if err == nil || got != "" {
		t.Errorf("writeReports = %q, %v, want an error alone", got, err)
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
	globalFlags := &globalFlagsT{configPath: filepath.Join(t.TempDir(), "octane.yml")}

	t.Setenv("OCTANE_CACHE_DIR", "/tmp/octane-env")

	got, err := resolveCacheDirForCLI(globalFlags)
	if err != nil || got != "/tmp/octane-env" {
		t.Errorf("from OCTANE_CACHE_DIR: got %q, %v", got, err)
	}

	t.Setenv("OCTANE_CACHE_DIR", "")
	t.Setenv("XDG_CACHE_HOME", "/tmp/xdg")

	got, err = resolveCacheDirForCLI(globalFlags)
	if err != nil || got != filepath.Join("/tmp/xdg", "octane", cacheDirName) {
		t.Errorf("from XDG_CACHE_HOME: got %q, %v", got, err)
	}

	t.Setenv("XDG_CACHE_HOME", "")
	t.Setenv("HOME", "/tmp/home")

	got, err = resolveCacheDirForCLI(globalFlags)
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
	if got.code != 64 {
		t.Errorf("completion tcsh: exit code %d, want 64", got.code)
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

	story, err := os.ReadFile("../../scenarios/v16/station_connection_established.story")
	if err != nil {
		t.Fatalf("read story: %v", err)
	}

	storiesDir := filepath.Join(dir, "stories")
	if err := os.Mkdir(storiesDir, 0o700); err != nil {
		t.Fatalf("mkdir: %v", err)
	}

	writeFile(t, storiesDir, "connect.story", string(story))

	config := writeFile(t, dir, "octane.yml", "storiesDir: "+storiesDir+"\n"+
		"ocppVersion: \"1.6\"\nmaxParallel: 1\nparameters:\n  connectionTimeOut: \"2s\"\n")
	reportDir := filepath.Join(dir, "reports")

	// Port 9 (discard) on localhost refuses the connection, so the story
	// fails fast and the run exits with the test-failed code.
	got := runOctane(t,
		"--config", config, "--cache-dir", filepath.Join(dir, "cache"), "--no-cache",
		"run", "--csms-endpoint", "ws://127.0.0.1:9", "--report-dir", reportDir,
		"--shard", "1/1", "--max-parallel", "1", "--param", "connectorId=1",
		"--ocpp-version", "1.6",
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
		{name: "no story", args: []string{"--config", filepath.Join(dir, "ok.yml"), "run", t.TempDir()}},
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
