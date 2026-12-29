# junit

```go
import "github.com/evcorehq/octane/pkg/report/junit"
```

Package junit writes junit.xml, the report that CI systems read (ADR 0043).

The file has one \<testsuite> for each OCPP version and one \<testcase> for each
story. It keeps the strictest schema in use, that of the Jenkins xUnit plugin.
That schema allows no properties in a \<testcase>, so the facts about a story
are in \<system-out>.

## Example

Write the report for a CI system. A program gets the Report from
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

err := junit.Write(os.Stdout, report)
if err != nil {
    fmt.Println(err)
}
```

Output:

```text
<?xml version="1.0" encoding="UTF-8"?>
<testsuites name="smoke" tests="1" failures="1" errors="0" time="1.000">
  <testsuite name="OCPP 1.6" tests="1" failures="1" errors="0" skipped="0" time="1.000" timestamp="2026-01-01T00:00:00">
    <properties>
      <property name="octane.schemaVersion" value="1"></property>
      <property name="octane.version" value="v0.4.0"></property>
      <property name="octane.runId" value="run-1"></property>
      <property name="octane.startedAt" value="2026-01-01T00:00:00Z"></property>
      <property name="octane.finishedAt" value="2026-01-01T00:00:01Z"></property>
      <property name="octane.passRate" value="0.0"></property>
      <property name="octane.cacheHits" value="0"></property>
      <property name="octane.cacheMisses" value="0"></property>
      <property name="ocpp.version" value="1.6"></property>
      <property name="octane.target" value="ws://localhost:8080"></property>
    </properties>
    <testcase name="chargepoint_boot_accepted (CP01)" classname="OCPP 1.6.Provisioning" time="1.000">
      <failure message="no answer within 30 seconds" type="wire">no answer within 30 seconds</failure>
      <system-out>name: The CSMS accepts a charge point&#xA;specRef: OCPP-J 1.6 -4.2 BootNotification&#xA;startedAt: 2026-01-01T00:00:00Z&#xA;finishedAt: 2026-01-01T00:00:01Z&#xA;cache: miss&#xA;error: no answer within 30 seconds</system-out>
    </testcase>
  </testsuite>
</testsuites>
```

## Reference

| Name | What it is |
| --- | --- |
| [`Write`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/report/junit#Write) | Write writes rep to out as JUnit XML. |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/octane/pkg/report/junit).
This package is part of [`octane`](../../../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._
