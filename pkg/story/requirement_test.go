// SPDX-License-Identifier: MIT

//go:build !functional && !integration

package story_test

import (
	"errors"
	"slices"
	"testing"

	"github.com/evcorehq/octane/pkg/story"
	"github.com/evcorehq/octane/pkg/story/ast"
	"github.com/evcorehq/octane/pkg/story/diag"
)

// parseStep parses a story with tags and one step, and returns the step.
func parseStep(t *testing.T, tags, step string) (ast.Step, error) {
	t.Helper()

	parsed, err := story.Parse("one.story", []byte(`Meta
    Name:        One step
    Id:          one_step
    Spec-Ref:    OCPP 2.0.1 Part 2 -G02 Heartbeat
    Tags:        `+tags+`
    Stations:    1

Scenario: one step
    Then  `+step+`
`))
	if err != nil {
		return ast.Step{}, err
	}

	return parsed.Scenarios[0].Steps[0], nil
}

// The requirements at the end of a step are not part of its text. A list in a
// payload is.
func TestParse_requirements(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		tags, step, text string
		requirements     []string
	}{
		"none": {tags: "ocpp2.1", step: "the CSMS answers", text: "the CSMS answers"},
		"id": {
			tags: "ocpp2.1", step: "the CSMS answers [M01.FR.07]",
			text: "the CSMS answers", requirements: []string{"M01.FR.07"},
		},
		"two": {
			tags: "ocpp2.0.1, ocpp2.1", step: "the CSMS answers [C16, FR.04]",
			text: "the CSMS answers", requirements: []string{"C16", "FR.04"},
		},
		"wrapped": {
			tags: "ocpp1.6", step: "the CSMS answers\n          [OCPP 1.6 section 4.2]",
			text: "the CSMS answers", requirements: []string{"OCPP 1.6 section 4.2"},
		},
		"after_payload": {
			tags: "ocpp2.1", step: `the CSMS answers {"a": [1]} [C16]`,
			text: `the CSMS answers {"a": [1]}`, requirements: []string{"C16"},
		},
		"list_of_text": {tags: "ocpp2.1", step: `the value is ["A"]`, text: `the value is ["A"]`},
		"list_of_ints": {tags: "ocpp2.1", step: `the value is [1, 2]`, text: `the value is [1, 2]`},
		"no_version": {
			tags: "helper-like", step: "the CSMS answers [M01.FR.07]",
			text: "the CSMS answers", requirements: []string{"M01.FR.07"},
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			step, err := parseStep(t, test.tags, test.step)
			if err != nil {
				t.Fatalf("Parse: %v", err)
			}

			if step.Text != test.text || !slices.Equal(step.Requirements, test.requirements) {
				t.Errorf("text %q, requirements %q; want %q, %q",
					step.Text, step.Requirements, test.text, test.requirements)
			}
		})
	}
}

// A requirement must exist in every OCPP version of the story.
func TestParse_unknownRequirement(t *testing.T) {
	t.Parallel()

	for name, test := range map[string]struct{ tags, requirement string }{
		"typing_error":       {"ocpp2.1", "M01.FR.99"},
		"only_in_2.1":        {"ocpp2.0.1, ocpp2.1", "M01.FR.07"},
		"section_of_1.6":     {"ocpp2.1", "OCPP 1.6 section 4.2"},
		"not_a_requirement":  {"ocpp2.1", "Accepted"},
		"empty":              {"ocpp2.1", "C16, "},
		"unknown_everywhere": {"smoke", "Z99.FR.01"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			_, err := parseStep(t, test.tags, "the CSMS answers ["+test.requirement+"]")

			unknown, ok := errors.AsType[*diag.UnknownRequirementError](err)
			if !ok {
				t.Fatalf("error %v, want an UnknownRequirementError", err)
			}

			if unknown.Line == 0 || unknown.StepText != "the CSMS answers" {
				t.Errorf("error %+v", unknown)
			}
		})
	}
}
