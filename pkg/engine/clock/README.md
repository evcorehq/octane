# clock

```go
import "github.com/evcorehq/octane/pkg/engine/clock"
```

Package clock defines the Clock interface and its implementations.

Code that depends on the passage of time must consume a Clock injected via
function parameter. Direct calls to time.Now() are forbidden inside
pkg/keywords/, pkg/runner/, and pkg/engine/ (the linter enforces this via
forbidigo). Use clock.Real() in production wiring and clock.Deterministic(seed)
in tests.

## Example

In a test, the time moves only when the test says so.

```go
clk := clock.Deterministic(
    time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC),
)
alarm := clk.After(time.Hour)

clk.Advance(time.Hour)
fmt.Println((<-alarm).Format(time.RFC3339))
fmt.Println(clk.Now().Format(time.RFC3339))
```

Output:

```text
2026-01-01T01:00:00Z
2026-01-01T01:00:00Z
```

## Reference

| Name | What it is |
| --- | --- |
| [`Clock`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/engine/clock#Clock) | Clock abstracts wall-clock access so that code depending on time can be tested deterministically. |
| [`DeterministicClock`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/engine/clock#DeterministicClock) | DeterministicClock is a Clock whose current time advances only when Advance is called explicitly. |
| [`Deterministic`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/engine/clock#Deterministic) | Deterministic returns a Clock frozen at seed. |
| [`RealClock`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/engine/clock#RealClock) | RealClock delegates all operations to the standard library system clock. |
| [`Real`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/engine/clock#Real) | Real returns a \*RealClock backed by the system wall clock. |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/octane/pkg/engine/clock).
This package is part of [`octane`](../../../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._
