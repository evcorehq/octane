// SPDX-License-Identifier: MIT

//go:build !unit && !integration

package ocpp201_test

import (
	"testing"

	"github.com/evcorehq/octane/pkg/keywords/ocpp201"
)

// TestMain registers the keywords once, for the example.
func TestMain(m *testing.M) {
	ocpp201.Register()
	m.Run()
}
