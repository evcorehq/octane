# octane CLI Reference

> Run `octane help <command>` for the authoritative in-binary version.

## Global Flags

Global flags are persistent — they apply to every subcommand.

| Flag | Type | Default | Description |
|---|---|---|---|
| `--config` | string | `octane.yml` | Path to the `octane.yml` configuration file. |
| `--no-cache` | bool | `false` | Bypass the result cache entirely. All stories run regardless of cached results. |
| `--cache-dir` | string | `$XDG_CACHE_HOME/octane/cache` | Override the cache directory. |

---

## octane run

Run `.story` conformance test suites against a CSMS endpoint.

**Synopsis**

```
octane run [story-paths...] [flags]
```

Story paths may be individual `.story` files or directories. Directories
are searched recursively. When no paths are given, OCTANE searches the
`storiesDir` field from `octane.yml` (default: `scenarios`).

**Flags**

| Flag | Type | Default | Description |
|---|---|---|---|
| `--story` | stringArray | `` | Only the story with this id. `*` stands for any text. Repeat it for more stories. |
| `--tag` | stringArray | `` | Only stories with this tag. Repeat it: a story must have all of them. |
| `--spec` | stringArray | `` | Only stories whose `Spec-Ref` names this section, use case or block, such as `5.13`, `K01` or `K`, or has this text. Repeat it for more sections. |
| `--match` | stringArray | `` | Only stories with all these words in the name, id, tags, `Spec-Ref` or path. |
| `--failed-from` | string | `` | Only the stories that failed in this report, and those skipped because of them. Takes an `octane.json` or a report directory, which gives its last run. Not together with `--story`. |
| `--skips` | string | `` | File with the recorded skips of `octane skip`. Default: the one beside the connection profile, or `octane-skips.yaml`. |
| `--ignore-skips` | bool | `false` | Run the stories with a recorded skip too. Not together with `--skips`. |
| `--max-parallel` | int | `1` | Maximum number of stories to run concurrently. |
| `--shard` | string | `` | Shard index in `N/M` format (e.g. `1/4`). Distributes stories across parallel CI workers by `sha256(test_id) % M`. |
| `--ocpp-version` | string | `` | Restrict the run to stories declaring this OCPP version (`1.6`, `2.0.1` or `2.1`). Empty or `all` includes all versions; `all` also overrides `octane.yml`. |
| `--report-format` | strings | `json,junit,robot` | Reports to write, separated by commas: `json`, `junit`, `robot`, `html`, `markdown`, `csv`, or `all`. `octane.json` is always written (ADR 0043). |
| `--lock-timeout` | duration | `60s` | Maximum time to wait when acquiring a per-cache-key lock. `0` does not wait, as `--no-wait`. |
| `--no-wait` | bool | `false` | Fail immediately when a cache lock is busy instead of waiting. |
| `--connection` | string | `` | Connection profile: a YAML file with the addresses of the CSMS and its control adapter, by path or by name in `connections/` (ADR 0035). Other flags win over it. See [Connection profiles](../website/docs/concepts/profiles.md). |
| `--param` | stringArray | `` | Story parameter override in `name=value` form. May be repeated. |
| `--progress` | string | `` | Watch the run on stdout. `text` prints a line when a story ends, `json` one JSON object for each event. |
| `--report-dir` | string | `reports/` | Directory for the reports. Each run writes a new subdirectory. Empty writes no report. |
| `--no-trace-on-pass` | bool | `false` | Leave the OCPP messages of passed stories out of the reports. |
| `--own-stations` | bool | `false` | Give the stations of each story an identity of their own, such as `CP01-1f3a9c2e`, so that a story does not meet what another one left. A station of security profile 3 and the stations of a fleet keep their names, and all stories share the id tokens. The CSMS must accept the stations, or an adapter must register them (ADR 0046). With `--station-id`, that identity stands in place of `CP01` and has at most 39 characters. Not with `--security-profile 3`, because the certificate names one station. |

**Flags for the addresses and the certificates**

A [connection profile](../website/docs/concepts/profiles.md) can hold the addresses in place of the flags.

| Flag | Description |
|---|---|
| `--csms-endpoint` | Base WebSocket URL of the CSMS under test. |
| `--control-endpoint` | Base URL of the control adapter for operator steps (ADR 0021). Token in `OCTANE_CONTROL_TOKEN`. |
| `--fleet-endpoint` | Host and port of a `vevse serve --backend docker` that runs fleets of stations (ADR 0032). Without it, stories that need a fleet are skipped. Turns the cache off. |
| `--fleet-csms-endpoint` | Base WebSocket URL of the CSMS as the stations of a fleet see it. Default: `--csms-endpoint`. |
| `--security-profile` | Security profile of a station when the story names none (ADR 0048): `0` without credentials, `1` with a password, `2` with TLS and a password, `3` with TLS and a client certificate. With `2` or `3`, a `wss` URL in `--csms-endpoint` is enough. See [Station credentials](../website/docs/station-credentials.mdx). |
| `--station-id` | Identity that the CSMS knows for the station `CP01` of the stories. Default: `CP01`. |
| `--csms-basic-auth-endpoint` | Base WebSocket URL for security profile 1 (ADR 0027). Default: `--csms-endpoint`. Station password in `OCTANE_STATION_PASSWORD`. |
| `--csms-tls-endpoint` | Base `wss` URL for security profile 2. Without it, stories that need it are skipped. |
| `--csms-ca-file` | PEM file with the CAs that stations trust on TLS connections. Default: the CAs of the system. |
| `--csms-client-certificate-endpoint` | Base `wss` URL for security profile 3 (ADR 0028). Default: `--csms-tls-endpoint`. |
| `--csms-tls-ecdsa-endpoint` | Base `wss` URL for security profile 2 where the CSMS presents its ECDSA certificate (ADR 0037). Default: `--csms-tls-endpoint`. |
| `--csms-client-certificate-ecdsa-endpoint` | Base `wss` URL for security profile 3 where the CSMS presents its ECDSA certificate (ADR 0037). Default: `--csms-client-certificate-endpoint`, or `--csms-tls-ecdsa-endpoint` without it. |
| `--station-cert-file`, `--station-key-file` | PEM files with the client certificate of the station and its private key, for security profile 3. Without them, stories that need them are skipped, and `--security-profile 3` is an error (exit code 64). |
| `--station-expired-cert-file`, `--station-other-cert-file` | PEM files with an expired certificate of the station and one with the commonName of another station (ADR 0041). Both come from the same CA and are for the key in `--station-key-file`. Without them, `chargingstation_clientcertificate_invalid` is skipped. |
| `--values-file` | JSON file with the values of this run, one object with a value for each name (ADR 0031). A story that needs a missing value is skipped. The values are in the reports: use test values only. The program [`lab`](https://github.com/evcorehq/octaneadapters/blob/main/docs/lab.md) gives the values of the certificate and log stories; `vat-number`, a VAT number that the CSMS accepts, comes from you. |

**Output**

On completion, a one-line summary is written to stdout:

```
passed=N failed=M skipped=K cache-hits=J
```

**Exit codes**

| Code | Meaning |
|---|---|
| `0` | No story failed. Skipped stories do not change the code (ADR 0026). |
| `1` | One or more stories failed. |
| `64` | Configuration or flag error, or no story found. |
| `2` | I/O error (cache, file read, report write) or internal error (bug in OCTANE), or a run that was stopped with `Ctrl-C`. |

---

## octane list

Print the stories that a filter selects. It runs nothing and needs no CSMS.

```bash
octane list [story-paths...] [flags]
```

| Flag | Type | Default | Description |
|---|---|---|---|
| `--story`, `--tag`, `--spec`, `--match`, `--failed-from` | | | The filters of `octane run`. |
| `--ocpp-version` | string | `` | Only stories for this version, or `all`. |
| `--format` | string | `text` | `text` for a table, `json` for programs. |
| `--tags` | bool | `false` | Print the tags of the stories, and how many stories have each one. |

The JSON output is an array. Each story has `id`, `name`, `ocppVersion`,
`tags`, `stations` and `path`, and when it has them `specRef`, `parameters` and
`depends`.

**Exit codes.** `0`, also when no story matches · `64` config/flag error · `2`
a story cannot be read.

---

## octane skip

Record the decision not to run a story, for example because the CSMS is known to
fail it (ADR 0038). `octane run` and `octane tui` then do not run it, and it
counts as **failed**: the exit code is `1`, it adds 0 to the score, and it does
not raise "could reach". The stories that depend on it do not run either.

```text
octane skip add    [story-paths...] [flags]
octane skip remove [story-paths...] [flags]
octane skip list   [flags]
```

```sh
octane skip add --story connector_reservation_occupied --reason "not built yet"
octane skip add --tag reservation --connection citrineos --reason "no reservations"
octane skip list --connection citrineos
octane skip remove --story '*' --connection citrineos
octane run --connection citrineos --ignore-skips      # run them all the same
```

| Flag | Type | Default | Description |
|---|---|---|---|
| `--story`, `--tag`, `--spec`, `--match`, `--failed-from`, `--ocpp-version` | | | `add` and `remove`: the filters of `octane list`. At least one filter besides the version is required. |
| `--connection` | string | `` | Connection profile of the CSMS. The skips stand beside it. |
| `--skips` | string | `` | File with the skips, in place of the one that `--connection` gives. |
| `--reason` | string | `` | `add`: why the stories do not run. |
| `--by` | string | user name | `add`: who decided. |
| `--format` | string | `text` | `list`: `text` or `json`. |

The decisions are in a YAML file: `connections/citrineos.skips.yaml` for the
profile `connections/citrineos.yaml`, and `octane-skips.yaml` without a profile.
Keep it in version control. The report of each run copies the decision.

```yaml
skips:
  - story: connector_reservation_occupied
    reason: not built yet
    by: Ana
    at: 2026-12-26T09:00:00Z
```

**Exit codes.** `0` when the file is written or read; `64` when `add` finds no
story, or for a wrong flag or file.

---

## octane tui

`octane tui` opens a full screen to choose, run and watch stories. It runs them
as `octane run` does, and writes the same reports (ADR 0033). It needs a
terminal of 80 by 24 or larger. Scripts, CI jobs and agents use `octane run`.

```sh
octane tui [story-paths...] [flags]

octane tui scenarios --csms-endpoint ws://localhost:9210
octane tui --tag reservation --csms-endpoint ws://localhost:9210
octane tui --report reports/        # the last report, without a CSMS
```

It takes the flags of `octane run`, except `--progress` and
`--ignore-skips`. The
filter flags set the filter at the start. `--report` shows a report at the
start. Without `--csms-endpoint` nothing can run.

| Pane | Shows |
|---|---|
| `1` Run | The counts, the time and the directory of the report |
| `2` Stories | The stories that match the filter, with their result |
| `3` Failures | The stories that failed, and why |
| `0` Steps | The steps of the selected story, with the error below a failed one |
| `4` OCPP messages | The messages that its stations sent (`>`) and received (`<`) |

| Key | Does |
|---|---|
| `j` `k`, arrows, wheel | Move |
| `h` `l`, `tab`, `0` to `4`, click | Go to another pane |
| `enter` | Open the story, or the whole message |
| `esc` | Go back, then take the marks away, then clear the filter |
| `/` | Search for words |
| `f` | Filter by words, section, OCPP version and tags |
| `c` | Clear the filter |
| `space`, `a` | Mark the story, or all stories of the list |
| `x` | Skip the marked stories, or the selected one, after a field for the reason. When all of them are skipped, execute them again. `octane skip` does the same. |
| `r` | Run the marked stories, or the selected one |
| `R` | Run all stories of the list |
| `F` | Run the failed stories again, and those skipped because of them |
| `s` | Stop the run. The story that runs still does its Teardown. |
| `C` | Turn the cache off or on |
| `y` | Copy the `octane run` command for the marked stories, or for the list |
| `o` | Open an earlier report |
| `S` | Show the score of the CSMS from the open report, as `octane score` gives it |
| `t` | Show the chart of the runs in `--report-dir`, as `octane trend` gives it |
| `z` | Zoom the pane |
| `?` | All keys |
| `q` | Quit |

The cursor follows the run until you move it or read the steps. Press `1` to
follow the run again. A story with a stored result does
not run again, so it has no steps and no messages: turn the cache off with `C`.
A report has the messages and the reason of a failure, but not the result of
each step, nor the time and direction of a message.

The copy needs a terminal that supports OSC 52. Some terminals ask first.

---

## octane adapter check

Test whether a control adapter keeps the control contract (ADR 0035).

**Synopsis**

```
octane adapter check [address] [flags]
```

The command sends each operation of the contract to the adapter, and requests that the
contract forbids. For each one it prints `works`, `not supported` or `breaks the
contract`. An adapter may leave operations out, so `not supported` is no error.

The check uses its own station and id tokens. Their names start with `OCTANE`, and the
CSMS keeps them after the check. The bearer token comes from `OCTANE_CONTROL_TOKEN`.

**Flags**

| Flag | Type | Default | Description |
|---|---|---|---|
| `--connection` | string | `` | Connection profile with the addresses of the CSMS and its control adapter. |
| `--csms-endpoint` | string | `` | Base WebSocket URL of the CSMS. With it, the check also connects a station over OCPP 1.6 and sees whether a command arrives. |
| `--csms-ca-file` | string | `` | PEM file with the CAs that the station trusts on a TLS connection. Default: the CAs of the system. |
| `--security-profile` | int | `0` | Security profile with which the station signs in, as in `octane run`. Station password in `OCTANE_STATION_PASSWORD`. |
| `--station-cert-file`, `--station-key-file` | string | `` | PEM files with the client certificate of the station and its private key, for security profile 3. |
| `--format` | string | `text` | `text` or `json`. |

**Examples**

```bash
octane adapter check http://localhost:8100
octane adapter check --connection my-csms --format json
```

**Exit codes**

| Code | Meaning |
|---|---|
| `0` | No answer breaks the contract. |
| `1` | An answer breaks the contract. |
| `2` | The check cannot run: no adapter answers at the address, the station cannot connect to the CSMS, or the check was stopped. |
| `64` | Wrong flag or address. |

---

## octane validate stories

Validate `.story` files for syntax and structural correctness without
executing them against a CSMS.

**Synopsis**

```
octane validate stories [paths...] [flags]
```

Paths may be individual `.story` files or directories. Directories are
searched recursively. When no paths are given, OCTANE searches the
current directory (`.`).

**Output**

Each file produces one output line:

```
OK: <path>
ERROR: <path>: <message>
```

**Exit codes:** `0` when all files are valid; `64` when any file fails to
parse, or no story is found.

---

## octane compare

Compare two run reports on the wire: the same stories, the same status,
the same message sequence, and equal payloads once free values are
removed. See ADR 0022.

**Synopsis**

```
octane compare <base-report> <other-report> [flags]
```

Each argument is an `octane.json` file, or a report directory that holds
one. Run both reports without `--no-trace-on-pass`: a story with no trace
is compared by status only.

Free values are ignored: RFC 3339 timestamps, the field `interval`, and
the description and details of a CALLERROR. Message ids and transaction
ids are compared by their order of first use in the trace: a CALLRESULT
must answer the same CALL, and a later message must carry the same
`transactionId`.

**Flags**

| Flag | Type | Default | Description |
|---|---|---|---|
| `--ignore-field` | stringArray | `` | Payload field whose value is free, at any depth. Its presence is still compared. May be repeated. |

**Output**

One line per difference, or `reports match`:

```
boot_notification_accepted/CP01: frame 2: CALLRESULT BootNotification: payload.status is "Accepted" in base, "Pending" in other
```

**Exit codes:** `0` when the reports match; `1` when they differ; `64`
when a report cannot be read, is not an `octane.json` report, or when both are
the same run.

---

## octane score

Rate a CSMS from its run reports: one score from 0 to 1000, and a grade from A to E
(ADR 0045). It runs no story and contacts no CSMS.

The score is 1000 times the mean of all areas of OCPP 1.6, 2.0.1 and 2.1. The value of an
area is the share of its stories that passed in every run.

```text
octane score <report>... [flags]
```

Each argument is an `octane.json` file, or a report directory. A directory with
the reports of more runs gives its last run. Give the runs of all OCPP versions.
The areas of a version without results count as 0.

| Flag | Type | Default | Description |
|---|---|---|---|
| `--certificates` | string | `` | JSON file with the cases of each certificate and the stories that prove them. ADR 0034 section 6 has the format. |
| `--against` | stringArray | `` | Report of another CSMS to compare with. May be repeated, once for each run. |
| `--format` | string | `text` | `text` or `json`. |

```text
$ octane score reports/run-1 reports/run-2 reports/run-3
OCTANE score 125 of 1000   grade E   areas complete 5 of 47

OCPP 1.6   59.0%   grade D   areas complete 5 of 10, could be 9   stories passed 61 of 79

  AREA              SCORE   STORIES PASSED
  Certificates      0.0%    0 of 4
  Core              90.2%   37 of 41
  Firmware          100.0%  2 of 2
  Local list        100.0%  6 of 6
  Remote trigger    100.0%  2 of 2
  Reservation       100.0%  10 of 10
  Security log      0.0%    0 of 1
  Signed firmware   0.0%    0 of 2
  Smart charging    100.0%  4 of 4
  Station security  0.0%    0 of 7

  Essential stories that did not pass: authorize_idtag_blocked, authorize_idtag_expired, authorize_idtag_invalid, transaction_offlinestart_deauthorized
  Not proven: authorize_idtag_blocked, authorize_idtag_expired, certificate_delete_accepted, certificate_install_centralsystem_accepted, certificate_install_manufacturer_accepted, certificate_install_rejected, certificate_renew_accepted, certificate_renew_rejected, firmware_signed_update_accepted, firmware_signed_update_signature_invalid, log_security_upload_accepted, station_basicauth_accepted, station_clientcertificate_accepted, station_password_update_accepted, station_securityprofile_upgrade_accepted, station_tls_accepted
  Runs: 3. Stories: 79, set ba3d6ca8

No results, counted as 0: OCPP 2.0.1, OCPP 2.1

Formula version 2. The score is no certification.
```

| In the output | Means |
|---|---|
| Grade | A from 900 when every essential story passed, B from 750, C from 600, D from 400, E below. |
| Areas complete, could be | The areas in which every story passed, and how many there are when every story that is not proven passes. |
| Skipped on purpose | Stories with a recorded skip (`octane skip`). They count as failed. |
| Not proven | Stories that were skipped, or that failed because the test setup is wrong. They add 0. |
| Stories that did not run | Stories of OCTANE that no report has. They add 0. |
| Not rated | Stories whose `Spec-Ref` names no known section. They do not count. |
| Set | A short hash of the story ids. Compare two scores only when it is the same. |

`--against` compares the two CSMSs for each OCPP version, not over all versions. The one
with the higher score of the version ranks higher. When both have the same, the
number of stories that passed decides. Only the stories that both reports have count.

**Exit codes.** `0` when there is a score, whatever it is; `64` for a wrong
report, file or flag.

---

## octane trend

Show how the results of a CSMS change from run to run (ADR 0039): one bar for each
run, for each OCPP version, the oldest run first. It runs no story and contacts no
CSMS.

```text
octane trend [report]... [flags]
```

Each argument is an `octane.json` file, or a report directory, which gives all its
runs. Without an argument it reads `reports/`.

| Flag | Type | Default | Description |
|---|---|---|---|
| `--last` | int | `20` | How many runs to show for each OCPP version, the last ones. `0` shows all. |
| `--connection` | string | `` | Only the runs with this connection profile, by path or by name. Needed when the reports name more than one profile. |
| `--format` | string | `text` | `text` or `json`. |

```text
$ octane trend
█ passed  ▓ failed  ▒ skipped on purpose  ░ cannot run  · not run yet

OCPP 1.6   stories 79   runs 3 of 3   2026-12-01 to 2026-12-16

RUN                                                    PASS  FAIL  SKIP  BLOCK  TODO  SCORE
12-01 10:00  █████▓▓▓▓▓▓▓▓▓▓░························  9     20    0     1      49    4.6% E
12-06 10:00  ███████████████▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓░░░░░  29    40    0     10     0     28.8% E
12-16 10:00  ███████████████████████▓▓▓▓▓▓▓▓▓▓▓▓▒▒▒░░  46    23    6     4      0     57.8% D

First to last: passed +37, failed +3, skipped +6, score +53.2%
```

A bar shows the last result of every story up to that run. So a run of a few
stories changes only these stories, and is no drop.

- `SKIP` is a story that a person decided not to run (`octane skip`). It counts as
  failed.
- `BLOCK` is a story that gave no answer: it cannot run against this CSMS, a
  prerequisite failed, or the test setup is wrong.
- `TODO` is a story that only a later run has.
- `SCORE` is the part of the OCPP version that works. It has the formula of `octane score`,
  with the last result of each story up to that run.

The chart goes back as far as the reports that you keep.

**Exit codes.** `0` when there is a chart; `64` for a wrong report or flag.

---

## octane keywords list

Print all keywords registered in the global keyword registry.

**Synopsis**

```
octane keywords list [flags]
```

Keywords are printed sorted by layer (primitive first, then domain),
OCPP version, and pattern. Each line has the form:

```
[<layer>] [<ocpp-version>] <pattern>
```

**Exit codes:** `0` always.

---

## octane keywords resolve

Resolve a step text to a keyword pattern.

**Synopsis**

```
octane keywords resolve <step-text> [flags]
```

Matches `<step-text>` against the registered keywords of each OCPP version. For
each match, prints the pattern, layer, and OCPP version. On no match,
prints a `no match` message and the closest suggestion, if one
differs in 5 letters or fewer. The values of the step do not count.

**Exit codes:** `0` always (no match is not an error at the CLI level).

---

## octane cache info

Print the effective cache directory location.

**Synopsis**

```
octane cache info [flags]
```

The directory is resolved by the following chain: `--cache-dir` flag,
then `OCTANE_CACHE_DIR` env var, then `cacheDir` of `octane.yml`, then `$XDG_CACHE_HOME/octane/cache`,
then `$HOME/.cache/octane/cache`.

**Exit codes:** `0` on success; `2` if the home directory cannot be
determined.

---

## octane cache prune

Remove cache entries that are older than `--max-age` or whose TTL has
expired.

**Synopsis**

```
octane cache prune [flags]
```

You can run it while another `octane run` uses the cache. It skips the entries in
use.

**Flags**

| Flag | Type | Default | Description |
|---|---|---|---|
| `--max-age` | duration | `24h` | Remove entries whose `WrittenAt` timestamp is older than this value. |

**Exit codes:** `0` on success; `2` on I/O error.

---

## octane cache clear

Remove all result entries from the cache.

**Synopsis**

```
octane cache clear [flags]
```

Removes the `results/` subdirectory and recreates it empty. The cache
directory structure (`version.json`, `locks/`) is preserved.

**Exit codes:** `0` on success; `2` on I/O error.

---

## octane cache key

Print the cache key SHA-256 hash for a story ID.

**Synopsis**

```
octane cache key <story-id> [flags]
```

Prints the hex digest of a cache key for the given story ID. The
remaining key components (CSMS endpoint, story content, parameters) are
filled with placeholder values. The key of a stored result covers the
real values, so this hash does not name a stored result.

**Exit codes:** `0` always.

---

## octane completion

Generate shell completion scripts for octane.

**Synopsis**

```
octane completion [bash|zsh|fish|powershell] [flags]
```

**Shells**

| Shell | Load in current session |
|---|---|
| `bash` | `source <(octane completion bash)` |
| `zsh` | `source <(octane completion zsh)` |
| `fish` | `octane completion fish \| source` |
| `powershell` | `octane completion powershell \| Out-String \| Invoke-Expression` |

**Exit codes:** `0` on success; `64` for an unsupported shell name; `2`
on I/O error writing the script.
