---
sidebar_position: 5
---

# The OCTANE Score

The share of passed stories is a poor measure of a CSMS. Smart charging has many
stories and booting has few, so the share follows the number of stories, not what
matters. The OCTANE score is a number from 0 to 1000, and a grade from A to E, for
each OCPP version.

```bash
octane score reports/run-1 reports/run-2 reports/run-3
```

It reads reports only. It contacts no CSMS, and the same reports always give the
same score.

## How it is calculated

1. **Story.** 1 when it passed, 0 when it did not. With more runs, the share of
   the runs that passed.
2. **Use case.** The mean of its stories.
3. **Area.** The mean of its use cases. An essential use case counts double: the
   Core profile of OCPP 1.6, and the basic implementation that the specification
   names for OCPP 2.x.
4. **Version.** The areas together, with `w` the square root of the weight of an
   area and `s` its value:

   ```text
   score = 1000 * ( sum(w * sqrt(s)) / sum(w) )^2
   ```

So a weak area costs more than in a plain mean. An area that does not work cannot
hide behind the ones that do.

## The two numbers

```text
OCPP 1.6   447   grade D   could reach 978   supported areas 955 (6 of 10)
```

- **The score**, here 447, counts every area of the OCPP version. An area that the
  CSMS does not have counts as 0. The grade comes from this number. Use it to
  compare one CSMS with another.
- **Supported areas**, here 955, leaves out the areas that the CSMS does not have. It
  says how well the CSMS does what it supports. Never quote it without the number of
  areas.

OCPP 1.6 has 10 areas, OCPP 2.0.1 has 17 and OCPP 2.1 has 20. So do not compare the
score of one version with the score of another.

## Grades

| Grade | Score |
|---|---|
| A | 900 or more, and every essential story passed in every run |
| B | 750 or more |
| C | 600 or more |
| D | 400 or more |
| E | less than 400 |

A CSMS that fails an essential story gets a B at most.

## What counts against a CSMS

| The story | Counts as |
|---|---|
| failed on the wire | 0 |
| could not run, or failed because the test setup is wrong | 0, and "could reach" says what the score would be if it passed |
| is one that you decided to [skip](../reference/cli.md#octane-skip) | failed |
| is in an area that the CSMS does not have at all | 0. The area is out of scope, so it does not count for the supported areas. |

An area with an essential use case is never out of scope.

## How far to trust it

- The weights are a choice. So OCTANE also calculates the score with 4,000 other
  sets of weights, and prints the range that holds 95% of the results.
- Compare two scores only when they have the same formula version and the same set
  of stories. The output prints both.
- A score that you publish needs three runs.
- `--against` compares two CSMSs over the stories that both have. It
  calls a tie a tie.

The score is no certification, and it does not measure speed or capacity.
[ADR 0034](https://github.com/evcorehq/octane/blob/main/docs/adr/0034-octane-score.md)
and
[ADR 0045](https://github.com/evcorehq/octane/blob/main/docs/adr/0045-every-area-counts.md)
have the reasons for each rule.

## Next

- **[`octane score`](../reference/cli.md#octane-score)** — an example output, and
  every flag.
- **[`octane trend`](../reference/cli.md#octane-trend)** — the score from run to
  run.
- **[OCPP coverage](../reference/ocpp-coverage.mdx)** — the areas and their stories.
