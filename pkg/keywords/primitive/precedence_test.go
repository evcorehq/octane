// SPDX-License-Identifier: MIT

//go:build !functional && !integration

// Package primitive_test — domain-vs-primitive precedence tests (T-004-32).
//
// Validates spec 004 AC7: when a domain keyword and a primitive keyword share
// the same step pattern in a story declaring OCPP 1.6, the domain keyword
// wins.
//
// Strategy: register a fixture domain keyword whose pattern is unique enough
// that it cannot collide with any production primitive (the pattern literal
// "fixture: domain keyword beats primitive for ocpp16 step {n:int}" is not
// used by any production keyword).  Alongside it, register a primitive keyword
// with the same pattern.  This avoids calling the unexported reset() function
// from the registry package while keeping the test deterministic and parallel.

package primitive_test

import (
	"testing"

	"github.com/evcorehq/octane/pkg/keywords/api"
	"github.com/evcorehq/octane/pkg/keywords/registry"
)

// ── Named constants ──────────────────────────────────────────────────────────

const (
	// valueFixtureN is the int value bound to the {n:int} placeholder in the
	// step text exercised by the precedence tests.
	valueFixtureN = 42

	// stepPrecedenceFixture is the concrete step text that resolves against
	// patternPrecedenceFixture.
	stepPrecedenceFixture = fixturePrefix + "42"

	// msgResolveUnexpectedErr is the message format for unexpected Resolve
	// errors in precedence tests.
	msgResolveUnexpectedErr = "registry.Resolve: unexpected error: %v"
)

// ── Tests ────────────────────────────────────────────────────────────────────

// Test_primitive_precedence_domainWinsForOCPP16 verifies that when the
// resolver runs for OCPP 1.6 and both a domain keyword (OCPP16-scoped) and a
// primitive keyword share the same step pattern, the domain keyword wins
// (spec 004 AC7, ADR 0007).
func Test_primitive_precedence_domainWinsForOCPP16(t *testing.T) {
	t.Parallel()

	// Invariant: Resolve(OCPP16) selects the domain-layer keyword when both a
	// domain keyword and a primitive keyword match the same step text (AC7).
	match, err := registry.Resolve(stepPrecedenceFixture, api.OCPP16)
	if err != nil {
		t.Fatalf(msgResolveUnexpectedErr, err)
	}

	if match.Keyword.Layer != api.LayerDomain {
		t.Errorf(
			"Match.Keyword.Layer: want LayerDomain "+
				"(domain wins over primitive), got %v",
			match.Keyword.Layer,
		)
	}

	if match.Keyword.OCPPVersion != api.OCPP16 {
		t.Errorf(
			"Match.Keyword.OCPPVersion: want OCPP16, got %v",
			match.Keyword.OCPPVersion,
		)
	}
}

// Test_primitive_precedence_argsCorrectlyBound verifies that the matched
// keyword (regardless of layer) correctly binds the {n:int} placeholder from
// the step text, confirming the pattern match and coercion path is healthy.
func Test_primitive_precedence_argsCorrectlyBound(t *testing.T) {
	t.Parallel()

	// Invariant: the {n:int} placeholder is bound to 42 in both resolution
	// paths (domain for OCPP16).
	match, err := registry.Resolve(stepPrecedenceFixture, api.OCPP16)
	if err != nil {
		t.Fatalf(msgResolveUnexpectedErr, err)
	}

	gotN := match.Args.Int("n")
	if gotN != valueFixtureN {
		t.Errorf(
			"Args.Int(%q): want %d, got %d",
			"n",
			valueFixtureN,
			gotN,
		)
	}
}

// Test_primitive_precedence_domainPatternString verifies that the domain
// keyword's registered pattern string is preserved verbatim through the
// resolution path — ensuring no silent truncation or modification occurs.
func Test_primitive_precedence_domainPatternString(t *testing.T) {
	t.Parallel()

	// Invariant: the returned Match carries the exact registered
	// pattern string.
	match, err := registry.Resolve(stepPrecedenceFixture, api.OCPP16)
	if err != nil {
		t.Fatalf(msgResolveUnexpectedErr, err)
	}

	if match.Keyword.Pattern != patternPrecedenceFixture {
		t.Errorf(
			"Match.Keyword.Pattern: want %q, got %q",
			patternPrecedenceFixture,
			match.Keyword.Pattern,
		)
	}
}
