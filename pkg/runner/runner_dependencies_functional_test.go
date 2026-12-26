// SPDX-License-Identifier: MIT

//go:build !unit && !integration

// How a run builds, orders and reports the dependencies between stories.

package runner_test

import (
	"errors"
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/evcorehq/octane/pkg/runner"
)

const (
	stepPasses = "wait 0s"
	stepFails  = "do what no keyword does"
)

// dependentStory writes a story of one step to dir. Each dependency is an id
// and a scope, such as "a per-run".
func dependentStory(t *testing.T, dir, id, step string, stations int, depends ...string) {
	t.Helper()

	text := fmt.Sprintf("Meta\n    Name: Story %s\n    Id: %s\n    Tags: helper\n    Stations: %d\n", id, id, stations)

	for index, one := range depends {
		if index == 0 {
			text += "    Depends:\n"
		}

		dependency, scope, _ := strings.Cut(one, " ")
		text += fmt.Sprintf("      - id:    %s\n        scope: %s\n", dependency, scope)
	}

	writeFile(t, filepath.Join(dir, id+".story"), text+"\nScenario: One\n    When  "+step+"\n")
}

// outcomes returns the stories of result in their order, as "id status cause
// chain". The id of a station follows the id of the story.
func outcomes(result *runner.RunResult) []string {
	lines := make([]string, len(result.Stories))

	for index, story := range result.Stories {
		line := story.TestID

		if strings.HasPrefix(story.ScopeKey, "CP") {
			line += "/" + story.ScopeKey
		}

		lines[index] = strings.TrimSpace(line + " " + story.Status.String() + " " + strings.Join(story.CauseChain, ","))
	}

	return lines
}

func Test_runner_DependencyCycle(t *testing.T) {
	t.Parallel()

	for _, scope := range []string{"per-station", "per-run", "global"} {
		t.Run(scope, func(t *testing.T) {
			t.Parallel()

			dir := t.TempDir()
			dependentStory(t, dir, "a", stepPasses, 1, "b "+scope)
			dependentStory(t, dir, "b", stepPasses, 1, "c "+scope)
			dependentStory(t, dir, "c", stepPasses, 1, "b "+scope)

			_, err := runner.Run(t.Context(), noopCfg(dir))
			if !errors.Is(err, runner.ErrCycle) {
				t.Errorf("Run() error = %v, want %v", err, runner.ErrCycle)
			}
		})
	}
}

func Test_runner_DependencyOutcomes(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		stories func(t *testing.T, dir string)
		want    []string
	}{
		"the chain goes from the parent to the root cause": {
			stories: func(t *testing.T, dir string) {
				t.Helper()
				dependentStory(t, dir, "a", stepFails, 1)
				dependentStory(t, dir, "b", stepPasses, 1, "a per-station")
				dependentStory(t, dir, "c", stepPasses, 1, "b per-station")
				dependentStory(t, dir, "d", stepPasses, 1, "c per-station")
			},
			want: []string{"a/CP01 failed", "b/CP01 skipped a", "c/CP01 skipped b,a", "d/CP01 skipped c,b,a"},
		},
		"a per-run prerequisite waits for its own": {
			stories: func(t *testing.T, dir string) {
				t.Helper()
				dependentStory(t, dir, "a", stepFails, 1)
				dependentStory(t, dir, "b", stepPasses, 1, "a per-run")
				dependentStory(t, dir, "c", stepPasses, 1, "b per-run")
			},
			want: []string{"a failed", "b skipped a", "c/CP01 skipped b,a"},
		},
		"a per-run prerequisite has its own stations": {
			stories: func(t *testing.T, dir string) {
				t.Helper()
				dependentStory(t, dir, "a", stepPasses, 1)
				dependentStory(t, dir, "b", stepPasses, 2, "a per-station")
				dependentStory(t, dir, "c", stepPasses, 1, "b per-run")
			},
			want: []string{"a/CP01 passed", "a/CP02 passed", "b passed", "c/CP01 passed"},
		},
		"every station gets the whole chain": {
			stories: func(t *testing.T, dir string) {
				t.Helper()
				dependentStory(t, dir, "a", stepPasses, 1)
				dependentStory(t, dir, "b", stepPasses, 1, "a per-station")
				dependentStory(t, dir, "c", stepPasses, 2, "b per-station")
			},
			want: []string{
				"a/CP01 passed", "a/CP02 passed", "b/CP01 passed", "b/CP02 passed", "c/CP01 passed", "c/CP02 passed",
			},
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			dir := t.TempDir()
			test.stories(t, dir)

			result, err := runner.Run(t.Context(), noopCfg(dir))
			if err != nil {
				t.Fatalf("Run: %v", err)
			}

			got := outcomes(result)
			slices.Sort(got)

			if !slices.Equal(got, test.want) {
				t.Errorf("stories:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(test.want, "\n"))
			}
		})
	}
}

// A wrong id would run the story without its prerequisite. Only a run of one
// file leaves the prerequisites out.
func Test_runner_UnknownPrerequisite(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	dependentStory(t, dir, "a", stepPasses, 1, "typo per-station")

	_, err := runner.Run(t.Context(), noopCfg(dir))
	if !errors.Is(err, runner.ErrUnknownPrerequisite) || !strings.Contains(err.Error(), `"typo"`) {
		t.Errorf("run of a folder: error = %v, want %v with the id", err, runner.ErrUnknownPrerequisite)
	}

	result, err := runner.Run(t.Context(), noopCfg(filepath.Join(dir, "a.story")))
	if err != nil {
		t.Fatalf("run of one file: %v", err)
	}

	if result.Summary.Passed != 1 {
		t.Errorf("run of one file: %+v, want one passed story", result.Summary)
	}
}

// The steps of a prerequisite run inside its dependent, once, also when two
// others need it.
func Test_runner_SharedPrerequisiteRunsOnce(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	dependentStory(t, dir, "base", stepPasses, 1)
	dependentStory(t, dir, "left", stepPasses, 1, "base per-station")
	dependentStory(t, dir, "right", stepPasses, 1, "base per-station")
	dependentStory(t, dir, "top", stepPasses, 1, "left per-station", "right per-station")

	var got []string

	cfg := noopCfg(dir)
	cfg.Observe = func(event runner.Event) {
		if event.Kind == runner.EventStepStarted && event.Story.TestID == "top" {
			got = append(got, event.Step.Prerequisite)
		}
	}

	_, err := runner.Run(t.Context(), cfg)
	if err != nil {
		t.Fatalf("Run: %v", err)
	}

	if want := []string{"base", "left", "right", ""}; !slices.Equal(got, want) {
		t.Errorf("steps of %q, want %q", got, want)
	}
}

// The cache keeps the result of each station.
func Test_runner_EveryStationRunsWithTheCache(t *testing.T) {
	t.Parallel()

	for _, scope := range []string{"per-station", "per-run", "global"} {
		t.Run(scope, func(t *testing.T) {
			t.Parallel()

			dir := t.TempDir()
			dependentStory(t, dir, "a", stepPasses, 1)
			dependentStory(t, dir, "b", stepPasses, 2, "a "+scope)

			var started atomic.Int32

			cfg := cachedCfg(dir, t.TempDir())
			cfg.Observe = func(event runner.Event) {
				if event.Kind == runner.EventStoryStarted && event.Story.TestID == "b" {
					started.Add(1)
				}
			}

			_, err := runner.Run(t.Context(), cfg)
			if err != nil {
				t.Fatalf("Run: %v", err)
			}

			if started.Load() != 2 {
				t.Errorf("%d stations ran, want 2", started.Load())
			}
		})
	}
}

// The result in an event describes its story, as the one in the report does.
func Test_runner_EventResultNamesTheStory(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	dependentStory(t, dir, "a", stepFails, 1)
	dependentStory(t, dir, "b", stepPasses, 1, "a per-station")

	var got []string

	cfg := noopCfg(dir)
	cfg.Observe = func(event runner.Event) {
		if event.Kind == runner.EventStoryFinished {
			got = append(got, event.Result.Name+" "+event.Result.OCPPVersion+" "+strings.Join(event.Result.Tags, ","))
		}
	}

	_, err := runner.Run(t.Context(), cfg)
	if err != nil {
		t.Fatalf("Run: %v", err)
	}

	if want := []string{"Story a 1.6 helper", "Story b 1.6 helper"}; !slices.Equal(got, want) {
		t.Errorf("results %q, want %q", got, want)
	}
}

// Without the cache, a run needs no folder for it.
func Test_runner_NoCacheNeedsNoHome(t *testing.T) {
	dir := t.TempDir()
	dependentStory(t, dir, "a", stepPasses, 1)

	for _, name := range []string{"HOME", "XDG_CACHE_HOME", "OCTANE_CACHE_DIR"} {
		t.Setenv(name, "")
	}

	_, err := runner.Run(t.Context(), noopCfg(dir))
	if err != nil {
		t.Errorf("Run() error = %v, want none", err)
	}
}
