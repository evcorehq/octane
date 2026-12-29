# json

```go
import "github.com/evcorehq/octane/pkg/report/json"
```

Package reportjson writes octane.json, the native report of OCTANE. [Write]
turns a [model.Report] into byte-deterministic JSON.

It is the format for programs, and the commands of OCTANE that read an earlier
run read this file. Its times are in seconds and its durations in milliseconds,
so a short duration can read 0. The member schemaVersion changes when a reader
has to change.

## Example

Write octane.json, and read a value from it. A program gets the Report from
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

var out bytes.Buffer

err := reportjson.Write(&out, report)
if err != nil {
    fmt.Println(err)

    return
}

var read struct {
    Summary map[string]any `json:"summary"`
}

err = json.Unmarshal(out.Bytes(), &read)
fmt.Println(read.Summary["failed"], err)
```

Output:

```text
1 <nil>
```

## Reference

| Name | What it is |
| --- | --- |
| [`Write`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/report/json#Write) | Write writes rep to out as JSON with 2-space indentation. |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/octane/pkg/report/json).
This package is part of [`octane`](../../../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._

[Write]: https://pkg.go.dev/github.com/evcorehq/octane/pkg/report/json#Write
[model.Report]: https://pkg.go.dev/github.com/evcorehq/octane/pkg/report/model#Report
