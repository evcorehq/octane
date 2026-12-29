# ADR 0036: A Station Answers Commands That No Step Expects

- **Status:** Accepted
- **Date:** 2026-12-26
- **Deciders:** Project maintainer, Architect
- **Constitution principles touched:** IV (Determinism) — kept; XI (Conformance
  Is Verified On the Wire) — kept; XII (Scenarios Are Declarative) — kept
- **Amended:** 2026-12-27 — a station checks each command when it comes, also while
  a step waits for an answer. A command whose message id the CSMS used before for
  another one fails the step. No question breaks a silence, not only four of them.
  The station also answers while an operator asks for a command (section 1). The
  answer to `GetTransactionStatus` says whether the transaction is ongoing
- **Amended:** 2026-12-29 — a command that sets or reads other variables or keys than
  the step names is not the expected one (section 1). `SetVariables`
  and `TriggerMessage` break no silence. In OCPP 2.0.1 and 2.1 the answer to
  `GetChargingProfiles` is the truth, and the station reports its profiles (section 2).
  The step `station ... stays online for ...` lets the station answer between two steps
  (section 1)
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

The station also answers when an operator step asks for a command through the
control contract. A CSMS sends no command while an earlier one has no answer
(OCPP-J 1.6 section 4.1.1, and Part 4 section 4.1.1 of OCPP 2.0.1 and 2.1), so a
CSMS that reads the configuration after a boot would refuse the operator.

- Before the operator asks, the station answers the commands that it kept.
- After a step in which the station answers a command, the operator and the station wait
  until that answer is one second old, before the next command or message. The CSMS gives
  no sign that it has read the answer. What follows can depend on it: a report belongs to
  the request that the station answered. In the field nobody goes on within milliseconds.
- While the operator asks, the station reads on and answers.
- When the CSMS refuses, the operator asks again, at most three times in all. The
  CSMS may have refused before it read the answer of the station.
- The station keeps a command that an operator asked for, in this step or in an
  earlier one, for the step that expects it.
- When a message of the station waits for its answer, or without a control
  endpoint, the station does not read in this step.

`SetVariables`, `GetVariables`, `ChangeConfiguration` and `GetConfiguration` need
more than the action: a CSMS also sends them for its own needs. The expected one
names at least one of the variables, or the key, of the step. The same variable of
another EVSE is another variable. The station answers the others. It also answers a
`ChangeConfiguration` that gives the expected key another value, because a CSMS can set
its own value after each boot. When the expected value does not come, the error names the
other one.

A story must therefore expect a command of the CSMS before it asks for another
one, unless an operator asked for the first one too.

The station does not answer during a step `wait`. OCTANE cannot know whether a
later step expects the command, and OCPP gives no limit for the time of an
answer.

A story can say that no later step expects one: during
`station ... stays online for 5 seconds` (OCPP 2.0.1 and 2.1) the station answers each
command, apart from one that an operator asked for. A story needs this step before the
station loses its power, when the CSMS must first learn something from the station.

### 2. The answer changes nothing

The station refuses a command and has nothing to tell to a question. The
answers are in one table for each version:

- a command gets `Rejected`, or the value nearest to it, such as `Failed` for a
  local list;
- a question gets `NotFound`, `NoProfiles`, an empty report or an unknown key;
- `GetTransactionStatus` with a transaction id gets the truth about that
  transaction (E14.FR.01 to E14.FR.03);
- `GetChargingProfiles` of OCPP 2.0.1 and 2.1 gets the truth about the charging profiles
  that the station accepted from a `SetChargingProfile`. When it has one that the CSMS
  asks for, the answer is `Accepted`, and `ReportChargingProfiles` follows, one for each
  EVSE (K09.FR.01 to K09.FR.06). The CSMS has to answer each report;
- `UpdateFirmware.conf` of OCPP 1.6 has no status, so it cannot refuse. The
  station answers and does nothing.

A profile goes when the CSMS replaces or clears it (K01.FR.05, K10.FR.03, K10.FR.04), and
a `TxProfile` when its transaction ends. When a station of OCPP 2.1 boots, it has lost each
`TxProfile`: this is what `ChargingProfilePersistence` allows, and use case E17 is about it. A
station of OCPP 2.0.1 keeps them (K01.FR.27). A station does not report a profile that
came with a `RequestStartTransaction`.

So the state that a story set up stays as it is. In OCPP 2.0.1 and 2.1 a story
can give another answer with `station ... is ready to answer ...`.

### 3. What still fails a story

- The expected command does not come in time. The error names the commands that
  came instead.
- The expected command comes with a wrong payload.
- An answer comes that answers no message of the station (section 4.1.4 of
  OCPP-J 1.6 and of Part 4).
- Any command breaks its message definition, or is one that only a station
  sends. This holds too for a command that comes before the answer to a message
  of the station: perhaps no later step reads it.
- A command has the message id of an earlier one (OCPP-J 1.6 section 4.1.4, and
  Part 4 section 4.1.4 of OCPP 2.0.1 and 2.1). In OCPP 2.x a retried message may
  have the same id, so the same action with the same payload is no failure.
- `the CSMS sends nothing to station ...` sees a command. `CostUpdated` and each
  question, such as `GetVariables` or `GetBaseReport`, do not count: a CSMS may ask
  a station for its state at any moment. `GetLog` counts, because the station
  uploads a file. `SetVariables` and `TriggerMessage` do not count either: a
  CSMS can configure a station and read its state at any time after the boot.

The log of the story shows each answer to a command that no step expected.

## Consequences

- A story no longer depends on what else a CSMS wants to know.
- A CSMS that sends a wrong command in place of the expected one still fails, but
  only when the time of the step ends.
- When a CSMS sends the action that the step waits for, with another payload,
  the story still fails, apart from the four actions above. OCTANE cannot tell whether the CSMS meant it as the
  answer to the operator.

- A CSMS that keeps only the charging profiles that a station reports, such as CitrineOS,
  can send them again after a power failure.

## Alternatives

- **A list of extra commands for each CSMS.** Stories would then depend on the
  CSMS, against principle XII.
- **Answer with the CALLERROR `NotSupported`.** One answer fits every command,
  but a station must support many of them, so the station of OCTANE would break
  the specification.
- **Answer `Accepted`.** The CSMS would then wait for what follows, such as the
  report or the restart, which the story does not play.
