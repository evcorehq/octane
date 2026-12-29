// SPDX-License-Identifier: MIT

//go:build !unit && !integration

package strictness_test

import (
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/evcorehq/octane/pkg/keywords/api"
	"github.com/evcorehq/octane/pkg/keywords/registry"
	"github.com/evcorehq/octane/pkg/story"
	"github.com/evcorehq/octane/pkg/story/ast"
)

// TestStoryTimeoutLeavesTimeForEachStep checks that the Timeout of a story is not
// shorter than the time that its steps, and the ones of its prerequisites, give
// the CSMS. Otherwise a slow but correct CSMS fails.
func TestStoryTimeoutLeavesTimeForEachStep(t *testing.T) {
	t.Parallel()

	stories := parseStories(t, filepath.Join(repositoryRoot, "scenarios", "*", "*.story"))
	maps.Copy(stories, parseStories(t, filepath.Join(repositoryRoot, "examples", "stories", "*.story")))

	parameters := defaultParameters(t)

	for id, one := range stories {
		limit := one.Meta.Timeout
		if needed := longestTime(t, stories, id, parameters, map[string]bool{}); limit > 0 && limit < needed {
			t.Errorf("%s: Timeout %s, but its steps may take %s", id, limit, needed)
		}
	}
}

// TestEachFolderOfStoriesRunsAlone checks that a run of one folder has every
// prerequisite. Otherwise the run stops.
func TestEachFolderOfStoriesRunsAlone(t *testing.T) {
	t.Parallel()

	folders, err := filepath.Glob(filepath.Join(repositoryRoot, "scenarios", "v*"))
	if err != nil || len(folders) == 0 {
		t.Fatalf("%d folders, %v", len(folders), err)
	}

	for _, folder := range folders {
		stories := parseStories(t, filepath.Join(folder, "*.story"))

		for id, one := range stories {
			for _, dependency := range one.Meta.Depends {
				if stories[dependency.ID] == nil {
					t.Errorf("%s: %s depends on %s of another folder", folder, id, dependency.ID)
				}
			}
		}
	}
}

// parseStories returns the stories of the files that match pattern, by id.
func parseStories(t *testing.T, pattern string) map[string]*ast.Story {
	t.Helper()

	paths, err := filepath.Glob(pattern)
	if err != nil || len(paths) == 0 {
		t.Fatalf("%s: %d stories, %v", pattern, len(paths), err)
	}

	stories := map[string]*ast.Story{}

	for _, path := range paths {
		one := parseStory(t, path)
		stories[one.Meta.ID] = one
	}

	return stories
}

func parseStory(t *testing.T, path string) *ast.Story {
	t.Helper()

	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}

	parsed, err := story.Parse(path, content)
	if err != nil {
		t.Fatal(err)
	}

	return parsed
}

// longestTime returns the longest time that the story id may take before its
// Teardown, with each prerequisite once.
func longestTime(
	t *testing.T, stories map[string]*ast.Story, id string, parameters map[string]string, seen map[string]bool,
) time.Duration {
	t.Helper()

	one, ok := stories[id]
	if !ok || seen[id] {
		return 0
	}

	seen[id] = true

	var total time.Duration
	for _, dependency := range one.Meta.Depends {
		total += longestTime(t, stories, dependency.ID, parameters, seen)
	}

	steps := slices.Concat(one.Background, one.Setup)
	for _, scenario := range one.Scenarios {
		steps = append(steps, scenario.Steps...)
	}

	for _, step := range steps {
		text := step.Text
		for name, value := range parameters {
			text = strings.ReplaceAll(text, "{"+name+"}", value)
		}

		total += stepTime(t, one, text)
	}

	return total
}

// stepTime returns the longest time that a step waits. The time of a reservation
// or a charging profile is part of the message, so the step does not wait for it.
func stepTime(t *testing.T, one *ast.Story, text string) time.Duration {
	t.Helper()

	version := api.OCPP16

	switch {
	case slices.Contains(one.Meta.Tags, "ocpp2.0.1"):
		version = api.OCPP201
	case slices.Contains(one.Meta.Tags, "ocpp2.1"):
		version = api.OCPP21
	default:
	}

	match, err := registry.Resolve(text, version)
	if err != nil {
		t.Errorf("%s: %v", one.Meta.ID, err)

		return 0
	}

	pattern := match.Keyword.Pattern

	switch {
	case strings.Contains(pattern, "{timeout:duration}"):
		return match.Args.Duration("timeout")
	case strings.HasPrefix(pattern, "wait "), strings.Contains(pattern, "sends nothing"):
		return match.Args.Duration("duration")
	default:
		return 0
	}
}
