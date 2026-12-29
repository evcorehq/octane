# exitcode

```go
import "github.com/evcorehq/octane/cmd/octane/internal/exitcode"
```

Only packages below `github.com/evcorehq/octane/cmd/octane` can import this package.

Package exitcode defines the canonical process exit codes used by the octane
CLI. The codes follow the BSD sysexits(3) convention for values above 1, and the
de-facto CI convention of exit 1 for test failures.

A script can tell a CSMS that failed a story, [TestFailed], from a run that
could not start, [ConfigError], and from a run that OCTANE did not finish,
[ToolError]: someone stopped it, a report could not be written, or OCTANE has a
defect.

## Reference

| Name | What it is |
| --- | --- |
| [`OK`](https://pkg.go.dev/github.com/evcorehq/octane/cmd/octane/internal/exitcode#OK) | OK is the exit code used when no story failed (a skipped story does not change the code, ADR 0026) or when a read-only command (validate, keywords list, cache info) completes without error. |
| [`TestFailed`](https://pkg.go.dev/github.com/evcorehq/octane/cmd/octane/internal/exitcode#TestFailed) | TestFailed is the exit code used when one or more stories failed execution. |
| [`ToolError`](https://pkg.go.dev/github.com/evcorehq/octane/cmd/octane/internal/exitcode#ToolError) | ToolError is the exit code used when an unexpected internal failure occurs that is not attributable to user input — for example a panic, an I/O error, or any other bug in octane itself. |
| [`ConfigError`](https://pkg.go.dev/github.com/evcorehq/octane/cmd/octane/internal/exitcode#ConfigError) | ConfigError is the exit code used when the configuration file or a command-line flag contains a structural or semantic error (EX_USAGE in sysexits.h). |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/octane/cmd/octane/internal/exitcode).
This package is part of [`octane`](../../../../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._

[ConfigError]: https://pkg.go.dev/github.com/evcorehq/octane/cmd/octane/internal/exitcode#ConfigError
[TestFailed]: https://pkg.go.dev/github.com/evcorehq/octane/cmd/octane/internal/exitcode#TestFailed
[ToolError]: https://pkg.go.dev/github.com/evcorehq/octane/cmd/octane/internal/exitcode#ToolError
