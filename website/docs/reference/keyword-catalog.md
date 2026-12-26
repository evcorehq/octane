---
sidebar_position: 4
---

# Keyword Catalog

A compact, machine-style listing of every registered keyword pattern,
grouped by layer. For the conceptual model (placeholder types, resolution
order, how steps match) see the
[keywords reference](../authoring/keywords-reference.md).

:::tip Your build is the source of truth
`octane keywords list` prints the keywords actually compiled into your
binary, in the form `[<layer>] [<ocpp-version>] <pattern>`. In the current
pre-alpha build that command wires in only the **primitive** layer; the
**domain** patterns below are defined in `pkg/keywords/ocpp16` and are
listed here for authoring reference.
:::

## Primitive layer

Transport-level steps. Use them only when no domain keyword covers the
behavior you need.

```text
[primitive] open a WebSocket to {url:string} as station {station:string}
[primitive] open a WebSocket to {url:string} as station {station:string} with subprotocol {subprotocol:string}
[primitive] close station {station:string}
[primitive] send raw bytes {bytes:string} on station {station:string}
[primitive] send raw frame {frame:any} on station {station:string}
[primitive] expect any frame on station {station:string} within {timeout:duration}
[primitive] expect a frame of type {messageType:int} on station {station:string} within {timeout:duration}
[primitive] the connection on station {station:string} is open
[primitive] the connection on station {station:string} is closed
[primitive] wait {duration:duration}
```

## Domain layer — lifecycle, boot & status

```text
[domain] the CSMS is reachable
[domain] station {station:string} connects to the CSMS
[domain] the OCPP-J handshake completes within {timeout:duration}
[domain] station {station:string} is in the connected state
[domain] station {station:string} connects to the CSMS with security profile {profile:int}
[domain] station {station:string} tries to connect to the CSMS with security profile {profile:int}
[domain] station {station:string} tries to connect to the CSMS with security profile {profile:int} and no password
[domain] station {station:string} tries to connect to the CSMS with security profile {profile:int} and a wrong password
[domain] station {station:string} tries to connect to the CSMS with security profile {profile:int} and no certificate
[domain] station {station:string} tries to connect to the CSMS with security profile {profile:int} and an unknown certificate
[domain] station {station:string} tries to connect to the CSMS with security profile {profile:int} and an expired certificate
[domain] station {station:string} tries to connect to the CSMS with security profile {profile:int} and the certificate of another station
[domain] station {station:string} tries to connect to the CSMS with security profile {profile:int} and a wrong username
[domain] the CSMS refuses the connection
[domain] the CSMS presents a valid server certificate
[domain] the CSMS supports cipher suite {suite:string}
[domain] the CSMS supports cipher suite {suite:string} with security profile {profile:int}
[domain] the CSMS refuses TLS versions older than 1.2
[domain] the CSMS refuses TLS versions older than 1.2 with security profile {profile:int}
[domain] station {station:string} is registered to the CSMS
[domain] station {station:string} sends BootNotification with reason {reason:string}
[domain] the CSMS responds with status {status:string} within {timeout:duration}
[domain] station {station:string} is in the registered state
[domain] the response includes a heartbeatInterval between {min:int} and {max:int}
[domain] the response includes a currentTime in ISO-8601 format
[domain] station {station:string} sends StatusNotification for connector {connectorId:int} with status {status:string}
[domain] the CSMS acknowledges the status within {timeout:duration}
[domain] connector {connectorId:int} of station {station:string} is in state {state:string}
[domain] station {station:string} sends Heartbeat
[domain] the CSMS responds to the Heartbeat within {timeout:duration}
[domain] the Heartbeat response includes a currentTime in ISO-8601 format
[domain] the operator has provisioned id token {idTag:string} with status {status:string}
[domain] the operator has registered station {station:string}
[domain] the operator has registered station {station:string} with security profile {profile:int}
[domain] the operator has set the BootNotification answer for station {station:string} to status {status:string} with interval {interval:int}
[domain] the operator asks the CSMS to send {action:string} to station {station:string}
[domain] the operator asks the CSMS to send {action:string} to station {station:string} with fields {fields:string}
[domain] Disconnect station {station:string}
[domain] a fleet of {count:int} stations charges at the CSMS
```

## Domain layer — authorize, transactions & metering

```text
[domain] station {station:string} sends Authorize with idTag {idTag:string}
[domain] the CSMS responds to Authorize with idTagInfo.status {status:string} within {timeout:duration}
[domain] station {station:string} starts a transaction on connector {connectorId:int} with idTag {idTag:string} and meterStart {meterStart:int}
[domain] the CSMS responds to StartTransaction with idTagInfo.status {status:string} within {timeout:duration}
[domain] the StartTransaction response assigns a positive transactionId
[domain] station {station:string} stops transaction {transactionId:int}
[domain] the CSMS accepts StopTransaction within {timeout:duration}
[domain] station {station:string} sends MeterValues for connector {connectorId:int}
[domain] the CSMS acknowledges MeterValues within {timeout:duration}
```

## Domain layer — CSMS-initiated commands

```text
[domain] the CSMS sends RemoteStartTransaction with connectorId {connectorId:int} to station {station:string} within {timeout:duration}
[domain] station {station:string} responds to RemoteStartTransaction with status {status:string}
[domain] the CSMS sends RemoteStopTransaction with transactionId {transactionId:int} to station {station:string} within {timeout:duration}
[domain] station {station:string} responds to RemoteStopTransaction with status {status:string}
[domain] the CSMS sends Reset with type {resetType:string} to station {station:string} within {timeout:duration}
[domain] station {station:string} responds to Reset with status {status:string}
[domain] the CSMS sends UnlockConnector with connectorId {connectorId:int} to station {station:string} within {timeout:duration}
[domain] station {station:string} responds to UnlockConnector with status {status:string}
[domain] the CSMS sends ChangeAvailability with connectorId {connectorId:int} to station {station:string} within {timeout:duration}
[domain] station {station:string} responds to ChangeAvailability with status {status:string}
[domain] the CSMS sends GetConfiguration to station {station:string} within {timeout:duration}
[domain] station {station:string} responds to GetConfiguration
[domain] the CSMS sends ChangeConfiguration with key {key:string} to station {station:string} within {timeout:duration}
[domain] station {station:string} responds to ChangeConfiguration with status {status:string}
[domain] the CSMS sends ClearCache to station {station:string} within {timeout:duration}
[domain] station {station:string} responds to ClearCache with status {status:string}
[domain] the CSMS sends ReserveNow with connectorId {connectorId:int} and idTag {idTag:string} to station {station:string} within {timeout:duration}
[domain] station {station:string} responds with ReserveNow.conf status {status:string}
[domain] the CSMS accepts the response without error within {timeout:duration}
[domain] the CSMS sends CancelReservation with reservationId {reservationId:int} to station {station:string} within {timeout:duration}
[domain] station {station:string} responds to CancelReservation with status {status:string}
```

## Domain layer — security

```text
[domain] the operator asks the CSMS to send InstallCertificate to station {station:string} with certificateType {certificateType:string}
[domain] the CSMS sends InstallCertificate with certificateType {certificateType:string} to station {station:string} within {timeout:duration}
[domain] station {station:string} responds to InstallCertificate with status {status:string}
[domain] the CSMS sends GetInstalledCertificateIds with certificateType {certificateType:string} to station {station:string} within {timeout:duration}
[domain] station {station:string} responds to GetInstalledCertificateIds with the installed certificate hashed with {algorithm:string}
[domain] the operator asks the CSMS to send DeleteCertificate to station {station:string} for the installed certificate hashed with {algorithm:string}
[domain] the CSMS sends DeleteCertificate for the installed certificate hashed with {algorithm:string} to station {station:string} within {timeout:duration}
[domain] station {station:string} responds to DeleteCertificate with status {status:string}
[domain] the CSMS sends ExtendedTriggerMessage with requestedMessage {requestedMessage:string} to station {station:string} within {timeout:duration}
[domain] station {station:string} responds to ExtendedTriggerMessage with status {status:string}
[domain] station {station:string} sends SignCertificate for a new key pair
[domain] the CSMS responds to SignCertificate with status {status:string} within {timeout:duration}
[domain] the CSMS sends CertificateSigned with the signed certificate to station {station:string} within {timeout:duration}
[domain] station {station:string} responds to CertificateSigned with status {status:string}
[domain] station {station:string} switches to the signed certificate
[domain] the operator asks the CSMS to send GetLog to station {station:string} with logType {logType:string} and location {location:string}
[domain] the CSMS sends GetLog with logType {logType:string} and location {location:string} to station {station:string} within {timeout:duration}
[domain] station {station:string} responds to GetLog with status {status:string} and filename {filename:string}
[domain] station {station:string} sends LogStatusNotification with status {status:string}
[domain] the CSMS acknowledges LogStatusNotification within {timeout:duration}
[domain] the operator asks the CSMS to send SignedUpdateFirmware to station {station:string} with location {location:string} and signature {signature:string}
[domain] the CSMS sends SignedUpdateFirmware with location {location:string} and signature {signature:string} to station {station:string} within {timeout:duration}
[domain] station {station:string} responds to SignedUpdateFirmware with status {status:string}
[domain] station {station:string} sends SignedFirmwareStatusNotification with status {status:string}
[domain] the CSMS acknowledges SignedFirmwareStatusNotification within {timeout:duration}
[domain] station {station:string} sends SecurityEventNotification with type {type:string}
[domain] the CSMS acknowledges SecurityEventNotification within {timeout:duration}
[domain] the operator asks the CSMS to give station {station:string} a new password
[domain] the CSMS sends ChangeConfiguration with a new password to station {station:string} within {timeout:duration}
[domain] station {station:string} stores the new password
```

## Domain layer — OCPP 2.0.1

The steps above that connect a station, refuse a connection or register a
station are also there for OCPP 2.0.1. The others write the message and its
payload as the specification does:

```text
[domain] station {station:string} sends {action:string} {payload:any}
[domain] the CSMS answers {payload:any} within {timeout:duration}
[domain] the CSMS answers with error {code:string} within {timeout:duration}
[domain] the operator asks the CSMS to send {action:string} {payload:any} to station {station:string}
[domain] the CSMS sends {action:string} {payload:any} to station {station:string} within {timeout:duration}
[domain] station {station:string} answers {action:string} {payload:any}
```

The payload can be left out in each step.

The steps of ADR 0031 and ADR 0040 are there for OCPP 2.0.1 too:

```text
[domain] station {station:string} answers {action:string} with error {code:string}
[domain] station {station:string} is ready to answer {action:string} {payload:any}
[domain] the CSMS sends nothing to station {station:string} for {duration:duration}
[domain] station {station:string} uploads a file to {location:string} and gets HTTP status {status:string}
[domain] station {station:string} uploads a file to {location:string} without credentials and gets HTTP status {status:string}
[domain] a driver of station {station:string} opens {location:string} and gets HTTP status {status:string}
[domain] the run has the value {name:string}
[domain] the CSMS has asked the OCSP responder of {location:string} about {certificates:string}
```

### Commands that no step expects

A CSMS may send a command at any moment. While a step waits for one command, the
station answers each other one, and the step waits on (ADR 0036). This holds for
OCPP 1.6 too. The answer refuses the command or has nothing to tell, for example:

| Command | Answer |
| --- | --- |
| `GetConfiguration` (1.6) | the keys of the request in `unknownKey` |
| `SetVariables` | `Rejected` for each variable |
| `GetVariables` | `UnknownVariable` for each variable |
| `GetBaseReport` | `{"status": "Rejected"}` |
| `GetChargingProfiles` | `{"status": "NoProfiles"}` |

`station ... is ready to answer ...` gives another answer.

The story still fails when the expected command does not come in time, when its
payload is wrong, or when any command breaks its message definition. For
`the CSMS sends nothing ...`, only `CostUpdated`, `GetBaseReport`,
`GetChargingProfiles` and `GetDisplayMessages` do not count.

## Domain layer — OCPP 2.1

OCPP 2.1 has the steps of OCPP 2.0.1, and these:

```text
[domain] the operator has provisioned id token {idTag:string} of type {type:string} with status {status:string} and account {account:any}
[domain] the operator limits the transaction of station {station:string} to {payload:any}
[domain] the operator turns charging profiles on for station {station:string}
[domain] the operator turns charging profiles off for station {station:string}
[domain] a driver pays at the payment terminal for station {station:string} with {payload:any}
[domain] a driver scans the QR code of station {station:string} with {payload:any}
```

## Next

- **[Keywords reference](../authoring/keywords-reference.md)** — types and
  resolution.
- **[OCPP 1.6 coverage](./ocpp-coverage.md)** — which messages these
  keywords exercise.
