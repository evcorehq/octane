// SPDX-License-Identifier: MIT

//go:build !unit && !integration

package runner_test

import (
	"context"
	"testing"

	"github.com/evcorehq/octane/pkg/keywords/api"
	"github.com/evcorehq/octane/pkg/keywords/api/mock"
	"github.com/evcorehq/octane/pkg/keywords/registry"
	"github.com/evcorehq/octane/pkg/runner"
)

const storyWithFleet = `Meta
    Name:      Starts a fleet
    Id:        with_fleet
    Tags:      helper
    Stations:  1
    Timeout:   10s

Scenario: The fleet stops when the story ends
    When  this story starts a fleet
    Then  wait 0s
`

const storyWithoutFleet = `Meta
    Name:      Starts no fleet
    Id:        without_fleet
    Tags:      helper
    Stations:  1
    Timeout:   10s

Scenario: Stops no fleet of another story
    When  wait 0s
`

func init() {
	registry.Register(api.Keyword{
		Pattern: "this story starts a fleet",
		Layer:   api.LayerPrimitive,
		Func: func(ctx context.Context, state api.State, _ api.Args) error {
			if state.Fleet() == nil {
				return api.ErrNotSupported
			}

			return state.Fleet().StartFleet(ctx, 3)
		},
	})
}

// TestRun_StopsTheFleetOfAStory checks that the runner stops a fleet once,
// after the story that started it, and that the run uses no cache.
func TestRun_StopsTheFleetOfAStory(t *testing.T) {
	t.Parallel()

	storyDir := t.TempDir()
	writeFile(t, storyDir+"/with_fleet.story", storyWithFleet)
	writeFile(t, storyDir+"/without_fleet.story", storyWithoutFleet)

	server := &mock.Fleet{}
	cfg := noopCfg(storyDir)
	cfg.CacheDir, cfg.NoCache = t.TempDir(), false
	cfg.Fleet = server

	result, err := runner.Run(context.Background(), cfg)
	if err != nil {
		t.Fatal(err)
	}

	for id, story := range storyResultsByTestID(result.Stories) {
		if story.Status != runner.StatusPassed || story.CacheStatus != runner.CacheBypassed {
			t.Errorf("%s: status %v, cache %v; findings %+v", id, story.Status, story.CacheStatus, story.Findings)
		}
	}

	if !findingsContain(storyResultsByTestID(result.Stories)["with_fleet"].Findings, "the fleet had") {
		t.Error("the report does not say what the fleet did")
	}

	if len(server.Started()) != 1 || server.Stops() != 1 {
		t.Errorf("%d fleets started, %d stopped; want 1 and 1", len(server.Started()), server.Stops())
	}
}

// Without a fleet server the story is skipped, not failed.
func TestRun_NoFleetServer(t *testing.T) {
	t.Parallel()

	storyDir := t.TempDir()
	writeFile(t, storyDir+"/with_fleet.story", storyWithFleet)

	result, err := runner.Run(context.Background(), noopCfg(storyDir))
	if err != nil {
		t.Fatal(err)
	}

	if got := storyResultsByTestID(result.Stories)["with_fleet"].Status; got != runner.StatusSkipped {
		t.Errorf("status %v, want skipped", got)
	}
}

// A fleet server runs one fleet at a time, so the stories of such a run do not
// overlap (ADR 0032).
func TestRun_FleetStoriesRunInTurn(t *testing.T) {
	t.Parallel()

	storyDir := t.TempDir()
	for _, id := range []string{"one", "two", "three"} {
		dependentStory(t, storyDir, id, "wait 5ms", 1)
	}

	running, most := 0, 0
	cfg := noopCfg(storyDir)
	cfg.Fleet, cfg.MaxParallel = &mock.Fleet{}, 3
	cfg.Observe = func(event runner.Event) {
		if event.Kind == runner.EventStoryStarted {
			running++
			most = max(most, running)
		}

		if event.Kind == runner.EventStoryFinished {
			running--
		}
	}

	if _, err := runner.Run(t.Context(), cfg); err != nil {
		t.Fatal(err)
	}

	if most != 1 {
		t.Errorf("%d stories ran at a time, want 1", most)
	}
}
