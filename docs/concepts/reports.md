# Reports

Every `octane run` writes its reports to a directory of its own:

```txt
<report-dir>/<run-id>/
  octane.json   the record of the run
  junit.xml     JUnit XML, for CI systems
  output.xml    Robot Framework 7.x output
  report.html   one page for people          (--report-format html)
  report.md     summary for a CI job         (--report-format markdown)
  report.csv    one row for each story       (--report-format csv)
```

All files are written from the same data, so they agree (ADR 0043). A run with
failed stories has them too. The first three are the
default. `--report-format` selects the files:

```sh
octane run --report-format junit         # junit.xml, and octane.json, which every run has
octane run --report-format html,markdown # report.html, report.md and octane.json
octane run --report-format all           # every format
```

The `run-id` is the start time of the run in nanoseconds, as a hexadecimal number. So
a run never overwrites the reports of another, and the names sort by time.

The parent directory is controlled by the `--report-dir` flag (default:
`reports/`).

## JSON format (`octane.json`)

The JSON report is the canonical machine-readable record of a run. It is
written with 2-space indentation and uses `schemaVersion: 1`.

### Top-level fields

| Field           | Type    | Description                                                                     |
|-----------------|---------|---------------------------------------------------------------------------------|
| `schemaVersion` | integer | Always `1`. New fields do not change it.                                        |
| `octaneVersion` | string  | Version of the `octane` binary; `"dev"` in local builds.                        |
| `runId`         | string  | Id of this run, unique, and later for a later run.                              |
| `suite`         | string  | Name of the test suite.                                                         |
| `connection`    | string  | Name of the connection profile; omitted without one.                            |
| `target`        | string  | The CSMS: the connection profile, or the scheme and host of its address.        |
| `shard`         | string  | The shard, such as `"1/4"`; omitted when the run had all stories.               |
| `ocppVersions`  | array   | The OCPP versions of the stories, sorted.                                       |
| `startedAt`     | string  | RFC 3339 time when the run began.                                               |
| `finishedAt`    | string  | RFC 3339 time when the run ended.                                               |
| `durationMs`    | integer | Duration of the run in milliseconds.                                            |
| `summary`       | object  | The counts, see below.                                                          |
| `scores`        | array   | The score of this run for each OCPP version (ADR 0034), from its stories alone. |
| `stories`       | array   | One entry for each story, sorted by `(testId, scopeKey)`.                       |

### `summary` object

| Field         | Type    | Description                                                                                      |
|---------------|---------|--------------------------------------------------------------------------------------------------|
| `total`       | integer | Stories in the resolved dependency graph.                                                        |
| `passed`      | integer | Stories that passed.                                                                             |
| `failed`      | integer | Stories that failed, `errors` included.                                                          |
| `errors`      | integer | Failed stories whose test setup is wrong. They say nothing about the CSMS.                       |
| `skipped`     | integer | Stories skipped: a prerequisite failed or was skipped, or a step cannot run against this CSMS (ADR 0026). |
| `cacheHits`   | integer | Stories served from the result cache.                                                            |
| `cacheMisses` | integer | Stories that the result cache did not hold.                                                      |
| `passRate`    | number  | Percentage of all stories that passed, rounded down to one decimal. Only a run in which every story passed has `100`. |

### `scores` array entries

`ocppVersion`, `formulaVersion`, `score` (0 to 1000), `grade`, `couldReach`,
`stories` and `storySet`, as `octane score --format json` gives them. A run of a few
stories rates those stories only. Compare two scores only when their `storySet` is
the same.

### `stories` array entries

| Field          | Type    | Description                                                                        |
|----------------|---------|------------------------------------------------------------------------------------|
| `testId`       | string  | Stable snake_case id of the story.                                                 |
| `name`         | string  | Name of the story for people.                                                      |
| `scopeKey`     | string  | Execution scope: the handle of the station, or the run id.                         |
| `ocppVersion`  | string  | OCPP version that the story declares.                                              |
| `specRef`      | string  | `Spec-Ref` of the story; omitted for a helper story.                               |
| `category`     | string  | Area of the specification, such as `"Smart charging"`; `"Helper"` without a `Spec-Ref`. |
| `tags`         | array   | Tags of the story.                                                                 |
| `status`       | string  | `"passed"`, `"failed"`, or `"skipped"`.                                            |
| `failure`      | string  | `"wire"`, `"setup"` or `"skip"`: why the story failed. See below.                  |
| `skip`         | object  | The recorded skip (ADR 0038): `reason`, `by` and `at`. Omitted without one.        |
| `cacheStatus`  | string  | `"hit-pass"`, `"hit-skip"`, `"miss"`, or `"bypassed"`.                             |
| `startedAt`    | string  | RFC 3339 start time.                                                               |
| `finishedAt`   | string  | RFC 3339 end time.                                                                 |
| `durationMs`   | integer | Duration in milliseconds.                                                          |
| `findings`     | array   | Diagnostic messages, sorted by `(severity desc, message asc)`.                     |
| `tracePresent` | boolean | `true` when the report has the wire trace of the story.                            |
| `trace`        | object  | The OCPP-J frames; omitted when `tracePresent` is `false`.                         |
| `cause`        | string  | Prerequisite that kept the story from running; omitted otherwise.                  |
| `causeChain`   | array   | All prerequisites that failed or were skipped, up to the first one.                |

A finding has a `message`, a `severity`, and `requirements`: the list of
requirements that the CSMS broke, such as `["M01.FR.07"]` or
`["OCPP 1.6 section 4.2"]`. The field is absent when the CSMS broke none: the setup
was wrong, or an earlier step failed and this step had nothing to check
(ADR 0042).

### Example

A run of two stories. One passed, and one failed.

```json
{
  "schemaVersion": 1,
  "octaneVersion": "0.3.1",
  "runId": "18aa2b5f1c0d4e00",
  "suite": "OCTANE Conformance",
  "target": "wss://csms.example.com",
  "ocppVersions": ["1.6"],
  "startedAt": "2026-04-27T08:00:00Z",
  "finishedAt": "2026-04-27T08:00:04Z",
  "durationMs": 4011,
  "summary": {
    "total": 2,
    "passed": 1,
    "failed": 1,
    "errors": 0,
    "skipped": 0,
    "cacheHits": 0,
    "cacheMisses": 2,
    "passRate": 50
  },
  "stories": [
    {
      "testId": "station_boot_accepted",
      "name": "Station boot is accepted",
      "scopeKey": "CP01",
      "ocppVersion": "1.6",
      "specRef": "OCPP 1.6 §4.2 Boot Notification",
      "category": "Core",
      "status": "passed",
      "cacheStatus": "miss",
      "startedAt": "2026-04-27T08:00:00Z",
      "finishedAt": "2026-04-27T08:00:01Z",
      "durationMs": 1024,
      "findings": [],
      "tracePresent": true,
      "trace": {
        "frames": [
          [2, "abc123", "BootNotification", {"chargePointModel": "ModelX", "chargePointVendor": "VendorY"}],
          [3, "abc123", {"currentTime": "2026-04-27T08:00:00Z", "interval": 300, "status": "Accepted"}]
        ]
      }
    },
    {
      "testId": "connector_reservation_accepted",
      "name": "Connector reservation is accepted",
      "scopeKey": "CP01",
      "ocppVersion": "1.6",
      "specRef": "OCPP 1.6 §5.13 Reserve Now",
      "category": "Reservation",
      "status": "failed",
      "failure": "wire",
      "cacheStatus": "miss",
      "startedAt": "2026-04-27T08:00:01Z",
      "finishedAt": "2026-04-27T08:00:04Z",
      "durationMs": 2987,
      "findings": [
        {
          "message": "step \"the CSMS sends ReserveNow ...\": OCPP 1.6 section 5.13: no ReserveNow within 30s",
          "severity": "error",
          "requirements": ["OCPP 1.6 section 5.13"]
        }
      ],
      "tracePresent": false
    }
  ]
}
```

`failure` is the class of the first step that failed:

- `"wire"`: the wire showed something that the specification does not allow, or
  missed something that it requires.
- `"setup"`: the test setup is wrong, for example a control adapter that cannot
  be reached. It says nothing about the CSMS.
- `"skip"`: a person decided not to run the story (ADR 0038).

A skipped story has it when a failure is the reason: the class of the
prerequisite that failed, or `"setup"` when the run was stopped. Without it, the
story could not run against this CSMS.

## JUnit XML (`junit.xml`)

GitLab, Jenkins and Azure DevOps show this file as test results, and GitHub
Actions does with an action.
[docs/integrations/junit.md](../integrations/junit.md) has the configuration.

| JUnit                                    | OCTANE                                                      |
|------------------------------------------|-------------------------------------------------------------|
| `testsuites@name`                        | Name of the test suite                                      |
| `testsuite@name`                         | `OCPP 1.6`, with the shard when there is one                |
| `testsuite/properties`                   | The facts about the run, `octane.*` and `ocpp.version`      |
| `testcase@classname`                     | OCPP version and category: `OCPP 1.6.Core`                  |
| `testcase@name`                          | Id and scope of the story: `boot_accepted (CP01)`           |
| `testcase@time`                          | Duration in seconds                                         |
| `failure`, `type="wire"`                 | The CSMS failed the story                                   |
| `failure`, `type="skip"`                 | A person decided to skip the story (ADR 0038)               |
| `error`, `type="setup"` and `system-err` | The test setup is wrong                                     |
| `skipped`                                | A prerequisite failed, or the story cannot run              |
| `system-out`                             | Name, `Spec-Ref`, requirements that the CSMS broke (ADR 0042), tags, times, cache status, cause, findings |

The class and the name of a story are the same in every run and in every shard, so
a CI system can show the history of a story. The scope of a story that runs once
in each run is `run`.

The file has no wire traces. They are in `octane.json`, `output.xml` and
`report.html`.

## Robot Framework XML (`output.xml`)

The `output.xml` file conforms to the Robot Framework 7.x output schema. It
can be consumed by any tool in the Robot Framework ecosystem, including:

- `rebot` — the Robot Framework log/report post-processor
- Robot Framework listeners and result libraries
- CI plugins for Jenkins, GitLab, and GitHub that understand RF output

Each OCTANE story becomes a `<test>` element inside a single `<suite>`. Wire
trace frames are emitted as `<kw name="trace.frame">` elements within the
test. Story findings are the text of the test `<status>`, one per line, and
each is also a `<msg>` in a `<kw name="findings">` element; findings with
severity `"error"` use level `ERROR`, all others use `WARN`. The file
follows version 5 of the schema (ADR 0024).

OCTANE status values map to Robot Framework statuses as follows:

| OCTANE status | Robot Framework status |
|---------------|------------------------|
| `passed`      | `PASS`                 |
| `failed`      | `FAIL`                 |
| `skipped`     | `SKIP`                 |
| any other     | `NOT RUN`              |

For end-to-end usage with `rebot`, see
[`docs/integrations/robot-framework.md`](../integrations/robot-framework.md).

## HTML (`report.html`)

One file that opens in a browser from a disk, a mail or the artifacts of a CI job. It
runs no script and loads nothing. It has the score, a filter for the outcome, and the
stories in groups: the OCPP version and the category. Each story opens to its facts,
its findings and its OCPP messages. A group with a story that did not pass is open.

Jenkins shows the page without its style, because of its Content Security Policy.
Everything but the filter still works there.

## Markdown (`report.md`)

A short report for the summary of a CI job or a comment on a pull request: the
counts for each category, and the stories that failed, that have a wrong setup and
that were skipped. Each list has at most 25 stories, and says how many it leaves out.
So the file fits in a GitHub comment. The OCTANE action adds it to the summary of the
job.

## CSV (`report.csv`)

One row for each story, in UTF-8, with a header. The names of the columns are those of
`octane.json`; the facts about the run have `run` in front where a story has the same
name:

`schemaVersion`, `octaneVersion`, `runId`, `suite`, `target`, `shard`, `runStartedAt`,
`runFinishedAt`, `runDurationMs`, `ocppVersion`, `category`, `testId`, `scope`, `name`,
`specRef`, `tags`, `status`, `failure`, `reason`, `startedAt`, `finishedAt`,
`durationMs`, `cacheStatus`, `cause`, `causeChain`, `requirements`, `findings`.

A list has `; ` between its values, and `findings` has one finding on each line. New
columns go to the end. A cell that starts with `=`, `+`, `-` or `@` gets an apostrophe
in front, so a spreadsheet does not run it as a formula.

## Suppressing traces on passing stories

The `--no-trace-on-pass` flag instructs OCTANE to omit wire trace data for
stories that pass. When this flag is set:

- `tracePresent` is `false` for every passing story.
- The `trace` field is absent from passing story objects.
- Failing and skipped stories are unaffected; their traces are always included
  when trace capture is active.

This flag is useful in CI environments where report storage is constrained and
debugging information is only needed for failures.

```sh
octane run --stories scenarios/v16 --no-trace-on-pass
```

## Redaction

OCTANE removes credentials before it writes any format, so all files have the same
text. A removed value is `<redacted>`.

- **Payloads:** the fields that hold a credential, such as `idToken` and `password`,
  and the value of a setting that is one: `AuthorizationKey` of OCPP 1.6 and
  `BasicAuthPassword` of OCPP 2.x.
- **Findings and reasons:** the user and the password of an address, the
  credentials after `Basic` and `Bearer`, JSON Web Tokens, and the same payload
  fields when a message quotes them.
- **Address of the CSMS:** `target` has the scheme and the host, never the path, the
  query or the user.

The values of `--values-file` are not credentials for OCTANE, and are in the
reports: use test values only.

### Auth block redaction

Every field in a connection profile `auth` block is treated as a credential.
All values are replaced with the literal string `<redacted>` regardless of the
key name. The deny-by-default policy means no allow-list is required; operators
do not need to enumerate credential field names.

### HTTP header redaction

The following HTTP headers are redacted wherever they appear in captured
frames:

| Header name           |
|-----------------------|
| `Authorization`       |
| `Cookie`              |
| `Set-Cookie`          |
| `X-Api-Key`           |
| `Proxy-Authorization` |

Header name matching is case-insensitive. Any header not in this list passes
through unmodified.

Redacted values are replaced with `<redacted>`.
