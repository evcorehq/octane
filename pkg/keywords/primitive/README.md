# primitive

```go
import "github.com/evcorehq/octane/pkg/keywords/primitive"
```

Package primitive registers the transport-level primitive keywords for OCTANE's
story DSL.

Primitive keywords are OCPP-version-agnostic. They speak only OCPP-J framing and
know nothing about OCPP message semantics. They are the escape hatch for story
authors whose CSMS uses extension messages without a matching domain keyword,
and the building block that domain keyword authors delegate to.

All keywords in this package are registered at [api.LayerPrimitive] with a zero
[api.OCPPVersion]. Call [Register] before running any story that uses them.

The package reference also explains:

- [Connection primitives](https://pkg.go.dev/github.com/evcorehq/octane/pkg/keywords/primitive#hdr-Connection_primitives)
- [Send primitives](https://pkg.go.dev/github.com/evcorehq/octane/pkg/keywords/primitive#hdr-Send_primitives)
- [Expect primitives](https://pkg.go.dev/github.com/evcorehq/octane/pkg/keywords/primitive#hdr-Expect_primitives)
- [Wait primitive](https://pkg.go.dev/github.com/evcorehq/octane/pkg/keywords/primitive#hdr-Wait_primitive)
- [Determinism](https://pkg.go.dev/github.com/evcorehq/octane/pkg/keywords/primitive#hdr-Determinism)

## Example

Find the keyword of a step. The step works for every OCPP version.

A program calls Register once when it starts. Here TestMain has done so.

```go
match, err := registry.Resolve(
    `wait 2s`,
    api.OCPP16,
)
if err != nil {
    fmt.Println(err)

    return
}

fmt.Println(match.Keyword.Pattern)
fmt.Println(match.Args.Duration("duration"))
```

Output:

```text
wait {duration:duration}
2s
```

## Reference

| Name | What it is |
| --- | --- |
| [`Register`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/keywords/primitive#Register) | Register adds every primitive keyword to the global registry. |
| [`TimeoutError`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/keywords/primitive#TimeoutError) | TimeoutError is returned by the expect keywords when no matching frame arrives within the specified timeout. |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/octane/pkg/keywords/primitive).
This package is part of [`octane`](../../../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._

[Register]: https://pkg.go.dev/github.com/evcorehq/octane/pkg/keywords/primitive#Register
[api.LayerPrimitive]: https://pkg.go.dev/github.com/evcorehq/octane/pkg/keywords/api#LayerPrimitive
[api.OCPPVersion]: https://pkg.go.dev/github.com/evcorehq/octane/pkg/keywords/api#OCPPVersion
