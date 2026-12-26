// SPDX-License-Identifier: MIT

//go:build !functional && !integration

package api_test

import (
	"testing"

	"github.com/evcorehq/octane/pkg/keywords/api"
)

func TestOCPPVersion(t *testing.T) {
	t.Parallel()

	for text, want := range map[string]api.OCPPVersion{
		"1.6": api.OCPP16, "2.0.1": api.OCPP201, "2.1": api.OCPP21,
	} {
		got, ok := api.ParseOCPPVersion(text)
		if got != want || !ok || got.String() != text || got.Subprotocol() != "ocpp"+text {
			t.Errorf("ParseOCPPVersion(%q) = %v, %t with subprotocol %s", text, got, ok, got.Subprotocol())
		}
	}

	if got, ok := api.ParseOCPPVersion("2.0"); ok || got.String() != "unknown" {
		t.Errorf("ParseOCPPVersion(\"2.0\") = %v, %t, want no version", got, ok)
	}
}
