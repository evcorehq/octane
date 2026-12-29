# ocpp201

```go
import "github.com/evcorehq/octane/pkg/keywords/ocpp201"
```

Package ocpp201 registers the OCPP 2.0.1 domain-layer keywords for OCTANE
conformance stories (ADR 0029).

Package ocpp2 has the keywords. This package gives them the 64 messages of OCPP
2.0.1: ocpp201j reads and writes them, and checks each Payload against the
message of ocpp201messages (ADR 0020).

## Example

Find the keyword of a step of an OCPP 2.0.1 story.

A program calls Register once when it starts. Here TestMain has done so.

```go
match, err := registry.Resolve(
    `station "CP01" sends Heartbeat`,
    api.OCPP201,
)
if err != nil {
    fmt.Println(err)

    return
}

fmt.Println(match.Keyword.Pattern)
fmt.Println(match.Args.String("station"))
```

Output:

```text
station {station:string} sends {action:string}
CP01
```

## Reference

| Name | What it is |
| --- | --- |
| [`Register`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/keywords/ocpp201#Register) | Register adds every OCPP 2.0.1 keyword to the global registry. |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/octane/pkg/keywords/ocpp201).
This package is part of [`octane`](../../../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._
