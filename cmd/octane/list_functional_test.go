// SPDX-License-Identifier: MIT

//go:build !unit && !integration

package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/evcorehq/octane/cmd/octane/internal/exitcode"
)

// Two stories without a CSMS: one passes, and one fails, since no keyword
// matches its step.
//
//nolint:gosec // G101: the id "wait_accepted" is no credential
const (
	passingStory = `Meta
    Name:      Wait a moment
    Id:        wait_accepted
    Tags:      helper, quick
    Stations:  1
    Timeout:   10s

Scenario: Wait
    When  wait 0s
`

	failingStory = `Meta
    Name:      Unknown step
    Id:        unknown_step
    Tags:      helper
    Stations:  1
    Timeout:   10s

Scenario: Fail
    When  do what no keyword does
`
)

// filterDir writes the two stories and a configuration, and returns the
// arguments that select them and the directory of the reports.
func filterDir(t *testing.T) (global []string, reports string) {
	t.Helper()

	dir := t.TempDir()
	stories := filepath.Join(dir, "stories")

	if err := os.Mkdir(stories, 0o700); err != nil {
		t.Fatalf("mkdir: %v", err)
	}

	writeFile(t, stories, "passing.story", passingStory)
	writeFile(t, stories, "failing.story", failingStory)

	config := writeFile(t, dir, "octane.yml", "storiesDir: "+stories+"\nocppVersion: \"1.6\"\n")

	return []string{"--config", config, "--no-cache"}, filepath.Join(dir, "reports")
}

//nolint:paralleltest // swaps os.Stdout and os.Stderr
func TestListCommand(t *testing.T) {
	global, _ := filterDir(t)

	for _, tc := range []struct {
		name   string
		args   []string
		code   int
		stdout string
		stderr string
	}{
		{
			name: "tag", args: []string{"--tag", "quick"},
			stdout: "ID             OCPP  TAGS          NAME\n" +
				"wait_accepted  1.6   helper,quick  Wait a moment\n",
		},
		{
			name: "tags", args: []string{"--tags"},
			stdout: "TAG     STORIES\nhelper  2\nquick   1\n",
		},
		{
			name: "tags as JSON", args: []string{"--tags", "--format", "json", "--story", "unknown_*"},
			stdout: "[\n  {\n    \"tag\": \"helper\",\n    \"stories\": 1\n  }\n]\n",
		},
		{name: "no match", args: []string{"--tag", "typo"}, stderr: "for OCPP 1.6 (use"},
		{name: "no match as JSON", args: []string{"--tag", "typo", "--format", "json"}, stdout: "[]\n", stderr: "no story"},
		{name: "wrong format", args: []string{"--format", "xml"}, code: exitcode.ConfigError, stderr: "--format"},
		{name: "wrong version", args: []string{"--ocpp-version", "3"}, code: exitcode.ConfigError, stderr: "unknown OCPP version"},
		{
			name: "two sources of ids", args: []string{"--story", "x", "--failed-from", "y"},
			code: exitcode.ConfigError, stderr: "none of the others can be",
		},
	} {
		got := runOctane(t, append(append(global, "list"), tc.args...)...)
		if got.code != tc.code || got.stdout != tc.stdout || !strings.Contains(got.stderr, tc.stderr) {
			t.Errorf("%s: code %d, stdout %q, stderr %q", tc.name, got.code, got.stdout, got.stderr)
		}
	}
}

//nolint:paralleltest // swaps os.Stdout and os.Stderr
func TestListCommand_JSON(t *testing.T) {
	got := runOctane(t, "list", filepath.Dir(validStoryPath), "--ocpp-version", "all", "--format", "json",
		"--story", "boot_sequence_accepted")

	var listed []listedStory
	if err := json.Unmarshal([]byte(got.stdout), &listed); err != nil {
		t.Fatalf("list: %v; stdout %q, stderr %q", err, got.stdout, got.stderr)
	}

	if len(listed) != 1 || listed[0].ID != "boot_sequence_accepted" || listed[0].SpecRef == "" ||
		len(listed[0].Depends) != 1 || listed[0].OCPPVersion != "1.6" {
		t.Errorf("list: %+v", listed)
	}
}

//nolint:paralleltest // swaps os.Stdout and os.Stderr
func TestRunCommand_Filter(t *testing.T) {
	global, reports := filterDir(t)
	run := func(args ...string) cliResult {
		return runOctane(t, append(append(global, "run", "--report-dir", reports), args...)...)
	}

	// The steps depend on each other: --failed-from reads the last report.
	for _, step := range []struct {
		name string
		args []string
		code int
		want string
	}{
		{"no match", []string{"--tag", "typo"}, exitcode.ConfigError, "no story matches"},
		{"one story", []string{"--story", "wait_accepted"}, exitcode.OK, "passed=1 failed=0"},
		{"nothing failed", []string{"--failed-from", reports}, exitcode.OK, "no failed story"},
		{"all", nil, exitcode.TestFailed, "passed=1 failed=1"},
		{"failed ones", []string{"--failed-from", reports}, exitcode.TestFailed, "passed=0 failed=1"},
		{"no report", []string{"--failed-from", reports + "/missing"}, exitcode.ConfigError, "read report"},
	} {
		got := run(step.args...)
		if got.code != step.code || !strings.Contains(got.stdout+got.stderr, step.want) {
			t.Errorf("%s: code %d, stdout %q, stderr %q", step.name, got.code, got.stdout, got.stderr)
		}
	}
}

func TestFailedStories(t *testing.T) {
	t.Parallel()

	path := writeFile(t, t.TempDir(), "octane.json", `{"schemaVersion": 1, "stories": [
		{"testId": "b", "status": "failed"},
		{"testId": "b", "status": "failed"},
		{"testId": "a", "status": "skipped", "cause": "b"},
		{"testId": "c", "status": "skipped"},
		{"testId": "d", "status": "passed"}]}`)

	got, err := failedStories(path)
	if err != nil || strings.Join(got, " ") != "a b" {
		t.Errorf("failedStories = %v, %v, want a and b", got, err)
	}

	broken := writeFile(t, t.TempDir(), "octane.json", "{")
	if _, err := failedStories(broken); err == nil {
		t.Error("failedStories of a broken report: no error")
	}
}
