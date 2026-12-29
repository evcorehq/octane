# lock

```go
import "github.com/evcorehq/octane/pkg/cache/internal/lock"
```

Only packages below `github.com/evcorehq/octane/pkg/cache` can import this package.

Package lock provides a platform-specific flock-based exclusive lock for
individual cache key paths.

Each platform file defines the two functions that acquire.go uses:

- lockFile(path string) (\*os.File, error)
- unlockFile(f \*os.File) error

These functions are provided by build-tag-selected files:

- flock_unix.go — Linux / macOS (//go:build !windows)
- flock_windows.go — Windows (//go:build windows)

[ErrLockBusy] is the sentinel returned when the lock file is held by another
process and the caller should retry or wait.

## Reference

| Name | What it is |
| --- | --- |
| [`Acquire`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/cache/internal/lock#Acquire) | Acquire attempts to obtain an exclusive flock on the file at lockPath, returning an io.Closer that releases the lock when closed. |
| [`TryAcquire`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/cache/internal/lock#TryAcquire) | TryAcquire attempts a single non-blocking flock on the file at lockPath. |
| [`ErrLockBusy`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/cache/internal/lock#ErrLockBusy) | ErrLockBusy is returned by lockFile when the target lock file is already held by another process. |
| [`ErrLockTimeout`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/cache/internal/lock#ErrLockTimeout) | ErrLockTimeout is returned by Acquire or TryAcquire when the caller has been unable to obtain the exclusive flock within the configured timeout, or immediately when TryAcquire finds the lock already held. |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/octane/pkg/cache/internal/lock).
This package is part of [`octane`](../../../../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._

[ErrLockBusy]: https://pkg.go.dev/github.com/evcorehq/octane/pkg/cache/internal/lock#ErrLockBusy
