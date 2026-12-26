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
// The implementation keeps one row of the standard O(m*n)
// dynamic-programming matrix.
func Distance(src, tgt string) int {
	src = strings.ToLower(src)
	tgt = strings.ToLower(tgt)

	// row[col] is the distance between the part of src read so far and the
	// first col bytes of tgt.
	row := make([]int, len(tgt)+1)
	for col := range row {
		row[col] = col
	}

	for read := range len(src) {
		diagonal := row[0]
		row[0] = read + 1

		for col := range len(tgt) {
			substitution := diagonal
			if src[read] != tgt[col] {
				substitution++
			}

			diagonal = row[col+1]
			row[col+1] = min(row[col+1]+1, row[col]+1, substitution)
		}
	}

	return row[len(tgt)]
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
			(dist == bestDist && strings.ToLower(candidate) < strings.ToLower(best)) {
			best, bestDist = candidate, dist
		}
	}

	return best
}
