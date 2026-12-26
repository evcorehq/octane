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

// Closest takes the first one in the alphabet of two that are as near, so the
// suggestion of an error message is always the same.
func TestClosest(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		needle     string
		candidates []string
		want       string
	}{
		{"wait", nil, ""},
		{"wiat 5s", []string{"send", "wait 5s", "close"}, "wait 5s"},
		{"cat", []string{"hat", "bat"}, "bat"},
		{"cat", []string{"bat", "hat"}, "bat"},
		{"far", []string{"nothing near"}, "nothing near"},
	} {
		if got := levenshtein.Closest(tc.needle, tc.candidates); got != tc.want {
			t.Errorf("Closest(%q, %q) = %q, want %q", tc.needle, tc.candidates, got, tc.want)
		}
	}
}
