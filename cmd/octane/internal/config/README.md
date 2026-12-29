# config

```go
import "github.com/evcorehq/octane/cmd/octane/internal/config"
```

Only packages below `github.com/evcorehq/octane/cmd/octane` can import this package.

Package config loads the configuration of the octane CLI from three sources, in
ascending priority order:

1. Built-in defaults ([Default]).
2. An octane.yml file on disk ([Load]).
3. Environment variables ([ApplyEnv]).

Callers call [Load], pass the result to [ApplyEnv], and then let the
command-line flags override it.

## Config

| Field | Type | What it holds |
| --- | --- | --- |
| `StoriesDir` | `string` | StoriesDir is the root directory that \[octane run\] searches for .story files when no positional story paths are given. Default: "scenarios". |
| `CacheDir` | `string` | CacheDir overrides the default cache directory ($XDG_CACHE_HOME/octane/cache/ or ~/.cache/octane/cache/). When empty the runner resolves the directory from environment variables at runtime. |
| `MaxParallel` | `int` | MaxParallel is the maximum number of stories that may execute concurrently. A value of 1 (the default) produces sequential execution. Values greater than 1 enable the parallel worker pool (ADR 0019). |
| `OCPPVersion` | `string` | OCPPVersion restricts the run to stories declaring this OCPP version (e.g., "1.6"). When empty all stories are eligible regardless of their declared version. |
| `LockTimeout` | `time.Duration` | LockTimeout is the maximum duration the runner waits when acquiring a per-cache-key flock. Defaults to 60 s; zero means no wait, as the flag --no-wait. |
| `Parameters` | `map[string]string` | Parameters supplies runtime values for placeholders declared by story Meta Parameters. Values are strings at the config boundary; keyword pattern matching performs the final type coercion. |

## Reference

| Name | What it is |
| --- | --- |
| [`Config`](https://pkg.go.dev/github.com/evcorehq/octane/cmd/octane/internal/config#Config) | Config is the authoritative runtime configuration for the octane CLI. |
| [`ApplyEnv`](https://pkg.go.dev/github.com/evcorehq/octane/cmd/octane/internal/config#ApplyEnv) | ApplyEnv overlays environment variable values on top of cfg and returns the updated Config. |
| [`Default`](https://pkg.go.dev/github.com/evcorehq/octane/cmd/octane/internal/config#Default) | Default returns the built-in baseline configuration. |
| [`Load`](https://pkg.go.dev/github.com/evcorehq/octane/cmd/octane/internal/config#Load) | Load reads the YAML configuration file at path and returns a Config populated from its contents. |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/octane/cmd/octane/internal/config).
This package is part of [`octane`](../../../../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._

[ApplyEnv]: https://pkg.go.dev/github.com/evcorehq/octane/cmd/octane/internal/config#ApplyEnv
[Default]: https://pkg.go.dev/github.com/evcorehq/octane/cmd/octane/internal/config#Default
[Load]: https://pkg.go.dev/github.com/evcorehq/octane/cmd/octane/internal/config#Load
