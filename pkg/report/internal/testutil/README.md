# testutil

```go
import "github.com/evcorehq/octane/pkg/report/internal/testutil"
```

Only packages below `github.com/evcorehq/octane/pkg/report` can import this package.

Package testutil holds the run that the tests of every report format use, so
they all prove the same cases.

## Reference

| Name | What it is |
| --- | --- |
| [`At`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/report/internal/testutil#At) | At returns the time that is offset after the start of the sample run. |
| [`Empty`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/report/internal/testutil#Empty) | Empty returns the report of a run without stories. |
| [`Options`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/report/internal/testutil#Options) | Options returns the options of the sample report. |
| [`Report`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/report/internal/testutil#Report) | Report returns the report of the sample run. |
| [`Result`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/report/internal/testutil#Result) | Result returns the sample run. |
| [`Hostile`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/report/internal/testutil#Hostile) | Hostile is a finding with text that has a meaning in XML, HTML, Markdown and CSV, and a character that XML does not allow. |
| [`RunID`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/report/internal/testutil#RunID) | RunID is the id of the sample run. |
| [`Secrets`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/report/internal/testutil#Secrets) | Secrets holds every secret of the sample run. |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/octane/pkg/report/internal/testutil).
This package is part of [`octane`](../../../../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._
