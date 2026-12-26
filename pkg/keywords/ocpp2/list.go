// SPDX-License-Identifier: MIT

package ocpp2

import (
	"maps"
	"slices"
)

// listMatch looks for an element of a list on the wire for each element that a
// story wants. No two of them get the same one.
type listMatch struct {
	// fits holds, for each wanted element, the positions that match it alone.
	fits [][]int
	// owner holds, for each position, the wanted element that has it, or -1.
	owner []int
}

// unmatched returns the number of the first element of want that has no element
// of list of its own, or -1. Without one it keeps the values of the names in
// angle brackets.
func (m *matcher) unmatched(path string, want, list []any) int {
	found := listMatch{fits: make([][]int, len(want)), owner: slices.Repeat([]int{-1}, len(list))}

	for index, item := range want {
		for position, candidate := range list {
			before := maps.Clone(m.fresh)
			if m.value(path, item, candidate) == nil {
				found.fits[index] = append(found.fits[index], position)
			}

			m.fresh = before
		}

		if !found.take(index, make([]bool, len(list))) {
			return index
		}
	}

	// These places are right unless two elements give a name in angle brackets
	// another value, so place tries them first.
	for position, index := range found.owner {
		if index >= 0 {
			fits := found.fits[index]
			first := slices.Index(fits, position)
			fits[0], fits[first] = fits[first], fits[0]
		}
	}

	placed := m.place(path, want, list, found.fits, make([]bool, len(list)))
	if placed == len(want) {
		return -1
	}

	return placed
}

// take gives the wanted element index a position of its own. When another one
// has the position, that one takes another position, if it can. seen holds the
// positions that the search has tried.
func (l *listMatch) take(index int, seen []bool) bool {
	for _, position := range l.fits[index] {
		if seen[position] {
			continue
		}

		seen[position] = true

		if l.owner[position] < 0 || l.take(l.owner[position], seen) {
			l.owner[position] = index

			return true
		}
	}

	return false
}

// place compares the wanted elements in order with the positions in fits that
// are not used, and keeps the values of the names. When a later element does
// not match those values, it goes back and tries another position. It returns
// how many elements have a place.
func (m *matcher) place(path string, want, list []any, fits [][]int, used []bool) int {
	if len(want) == 0 {
		return 0
	}

	placed := 0

	for _, position := range fits[0] {
		before := maps.Clone(m.fresh)

		if used[position] || m.value(path, want[0], list[position]) != nil {
			m.fresh = before

			continue
		}

		used[position] = true

		placed = max(placed, 1+m.place(path, want[1:], list, fits[1:], used))
		if placed == len(want) {
			return placed
		}

		used[position] = false
		m.fresh = before
	}

	return placed
}
