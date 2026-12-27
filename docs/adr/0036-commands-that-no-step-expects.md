# ADR 0036: A Station Answers Commands That No Step Expects

- **Status:** Accepted
- **Date:** 2026-12-26
- **Deciders:** Project maintainer, Architect
- **Constitution principles touched:** IV (Determinism) — kept; XI (Conformance
  Is Verified On the Wire) — kept; XII (Scenarios Are Declarative) — kept
- **Amended:** 2026-12-27 — a station checks each command when it comes, also while
  a step waits for an answer. A command whose message id the CSMS used before for
  another one fails the step. No question breaks a silence, not only four of them
- **Amends:** the meaning of the steps `the CSMS sends ...` in every OCPP version

## Context

A story plays a station. A step such as `the CSMS sends Reset ...` took the next
command of the CSMS, and failed when it was another one.

OCPP lets a CSMS send a command at any moment. Many do so after a boot: they
read the configuration, ask for a report or set variables. A real station
answers and goes on. OCTANE failed the story, although the CSMS broke no rule,
and the score (ADR 0034) went down for it.

Stations of OCPP 2.0.1 and 2.1 already answered four questions of a CSMS by
themselves. Each CSMS sends other commands, so a list for one CSMS does not help
the next one. Stations of OCPP 1.6 answered none.

## Decision

### 1. The station answers, and the step waits on

While a step waits for one command, the station answers each other command that
OCPP lets a CSMS send. The step then waits on, until its command comes or its
time ends. This holds for OCPP 1.6, 2.0.1 and 2.1.

### 2. The answer changes nothing

The station refuses a command and has nothing to tell to a question. The
answers are in one table for each version:

- a command gets `Rejected`, or the value nearest to it, such as `Failed` for a
  local list;
- a question gets `NotFound`, `NoProfiles`, an empty report or an unknown key;
- `UpdateFirmware.conf` of OCPP 1.6 has no status, so it cannot refuse. The
  station answers and does nothing.

So the state that a story set up stays as it is. In OCPP 2.0.1 and 2.1 a story
can give another answer with `station ... is ready to answer ...`.

### 3. What still fails a story

- The expected command does not come in time. The error names the commands that
  came instead.
- The expected command comes with a wrong payload.
- Any command breaks its message definition, or is one that only a station
  sends. This holds too for a command that comes before the answer to a message
  of the station: perhaps no later step reads it.
- A command has the message id of an earlier one (OCPP-J 1.6 section 4.1.4, and
  Part 4 section 4.1.4 of OCPP 2.0.1 and 2.1). In OCPP 2.x a retried message may
  have the same id, so the same action with the same payload is no failure.
- `the CSMS sends nothing to station ...` sees a command. `CostUpdated` and each
  question, such as `GetVariables` or `GetBaseReport`, do not count: a CSMS may ask
  a station for its state at any moment. `GetLog` counts, because the station
  uploads a file.

The log of the story shows each answer to a command that no step expected.

## Consequences

- A story no longer depends on what else a CSMS wants to know.
- A CSMS that sends a wrong command in place of the expected one still fails, but
  only when the time of the step ends.
- When a CSMS sends the action that the step waits for, with another payload,
  the story still fails. OCTANE cannot tell whether the CSMS meant it as the
  answer to the operator.

## Alternatives

- **A list of extra commands for each CSMS.** Stories would then depend on the
  CSMS, against principle XII.
- **Answer with the CALLERROR `NotSupported`.** One answer fits every command,
  but a station must support many of them, so the station of OCTANE would break
  the specification.
- **Answer `Accepted`.** The CSMS would then wait for what follows, such as the
  report or the restart, which the story does not play.
