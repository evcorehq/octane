// SPDX-License-Identifier: MIT

//go:build !unit && !integration

package ocpp201_test

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/evcorehq/octane/pkg/keywords/api"
	"github.com/evcorehq/octane/pkg/keywords/registry"
	"github.com/evcorehq/octane/pkg/story"
	"github.com/evcorehq/octane/pkg/story/ast"
)

// Test_scenarios_v201_everyStepResolves checks that every shipped OCPP 2.0.1
// story declares its version and that each of its steps resolves to a keyword.
func Test_scenarios_v201_everyStepResolves(t *testing.T) {
	t.Parallel()

	paths, err := filepath.Glob("../../../scenarios/v201/*.story")
	if err != nil || len(paths) == 0 {
		t.Fatalf("stories = %v, %v", paths, err)
	}

	for _, path := range paths {
		parsed := parseStory(t, path)
		if !slices.Contains(parsed.Meta.Tags, "ocpp2.0.1") {
			t.Errorf("%s: no tag ocpp2.0.1", path)
		}

		for _, step := range steps(parsed) {
			_, err := registry.Resolve(step.Text, api.OCPP201)
			if err != nil {
				t.Errorf("%s:%d: %q: %v", path, step.Position.Line, step.Text, err)
			}
		}
	}
}

func parseStory(t *testing.T, path string) *ast.Story {
	t.Helper()

	src, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}

	parsed, err := story.Parse(path, src)
	if err != nil {
		t.Fatalf("parse %s: %v", path, err)
	}

	return parsed
}

func steps(parsed *ast.Story) []ast.Step {
	all := slices.Concat(parsed.Background, parsed.Setup)
	for _, scenario := range parsed.Scenarios {
		all = append(all, scenario.Steps...)
	}

	return append(all, parsed.Teardown...)
}
