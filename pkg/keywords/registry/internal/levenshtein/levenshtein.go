// SPDX-License-Identifier: MIT

// Package levenshtein provides edit-distance helpers used by the
// keyword registry to produce "did you mean?" suggestions when a
// step text does not match any registered pattern.
//
// Both exported functions are case-insensitive: inputs are
// lower-cased before comparison so that "BootNotification" and
// "bootnotification" have a distance of zero.
package levenshtein

import "strings"

// Distance returns the Levenshtein edit distance between strings
// src and tgt. The comparison is case-insensitive: both inputs are
// lower-cased before the distance is computed, so "Hello" and
// "hello" have distance zero.
//
// The implementation uses a standard O(m*n) dynamic-programming
// matrix. For the short keyword patterns used in OCTANE (typically
// fewer than 120 characters) this is well within acceptable bounds.
func Distance(src, tgt string) int {
	src = strings.ToLower(src)
	tgt = strings.ToLower(tgt)

	// matrix[row][col] is the distance between the first row bytes of src and
	// the first col bytes of tgt.
	matrix := make([][]int, len(src)+1)
	for row := range matrix {
		matrix[row] = make([]int, len(tgt)+1)
		matrix[row][0] = row
	}

	for col := range matrix[0] {
		matrix[0][col] = col
	}

	for row := range len(src) {
		for col := range len(tgt) {
			if src[row] == tgt[col] {
				matrix[row+1][col+1] = matrix[row][col]
			} else {
				matrix[row+1][col+1] = 1 + min(
					matrix[row][col+1], // deletion
					matrix[row+1][col], // insertion
					matrix[row][col],   // substitution
				)
			}
		}
	}

	return matrix[len(src)][len(tgt)]
}

// Closest returns the element of candidates whose Levenshtein
// distance to needle is smallest. When two or more candidates share
// the minimum distance the one that is lexicographically first
// (after lower-casing) is returned, giving a deterministic result
// independent of slice order.
//
// An empty string is returned when candidates is empty.
func Closest(needle string, candidates []string) string {
	var (
		best     string
		bestDist int
	)

	for idx, candidate := range candidates {
		dist := Distance(needle, candidate)

		if idx == 0 || dist < bestDist ||
			dist == bestDist && strings.ToLower(candidate) < strings.ToLower(best) {
			best, bestDist = candidate, dist
		}
	}

	return best
}
