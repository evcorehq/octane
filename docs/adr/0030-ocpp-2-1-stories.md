# ADR 0030: Stories for OCPP 2.1

- **Status:** Accepted
- **Date:** 2026-12-25
- **Deciders:** Project maintainer, Architect
- **Constitution principles touched:** IV (Determinism) — kept; XI
  (Conformance Is Verified On the Wire) — kept; XII (Scenarios Are
  Declarative) — kept
- **Amends:** ADR 0029 (the steps of OCPP 2.x and the tags of a story); ADR
  0020 (the first-party modules of OCPP 2.1); ADR 0021, section 5 (the values
  of `ocppVersion`); the scope table of `ARCHITECTURE.md`, section 2

## Context

OCPP 2.1 keeps the use cases of OCPP 2.0.1 and adds new ones. For the use cases
that both versions have, a station and a CSMS exchange the same messages. Only
a few payloads are different: for example, OCPP 2.1 requires
`eventNotificationType` in a VariableMonitoringType, and OCPP 2.0.1 does not
allow it.

OCPP-J 2.1 adds two message types: SEND, a message without a response, and
CALLRESULTERROR, which refuses a CALLRESULT.

## Decision

### 1. One set of steps for OCPP 2.x

The steps of ADR 0029 move to the package `pkg/keywords/ocpp2`. The packages
`ocpp201` and `ocpp21` give it what differs: how to read and write a message,
and the table of messages. Each registers the steps for its version.

### 2. The first-party modules check every message

`ocpp21j` frames and parses, and checks each payload against the message of
`ocpp21messages`. The rule of ADR 0020 holds for OCPP 2.1 too.

### 3. A story can declare more than one version

The tags `ocpp2.0.1, ocpp2.1` make a story one for both versions. The run has
the story once for each version:

- the run for the first version of the tags keeps the id of the story;
- the run for another version has the version after the id, for example
  `chargingstation_boot_accepted@2.1`;
- a prerequisite is the one for the same version.

`--ocpp-version` keeps the runs of one version. A story whose payload differs
between the versions is two stories. The one for OCPP 2.1 is in `scenarios/v21`
and has an id that ends in `_ocpp21`.

The stories of `scenarios/v21` depend only on stories of that folder, so
`octane run scenarios/v21` needs no other one. They start with the helper story
`chargingstation_boot_accepted_ocpp21`, which connects and boots the station. It
has no `Spec-Ref`, so no score counts the boot twice.

### 4. A message without a response is a SEND

`station "CP01" sends <Action> [<payload>]` sends a SEND when the message has no
response, as NotifyPeriodicEventStream. No step may then expect an answer.

## Consequences

### Positive

- The stories of OCPP 2.0.1 test OCPP 2.1 without a copy.
- A correction of a shared step or story holds for both versions.

### Negative

- The id of a report can hold a version, so it is not always the id in a file.

## Alternatives considered

- **A copy of each story for OCPP 2.1.** Rejected: about 180 files with the same
  text, which a person must change twice.
- **A copy of the steps, as the version packages of a server have.** Rejected:
  the steps do not know the messages, only the table does.
- **One run in one version only, chosen with `--ocpp-version`.** Rejected: one
  report could not show a CSMS that serves both versions.

## References

- OCPP 2.1 Part 2 (messages) and Part 4 (OCPP-J), sections 4.1 and 4.2
- ADR 0007, ADR 0020, ADR 0021, ADR 0029
