# Reports

OCTANE writes two report files at the end of every `octane run` invocation.
Both files are placed under a run-specific subdirectory:

```txt
<report-dir>/<run-id>/
  octane.json   — OCTANE-native JSON report
  output.xml    — Robot Framework 7.x output.xml
```

The `run-id` is a [ULID](https://github.com/ulid/spec) generated at the start
of each run, so successive runs never overwrite one another.

The parent directory is controlled by the `--report-dir` flag (default:
`reports/`).

## JSON format (`octane.json`)

The JSON report is the canonical machine-readable record of a run. It is
written with 2-space indentation and uses `schemaVersion: 1`.

### Top-level fields

| Field            | Type    | Description                                                     |
|------------------|---------|-----------------------------------------------------------------|
| `schemaVersion` | integer | Always `1` for this generation of the report format.            |
| `octaneVersion` | string  | Version string of the `octane` binary; `"dev"` in local builds. |
| `runId`         | string  | ULID for this run.                                              |
| `startedAt`     | string  | RFC 3339 timestamp when the run began.                          |
| `finishedAt`    | string  | RFC 3339 timestamp when the run completed.                      |
| `summary`        | object  | Aggregate counts (see below).                                   |
| `stories`        | array   | Per-story results sorted by `(testId, scopeKey)`.             |

### `summary` object

| Field        | Type    | Description                                     |
|--------------|---------|-------------------------------------------------|
| `total`      | integer | Total stories in the resolved dependency graph. |
| `passed`     | integer | Stories that passed.                            |
| `failed`     | integer | Stories that failed.                            |
| `skipped`    | integer | Stories skipped: a prerequisite failed or was skipped, or a step cannot run against this CSMS (ADR 0026). |
| `cacheHits` | integer | Stories served from the result cache.           |

### `stories` array entries

| Field           | Type    | Description                                                        |
|-----------------|---------|--------------------------------------------------------------------|
| `testId`       | string  | Stable snake_case identifier of the story.                         |
| `scopeKey`     | string  | Execution scope instance (station handle or run-ID).               |
| `ocppVersion`  | string  | OCPP version declared by the story.                                |
| `specRef`       | string  | `Spec-Ref` of the story; omitted for a helper story.               |
| `status`        | string  | `"passed"`, `"failed"`, or `"skipped"`.                            |
| `failure`       | string  | `"wire"` or `"setup"`: why the story failed (ADR 0034). See below. |
| `cacheStatus`  | string  | `"hit-pass"`, `"hit-skip"`, `"miss"`, or `"bypassed"`.             |
| `startedAt`    | string  | RFC 3339 story start time.                                         |
| `finishedAt`   | string  | RFC 3339 story end time.                                           |
| `durationMs`   | integer | Execution duration in milliseconds.                                |
| `findings`      | array   | Diagnostic messages; sorted by `(severity desc, message asc)`.     |
| `tracePresent` | boolean | `true` when wire trace data was captured for this story.           |
| `trace`         | object  | Wire-level OCPP-J frames; omitted when `tracePresent` is `false`. |
| `cause`         | string  | Prerequisite whose failure triggered a skip (empty otherwise).     |
| `causeChain`   | array   | Transitive chain of prerequisite failures (empty otherwise).       |

A finding has a `message`, a `severity`, and `requirements`: the list of
requirements that the CSMS broke, such as `["M01.FR.07"]` or
`["OCPP 1.6 section 4.2"]`. The field is absent when the CSMS broke none: the setup
was wrong, or an earlier step failed and this step had nothing to check
(ADR 0042).

### Realistic example

The following shows a run with two stories: one that passed and one that
failed with a finding.

```json
{
  "schema_version": 1,
  "octane_version": "0.3.1",
  "run_id": "01HZQVG7KXABCDEF1234567890",
  "started_at": "2026-04-27T08:00:00Z",
  "finished_at": "2026-04-27T08:00:04Z",
  "summary": {
    "total": 2,
    "passed": 1,
    "failed": 1,
    "skipped": 0,
    "cache_hits": 0
  },
  "stories": [
    {
      "test_id": "station_boot_accepted",
      "scope_key": "ws://cs001.example.com:8080/ocpp",
      "ocpp_version": "1.6",
      "status": "passed",
      "cache_status": "miss",
      "started_at": "2026-04-27T08:00:00Z",
      "finished_at": "2026-04-27T08:00:01Z",
      "duration_ms": 1024,
      "findings": [],
      "trace_present": true,
      "trace": {
        "frames": [
          [2, "abc123", "BootNotification", {"chargePointModel": "ModelX", "chargePointVendor": "VendorY"}],
          [3, "abc123", "BootNotification", {"currentTime": "2026-04-27T08:00:00Z", "interval": 300, "status": "Accepted"}]
        ]
      }
    },
    {
      "test_id": "connector_reservation_faulted",
      "scope_key": "ws://cs001.example.com:8080/ocpp",
      "ocpp_version": "1.6",
      "status": "failed",
      "cache_status": "miss",
      "started_at": "2026-04-27T08:00:01Z",
      "finished_at": "2026-04-27T08:00:04Z",
      "duration_ms": 2987,
      "findings": [
        {
          "message": "step \"the CSMS sends ReserveNow ...\": OCPP 1.6 section 5.13: no ReserveNow within 30s",
          "severity": "error",
          "requirements": ["OCPP 1.6 section 5.13"]
        }
      ],
      "trace_present": true,
      "trace": {
        "frames": [
          [2, "def456", "ReserveNow", {"connectorId": 1, "expiryDate": "2026-04-27T09:00:00Z", "idTag": "TAG001", "reservationId": 1}],
          [3, "def456", "ReserveNow", {"status": "Faulted"}]
        ]
      }
    }
  ]
}
```

`failure` is the class of the first step that failed:

- `"wire"`: the wire showed something that the specification does not allow, or
  missed something that it requires.
- `"setup"`: the test setup is wrong, for example a control adapter that cannot
  be reached. It says nothing about the CSMS.

A skipped story has it when a failure is the reason: the class of the
prerequisite that failed, or `"setup"` when the run was stopped. Without it, the
story could not run against this CSMS.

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

## Suppressing traces on passing stories

The `--no-trace-on-pass` flag instructs OCTANE to omit wire trace data for
stories that pass. When this flag is set:

- `trace_present` is `false` for every passing story.
- The `trace` field is absent from passing story objects.
- Failing and skipped stories are unaffected; their traces are always included
  when trace capture is active.

This flag is useful in CI environments where report storage is constrained and
debugging information is only needed for failures.

```sh
octane run --stories scenarios/v16 --no-trace-on-pass
```

## Redaction

OCTANE applies deny-by-default redaction to all connection profile data that
appears in wire traces and report metadata.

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
