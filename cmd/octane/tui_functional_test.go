// SPDX-License-Identifier: MIT

//go:build !unit && !integration

package main

import (
	"bytes"
	"context"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/evcorehq/octane/cmd/octane/internal/config"
	"github.com/evcorehq/octane/cmd/octane/internal/exitcode"
	"github.com/evcorehq/octane/cmd/octane/internal/tui"
	"github.com/evcorehq/octane/pkg/runner"
)

//nolint:paralleltest // swaps os.Stdout and os.Stderr
func TestTUICommand_NeedsTerminal(t *testing.T) {
	global, _ := filterDir(t)

	got := runOctane(t, append(global, "tui")...)
	if got.code != exitcode.ConfigError || !strings.Contains(got.stderr, "octane run") {
		t.Errorf("code %d, stderr %q", got.code, got.stderr)
	}
}

// The command that the TUI shows has the flags of the person, and the filter
// of the screen.
func TestRunCommand_ForTUI(t *testing.T) {
	t.Parallel()

	for _, test := range []struct {
		name    string
		request tui.Request
		want    string
	}{
		{
			name:    "marked stories",
			request: tui.Request{Filter: runner.Filter{IDs: []string{"a", "b"}}},
			want:    " --story a --story b --ocpp-version all",
		},
		{
			name: "filter",
			request: tui.Request{
				Filter:      runner.Filter{Tags: []string{"boot"}, Specs: []string{"K01"}, Words: []string{"it's", "on"}},
				OCPPVersion: "2.1", NoCache: true,
			},
			want: ` --tag boot --spec K01 --match 'it'\''s on' --ocpp-version 2.1 --no-cache`,
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			cmd := newTUICmd(&globalFlagsT{})

			err := cmd.ParseFlags([]string{
				"--csms-endpoint", "ws://localhost:9210", "--param", "idTag=a b", "--param", "x=1", "--no-wait",
				"--tag", "old", "--report", "reports", "--ocpp-version", "1.6",
			})
			if err != nil {
				t.Fatal(err)
			}

			want := "octane run scenarios --csms-endpoint ws://localhost:9210 --no-wait=true" +
				" --param 'idTag=a b' --param x=1" + test.want

			got := runCommand(cmd, []string{"scenarios"}, config.Config{OCPPVersion: "1.6"}, test.request)
			if got != want {
				t.Errorf("got  %s\nwant %s", got, want)
			}
		})
	}
}

// The command names every version also when the flag did, since octane.yml can
// have another one.
func TestRunCommand_ForTUI_allVersions(t *testing.T) {
	t.Parallel()

	cmd := newTUICmd(&globalFlagsT{})

	err := cmd.ParseFlags([]string{"--ocpp-version", "all"})
	if err != nil {
		t.Fatal(err)
	}

	cfg := applyRunFlagOverrides(
		config.Config{OCPPVersion: "1.6"},
		&globalFlagsT{},
		&runFlagsT{ocppVersion: allVersions},
	)

	want := "octane run scenarios --ocpp-version all"
	if got := runCommand(cmd, []string{"scenarios"}, cfg, tui.Request{}); got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

// The TUI runs stories with the runner, writes the report, and opens it again.
func TestTUI_RunAndOpenReport(t *testing.T) {
	t.Parallel()

	storyDir, reports := t.TempDir(), t.TempDir()
	writeTUIStory(t, storyDir)

	base := runner.Config{StoryPaths: []string{storyDir}, CacheDir: t.TempDir()}

	stories, err := runner.Select(base)
	if err != nil {
		t.Fatal(err)
	}

	keys, person := io.Pipe()
	run := tuiRunner(base, &runFlagsT{reportDir: reports})
	screen := &bytes.Buffer{}

	err = tui.Run(t.Context(), tui.Config{
		Stories:  stories,
		Endpoint: "ws://localhost:1",
		Run: func(ctx context.Context, request tui.Request, observe func(runner.Event)) (string, error) {
			go quitAndConfirm(person)

			return run(ctx, request, observe)
		},
		Command: func(tui.Request) string { return "" },
		Reports: func() ([]string, error) { return runDirs(reports) },
		Open:    loadReport,
	}, io.MultiReader(strings.NewReader("r"), keys), screen)
	if err != nil {
		t.Fatal(err)
	}

	files, err := runDirs(reports)
	if err != nil || len(files) != 1 {
		t.Fatalf("reports %v, %v", files, err)
	}

	report, err := loadReport(files[0])
	if err != nil {
		t.Fatal(err)
	}

	if len(report.Stories) != 1 || report.Stories[0].Status != runner.StatusSkipped {
		t.Errorf("stories %+v, want one that was stopped", report.Stories)
	}
}

// quitAndConfirm presses q while a run goes on, and says yes to the question.
func quitAndConfirm(person io.Writer) {
	const moment = 100 * time.Millisecond

	for _, name := range []string{"q", "y"} {
		_, _ = io.WriteString(person, name)

		time.Sleep(moment)
	}
}

// writeTUIStory writes a story that waits longer than the test.
func writeTUIStory(t *testing.T, dir string) {
	t.Helper()

	const text = `Meta
    Name:      Waiting story
    Id:        waiting
    Tags:      helper
    Stations:  1
    Timeout:   10s

Scenario: Wait
    When  wait 1h
`

	err := os.WriteFile(filepath.Join(dir, "waiting.story"), []byte(text), 0o600)
	if err != nil {
		t.Fatal(err)
	}
}

func TestLoadReport(t *testing.T) {
	t.Parallel()

	path := filepath.Join(t.TempDir(), "octane.json")

	err := os.WriteFile(path, []byte(`{"startedAt":"2026-12-26T01:00:00Z","stories":[{"testId":"a",
		"ocppVersion":"2.1","status":"failed","cacheStatus":"miss","startedAt":"2026-12-26T01:00:00Z",
		"durationMs":1500,"findings":[{"message":"no answer","severity":"error"}],
		"trace":{"frames":[[2,"1","Heartbeat",{}]]}}]}`), 0o600)
	if err != nil {
		t.Fatal(err)
	}

	report, err := loadReport(path)
	if err != nil {
		t.Fatal(err)
	}

	got := report.Stories[0]
	if got.Status != runner.StatusFailed || got.CacheStatus != runner.CacheMiss ||
		got.FinishedAt.Sub(got.StartedAt) != 1500*time.Millisecond ||
		string(got.Trace.Frames[0]) != `[2,"1","Heartbeat",{}]` || got.Findings[0].Message != "no answer" {
		t.Errorf("got %+v", got)
	}

	_, err = loadReport(filepath.Join(t.TempDir(), "none"))
	if err == nil {
		t.Error("no error for a missing report")
	}
}
