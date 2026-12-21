// SPDX-License-Identifier: MIT

// The TestMain of package primitive_test, shared by the unit and the
// functional tests: both resolve keywords through the global registry.

package primitive_test

import (
	"context"
	"testing"

	"github.com/evcorehq/octane/pkg/keywords/api"
	"github.com/evcorehq/octane/pkg/keywords/primitive"
	"github.com/evcorehq/octane/pkg/keywords/registry"
)

const (
	// fixturePrefix is the shared prefix for precedence fixture patterns.
	// The "fixture:" prefix makes them globally unique.
	fixturePrefix = "fixture: domain keyword beats primitive for ocpp16 step "

	// patternPrecedenceFixture is the shared step pattern used for both the
	// fixture domain keyword and the fixture primitive keyword.  The prefix
	// "fixture:" makes it globally unique so it cannot collide with any
	// production-registered keyword and avoids needing registry.reset().
	patternPrecedenceFixture = fixturePrefix + "{n:int}"
)

// fixtureNoopFunc is the Func shared by all fixture keywords.  Its body is
// intentionally empty; the test only cares about which keyword the resolver
// selects, not what the keyword does.
func fixtureNoopFunc(_ context.Context, _ api.State, _ api.Args) error {
	return nil
}

// TestMain registers all production primitive keywords and the fixture
// keywords once before any test in this package runs.  Explicit registration
// via primitive.Register() replaces the former init() hook and satisfies the
// gochecknoinits linter rule.
func TestMain(m *testing.M) {
	// Register all production primitive keywords so that resolveFunc() and
	// registry.Resolve() work correctly in every test in this package.
	primitive.Register()

	// Register the fixture primitive keyword.
	registry.Register(api.Keyword{
		Pattern:     patternPrecedenceFixture,
		Layer:       api.LayerPrimitive,
		OCPPVersion: 0,
		Func:        fixtureNoopFunc,
	})

	// Register the fixture domain keyword scoped to OCPP 1.6.  By ADR 0007,
	// the domain layer (value=2) beats the primitive layer (value=1) for the
	// same pattern when the story declares OCPP 1.6.
	registry.Register(api.Keyword{
		Pattern:     patternPrecedenceFixture,
		Layer:       api.LayerDomain,
		OCPPVersion: api.OCPP16,
		Func:        fixtureNoopFunc,
	})

	m.Run()
}
