# robotxml

```go
import "github.com/evcorehq/octane/pkg/report/robotxml"
```

Package robotxml implements the Robot Framework output.xml emitter for OCTANE
run reports.

Tools that read the results of Robot Framework, such as rebot and the CI plugins
for it, can read this file. Each story is a test. The messages of the story, and
its findings, are the keywords of that test.

## Example

Write output.xml for the tools of Robot Framework. A program gets the Report
from model.FromRunner. This one has a story that failed.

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

var out strings.Builder

err := robotxml.Write(&out, report)
if err != nil {
    fmt.Println(err)

    return
}

fmt.Println(strings.Contains(out.String(), "chargepoint_boot_accepted"))
```

Output:

```text
true
```

## Reference

| Name | What it is |
| --- | --- |
| [`Write`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/report/robotxml#Write) | Write writes rep to out as a Robot Framework 7.x output.xml (schema version 5, ADR 0024). |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/octane/pkg/report/robotxml).
This package is part of [`octane`](../../../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._
