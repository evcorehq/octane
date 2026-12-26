# ADR 0037: A Separate Address for the ECDSA Certificate

- **Status:** Accepted
- **Date:** 2026-12-26
- **Deciders:** Project maintainer, Architect
- **Constitution principles touched:** X (Security) — kept; XI (Conformance
  Is Verified On the Wire) — kept; XII (Scenarios Are Declarative) — kept
- **Amends:** ADR 0027, sections 2 and 7; ADR 0028, section 1

## Context

A CSMS supports four cipher suites (OCPP 1.6 Security Whitepaper, A00.FR.317
and A00.FR.421; OCPP 2.0.1 Part 2, A00.FR.318 and A00.FR.421). Two of them need
an RSA certificate and two an ECDSA certificate, so the CSMS has two server
certificates.

The specification does not say that both certificates are at one address. OCTANE
had one address for each security profile and asked it for all four suites. A
server that holds one certificate for each port then failed, although the CSMS
supports the four suites.

## Decision

### 1. The operator can name a second address

| Setting | Default | Used for |
| --- | --- | --- |
| `--csms-tls-ecdsa-endpoint` | `--csms-tls-endpoint` | profile 2, ECDSA certificate |
| `--csms-client-certificate-ecdsa-endpoint` | `--csms-client-certificate-endpoint`, or `--csms-tls-ecdsa-endpoint` without it | profile 3, ECDSA certificate |

Without these settings nothing changes: one address must serve the four suites.
The stories and the steps stay as they are.

### 2. The second address follows every rule

The second address relaxes no rule. With it, the steps check more:

| Step | Address |
| --- | --- |
| `the CSMS supports cipher suite ...` | the one with the certificate that the suite needs |
| `the CSMS presents a valid server certificate` | both |
| `the CSMS refuses TLS versions older than 1.2` | both |
| `station ... connects to the CSMS with security profile ...` | the first one |

### 3. The station offers the RSA suites

An address with only an RSA certificate may support only the two suites with an
RSA key exchange. `crypto/tls` does not offer them by default, so a station of
OCTANE could not connect there. The station now offers them too, as A00.FR.318
of the whitepaper allows. It still offers the suites with forward secrecy, and
still checks the certificate of the CSMS.

## Consequences

- A CSMS passes these stories with one address or with two. It never passes
  with fewer than four suites.
- The cache key holds both addresses, so a cached result counts only for the
  addresses that it was made with.

## Alternatives

- **Ask for one address.** This is stricter than the specification.
- **Try the second address when the first one fails.** A report would then not
  say which address was tested.
