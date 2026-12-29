# score

```go
import "github.com/evcorehq/octane/pkg/score"
```

Package score rates a CSMS from the results of its runs (ADR 0034, ADR 0045).

An area of the specification counts by the share of its stories that passed in
every run. [Calculate] gives a CSMS one score from 0 to 1000: the mean of the
areas of OCPP 1.6, 2.0.1 and 2.1. A story that was skipped, or that no run has,
did not pass. So only a CSMS that passes every story gets 1000. The stories that
no run has come from the Catalog of [Options]. Without it, only the stories of
the runs count.

[Rank] says which of two CSMSs does better, or that they tie.

The package reads no files: the same results always give the same score.

## Example

The CSMS boots stations but refuses reservations.

```go
run := score.Run{
    {
        ID: "chargepoint_boot_accepted", OCPPVersion: "1.6",
        SpecRef: "OCPP-J 1.6 -4.2 BootNotification", Outcome: score.Passed,
    },
    {
        ID: "reservation_connector_accepted", OCPPVersion: "1.6",
        SpecRef: "OCPP-J 1.6 -5.13 ReserveNow", Outcome: score.Failed,
    },
}

report, err := score.Calculate([]score.Run{run}, score.Options{})
if err != nil {
    fmt.Println(err)

    return
}

version := report.Versions[0]
fmt.Printf("OCPP %s: %s\n", version.OCPPVersion, score.Percent(version.Score))

for _, area := range version.Areas {
    fmt.Println(area.Name, score.Percent(area.Score))
}
```

Output:

```text
OCPP 1.6: 50.0%
Core 100.0%
Reservation 0.0%
```

## Options

| Field | Type | What it holds |
| --- | --- | --- |
| `Catalog` | `[]Story` | Catalog holds the stories that the score expects. One that no run has counts as 0, like one that every run skipped. |
| `Certificates` | `[]Certificate` | Certificates holds the certificates to rate the CSMS for. |

## Reference

| Name | What it is |
| --- | --- |
| [`AreaName`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/score#AreaName) | AreaName returns the name of the area that the Spec-Ref of a story belongs to, such as "Smart charging". |
| [`IsRated`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/score#IsRated) | IsRated reports whether the Spec-Ref of result names a section or a use case that the score knows. |
| [`Percent`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/score#Percent) | Percent returns points from 0 to 1000 as a percentage. |
| [`AreaScore`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/score#AreaScore) | AreaScore says whether one area of the specification works. |
| [`Case`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/score#Case) | Case is one test case of a certificate. |
| [`Certificate`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/score#Certificate) | Certificate lists what a certificate asks of a CSMS. |
| [`CertificateScore`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/score#CertificateScore) | CertificateScore says how close a CSMS is to a certificate. |
| [`Options`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/score#Options) | Options change what Calculate does. |
| [`Outcome`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/score#Outcome) | Outcome is what one run says about a story. |
| [`OutcomeOf`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/score#OutcomeOf) | OutcomeOf returns what the status and the failure of a story in a report say. |
| [`Passed`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/score#Passed) | Passed means that the wire showed what the specification requires. |
| [`Absent`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/score#Absent) | Absent means that the story cannot run against this CSMS. |
| [`NotProven`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/score#NotProven) | NotProven means that a wrong test setup, or the failure of another story, kept the story from giving an answer. |
| [`Failed`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/score#Failed) | Failed means that the wire showed a failure. |
| [`Ranking`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/score#Ranking) | Ranking compares two CSMSs for one OCPP version, over the stories that both have a result for. |
| [`Rank`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/score#Rank) | Rank compares the CSMS that gave the runs first with the one that gave second, for each OCPP version that both have. |
| [`Report`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/score#Report) | Report is the score of a CSMS. |
| [`Calculate`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/score#Calculate) | Calculate returns the score of the CSMS that gave these runs. |
| [`Result`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/score#Result) | Result is the result of one story in one run. |
| [`Run`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/score#Run) | Run holds the results of one run. |
| [`Side`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/score#Side) | Side is what one of the two CSMSs passed. |
| [`Story`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/score#Story) | Story names a story that a CSMS can run. |
| [`VersionScore`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/score#VersionScore) | VersionScore is the part of one OCPP version. |
| [`Winner`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/score#Winner) | Winner says which CSMS ranks higher. |
| [`WinnerFirst`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/score#WinnerFirst) | The values of a Winner. |
| [`WinnerSecond`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/score#WinnerSecond) | The values of a Winner. |
| [`Tie`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/score#Tie) | The values of a Winner. |
| [`FormulaVersion`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/score#FormulaVersion) | FormulaVersion is the version of the formula. |
| [`PublishedRuns`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/score#PublishedRuns) | PublishedRuns is the number of runs that a published score needs. |
| [`ErrCertificate`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/score#ErrCertificate) | ErrCertificate is returned for a certificate of an OCPP version that does not exist. |
| [`ErrNoStory`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/score#ErrNoStory) | ErrNoStory is returned when no run has a story that counts. |
| [`ErrSpecRef`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/score#ErrSpecRef) | ErrSpecRef is returned for a story whose Spec-Ref names no section or use case that belongs to an area. |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/octane/pkg/score).
This package is part of [`octane`](../../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._

[Calculate]: https://pkg.go.dev/github.com/evcorehq/octane/pkg/score#Calculate
[Options]: https://pkg.go.dev/github.com/evcorehq/octane/pkg/score#Options
[Rank]: https://pkg.go.dev/github.com/evcorehq/octane/pkg/score#Rank
