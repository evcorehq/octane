# ADR 0026: An Operator Step the Adapter Cannot Do Skips the Story

- **Status:** Accepted
- **Date:** 2026-12-21
- **Deciders:** Project maintainer, Architect
- **Constitution principles touched:** XI (Conformance Is Verified On
  the Wire) — kept; XII (Scenarios Are Declarative) — kept
- **Amends:** ADR 0021, section 2 ("The verdict stays wire-only"),
  and `ARCHITECTURE.md` section 8 ("Failure propagation")
- **Amended by:** ADR 0034 (`502 csms_refused` is no setup failure)

## Context

ADR 0021 lets an operator step call a control adapter, for example
"the operator asks the CSMS to send ReserveNow to station CP01". An
adapter answers `501 not_supported` when it cannot do the operation,
the value or the OCPP version for the CSMS it drives. CitrineOS, for
example, may have no operator API for a command that OCPP 1.6 defines.

ADR 0021 section 2 ends such a story as `failed`. That is wrong in two
ways:

- `failed` is a conformance verdict. The CSMS never showed the
  behaviour on the wire, so OCTANE has no evidence either way
  (principle XI).
- A run against a CSMS whose adapter lacks one operation reports
  failures that no change to the CSMS's OCPP behaviour can fix. The
  failure count stops meaning "the CSMS breaks OCPP 1.6".

The test case is not run, not failed: it cannot run against this CSMS
with this adapter.

## Decision

### 1. A step that cannot run ends the story as skipped

When a control call answers `501` (any error code in the body), the
operator step returns an error that wraps `api.ErrNotSupported`.
`control.Error` matches it with `errors.Is`, so every operator keyword
gets this through its existing `%w` wrap; no keyword needs a change.

The runner then:

1. records a finding with severity `warning` and the text
   `step "<step>": cannot run against this CSMS: <control error>`,
   which names the operation, the HTTP status and the adapter's
   message;
2. stops the story's remaining Background, Setup and Scenario steps,
   because they depend on the operator action;
3. still runs Teardown (best effort, as for any story);
4. ends the story as `skipped`, with an empty `Cause`.

A story that has already failed a step before the operator step stays
`failed`: that failure is wire evidence.

### 2. Dependents

A skipped story never satisfies its dependents, like a failed one. The
scheduler skips every dependent of such a story, with the story as
`Cause` and the finding `skipped: prerequisite <id> was skipped`. A
cached skip still counts as passing for its dependents, as before.

### 3. Exit code and reports

`skipped` already exists in every report format (JSON, Robot XML) and
in the run summary. A skipped story does not make `octane run` exit
with code 1. A run whose only problems are steps that cannot run
against the CSMS exits `0`, and its summary shows them as skipped.

### 4. Only 501

Other adapter errors stay setup failures, as ADR 0021 says: `400`,
`401`, `404`, `502` and `503` mean the rig or the CSMS is wrong, and a
person must look. Only `501` says "this CSMS cannot be tested this
way".

### 5. These results are not cached

The cache stores only passed and failed results, so a story skipped
for this reason runs again next time. An adapter that gains the
operation is picked up at once.

## Consequences

### Positive

- `failed` keeps one meaning: the wire showed a breach of the spec.
- The reason "cannot run against this CSMS" is in the report, next to
  the adapter's own message, so a reader can see which operator API is
  missing.
- No keyword, story or report format changes.

### Negative

- `skipped` now has two causes. A reader tells them apart by `Cause`
  (a prerequisite id, or empty) and by the finding text.
- A CI job that treats a zero exit code as "all of OCPP 1.6 passes" is
  wrong when stories are skipped. It must read the summary.

### Neutral

- Without a control endpoint, operator steps log the action for a
  person and pass, as before (ADR 0021 section 4).

## Alternatives considered

- **A new status `not-run`.** Clearer, but it changes the result
  model, both report formats, the compare command and the cache. The
  skip status with an empty `Cause` and a clear finding gives the same
  information at a fraction of the cost. If readers confuse the two
  causes of `skipped`, a later ADR can split them.
- **Keep `failed` (ADR 0021 as written).** Rejected for the reasons in
  Context.
- **Let stories declare which operations they need, and skip them
  before they start.** It needs a read operation on the control
  contract, which ADR 0021 forbids, or a list per CSMS, which breaks
  principle XII.

## References

- ADR 0015: dependency graph and skip propagation
- ADR 0021: control contract for operator steps, sections 2 and 5
- `pkg/keywords/api` (`ErrNotSupported`), `pkg/control` (`Error.Is`),
  `pkg/runner` (`runSteps`, `propagateFailures`)
