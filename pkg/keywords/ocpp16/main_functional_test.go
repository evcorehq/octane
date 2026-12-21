// SPDX-License-Identifier: MIT

//go:build !unit && !integration

package ocpp16_test

import (
	"testing"

	"github.com/evcorehq/octane/pkg/keywords/lifecycle"
	"github.com/evcorehq/octane/pkg/keywords/ocpp16"
	"github.com/evcorehq/octane/pkg/keywords/primitive"
)

// TestMain registers all keyword packages once before any test runs.
func TestMain(m *testing.M) {
	primitive.Register()
	lifecycle.Register()
	ocpp16.Register()
	m.Run()
}
