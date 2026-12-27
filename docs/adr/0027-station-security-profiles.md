# ADR 0027: Stations Connect With an OCPP 1.6 Security Profile

- **Status:** Accepted
- **Date:** 2026-12-25
- **Amended:** 2026-12-25 — by ADR 0028: security profile 3
- **Amended:** 2026-12-27 — the option `--insecure-skip-verify` is gone. OCTANE
  verifies the certificate of the CSMS on every TLS connection, and trusts the
  CAs of `--csms-ca-file` on each of them. ADR 0044 says how it checks the name
- **Deciders:** Project maintainer, Architect
- **Constitution principles touched:** IV (Determinism) — kept; X
  (Security) — kept; XI (Conformance Is Verified On the Wire) — kept;
  XII (Scenarios Are Declarative) — kept
- **Amends:** ADR 0021, section 5 (the "Register a station" operation);
  ADR 0007, the `api.State` and `api.Controller` interfaces

## Context

The OCPP 1.6 Security Whitepaper defines three security profiles
(section 2):

| Profile | Transport | Who proves its identity, and how |
| --- | --- | --- |
| 1 | WebSocket without TLS | station: HTTP Basic authentication |
| 2 | WebSocket over TLS | CSMS: server certificate; station: HTTP Basic authentication |
| 3 | WebSocket over TLS | CSMS: server certificate; station: client certificate |

OCTANE could only open a connection without security. A story could not
send a password, could not trust the CA of a test CSMS, and could not
tell a refused upgrade from a network error. So no story could check the
security profiles.

## Decision

### 1. Scope: profiles 0, 1 and 2

OCTANE connects without security (profile 0) and with profiles 1 and 2.
A step that asks for profile 3 ends the story as `skipped` (ADR 0026)
until OCTANE supports client certificates.

### 2. Where the settings come from

A story names a security profile, never an address, a password or a
certificate (principle XII). The operator gives these:

| Setting | Source | Used for |
| --- | --- | --- |
| Endpoint for profile 1 | `--csms-basic-auth-endpoint`; default: `--csms-endpoint` | a CSMS may serve each profile on its own port |
| Endpoint for profile 2 | `--csms-tls-endpoint`, a `wss` URL | |
| CA certificates | `--csms-ca-file`, a PEM file; default: the CAs of the system | the server certificate of the CSMS |
| Station password | environment variable `OCTANE_STATION_PASSWORD` | HTTP Basic authentication |

The password has the form of the configuration key `AuthorizationKey`:
the hexadecimal form of 16 to 20 bytes. The user name is the station
identity.

A step that needs a setting that is not there ends the story as
`skipped` with a finding that names the missing setting. The CSMS has
shown nothing on the wire, so `failed` would be wrong (ADR 0026).

No option turns off the check of the server certificate. A story about
profile 2 that ignores it checks nothing.

### 3. The new password is derived, not configured

A story that changes the password needs a second one. OCTANE derives it
from the first: 20 hexadecimal digits of its SHA-256 hash, so that a
CSMS that stores passwords as text can take it. The same password always
gives the same new password (principle IV), and the operator configures
one secret, not two.

### 4. Passwords never reach an artefact

The change of a password travels in a ChangeConfiguration CALL, so the
wire trace would hold it. The runner replaces both passwords with `***`
in the wire trace and in every finding, whatever their letter case,
before a report or the cache can hold them (principle X).

### 5. `api.State` gets `Security`

`State.Security()` returns the settings of point 2 as an `api.Security`
value. Without security settings it is the zero value.

### 6. The control contract can name the profile

The body of `PUT /v1/stations/{stationId}` gets one optional field:

| Field | Value |
| --- | --- |
| `securityProfile` | the security profile the station must use: 0, 1, 2 or 3 |

- Without the field, the station uses profile 0: no security. OCTANE
  leaves the field out for profile 0, so version 1 of the contract
  stays compatible.
- With profile 1 or 2, `basicAuthPassword` holds the password in the
  hexadecimal form of point 2.
- The operation stays idempotent: it sets the profile and the password
  of a station that the CSMS knows already.
- As before, an adapter answers `501 not_supported` for a value it
  cannot apply.

`Controller.RegisterStation` takes an `api.StationRegistration` in
place of the OCPP version.

### 7. The checks

New lifecycle keywords connect with a profile, try to connect with a
missing or wrong password, and check the outcome. A connection counts as
refused only when the CSMS answers the upgrade request with an HTTP
status from 400 to 499. A network error or a `5xx` answer is not a
refusal, because the CSMS decided nothing.

The TLS checks follow the whitepaper: the certificate (section 2.6), and
the four cipher suites and the TLS version (section 2.4). Each check opens its own TLS connection, sends no OCPP
message, and verifies the server certificate. To check that the CSMS
refuses old TLS versions, one of these connections offers only TLS 1.0
and 1.1. It never carries data.

## Consequences

### Positive

- Stories can check security profiles 1 and 2 against any CSMS.
- Stories stay the same for every CSMS: only settings differ.
- Reports can be published: they hold no password.

### Negative

- `Controller.RegisterStation` changes its signature. OCTANE is before
  version 1.0, and no other module implements the interface.
- A security story needs a CSMS with a TLS endpoint and a CA file, so a
  run without them skips it.

### Neutral

- An adapter that refuses unknown fields must learn `securityProfile`
  before a story can register a station with a profile.

## Alternatives considered

- **Passwords as story parameters.** Rejected: ADR 0010 keeps
  credentials out of configuration files, and parameters appear in step
  texts and reports.
- **One endpoint setting per profile in a map.** Rejected: the profiles
  are fixed by the specification, and named flags are easier to read in
  `--help`.
- **A second password setting.** Rejected in point 3.

## References

- OCPP 1.6 Security Whitepaper, sections 2.3, 2.4 and 2.6
- ADR 0010 (connection profiles), ADR 0021 (control contract), ADR 0026
  (a step that cannot run skips the story)
