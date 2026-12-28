// SPDX-License-Identifier: MIT

//go:build !unit && !integration

package ocpp21_test

import (
	"testing"

	"github.com/evcorehq/octane/pkg/keywords/ocpp21"
)

// TestMain registers the keywords once, for the example.
func TestMain(m *testing.M) {
	ocpp21.Register()
	m.Run()
}
