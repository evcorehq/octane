// SPDX-License-Identifier: MIT

//go:build !unit && !integration

package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/evcorehq/octane/cmd/octane/internal/exitcode"
	"github.com/evcorehq/octane/cmd/octane/internal/skips"
	"github.com/evcorehq/octane/pkg/runner"
)

// needingStory needs the story that passes.
const needingStory = `Meta
    Name:      Wait again
    Id:        wait_again
    Tags:      helper
    Stations:  1
    Timeout:   10s
    Depends:
      - id:    wait_accepted
        scope: per-station

Scenario: Wait
    When  wait 0s
`

// The steps depend on each other: each one works on the same file.
//
//nolint:paralleltest // swaps os.Stdout and os.Stderr
func TestSkipCommand(t *testing.T) {
	global, reports := filterDir(t)
	t.Chdir(t.TempDir())
	writeFile(t, filepath.Join(filepath.Dir(reports), "stories"), "needing.story", needingStory)

	for _, step := range []struct {
		name string
		args []string
		code int
		want string
	}{
		{"no filter", []string{"skip", "add"}, exitcode.ConfigError, "name the stories with --story"},
		{"no match", []string{"skip", "add", "--story", "typo"}, exitcode.ConfigError, "no story matches"},
		{"empty", []string{"skip", "list"}, exitcode.OK, "no skip in octane-skips.yaml"},
		{
			"add",
			[]string{"skip", "add", "--tag", "quick", "--reason", "not built yet", "--by", "Ana"},
			exitcode.OK, "1 story skipped in octane-skips.yaml\n1 more story depends on a skipped story",
		},
		{"list", []string{"skip", "list"}, exitcode.OK, "Ana  not built yet"},
		{"run", []string{"run", "--report-dir", reports}, exitcode.TestFailed, "passed=0 failed=2 skipped=1"},
		{"run says so", []string{"run", "--report-dir", ""}, exitcode.TestFailed, "holds 1 skipped story"},
		{
			"run them",
			[]string{"run", "--report-dir", "", "--ignore-skips"},
			exitcode.TestFailed, "passed=2 failed=1 skipped=0",
		},
		{"missing file", []string{"run", "--skips", "none.yaml"}, exitcode.ConfigError, "none.yaml"},
		{"remove others", []string{"skip", "remove", "--story", "typo"}, exitcode.OK, "0 stories run again, 1 still"},
		{"remove", []string{"skip", "remove", "--story", "wait_*"}, exitcode.OK, "1 story runs again, 0 still"},
		{"run again", []string{"run", "--report-dir", ""}, exitcode.TestFailed, "passed=2 failed=1 skipped=0"},
		{"wrong format", []string{"skip", "list", "--format", "xml"}, exitcode.ConfigError, "--format"},
	} {
		got := runOctane(t, slices.Concat(global, step.args)...)
		if got.code != step.code || !strings.Contains(got.stdout+got.stderr, step.want) {
			t.Errorf("%s: code %d, stdout %q, stderr %q", step.name, got.code, got.stdout, got.stderr)
		}
	}

	report, err := parseReport(reports)
	if err != nil {
		t.Fatal(err)
	}

	for _, story := range report.Stories {
		if story.TestID == "wait_accepted" &&
			(story.Failure != "skip" || story.Skip == nil || story.Skip.Reason != "not built yet" || story.Skip.By != "Ana") {
			t.Errorf("the report has %+v", story)
		}
	}
}

// With a connection profile the skips stand beside it.
//
//nolint:paralleltest // swaps os.Stdout and os.Stderr
func TestSkipCommand_Connection(t *testing.T) {
	global, _ := filterDir(t)
	t.Chdir(t.TempDir())

	if err := os.Mkdir("connections", 0o700); err != nil {
		t.Fatal(err)
	}

	writeFile(t, "connections", "lab.yaml", "csmsEndpoint: ws://csms:1\n")

	run := func(args ...string) cliResult { return runOctane(t, slices.Concat(global, args)...) }

	if got := run("skip", "add", "--connection", "lab", "--story", "unknown_step"); got.code != exitcode.OK {
		t.Fatalf("add: %+v", got)
	}

	var listed []listedSkip

	got := run("skip", "list", "--connection", "lab", "--format", "json")
	if err := json.Unmarshal([]byte(got.stdout), &listed); err != nil || len(listed) != 1 || listed[0].At == nil {
		t.Errorf("list: %v, %+v", err, got)
	}

	if _, err := os.Stat(filepath.Join("connections", "lab.skips.yaml")); err != nil {
		t.Error(err)
	}

	got = run("run", "--connection", "lab", "--report-dir", "", "--story", "unknown_step", "--progress", "text")
	if !strings.Contains(got.stdout, "skipped on purpose") {
		t.Errorf("run: %+v", got)
	}

	got = run("skip", "remove", "--connection", "lab", "--tag", "helper")
	if !strings.Contains(got.stdout, "1 story runs") {
		t.Errorf("remove: %+v", got)
	}

	if got := run("skip", "list", "--connection", "none"); got.code != exitcode.ConfigError {
		t.Errorf("unknown connection: %+v", got)
	}
}

// The TUI keeps what "octane skip" wrote to the file meanwhile.
func TestChangeSkips(t *testing.T) {
	t.Parallel()

	path := writeFile(t, t.TempDir(), "skips.yaml", "skips:\n  - story: first\n")
	flags := &runFlagsT{skipsFile: path}

	got, err := changeSkips(flags, func(set skips.Set) { set["second"] = runner.Skip{Reason: "late"} })
	if err != nil || len(got) != 2 {
		t.Fatalf("changeSkips = %v, %v", got, err)
	}

	read, err := skips.Load(path)
	if err != nil || read["second"].Reason != "late" {
		t.Errorf("the file has %v, %v", read, err)
	}

	writeFile(t, filepath.Dir(path), "skips.yaml", "[")

	if _, err := changeSkips(flags, func(skips.Set) {}); err == nil {
		t.Error("changeSkips of a broken file: no error")
	}
}
