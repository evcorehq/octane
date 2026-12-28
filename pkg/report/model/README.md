# model

```go
import "github.com/evcorehq/octane/pkg/report/model"
```

Package model defines the in-memory representation of an OCTANE run result.
Every report format is written from a [Report] and nothing else, so the formats
always agree (ADR 0043). [FromRunner] makes it from a [runner.RunResult], and
hides the credentials. It is read-only after that.

## Example

Make the report of a run. The result comes from runner.Run. The report keeps the
scheme and the host of the CSMS, and leaves out the password.

```go
result := &runner.RunResult{
    RunID: "run-1",
    Stories: []runner.StoryResult{{
        TestID: "chargepoint_boot_accepted",
        Status: runner.StatusPassed,
    }},
    Summary: runner.Summary{Total: 1, Passed: 1},
}

report := model.FromRunner(result, model.Options{
    OctaneVersion: "v0.4.0",
    Endpoint:      "wss://user:secret@csms.example/ocpp",
})
fmt.Println(report.Target)
fmt.Println(report.Summary.Passed, "of", report.Summary.Total)
fmt.Println(report.Stories[0].TestID, report.Stories[0].Status)
```

Output:

```text
wss://csms.example
1 of 1
chargepoint_boot_accepted passed
```

## Options

| Field | Type | What it holds |
| --- | --- | --- |
| `OctaneVersion` | `string` | OctaneVersion is the version of OCTANE. Empty means "dev". |
| `Connection` | `string` | Connection is the name of the connection profile. It may be empty. |
| `Endpoint` | `string` | Endpoint is the address of the CSMS. The report holds its scheme and host only, and only when Connection is empty. |
| `Shard` | `string` | Shard is the part of the stories that the run had, such as "1/4". Empty means all of them. |
| `NoTraceOnPass` | `bool` | NoTraceOnPass leaves out the trace of the stories that passed. |

## Reference

| Name | What it is |
| --- | --- |
| [`Finding`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/report/model#Finding) | Finding is a single diagnostic message produced during story execution. |
| [`Frame`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/report/model#Frame) | Frame holds a single OCPP-J wire frame. |
| [`Group`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/report/model#Group) | Group holds the stories of one category in one OCPP version. |
| [`Options`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/report/model#Options) | Options holds what a report says about a run and runner.RunResult does not. |
| [`Report`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/report/model#Report) | Report is the top-level in-memory representation of an OCTANE run result. |
| [`FromRunner`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/report/model#FromRunner) | FromRunner projects a runner.RunResult into a model.Report. |
| [`Skip`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/report/model#Skip) | Skip is the decision of a person not to run a story. |
| [`StoryReport`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/report/model#StoryReport) | StoryReport captures the report data for a single story execution. |
| [`Summary`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/report/model#Summary) | Summary holds the aggregate counts for a completed run. |
| [`Trace`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/report/model#Trace) | Trace holds the raw wire-level I/O captured during a story's execution. |
| [`StatusPassed`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/report/model#StatusPassed) | The statuses of a story. |
| [`StatusFailed`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/report/model#StatusFailed) | The statuses of a story. |
| [`StatusSkipped`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/report/model#StatusSkipped) | The statuses of a story. |
| [`SeverityError`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/report/model#SeverityError) | The severities of a finding. |
| [`SeverityWarning`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/report/model#SeverityWarning) | The severities of a finding. |
| [`SeverityInfo`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/report/model#SeverityInfo) | The severities of a finding. |
| [`CategoryHelper`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/report/model#CategoryHelper) | CategoryHelper is that of a story without a Spec-Ref. |
| [`CategoryOther`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/report/model#CategoryOther) | CategoryOther is that of a Spec-Ref that OCTANE does not know. |
| [`OutcomeError`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/report/model#OutcomeError) | OutcomeError is the outcome of a story that failed because of the test setup. |
| [`ScopeRun`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/report/model#ScopeRun) | ScopeRun is the scope of a story that runs once in each run. |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/octane/pkg/report/model).
This package is part of [`octane`](../../../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `pkgreadme`._

[FromRunner]: https://pkg.go.dev/github.com/evcorehq/octane/pkg/report/model#FromRunner
[Report]: https://pkg.go.dev/github.com/evcorehq/octane/pkg/report/model#Report
[runner.RunResult]: https://pkg.go.dev/github.com/evcorehq/octane/pkg/runner#RunResult
