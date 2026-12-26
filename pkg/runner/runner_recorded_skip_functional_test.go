// SPDX-License-Identifier: MIT

//go:build !unit && !integration

package runner_test

import (
	"testing"
	"time"

	"github.com/evcorehq/octane/pkg/runner"
)

// A story with a recorded skip fails without a run, also when the cache holds
// a pass, and the stories that need it do not run (ADR 0038).
func Test_runner_RecordedSkip(t *testing.T) {
	t.Parallel()

	storyDir := t.TempDir()
	writeFile(t, storyDir+"/first.story", failureStory("first", "", "wait 0s"))
	writeFile(t, storyDir+"/other.story", failureStory("other", "", "wait 0s"))
	writeFile(t, storyDir+"/needs.story", failureStory("needs",
		"    Depends:\n      - id:    first\n        scope: per-station\n", "wait 0s"))

	cfg := cachedCfg(storyDir, t.TempDir())

	_, err := runner.Run(t.Context(), cfg)
	if err != nil {
		t.Fatalf("runner.Run: %v", err)
	}

	skip := runner.Skip{
		Reason: "not built yet",
		By:     "Ana",
		At:     time.Date(2026, time.December, 26, 9, 0, 0, 0, time.UTC),
	}
	cfg.Skips = map[string]runner.Skip{"first": skip, "unknown": {}}

	var started []string

	cfg.Observe = func(event runner.Event) {
		if event.Kind == runner.EventStoryStarted {
			started = append(started, event.Story.TestID)
		}
	}

	result, err := runner.Run(t.Context(), cfg)
	if err != nil {
		t.Fatalf("runner.Run: %v", err)
	}

	if result.Summary.Failed != 1 || result.Summary.Skipped != 1 || result.Summary.Passed != 1 || len(started) != 0 {
		t.Errorf("summary %+v, started %v", result.Summary, started)
	}

	stories := storyResultsByTestID(result.Stories)

	first := stories["first"]
	if first.Status != runner.StatusFailed || first.Failure != runner.FailureSkip || first.Skip == nil ||
		*first.Skip != skip || first.SpecRef == "" || first.CacheStatus != runner.CacheBypassed {
		t.Errorf("first: %+v", first)
	}

	if got, want := first.Findings[0].Message, "skipped on purpose by Ana on 2026-12-26: not built yet"; got != want {
		t.Errorf("finding %q, want %q", got, want)
	}

	needs := stories["needs"]
	if needs.Status != runner.StatusSkipped || needs.Failure != runner.FailureSkip || needs.Cause != "first" ||
		needs.Findings[0].Message != "skipped: prerequisite first was skipped on purpose" {
		t.Errorf("needs: %+v", needs)
	}
}
