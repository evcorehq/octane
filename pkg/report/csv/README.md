# csv

```go
import "github.com/evcorehq/octane/pkg/report/csv"
```

Package reportcsv writes report.csv, one row for each story, for a spreadsheet
or another program (ADR 0043). Each row has the facts about its run, so the
files of several runs and shards can be put together.

The first row has the names of the columns. A cell that a spreadsheet could read
as a formula is made plain text.

## Example

Write the rows of a run. A program gets the Report from model.FromRunner. This
one has a story that failed.

```go
start := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)
report := &model.Report{
    SchemaVersion: 1,
    OctaneVersion: "v0.4.0",
    RunID:         "run-1",
    Suite:         "smoke",
    Target:        "ws://localhost:8080",
    OCPPVersions:  []string{"1.6"},
    StartedAt:     start,
    FinishedAt:    start.Add(time.Second),
    Summary: model.Summary{
        Total: 1, Failed: 1,
    },
    Stories: []model.StoryReport{{
        TestID:      "chargepoint_boot_accepted",
        Name:        "The CSMS accepts a charge point",
        ScopeKey:    "CP01",
        Scope:       "CP01",
        OCPPVersion: "1.6",
        SpecRef:     "OCPP-J 1.6 -4.2 BootNotification",
        Category:    "Provisioning",
        Status:      model.StatusFailed,
        Failure:     "wire",
        CacheStatus: "miss",
        StartedAt:   start,
        FinishedAt:  start.Add(time.Second),
        Findings: []model.Finding{{
            Message:  "no answer within 30 seconds",
            Severity: model.SeverityError,
        }},
    }},
}

err := reportcsv.Write(os.Stdout, report)
if err != nil {
    fmt.Println(err)
}
```

Output:

```text
schemaVersion,octaneVersion,runId,suite,target,shard,runStartedAt,runFinishedAt,runDurationMs,ocppVersion,category,testId,scope,name,specRef,tags,status,failure,reason,startedAt,finishedAt,durationMs,cacheStatus,cause,causeChain,requirements,findings
1,v0.4.0,run-1,smoke,ws://localhost:8080,,2026-01-01T00:00:00Z,2026-01-01T00:00:01Z,1000,1.6,Provisioning,chargepoint_boot_accepted,CP01,The CSMS accepts a charge point,OCPP-J 1.6 -4.2 BootNotification,,failed,wire,no answer within 30 seconds,2026-01-01T00:00:00Z,2026-01-01T00:00:01Z,1000,miss,,,,error: no answer within 30 seconds
```

## Reference

| Name | What it is |
| --- | --- |
| [`Write`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/report/csv#Write) | Write writes rep to out as CSV (RFC 4180, with a header). |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/octane/pkg/report/csv).
This package is part of [`octane`](../../../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._
