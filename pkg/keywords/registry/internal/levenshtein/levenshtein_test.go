// SPDX-License-Identifier: MIT

//go:build !functional && !integration

package levenshtein_test

import (
	"testing"

	"github.com/evcorehq/octane/pkg/keywords/registry/internal/levenshtein"
)

func TestDistance(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		source, target string
		want           int
	}{
		{"", "", 0},
		{"", "abc", 3},
		{"abc", "", 3},
		{"Station", "station", 0},
		{"kitten", "sitting", 3},
		{"flaw", "lawn", 2},
		{"ab", "ba", 2},
	} {
		if got := levenshtein.Distance(tc.source, tc.target); got != tc.want {
			t.Errorf("Distance(%q, %q) = %d, want %d", tc.source, tc.target, got, tc.want)
		}

		if got := levenshtein.Distance(tc.target, tc.source); got != tc.want {
			t.Errorf("Distance(%q, %q) = %d, want %d", tc.target, tc.source, got, tc.want)
		}
	}
}
