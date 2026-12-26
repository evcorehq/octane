// SPDX-License-Identifier: MIT

//go:build !functional && !integration

package diag_test

import (
	"testing"

	"github.com/evcorehq/octane/pkg/story/diag"
)

// Every error starts with the place in the file, so that an editor can open it.
func TestErrorTexts(t *testing.T) {
	t.Parallel()

	const (
		file = "a.story"
		hint = "add it"
		step = "wait {x}"
	)

	for want, err := range map[string]error{
		`a.story:1:2: missing required key "Name"; add it`: &diag.MissingKeyError{
			File: file, Line: 1, Column: 2, Key: "Name", Suggestion: hint,
		},
		`a.story:1:2: missing Spec-Ref; add it`: &diag.MissingSpecRefError{
			File: file, Line: 1, Column: 2, Suggestion: hint,
		},
		`a.story:1:2: helper story must not have Spec-Ref "B01"; add it`: &diag.SpecRefOnHelperError{
			File: file, Line: 1, Column: 2, SpecRef: "B01", Suggestion: hint,
		},
		`a.story:1:2: malformed Depends entry [3]: no id; add it`: &diag.MalformedDependsError{
			File: file, Line: 1, Column: 2, EntryIndex: 3, Reason: "no id", Suggestion: hint,
		},
		`a.story:1:2: at least one Scenario section is required; add it`: &diag.MissingSectionError{
			File: file, Line: 1, Column: 2, Section: "Scenario", Suggestion: hint,
		},
		`a.story:1:2: unbound parameter(s) {x}, {y} in step "wait {x}"; add it`: &diag.UnboundParameterError{
			File: file, Line: 1, Column: 2, Parameters: []string{"x", "y"}, StepText: step, Suggestion: hint,
		},
		`a.story:1:2: unexpected EOF, expected a step; add it`: &diag.UnexpectedTokenError{
			File: file, Line: 1, Column: 2, Got: "EOF", Expected: "a step", Suggestion: hint,
		},
		`a.story:1:2: unknown requirement "B99" in step "wait {x}"; add it`: &diag.UnknownRequirementError{
			File: file, Line: 1, Column: 2, Requirement: "B99", StepText: step, Suggestion: hint,
		},
	} {
		if got := err.Error(); got != want {
			t.Errorf("%T = %q, want %q", err, got, want)
		}
	}
}
