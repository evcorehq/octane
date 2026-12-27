# ADR 0044: The Name of the CSMS Can Stand in the commonName

- **Status:** Accepted
- **Date:** 2026-12-27
- **Deciders:** Project maintainer, Architect
- **Constitution principles touched:** V (Stdlib-Heavy) — kept: only
  `crypto/tls` and `crypto/x509`; X (Security) — kept: each connection still
  verifies the certificate; XI (Conformance Is Verified On the Wire) — kept
- **Amends:** ADR 0027, section 7 (the check of the server certificate)

## Context

A station checks the name of the CSMS in the certificate. OCPP 2.0.1 Part 2 says
where the name stands:

- "The Charging Station SHALL verify that the commonName matches the CSMS's FQDN"
  (A00.FR.309, and A00.FR.412 for profile 3).
- A subjectAltName of type dnsName "SHOULD NOT be used in Charging Station and CSMS
  certificates", except for a CSMS with multiple network paths (note at
  A00.FR.511). The OCPP 1.6 Security Whitepaper has the same note.

Go reads only the subjectAltName. It refuses a certificate without one, whatever
its commonName is. So OCTANE failed a CSMS whose certificate does what OCPP asks
for, and passed one whose certificate has what OCPP advises against.

## Decision

### 1. Without a subjectAltName, the commonName counts

`transport.Dial` and `transport.ProbeTLS` verify the certificate in this order:

1. When the certificate has the extension subjectAltName, with names of any type,
   the rules of Go apply unchanged, and the commonName does not count.
2. Otherwise the commonName must be the host of the endpoint. Letter case does not
   matter. A wildcard in the commonName matches nothing.
3. In both cases a CA that the station trusts must have signed the chain, each
   certificate must be valid now, and the certificate must be for servers.

Go has no setting for point 2. The code sets `InsecureSkipVerify`, which turns off
the check of Go, and does the whole check in `VerifyConnection`. Go calls that
function in each handshake, and an error ends the handshake before the station
sends anything. Tests prove that a wrong name, an unknown CA, an incomplete chain,
an expired certificate and a certificate for clients still fail.

No option turns the check off.

### 2. A CSMS with more than one address

The step `the CSMS presents a valid server certificate` wants the host of the
endpoint in the commonName (A00.FR.510). It also accepts another commonName when the
subjectAltName holds both that name and the host. A wildcard does not count, neither
as the commonName nor in the subjectAltName. Such a certificate is the
exception in the note at A00.FR.511.

### 3. The CAs of the run count on every connection

`--csms-ca-file` applies to each TLS connection to the CSMS, also to a `wss`
address in `--csms-endpoint` and to `octane adapter check`. Before, only security
profiles 2 and 3 used it.

The content of the file is part of the cache key (ADR 0016), because another CA can
change the result.

## Consequences

### Positive

- A CSMS with a certificate as OCPP describes it can pass the security stories.

### Negative

- OCTANE has its own code for a security check. It is short, and it calls
  `x509.Certificate.Verify` for all but the commonName.
- A name constraint in a CA certificate does not apply to a commonName, because
  `crypto/x509` applies it only to a subjectAltName.

## Alternatives considered

- **Refuse such a certificate and document it.** Rejected: OCTANE would fail a CSMS
  that follows OCPP.
- **Always compare the commonName, also when there is a subjectAltName.** Rejected
  for the connection: RFC 2818 says that the subjectAltName wins. The step for the
  certificate checks the commonName.
