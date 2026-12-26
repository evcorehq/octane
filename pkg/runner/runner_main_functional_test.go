// SPDX-License-Identifier: MIT

//go:build !unit && !integration

package runner_test

import (
	"testing"

	"github.com/evcorehq/octane/pkg/keywords/lifecycle"
	"github.com/evcorehq/octane/pkg/keywords/primitive"
)

// TestMain registers all keyword packages before running any tests.
// Without this, keywords like "wait 0s" (primitive) would not be found
// by the runner's keyword resolver.
func TestMain(m *testing.M) {
	primitive.Register()
	lifecycle.Register()
	registerNotSupportedFixtures()
	registerFailureFixtures()
	registerRequirementFixtures()
	registerTraceFixture()
	registerSecurityFixture()
	m.Run()
}
