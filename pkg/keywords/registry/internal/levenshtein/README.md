# levenshtein

```go
import "github.com/evcorehq/octane/pkg/keywords/registry/internal/levenshtein"
```

Only packages below `github.com/evcorehq/octane/pkg/keywords/registry` can import this package.

Package levenshtein provides the edit distance used by the keyword registry to
produce "did you mean?" suggestions when a step text does not match any
registered pattern.

It is case-insensitive: inputs are lower-cased before comparison so that
"BootNotification" and "bootnotification" have a distance of zero.

## Reference

| Name | What it is |
| --- | --- |
| [`Distance`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/keywords/registry/internal/levenshtein#Distance) | Distance returns the Levenshtein edit distance between strings src and tgt. |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/octane/pkg/keywords/registry/internal/levenshtein).
This package is part of [`octane`](../../../../../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._
