// SPDX-License-Identifier: MIT

//go:build !unit && !integration

package primitive_test

import (
	"testing"

	"github.com/evcorehq/octane/pkg/keywords/primitive"
)

// TestMain registers the primitive keywords once, for resolveFunc.
func TestMain(m *testing.M) {
	primitive.Register()
	m.Run()
}
