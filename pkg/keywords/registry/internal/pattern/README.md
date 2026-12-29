# pattern

```go
import "github.com/evcorehq/octane/pkg/keywords/registry/internal/pattern"
```

Only packages below `github.com/evcorehq/octane/pkg/keywords/registry` can import this package.

Package pattern implements the {name:type} placeholder parser for OCTANE keyword
patterns.

A keyword pattern is a string composed of two kinds of segments: literal text
(matched case-insensitively against step text) and typed placeholders of the
form {name:type}. [Parse] splits a pattern string into an ordered slice of
[Token] values so that the pattern matcher (see match.go) and the type coercer
(see coerce.go) can operate on structured data rather than raw strings.

Supported placeholder types are: string, int, float, bool, duration, station,
and any. Any other type token is rejected with an error at parse time so that
registration-time failures surface before any step is executed.

## Reference

| Name | What it is |
| --- | --- |
| [`Coerce`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/keywords/registry/internal/pattern#Coerce) | Coerce converts the raw string captures produced by Match into typed Go values according to the declared PlaceholderType of each KindPlaceholder token in tokens. |
| [`Match`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/keywords/registry/internal/pattern#Match) | Match attempts to match a parsed keyword pattern (expressed as a slice of Token values produced by Parse) against a step text string. |
| [`Near`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/keywords/registry/internal/pattern#Near) | Near returns the distance between a pattern and a step that does not match it, and whether they are near enough for a suggestion. |
| [`CoercionError`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/keywords/registry/internal/pattern#CoercionError) | CoercionError is returned by Coerce when a captured string token cannot be converted to the Go type declared by its placeholder. |
| [`Kind`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/keywords/registry/internal/pattern#Kind) | Kind indicates whether a Token represents a literal segment or a typed placeholder. |
| [`KindLiteral`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/keywords/registry/internal/pattern#KindLiteral) | KindLiteral marks a token whose text must match the step verbatim (case-insensitively, with flexible whitespace). |
| [`KindPlaceholder`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/keywords/registry/internal/pattern#KindPlaceholder) | KindPlaceholder marks a token that captures one word from the step text and coerces it to the declared PlaceholderType. |
| [`PlaceholderType`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/keywords/registry/internal/pattern#PlaceholderType) | PlaceholderType is the type declared inside a {name:type} placeholder. |
| [`TypeString`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/keywords/registry/internal/pattern#TypeString) | TypeString accepts any whitespace-delimited token, or a double-quoted value that may hold spaces. |
| [`TypeInt`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/keywords/registry/internal/pattern#TypeInt) | TypeInt accepts a token that can be parsed as a base-10 integer (no fraction, no exponent). |
| [`TypeFloat`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/keywords/registry/internal/pattern#TypeFloat) | TypeFloat accepts a token that can be parsed as a float64 (decimal notation, no complex or scientific notation for v1). |
| [`TypeBool`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/keywords/registry/internal/pattern#TypeBool) | TypeBool accepts "true" or "false" (case-insensitive). |
| [`TypeDuration`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/keywords/registry/internal/pattern#TypeDuration) | TypeDuration accepts tokens parseable by time.ParseDuration (e.g., "30s", "1m30s", "500ms"), or a number and a unit in words (e.g., "30 seconds", "1 minute"). |
| [`TypeStation`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/keywords/registry/internal/pattern#TypeStation) | TypeStation accepts any whitespace-delimited token and signals to the resolver that the captured value is a station handle to be looked up in the runtime state. |
| [`TypeAny`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/keywords/registry/internal/pattern#TypeAny) | TypeAny accepts any whitespace-delimited token, or a JSON array or object that holds spaces (from "\[" or "{" to the matching closing bracket), and stores it as a raw string without coercion. |
| [`Token`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/keywords/registry/internal/pattern#Token) | Token is one segment of a parsed keyword pattern. |
| [`Parse`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/keywords/registry/internal/pattern#Parse) | Parse splits a keyword pattern string into an ordered slice of Token values. |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/octane/pkg/keywords/registry/internal/pattern).
This package is part of [`octane`](../../../../../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._

[Parse]: https://pkg.go.dev/github.com/evcorehq/octane/pkg/keywords/registry/internal/pattern#Parse
[Token]: https://pkg.go.dev/github.com/evcorehq/octane/pkg/keywords/registry/internal/pattern#Token
