# markdown

```go
import "github.com/evcorehq/octane/pkg/report/markdown"
```

Package markdown writes report.md, a short report for the summary of a CI job or
a comment on a pull request (ADR 0043). It lists the stories that did not pass.
The other reports have the rest.

A message can hold text of the CSMS. So each text that does not come from OCTANE
is in a code span, where it can make no link, no image and no mention.

## Example

Write the summary for a pull request. A program gets the Report from
model.FromRunner. This one has a story that failed.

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

err := markdown.Write(os.Stdout, report)
if err != nil {
    fmt.Println(err)
}
```

Output:

```text
# OCTANE conformance report

**0 of 1 stories passed (0.0%).** Failed: 1. Setup errors: 0. Skipped: 0.

## Results

| OCPP | Category | Passed | Failed | Setup errors | Skipped | Total |
| --- | --- | ---: | ---: | ---: | ---: | ---: |
| 1.6 | Provisioning | 0 | 1 | 0 | 0 | 1 |

## Failed

- `chargepoint_boot_accepted (CP01)`, OCPP 1.6, `OCPP-J 1.6 -4.2 BootNotification`\
  `no answer within 30 seconds`

## Run

- CSMS: `ws://localhost:8080`
- Test suite: `smoke`
- OCTANE: `v0.4.0`
- Run id: `run-1`
- Started: `2026-01-01T00:00:00Z`
- Finished: `2026-01-01T00:00:01Z`
- Duration: `1s`
- Cache: hits 0, misses 0
```

## Reference

| Name | What it is |
| --- | --- |
| [`Write`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/report/markdown#Write) | Write writes rep to out as GitHub Flavored Markdown. |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/octane/pkg/report/markdown).
This package is part of [`octane`](../../../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._
