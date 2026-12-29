# ocpp2

```go
import "github.com/evcorehq/octane/pkg/keywords/ocpp2"
```

Package ocpp2 provides the domain-layer keywords of OCPP 2.0.1 and OCPP 2.1 for
OCTANE conformance stories (ADR 0029, ADR 0030, ADR 0031, ADR 0040).

The keywords do not name the messages one by one: a story writes the Payload as
the specification does, in JSON.

```text
station "CP01" sends Heartbeat
station "CP01" sends BootNotification {"reason": "PowerUp", "chargingStation": {...}}
the CSMS answers {"status": "Accepted"} within 30 seconds
the CSMS answers with error "SecurityError" within 30 seconds

the operator asks the CSMS to send Reset {"type": "OnIdle"} to station "CP01"
the CSMS sends Reset {"type": "OnIdle"} to station "CP01" within 30 seconds
station "CP01" answers Reset {"status": "Accepted"}
station "CP01" stores the new password
station "CP01" answers Reset with error "NotSupported"
the CSMS sends nothing to station "CP01" for 5 seconds
station "CP01" stays online for 5 seconds
```

Some steps are about HTTP, one gives the story a value of the run, and one
checks what the CSMS asked an OCSP responder (ADR 0040):

```text
station "CP01" uploads a file to "<location>" and gets HTTP status "2xx"
a driver of station "CP01" opens "<receipt>" and gets HTTP status "200"
the run has the value "contract-hash-data"
the CSMS has asked the OCSP responder of "<ocsp-requests-location>" about "<contract-hash-data>"
```

Only OCPP 2.1 has these steps, for what happens outside OCPP:

```text
the operator limits the transaction of station "CP01" to {"maxCost": 5}
the operator turns charging profiles off for station "CP01"
a driver pays at the payment terminal for station "CP01" with {"evseId": 1}
a driver scans the QR code of station "CP01" with {"evseId": 1}
```

The packages ocpp201 and ocpp21 register them, each with the [Protocol] of its
version. Package lifecycle has the steps that every OCPP version shares.

A message without a response, such as NotifyPeriodicEventStream of OCPP 2.1,
goes in a SEND. The CSMS does not answer it.

The package reference also explains:

- [Checks](https://pkg.go.dev/github.com/evcorehq/octane/pkg/keywords/ocpp2#hdr-Checks)
- [Values](https://pkg.go.dev/github.com/evcorehq/octane/pkg/keywords/ocpp2#hdr-Values)

## Reference

| Name | What it is |
| --- | --- |
| [`Register`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/keywords/ocpp2#Register) | Register adds the keywords of the version of protocol to the global registry. |
| [`Check`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/keywords/ocpp2#Check) | Check reads a Payload as one message of the specification, and writes it again. |
| [`Frame`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/keywords/ocpp2#Frame) | Frame is one OCPP-J message, in any OCPP version. |
| [`FrameType`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/keywords/ocpp2#FrameType) | FrameType is a message type of OCPP-J. |
| [`Call`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/keywords/ocpp2#Call) | The message types (OCPP 2.1 Part 4, section 4.1.3). |
| [`CallResult`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/keywords/ocpp2#CallResult) | The message types (OCPP 2.1 Part 4, section 4.1.3). |
| [`CallError`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/keywords/ocpp2#CallError) | The message types (OCPP 2.1 Part 4, section 4.1.3). |
| [`CallResultError`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/keywords/ocpp2#CallResultError) | The message types (OCPP 2.1 Part 4, section 4.1.3). |
| [`Send`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/keywords/ocpp2#Send) | The message types (OCPP 2.1 Part 4, section 4.1.3). |
| [`Message`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/keywords/ocpp2#Message) | Message holds the checks of the two messages of one Action. |
| [`Protocol`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/keywords/ocpp2#Protocol) | Protocol is what the keywords need of one OCPP version. |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/octane/pkg/keywords/ocpp2).
This package is part of [`octane`](../../../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._

[Protocol]: https://pkg.go.dev/github.com/evcorehq/octane/pkg/keywords/ocpp2#Protocol
