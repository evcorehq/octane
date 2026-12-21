// SPDX-License-Identifier: MIT

//go:build !functional && !integration

package pattern_test

import (
	"testing"

	"github.com/evcorehq/octane/pkg/keywords/registry/internal/pattern"
)

// patternRawFrame is the pattern of the raw frame primitive keyword.
const patternRawFrame = "send raw frame {frame:any} on station {station:string}"

// Test_pattern_Match_anyTakesBracketedJSON checks that an {name:any}
// placeholder takes a JSON array or object with spaces as one value, up
// to its closing bracket, and ignores brackets inside JSON strings.
func Test_pattern_Match_anyTakesBracketedJSON(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		step string
		want string
	}{
		{
			name: "array with an object",
			step: `send raw frame [2, "m1", "BootNotification", {"chargePointVendor": "A B"}] on station "CP01"`,
			want: `[2, "m1", "BootNotification", {"chargePointVendor": "A B"}]`,
		},
		{
			name: "brackets inside a string",
			step: `send raw frame [2, "m]1", "DataTransfer", {"data": "{x"}] on station "CP01"`,
			want: `[2, "m]1", "DataTransfer", {"data": "{x"}]`,
		},
		{
			name: "one word",
			step: `send raw frame [] on station "CP01"`,
			want: `[]`,
		},
		{
			name: "extra closing bracket ends the value",
			step: `send raw frame [1]] on station "CP01"`,
			want: `[1]]`,
		},
		{
			name: "plain word",
			step: `send raw frame hello on station "CP01"`,
			want: `hello`,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			args, err := resolveStep(t, patternRawFrame, tc.step)
			if err != nil {
				t.Fatalf("Coerce: %v", err)
			}

			if got := args["frame"]; got != tc.want {
				t.Errorf("frame = %q, want %q", got, tc.want)
			}

			if got := args["station"]; got != "CP01" {
				t.Errorf("station = %q, want CP01", got)
			}
		})
	}
}

// Test_pattern_Match_anyUnclosedJSON checks that a JSON value that never
// closes does not swallow the rest of the step: the match fails.
func Test_pattern_Match_anyUnclosedJSON(t *testing.T) {
	t.Parallel()

	tokens, err := pattern.Parse(patternRawFrame)
	if err != nil {
		t.Fatalf(fmtParseErr, err)
	}

	if _, ok := pattern.Match(tokens, `send raw frame [2, "m1" on station "CP01"`); ok {
		t.Error("Match: want no match for an unclosed JSON array")
	}
}
