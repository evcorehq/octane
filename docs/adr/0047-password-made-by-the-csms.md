# ADR 0047: The CSMS Can Make the Password of a Station

- **Status:** Accepted
- **Date:** 2026-12-29
- **Deciders:** Project maintainer, Architect
- **Constitution principles touched:** X (Security) — kept; XII (No CSMS-specific
  adaptation) — kept
- **Amends:** ADR 0021 (the answer to the registration of a station), ADR 0027
  (where the password of a station comes from)
- **Amended by:** ADR 0050 (the password follows the rules of the OCPP version)

## Context

For security profiles 1 and 2, OCTANE gives the adapter a password, and the
adapter sets it in the CSMS. EV Supervision Lite makes the password of each
station itself and takes none from the operator. This is good practice: nobody can
choose a weak one. But its adapter could only answer `501`, so every story with a
password was skipped, although the server supports them.

OCPP does not say who makes the first password of a station.

## Decision

`PUT /v1/stations/{stationId}` has a second successful answer: `200` with
`{"basicAuthPassword": "..."}`. It says that the CSMS made the password. The form
is the one of the request: hexadecimal for OCPP 1.6, the password itself for OCPP
2.x. The station uses this password for its next connections in the story.

`204` keeps its meaning: the station has the password of the request. So no
adapter has to change.

The password of the answer is not written to a log, a trace or an error. The trace
now also hides the value of `BasicAuthPassword` in `SetVariables`, whoever chose
it.

In Go, `api.StationRegistration` has the callback `UsePassword`. The interface
`api.Controller` stays the same.

## Consequences

- An adapter can support a CSMS that makes its passwords.
- A story that asks the CSMS to change the password to a given one still needs a
  CSMS that accepts a given password.

## Alternatives

- **A second return value of `RegisterStation`.** It breaks each implementation of
  `api.Controller`.
- **A password from the command line for each station.** The password exists only
  after the registration, and each story can have its own station (ADR 0046).
