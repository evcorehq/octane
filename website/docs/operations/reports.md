---
sidebar_position: 3
---

# Reports

Every `octane run` writes its reports to `reports/<run-id>/`, also when stories
fail. All files are built from the **same in-memory report**, so they always agree.

| File | `--report-format` | Purpose |
|---|---|---|
| `octane.json` | always written | The record of the run, byte-deterministic. |
| `junit.xml` | `junit` | Test results in GitLab, Jenkins, Azure DevOps and GitHub Actions. |
| `output.xml` | `robot` | Robot Framework 7.x output, for `rebot`, Allure and ReportPortal. |
| `report.html` | `html` | One page for people, with a filter and the OCPP messages of each story. |
| `report.md` | `markdown` | Summary of a CI job, or a comment on a pull request. |
| `report.csv` | `csv` | One row for each story, for a spreadsheet. |

A run writes the first three by default. `--report-format all` writes every one.

The run also prints the location to stdout:

```text
passed=82 failed=0 skipped=0 cache-hits=0
report-dir=reports/18f4b5e72a48f21e
```

Change the base directory with `--report-dir` (default `reports/`).

## `octane.json`

It has the facts about the run, the counts, the score, and one entry for each
story:

```json
{
  "schemaVersion": 1,
  "octaneVersion": "0.3.1",
  "runId": "18aa2b5f1c0d4e00",
  "target": "wss://csms.example.com",
  "summary": { "total": 21, "passed": 21, "failed": 0, "errors": 0, "skipped": 0,
               "cacheHits": 6, "cacheMisses": 15, "passRate": 100 },
  "stories": [
    {
      "testId": "boot_sequence_accepted",
      "scopeKey": "CP01",
      "ocppVersion": "1.6",
      "specRef": "OCPP 1.6 §4.2 Boot Notification",
      "category": "Core",
      "status": "passed",
      "durationMs": 82
    }
  ]
}
```

A finding of a failed story names the requirement that the CSMS broke, such as
`"requirements": ["M01.FR.07"]`. The example leaves out some fields. The
[list of all fields](https://github.com/evcorehq/octane/blob/master/docs/concepts/reports.md)
is in the repository.

Because the engine is [deterministic](../concepts/architecture.md), the same results
give the same bytes, except for the times. So a difference between two reports is a
difference in behavior.
[`octane compare`](../reference/cli.md#octane-compare) shows those differences.

`failure` says whose fault it is: `wire` is the CSMS, `setup` is the test setup,
and `skip` is a story that you decided to skip.

With `--connection`, the field `connection` holds the name of the profile.
[`octane trend`](../reference/cli.md) uses it to keep the runs of two CSMSs apart.

## Results over time

`octane trend` draws one bar for each run in the report directory, and shows
whether the CSMS gets better. A CI job that wants the chart must keep the
`octane.json` files of its earlier runs.

## Story statuses

| Status | Meaning |
|---|---|
| `passed` | Ran; every assertion held. |
| `failed` | Ran; at least one assertion failed. Or a person decided to skip it with [`octane skip`](../reference/cli.md): the entry then has `"failure": "skip"`, and `skip` holds the reason, the name and the date. |
| `skipped` | Gave no answer: a prerequisite failed, the CSMS or the setup does not offer what the story needs, or the run was stopped. `cause` and `causeChain` say why. |

A `skipped` story is not a passing story. See
[dependency graph & caching](../concepts/dependency-graph.md).

## Wire traces

The wire trace is the sequence of OCPP-J frames exchanged for a story —
the Call, CallResult, and CallError envelopes. It is what you read to see
*exactly* what the CSMS sent.

- **Failed** stories always include their trace.
- **Passing** stories include their trace by default.
- Pass `--no-trace-on-pass` to omit traces for passing stories and shrink
  report and cache size in CI.

## `junit.xml`

Each story is a test case. Its class is the OCPP version and the area of the
specification, such as `OCPP 1.6.Core`. Its name is the id and the station, such as
`boot_accepted (CP01)`. Both stay the same from run to run.

| Story | In `junit.xml` |
|---|---|
| Failed because of the CSMS | `failure`, type `wire` |
| Skipped by a person with `octane skip` | `failure`, type `skip` |
| Failed because of the test setup | `error`, type `setup` |
| Skipped because a prerequisite failed | `skipped` |

The file has no wire traces, because a CI system shows it to more people. See
[CI integration](./ci-integration.md#test-results-in-the-ci-system) for the
configuration of each system.

## Read it on a full screen

```bash
octane tui --report reports/
```

[The terminal interface](./tui.md) opens the newest report, with every step and
message. It needs no CSMS.

## Consuming `output.xml`

`output.xml` conforms to the Robot Framework 7.x schema, so the existing
reporting ecosystem works without adapters:

```bash
# Generate a standalone HTML report and log from output.xml:
rebot reports/18f4b5e72a48f21e/output.xml
```

Common integrations:

| Tool | How |
|---|---|
| **Jenkins** | Robot Framework plugin reads `output.xml`. |
| **Allure** | Allure's Robot Framework adapter. |
| **ReportPortal** | Robot Framework agent / XML import. |
| **GitLab / GitHub** | Use `junit.xml` (see [CI integration](./ci-integration.md)). |

## Next

- **[CI integration](./ci-integration.md)** — uploading and gating on
  reports.
- **[Troubleshooting](./troubleshooting.md)** — reading a failing report.
- **[Exit codes](../reference/exit-codes.md)** — what the process code
  means.
