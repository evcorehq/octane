// SPDX-License-Identifier: MIT

package dag

// Topological ordering via Kahn's algorithm.
// This file is intentionally separate from dag.go so that the DAG
// construction and traversal concerns stay in distinct source units.

import (
	"cmp"
	"maps"
	"slices"
)

// TopologicalOrder returns the nodes of g in a stable topological
// execution order. Ties — multiple nodes whose in-degree drops to
// zero simultaneously — are broken by lexicographic [Node.ID],
// satisfying constitution principle IV (determinism).
//
// A graph has no cycle, because [Graph.AddEdge] refuses one, so the result
// holds every node.
//
// The algorithm is Kahn's, with the ready nodes in order of their ids.
func TopologicalOrder(grph *Graph) []Node {
	inDegree := maps.Clone(grph.inDegree)

	var ready []Node

	for _, node := range grph.nodes {
		if inDegree[node.ID] == 0 {
			ready = append(ready, node)
		}
	}

	order := make([]Node, 0, len(grph.nodes))

	for len(ready) > 0 {
		slices.SortFunc(ready, func(a, b Node) int { return cmp.Compare(a.ID, b.ID) })

		current := ready[0]
		order = append(order, current)
		ready = ready[1:]

		for _, neighborID := range grph.adjacency[current.ID] {
			inDegree[neighborID]--

			if inDegree[neighborID] == 0 {
				ready = append(ready, grph.nodes[grph.nodeIndex[neighborID]])
			}
		}
	}

	return order
}
