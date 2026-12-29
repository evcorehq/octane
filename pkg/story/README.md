# story

```go
import "github.com/evcorehq/octane/pkg/story"
```

Package story parses .story DSL files into an abstract syntax tree. It is the
public entry point for the OCTANE story parser.

The grammar is defined in ADR 0006:

```text
story = meta_section background? setup? scenario+ teardown?
```

Parse is the only exported function; all other symbols in this package are
unexported helpers used by the section sub-parsers.

## Example

Read a story. An error has the line and a hint to correct it.

```go
const text = `Meta
    Name:      The station waits
    Id:        station_waits
    Tags:      helper
    Stations:  1
    Timeout:   10s

Scenario: Wait for nothing
    When  wait 0s
`

parsed, err := story.Parse("waits.story", []byte(text))
if err != nil {
    fmt.Println(err)

    return
}

fmt.Println(parsed.Meta.ID, parsed.Meta.Timeout)

for _, scenario := range parsed.Scenarios {
    for _, step := range scenario.Steps {
        fmt.Println(step.Position.Line, step.Text)
    }
}

_, err = story.Parse("empty.story", []byte("Meta\n    Name: No id\n"))

var missing *diag.MissingKeyError
if errors.As(err, &missing) {
    fmt.Println(missing)
}
```

Output:

```text
station_waits 10s
9 wait 0s
empty.story:1:1: missing required key "Id"; add 'Id: <snake_case_id>' to the Meta section
```

## Reference

| Name | What it is |
| --- | --- |
| [`Parse`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/story#Parse) | Parse parses a single .story file from its byte content. |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/octane/pkg/story).
This package is part of [`octane`](../../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._
