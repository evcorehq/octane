# ADR 0041: Invalid Station Certificates From the Operator

- **Status:** Accepted
- **Date:** 2026-12-26
- **Deciders:** Project maintainer, Architect
- **Constitution principles touched:** X (Secrets) — kept; XI (Conformance Is
  Verified On the Wire) — kept; XII (Scenarios Are Declarative) — kept
- **Amends:** ADR 0028, sections 1 and 3

## Context

TC_A_08_CSMS of OCPP 2.0.1 and 2.1 names three kinds of invalid client
certificate: an unknown one, an expired one, and one whose commonName is not the
serial number of the station. OCTANE could make only the first kind. A CSMS that
never looks at the validity period or at the commonName passed.

OCTANE has no key of the CA that the CSMS trusts, so it cannot make the other
two. A certificate that OCTANE signs itself is an unknown one, whatever its
dates and its name say.

## Decision

### 1. The operator gives the two certificates

| Setting | Certificate |
| --- | --- |
| `--station-expired-cert-file` | the subject of the station, with a validity period that has ended |
| `--station-other-cert-file` | valid now, with the commonName of another station |

The CA of the station certificate signs both. Both are for the key in
`--station-key-file`, so the operator handles one private key.

### 2. OCTANE checks what it can

A wrong file must not make a CSMS pass or fail. The run stops with a
configuration error when a certificate does not belong to the key, or when the
other certificate has the commonName of the station. The step fails when the
expired certificate is still valid.

OCTANE cannot see which CA the CSMS trusts. The operator answers for that.

### 3. The steps and the story

```text
station {station} tries to connect to the CSMS with security profile {profile} and an expired certificate
station {station} tries to connect to the CSMS with security profile {profile} and the certificate of another station
```

`the CSMS refuses the connection` keeps its rule. The new story
`chargingstation_clientcertificate_invalid` uses both steps. TC_A_08 needs it
together with `chargingstation_clientcertificate_refused`. Without the two
certificates the new story is skipped, so the case is not proven.

## Consequences

- A CSMS that ignores the validity period or the commonName fails.
- An operator who wants the full proof makes two more certificates.

## Alternatives

- **One story for all three kinds.** Without the new certificates it would be
  skipped, and the proof of the unknown certificate would be lost.
- **OCTANE signs with the key of the CA.** The key of a CA is a secret that a test
  tool should not get.
