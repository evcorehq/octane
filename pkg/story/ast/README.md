# ast

```go
import "github.com/evcorehq/octane/pkg/story/ast"
```

Package ast defines the typed abstract syntax tree produced by parsing .story
files. Every exported type uses ordered slices rather than maps to guarantee
deterministic serialization (constitution principle IV).

The function Parse of the package story makes a [Story]. A Story has its [Meta]
and its scenarios, a [Scenario] has its steps, and each [Step] has its text and
its [Position] in the file. The package runner reads the tree and never changes
it.

## Reference

| Name | What it is |
| --- | --- |
| [`Dependency`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/story/ast#Dependency) | Dependency declares a prerequisite story that must run (and pass) before the current story executes. |
| [`Meta`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/story/ast#Meta) | Meta holds the structured header of a .story file. |
| [`Position`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/story/ast#Position) | Position records a source location within a .story file. |
| [`Scenario`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/story/ast#Scenario) | Scenario is a named step container within a story. |
| [`Scope`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/story/ast#Scope) | Scope controls how many times a prerequisite story runs relative to its dependent story. |
| [`Step`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/story/ast#Step) | Step represents a single step line within a Background, Setup, Scenario, or Teardown section. |
| [`StepKind`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/story/ast#StepKind) | StepKind identifies the keyword that introduces a step. |
| [`Story`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/story/ast#Story) | Story is the root AST node produced by parsing a single .story file. |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/octane/pkg/story/ast).
This package is part of [`octane`](../../../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `pkgreadme`._

[Meta]: https://pkg.go.dev/github.com/evcorehq/octane/pkg/story/ast#Meta
[Position]: https://pkg.go.dev/github.com/evcorehq/octane/pkg/story/ast#Position
[Scenario]: https://pkg.go.dev/github.com/evcorehq/octane/pkg/story/ast#Scenario
[Step]: https://pkg.go.dev/github.com/evcorehq/octane/pkg/story/ast#Step
[Story]: https://pkg.go.dev/github.com/evcorehq/octane/pkg/story/ast#Story
