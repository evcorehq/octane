# dag

```go
import "github.com/evcorehq/octane/pkg/runner/internal/dag"
```

Only packages below `github.com/evcorehq/octane/pkg/runner` can import this package.

Package dag implements a directed acyclic graph for story dependency resolution.
The graph enforces acyclicity at edge-insertion time and produces a stable
topological ordering with ties broken by lexicographic node ID (constitution
principle IV: determinism).

All collection fields use slices rather than maps to guarantee deterministic
iteration and serialization order.

## Reference

| Name | What it is |
| --- | --- |
| [`CycleError`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/runner/internal/dag#CycleError) | CycleError is returned by Graph.AddEdge when inserting an edge would create a cycle in the dependency graph. |
| [`Edge`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/runner/internal/dag#Edge) | Edge is a directed dependency edge from a prerequisite node to a dependent node. |
| [`Graph`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/runner/internal/dag#Graph) | Graph is the dependency graph container. |
| [`New`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/runner/internal/dag#New) | New creates an empty Graph ready for use. |
| [`Node`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/runner/internal/dag#Node) | Node is a vertex in the dependency graph. |
| [`TopologicalOrder`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/runner/internal/dag#TopologicalOrder) | TopologicalOrder returns the nodes of g in a stable topological execution order. |
| [`ErrUnknownNode`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/runner/internal/dag#ErrUnknownNode) | ErrUnknownNode is returned by Graph.AddEdge when either endpoint of the requested edge has not been registered via Graph.AddNode. |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/octane/pkg/runner/internal/dag).
This package is part of [`octane`](../../../../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._
