// SPDX-License-Identifier: MIT

//go:build !unit && !integration

package main

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/spf13/cobra"

	"github.com/evcorehq/octane/cmd/octane/internal/exitcode"
)

// A mistake on the command line is no failure of octane, and never a success.
//
//nolint:paralleltest // swaps os.Stdout and os.Stderr
func TestCommandLineMistakes(t *testing.T) {
	notReport := writeFile(t, t.TempDir(), "package.json", `{"name": "package"}`)

	for _, args := range [][]string{
		{"frobnicate"},
		{"run", "--nope"},
		{"run", "--lock-timeout", "abc"},
		{"run", "--ocpp-version", "9", validStoryPath},
		{"run", "--story", "a", "--failed-from", "b"},
		{"run", "--failed-from", notReport},
		{"compare", "a"},
		{"validate", "scenarios"},
		{"cache", "foo"},
		{"adapter", "foo"},
		{"keywords", "foo"},
		{"skip", "foo"},
	} {
		if got := runOctane(t, args...); got.code != exitcode.ConfigError || got.stderr == "" {
			t.Errorf("%q: code %d, stdout %q, stderr %q", args, got.code, got.stdout, got.stderr)
		}
	}

	if got := runOctane(t, "cache"); got.code != exitcode.OK || !strings.Contains(got.stdout, "prune") {
		t.Errorf("cache alone: code %d, stdout %q, want the help", got.code, got.stdout)
	}
}

// A value of a wrong type is an answer of "keywords resolve", not a failure.
//
//nolint:paralleltest // swaps os.Stdout and os.Stderr
func TestKeywordsResolve_wrongType(t *testing.T) {
	got := runOctane(t, "keywords", "resolve", "wait abc")
	if got.code != exitcode.OK || strings.Count(got.stdout, `expected type duration, got "abc"`) != 1 {
		t.Errorf("code %d, stdout %q, stderr %q", got.code, got.stdout, got.stderr)
	}
}

// CI must not go on without the report that it asked for.
//
//nolint:paralleltest // swaps os.Stdout and os.Stderr
func TestRunCommand_unwritableReport(t *testing.T) {
	global, _ := filterDir(t)
	file := writeFile(t, t.TempDir(), "file", "")

	for story, want := range map[string]int{
		"wait_accepted": exitcode.ToolError,
		"unknown_step":  exitcode.TestFailed, // the verdict wins
	} {
		got := runOctane(t, append(global, "run", "--report-dir", file, "--story", story)...)
		if got.code != want || !strings.Contains(got.stderr, "write reports") ||
			!strings.Contains(got.stdout, "passed=") {
			t.Errorf("%s: code %d, stdout %q, stderr %q, want code %d", story, got.code, got.stdout, got.stderr, want)
		}
	}
}

// A skip can be older than its story.
//
//nolint:paralleltest // swaps os.Stdout and os.Stderr
func TestSkipRemove_storyIsGone(t *testing.T) {
	t.Chdir(t.TempDir())
	writeFile(t, ".", "octane-skips.yaml", "skips:\n  - story: gone\n    reason: old\n")

	got := runOctane(t, "skip", "remove", "--story", "gone")
	if got.code != exitcode.OK || !strings.Contains(got.stdout, "1 story runs again") {
		t.Errorf("code %d, stdout %q, stderr %q", got.code, got.stdout, got.stderr)
	}
}

// The error names the variable that the connection profile gives.
func TestNewSecurity_namesPasswordVariable(t *testing.T) {
	t.Setenv("LAB_PASSWORD", "short")

	_, err := newSecurity(&runFlagsT{stationPasswordEnv: "LAB_PASSWORD"})
	if err == nil || !strings.HasPrefix(err.Error(), "LAB_PASSWORD: ") {
		t.Errorf("got %v", err)
	}
}

// A lock timeout of zero does not wait, as --no-wait (ADR 0019).
func TestNewRunnerConfig_zeroLockTimeout(t *testing.T) {
	t.Chdir(t.TempDir())

	flags := &runFlagsT{}
	cmd := &cobra.Command{}
	registerRunFlags(cmd, flags)

	if err := cmd.ParseFlags([]string{"--lock-timeout", "0"}); err != nil {
		t.Fatal(err)
	}

	global := &globalFlagsT{configPath: filepath.Join(t.TempDir(), "none.yml")}
	cfg, shard := loadRunConfig(global, flags)

	if got := newRunnerConfig(cfg, shard, nil, global, flags); !got.NoWait {
		t.Error("NoWait = false for --lock-timeout 0")
	}
}
