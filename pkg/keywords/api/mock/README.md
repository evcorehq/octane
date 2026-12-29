# mock

```go
import "github.com/evcorehq/octane/pkg/keywords/api/mock"
```

Package mock provides in-memory test doubles for the [api.State] and
[api.Station] interfaces defined in pkg/keywords/api.

Keyword authors use this package to unit-test their keyword functions without
importing pkg/runner/, pkg/transport/, or any network library. The package
depends only on the standard library, the api package that it doubles and the
clock of pkg/engine.

Typical usage:

```go
state := mock.NewMockState()
station := mock.NewMockStation()
state.RegisterStation("CP01", station)
station.QueueFrame([]any{3, "msg-01", "BootNotificationResponse",
    map[string]any{"currentTime": "2024-01-01T00:00:00Z",
        "interval": 300, "status": "Accepted"}})

err := myKeyword(context.Background(), state, args)
// assert err, station.SentFrames(), state.Logs(), …
```

## Example

Test a keyword without a CSMS: queue what the CSMS answers, run the code of the
keyword, and look at what it sent.

```go
ctx := context.Background()
state := mock.NewMockState()
wire := mock.NewMockStation()
state.RegisterStation("CP01", wire)
wire.QueueFrame([]any{"the answer of the CSMS"})

// This is the code of a keyword.
station, err := state.Station("CP01")
if err != nil {
    fmt.Println(err)

    return
}

err = station.Send(ctx, []any{"the message of the station"})
if err != nil {
    fmt.Println(err)

    return
}

answer, err := station.Expect(ctx)
fmt.Println(answer, err)

// This is what the test checks.
fmt.Println(wire.SentFrames())
```

Output:

```text
[the answer of the CSMS] <nil>
[[the message of the station]]
```

## Reference

| Name | What it is |
| --- | --- |
| [`ControlCall`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/keywords/api/mock#ControlCall) | ControlCall is one call recorded by Controller. |
| [`Controller`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/keywords/api/mock#Controller) | Controller is an in-memory implementation of api.Controller. |
| [`Fleet`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/keywords/api/mock#Fleet) | Fleet is an in-memory implementation of api.FleetServer. |
| [`State`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/keywords/api/mock#State) | State is an in-memory implementation of api.State for use in keyword unit tests. |
| [`NewMockState`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/keywords/api/mock#NewMockState) | NewMockState returns a ready-to-use \*State with an empty station map, a zero-value frozen time, a deterministic clock frozen at the zero time, and an empty log buffer. |
| [`Station`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/keywords/api/mock#Station) | Station is an in-memory implementation of api.Station for use in keyword unit tests. |
| [`NewMockStation`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/keywords/api/mock#NewMockStation) | NewMockStation returns a ready-to-use \*Station with empty frame buffers, nil errors, and the connection open (IsOpen returns true until Station.Close is called). |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/octane/pkg/keywords/api/mock).
This package is part of [`octane`](../../../../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._

[api.State]: https://pkg.go.dev/github.com/evcorehq/octane/pkg/keywords/api#State
[api.Station]: https://pkg.go.dev/github.com/evcorehq/octane/pkg/keywords/api#Station
