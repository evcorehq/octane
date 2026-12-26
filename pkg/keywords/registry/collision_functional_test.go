// SPDX-License-Identifier: MIT

//go:build !unit && !integration

// Package registry exercises collision detection in the global keyword
// registry. Tests run in the same package (white-box) so that
// resetGlobalRegistry can be called to isolate each scenario.
// Given two keyword registrations with the same (Layer, OCPPVersion,
// Pattern) tuple, when the second Register call executes, then the program
// panics with a message naming both registration sites.

package registry

import (
	"context"
	"strings"
	"testing"

	"github.com/evcorehq/octane/pkg/keywords/api"
)

const (
	// patternCollision is the shared pattern used in collision scenarios.
	patternCollision = "station {s:station} sends BootNotification"

	// patternAlt is a distinct pattern that must not collide.
	patternAlt = "station {s:station} sends Heartbeat"
)

// noopFunc is a minimal keyword Func that satisfies the api.Func signature
// without performing any action. It is used wherever a real implementation
// is not relevant to the invariant under test.
func noopFunc(_ context.Context, _ api.State, _ api.Args) error {
	return nil
}

// Test_registry_Register_collisionPanicMessageContainsBothSites verifies
// that a second registration of the same (Layer, OCPPVersion, Pattern) panics,
// and that the message names the places of both registrations.
func Test_registry_Register_collisionPanicMessageContainsBothSites(
	t *testing.T,
) {
	resetGlobalRegistry(t)

	keyword := api.Keyword{
		Pattern:     patternCollision,
		Layer:       api.LayerDomain,
		OCPPVersion: api.OCPP16,
		Func:        noopFunc,
	}

	Register(keyword)

	defer func() {
		msg, ok := recover().(string)
		if !ok || !strings.HasPrefix(msg, "registry: keyword collision") ||
			strings.Count(msg, "collision_functional_test.go:") != 2 {
			t.Errorf("panic message %q, want a keyword collision with both places", msg)
		}
	}()

	Register(keyword)
}

// Test_registry_Register_differentLayerSamePatternDoesNotPanic verifies
// that two keywords sharing the same Pattern and OCPPVersion but different
// Layers are NOT a collision and both register successfully.
func Test_registry_Register_differentLayerSamePatternDoesNotPanic(
	t *testing.T,
) {
	// Invariant: (Pattern, Layer=Primitive, OCPPVersion) and
	// (Pattern, Layer=Domain, OCPPVersion) are distinct keys — no panic.
	resetGlobalRegistry(t)

	// First registration: primitive layer.
	Register(api.Keyword{
		Pattern:     patternAlt,
		Layer:       api.LayerPrimitive,
		OCPPVersion: api.OCPP16,
		Func:        noopFunc,
	})

	// Second registration: domain layer — must NOT panic.
	Register(api.Keyword{
		Pattern:     patternAlt,
		Layer:       api.LayerDomain,
		OCPPVersion: api.OCPP16,
		Func:        noopFunc,
	})

	keywords := All()

	const wantCount = 2

	if len(keywords) != wantCount {
		t.Errorf(
			"All() count: want %d (both layers registered), got %d",
			wantCount,
			len(keywords),
		)
	}
}

// Test_registry_Register_panicsOnBadPattern verifies that a pattern that no
// step can match stops the program at startup.
func Test_registry_Register_panicsOnBadPattern(t *testing.T) {
	for _, bad := range []string{"wait {d:nothing}", "from {a:int} to {a:int}", "wait {d:int"} {
		resetGlobalRegistry(t)

		func() {
			defer func() {
				if msg, ok := recover().(string); !ok || !strings.Contains(msg, "collision_functional_test.go:") {
					t.Errorf("Register(%q): panic message %q, want one with the place", bad, msg)
				}
			}()

			Register(api.Keyword{Pattern: bad, Layer: api.LayerPrimitive, Func: noopFunc})
		}()
	}
}
