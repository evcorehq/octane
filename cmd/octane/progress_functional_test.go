// SPDX-License-Identifier: MIT

//go:build !unit && !integration

package main

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/evcorehq/octane/cmd/octane/internal/exitcode"
	"github.com/evcorehq/octane/pkg/runner"
)

//nolint:paralleltest // swaps os.Stdout and os.Stderr
func TestRunCommand_ProgressText(t *testing.T) {
	global, reports := filterDir(t)

	got := runOctane(t, append(global, "run", "--report-dir", reports, "--progress", "text")...)
	for _, want := range []string{
		"[1/2] failed  unknown_step (OCPP 1.6, ",
		"        step \"do what no keyword does\": ",
		"[2/2] passed  wait_accepted (OCPP 1.6, ",
		"passed=1 failed=1 skipped=0 cache-hits=0\nreport-dir=",
	} {
		if !strings.Contains(got.stdout, want) {
			t.Errorf("stdout has no %q:\n%s", want, got.stdout)
		}
	}
}

//nolint:paralleltest // swaps os.Stdout and os.Stderr
func TestRunCommand_ProgressJSON(t *testing.T) {
	global, reports := filterDir(t)

	got := runOctane(t, append(global, "run", "--report-dir", reports, "--progress", "json", "--story", "wait_*")...)
	if got.code != exitcode.OK {
		t.Fatalf("code %d, stderr %q", got.code, got.stderr)
	}

	var kinds []string

	for line := range strings.Lines(got.stdout) {
		var event progressEvent
		if err := json.Unmarshal([]byte(line), &event); err != nil {
			t.Fatalf("line %q: %v", line, err)
		}

		kinds = append(kinds, event.Event)

		if event.Event == "report-written" && !strings.HasPrefix(event.ReportDir, reports) {
			t.Errorf("report directory %q, want one in %q", event.ReportDir, reports)
		}
	}

	want := "run-started story-started step-started step-finished story-finished run-finished report-written"
	if strings.Join(kinds, " ") != want {
		t.Errorf("events %q, want %q", strings.Join(kinds, " "), want)
	}
}

//nolint:paralleltest // swaps os.Stdout and os.Stderr
func TestRunCommand_ProgressUnknown(t *testing.T) {
	global, _ := filterDir(t)

	got := runOctane(t, append(global, "run", "--progress", "xml")...)
	if got.code != exitcode.ConfigError || !strings.Contains(got.stderr, "--progress") {
		t.Errorf("code %d, stderr %q", got.code, got.stderr)
	}
}

func TestDescribeEvent_Message(t *testing.T) {
	t.Parallel()

	var out bytes.Buffer

	writeProgressEvent(&out, describeEvent(runner.Event{
		Kind:  runner.EventMessage,
		Time:  time.Unix(0, 0).UTC(),
		RunID: "r1",
		Story: runner.PlannedStory{TestID: "boot", ScopeKey: "CP01", OCPPVersion: "1.6"},
		Message: &runner.MessageEvent{
			Station: "CP01", IsReceived: true, Text: []byte(`[3,"1",{}]`),
		},
	}))

	want := `{"event":"message","time":"1970-01-01T00:00:00Z","runId":"r1","testId":"boot","scopeKey":"CP01",` +
		`"ocppVersion":"1.6","message":{"station":"CP01","direction":"received","text":"[3,\"1\",{}]"}}` + "\n"
	if out.String() != want {
		t.Errorf("got  %swant %s", out.String(), want)
	}
}

// A step that failed because of the CSMS names the requirement.
func TestDescribeEvent_Requirements(t *testing.T) {
	t.Parallel()

	var out bytes.Buffer

	broken := []string{"M01.FR.07"}
	story := runner.PlannedStory{TestID: "ids", OCPPVersion: "2.1"}

	writeProgressEvent(&out, describeEvent(runner.Event{
		Kind:  runner.EventStepFinished,
		Story: story,
		Step: &runner.StepEvent{
			Text:         "the CSMS answers",
			Status:       runner.StatusFailed,
			Error:        "no",
			Requirements: broken,
		},
	}))
	writeProgressEvent(&out, describeEvent(runner.Event{
		Kind: runner.EventStoryFinished, Story: story,
		Result: &runner.StoryResult{
			Status:   runner.StatusFailed,
			Findings: []runner.Finding{{Message: "no", Severity: "error", Requirements: broken}},
		},
	}))

	if got := strings.Count(out.String(), `"requirements":["M01.FR.07"]`); got != 2 {
		t.Errorf("%d lists of requirements, want 2:\n%s", got, out.String())
	}
}

// A cached story took no time, so its line does not give one.
func TestTextProgress_Cached(t *testing.T) {
	t.Parallel()

	var out bytes.Buffer

	observe := newProgress(&out, formatText)
	observe(runner.Event{Kind: runner.EventRunStarted, Planned: make([]runner.PlannedStory, 1)})
	observe(runner.Event{
		Kind:   runner.EventStoryFinished,
		Story:  runner.PlannedStory{TestID: "boot", OCPPVersion: "2.1"},
		Result: &runner.StoryResult{Status: runner.StatusPassed, CacheStatus: runner.CacheHitPass},
	})

	if want := "[1/1] passed  boot (OCPP 2.1, cached)\n"; out.String() != want {
		t.Errorf("got %q, want %q", out.String(), want)
	}
}
