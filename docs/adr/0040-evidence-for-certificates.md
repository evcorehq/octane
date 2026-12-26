# ADR 0040: Evidence for the Certificate Stories

- **Status:** Accepted
- **Date:** 2026-12-26
- **Deciders:** Project maintainer, Architect
- **Constitution principles touched:** IV (Determinism) — kept; X (Secrets) —
  kept; XI (Conformance Is Verified On the Wire) — kept; XII (Scenarios Are
  Declarative) — kept
- **Amends:** ADR 0029, section 3 (the values of a payload); ADR 0030; ADR 0031,
  section 3 (the steps)

## Context

Some stories of OCPP 2.1 let a CSMS pass that does not follow the specification:

- C07 says that the CSMS verifies a contract certificate with OCSP data
  (C07.FR.05). The stories saw the answer `Accepted`, but not whether the CSMS
  asked. A CSMS that accepts every certificate passed.
- M06 says that `ocspResult` is an OCSPResponse of RFC 6960 in DER and base64
  (M06.FR.08 and M06.FR.09). The story took any text.
- M01 and M02 forward the request of an EV and its response in EXI. The station
  sent four bytes that are no message, and took any text as the response. A CSMS
  that passes the request to a real contract certificate pool could not pass.
- C18 lets the CSMS validate a VAT number. The story used a number that does not
  exist, so a CSMS that asks the tax office could not pass.

## Decision

### 1. The station sends real requests of an EV

Three values stand for recorded messages in EXI and base64, only in a payload
that the station sends:

| Value | Message |
| --- | --- |
| `"<iso15118-2-installation-request>"` | CertificateInstallationReq, ISO 15118-2 |
| `"<iso15118-2-update-request>"` | CertificateUpdateReq, ISO 15118-2 |
| `"<iso15118-20-installation-request>"` | CertificateInstallationReq, ISO 15118-20 |

Each is valid for its XML schema. They are the same in each run.

### 2. An expected payload can ask for a form

| Value | The field holds |
| --- | --- |
| `"<exi-message>"` | base64 of an EXI message: its first byte is the header `0x80` |
| `"<ocsp-response:name>"` | base64 of a successful OCSPResponse in DER, about a certificate in the hash data that the story keeps under `name` |

OCTANE does not read the body of the EXI message. A station does not read it
either: it gives the message to the EV.

### 3. A step checks that the CSMS asked

```text
the CSMS has asked the OCSP responder of {location} about {certificates}
```

`{location}` has the requests that the OCSP responder got, as a JSON list of
objects with a `serialNumber` in hexadecimal form. `{certificates}` is an
OCSPRequestDataType or a list of them. The step passes when the list has each
serial number.

C07.FR.05 allows cached OCSP data, so the request can be from an earlier story
of the run. The certificates must therefore be new in each run. The program
`lab` of [octane-adapters](https://github.com/evcorehq/octane-adapters) makes
them at each start, and gives the location in the value
`ocsp-requests-location`.

### 4. The operator gives the VAT number

The value `vat-number` is a VAT number that the CSMS must accept. The rejected
number stays in the story, because it has no valid form.

### 5. Missing values skip the story

The rule of ADR 0031 stays: a story whose value is missing is skipped. It never
passes with less proof.

### 6. OCTANE uses `golang.org/x/crypto/ocsp`

The standard library cannot read an OCSP response. The Go team maintains this
package. No other package of the module is used.

## Consequences

- A CSMS that passed these stories without the checks now fails them. This is
  the purpose.
- The two C07 stories need an OCSP responder that lists its requests. The VAT
  story needs a value. Without them they are skipped, where they ran before.

## Alternatives

- **OCTANE runs the OCSP responder.** ADR 0031 rejected this: the CSMS must
  reach the responder, and OCTANE only connects outward.
- **Count the requests before and after the step.** A CSMS may cache, so a story
  could fail although the CSMS follows the specification.
- **Decode the EXI messages.** This needs the schemas of ISO, which are not free,
  and proves nothing about the CSMS, which only forwards the message.
