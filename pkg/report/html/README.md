# html

```go
import "github.com/evcorehq/octane/pkg/report/html"
```

Package html writes report.html, the report for people (ADR 0043). It is one
file without scripts and without links to other files, so it opens from a disk,
a mail or the artifacts of a CI job.

The command octane run writes it with --report-format html. A program that has a
[model.Report] calls [Write].

## Example

Write the page for people. A program gets the Report from model.FromRunner. This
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

var out strings.Builder

err := html.Write(&out, report)
if err != nil {
    fmt.Println(err)

    return
}

fmt.Println(strings.Contains(out.String(), "The CSMS accepts a charge point"))
```

Output:

```text
true
```

## Reference

| Name | What it is |
| --- | --- |
| [`Write`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/report/html#Write) | Write writes rep to out as one HTML page. |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/octane/pkg/report/html).
This package is part of [`octane`](../../../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._

[Write]: https://pkg.go.dev/github.com/evcorehq/octane/pkg/report/html#Write
[model.Report]: https://pkg.go.dev/github.com/evcorehq/octane/pkg/report/model#Report
