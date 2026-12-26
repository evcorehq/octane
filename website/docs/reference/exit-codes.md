---
sidebar_position: 6
---

# Exit Codes

OCTANE uses stable process exit codes so CI jobs can distinguish a failed
conformance assertion from a configuration mistake, an I/O problem, or an
internal bug. The canonical values are defined in
`cmd/octane/internal/exitcode`.

| Code | Constant | Meaning |
|---|---|---|
| `0` | `OK` | No story failed (skipped stories do not change the code, ADR 0026), or a read-only command completed without error. |
| `1` | `TestFailed` | One or more stories failed execution. |
| `64` | `ConfigError` | Error on the command line or in the configuration — an unknown command or flag, malformed YAML, an unparseable value, or a missing required input. |
| `2` | `ToolError` | I/O failure — cache directory inaccessible, story file unreadable, or report unwritable — or an internal failure that indicates a bug in OCTANE. |

`cmd/octane/internal/exitcode` also defines `9` (`CacheLockTimeout`),
`65` (`StoryParseError`), `66` (`KeywordError`) and `70`
(`TransportError`). No command returns them yet.

## Notes by command

- **`octane run`** exits `0` when no story failed and `1` when any story
  failed. A skipped story, including one that cannot run against this
  CSMS (ADR 0026), does not change the code; read the summary line. The
  `--fail-on` flag has no effect yet: any failed story gives `1`. A bad config or
  flag yields `64`; a cache/file/report I/O problem when no story failed, or a run that
  you stop with `Ctrl-C`, yields `2`.
- **`octane validate stories`** exits `0` when every file is valid and
  `64` when any file fails to parse.
- **`octane compare`** exits `0` when the two reports match, `1` when
  they differ, and `64` when a report cannot be read or is not an
  `octane.json` report.
- **`octane skip`** exits `0` when the file is written or read, and `64`
  when `add` finds no story, or for a wrong flag or file. A story with a
  recorded skip counts as failed, so `octane run` exits `1`.
- **`octane score`** exits `0` when there is a score, whatever it is, and
  `64` for a wrong report, file or flag.
- **`octane trend`** exits `0` when there is a chart, and `64` for a wrong
  report or flag.
- **`octane adapter check`** exits `0` when the adapter keeps the control
  contract, `1` when an answer breaks it, `64` for a wrong flag or address,
  and `2` when the check was stopped.
- **`octane keywords list` / `resolve`** exit `0`. A "no match" from
  `resolve` is reported in the output, not via a non-zero code.
- **`octane cache …`** exits `0` on success and `2` on I/O error.
- **`octane completion`** exits `0` on success, `64` for an unsupported
  shell name, and `2` on a write error.

## Using exit codes in CI

A required conformance check needs no special handling — a non-zero exit
fails the step automatically:

```bash
octane run scenarios/v16 --csms-endpoint ws://localhost:9210
# step fails the job if any story failed (exit 1) or the config is bad (64)
```

To distinguish *categories* of failure in a script:

```bash
octane run scenarios/v16 --csms-endpoint ws://localhost:9210
case $? in
  0)   echo "conformant" ;;
  1)   echo "conformance failure — see reports/" ;;
  64)  echo "configuration error" ;;
  2)   echo "I/O or internal error — check permissions, else file a bug" ;;
esac
```

## Next

- **[CLI reference](./cli.md)** — per-command behavior.
- **[Troubleshooting](../operations/troubleshooting.md)** — diagnosing each
  code.
- **[Reports](../operations/reports.md)** — what a `1` looks like in detail.
