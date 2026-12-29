# skips

```go
import "github.com/evcorehq/octane/cmd/octane/internal/skips"
```

Only packages below `github.com/evcorehq/octane/cmd/octane` can import this package.

Package skips reads and writes the file of the recorded skips (ADR 0038): the
stories that a person decided not to run against a CSMS.

Each entry of the file has the id of a story. It can also have the reason, the
person and the time:

```text
skips:
  - story: chargepoint_boot_accepted
    reason: the CSMS adds this in the next release
    by: an operator
```

[Load] reads the file, and [PathFor] gives the file of a connection profile.

## Reference

| Name | What it is |
| --- | --- |
| [`PathFor`](https://pkg.go.dev/github.com/evcorehq/octane/cmd/octane/internal/skips#PathFor) | PathFor returns the path of the skips for the connection profile at path, or DefaultFile when there is no profile. |
| [`Set`](https://pkg.go.dev/github.com/evcorehq/octane/cmd/octane/internal/skips#Set) | Set holds the recorded skips by story id. |
| [`Load`](https://pkg.go.dev/github.com/evcorehq/octane/cmd/octane/internal/skips#Load) | Load reads the skips at path. |
| [`LoadOrEmpty`](https://pkg.go.dev/github.com/evcorehq/octane/cmd/octane/internal/skips#LoadOrEmpty) | LoadOrEmpty is Load, but a file that does not exist holds no skips. |
| [`DefaultFile`](https://pkg.go.dev/github.com/evcorehq/octane/cmd/octane/internal/skips#DefaultFile) | DefaultFile holds the skips of a run without a connection profile. |
| [`ErrNoStory`](https://pkg.go.dev/github.com/evcorehq/octane/cmd/octane/internal/skips#ErrNoStory) | ErrNoStory is returned for an entry that names no story. |
| [`ErrTwice`](https://pkg.go.dev/github.com/evcorehq/octane/cmd/octane/internal/skips#ErrTwice) | ErrTwice is returned for a story with two entries. |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/octane/cmd/octane/internal/skips).
This package is part of [`octane`](../../../../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._

[Load]: https://pkg.go.dev/github.com/evcorehq/octane/cmd/octane/internal/skips#Load
[PathFor]: https://pkg.go.dev/github.com/evcorehq/octane/cmd/octane/internal/skips#PathFor
