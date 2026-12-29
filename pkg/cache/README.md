# cache

```go
import "github.com/evcorehq/octane/pkg/cache"
```

Package cache defines the types and interface for OCTANE's content-addressed
file tree cache per ADR 0016.

The cache stores test results as plain JSON files in a directory tree keyed by
the SHA-256 of the cache key tuple. It has no third-party dependencies
(constitution principle V).

The package reference also explains:

- [Security](https://pkg.go.dev/github.com/evcorehq/octane/pkg/cache#hdr-Security)
- [Cache key](https://pkg.go.dev/github.com/evcorehq/octane/pkg/cache#hdr-Cache_key)
- [Cache entry](https://pkg.go.dev/github.com/evcorehq/octane/pkg/cache#hdr-Cache_entry)
- [Interface](https://pkg.go.dev/github.com/evcorehq/octane/pkg/cache#hdr-Interface)

## Example

Keep the result of a story, and read it again. Any change of an input gives
another key, so the old result is not found.

```go
dir, err := os.MkdirTemp("", "octane-cache")
if err != nil {
    fmt.Println(err)

    return
}

defer func() { _ = os.RemoveAll(dir) }()

results, err := cache.Open(dir)
if err != nil {
    fmt.Println(err)

    return
}

ctx := context.Background()
key := cache.Key{
    TestID:          "chargepoint_boot_accepted",
    ScopeKey:        "CP01",
    CSMSEndpointSHA: "the digest of the endpoint",
    OctaneVersion:   "v0.4.0",
    OCPPVersion:     "1.6",
    StoryContentSHA: "the digest of the story",
    ParameterSHA:    "",
}

err = results.Put(ctx, key, cache.Entry{
    Result:    []byte(`{"status":"passed"}`),
    Trace:     nil,
    WrittenAt: time.Now(),
    TTL:       time.Hour,
})
if err != nil {
    fmt.Println(err)

    return
}

entry, err := results.Get(ctx, key)
if err != nil {
    fmt.Println(err)

    return
}

fmt.Println(string(entry.Result))

key.OctaneVersion = "v0.5.0"
_, err = results.Get(ctx, key)
fmt.Println(errors.Is(err, cache.ErrCacheMiss))
```

Output:

```text
{"status":"passed"}
true
```

## Reference

| Name | What it is |
| --- | --- |
| [`AcquireLock`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/cache#AcquireLock) | AcquireLock obtains an exclusive flock on the file at lockPath, returning an io.Closer that releases the lock when closed. |
| [`TryLock`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/cache#TryLock) | TryLock attempts a single non-blocking flock on the file at lockPath. |
| [`Cache`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/cache#Cache) | Cache is the interface consumed by the runner to look up, store, and prune cached test results. |
| [`Entry`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/cache#Entry) | Entry is a single cache entry comprising the serialised test result, the optional wire trace, and timing metadata. |
| [`FileCache`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/cache#FileCache) | FileCache is the content-addressed file tree implementation of Cache. |
| [`Open`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/cache#Open) | Open creates (or verifies) a content-addressed cache directory rooted at dir and returns a Cache implementation backed by that directory tree. |
| [`OpenWithClock`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/cache#OpenWithClock) | OpenWithClock is identical to Open but uses the supplied clock for all TTL checks and WrittenAt timestamps inside FileCache. |
| [`Key`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/cache#Key) | Key is the cache key tuple. |
| [`ErrCacheMiss`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/cache#ErrCacheMiss) | ErrCacheMiss is returned by Cache.Get when no valid entry exists for the requested key. |
| [`ErrLockTimeout`](https://pkg.go.dev/github.com/evcorehq/octane/pkg/cache#ErrLockTimeout) | ErrLockTimeout is returned by AcquireLock or TryLock when the caller has been unable to obtain the exclusive flock within the configured timeout, or immediately when the lock is already held. |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/octane/pkg/cache).
This package is part of [`octane`](../../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._
