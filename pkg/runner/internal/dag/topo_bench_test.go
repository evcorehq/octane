// SPDX-License-Identifier: MIT

//go:build !functional && !integration

package dag_test

import (
	"fmt"
	"testing"

	"github.com/evcorehq/octane/pkg/runner/internal/dag"
)

// BenchmarkTopologicalOrder builds and sorts the graph of a run: 500 stories that
// need the same boot story, and a chain of ten.
func BenchmarkTopologicalOrder(b *testing.B) {
	const (
		stories = 500
		chain   = 10
	)

	for b.Loop() {
		graph := dag.New()

		for number := range stories {
			graph.AddNode(dag.Node{ID: fmt.Sprint(number)})

			if number == 0 {
				continue
			}

			from := 0
			if number%chain != 0 {
				from = number - 1
			}

			if err := graph.AddEdge(dag.Edge{From: fmt.Sprint(from), To: fmt.Sprint(number)}); err != nil {
				b.Fatal(err)
			}
		}

		if order, err := dag.TopologicalOrder(graph); err != nil || len(order) != stories {
			b.Fatalf("order of %d stories, %v", len(order), err)
		}
	}
}
