# ADR 0039: A Chart Shows How the Results Change

- **Status:** Accepted
- **Date:** 2026-12-26
- **Deciders:** Project maintainer, Architect
- **Constitution principles touched:** II (Two Surfaces, One Engine) — kept; IV
  (Determinism) — kept: the same reports give the same chart
- **Amends:** the JSON report (one new field)

## Context

Each run writes a report, and each report stands alone. `octane compare` looks at
two of them, and `octane score` rates one state of the CSMS. Nobody can see
whether the CSMS gets better over the weeks.

## Decision

### 1. `octane trend` draws the chart from the reports

`octane trend [report]...` reads the `octane.json` files that the runs already
write. There is no second store that can differ from them. A report directory
gives all its runs.

For each OCPP version the chart has one bar for each run, the oldest one first.
The parts of a bar are the stories that passed, that failed, that a person decided
to skip (ADR 0038), that cannot run, and that did not run yet. Each part has its
own sign and its number, so color is never the only signal. The score of ADR 0034
is beside the bar.

`--format json` gives the same numbers to scripts. The key `t` of `octane tui`
shows the same text (ADR 0033).

### 2. A bar is the state after a run, not the run alone

People run a few stories while they fix a CSMS. A bar of such a run alone would
look like a drop. So a bar uses the last result of every story up to its run. The
total is the number of stories in all reports, and it is the same for each bar. A
story that only a later run has is "not run yet".

The score of a bar is that of its state. A story that did not run yet is "not
proven", so it adds 0, as ADR 0034 says for a story without an answer.

Helper stories have no Spec-Ref. The score leaves them out, and so does the chart.

### 3. A chart is about one CSMS

`octane.json` gets the optional field `connection`: the name of the connection
profile, without its directory. It holds no address. `--connection` takes the runs
of one profile. When the reports name two profiles and the flag is not set, the
command ends with an error, because a mixed chart is wrong.

A report without a name counts as one of the same CSMS. With `--connection` it is
left out.

## Consequences

- The chart goes back as far as the reports that the user keeps. A CI job that
  wants a chart must keep its `octane.json` files.
- A story that was renamed stays in the chart with its last result, until the user
  removes the old reports.
- A bar uses the last result only. A story that passes and fails by turns shows
  the last answer. The published score still needs three runs (ADR 0034).

## Alternatives

- **A database or a history file.** It would hold the same data as the reports, and
  could differ from them.
- **A bar for each run alone.** It is simpler, but a run of five stories looks like
  a failure of all others.
- **A line of the score only.** It hides whether a better score comes from new
  passes or from fewer open stories.
