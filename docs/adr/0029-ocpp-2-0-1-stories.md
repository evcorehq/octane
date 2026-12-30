# ADR 0029: Stories for OCPP 2.0.1

- **Status:** Accepted
- **Date:** 2026-12-25
- **Deciders:** Project maintainer, Architect
- **Constitution principles touched:** IV (Determinism) — kept; XI
  (Conformance Is Verified On the Wire) — kept; XII (Scenarios Are
  Declarative) — kept
- **Amends:** ADR 0007 (domain keywords of a second OCPP version); ADR 0020
  (the first-party modules of OCPP 2.0.1); ADR 0021, section 5 (the values of
  `ocppVersion`); ADR 0027, section 1 (the password of a 2.0.1 station); the
  scope table of `ARCHITECTURE.md`, section 2

## Context

OCTANE tested OCPP 1.6J only. Many CSMSs also serve OCPP 2.0.1, and its
certification profiles need the same wire checks.

OCPP 1.6 has one keyword for each message and result, with the fields that
the stories needed. OCPP 2.0.1 has 64 messages with nested payloads: a
component and its variable, an EVSE and its connector, a list of results. A
keyword for each combination would give hundreds of patterns, and a story
would still hide what goes over the wire.

## Decision

### 1. A story declares its version

The tag `ocpp2.0.1` makes a story one for OCPP 2.0.1. Its steps see the
keywords of that version and those of no version. The stories are in
`scenarios/v201`. Their ids are different from the ids of the 1.6 stories, so
one run can have both.

`--ocpp-version` keeps the stories of one version, and the stories that
declare none. A version that OCTANE does not have ends the run with an error.

### 2. Steps write the payload as the specification does

The package `pkg/keywords/ocpp201` has one step for each move on the wire:

```txt
station "CP01" sends <Action> [<payload>]
the CSMS answers [<payload>] within <time>
the CSMS answers with error "<code>" within <time>
the operator asks the CSMS to send <Action> [<payload>] to station "CP01"
the CSMS sends <Action> [<payload>] to station "CP01" within <time>
station "CP01" answers <Action> [<payload>]
```

The payload is JSON with the field names of OCPP 2.0.1 Part 2. A payload that
the story expects names only what matters:

- an object may have more fields than the story names;
- each element that the story names must match another element of the list,
  in any order;
- `["<each>", {…}]` wants a list that is not empty, and each of its elements
  must match the one after `"<each>"`;
- numbers are equal when their values are.

### 3. Names in angle brackets stand for values

| Value | Meaning |
| --- | --- |
| `"<now>"`, `"<now+60s>"`, `"<now-60s>"` | the time of the run's clock, or a time before or after it. In a message of the CSMS only `"<now>"`: a time at most five minutes from it |
| `"<any>"` | the field is there (expected payload only) |
| `"<none>"` | the field is not there (expected payload only) |
| `"<a\|b>"` | one of the strings; `"<none\|a>"` is `a` or no field (expected payload only) |
| `"<new-password>"` | the second password of the run (ADR 0027), or in an expected payload the password that the CSMS sent |
| `"<certificate>"` | the test root certificate that OCTANE holds, in PEM form |
| `"<certificate-signing-request>"` | a Certificate Signing Request for a new key pair of the station, in PEM form (ADR 0028, section 4; payload of the station only) |
| `"<signed-certificate>"` | the certificate for the last Certificate Signing Request, checked as in ADR 0028, section 4 (expected payload only) |
| `"<name>"` | a value that the story keeps under this name |
| `"<name!other>"` | a value that the story keeps as `name`, and that is not the one it keeps as `other` (expected payload only) |

A kept value starts where the story names it first. In a payload that the
station sends, it is a new identifier. In an expected payload, it is what the
CSMS sent. Every later place has the same value.

### 4. The first-party modules check every message

`ocpp201j` frames and parses, and checks each payload against the message of
`ocpp201messages`. This holds for what the station sends and for what the CSMS
sends, before the story compares it. OCTANE has no OCPP 2.0.1 type or schema of
its own: the rule of ADR 0020 holds for this version too.

### 5. The steps that all versions share

Steps to connect, to refuse a connection and to register a station keep their
text. They are in `pkg/keywords/lifecycle`, registered once for each version. A
2.0.1 station offers the subprotocol `ocpp2.0.1`, and the control contract gets
`"ocppVersion": "2.0.1"`. An adapter that does not have this version answers
`501 not_supported`, and the story ends as `skipped` (ADR 0026).

OCPP 2.0.1 gives an id token a type and a group. So the step that provisions
one has the forms `of type "<type>"` and `of type "<type>" in group "<group>" of type
"<type>"`, and the control contract the fields `type` and `groupIdToken` (ADR 0049).

### 6. The password of a 2.0.1 station is text

In OCPP 1.6 the password is a series of bytes, and the setting gives it in
hexadecimal (ADR 0027). In OCPP 2.0.1 it is a text of 16 to 64 characters
(`BasicAuthPassword`, A00.FR.205). A 2.0.1 station sends the characters of
`OCTANE_STATION_PASSWORD` as they are. So one setting serves both versions.

The value `"<new-password>"` puts another password in a SetVariablesRequest.
The step `station "CP01" stores the new password` makes the station connect
with it. No log and no error shows it.

In the same way, the step `station "CP01" switches to the signed certificate`
makes the station connect with the certificate that the CSMS sent.

## Consequences

### Positive

- A reviewer reads the payload in a story and compares it with the
  specification.
- A new story needs no Go code when it uses only these moves.
- A payload that breaks the message definition fails on either side, also in a
  field that the story does not name.

### Negative

- The 2.0.1 steps are longer than the 1.6 steps, and look different.
- A mistake in the name of a field shows when the story runs, not when it is
  parsed.

## Alternatives considered

- **One keyword for each message, as for OCPP 1.6.** Rejected: too many
  patterns for nested payloads.
- **Payload files next to the stories.** Rejected: a reader needs two files to
  follow one exchange.
- **The new steps for OCPP 1.6 too.** Not now: the 1.6 stories work, and this
  change would not make a check better.

## References

- OCPP 2.0.1 Part 2 (messages, use case A00) and Part 4 (OCPP-J)
- ADR 0007, ADR 0014, ADR 0020, ADR 0021, ADR 0026, ADR 0027
