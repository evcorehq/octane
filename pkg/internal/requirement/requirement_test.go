// SPDX-License-Identifier: MIT

//go:build !functional && !integration

package requirement_test

import (
	"testing"

	"github.com/evcorehq/octane/pkg/internal/requirement"
	"github.com/evcorehq/octane/pkg/keywords/api"
)

func TestKnown(t *testing.T) {
	t.Parallel()

	for _, test := range []struct {
		version   api.OCPPVersion
		reference string
		want      bool
	}{
		{api.OCPP16, "OCPP 1.6 section 4.2", true},
		{api.OCPP16, "OCPP-J 1.6 section 4.1.4", true},
		{api.OCPP16, "Security Whitepaper section 5.1", true},
		{api.OCPP16, "A00.FR.317", true},
		{api.OCPP16, "B01.FR.02", false},
		{api.OCPP201, "M01.FR.07", false},
		{api.OCPP201, "Part 4 section 3.2", true},
		{api.OCPP201, "C16", true},
		{api.OCPP201, "Q01.FR.04", false},
		{api.OCPP21, "Q01.FR.04", true},
		{api.OCPP21, "M01.FR.07", true},
		{api.OCPP21, "FR.04", true},
		{api.OCPP21, "M01.FR.0", false},
		{api.OCPP21, "M01.FR.07\nM01.FR.08", false},
		{api.OCPP21, "", false},
		{0, "M01.FR.07", false},
	} {
		if got := requirement.Known(test.version, test.reference); got != test.want {
			t.Errorf("Known(%s, %q) = %t, want %t", test.version, test.reference, got, test.want)
		}
	}
}
