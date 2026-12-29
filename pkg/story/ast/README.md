# ast

```go
import "github.com/evcorehq/octane/pkg/story/ast"
```

Package ast defines the typed abstract syntax tree produced by parsing .story
files. Every exported type uses ordered slices rather than maps to guarantee
deterministic serialization (constitution principle IV).

The function Parse of the package story makes a [Story]. A Story has its [Meta]
and its scenarios, a [Scenario] has its steps, and each [Step] has its text and
its [Position] in the file. The package runner reads the tree. It changes only
Depends of [Meta], when it runs a story once for each version of OCPP.

## Reference

| Name | What it is |
| --- | --- |
| [`Dependency`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/story/ast#Dependency) | Dependency declares a prerequisite story that must run (and pass) before the current story executes. |
| [`Meta`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/story/ast#Meta) | Meta holds the structured header of a .story file. |
| [`Position`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/story/ast#Position) | Position records a source location within a .story file. |
| [`Scenario`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/story/ast#Scenario) | Scenario is a named step container within a story. |
| [`Scope`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/story/ast#Scope) | Scope controls how many times a prerequisite story runs relative to its dependent story. |
| [`ScopePerStation`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/story/ast#ScopePerStation) | ScopePerStation runs the prerequisite once per station handle. |
| [`ScopePerRun`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/story/ast#ScopePerRun) | ScopePerRun runs the prerequisite once per octane run invocation, regardless of station count. |
| [`ScopeGlobal`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/story/ast#ScopeGlobal) | ScopeGlobal runs the prerequisite once across the cache validity window (see CacheTTL). |
| [`Step`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/story/ast#Step) | Step represents a single step line within a Background, Setup, Scenario, or Teardown section. |
| [`StepKind`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/story/ast#StepKind) | StepKind identifies the keyword that introduces a step. |
| [`StepGiven`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/story/ast#StepGiven) | StepGiven introduces a precondition. |
| [`StepWhen`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/story/ast#StepWhen) | StepWhen introduces an action. |
| [`StepThen`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/story/ast#StepThen) | StepThen introduces an expected outcome. |
| [`StepAnd`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/story/ast#StepAnd) | StepAnd continues the preceding step kind. |
| [`StepBut`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/story/ast#StepBut) | StepBut introduces a negative continuation of the preceding step kind. |
| [`StepAction`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/story/ast#StepAction) | StepAction represents a bare action line with no Gherkin keyword prefix. |
| [`Story`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/story/ast#Story) | Story is the root AST node produced by parsing a single .story file. |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/octane/pkg/story/ast).
This package is part of [`octane`](../../../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._

[Meta]: https://pkg.go.dev/github.com/evcorehq/octane/pkg/story/ast#Meta
[Position]: https://pkg.go.dev/github.com/evcorehq/octane/pkg/story/ast#Position
[Scenario]: https://pkg.go.dev/github.com/evcorehq/octane/pkg/story/ast#Scenario
[Step]: https://pkg.go.dev/github.com/evcorehq/octane/pkg/story/ast#Step
[Story]: https://pkg.go.dev/github.com/evcorehq/octane/pkg/story/ast#Story
