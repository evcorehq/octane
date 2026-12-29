---
sidebar_position: 5
---

# The OCTANE Score

The OCTANE score is a number from 0 to 1000 for a CSMS, and a grade from A to E. It says
how much of OCPP the CSMS does without a fault.

```text
score = 1000 * areas passed / areas of OCPP 1.6, 2.0.1 and 2.1
```

An area passes when **every** one of its stories passed, in every run. So only a CSMS that
passes every story of every OCPP version gets 1000.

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
OCTANE score 106 of 1000   grade E   areas passed 5 of 47

OCPP 1.6   grade D   areas passed 5 of 10, could pass 9   stories passed 61 of 79
```

This CSMS passes 5 areas of OCPP 1.6, and has no results for OCPP 2.0.1 and 2.1. Its
score is 1000 * 5 / 47 = 106, rounded down.

"Could pass" is the number of areas that pass when every story that proves nothing does.
Here one area has a story that failed.

A CSMS for OCPP 1.6 alone gets 212 at most. Look at the line of its version to see how
well it does OCPP 1.6.

## What does not pass

| The story | Its area |
|---|---|
| failed on the wire | does not pass |
| could not run, or failed because the test setup is wrong | does not pass, and could pass |
| is one of OCTANE that no report has | does not pass, and could pass |
| is one that you decided to [skip](../reference/cli.md#octane-skip) | does not pass |
| passed in one run and failed in another | does not pass |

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

- An area also fails when the adapter or the test setup, and not the CSMS, lacks a way to
  run a story.
- Compare two scores only when they have the same formula version and the same set
  of stories. The output prints both.
- A score that you publish needs three runs.
- `--against` compares two CSMSs over the stories that both have.

The score is no certification, and it does not measure speed or capacity.
[ADR 0045](https://github.com/evcorehq/octane/blob/main/docs/adr/0045-score-counts-passed-areas.md)
has the reasons for each rule.

## Next

- **[`octane score`](../reference/cli.md#octane-score)** — an example output, and
  every flag.
- **[`octane trend`](../reference/cli.md#octane-trend)** — the areas that pass from run to
  run.
- **[OCPP coverage](../reference/ocpp-coverage.mdx)** — the areas and their stories.
