# control

```go
import "github.com/evcorehq/octane/pkg/control"
```

Package control is the client for OCTANE's control contract (ADR 0021).

The control contract is a small HTTP and JSON API that a control adapter serves
next to the CSMS under test. A story step that stands for an operator action
calls it: register a station, set the BootNotification answer, provision an id
token, or ask the CSMS to send a command. The story then checks the OCPP wire as
before. A control call only sets up the test; the verdict always comes from the
wire.

The contract is the same for every CSMS. An adapter implements it with the
public APIs of one CSMS. OCTANE ships no adapter.

Every operation of contract version 1 lives under the base URL, at a path that
starts with /v1:

```text
PUT  /v1/stations/{stationId}                    register a station
PUT  /v1/stations/{stationId}/boot-notification  set the BootNotification answer
PUT  /v1/id-tokens/{idTag}                       provision an id token
POST /v1/stations/{stationId}/commands/{action}  ask the CSMS to send a command
PUT  /v1/stations/{stationId}/transaction-limit  limit the transaction (OCPP 2.1)
PUT  /v1/stations/{stationId}/charging-profiles  turn charging profiles on or off (OCPP 2.1)
POST /v1/stations/{stationId}/payments           pay at a payment terminal (OCPP 2.1)
POST /v1/stations/{stationId}/qr-code-scans      scan the QR code of a station (OCPP 2.1)
```

The query of a command has the OCPP version, because the body is the payload:
?ocppVersion=2.0.1.

The client passes OCPP values (statuses, action names, payloads) as the caller
gives them. It builds no OCPP message. The adapter rejects a value the
specification does not allow with an [\*Error] whose Code is "invalid_request".

## Example

This example asks the CSMS, through a control adapter, to send
RemoteStartTransaction to station CP01. A story then checks the CALL on the
wire.

```go
adapter := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
    fmt.Println(r.Method, r.URL)
    w.WriteHeader(http.StatusAccepted)
}))
defer adapter.Close()

client, err := control.New(adapter.URL, "", nil)
if err != nil {
    fmt.Println(err)

    return
}

err = client.SendCommand(context.Background(), "CP01", api.Command{
    OCPPVersion: "1.6",
    Action:      "RemoteStartTransaction",
    Payload:     json.RawMessage(`{"connectorId":1,"idTag":"ABC"}`),
})
fmt.Println(err)
```

Output:

```text
POST /v1/stations/CP01/commands/RemoteStartTransaction?ocppVersion=1.6
<nil>
```

## Reference

| Name | What it is |
| --- | --- |
| [`NoRedirect`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/control#NoRedirect) | NoRedirect is the redirect policy of a client for an adapter: it follows none. |
| [`Client`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/control#Client) | Client calls a control adapter. |
| [`New`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/control#New) | New returns a client for the adapter at baseURL. |
| [`Error`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/control#Error) | Error is the error a control call returns when the adapter answers with a status other than the one the contract defines for success. |
| [`OpRegisterStation`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/control#OpRegisterStation) | Contract operation names, used in Error.Operation and in logs. |
| [`OpSetBootNotificationResponse`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/control#OpSetBootNotificationResponse) | Contract operation names, used in Error.Operation and in logs. |
| [`OpProvisionIDToken`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/control#OpProvisionIDToken) | Contract operation names, used in Error.Operation and in logs. |
| [`OpSendCommand`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/control#OpSendCommand) | Contract operation names, used in Error.Operation and in logs. |
| [`OpLimitTransaction`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/control#OpLimitTransaction) | Contract operation names, used in Error.Operation and in logs. |
| [`OpProvideChargingProfiles`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/control#OpProvideChargingProfiles) | Contract operation names, used in Error.Operation and in logs. |
| [`OpPay`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/control#OpPay) | Contract operation names, used in Error.Operation and in logs. |
| [`OpScanQRCode`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/control#OpScanQRCode) | Contract operation names, used in Error.Operation and in logs. |
| [`Timeout`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/control#Timeout) | Timeout is the longest time one control call may take. |
| [`ErrInvalidEndpoint`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/control#ErrInvalidEndpoint) | ErrInvalidEndpoint is returned by New when the base URL is not an absolute http or https URL. |
| [`ErrInvalidArgument`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/control#ErrInvalidArgument) | ErrInvalidArgument is returned when an argument is empty or a command payload is not a JSON object. |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/octane/pkg/control).
This package is part of [`octane`](../../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._

[\*Error]: https://pkg.go.dev/github.com/evcorehq/octane/pkg/control#Error
