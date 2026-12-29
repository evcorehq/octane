# report

```go
import "github.com/evcorehq/octane/pkg/report"
```

Package report writes the reports of a run (ADR 0043). Each format has its own
package with one function, and each function reads the same [model.Report], so
all files of a run agree. A new format is one package and one line in [Formats].

## Example

Choose the formats of a run by name. octane.json is always one of them, because
other commands read it. WriteFiles then writes the files.

```go
formats, err := report.Select([]string{"junit"})
if err != nil {
    fmt.Println(err)

    return
}

for _, format := range formats {
    fmt.Println(format.Name, format.File)
}

_, err = report.Select([]string{"pdf"})
fmt.Println(err)
```

Output:

```text
json octane.json
junit junit.xml
unknown report format: "pdf", want json, junit, robot, html, markdown, csv or all
```

## Reference

| Name | What it is |
| --- | --- |
| [`DefaultFormats`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/report#DefaultFormats) | DefaultFormats returns the names of the formats that a run writes when nobody selects any. |
| [`WriteFiles`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/report#WriteFiles) | WriteFiles writes rep to dir, one file for each format. |
| [`Format`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/report#Format) | Format is a kind of report. |
| [`Formats`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/report#Formats) | Formats returns every format, octane.json first. |
| [`Select`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/report#Select) | Select returns the formats with these names. |
| [`ErrFormat`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/report#ErrFormat) | ErrFormat is returned for a format that OCTANE does not know. |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/octane/pkg/report).
This package is part of [`octane`](../../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._

[Formats]: https://pkg.go.dev/github.com/evcorehq/octane/pkg/report#Formats
[model.Report]: https://pkg.go.dev/github.com/evcorehq/octane/pkg/report/model#Report
