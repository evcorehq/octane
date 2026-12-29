# ADR 0045: Every Area Counts for the Score

- **Status:** Accepted
- **Date:** 2026-12-29
- **Deciders:** Project maintainer, Architect
- **Constitution principles touched:** II (Two Surfaces, One Engine) — kept;
  IV (Determinism) — kept; V (Stdlib-Heavy) — kept, no new dependency; XI
  (Conformance Is Verified On the Wire) — strengthened
- **Amends:** ADR 0034, sections 4, 5, 6 and 7 (the scope of a score), and the
  `scores` of the JSON report

## Context

ADR 0034 leaves an area out of the score when every story of it was skipped. The
reason was that a CSMS without reservations by design is not a CSMS with broken
reservations.

In practice this makes the number misleading. The adapters skip each step that a
CSMS has no way to do, so a CSMS with few features has few areas left, and those
are the ones that work. Three runs of the OCPP 1.6 stories against each of two
CSMSs gave:

| CSMS | Areas with a result | Stories that passed | Score of ADR 0034 |
| --- | --- | --- | --- |
| A | 2 of 10 | 42 of 82 | 890 |
| B | 10 of 10 | 72 of 82 | 761 |

The CSMS that does less gets the higher score. The output names the areas that
are left out, but a person who reads one number does not see it. The same rule
applies to OCPP 2.0.1 and 2.1, which have 17 and 20 areas.

ADR 0034 itself rejects leaving out skipped stories, because a CSMS could raise
its score by offering no way to test its weak spots. Leaving out a whole area has
the same effect.

## Decision

### 1. The score counts every area

The score of a version counts every area that its stories belong to. An area
whose stories were all skipped has the value 0, like any other story that is not
proven. The formula of ADR 0034 section 1 stays the same, and so do the weights.

The grade, "could reach" and the range with other weights come from this score.
"Could reach" counts a skipped area as if its stories passed, since a skipped
story proves nothing.

### 2. A second number for the supported areas

`supported` is the score of the areas in the scope alone. It is the number that
ADR 0034 called the score. The text output shows it with the number of areas:

```text
OCPP 1.6   132   grade E   could reach 964   supported areas 890 (2 of 10)
```

The two numbers answer two questions: how much of OCPP the CSMS does, and how
well it does what it supports. A missing feature lowers the first one alone, and a
broken one lowers both. The second number has no grade, and is never shown without
the number of areas.

The rules for the scope stay the same: an area with an essential use case never
leaves it, and neither does one with a failure. `--out-of-scope` takes an area out
of the scope, so it changes the second number alone.

### 3. Certificates and comparisons

The score of a certificate counts all its stories, also those of a skipped area.
It is empty only when the reports have none of its stories.

`--against` compares two CSMSs over all stories that both reports have. Before, an
area that one of them did not have was left out for both. So a CSMS with
two areas could tie with one that has ten.

### 4. Formula version 2

`formulaVersion` is 2. A score of version 1 cannot be compared with one of
version 2. `octane score` calculates the new score from the old reports, so no run
has to be repeated.

`supported` is a new field of each version in the output of
`octane score --format json`, and in the `scores` of `octane.json`.

## Alternatives considered

- **Show one number that counts every area.** Rejected: a missing feature and a
  broken one then look the same.
- **Keep the score, and limit the grade by the number of areas.** Rejected: people
  compare the number, not the grade.
- **Leave out the areas that the adapter cannot test, and count those that the CSMS
  does not have.** Rejected: a report cannot tell the two apart. The adapter
  answers "not supported" for both.

## Consequences

### Positive

- A CSMS that does more of OCPP well ranks above one that does less.
- A person who reads only the first number is not misled.

### Negative

- The score also falls when the adapter, and not the CSMS, lacks a way to run a
  story. "Could reach" shows how much this can be.
- A CSMS that leaves out an optional feature on purpose cannot get 1000.
- A published score of version 1 must be calculated again.

## References

- ADR 0026: a step that the CSMS does not support skips the story
- ADR 0034: a score for a CSMS
- ADR 0039: a trend chart, which shows the score of each run
