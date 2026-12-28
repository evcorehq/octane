# requirement

```go
import "github.com/evcorehq/octane/pkg/internal/requirement"
```

Only packages below `github.com/evcorehq/octane/pkg` can import this package.

Package requirement knows which requirements each OCPP version has, so that a
story cannot name one that does not exist (ADR 0042).

The files in known have one reference on each line. They come from the Markdown
version of the specifications: <https://github.com/aasanchez/ocpp.md>.

## Reference

| Name | What it is |
| --- | --- |
| [`Known`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/internal/requirement#Known) | Known reports whether the specification of version has reference: the id of a requirement such as "M01.FR.07", the id of a use case such as "C16", or a section such as "Part 4 section 4.2.2". |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/octane/pkg/internal/requirement).
This package is part of [`octane`](../../../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._
