// SPDX-License-Identifier: MIT

//go:build !unit && !integration

package runner_test

import (
	"context"
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/evcorehq/octane/pkg/runner"
)

// storyFailing fails, so that its dependent is skipped.
const storyFailing = `Meta
    Name:      Failing story
    Id:        events_failing
    Tags:      helper
    Stations:  1
    Timeout:   10s

Background
    Given wait 0s

Scenario: Fail
    When  do what no keyword does

Teardown
    Then  wait 0s
`

const storySkipped = `Meta
    Name:      Skipped story
    Id:        events_skipped
    Tags:      helper
    Stations:  1
    Timeout:   10s
    Depends:
      - id:    events_failing
        scope: per-station

Scenario: Never runs
    When  wait 0s
`

// describe returns an event as short text.
func describe(event runner.Event) string {
	text := string(event.Kind)

	if event.Story.TestID != "" {
		text += " " + event.Story.TestID
	}

	if event.Step != nil {
		text += " " + event.Step.Section + ": " + event.Step.Text
		if event.Step.Status != 0 {
			text += " " + event.Step.Status.String()
		}
	}

	if event.Result != nil {
		text += " " + event.Result.Status.String()
	}

	return text
}

func Test_runner_EventsOfARun(t *testing.T) {
	t.Parallel()

	storyDir := t.TempDir()
	writeFile(t, filepath.Join(storyDir, "failing.story"), storyFailing)
	writeFile(t, filepath.Join(storyDir, "skipped.story"), storySkipped)

	var (
		got     []string
		events  []runner.Event
		planned int
	)

	cfg := cachedCfg(storyDir, t.TempDir())
	cfg.NoCache = true
	cfg.Observe = func(event runner.Event) {
		got = append(got, describe(event))
		events = append(events, event)
		planned += len(event.Planned)
	}

	result, err := runner.Run(t.Context(), cfg)
	if err != nil {
		t.Fatalf("Run: %v", err)
	}

	want := []string{
		"run-started",
		"story-started events_failing",
		"step-started events_failing Background: wait 0s",
		"step-finished events_failing Background: wait 0s passed",
		"step-started events_failing Fail: do what no keyword does",
		"step-finished events_failing Fail: do what no keyword does failed",
		"step-started events_failing Teardown: wait 0s",
		"step-finished events_failing Teardown: wait 0s passed",
		"story-finished events_failing failed",
		"story-finished events_skipped skipped",
		"run-finished",
	}
	if !slices.Equal(got, want) {
		t.Errorf("events:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}

	if planned != 2 {
		t.Errorf("%d planned stories, want 2", planned)
	}

	last := events[len(events)-1]
	if last.Summary == nil || *last.Summary != result.Summary {
		t.Errorf("summary %v, want %v", last.Summary, result.Summary)
	}

	for _, event := range events {
		if event.RunID != result.RunID || event.Time.IsZero() {
			t.Errorf("%s: run %q at %v", describe(event), event.RunID, event.Time)
		}
	}
}

// The steps of a prerequisite run inside the story, and say whose they are.
func Test_runner_EventsNamePrerequisite(t *testing.T) {
	t.Parallel()

	var got []string

	cfg := filterCfg(t, runner.Filter{IDs: []string{"cache_dependent"}})
	cfg.Observe = func(event runner.Event) {
		if event.Kind == runner.EventStepStarted && event.Story.TestID == "cache_dependent" {
			got = append(got, event.Step.Prerequisite)
		}
	}

	runCached(t, cfg)

	if want := []string{"cache_prereq", ""}; !slices.Equal(got, want) {
		t.Errorf("prerequisites %q, want %q", got, want)
	}
}

// A canceled run still does the Teardown of the story that runs, calls it
// skipped, and gives every other story a result.
func Test_runner_CanceledRunEndsInOrder(t *testing.T) {
	t.Parallel()

	storyDir := t.TempDir()

	for index := range 3 {
		text := strings.Replace(storyFailing, "events_failing", fmt.Sprintf("story_%d", index), 1)
		text = strings.Replace(text, "do what no keyword does", "wait 1h", 1)
		writeFile(t, filepath.Join(storyDir, fmt.Sprintf("%d.story", index)), text)
	}

	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()

	var finished, teardown []string

	cfg := cachedCfg(storyDir, t.TempDir())
	cfg.Observe = func(event runner.Event) {
		switch {
		case event.Kind == runner.EventStepStarted && event.Step.Text == "wait 1h":
			cancel()
		case event.Kind == runner.EventStepFinished && event.Step.Section == "Teardown":
			teardown = append(teardown, describe(event))
		case event.Kind == runner.EventStoryFinished:
			finished = append(finished, describe(event))
		default:
		}
	}

	result, err := runner.Run(ctx, cfg)
	if err != nil {
		t.Fatalf("Run: %v", err)
	}

	if want := (runner.Summary{Total: 3, Skipped: 3}); result.Summary != want {
		t.Errorf("summary %+v, want %+v", result.Summary, want)
	}

	for _, story := range result.Stories {
		if story.Failure != runner.FailureSetup {
			t.Errorf("%s: failure %q, want %q", story.TestID, story.Failure, runner.FailureSetup)
		}
	}

	if want := []string{"step-finished story_0 Teardown: wait 0s passed"}; !slices.Equal(teardown, want) {
		t.Errorf("teardown %q, want %q", teardown, want)
	}

	want := []string{
		"story-finished story_0 skipped", "story-finished story_1 skipped", "story-finished story_2 skipped",
	}
	if !slices.Equal(finished, want) {
		t.Errorf("finished %q, want %q", finished, want)
	}
}
