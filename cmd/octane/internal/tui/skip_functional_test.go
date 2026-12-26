// SPDX-License-Identifier: MIT

//go:build !unit && !integration

package tui

import (
	"context"
	"errors"
	"testing"

	"github.com/evcorehq/octane/pkg/runner"
)

func TestModel_SkipAndExecute(t *testing.T) {
	t.Parallel()

	h := newHarness(t, func(_ context.Context, observe func(runner.Event)) error {
		boot := runner.PlannedStory{TestID: "boot_accepted", OCPPVersion: "1.6"}

		observe(runner.Event{Kind: runner.EventRunStarted, Planned: []runner.PlannedStory{boot}})
		observe(runner.Event{Kind: runner.EventStoryFinished, Story: boot, Result: &runner.StoryResult{
			Status: runner.StatusFailed, Failure: runner.FailureSkip,
			Findings: []runner.Finding{{Severity: "error", Message: "skipped on purpose by Ana"}},
		}})

		return nil
	})

	// esc leaves the story as it is.
	h.press("x", "n", "esc")

	if len(h.skips) != 0 {
		t.Errorf("skips %v after esc", h.skips)
	}

	h.press("x")
	h.shows("Reason:", "enter skips 1 story")
	h.press("n", "o", "enter")
	h.shows("⊘ skip, counts as failed: no (Ana)", "⊘ 1 to skip", "1 story skipped", "x execute")

	h.press("r")
	h.shows("[3] Failures", "skipped on purpose by Ana")

	if len(h.requests) != 1 || h.requests[0].Skips["boot_accepted"].Reason != "no" {
		t.Errorf("requests %+v", h.requests)
	}

	h.press("x")
	h.shows("1 story to execute", "not run yet", "x skip")
	h.lacks("to skip", "skipped on purpose")
}

// Marked stories change together. They are executed only when all of them are
// skipped.
func TestModel_SkipMarked(t *testing.T) {
	t.Parallel()

	h := newHarness(t, play)
	h.press("x", "enter", "a", "x")
	h.shows("enter skips 3 stories")
	h.press("enter")

	if len(h.skips) != 3 || len(h.model.marked) != 0 {
		t.Errorf("skips %v, marked %v", h.skips, h.model.marked)
	}

	h.press("a", "x")

	if len(h.skips) != 0 {
		t.Errorf("skips %v, want none", h.skips)
	}
}

func TestModel_SkipFails(t *testing.T) {
	t.Parallel()

	h := newHarness(t, play)
	h.skipErr = errors.New("the disk is full")
	h.press("x", "enter")
	h.shows("the disk is full")
	h.lacks("to skip")
}
