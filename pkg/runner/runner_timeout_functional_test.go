// SPDX-License-Identifier: MIT

//go:build !unit && !integration

package runner_test

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"testing/synctest"

	"github.com/evcorehq/octane/pkg/runner"
)

// timeoutMessage is the finding of a story that took longer than its Timeout.
const timeoutMessage = "the story did not end within its Timeout of 50ms"

// A story stops at its Timeout, and fails. The limit is of the test, so it says
// nothing about the CSMS. The Teardown still runs.
func Test_runner_StoryTimeout(t *testing.T) {
	t.Parallel()

	for name, test := range map[string]struct {
		timeout, sections string
		steps             []string
		failure           runner.Failure
		status            runner.Status
	}{
		"during a step": {
			timeout:  "50ms",
			sections: "Scenario: One\n    When  wait 1h\n    Then  wait 0s\n",
			steps:    []string{"wait 1h failed", "wait 1ms passed"},
			status:   runner.StatusFailed, failure: runner.FailureSetup,
		},
		"between scenarios": {
			timeout:  "50ms",
			sections: "Scenario: One\n    When  wait 1h\n\nScenario: Two\n    When  wait 0s\n",
			steps:    []string{"wait 1h failed", "wait 1ms passed"},
			status:   runner.StatusFailed, failure: runner.FailureSetup,
		},
		"after a failure of the CSMS": {
			timeout:  "50ms",
			sections: "Scenario: One\n    When  " + failsOnWire + "\n    Then  wait 1h\n",
			steps:    []string{failsOnWire + " failed", "wait 1h failed", "wait 1ms passed"},
			status:   runner.StatusFailed, failure: runner.FailureWire,
		},
		"in time": {
			timeout:  "1h",
			sections: "Scenario: One\n    When  wait 60ms\n",
			steps:    []string{"wait 60ms passed", "wait 1ms passed"},
			status:   runner.StatusPassed,
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			dir := t.TempDir()
			writeFile(t, filepath.Join(dir, "a.story"),
				"Meta\n    Name: Slow\n    Id: slow\n    Tags: helper\n    Stations: 1\n    Timeout: "+
					test.timeout+"\n\n"+test.sections+"\nTeardown\n    wait 1ms\n")

			var steps []string

			result, err := runner.Run(t.Context(), runner.Config{
				StoryPaths: []string{dir}, NoCache: true,
				Observe: func(event runner.Event) {
					if event.Kind == runner.EventStepFinished {
						steps = append(steps, event.Step.Text+" "+event.Step.Status.String())
					}
				},
			})
			if err != nil {
				t.Fatal(err)
			}

			story := result.Stories[0]
			if story.Status != test.status || story.Failure != test.failure {
				t.Errorf("status %v, failure %q, want %v, %q", story.Status, story.Failure, test.status, test.failure)
			}

			if !slices.Equal(steps, test.steps) {
				t.Errorf("steps %q, want %q", steps, test.steps)
			}

			hasFinding := slices.ContainsFunc(story.Findings, func(finding runner.Finding) bool {
				return strings.Contains(finding.Message, timeoutMessage)
			})
			if wantFinding := test.status == runner.StatusFailed; hasFinding != wantFinding {
				t.Errorf("findings %+v: names the Timeout %v, want %v", story.Findings, hasFinding, wantFinding)
			}
		})
	}
}

// The Teardown is not part of the Timeout. Only the end of the run limits it.
//
//nolint:paralleltest // synctest has a clock of its own
func Test_runner_StoryTimeoutSparesTeardown(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		dir := t.TempDir()
		writeFile(t, filepath.Join(dir, "a.story"), "Meta\n    Name: Slow\n    Id: slow\n    Tags: helper\n"+
			"    Stations: 1\n    Timeout: 1s\n\nScenario: One\n    When  wait 0s\n\nTeardown\n    When  wait 1m\n")

		result, err := runner.Run(t.Context(), runner.Config{StoryPaths: []string{dir}, NoCache: true})
		if err != nil {
			t.Fatal(err)
		}

		if story := result.Stories[0]; story.Status != runner.StatusPassed ||
			!findingsContain(story.Findings, "waited 1m0s") {
			t.Errorf("%v, findings %+v, want a pass and the whole wait", story.Status, story.Findings)
		}
	})
}

// The Timeout of a story holds for its prerequisites too, which run in it. The
// Timeout of a prerequisite counts only when that story runs on its own.
func Test_runner_StoryTimeoutOfPrerequisite(t *testing.T) {
	t.Parallel()

	const meta = "Meta\n    Name: Slow\n    Tags: helper\n    Stations: 1\n"

	dir := t.TempDir()
	writeFile(
		t,
		filepath.Join(dir, "a.story"),
		meta+"    Id: first\n    Timeout: 1h\n\nScenario: One\n    When  wait 60ms\n",
	)
	writeFile(t, filepath.Join(dir, "b.story"), meta+"    Id: second\n    Timeout: 50ms\n"+
		"    Depends:\n      - id: first\n        scope: per-station\n\nScenario: One\n    When  wait 0s\n")

	result, err := runner.Run(t.Context(), runner.Config{StoryPaths: []string{dir}, NoCache: true})
	if err != nil {
		t.Fatal(err)
	}

	if want := (runner.Summary{Total: 2, Passed: 1, Failed: 1}); result.Summary != want {
		t.Errorf("summary %+v, want %+v: %+v", result.Summary, want, result.Stories)
	}
}
