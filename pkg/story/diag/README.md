# diag

```go
import "github.com/evcorehq/octane/pkg/story/diag"
```

Package diag defines typed diagnostic errors returned by the .story file parser.
Every error type carries source location (file, line, column) and a
human-readable suggestion so tooling can render actionable messages.

This package is a leaf: it has zero imports from other octane packages to avoid
import cycles.

## Example

Find the place of a mistake, to show it in an editor. The error comes from
story.Parse.

```go
var err error = &diag.MissingSpecRefError{
    File:       "boot.story",
    Line:       1,
    Column:     1,
    Suggestion: "add 'Spec-Ref: <section>' to the Meta section",
}

var missing *diag.MissingSpecRefError
if errors.As(err, &missing) {
    fmt.Println(missing.File, missing.Line, missing.Column)
    fmt.Println(missing.Suggestion)
}
```

Output:

```text
boot.story 1 1
add 'Spec-Ref: <section>' to the Meta section
```

## Reference

| Name | What it is |
| --- | --- |
| [`MalformedDependsError`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/story/diag#MalformedDependsError) | MalformedDependsError indicates that a single entry in a Depends: block is malformed and cannot be parsed. |
| [`MissingKeyError`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/story/diag#MissingKeyError) | MissingKeyError indicates that a required Meta key is absent from a .story file. |
| [`MissingSectionError`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/story/diag#MissingSectionError) | MissingSectionError indicates that a required top-level section is absent. |
| [`MissingSpecRefError`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/story/diag#MissingSpecRefError) | MissingSpecRefError indicates that a conformance story (one without the "helper" tag) is missing its Spec-Ref Meta key. |
| [`SpecRefOnHelperError`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/story/diag#SpecRefOnHelperError) | SpecRefOnHelperError indicates that a helper story (tagged "helper") has a Spec-Ref key, which is not allowed because helpers are not conformance tests. |
| [`UnboundParameterError`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/story/diag#UnboundParameterError) | UnboundParameterError indicates that one or more {placeholder} tokens in a step's text reference parameters not declared in the Parameters: block. |
| [`UnexpectedTokenError`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/story/diag#UnexpectedTokenError) | UnexpectedTokenError indicates that the parser encountered a token it did not expect at that position in the grammar. |
| [`UnknownRequirementError`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/story/diag#UnknownRequirementError) | UnknownRequirementError indicates that a step names a requirement that an OCPP version of the story does not have (ADR 0042). |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/octane/pkg/story/diag).
This package is part of [`octane`](../../../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._
