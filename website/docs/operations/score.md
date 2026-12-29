---
sidebar_position: 5
---

# The OCTANE Score

The OCTANE score is a number from 0 to 1000 for a CSMS, and a grade from A to E. It says
how much of OCPP the CSMS does without a fault.

```text
area  = stories that passed in every run / stories of the area
score = 1000 * sum of the areas / areas of OCPP 1.6, 2.0.1 and 2.1
```

Every area has the same weight, and a story that did not run counts as 0. So only a CSMS
that passes every story of every OCPP version gets 1000.

```bash
octane score reports/run-1 reports/run-2 reports/run-3
```

It reads reports only. It contacts no CSMS, and the same reports always give the
same score.

## The areas

An area is a functional block of OCPP 2.x, such as Reservation. In OCPP 1.6 it is a
feature profile, such as Core, or a part of the Security Whitepaper. [OCPP
coverage](../reference/ocpp-coverage.mdx) lists the areas and their stories.

| OCPP version | Areas |
|---|---|
| 1.6 | 10 |
| 2.0.1 | 17 |
| 2.1 | 20 |
| **All** | **47** |

## An example

```text
OCTANE score 125 of 1000   grade E   areas complete 5 of 47

OCPP 1.6   59.0%   grade D   areas complete 5 of 10, could be 9   stories passed 61 of 79
```

In OCPP 1.6 this CSMS passes every story of 5 areas, 37 of the 41 stories of Core, and none
of the other 4 areas. That is 5 + 37/41 = 5.90 areas. It has no results for OCPP 2.0.1 and
2.1, so its score is 1000 * 5.90 / 47 = 125, rounded down.

"Could be" is the number of complete areas when every story that proves nothing passes.
Here one area has a story that failed.

A CSMS for OCPP 1.6 alone gets 212 at most. Look at the line of its version to see how
well it does OCPP 1.6.

## What counts as 0

A story counts as 1 when it passed in every run. It counts as 0 when it:

- failed on the wire, in one run or in all of them
- could not run, or failed because the test setup is wrong
- is one of OCTANE that no report has
- is one that you decided to [skip](../reference/cli.md#octane-skip)

A few stories belong to no area, for example one that only opens the connection. When one of
them does not pass, the score is 999 at most.

## Grades

| Grade | Score |
|---|---|
| A | 900 or more, and every essential story passed in every run |
| B | 750 or more |
| C | 600 or more |
| D | 400 or more |
| E | less than 400 |

Each OCPP version has a grade too, from its own areas.

## How far to trust it

- A story also counts as 0 when the adapter or the test setup, and not the CSMS, lacks a way
  to run it.
- Compare two scores only when they have the same formula version and the same set
  of stories. The output prints both.
- A score that you publish needs three runs.
- With [`--own-stations`](../reference/cli.md#octane-run), a story does not meet the
  stations of an earlier one. All stories share the id tokens, so a transaction that a story
  leaves open can still make a later one fail.
- `--against` compares two CSMSs over the stories that both have.

The score is no certification, and it does not measure speed or capacity.
[ADR 0045](https://github.com/evcorehq/octane/blob/main/docs/adr/0045-score-over-all-areas.md)
has the reasons for each rule.

## Next

- **[`octane score`](../reference/cli.md#octane-score)** — an example output, and
  every flag.
- **[`octane trend`](../reference/cli.md#octane-trend)** — the score from run to
  run.
- **[Reproduce a score](https://github.com/evcorehq/octaneadapters/blob/main/docs/reproduce-a-score.md)** —
  one command that starts an open-source CSMS with Docker and rates it.
- **[OCPP coverage](../reference/ocpp-coverage.mdx)** — the areas and their stories.
