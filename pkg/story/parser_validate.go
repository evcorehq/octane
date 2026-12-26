// SPDX-License-Identifier: MIT

package story

import (
	"slices"
	"strings"

	"github.com/evcorehq/octane/pkg/story/ast"
	"github.com/evcorehq/octane/pkg/story/diag"
)

// validateParameters returns *diag.UnboundParameterError for the first step
// whose text has a {placeholder} that is not in parameters. The error holds
// all the unbound names of that step.
//
// Placeholder syntax: {name}, where name is an identifier. The form {name:type}
// belongs to the pattern of a keyword: in a story it gets no value, so it is
// unbound. Braces around anything else, such as a JSON
// object in a raw frame, are not a placeholder.
func validateParameters(file string, parameters []string, groups [][]ast.Step) error {
	declared := make(map[string]struct{}, len(parameters))

	for _, param := range parameters {
		declared[param] = struct{}{}
	}

	for _, step := range slices.Concat(groups...) {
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
				"'Parameters:' in the Meta section, and write each one without a type",
		}
	}

	return nil
}

// findUnbound returns the placeholder names in text that are not declared,
// sorted and without duplicates.
func findUnbound(text string, declared map[string]struct{}) []string {
	var unbound []string

	for pos := 0; pos < len(text); {
		name, advance := extractPlaceholderAt(text, pos)
		pos += advance

		if _, ok := declared[name]; name != "" && !ok {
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

	end := pos + 1

	for end < len(text) && text[end] != '}' && text[end] != '\n' {
		end++
	}

	if end >= len(text) || text[end] != '}' {
		return "", 1
	}

	placeholder := text[pos+1 : end]

	name, _, _ := strings.Cut(placeholder, ":")
	if !isIdentifier(name) {
		// Not a placeholder, for example the start of a JSON object.
		return "", 1
	}

	return placeholder, end - pos + 1
}

// isIdentifier reports whether name is a placeholder name: a letter or
// underscore, then letters, digits or underscores. A JSON object such as
// {"key": 1} in a step is not a placeholder.
func isIdentifier(name string) bool {
	if name == "" {
		return false
	}

	for idx, r := range name {
		if !isIdentLetter(r) && (idx == 0 || !isASCIIDigit(r)) {
			return false
		}
	}

	return true
}

// isIdentLetter reports whether r is an ASCII letter or an underscore.
func isIdentLetter(r rune) bool {
	return r == '_' || (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z')
}

// isASCIIDigit reports whether r is an ASCII digit.
func isASCIIDigit(r rune) bool {
	return r >= '0' && r <= '9'
}
