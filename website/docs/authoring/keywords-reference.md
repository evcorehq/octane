---
sidebar_position: 2
---

# Keywords Reference

Keywords are the executable vocabulary of stories. Each `Given` / `When` /
`Then` / `And` step is matched to a keyword — a typed Go function that
performs one wire action and asserts the result.

## The keyword model

A keyword is a `Pattern` + `Func` pair registered against a layer and an
OCPP version. Patterns contain typed placeholders written `{name:type}`:

```go
registry.Register(api.Keyword{
    Layer:       api.LayerDomain,
    OCPPVersion: api.OCPP16,
    Pattern: "station {station:string} sends BootNotification " +
        "with reason {reason:string}",
    Func: sendBootNotification,
})
```

### Placeholder types

| Type | Matches | Example value |
|---|---|---|
| `string` | a quoted or bare token | `"CP01"`, `Accepted` |
| `int` | an integer | `1`, `86400` |
| `float` | a decimal | `3.14` |
| `bool` | `true` / `false` | `true` |
| `duration` | a Go duration | `30s`, `5m` |
| `station` | a station handle | `CP01` |
| `any` | an opaque value (primitive layer) | a raw frame |

## Two layers, deterministic resolution

Keywords live in two sub-layers (see [architecture](../concepts/architecture.md)):

- **Domain** — OCPP 1.6 message semantics (the bulk of what you write).
- **Primitive** — raw transport, an escape hatch for behavior the domain
  layer does not cover.

For each step, OCTANE matches **domain keywords first** (scoped to the
story's OCPP version); if none match, it falls back to **primitive**
keywords. A step that matches neither fails at preflight with a diagnostic
that lists the layers searched and the nearest registered patterns by edit
distance.

:::tip Inspect the registry at runtime
`octane keywords list` is the authoritative catalog for *your* build — it
prints `[<layer>] [<ocpp-version>] <pattern>` for every registered keyword.
`octane keywords resolve "<step text>"` shows which pattern a step resolves
to, or the closest suggestion.

In the current pre-alpha build, `octane keywords list` wires in only the
**primitive** layer; the domain catalog below is defined in source
(`pkg/keywords/ocpp16`). Treat `octane keywords list` as the source of
truth for what is actually loaded.
:::

## Domain keywords — lifecycle, boot & status

| Pattern |
|---|
| `the CSMS is reachable` |
| `station {station:string} connects to the CSMS` |
| `the OCPP-J handshake completes within {timeout:duration}` |
| `station {station:string} is in the connected state` |
| `station {station:string} connects to the CSMS with security profile {profile:int}` |
| `station {station:string} tries to connect to the CSMS with security profile {profile:int}` |
| `station {station:string} tries to connect to the CSMS with security profile {profile:int} and no password` |
| `station {station:string} tries to connect to the CSMS with security profile {profile:int} and a wrong password` |
| `station {station:string} tries to connect to the CSMS with security profile {profile:int} and no certificate` |
| `station {station:string} tries to connect to the CSMS with security profile {profile:int} and an unknown certificate` |
| `station {station:string} tries to connect to the CSMS with security profile {profile:int} and an expired certificate` |
| `station {station:string} tries to connect to the CSMS with security profile {profile:int} and the certificate of another station` |
| `the CSMS refuses the connection` |
| `the CSMS presents a valid server certificate` |
| `the CSMS supports cipher suite {suite:string}` |
| `the CSMS supports cipher suite {suite:string} with security profile {profile:int}` |
| `the CSMS refuses TLS versions older than 1.2` |
| `the CSMS refuses TLS versions older than 1.2 with security profile {profile:int}` |
| `station {station:string} is registered to the CSMS` |
| `station {station:string} sends BootNotification with reason {reason:string}` |
| `the CSMS responds with status {status:string} within {timeout:duration}` |
| `station {station:string} is in the registered state` |
| `the response includes a heartbeatInterval between {min:int} and {max:int}` |
| `the response includes a currentTime in ISO-8601 format` |
| `station {station:string} sends StatusNotification for connector {connectorId:int} with status {status:string}` |
| `the CSMS acknowledges the status within {timeout:duration}` |
| `connector {connectorId:int} of station {station:string} is in state {state:string}` |
| `station {station:string} sends Heartbeat` |
| `the CSMS responds to the Heartbeat within {timeout:duration}` |
| `the Heartbeat response includes a currentTime in ISO-8601 format` |
| `the operator has provisioned id token {idTag:string} with status {status:string}` |
| `the operator has registered station {station:string}` |
| `the operator has registered station {station:string} with security profile {profile:int}` |
| `the operator has set the BootNotification answer for station {station:string} to status {status:string} with interval {interval:int}` |
| `the operator asks the CSMS to send {action:string} to station {station:string}` |
| `the operator asks the CSMS to send {action:string} to station {station:string} with fields {fields:string}` |
| `a fleet of {count:int} stations charges at the CSMS` |
| `Disconnect station {station:string}` |

The `the operator ...` keywords stand for operator steps. With
`--control-endpoint` set, they call the control contract (ADR 0021);
without it, they log the step for a person and pass. `with fields` lists
the top-level fields of the request payload as `name=value` pairs,
separated by commas, without spaces; each value is a JSON value, for
example `connectorId={connectorId},idTag="{idTag}"`. Without `with fields`
the payload is an empty object.

`a fleet of {count:int} stations charges at the CSMS` starts 1 to 100 virtual
stations with OCPP 1.6 and waits until each has an accepted transaction (ADR
0032). They charge again and again until the story ends. The step needs
`--fleet-endpoint`; without it the story is skipped. The fleet only puts load on
the CSMS: the story passes or fails on the frames of its own stations.

The `security profile` keywords connect with a profile of the OCPP 1.6
Security Whitepaper (ADR 0027): `0` without security, `1` with HTTP Basic
authentication, `2` with TLS and HTTP Basic authentication, `3` with TLS and
a client certificate (ADR 0028). A story names only the profile. The
endpoints, the CAs, the password and the certificate come from
`--csms-basic-auth-endpoint`, `--csms-tls-endpoint`,
`--csms-client-certificate-endpoint`, `--csms-ca-file`,
`OCTANE_STATION_PASSWORD`, `--station-cert-file` and `--station-key-file`. A
step that misses a setting ends the story as
`skipped`.

A station can also try to connect with an expired certificate, or with the
certificate of another station (ADR 0041). They come from
`--station-expired-cert-file` and `--station-other-cert-file`.

A CSMS presents an RSA and an ECDSA certificate. When it does so at two
addresses, `--csms-tls-ecdsa-endpoint` and
`--csms-client-certificate-ecdsa-endpoint` name the one with the ECDSA
certificate (ADR 0037). The TLS steps then check both addresses, and each cipher
suite at the address of its certificate.

## Domain keywords — authorize, transactions & metering

| Pattern |
|---|
| `station {station:string} sends Authorize with idTag {idTag:string}` |
| `the CSMS responds to Authorize with idTagInfo.status {status:string} within {timeout:duration}` |
| `station {station:string} starts a transaction on connector {connectorId:int} with idTag {idTag:string} and meterStart {meterStart:int}` |
| `the CSMS responds to StartTransaction with idTagInfo.status {status:string} within {timeout:duration}` |
| `the StartTransaction response assigns a positive transactionId` |
| `station {station:string} stops transaction {transactionId:int}` |
| `the CSMS accepts StopTransaction within {timeout:duration}` |
| `station {station:string} sends MeterValues for connector {connectorId:int}` |
| `the CSMS acknowledges MeterValues within {timeout:duration}` |

## Domain keywords — CSMS-initiated commands

| Pattern |
|---|
| `the CSMS sends RemoteStartTransaction with connectorId {connectorId:int} to station {station:string} within {timeout:duration}` |
| `station {station:string} responds to RemoteStartTransaction with status {status:string}` |
| `the CSMS sends RemoteStopTransaction with transactionId {transactionId:int} to station {station:string} within {timeout:duration}` |
| `station {station:string} responds to RemoteStopTransaction with status {status:string}` |
| `the CSMS sends Reset with type {resetType:string} to station {station:string} within {timeout:duration}` |
| `station {station:string} responds to Reset with status {status:string}` |
| `the CSMS sends UnlockConnector with connectorId {connectorId:int} to station {station:string} within {timeout:duration}` |
| `station {station:string} responds to UnlockConnector with status {status:string}` |
| `the CSMS sends ChangeAvailability with connectorId {connectorId:int} to station {station:string} within {timeout:duration}` |
| `station {station:string} responds to ChangeAvailability with status {status:string}` |
| `the CSMS sends GetConfiguration to station {station:string} within {timeout:duration}` |
| `station {station:string} responds to GetConfiguration` |
| `the CSMS sends ChangeConfiguration with key {key:string} to station {station:string} within {timeout:duration}` |
| `station {station:string} responds to ChangeConfiguration with status {status:string}` |
| `the CSMS sends ClearCache to station {station:string} within {timeout:duration}` |
| `station {station:string} responds to ClearCache with status {status:string}` |
| `the CSMS sends ReserveNow with connectorId {connectorId:int} and idTag {idTag:string} to station {station:string} within {timeout:duration}` |
| `station {station:string} responds with ReserveNow.conf status {status:string}` |
| `the CSMS accepts the response without error within {timeout:duration}` |
| `the CSMS sends CancelReservation with reservationId {reservationId:int} to station {station:string} within {timeout:duration}` |
| `station {station:string} responds to CancelReservation with status {status:string}` |

## Domain keywords — security

| Pattern |
|---|
| `the operator asks the CSMS to send InstallCertificate to station {station:string} with certificateType {certificateType:string}` |
| `the CSMS sends InstallCertificate with certificateType {certificateType:string} to station {station:string} within {timeout:duration}` |
| `station {station:string} responds to InstallCertificate with status {status:string}` |
| `the CSMS sends GetInstalledCertificateIds with certificateType {certificateType:string} to station {station:string} within {timeout:duration}` |
| `station {station:string} responds to GetInstalledCertificateIds with the installed certificate hashed with {algorithm:string}` |
| `the operator asks the CSMS to send DeleteCertificate to station {station:string} for the installed certificate hashed with {algorithm:string}` |
| `the CSMS sends DeleteCertificate for the installed certificate hashed with {algorithm:string} to station {station:string} within {timeout:duration}` |
| `station {station:string} responds to DeleteCertificate with status {status:string}` |
| `the CSMS sends ExtendedTriggerMessage with requestedMessage {requestedMessage:string} to station {station:string} within {timeout:duration}` |
| `station {station:string} responds to ExtendedTriggerMessage with status {status:string}` |
| `station {station:string} sends SignCertificate for a new key pair` |
| `the CSMS responds to SignCertificate with status {status:string} within {timeout:duration}` |
| `the CSMS sends CertificateSigned with the signed certificate to station {station:string} within {timeout:duration}` |
| `station {station:string} responds to CertificateSigned with status {status:string}` |
| `station {station:string} switches to the signed certificate` |
| `the operator asks the CSMS to send GetLog to station {station:string} with logType {logType:string} and location {location:string}` |
| `the CSMS sends GetLog with logType {logType:string} and location {location:string} to station {station:string} within {timeout:duration}` |
| `station {station:string} responds to GetLog with status {status:string} and filename {filename:string}` |
| `station {station:string} sends LogStatusNotification with status {status:string}` |
| `the CSMS acknowledges LogStatusNotification within {timeout:duration}` |
| `the operator asks the CSMS to send SignedUpdateFirmware to station {station:string} with location {location:string} and signature {signature:string}` |
| `the CSMS sends SignedUpdateFirmware with location {location:string} and signature {signature:string} to station {station:string} within {timeout:duration}` |
| `station {station:string} responds to SignedUpdateFirmware with status {status:string}` |
| `station {station:string} sends SignedFirmwareStatusNotification with status {status:string}` |
| `the CSMS acknowledges SignedFirmwareStatusNotification within {timeout:duration}` |
| `station {station:string} sends SecurityEventNotification with type {type:string}` |
| `the CSMS acknowledges SecurityEventNotification within {timeout:duration}` |
| `the operator asks the CSMS to give station {station:string} a new password` |
| `the CSMS sends ChangeConfiguration with a new password to station {station:string} within {timeout:duration}` |
| `station {station:string} stores the new password` |

These keywords cover the messages of the OCPP 1.6 Security Whitepaper.
OCTANE holds one test root certificate and sends it where a request needs
a certificate. `the installed certificate` is the last one that the CSMS
installed in the story, or that test certificate. The algorithm is
`SHA256`, `SHA384` or `SHA512`. The status notifications for logs and
firmware repeat the `requestId` of the request that started the work.
`a new password` is a second password that OCTANE derives from
`OCTANE_STATION_PASSWORD`; no log or report shows it.

## Primitive keywords — transport escape hatch

Use these only when the domain layer does not cover what you need. They
operate directly on the WebSocket and OCPP-J frames.

| Pattern |
|---|
| `open a WebSocket to {url:string} as station {station:string}` |
| `open a WebSocket to {url:string} as station {station:string} with subprotocol {subprotocol:string}` |
| `close station {station:string}` |
| `send raw bytes {bytes:string} on station {station:string}` |
| `send raw frame {frame:any} on station {station:string}` |
| `expect any frame on station {station:string} within {timeout:duration}` |
| `expect a frame of type {messageType:int} on station {station:string} within {timeout:duration}` |
| `the connection on station {station:string} is open` |
| `the connection on station {station:string} is closed` |
| `wait {duration:duration}` |

## Next

- **[Keyword catalog](../reference/keyword-catalog.md)** — the same
  vocabulary in a compact, machine-style listing.
- **[Author your first story](./first-story.md)** — see keywords in
  context.
- **[OCPP 1.6 coverage](../reference/ocpp-coverage.md)** — which messages
  have stories today.
