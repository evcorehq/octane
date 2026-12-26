# ADR 0038: A Person Can Decide to Skip a Story, and That Is a Failure

- **Status:** Accepted
- **Date:** 2026-12-26
- **Deciders:** Project maintainer, Architect
- **Constitution principles touched:** II (Two Surfaces, One Engine) — kept; IV
  (Determinism) — kept; XI (Conformance Is Verified On the Wire) — kept, see
  section 1; XII (Scenarios Are Declarative) — kept, see section 2
- **Amends:** ADR 0034 section 2 (the values of `failure`), and the JSON report

## Context

An auditor often knows that a CSMS fails a story, for example because it has no
reservations yet. Such a story still runs, and many wait until a time limit ends.
The auditor can leave it out with a filter, but then nothing says that somebody
left it out, or why, and the result looks better than it is.

## Decision

### 1. A skip counts as a failure

A person can record a skip for a story. The story then does not run, and nothing
goes to the CSMS:

- Its status is `failed`, so `octane run` ends with exit code 1.
- Its `failure` in `octane.json` is `skip`, a third value beside `wire` and
  `setup`. The new field `skip` holds the decision.
- For the score it is a story that failed. It adds 0, it does not raise "could
  reach", and its area stays in the scope. The output names these stories. The
  formula does not change, so its version stays 1.
- The stories that depend on it do not run, as after any other failure. Their
  status is `skipped`, and their `cause` names it.

So a skip saves time and never makes a result better. The recorded skip also
wins over a pass in the cache.

The status `skipped` keeps its meaning: the story could not run. It is the
result of a run, and nobody decided it.

### 2. The decisions are in a file for each CSMS

A story says what OCPP requires, and is the same for each CSMS. A skip is about
one CSMS, so it is not in the `.story` file:

| Run | File |
| --- | --- |
| `--connection connections/csms.yaml` | `connections/csms.skips.yaml` |
| Without a connection profile | `octane-skips.yaml` |
| `--skips <file>` | That file, which must exist |

```yaml
skips:
  - story: reserve_now_accepted
    reason: not built yet
    by: Ana
    at: 2026-12-26T09:00:00Z
```

Only `story` is required. The entries are sorted by story, so a change is easy to
review. The file belongs in version control, which keeps its history. Each
report copies the decision, so a report is complete without the file.

`octane run` says on stderr that a file with skips is in use.

### 3. The command line comes first

`octane skip add` and `octane skip remove` take the filters of `octane list`
(ADR 0033), and `octane skip list` prints the decisions. `add` and `remove`
refuse to work without a filter, so that a short command never takes every
story.

The key `x` of `octane tui` does the same for the selected or the marked
stories: it skips them after a field for the reason, or executes them again.

`octane run --ignore-skips` runs every story, to check whether a skip is still
right. The action has the inputs `skips` and `ignore-skips`.

## Alternatives

- **The status `skipped`.** The exit code would stay 0, and an area whose
  stories were all skipped would leave the score. A person could then hide a
  weak area.
- **A tag in the `.story` file.** A story would depend on the CSMS, against
  principle XII.
- **A list in `octane.yml`.** That file holds the settings of a run and not of a
  CSMS, and a program that writes it would lose the comments of its author.
- **A database.** A file needs no server, and a review sees who changed it.

## Consequences

- An auditor does not wait for failures that are known.
- A skip can become wrong when the CSMS gets better. `--ignore-skips` finds that.
- A reader of `octane.json` that knows only `wire` and `setup` meets a third
  value.
- Whoever can write the file can skip a story. It can only cost points.
