# ocpp21

```go
import "github.com/evcorehq/octane/pkg/keywords/ocpp21"
```

Package ocpp21 registers the OCPP 2.1 domain-layer keywords for OCTANE
conformance stories (ADR 0030).

Package ocpp2 has the keywords. This package gives them the 91 messages of OCPP
2.1: ocpp21j reads and writes them, and checks each Payload against the message
of ocpp21messages (ADR 0020).

## Example

Find the keyword of a step of an OCPP 2.1 story.

A program calls Register once when it starts. Here TestMain has done so.

```go
match, err := registry.Resolve(
    `station "CP01" sends Heartbeat`,
    api.OCPP21,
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
| [`Register`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/keywords/ocpp21#Register) | Register adds every OCPP 2.1 keyword to the global registry. |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/octane/pkg/keywords/ocpp21).
This package is part of [`octane`](../../../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._
