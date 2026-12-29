# registry

```go
import "github.com/evcorehq/octane/pkg/keywords/registry"
```

Package registry provides the global keyword registry for OCTANE's story DSL.

Each keyword package has a Register function, which adds its keywords with
[Register]. The registry is protected by a [sync.RWMutex], so several goroutines
may call [Register] and [All] at the same time.

Registration panics immediately on a collision: if two keywords share the same
(Layer, OCPPVersion, Pattern) triple, the second [Register] call panics with a
message that names both the new and existing registrant by their call sites
(file and line number).

[All] returns a fresh, stably-sorted copy of every registered keyword in (Layer
ascending, OCPPVersion ascending, Pattern lexicographic) order, satisfying
constitution principle IV (determinism).

## Example

Find a keyword by the text of a step. When no keyword fits, the error names the
closest one.

A program registers its keywords once, when it starts. Here TestMain has
registered "station {station:string} takes a break".

```go
match, err := registry.Resolve(
    `station "CP01" takes a break`, api.OCPP16,
)
if err != nil {
    fmt.Println(err)

    return
}

fmt.Println(match.Args.String("station"))

_, err = registry.Resolve(`station "CP01" takes a brake`, api.OCPP16)

var noMatch *registry.NoMatchError
if errors.As(err, &noMatch) {
    fmt.Println("did you mean:", noMatch.Closest)
}
```

Output:

```text
CP01
did you mean: station {station:string} takes a break
```

## Reference

| Name | What it is |
| --- | --- |
| [`All`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/keywords/registry#All) | All returns a fresh slice containing every registered keyword, sorted stably by (Layer ascending, OCPPVersion ascending, Pattern lexicographic). |
| [`Register`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/keywords/registry#Register) | Register adds keyword to the global keyword registry. |
| [`Match`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/keywords/registry#Match) | Match is the successful result of a Resolve call. |
| [`Resolve`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/keywords/registry#Resolve) | Resolve matches step against every registered keyword that is eligible for the given ocppVersion and returns the first match in resolution order. |
| [`NoMatchError`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/keywords/registry#NoMatchError) | NoMatchError is returned by the resolver when no registered keyword pattern matches the given step text. |
| [`TypeMismatchError`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/keywords/registry#TypeMismatchError) | TypeMismatchError is returned by the resolver when a placeholder capture in a matched pattern cannot be coerced to the type declared in the {name:type} placeholder. |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/octane/pkg/keywords/registry).
This package is part of [`octane`](../../../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._

[All]: https://pkg.go.dev/github.com/evcorehq/octane/pkg/keywords/registry#All
[Register]: https://pkg.go.dev/github.com/evcorehq/octane/pkg/keywords/registry#Register
[sync.RWMutex]: https://pkg.go.dev/sync#RWMutex
