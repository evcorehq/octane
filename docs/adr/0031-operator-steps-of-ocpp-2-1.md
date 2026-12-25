# ADR 0031: Operator Steps and Run Values for OCPP 2.1

- **Status:** Accepted
- **Date:** 2026-12-25
- **Deciders:** Project maintainer, Architect
- **Constitution principles touched:** IV (Determinism) — kept; X (Secrets) —
  kept; XI (Conformance Is Verified On the Wire) — kept; XII (Scenarios Are
  Declarative) — kept
- **Amends:** ADR 0021, section 3 (the control contract); ADR 0029 and ADR 0030
  (the steps and the values of OCPP 2.x)

## Context

In some use cases of OCPP 2.1 the CSMS acts for a reason that no OCPP message
shows. A driver has a prepaid card with a balance (C17), pays at a terminal that
is not part of a station (C24) or scans a QR code (C25). The operator limits a
transaction (E16), or gives an EV no charging profile (K18, K19). The control
contract of ADR 0021 cannot ask for these actions.

Other stories need values from outside OCTANE. The CSMS checks a contract
certificate with an OCSP responder (C07), so the hash data must belong to a
certificate that the responder knows. A station uploads its log to a server
(N01), so the location must be a real one.

Some checks have no step: that the CSMS stays silent, that a station refuses a
CALL with a CALLERROR, and that a list has no more elements than the story says.

## Decision

### 1. The control contract gets four operations

| Operation | Request | Body | Success |
|---|---|---|---|
| Limit the transaction | `PUT /v1/stations/{stationId}/transaction-limit` | a TransactionLimitType: `{"maxCost": 5}` | `204` |
| Turn charging profiles on or off | `PUT /v1/stations/{stationId}/charging-profiles` | `{"provide": false}` | `204` |
| Pay at a payment terminal | `POST /v1/stations/{stationId}/payments` | `{"evseId": 1, "cardLast4Digits": "1234", "limit": {"maxCost": 50}}` | `202` |
| Scan the QR code of an EVSE | `POST /v1/stations/{stationId}/qr-code-scans` | `{"evseId": 1, "maxEnergy": 20000, "maxCost": 20, "maxTime": 3600, "fault": "wrong-totp"}` | `202` |

The adapter makes the URL of a QR code as C25 describes it, and does what the
web page behind it does. `fault` is `wrong-totp` for a wrong one-time password,
or `no-station` for a code without the id of the station. It is left out for a
good code. The limits can be left out.

An adapter whose CSMS cannot do an operation answers `501`, and the story is
skipped (ADR 0026).

### 2. An id token can have an account

The body of `PUT /v1/id-tokens/{idTag}` gets the optional member `account`, a
JSON object with what the CSMS knows about the driver:

| Member | Value |
|---|---|
| `balance` | The money on a prepaid card, a number |
| `tariff` | A TariffType without `validFrom` |
| `energyTransfer` | The EnergyTransferModeEnumType values that the driver may use |

### 3. The steps

Only OCPP 2.1 has these steps:

```text
the operator has provisioned id token {idTag} of type {type} with status {status} and account {account}
the operator limits the transaction of station {station} to {payload}
the operator turns charging profiles on for station {station}
the operator turns charging profiles off for station {station}
a driver pays at the payment terminal for station {station} with {payload}
a driver scans the QR code of station {station} with {payload}
```

Both versions of OCPP 2.x have these steps:

```text
the CSMS sends nothing to station {station} for {duration}
station {station} answers {action} with error {code}
station {station} uploads a file to {location} and gets HTTP status {status}
station {station} uploads a file to {location} without credentials and gets HTTP status {status}
a driver of station {station} opens {location} and gets HTTP status {status}
the run has the value {name}
```

The station uploads with HTTP POST and uses the userinfo of the location for
HTTP Basic authentication. The status `2xx` stands for each success. The HTTP
client trusts the certificate authorities that the stations trust (ADR 0027). It
never turns off the TLS verification.

### 4. The operator gives a run its values

`octane run --values-file <file>` reads one JSON object: a value for each name.
The step `the run has the value "contract-hash-data"` gives the story the value
under the name `"<contract-hash-data>"`. A value can be a string, a number, an
object or a list. When the run has no such value, the story is skipped, as in
ADR 0026.

The values are in the report, in the messages on the wire. So the file is for
test values only. It is no place for a secret.

### 5. A list in an expected payload can have an end

An expected list may be shorter than the one on the wire (ADR 0029). When its
last element is `"<none>"`, the list on the wire has no other elements.

## Consequences

### Positive

- Stories can prove the use cases of payment, contract certificates and
  bidirectional power transfer on the wire.
- Each new operation is optional: an adapter without it answers `501`, and only
  the stories that need it are skipped.

### Negative

- An adapter must know how its CSMS keeps the account of a driver.
- A story with run values needs programs next to the CSMS, such as an OCSP
  responder. A run without them skips it.

## Alternatives considered

- **OCTANE runs the OCSP responder and the upload server.** Rejected: the CSMS
  must reach them, and the CSMS must trust the root of the certificates. The rig
  knows the network and the settings of the CSMS, OCTANE does not.
- **Parameters of ADR 0006 for the values.** Rejected: a parameter is text in a
  step, and a value is JSON of any size.
- **One general operation with free text.** Rejected: an adapter could not
  refuse what it does not know.

## References

- OCPP 2.1 Part 2, use cases C07, C17, C21, C24, C25, E16, K18, K19 and N01
- ADR 0021, ADR 0026, ADR 0027, ADR 0029, ADR 0030
