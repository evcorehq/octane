// SPDX-License-Identifier: MIT

//go:build !functional && !integration

package story

import (
	"slices"
	"testing"
)

// Test_findUnbound_ignoresJSONBraces checks that braces around anything
// other than an identifier, such as a JSON object in a raw frame, are not
// a story placeholder, while {name} and {name:type} are.
func Test_findUnbound_ignoresJSONBraces(t *testing.T) {
	t.Parallel()

	declared := map[string]struct{}{"connectorId": {}}

	tests := []struct {
		name string
		text string
		want []string
	}{
		{name: "JSON object", text: `send raw frame [2, "m1", "A", {"chargePointVendor": "T"}] on station "CP01"`},
		{name: "empty braces", text: `send raw frame [2, "m1", "Heartbeat", {}] on station "CP01"`},
		{name: "declared", text: `connector {connectorId} is ready`},
		{name: "undeclared", text: `connector {idTag} and {idTag:string}`, want: []string{"idTag", "idTag:string"}},
		{name: "digit first", text: `value {1abc}`},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			if got := findUnbound(tc.text, declared); !slices.Equal(got, tc.want) {
				t.Errorf("findUnbound(%q) = %v, want %v", tc.text, got, tc.want)
			}
		})
	}
}
