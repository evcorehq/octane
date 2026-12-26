// SPDX-License-Identifier: MIT

//go:build !unit && !integration

package ocpp16_test

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/evcorehq/octane/pkg/internal/requirement"
	"github.com/evcorehq/octane/pkg/keywords/api"
	"github.com/evcorehq/octane/pkg/keywords/registry"
)

// Each requirement of a keyword exists in the specification of its OCPP version.
func Test_requirements_areKnown(t *testing.T) {
	t.Parallel()

	for _, keyword := range registry.All() {
		if keyword.Requirement != "" && !requirement.Known(keyword.OCPPVersion, keyword.Requirement) {
			t.Errorf("OCPP %v, %q: unknown requirement %q", keyword.OCPPVersion, keyword.Pattern, keyword.Requirement)
		}
	}
}

// Each step of a shipped story that checks what the CSMS does names a
// requirement: its own, or the one of its keyword. A CSMS that is not reachable
// breaks no requirement.
func Test_scenarios_v16_nameRequirements(t *testing.T) {
	t.Parallel()

	paths, err := filepath.Glob(scenariosV16Glob)
	if err != nil || len(paths) == 0 {
		t.Fatalf("stories = %v, %v", paths, err)
	}

	for _, path := range paths {
		for _, step := range storySteps(t, path) {
			if !strings.HasPrefix(step.Text, "the CSMS ") || step.Text == "the CSMS is reachable" ||
				len(step.Requirements) > 0 {
				continue
			}

			match, err := registry.Resolve(storyParameter.ReplaceAllStringFunc(step.Text, bindParameter), api.OCPP16)
			if err != nil || match.Keyword.Requirement == "" {
				t.Errorf("%s:%d: %q names no requirement (%v)", path, step.Position.Line, step.Text, err)
			}
		}
	}
}
