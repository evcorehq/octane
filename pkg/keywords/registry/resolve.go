// SPDX-License-Identifier: MIT

package registry

import (
	"cmp"
	"errors"
	"fmt"
	"slices"

	"github.com/evcorehq/octane/pkg/keywords/api"
	"github.com/evcorehq/octane/pkg/keywords/registry/internal/levenshtein"
	"github.com/evcorehq/octane/pkg/keywords/registry/internal/pattern"
)

// maxLevenshteinSuggestion is the inclusive upper bound on the
// Levenshtein edit distance for a pattern to be included as a
// "did you mean?" suggestion in [NoMatchError.Closest]. Patterns
// farther than this distance are not surfaced.
const maxLevenshteinSuggestion = 5

// Match is the successful result of a [Resolve] call. It pairs the
// matched [api.Keyword] with the bound [api.Args] whose values have
// been coerced to the Go types declared by the keyword pattern's
// {name:type} placeholders.
//
// The caller passes Match.Keyword.Func and Match.Args directly to the
// keyword execution layer.
type Match struct {
	// Keyword is the registered keyword whose pattern matched the
	// step text.
	Keyword api.Keyword

	// Args holds the named parameter values extracted from the step
	// text and coerced to their declared Go types. Accessor calls
	// such as Args.Int("n") panic if the key is absent; see
	// [api.Args] for the full panic contract.
	Args api.Args
}

// Resolve matches step against every registered keyword that is
// eligible for the given ocppVersion and returns the first match in
// resolution order.
//
// Resolution order (per ADR 0007 and plan 003 -4):
//  1. Domain-layer keywords whose OCPPVersion equals ocppVersion, or
//     whose OCPPVersion is the zero value (version-agnostic domain
//     keyword), are preferred over primitive-layer keywords.
//  2. Within each layer, longer patterns (by character count) are
//     tried before shorter ones to resolve ambiguity in favour of
//     the more specific pattern.
//  3. The first pattern that matches step is returned immediately;
//     remaining patterns are not consulted.
//
// Eligibility rules:
//   - Primitive-layer keywords (LayerPrimitive) are always eligible
//     regardless of their OCPPVersion value.
//   - Domain-layer keywords (LayerDomain) are eligible when their
//     OCPPVersion equals ocppVersion or when their OCPPVersion is
//     the zero value (version-agnostic).
//
// Resolve returns [*NoMatchError] when no keyword matches step, and
// [*TypeMismatchError] when a pattern matches but a placeholder value
// cannot be coerced to its declared type.
func Resolve(step string, ocppVersion api.OCPPVersion) (Match, error) {
	all := All()

	for _, keyword := range eligibleCandidates(all, ocppVersion) {
		matched, ok, err := tryMatch(step, keyword)
		if err != nil {
			return Match{}, err
		}

		if ok {
			return matched, nil
		}
	}

	return Match{}, &NoMatchError{
		StepText: step,
		Closest:  closestPattern(step, all),
	}
}

// eligibleCandidates filters and sorts keywords from all for the
// given version. Domain keywords whose OCPPVersion is not ocppVersion
// (and is not zero) are excluded. The result is ordered by
// (Layer descending, len(Pattern) descending) so that domain keywords
// and more-specific patterns are tried first.
func eligibleCandidates(
	all []api.Keyword,
	ocppVersion api.OCPPVersion,
) []api.Keyword {
	out := make([]api.Keyword, 0, len(all))

	for _, keyword := range all {
		if !isEligible(keyword, ocppVersion) {
			continue
		}

		out = append(out, keyword)
	}

	slices.SortStableFunc(out, func(left, right api.Keyword) int {
		return cmp.Or(
			// Higher Layer value wins (domain=2 before primitive=1).
			cmp.Compare(right.Layer, left.Layer),
			// Longer patterns are more specific; try them first.
			cmp.Compare(len(right.Pattern), len(left.Pattern)),
		)
	})

	return out
}

// isEligible reports whether keyword should be considered during
// resolution for the given ocppVersion.
//
// Primitive-layer keywords are always eligible. Domain-layer keywords
// are eligible when their OCPPVersion matches ocppVersion or when
// their OCPPVersion is the zero value (treated as version-agnostic).
func isEligible(keyword api.Keyword, ocppVersion api.OCPPVersion) bool {
	if keyword.Layer == api.LayerPrimitive {
		return true
	}

	// Domain layer: zero OCPPVersion means version-agnostic.
	return keyword.OCPPVersion == 0 ||
		keyword.OCPPVersion == ocppVersion
}

// tryMatch attempts to match step against keyword's pattern, and reports
// whether it did.
//
// A *[TypeMismatchError] is returned when the pattern matches
// structurally but a placeholder value cannot be coerced to its
// declared type.
func tryMatch(step string, keyword api.Keyword) (Match, bool, error) {
	tokens, err := pattern.Parse(keyword.Pattern)
	if err != nil {
		// No step can match a malformed pattern.
		return Match{}, false, nil //nolint:nilerr // see above
	}

	captures, matched := pattern.Match(tokens, step)
	if !matched {
		return Match{}, false, nil
	}

	coerced, err := pattern.Coerce(captures, tokens)
	if err != nil {
		var coercErr *pattern.CoercionError
		if errors.As(err, &coercErr) {
			return Match{}, false, &TypeMismatchError{
				ArgName:  coercErr.ArgName,
				Expected: coercErr.Expected,
				Got:      coercErr.Got,
			}
		}

		return Match{}, false, fmt.Errorf("registry: coerce args: %w", err)
	}

	return Match{Keyword: keyword, Args: api.NewArgs(coerced)}, true, nil
}

// closestPattern returns the registered pattern string whose
// Levenshtein distance to step is smallest and within
// [maxLevenshteinSuggestion]. An empty string is returned when no
// candidate is close enough.
func closestPattern(step string, all []api.Keyword) string {
	patterns := make([]string, len(all))
	for idx, keyword := range all {
		patterns[idx] = keyword.Pattern
	}

	closest := levenshtein.Closest(step, patterns)
	if levenshtein.Distance(step, closest) > maxLevenshteinSuggestion {
		return ""
	}

	return closest
}
