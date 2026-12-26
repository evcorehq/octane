# ADR 0028: Stations Connect With a Client Certificate

- **Status:** Accepted
- **Date:** 2026-12-25
- **Deciders:** Project maintainer, Architect
- **Constitution principles touched:** X (Security) — kept; XI
  (Conformance Is Verified On the Wire) — kept; XII (Scenarios Are
  Declarative) — kept
- **Amends:** ADR 0027, sections 1, 2, 6 and 7; ADR 0021, section 5 (the
  "Register a station" operation)

## Context

ADR 0027 covers security profiles 0 to 2 of the OCPP 1.6 Security
Whitepaper, and ends a story about profile 3 as `skipped`. In profile 3
the station proves its identity with a TLS client certificate (section
2.5). The CSMS must check three things:

- a CA that it trusts signed the certificate (A00.FR.403);
- the organizationName is the owner of the station (A00.FR.404);
- the commonName is the serial number of the station (A00.FR.405).

So OCTANE needs a certificate that the CSMS under test trusts, and the
CSMS must know the serial number and the owner of the station.

## Decision

### 1. The operator gives the certificate

| Setting | Source | Used for |
| --- | --- | --- |
| Endpoint for profile 3 | `--csms-client-certificate-endpoint`; default: `--csms-tls-endpoint` | a CSMS may serve each profile on its own port; ADR 0037 adds an address for the ECDSA certificate |
| Station certificate | `--station-cert-file`, a PEM file | the TLS client certificate |
| Its private key | `--station-key-file`, a PEM file | the TLS handshake |

The certificate needs a commonName and an organizationName. Without them
the run stops with a configuration error, because no CSMS could check the
certificate. A step that needs a setting that is not there ends the story
as `skipped`, as in ADR 0027.

All the stations of a run share the certificate, as they share the
password. Every story about profile 3 uses one station.

### 2. The control contract names the station

The body of `PUT /v1/stations/{stationId}` gets two optional fields for
profile 3:

| Field | Value |
| --- | --- |
| `serialNumber` | the commonName of the station certificate |
| `organizationName` | its first organizationName |

OCTANE reads both from the certificate, so the operator configures them
once.

### 3. The checks

- The TLS checks of ADR 0027 can name the profile: `... with security
  profile 3`. Then the station sends its certificate in the handshake.
- The station always sends its certificate, also when the CSMS does not
  list the CA of it. The CSMS decides, not the station.
- A station can try to connect with no certificate, or with an unknown one:
  the subject of the station, signed by its own key. ADR 0041 adds an expired
  one and one of another station. The CSMS refuses it
  with an HTTP status from 400 to 499, with a TLS alert, or when it closes
  the connection without an answer: the whitepaper
  asks only that it ends the connection (A00.FR.407). For a station with a wrong
  password a TLS alert is no refusal: the CSMS gets the password later.

### 4. A station gets a new certificate

The CSMS can ask a station to renew its certificate (use case A02). Then
the station:

- generates an ECDSA P-256 key pair and sends a Certificate Signing
  Request with the commonName and the organizationName of the certificate
  that the operator gave;
- checks the certificate that the CSMS sends: PEM form, its own public
  key, its own subject, and a validity period that includes the time of
  the step (A02.FR.06);
- uses the new certificate from the step that switches to it until the end
  of the story. The next story uses the certificate of the operator again.

The key pair comes from `crypto/rand`, not from the seeded source of ADR
0018: a key that others can compute is not a private key. So the request
and the certificate in a trace differ from run to run. The result of a
story does not depend on them. The private key is never in a frame, so no
report, trace or cache holds it (A02.FR.05).

OCTANE does not check who signed the new certificate. The next connection
shows that the CSMS trusts it.

## Consequences

### Positive

- Stories can check security profile 3 against any CSMS.
- The private key stays in its file: no report, trace or cache holds it.

### Negative

- The operator must make a certificate that the CSMS trusts before the
  run.

## Alternatives considered

- **OCTANE signs the certificate with a CA key that the operator gives.**
  Rejected: a CA key is a bigger secret than the key of one test station,
  and many CSMS operators cannot give it.
- **The serial number as a flag of its own.** Rejected: it could differ
  from the certificate, and the certificate already holds it.

## References

- OCPP 1.6 Security Whitepaper, section 2.5
- ADR 0021 (control contract), ADR 0026 (a step that cannot run skips the
  story), ADR 0027 (security profiles)
