// SPDX-License-Identifier: MIT

package story

import (
	"regexp"
	"slices"
	"strings"

	"github.com/evcorehq/octane/pkg/internal/requirement"
	"github.com/evcorehq/octane/pkg/keywords/api"
	"github.com/evcorehq/octane/pkg/story/ast"
	"github.com/evcorehq/octane/pkg/story/diag"
)

// requirementsRE matches the requirements at the end of a step, such as
// "[M01.FR.07]". A JSON list at the end of a step holds quotes, braces or
// numbers, so it does not match.
var requirementsRE = regexp.MustCompile(`^(.*\S)\s+\[([A-Z][^\[\]{}"]*)\]$`)

// splitRequirements returns the text of a step without its requirements, and
// the requirements (ADR 0042).
func splitRequirements(text string) (string, []string) {
	parts := requirementsRE.FindStringSubmatch(text)
	if parts == nil {
		return text, nil
	}

	requirements := strings.Split(parts[2], ",")
	for index, one := range requirements {
		requirements[index] = strings.TrimSpace(one)
	}

	return parts[1], requirements
}

// validateRequirements checks that each requirement exists in every OCPP
// version that the tags declare, or in any version when they declare none.
func validateRequirements(file string, tags []string, groups [][]ast.Step) error {
	for _, group := range groups {
		for _, step := range group {
			for _, one := range step.Requirements {
				if isRequirement(tags, one) {
					continue
				}

				return &diag.UnknownRequirementError{
					File:        file,
					Line:        step.Position.Line,
					Column:      step.Position.Column,
					Requirement: one,
					StepText:    step.Text,
					Suggestion: "write an id such as M01.FR.07, or a section such as " +
						"\"OCPP 1.6 section 4.2\" or \"Part 4 section 4.2.2\", " +
						"that each OCPP version in the Tags has",
				}
			}
		}
	}

	return nil
}

// isRequirement reports whether the OCPP versions of tags have reference.
func isRequirement(tags []string, reference string) bool {
	unknown := func(version api.OCPPVersion) bool { return !requirement.Known(version, reference) }

	var declared []api.OCPPVersion

	for _, tag := range tags {
		if version, ok := api.ParseOCPPVersion(strings.TrimPrefix(tag, "ocpp")); ok {
			declared = append(declared, version)
		}
	}

	if len(declared) == 0 {
		return !unknown(api.OCPP16) || !unknown(api.OCPP201) || !unknown(api.OCPP21)
	}

	return !slices.ContainsFunc(declared, unknown)
}
