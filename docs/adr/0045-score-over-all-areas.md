# ADR 0045: One Score Over All Areas

- **Status:** Accepted
- **Date:** 2026-12-29
- **Deciders:** Project maintainer, Architect
- **Constitution principles touched:** II (Two Surfaces, One Engine) — kept;
  IV (Determinism) — kept, the score needs no random numbers any more; V
  (Stdlib-Heavy) — kept, no new dependency; XI (Conformance Is Verified On the
  Wire) — strengthened
- **Amends:** ADR 0034, sections 1, 4, 5, 6 and 7 (the formula, the scope and the
  comparison), and the `scores` of the JSON report; ADR 0039, the score of a trend

## Context

The score of ADR 0034 misleads in three ways.

1. It leaves an area out when every story of it was skipped. The adapters skip each
   step that a CSMS has no way to do. So a CSMS with few features has few areas left,
   and those are the ones that work. Three runs of the OCPP 1.6 stories against each
   of two CSMSs gave:

   | CSMS | Areas with a result | Stories that passed | Score of ADR 0034 |
   | --- | --- | --- | --- |
   | A | 2 of 10 | 39 of 79 | 890 |
   | B | 10 of 10 | 69 of 79 | 761 |

   The CSMS that does less gets the higher score.
2. It rates only the stories that a report has. A run of a handful of stories can
   reach 1000.
3. It has weights, a square root and a mean of means. Nobody can check a score by
   hand, or see from it what to repair.

## Decision

### 1. The formula

An **area** is a functional block of OCPP 2.x, or a feature profile of OCPP 1.6 with
the areas of its Security Whitepaper (ADR 0034, section 3). Its value is the share of
its stories that passed in every run, divided by one more than the number of the other
stories. The score is the mean of all areas:

```text
area  = (passed / all) / (not passed + 1)
score = 1000 * sum of the areas / areas of OCPP 1.6, 2.0.1 and 2.1
```

The result is rounded down. An area is **complete** when all its stories passed. It then
has the value 1. An area in which nothing passed has the value 0. OCPP 1.6 has 10 areas,
2.0.1 has 17 and 2.1 has 20, so there are 47 at the date of this ADR. Every area has the
same weight.

A story does not pass when it failed, when it was skipped for any reason, when the
test setup was wrong, or when no report has it.

### 2. One score for all versions

A CSMS has one score. The areas of a version without results count as 0. So 1000
means one thing: a CSMS that passes every story of every OCPP version, in every run.

A few stories have no `Spec-Ref`, for example one that only opens the connection.
They belong to no area. The score is 999 at most when one of them did not pass.

The output also gives a percentage for each version and each area, the number of
complete areas, and the number of stories that passed. Percentages keep these values
apart from the score, which alone goes to 1000.

### 3. The stories come from OCTANE

The binary holds the stories that come with its release (package `scenarios`), and the
score expects all of them. `runner.Catalog` lists them. `pkg/score` takes the list as
an option, and still reads no files.

A user's own story with a known `Spec-Ref` counts for its area too. The hash of the
story set then differs.

### 4. What goes away

- `--out-of-scope`, since nothing leaves the score.
- "Could reach" and the range with other weights. For each version, "could be" gives
  the number of complete areas when every story that is not proven passes.
- The score of a certificate. The number of mandatory cases that passed says the same.

### 5. Grades

The limits stay: A from 900, B from 750, C from 600, D from 400. An A still needs every
essential story, so a CSMS with a broken Core profile gets a B at most. Each version
has a grade too, from its own areas.

### 6. Comparison and trend

`--against` compares the stories that both CSMSs have. The one with the higher
score over them ranks higher, and the number of stories decides when both have the same.
`octane trend` shows the percentage of the OCPP version.

### 7. Reports and formula version

`formulaVersion` is 2. A score of version 1 cannot be compared with it.
`octane score` calculates the new score from old reports, so no run has to be repeated.

`octane.json` gets the object `score`, with the score over all versions. An entry of
`scores` is for one version. It gets `areas`, `areasPassed`, `areasCouldPass` and
`storiesPassed`, and loses `couldReach`. The JUnit properties `octane.score` and
`octane.grade` hold the score over all versions, and `ocpp.score`, `ocpp.areas` and
`ocpp.areasPassed` are new.

## Alternatives considered

- **Keep the weighted formula, and count a skipped area as 0.** Rejected: it repairs
  the first problem alone, and nobody can check the number by hand.
- **The share alone, without the divisor.** Rejected: a broken story would hardly show in
  a large area. A CSMS with 40 of 41 stories of Core would get 98% for it.
- **The divisor alone, `1 / (not passed + 1)`.** Rejected: a CSMS that passes nothing would
  still get 148 of 1000.
- **Count only complete areas, without partial points.** Rejected: the result has too few
  steps. One failed story of the 41 in Core costs as much as a missing Core, and four of
  eleven CSMSs got 0.
- **One score for each version.** Rejected: a CSMS for OCPP 1.6 alone could then reach
  1000.
- **Count the stories, without areas.** Rejected: Core has 41 of the 79 stories of OCPP
  1.6, so it would hide a missing area.

## Consequences

### Positive

- The score can be checked by hand, and its table shows which areas are missing.
- A CSMS that does more of OCPP well ranks above one that does less.
- A run of a few stories cannot give a high score.

### Negative

- A CSMS for one OCPP version has a low score: 212 at most for OCPP 1.6 alone.
- The first story that does not pass takes half of an area, also of a large one such as
  Core. The tenth one changes little.
- A story also does not pass when the adapter or the test setup, and not the CSMS, lacks a way
  to run it.
- A new story in a release of OCTANE can lower a score. Compare two scores only when
  their story sets are the same.
- A program that reads `couldReach`, or a script with `--out-of-scope`, must change.

## References

- ADR 0026: a step that the CSMS does not support skips the story
- ADR 0034: a score for a CSMS
- ADR 0039: a trend chart
