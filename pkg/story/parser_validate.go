// SPDX-License-Identifier: MIT

package story

import (
	"slices"
	"strings"

	"github.com/evcorehq/octane/pkg/story/ast"
	"github.com/evcorehq/octane/pkg/story/diag"
)

// validateParameters checks that parameters declares every {placeholder} in
// the text of the steps.
//
// It extracts {placeholder} tokens using a linear scan (no regex). If any
// placeholder name is not declared the function returns
// *diag.UnboundParameterError for the first offending step, including all
// unbound names found in that step.
//
// Placeholder syntax: {name} or {name:type}, where name is an identifier.
// The :type suffix is stripped before the lookup so that typed parameters
// still resolve correctly. Braces around anything else, such as a JSON
// object in a raw frame, are not a placeholder.
func validateParameters(file string, parameters []string, groups [][]ast.Step) error {
	declared := make(map[string]struct{}, len(parameters))

	for _, parameter := range parameters {
		declared[parameter] = struct{}{}
	}

	for _, group := range groups {
		for _, step := range group {
			unbound := findUnbound(step.Text, declared)
			if len(unbound) == 0 {
				continue
			}

			return &diag.UnboundParameterError{
				File:       file,
				Line:       step.Position.Line,
				Column:     step.Position.Column,
				Parameters: unbound,
				StepText:   step.Text,
				Suggestion: "declare the parameter(s) under " +
					"'Parameters:' in the Meta section",
			}
		}
	}

	return nil
}

// findUnbound returns the names of the placeholders in text that declared
// does not hold, sorted and without duplicates.
func findUnbound(text string, declared map[string]struct{}) []string {
	var unbound []string

	for pos := 0; pos < len(text); {
		name, advance := extractPlaceholderAt(text, pos)
		pos += advance

		if name == "" {
			continue
		}

		if _, ok := declared[name]; !ok {
			unbound = append(unbound, name)
		}
	}

	slices.Sort(unbound)

	return slices.Compact(unbound)
}

// extractPlaceholderAt attempts to read a '{...}' placeholder starting at
// pos in text. It returns (name, advance) where advance is the number of
// bytes to move forward. When no placeholder is found advance is 1 and name
// is empty.
func extractPlaceholderAt(text string, pos int) (string, int) {
	if text[pos] != '{' {
		return "", 1
	}

	inner, _, closed := strings.Cut(text[pos+1:], "}")
	name, _, _ := strings.Cut(inner, ":")

	if !closed || strings.Contains(inner, "\n") || !isIdentifier(name) {
		// Not a placeholder, for example the start of a JSON object.
		return "", 1
	}

	return name, len("{") + len(inner) + len("}")
}

// isIdentifier reports whether name is a placeholder name: a letter or
// underscore, then letters, digits or underscores. A JSON object such as
// {"key": 1} in a step is not a placeholder.
func isIdentifier(name string) bool {
	for idx, r := range name {
		if !isIdentLetter(r) && (idx == 0 || !isASCIIDigit(r)) {
			return false
		}
	}

	return name != ""
}

// isIdentLetter reports whether r is an ASCII letter or an underscore.
func isIdentLetter(r rune) bool {
	return r == '_' || (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z')
}

// isASCIIDigit reports whether r is an ASCII digit.
func isASCIIDigit(r rune) bool {
	return r >= '0' && r <= '9'
}
