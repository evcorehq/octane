# ADR 0024: Robot XML Follows Output Schema Version 5

- **Status:** Proposed
- **Date:** 2026-12-20
- **Deciders:** Project maintainer, Architect, Backend
- **Constitution principles touched:** II (Two Distribution Surfaces,
  One Engine), IV (Determinism), V (Stdlib-Heavy)
- **Amends:** ADR 0009, sections "Schema scope" and "Validation"

## Context

ADR 0009 decides that `output.xml` follows the Robot Framework 7.x
output schema, and that Robot Framework's own `rebot` must read it.
The emitter in `pkg/report/robotxml` did not keep that decision.
`rebot` 7.3.2 refuses the report of any run with a failed story:

```text
[ ERROR ] Reading XML source 'output.xml' failed:
Incompatible child element 'msg' for 'status'.
```

The consumer test of ADR 0009 was written, but it never ran against
`rebot` in CI, and it was skipped when the testing policy was adopted.

The schema of Robot Framework 7.x is `doc/schema/result.xsd` in the
Robot Framework repository, schema version 5. Checked with `xmllint`
against the file of tag `v7.3.2`, the old report breaks these rules:

| Rule of schema version 5 | What OCTANE wrote |
|--------------------------|-------------------|
| `<status>` holds text and attributes only (type `Status` is simple content) | `<msg>` children in `<status>` for the findings of a story |
| `<status>` has the attributes `status`, `start` (`xs:dateTime`) and `elapsed` (`xs:float`, seconds) | `starttime` and `endtime` in the form `YYYYMMDD HH:MM:SS.mmm`, the attributes of schema version 4 (Robot Framework 4 to 6) |
| `<msg>` requires `time` (`xs:dateTime`) and `level` | `<msg>` in `<kw name="trace.frame">` had neither |
| `<robot generated>` is an `xs:dateTime` | `YYYYMMDD HH:MM:SS.mmm` |
| `<statistics>`, when present, holds `<total>`, `<tag>` and `<suite>` | an empty `<statistics>` |

Only the first rule stops `rebot`: it still reads the attributes of
schema version 4. The other four make the file invalid against the
schema that ADR 0009 names, so a strict consumer may refuse it.

The fix changes a report format, so it needs this ADR (AGENTS.md
rule 2).

## Decision

`output.xml` is valid against schema version 5. The root element says
so: `<robot generator="octane/..." generated="..." rpa="false"
schemaversion="5">`.

### Findings

The findings of a story leave `<status>`:

- The text of the test's `<status>` is the finding messages, one per
  line, in report order. This is where Robot Framework puts the
  failure message of a test, and what `rebot`, Jenkins and the other
  consumers show beside a failed test. A story without findings has
  no status text.
- The test also gets one keyword, `<kw name="findings"
  owner="octane">`, after the wire frames. It holds one `<msg>` per
  finding, so the severity of each finding is kept: `level="ERROR"`
  for severity `error`, `level="WARN"` for any other. The `time` of
  each message is the time the story finished. The keyword's
  `<status>` has the status of its test. A story without findings has
  no such keyword.

```xml
<test id="s1-t2" name="tc_heartbeat (CP01)">
  <kw name="findings" owner="octane">
    <msg time="2024-01-15T10:00:20.000000" level="ERROR">heartbeat interval mismatch: got 600, want 300</msg>
    <status status="FAIL" start="2024-01-15T10:00:20.000000" elapsed="0.000000"></status>
  </kw>
  <status status="FAIL" start="2024-01-15T10:00:10.000000" elapsed="10.000000">heartbeat interval mismatch: got 600, want 300</status>
</test>
```

### Times

- `generated`, `start` and `time` have the form
  `YYYY-MM-DDTHH:MM:SS.ffffff`: ISO 8601 with microseconds and no
  zone, the form Robot Framework 7 writes. OCTANE writes UTC. No zone
  suffix is written, because `rebot` on Python older than 3.11 cannot
  parse one.
- `elapsed` is the time from start to finish in seconds with six
  decimals. A finish before the start gives `0.000000`.
- `starttime` and `endtime` are no longer written.

### Wire frames

`<kw name="trace.frame" owner="octane">` holds the frame in one
`<msg time="..." level="INFO">`, before the keyword's `<status>`. The
time is the start of the story, as before: the report model has no
time per frame.

### Statistics

`<statistics>` holds `<total>` with one `<stat pass fail skip>` named
`All Tests`, an empty `<tag>` (OCTANE has no tags) and `<suite>` with
one `<stat>` for the suite. A test that neither passed nor was
skipped counts as failed, as `rebot` counts it. Robot Framework does
not read this element; other consumers may.

### Removed

The `source=""` attribute of `<suite>`: it was always empty.

### Validation and tests

ADR 0009 asked for an `xmllint` step in CI against a vendored copy of
the schema. That step was never built, and this ADR replaces it:

- Unit tests in `pkg/report/robotxml/schema_test.go` check each rule
  of the table above on the document the emitter builds.
- The golden test pins the bytes of the report.
- The integration test `TestRebot_RobotXML` runs `rebot` 7.3.2 (image
  pinned by digest) on a report with a passed and a failed story. It
  fails when `rebot` cannot read the file, warns about it, or counts
  anything but one passed and one failed test.

No dependency is added: the emitter still uses `encoding/xml` only.

## Consequences

### Positive

- `rebot` 7 reads every report, also of a run with failed stories,
  and shows the findings as the failure message of the test.
- The file is valid against the schema that ADR 0009 names, so
  consumers that validate it accept it.

### Negative

- The format changes for every consumer. A tool that read `starttime`
  and `endtime`, or `<msg>` in `<status>`, must change. No such tool
  is known: `rebot` could not read a report with findings, and
  `report.json` is the contract (ADR 0009, "Neutral").
- Robot Framework 6 and older cannot read schema version 5. ADR 0009
  already pins Robot Framework 7.x.

### Neutral

- `report.json` does not change.
- A story with a status OCTANE does not know is still written as
  `NOT RUN`. Robot Framework has no such status for a test; `rebot`
  counts it as failed. The runner produces no such status today.
- The cause of a skipped story is still not in `output.xml`.

## Alternatives considered

- **Move only the findings and keep `starttime` and `endtime`.**
  `rebot` 7 would read the file, since it accepts the attributes of
  schema version 4. Rejected: the file would still be invalid against
  the schema ADR 0009 names, and Robot Framework may drop the old
  attributes in a later release.
- **Status text only, no findings keyword.** Rejected: the severity
  of each finding would be lost.
- **`<msg>` directly in `<test>`.** The schema of 7.3 allows it.
  Rejected: older 7.x releases do not expect messages there, and a
  keyword is read by all of them.
- **Vendor `result.xsd` and run `xmllint` in the tests.** Rejected
  for now: it adds a binary the Go tests would need, and `rebot`
  itself is the consumer ADR 0009 cares about. The unit tests name
  the schema rules.

## References

- ADR 0009 (Robot Framework `output.xml` compatibility)
- Robot Framework output schema, version 5:
  <https://github.com/robotframework/robotframework/blob/v7.3.2/doc/schema/result.xsd>
- `docs/testing.md`, section "This repository"
