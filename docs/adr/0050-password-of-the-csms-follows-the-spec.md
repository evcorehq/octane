# ADR 0050: A Password That the CSMS Made Follows the Specification

- **Status:** Accepted
- **Date:** 2026-12-29
- **Deciders:** Project maintainer, Architect
- **Constitution principles touched:** X (Security) — kept; XI (Conformance Is
  Verified On the Wire) — kept
- **Amends:** ADR 0047 (the answer `200` with a password)

## Context

A CSMS can make the password of a station (ADR 0047). OCTANE used it without a check
of its length. For OCPP 1.6 it only checked that the text is hexadecimal. So a story
could pass with a password that no station has to accept:

| Version | Rule | Source |
| --- | --- | --- |
| 1.6 | 16 to 20 bytes, in hexadecimal digits | Security Whitepaper, A00.FR.205 and A00.FR.304 |
| 2.0.1 | a passwordString of 16 to 64 characters | Edition 4, Part 2, A00.FR.205 and A00.FR.304 |
| 2.1 | a passwordString of 16 to 64 characters | Edition 2, Part 2, A00.FR.205 and A00.FR.304 |

In OCPP 2.x the variable BasicAuthPassword reports the longest password that a station
takes in its maxLimit: at least 40 characters and at most 64. The station of OCTANE takes
64.

## Decision

1. OCTANE checks the password in the answer `200` by the rules of the OCPP version.
2. A password of the wrong length, or with a character that a passwordString does not
   have, fails the step. The report names the broken requirement: A00.FR.205 for security
   profile 1, and A00.FR.304 for security profile 2. It counts as a fault of the CSMS, not
   of the setup (ADR 0034).
3. An answer for OCPP 1.6 that is not hexadecimal stays a fault of the setup. The adapter
   converts the password, so the CSMS did not cause it.
4. `octane adapter check` reports such a password too.
5. No message holds the password.

## Consequences

- A CSMS loses the stories of security profiles 1 and 2 when it makes a password that OCPP
  does not allow.
- An adapter must return the value that the CSMS gives the station as AuthorizationKey. It
  must not convert the value again to hide how the CSMS compares it.

## Alternatives

- **Only a warning.** Rejected: both requirements say SHALL, and a real station can refuse
  such a password.
- **A fault of the setup.** Rejected: the report would hide the fault of the CSMS.
