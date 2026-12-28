---
sidebar_position: 4
---

# Troubleshooting

To look at a failed run by eye, open it with
[`octane tui --report reports/`](./tui.md). Otherwise start with two things: the **exit code** of the process and the
**`octane.json`** for the run. The exit code tells you the *category* of
problem; the report tells you the failing step and the wire frames behind
it.

## Triage by exit code

| Exit code | Category | Where to look |
|---|---|---|
| `0` | No story failed | the summary line, for skipped stories |
| `1` | A story failed | `octane.json` → failing story → step + wire trace |
| `64` | Config / flag error | the message on stderr; your `octane.yml` and flags |
| `2` | I/O error or internal error (bug) | cache dir, story file, and report dir permissions; if they are fine, open an issue with the command and output |

See the [exit-codes reference](../reference/exit-codes.md) for the full
table.

## Symptoms and fixes

### `exit 64` — configuration or flag error

Common causes:

- **Unknown YAML key.** `octane.yml` keys are **camelCase**
  (`storiesDir`, `maxParallel`, `ocppVersion`, `lockTimeout`).
  Any other key is an error, and the message names it.
- **Unparseable flag value**, e.g. a bad duration.
- **Invalid `--shard`.** It must be `N/M` with `1 ≤ N ≤ M`.

Fix the config or flag and re-run. Check the stories up front:

```bash
octane validate stories scenarios/v16
```

### `exit 2` — I/O or internal error

The cache directory is inaccessible, a story file is unreadable, or the
report directory is unwritable. Check permissions and that
`--cache-dir` / `OCTANE_CACHE_DIR` and `--report-dir` point somewhere
writable. If they do, it is a bug in OCTANE: open an issue with the
command and its output.

### A local list story passes once, and then `csms_refused`

The stories about the local authorization list use fixed version numbers. A
CSMS may refuse a version that is not higher than the last one that it sent.
For such a CSMS, reset the list version of the station between two runs.

### Connection refused / handshake never completes

- Confirm the CSMS is up and listening.
- Confirm the **endpoint and port**. For CitrineOS the OCPP-J WebSocket is
  `ws://<host>:9210` — **not** the REST/admin port `8080`, which the
  reference rig keeps inside the container.
- Remember OCTANE appends `/<stationHandle>` per station, so the
  `--csms-endpoint` value is the **base** URL with no station path.

```bash
octane run scenarios/v16/station_connection_established.story \
    --csms-endpoint ws://localhost:9210
```

### `status 401`: the CSMS refuses the station

Your CSMS wants credentials, or it does not know the station `CP01`. Set the security
profile, the password and the identity: see [Station credentials](../station-credentials.mdx).

### TLS certificate errors

OCTANE always verifies the certificate of the CSMS. For a CSMS with a private CA
or a self-signed certificate, name the CA in a PEM file:

```bash
octane run scenarios/v16 --csms-endpoint wss://localhost:9210 --csms-ca-file ca.pem
```

The certificate must name the host of the address: in the subjectAltName or, when
it has none, in the commonName, as OCPP asks for (A00.FR.309).

### Everything is `skipped`

A foundational prerequisite failed, and its dependents were held back
rather than failed. Find the **root** failing story — its report entry is
the one with `status: failed`; the skipped entries point back to it. Fix
that prerequisite first. See
[dependency graph & caching](../concepts/dependency-graph.md).

### Lock contention / a run hangs at start

Two runs are competing for the same cache key (common with parallel CI
jobs). The second waits up to `--lock-timeout` (default `60s`). To fail
fast instead of waiting:

```bash
octane run scenarios/v16 --csms-endpoint ws://localhost:9210 --no-wait
```

### Stale or unexpected `cache-hits`

The cache key already includes the story content and all of its
prerequisites, so editing a story invalidates it automatically. The key does
not know when the CSMS itself changed. After a change in the CSMS, make a
fresh run:

```bash
octane run scenarios/v16 --csms-endpoint ws://localhost:9210 --no-cache
# or wipe results entirely:
octane cache clear
```

Inspect the cache directly:

```bash
octane cache info
```

### "no keyword matches step"

A step did not resolve to any keyword. Check the exact pattern:

```bash
octane keywords list
octane keywords resolve "station \"CP01\" sends Heartbeat"
```

`resolve` prints the matched pattern, or the nearest suggestion when there
is no match. Watch for typos and remember that `.story` files must use
**spaces, not tabs**.

### A story waits for a command that never comes

The story has an operator step, and nobody did it. Without
`--control-endpoint`, OCTANE logs the step and goes on. Do the step in the CSMS
while the next step waits, or use a [control adapter](../test-your-csms/index.mdx).

## Quick debugging checklist

```bash
octane validate stories scenarios/v16      # syntax & structure
octane keywords resolve "<your step>"      # does the step resolve?
octane run <one-story> --csms-endpoint <url> --no-cache
```

## Next

- **[Reports](./reports.md)** — reading a failing report and its wire
  trace.
- **[Exit codes](../reference/exit-codes.md)** — the full code table.
- **[CLI reference](../reference/cli.md)** — flags referenced above.
