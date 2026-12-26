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

	if d, ok := degenerateDistance(src, tgt); ok {
		return d
	}

	rows := len(src) + 1
	cols := len(tgt) + 1

	matrix := buildMatrix(rows, cols)

	fillMatrix(matrix, src, tgt, rows, cols)

	return matrix[rows-1][cols-1]
}

// degenerateDistance handles the degenerate cases for Distance: equal
// strings, or one of the strings being empty. It returns (distance, true)
// when a degenerate case applies, and (0, false) otherwise.
func degenerateDistance(src, tgt string) (int, bool) {
	if src == tgt {
		return 0, true
	}

	if len(src) == 0 {
		return len(tgt), true
	}

	if len(tgt) == 0 {
		return len(src), true
	}

	return 0, false
}

// buildMatrix allocates and initialises the base-case rows and columns
// of the Levenshtein DP matrix.
func buildMatrix(rows, cols int) [][]int {
	matrix := make([][]int, rows)
	for row := range matrix {
		matrix[row] = make([]int, cols)
	}

	// Base cases: converting to/from the empty string costs one
	// operation per character.
	for row := range rows {
		matrix[row][0] = row
	}

	for col := range cols {
		matrix[0][col] = col
	}

	return matrix
}

// fillMatrix populates the inner cells of the DP matrix using the
// standard Levenshtein recurrence.
func fillMatrix(matrix [][]int, src, tgt string, rows, cols int) {
	for row := 1; row < rows; row++ {
		for col := 1; col < cols; col++ {
			if src[row-1] == tgt[col-1] {
				matrix[row][col] = matrix[row-1][col-1]
			} else {
				matrix[row][col] = 1 + minOf3(
					matrix[row-1][col],   // deletion
					matrix[row][col-1],   // insertion
					matrix[row-1][col-1], // substitution
				)
			}
		}
	}
}

// Closest returns the element of candidates whose Levenshtein
// distance to needle is smallest. When two or more candidates share
// the minimum distance the one that is lexicographically first
// (after lower-casing) is returned, giving a deterministic result
// independent of slice order.
//
// An empty string is returned when candidates is empty.
func Closest(needle string, candidates []string) string {
	if len(candidates) == 0 {
		return ""
	}

	best := ""
	bestDist := -1

	for _, candidate := range candidates {
		dist := Distance(needle, candidate)

		switch {
		case bestDist < 0 || dist < bestDist:
			best = candidate
			bestDist = dist
		case dist == bestDist &&
			strings.ToLower(candidate) < strings.ToLower(best):
			best = candidate
		default:
			// dist > bestDist: current candidate is further; skip.
		}
	}

	return best
}

// minOf3 returns the smallest of three integers.
func minOf3(first, second, third int) int {
	if first <= second && first <= third {
		return first
	}

	if second <= third {
		return second
	}

	return third
}
