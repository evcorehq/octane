# ADR 0022: Compare Two Run Reports on the Wire

- **Status:** Accepted
- **Date:** 2026-12-20
- **Amended:** 2026-12-26 — each frame is read with the OCPP-J module of the
  OCPP version of its story. SEND and CALLRESULTERROR (OCPP 2.1) are compared
  too.
- **Deciders:** Project maintainer, Architect, Backend
- **Constitution principles touched:** II (Two Distribution Surfaces,
  One Engine), III (Reference-Validated), IV (Determinism), V
  (Stdlib-Heavy), XI (Conformance Is Verified On the Wire)

## Context

The evcore OCPP engine must behave like CitrineOS, the pinned reference
CSMS, on every story where CitrineOS follows the specification. A green
run on both sides is not enough: two CSMSes can both pass a story and
still answer differently, for example with another status, a missing
optional field, or another message order.

The `octane.json` report (ADR 0009) already holds the status and the wire
trace of every story. Comparing two reports by hand is slow and error
prone, because values a CSMS may choose freely (message ids, timestamps,
transaction ids, heartbeat intervals) differ on every run.

## Decision

1. Add the package `pkg/report/compare` with one function,
   `Compare(base, other []byte, opts Options) ([]Difference, error)`.
   It reads two `octane.json` reports (schema version 1) and returns
   every difference, sorted by story.
2. Two reports match when, for every story (test id and scope key):
   - the story is in both reports and has the same status;
   - the traces hold the same message sequence: message type and action
     at each position;
   - each CALLRESULT or CALLERROR answers the same CALL, and each
     CALLERROR carries the same error code;
   - the payloads are equal once free values are removed.
3. Free values are ignored:
   - message ids (OCPP-J 1.6, section 4.1.4) are replaced by their order
     of first use, so the CALL a response answers is still checked;
   - every string that is an RFC 3339 date-time (the 1.6 `dateTime`);
   - transaction ids: the Central System picks the `transactionId` in
     StartTransaction.conf, and the same value must come back in
     MeterValues.req, StopTransaction.req and RemoteStopTransaction.req
     (OCPP 1.6 sections 5.12, 6.35). Like message ids, each value is
     replaced by its order of first use in the trace, so a message that
     carries the wrong transaction id still shows as a difference;
   - the field `interval`, chosen by the Central System and referred to
     by no other message; only its presence is compared;
   - the error description and error details of a CALLERROR, which
     OCPP-J 1.6, section 4.2.3, leaves to the implementation;
   - every field the caller names in `Options.IgnoreFields`.
4. For each story, compare reports the first differing frame only, then
   a frame-count difference when every shared frame matches. After a
   missing or extra frame, every later frame would differ too.
5. Frames are read with `Parse` of the OCPP-J module of the OCPP version of
   the story (`ocpp16j`, `ocpp201j` or `ocpp21j`), as ADR 0020, rule 3,
   requires. A story without a version is one of OCPP 1.6. A frame
   that is not a valid OCPP-J message is compared byte for byte, after
   removing JSON whitespace.
6. The CLI gains `octane compare <base-report> <other-report>` with a
   repeatable `--ignore-field` flag. Each argument is a file or a report
   directory. Exit codes: 0 match, 1 differ, 64 unreadable or invalid
   report.
7. The GitHub Action gains the input `compare-to` (a baseline report) and
   the output `compare-exit-code`, so both surfaces reach the same
   feature (principle II).

## Consequences

### Positive

- The engine can be checked against CitrineOS story by story, with the
  reason for each difference on one line.
- The comparison works on reports only. It never contacts a CSMS, so
  principle XI holds.
- Output is deterministic: differences are sorted and payload fields are
  visited in sorted order.

### Negative

- Every RFC 3339 string is free at any depth, including date-times a
  CSMS sets on purpose, such as `expiryDate` in `idTagInfo` or in
  ReserveNow. A wrong value there does not show as a difference.
- A free value that is not in the default list (for example a
  `reservationId` a CSMS picks) shows as a difference until the caller
  names it with `--ignore-field`.
- Reports written with `--no-trace-on-pass` carry no trace for passed
  stories; compare then checks the status only.
- `ocpp16j` becomes a direct dependency. ADR 0020 already approves it, so
  no new third-party dependency is added. `ocpp16types` and
  `ocpp16messages` come in as its dependencies and stay `// indirect`
  until OCTANE code imports them.

### Neutral

- Only the JSON report is read. The Robot XML report (ADR 0009) carries
  the same data and needs no second reader.
