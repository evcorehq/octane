# tui

```go
import "github.com/evcorehq/octane/cmd/octane/internal/tui"
```

Only packages below `github.com/evcorehq/octane/cmd/octane` can import this package.

Package tui is the terminal interface of octane (ADR 0033). It lists the
stories, filters and runs them, and shows their steps and OCPP messages.

The interface is a view on package runner. The filters are those of
[runner.Filter], a run goes through the same function as "octane run", and the
results are those that the runner reports. The interface decides nothing, and
shows the command that does the same.

The screen has numbered panes, as lazygit. The side panes choose the story that
the other panes show. The keys of vim, the arrows and the mouse all work.

[Model] is a Bubble Tea model. Its Update takes one message, and a run goes on
in a command, so the screen never waits for a story.

## Config

| Field | Type | What it holds |
| --- | --- | --- |
| `Stories` | `[]runner.SelectedStory` | Stories are all stories, in the order of the list. |
| `Start` | `Request` | Start holds the filter, the version and the cache setting at the start. |
| `Skips` | `map[string]runner.Skip` | Skips holds the recorded skips at the start, by story id. |
| `Skip` | `func(ids []string, reason string) (map[string]runner.Skip, error)` | Skip records that stories are not to run, and Unskip that they are. Both return all recorded skips, in a new map. |
| `Unskip` | `func(ids []string) (map[string]runner.Skip, error)` |  |
| `Endpoint` | `string` | Endpoint is the address of the CSMS. Without one nothing can run. |
| `Run` | `func(ctx context.Context, request Request, observe func(runner.Event)) (string, error)` | Run runs stories, gives every event to observe, and writes the reports. It returns the directory of the reports. |
| `Command` | `func(request Request) string` | Command returns the command that does the same as a request. |
| `Reports` | `func() ([]string, error)` | Reports returns the paths of the earlier reports, the last one first. |
| `Open` | `func(path string) (Report, error)` | Open reads the report at a path. |
| `Score` | `func(path string) (string, error)` | Score returns the score of the CSMS from the report at a path, as text. |
| `Trend` | `func(width int) (string, error)` | Trend returns the chart of the earlier runs, as text of at most width cells. |
| `Report` | `string` | Report is the path of the report to show at the start, or empty. |

## Reference

| Name | What it is |
| --- | --- |
| [`Run`](https://pkg.go.dev/github.com/evcorehq/octane/cmd/octane/internal/tui#Run) | Run shows the interface until the user quits or ctx ends. |
| [`Config`](https://pkg.go.dev/github.com/evcorehq/octane/cmd/octane/internal/tui#Config) | Config is what the interface works with. |
| [`Model`](https://pkg.go.dev/github.com/evcorehq/octane/cmd/octane/internal/tui#Model) | Model is the Bubble Tea model. |
| [`NewModel`](https://pkg.go.dev/github.com/evcorehq/octane/cmd/octane/internal/tui#NewModel) | NewModel returns a model whose runs end with ctx. |
| [`Report`](https://pkg.go.dev/github.com/evcorehq/octane/cmd/octane/internal/tui#Report) | Report is the report of an earlier run. |
| [`Request`](https://pkg.go.dev/github.com/evcorehq/octane/cmd/octane/internal/tui#Request) | Request says which stories to run. |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/octane/cmd/octane/internal/tui).
This package is part of [`octane`](../../../../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._

[Model]: https://pkg.go.dev/github.com/evcorehq/octane/cmd/octane/internal/tui#Model
[runner.Filter]: https://pkg.go.dev/github.com/evcorehq/octane/pkg/runner#Filter
