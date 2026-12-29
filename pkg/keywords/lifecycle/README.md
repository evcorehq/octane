# lifecycle

```go
import "github.com/evcorehq/octane/pkg/keywords/lifecycle"
```

Package lifecycle provides the domain-layer keywords that OCPP 1.6, 2.0.1 and
2.1 share: the WebSocket connection between a simulated charging station and the
CSMS under test, its security, and the steps of the CSMS operator.

These keywords implement the step patterns used in helper stories that establish
a known connection state before conformance test scenarios run:

- station {station:string} connects to the CSMS
- the OCPP-J handshake completes within {timeout:duration}
- station {station:string} is in the connected state

Three more keywords check the subprotocol negotiation of the opening handshake
(OCPP-J 1.6 sections 3.1.2 and 3.2):

- station {station:string} offers subprotocols {subprotocols:string} to the CSMS
- the CSMS accepts none of the offered subprotocols
- the CSMS selects subprotocol {subprotocol:string}

These keywords connect with a security profile of the OCPP 1.6 Security
Whitepaper, section 2, and check what the CSMS refuses and what it offers over
TLS (ADR 0027). They take the endpoints, the CAs and the password from
[api.State.Security]:

- station {station:string} connects to the CSMS with security profile
  {profile:int}
- station {station:string} tries to connect to the CSMS with security profile
  {profile:int}
- station {station:string} tries to connect to the CSMS with security profile
  {profile:int} and no password
- station {station:string} tries to connect to the CSMS with security profile
  {profile:int} and a wrong password
- the CSMS refuses the connection
- the CSMS presents a valid server certificate
- the CSMS supports cipher suite {suite:string}
- the CSMS refuses TLS versions older than 1.2

Other keywords take the part of the CSMS operator through the control endpoint
(ADR 0021), run a fleet of stations, check a precondition of a story, and renew
a password or a certificate.

The CSMS WebSocket URL is sourced from [api.State.CSMSBaseURL]; run with
--csms-endpoint, or with a connection profile, to configure it. Per-station URLs
are constructed as baseURL + "/" + stationHandle.

Register this package's keywords by calling [Register] before running any
stories that use lifecycle steps.

## Example

Find the keyword of a step.

A program calls Register once when it starts. Here TestMain has done so.

```go
match, err := registry.Resolve(
    `station "CP01" connects to the CSMS`,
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
station {station:string} connects to the CSMS
CP01
```

## Reference

| Name | What it is |
| --- | --- |
| [`Answered`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/keywords/lifecycle#Answered) | Answered notes that a step made station answer a command of the CSMS, for PauseAfterAnswer. |
| [`AskCommand`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/keywords/lifecycle#AskCommand) | AskCommand asks the CSMS to send command, through the control contract (ADR 0021), or logs what a person must do. |
| [`CheckCurrentTime`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/keywords/lifecycle#CheckCurrentTime) | CheckCurrentTime checks that got, which the CSMS gave as its current time, is near the time of the clock of the story. |
| [`KeepSignedCertificate`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/keywords/lifecycle#KeepSignedCertificate) | KeepSignedCertificate checks chain, the certificates in PEM form that the CSMS sent, as a station does (A02.FR.06): the public key of the last NewSigningRequest, the subject of the station and the validity period. |
| [`NewSigningRequest`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/keywords/lifecycle#NewSigningRequest) | NewSigningRequest generates an ECDSA key pair for the station and returns a Certificate Signing Request in PEM form. |
| [`OperatorStep`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/keywords/lifecycle#OperatorStep) | OperatorStep does an operator step: it runs call through the control contract when one is configured, and otherwise logs what a person must do. |
| [`ParseCertificates`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/keywords/lifecycle#ParseCertificates) | ParseCertificates reads one or more X.509 certificates in PEM form. |
| [`PauseAfterAnswer`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/keywords/lifecycle#PauseAfterAnswer) | PauseAfterAnswer waits until the last answer of station is answerPause old, before the operator asks for a command or the station sends a message. |
| [`Register`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/keywords/lifecycle#Register) | Register adds every lifecycle keyword to the global registry. |
| [`SetStationCertificate`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/keywords/lifecycle#SetStationCertificate) | SetStationCertificate makes the station use certificate for its next connections in this story. |
| [`SetStationPassword`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/keywords/lifecycle#SetStationPassword) | SetStationPassword makes the station use password for its next connections in this story: for OCPP 1.6 in the hexadecimal form of the configuration key AuthorizationKey, for OCPP 2.0.1 the password itself. |
| [`StationID`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/keywords/lifecycle#StationID) | StationID returns the identity with which the station connects to the CSMS and which the control contract names. |
| [`TestCertificate`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/keywords/lifecycle#TestCertificate) | TestCertificate returns the self-signed root certificate, in PEM form, that the operator steps ask the CSMS to send. |
| [`CallReader`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/keywords/lifecycle#CallReader) | CallReader answers the CALLs of the CSMS that no step expects. |
| [`Command`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/keywords/lifecycle#Command) | Command is a command that an operator asks the CSMS to send to a station. |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/octane/pkg/keywords/lifecycle).
This package is part of [`octane`](../../../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._

[Register]: https://pkg.go.dev/github.com/evcorehq/octane/pkg/keywords/lifecycle#Register
[api.State.CSMSBaseURL]: https://pkg.go.dev/github.com/evcorehq/octane/pkg/keywords/api#State.CSMSBaseURL
[api.State.Security]: https://pkg.go.dev/github.com/evcorehq/octane/pkg/keywords/api#State.Security
