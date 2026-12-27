// SPDX-License-Identifier: MIT

//go:build !unit && !integration

package runner_test

import (
	"context"
	"path/filepath"
	"slices"
	"testing"

	"github.com/evcorehq/octane/pkg/keywords/api"
	"github.com/evcorehq/octane/pkg/keywords/registry"
	"github.com/evcorehq/octane/pkg/runner"
)

// patternStopFixture passes also when the run was stopped.
const patternStopFixture = "a step that needs no time"

//nolint:gochecknoinits // the registry takes a pattern once
func init() {
	registry.Register(api.Keyword{
		Pattern: patternStopFixture,
		Layer:   api.LayerPrimitive,
		Func:    func(context.Context, api.State, api.Args) error { return nil },
	})
}

// runAndStop runs one story, and stops the run when the step stopAt starts. It
// returns the result and the steps that ended.
func runAndStop(t *testing.T, sections, stopAt string) (*runner.RunResult, []string) {
	t.Helper()

	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "a.story"),
		"Meta\n    Name: Stopped\n    Id: stopped\n    Tags: helper\n    Stations: 1\n\n"+sections)
	dependentStory(t, dir, "waiting", "wait 0s", 1)

	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()

	var steps []string

	result, err := runner.Run(ctx, runner.Config{
		StoryPaths: []string{dir}, NoCache: true,
		Observe: func(event runner.Event) {
			switch {
			case event.Kind == runner.EventStepStarted && event.Step.Text == stopAt:
				cancel()
			case event.Kind == runner.EventStepFinished:
				steps = append(steps, event.Step.Text+" "+event.Step.Status.String())
			default:
			}
		},
	})
	if err != nil {
		t.Fatal(err)
	}

	return result, steps
}

// A story whose last steps did not run says nothing about the CSMS, also when
// each step that ran passed.
func Test_runner_StoppedStoryIsNoPass(t *testing.T) {
	t.Parallel()

	for name, sections := range map[string]string{
		"in a section":     "Scenario: One\n    When  " + patternStopFixture + "\n    Then  do what no keyword does\n",
		"between sections": "Setup\n    Given " + patternStopFixture + "\n\nScenario: One\n    Then  do what no keyword does\n",
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			result, steps := runAndStop(t, sections, patternStopFixture)
			if want := (runner.Summary{Total: 2, Skipped: 2}); result.Summary != want {
				t.Errorf("summary %+v, want %+v", result.Summary, want)
			}

			if want := []string{patternStopFixture + " passed"}; !slices.Equal(steps, want) {
				t.Errorf("steps %q, want %q", steps, want)
			}
		})
	}
}

// The reports show the times of a story that never started.
func Test_runner_StoppedStoriesHaveTimes(t *testing.T) {
	t.Parallel()

	result, _ := runAndStop(t, "Scenario: One\n    When  wait 0s\n    Then  wait 0s\n", "wait 0s")
	for _, story := range result.Stories {
		if story.StartedAt.Before(result.StartedAt) || story.FinishedAt.Before(story.StartedAt) {
			t.Errorf("%s: from %v to %v", story.TestID, story.StartedAt, story.FinishedAt)
		}
	}
}

// A run that stops during the Teardown still ends it.
func Test_runner_StopLetsTeardownEnd(t *testing.T) {
	t.Parallel()

	_, steps := runAndStop(
		t,
		"Scenario: One\n    When  wait 0s\n\nTeardown\n    Then  wait 2ms\n    And   wait 1ms\n",
		"wait 2ms",
	)
	if want := []string{"wait 0s passed", "wait 2ms passed", "wait 1ms passed"}; !slices.Equal(steps, want) {
		t.Errorf("steps %q, want %q", steps, want)
	}
}

// The steps after one that cannot run depend on it, also when an earlier step
// failed (ADR 0026).
func Test_runner_NotSupportedStopsFailedStory(t *testing.T) {
	t.Parallel()

	result, steps := runAndStop(t, "Scenario: One\n    When  do what no keyword does\n\n"+
		"Scenario: Two\n    When  "+patternNotSupportedFixture+"\n\nScenario: Three\n    When  wait 0s\n", "")

	if want := (runner.Summary{Total: 2, Passed: 1, Failed: 1}); result.Summary != want {
		t.Errorf("summary %+v, want %+v", result.Summary, want)
	}

	want := []string{"do what no keyword does failed", patternNotSupportedFixture + " skipped", "wait 0s passed"}
	if !slices.Equal(steps, want) { // the last one is of the other story
		t.Errorf("steps %q, want %q", steps, want)
	}
}

// Select gives a story once, as Run does, also when two paths name its file.
func TestSelect_filePathTwice(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	dependentStory(t, dir, "one", "wait 0s", 1)

	stories, err := runner.Select(runner.Config{StoryPaths: []string{dir, filepath.Join(dir, "one.story")}})
	if err != nil || len(stories) != 1 {
		t.Errorf("got %d stories, %v, want 1", len(stories), err)
	}
}

// A stop does not hide what the CSMS did wrong before it.
func Test_runner_StopKeepsFailureOfTheCSMS(t *testing.T) {
	t.Parallel()

	for name, test := range map[string]struct{ sections, stopAt string }{
		"in a later step": {"Scenario: One\n    When  " + failsOnWire + "\n    Then  wait 1h\n", "wait 1h"},
		"in the Teardown": {"Scenario: One\n    When  " + failsOnWire + "\n\nTeardown\n    Then  wait 1ms\n", "wait 1ms"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			result, _ := runAndStop(t, test.sections, test.stopAt)
			for _, story := range result.Stories {
				isFailure := story.Status == runner.StatusFailed && story.Failure == runner.FailureWire
				if want := story.TestID == "stopped"; isFailure != want {
					t.Errorf("%s: %v, %q", story.TestID, story.Status, story.Failure)
				}
			}
		})
	}
}
