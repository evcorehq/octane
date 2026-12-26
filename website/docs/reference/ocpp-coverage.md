---
sidebar_position: 5
---

# OCPP Coverage

OCTANE targets **OCPP 1.6J**, **OCPP 2.0.1** and **OCPP 2.1**. This page is the honest
inventory of which message types have conformance stories today. "Stories"
counts the `.story` files exercising each message type.

## OCPP 1.6: covered message types

| OCPP message | Direction | Stories | Notes |
|---|---|---|---|
| BootNotification | CS → CSMS | 34 | Accepted; after resets and reconnects |
| StatusNotification | CS → CSMS | 35 | All states that a story needs |
| Heartbeat | CS → CSMS | 18 | Boot sequence; after idle |
| Authorize | CS → CSMS | 15 | Accepted; Invalid; Expired; Blocked |
| StartTransaction | CS → CSMS | 15 | Online and offline |
| StopTransaction | CS → CSMS | 20 | Local; Remote; EVDisconnected; PowerLoss |
| MeterValues | CS → CSMS | 3 | Periodic sampling |
| DataTransfer | CS → CSMS | 1 | Unknown vendor |
| DiagnosticsStatusNotification | CS → CSMS | 3 | Uploading; Uploaded; UploadFailed |
| FirmwareStatusNotification | CS → CSMS | 1 | Triggered |
| RemoteStartTransaction | CSMS → CS | 6 | Accepted; Rejected; timeout |
| RemoteStopTransaction | CSMS → CS | 2 | Accepted; Rejected |
| Reset | CSMS → CS | 3 | Soft; Hard |
| UnlockConnector | CSMS → CS | 4 | Unlocked; UnlockFailed; NotSupported; unknown connector |
| ChangeAvailability | CSMS → CS | 3 | Operative; Inoperative |
| GetConfiguration | CSMS → CS | 2 | All keys; one key |
| ChangeConfiguration | CSMS → CS | 5 | Accepted; Rejected; NotSupported; password; security profile |
| ClearCache | CSMS → CS | 1 | Accepted |
| ReserveNow | CSMS → CS | 10 | All answers; connector 0; parent idTag |
| CancelReservation | CSMS → CS | 2 | Accepted; Rejected |
| GetLocalListVersion | CSMS → CS | 2 | Empty; not supported |
| SendLocalList | CSMS → CS | 4 | Full; Differential |
| GetDiagnostics | CSMS → CS | 2 | Uploaded; failed |
| SetChargingProfile | CSMS → CS | 3 | TxDefaultProfile; TxProfile |
| ClearChargingProfile | CSMS → CS | 1 | Accepted |
| GetCompositeSchedule | CSMS → CS | 1 | Accepted |
| TriggerMessage | CSMS → CS | 2 | Accepted; Rejected |
| InstallCertificate | CSMS → CS | 4 | Security Whitepaper: Accepted; Rejected |
| GetInstalledCertificateIds | CSMS → CS | 3 | Security Whitepaper |
| DeleteCertificate | CSMS → CS | 1 | Security Whitepaper: SHA256; SHA384; SHA512 |
| GetLog | CSMS → CS | 1 | Security Whitepaper: security log |
| LogStatusNotification | CS → CSMS | 1 | Security Whitepaper |
| SignedUpdateFirmware | CSMS → CS | 2 | Security Whitepaper: installed; invalid signature |
| SignedFirmwareStatusNotification | CS → CSMS | 2 | Security Whitepaper |
| ExtendedTriggerMessage | CSMS → CS | 2 | Security Whitepaper: certificate renewal |
| SignCertificate | CS → CSMS | 2 | Security Whitepaper: Accepted |
| CertificateSigned | CSMS → CS | 2 | Security Whitepaper: Accepted; Rejected |
| SecurityEventNotification | CS → CSMS | 4 | Security Whitepaper |

That is **38 message types** across **82 `.story` files** under
`scenarios/v16/` (conformance stories plus the lifecycle helpers they
depend on).

*Direction:* CS → CSMS means the charging station initiates and the CSMS
responds; CSMS → CS means the CSMS initiates a command and OCTANE (as the
station) responds, then asserts the CSMS handled the response correctly.

## OCPP 1.6: not yet covered

Keywords and stories for these OCPP 1.6 message types have not been written
yet:

- UpdateFirmware

## OCPP 2.0.1

The stories in `scenarios/v201/` cover the certification profiles Core, Advanced
Security and Smart Charging. A step can name any of the 64 messages of OCPP
2.0.1, so a new story needs no new keyword.

## OCPP 2.1

Most stories in `scenarios/v201/` declare both versions and run once in each.
The stories in `scenarios/v21/` are for OCPP 2.1 only. They cover tariffs and
cost, prepaid cards, payment terminals and QR codes, limits of a transaction,
periodic event streams, battery swap, the smart charging that is new in OCPP
2.1, ISO 15118, bidirectional power transfer and the control of distributed
energy resources. A step can name any of the 91 messages of OCPP 2.1.

:::note A growing inventory
Coverage expands as keywords and stories are added. The authoritative,
up-to-date list for your checkout is the set of `.story` files under
`scenarios/` plus `octane keywords list`.
:::

## How coverage maps to keywords

Each message type above is exercised by one or more keywords in the
[keyword catalog](./keyword-catalog.md) — typically a `When …` keyword that
sends or receives the message and a `Then …` keyword that asserts the
response status or field. Stories assemble these into spec-traceable
scenarios via [`Spec-Ref`](./story-grammar.md).

## Next

- **[Keyword catalog](./keyword-catalog.md)** — the patterns behind the
  coverage.
- **[Wire conformance](../concepts/wire-conformance.md)** — what "covered"
  means and does not mean.
