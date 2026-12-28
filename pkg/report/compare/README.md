# compare

```go
import "github.com/evcorehq/octane/pkg/report/compare"
```

Package compare compares two OCTANE JSON run reports (octane.json).

Use it to check that two CSMSes, or two versions of one CSMS, behave the same on
the wire for the same stories. Two reports match when, for every story (test id
and scope key):

- the story is in both reports;
- the story has the same status;
- the wire traces hold the same message sequence: the same message type and
  action at each position;
- each CALLRESULT answers the same CALL, and each CALLERROR and CALLRESULTERROR
  carries the same error code;
- the payloads are equal once free values are removed.

Free values are the values a CSMS may choose freely, so they differ from run to
run and between CSMSes:

- message ids (OCPP-J 1.6, section 4.1.4). Compare replaces each id by its order
  of first use in the trace, so it still checks which CALLRESULT answers which
  CALL;
- timestamps: every string that is an RFC 3339 date-time;
- transaction ids. The Central System picks the transactionId, and the same
  value must come back in later messages (OCPP 1.6 sections 5.12, 6.35). Compare
  replaces each value by its order of first use in the trace, so a message with
  the wrong transaction id still differs;
- the field interval, and any field named in [Options.IgnoreFields]. Compare
  checks that the field is present in both payloads, not its value;
- the error description and error details of a CALLERROR, which OCPP-J 1.6,
  section 4.2.3, leaves to the implementation.

Compare reads every frame with the OCPP-J module of the OCPP version of the
story (ADR 0020). A frame that is not a valid OCPP-J message is compared byte
for byte.

A report written with --no-trace-on-pass has no trace for passed stories.
Compare then checks the status only, and reports a difference when one report
has a trace for a story and the other has not.

## Example

ExampleCompare compares a CitrineOS run with another CSMS's run of the same
story. The message ids, the timestamps and the interval differ, so they are
ignored; the BootNotification status differs, so it is reported.

```go
base := []byte(`{"schemaVersion": 1, "stories": [{
    "testId": "boot_notification_accepted", "scopeKey": "CP01",
    "status": "passed", "tracePresent": true, "trace": {"frames": [
        [2, "1", "BootNotification", {"chargePointModel": "M", "chargePointVendor": "V"}],
        [3, "1", {"currentTime": "2026-12-20T10:00:00Z", "interval": 300, "status": "Accepted"}]
    ]}}]}`)

other := []byte(`{"schemaVersion": 1, "stories": [{
    "testId": "boot_notification_accepted", "scopeKey": "CP01",
    "status": "passed", "tracePresent": true, "trace": {"frames": [
        [2, "a7", "BootNotification", {"chargePointModel": "M", "chargePointVendor": "V"}],
        [3, "a7", {"currentTime": "2026-12-21T08:30:00Z", "interval": 60, "status": "Pending"}]
    ]}}]}`)

diffs, err := compare.Compare(base, other, compare.Options{})
if err != nil {
    fmt.Println(err)

    return
}

for _, diff := range diffs {
    fmt.Println(diff)
}
```

Output:

```text
boot_notification_accepted/CP01: frame 2: CALLRESULT BootNotification: payload.status is "Accepted" in base, "Pending" in other
```

## Options

| Field | Type | What it holds |
| --- | --- | --- |
| `IgnoreFields` | `[]string` | IgnoreFields names more payload fields whose value is free, on top of interval. Naming transactionId turns off its first-use check. Compare checks that such a field is present in both payloads, not its value. A name matches the field at any depth. |

## Reference

| Name | What it is |
| --- | --- |
| [`Difference`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/report/compare#Difference) | Difference is one way in which the other report differs from the base report. |
| [`Compare`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/report/compare#Compare) | Compare compares two octane.json reports and returns every difference, sorted by story. |
| [`Options`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/report/compare#Options) | Options changes what Compare treats as a free value. |
| [`ErrDuplicateStory`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/report/compare#ErrDuplicateStory) | ErrDuplicateStory is returned when a report has two results of one story. |
| [`ErrSameRun`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/report/compare#ErrSameRun) | ErrSameRun is returned by Compare for two reports of one run, which always match. |
| [`ErrSchemaVersion`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/report/compare#ErrSchemaVersion) | ErrSchemaVersion is returned when a report has a schema version that Compare does not read. |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/octane/pkg/report/compare).
This package is part of [`octane`](../../../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._

[Options.IgnoreFields]: https://pkg.go.dev/github.com/evcorehq/octane/pkg/report/compare#Options.IgnoreFields
