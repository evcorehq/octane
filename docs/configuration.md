# OCTANE Configuration Reference

## Resolution Chain

OCTANE assembles the effective configuration from four sources. Later
sources in the list override earlier ones:

```
┌─────────────────────────────────────────────────────────────────┐
│  Priority  │  Source                                            │
│  (lowest)  │                                                    │
│    1        │  Built-in defaults                                │
│    2        │  octane.yml (file on disk)                        │
│    3        │  OCTANE_* environment variables                   │
│    4        │  CLI flags (highest)                              │
│  (highest) │                                                    │
└─────────────────────────────────────────────────────────────────┘
```

A field absent from `octane.yml` falls back to the built-in default.
An environment variable set to a non-empty string overrides the YAML
value and the default. A CLI flag that is explicitly set wins over
everything. OCTANE ignores fields that it does not know.

## octane.yml Schema

Place `octane.yml` in the working directory from which you run OCTANE,
or pass an explicit path with `--config <path>`.

```yaml
# Root directory searched for .story files when no paths are given
# on the command line.
storiesDir: "scenarios"

# Override the cache directory. Leave empty to use the XDG default.
cacheDir: ""

# Maximum number of stories that may execute concurrently.
maxParallel: 1

# Restrict execution to stories declaring this OCPP version.
# Valid values: "1.6", "2.0.1", "2.1" and "all". Empty means all versions.
ocppVersion: ""

# Maximum time to wait when acquiring a per-cache-key lock.
lockTimeout: 60s

# Disable TLS certificate verification. Never use in production.
insecureSkipVerify: false

# Exit threshold for the run command: "any" or "major".
# It has no effect yet: the exit code is 1 when any story fails.
failOn: "any"

# Runtime values for placeholders declared in story Meta Parameters.
parameters:
  connectorId: "1"
  valid_idTag: "AABBCC"
  meterStart: "0"
```

**Field reference**

| Field | Type | Default | env var override |
|---|---|---|---|
| `storiesDir` | string | `scenarios` | — |
| `cacheDir` | string | `` (XDG default) | `OCTANE_CACHE_DIR` |
| `maxParallel` | int | `1` | `OCTANE_MAX_PARALLEL` |
| `ocppVersion` | string | `` | `OCTANE_OCPP_VERSION` |
| `lockTimeout` | duration | `60s` | `OCTANE_LOCK_TIMEOUT` |
| `insecureSkipVerify` | bool | `false` | `OCTANE_INSECURE_SKIP_VERIFY` |
| `failOn` | string | `any` | `OCTANE_FAIL_ON` |
| `parameters` | map | `{}` | `--param name=value` |

## Environment Variables

| Variable | Type | Corresponding flag | octane.yml field | Description |
|---|---|---|---|---|
| `OCTANE_CACHE_DIR` | string | `--cache-dir` | `cacheDir` | Override the cache directory. |
| `OCTANE_MAX_PARALLEL` | int | `--max-parallel` | `maxParallel` | Maximum concurrent stories. |
| `OCTANE_OCPP_VERSION` | string | `--ocpp-version` | `ocppVersion` | Restrict run to this OCPP version. |
| `OCTANE_LOCK_TIMEOUT` | duration | `--lock-timeout` | `lockTimeout` | Cache-lock acquisition timeout. |
| `OCTANE_FAIL_ON` | string | `--fail-on` | `failOn` | Failure threshold (`any` or `major`). It has no effect yet. |
| `OCTANE_INSECURE_SKIP_VERIFY` | bool | `--insecure-skip-verify` | `insecureSkipVerify` | `true` or `1` disables TLS verification, `false` or `0` enables it. |
| `OCTANE_CONTROL_TOKEN` | string | — | — | Bearer token for the control adapter set with `--control-endpoint` (ADR 0021). Never written to reports or the cache. |
| `OCTANE_STATION_PASSWORD` | string | — | — | Password of the stations for security profiles 1 and 2 (ADR 0027): 16 to 20 bytes in hexadecimal form, as in the configuration key `AuthorizationKey`. Never written to reports or the cache. |

Duration variables use Go's duration syntax: `60s`, `5m`, `1h30m`.

Invalid values (non-parseable int or duration) are silently dropped and
the lower-priority source takes effect.

## Exit Codes

| Code | Constant | Meaning |
|---|---|---|
| `0` | `OK` | No story failed (skipped stories do not change the code, ADR 0026), or a read-only command completed without error. |
| `1` | `TestFailed` | One or more stories failed execution. |
| `64` | `ConfigError` | Error on the command line or in the configuration file (unknown command or flag, malformed YAML, unparseable value, missing required input). |
| `2` | `ToolError` | I/O failure (cache directory inaccessible, story file unreadable, report unwritable) or an internal failure that indicates a bug in OCTANE. |

`cmd/octane/internal/exitcode` also defines `9` (`CacheLockTimeout`),
`65` (`StoryParseError`), `66` (`KeywordError`) and `70`
(`TransportError`). No command returns them yet.

## Cache Configuration

### Default location

OCTANE resolves the cache directory in this order:

1. `--cache-dir` CLI flag (highest)
2. `OCTANE_CACHE_DIR` environment variable
3. `cacheDir` in `octane.yml`
4. `$XDG_CACHE_HOME/octane/cache`
5. `$HOME/.cache/octane/cache` (lowest)

On Linux the XDG default resolves to `~/.cache/octane/cache/` unless
`XDG_CACHE_HOME` is set. On macOS, `$HOME/Library/Caches` is the
conventional location but OCTANE follows the XDG convention regardless
of platform, matching Go's own build cache behavior.

### Disabling the cache

Pass `--no-cache` or set it globally in CI to force every story to
execute against the live endpoint:

```bash
octane run --no-cache scenarios/v16/
```

When `--no-cache` is active, the `cache-hits` field of the summary is
always `0` and no results are written to or read from disk.

### Lock timeout

When two `octane run` processes compete for the same cache key (e.g.,
two parallel CI jobs running the same story), the second process waits
for the flock to be released. `--lock-timeout` (default `60s`) sets the
maximum wait. Pass `--no-wait` to fail immediately instead of waiting.
