# rand

```go
import "github.com/evcorehq/octane/pkg/engine/rand"
```

Package rand defines the Rand interface and its implementations.

Code that depends on randomness must consume a Rand injected via function
parameter. Direct calls to crypto/rand or math/rand are forbidden inside
pkg/keywords/, pkg/runner/, and pkg/engine/ (the linter enforces this via
forbidigo). Use rand.Deterministic(seed), so that a run gives the same numbers
each time.

## Example

The same seed gives the same numbers in each run.

```go
const seed = 42

first, second := rand.Deterministic(seed), rand.Deterministic(seed)
fmt.Println(first.Int63() == second.Int63())
fmt.Println(first.Float64() == second.Float64())
```

Output:

```text
true
true
```

## Reference

| Name | What it is |
| --- | --- |
| [`DeterministicRand`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/engine/rand#DeterministicRand) | DeterministicRand wraps math/rand/v2 with a fixed PCG seed so that the same seed always produces the same sequence across platforms and Go versions (within the same Go major version). |
| [`Deterministic`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/engine/rand#Deterministic) | Deterministic returns a \*DeterministicRand that produces a fixed, reproducible sequence for the given seed. |
| [`Rand`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/engine/rand#Rand) | Rand abstracts random-number generation so that code depending on randomness (e.g. |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/octane/pkg/engine/rand).
This package is part of [`octane`](../../../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._
