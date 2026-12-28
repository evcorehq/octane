# trend

```go
import "github.com/evcorehq/octane/cmd/octane/internal/trend"
```

Only packages below `github.com/evcorehq/octane/cmd/octane` can import this package.

Package trend shows how the results of a CSMS change from run to run (ADR 0039).

[Calculate] puts the runs in order and gives the points of each OCPP version.
The text of a trend has one bar for each run. [Legend] explains the signs of a
bar, and [Paint] colors them for a terminal.

## Reference

| Name | What it is |
| --- | --- |
| [`Paint`](https://pkg.go.dev/github.com/evcorehq/octane/cmd/octane/internal/trend#Paint) | Paint gives every row of equal signs in text to ink, which adds the color. |
| [`Counts`](https://pkg.go.dev/github.com/evcorehq/octane/cmd/octane/internal/trend#Counts) | Counts says how many stories have each result. |
| [`Point`](https://pkg.go.dev/github.com/evcorehq/octane/cmd/octane/internal/trend#Point) | Point is what was known about the CSMS after one run. |
| [`Run`](https://pkg.go.dev/github.com/evcorehq/octane/cmd/octane/internal/trend#Run) | Run is one run of the stories. |
| [`Version`](https://pkg.go.dev/github.com/evcorehq/octane/cmd/octane/internal/trend#Version) | Version is the trend for one OCPP version. |
| [`Calculate`](https://pkg.go.dev/github.com/evcorehq/octane/cmd/octane/internal/trend#Calculate) | Calculate returns the trend for each OCPP version. |
| [`Passed`](https://pkg.go.dev/github.com/evcorehq/octane/cmd/octane/internal/trend#Passed) | The signs of the parts of a bar. |
| [`Failed`](https://pkg.go.dev/github.com/evcorehq/octane/cmd/octane/internal/trend#Failed) | The signs of the parts of a bar. |
| [`Skipped`](https://pkg.go.dev/github.com/evcorehq/octane/cmd/octane/internal/trend#Skipped) | The signs of the parts of a bar. |
| [`CannotRun`](https://pkg.go.dev/github.com/evcorehq/octane/cmd/octane/internal/trend#CannotRun) | The signs of the parts of a bar. |
| [`NotRun`](https://pkg.go.dev/github.com/evcorehq/octane/cmd/octane/internal/trend#NotRun) | The signs of the parts of a bar. |
| [`Legend`](https://pkg.go.dev/github.com/evcorehq/octane/cmd/octane/internal/trend#Legend) | Legend says what the signs stand for. |
| [`ErrNoRun`](https://pkg.go.dev/github.com/evcorehq/octane/cmd/octane/internal/trend#ErrNoRun) | ErrNoRun is returned when there is no run to show. |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/octane/cmd/octane/internal/trend).
This package is part of [`octane`](../../../../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._

[Calculate]: https://pkg.go.dev/github.com/evcorehq/octane/cmd/octane/internal/trend#Calculate
[Legend]: https://pkg.go.dev/github.com/evcorehq/octane/cmd/octane/internal/trend#Legend
[Paint]: https://pkg.go.dev/github.com/evcorehq/octane/cmd/octane/internal/trend#Paint
