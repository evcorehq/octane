# ocpp16

```go
import "github.com/evcorehq/octane/pkg/keywords/ocpp16"
```

Package ocpp16 provides OCPP 1.6J domain-layer keywords for OCTANE conformance
stories. It covers the message exchanges defined in OCPP-J 1.6:
BootNotification, StatusNotification, Heartbeat, Authorize, StartTransaction,
ReserveNow, CancelReservation, the messages of the Smart Charging profile, and
the messages of the OCPP 1.6 Security Whitepaper for certificates, logs, signed
firmware and security events.

Keywords are registered via [Register], which must be called exactly once at
program startup — typically from cmd/octane Execute() alongside
primitive.Register() and lifecycle.Register().

Messages go through the three EVCore modules (ADR 0020, ADR 0025): a keyword
builds a message with an ocpp16messages constructor, writes its Payload with
ocpp16j.EncodePayload and its frame with ocpp16j.NewCall or
ocpp16j.NewCallResult, and sends the JSON text with [api.Station.SendText]. It
reads a frame with [api.Station.ExpectText], parses it with ocpp16j.Parse and
reads its Payload with ocpp16j.DecodePayload, which checks it against the
message definition. A Payload that breaks the schema fails the step. The helpers
are in message.go. A CSMS CALL that arrives while a keyword waits for the answer
to the station's own CALL is kept for the next keyword that expects a CSMS CALL
(OCPP-J 1.6 section 4.1.1).

The package reference also explains:

- [Stash contract](https://pkg.go.dev/github.com/evcorehq/octane/pkg/keywords/ocpp16#hdr-Stash_contract)

## Example

Find the keyword of a step of an OCPP 1.6 story.

A program calls Register once when it starts. Here TestMain has done so.

```go
match, err := registry.Resolve(
    `station "CP01" sends Heartbeat`,
    api.OCPP16,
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
station {station:string} sends Heartbeat
CP01
```

## Reference

| Name | What it is |
| --- | --- |
| [`Register`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/keywords/ocpp16#Register) | Register adds every OCPP 1.6 domain keyword to the global registry. |
| [`OtherValueError`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/keywords/ocpp16#OtherValueError) | OtherValueError is returned when the CSMS set the wanted configuration key only to another value. |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/octane/pkg/keywords/ocpp16).
This package is part of [`octane`](../../../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._

[Register]: https://pkg.go.dev/github.com/evcorehq/octane/pkg/keywords/ocpp16#Register
[api.Station.ExpectText]: https://pkg.go.dev/github.com/evcorehq/octane/pkg/keywords/api#Station.ExpectText
[api.Station.SendText]: https://pkg.go.dev/github.com/evcorehq/octane/pkg/keywords/api#Station.SendText
