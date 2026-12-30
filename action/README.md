# octane-action

GitHub Action wrapper for the [OCTANE](../README.md) OCPP conformance
harness. Runs the same engine as the `octane` CLI; outputs are byte-identical
for identical inputs (constitution principle IV).

The action lives in the `action/` directory of the OCTANE repository and runs
the `ghcr.io/evcorehq/octane` container image.

## Usage

The stories and `octane.yml` come from your repository's workspace.

```yaml
- uses: actions/checkout@v4

- name: OCPP conformance
  uses: evcorehq/octane/action@v0
  with:
    csms-endpoint: wss://csms.example.org/ocpp
    stories: scenarios/v16/

- name: Upload reports
  if: always()
  uses: actions/upload-artifact@v4
  with:
    name: octane-reports
    path: reports/
```

The action runs in its own container, where `localhost` is that container. For a CSMS
that runs on the runner, use `172.17.0.1`, the address of the runner on the network of
Docker.

## Inputs

A list has spaces or line ends between its values.

| Input                  | Required | Default      | Description                                                    |
|------------------------|----------|--------------|----------------------------------------------------------------|
| `csms-endpoint`        | without `connection` | `""` | Base WebSocket URL of the CSMS under test.                     |
| `connection`           | no       | `""`         | Connection profile: a YAML file with the addresses of the CSMS and its control adapter, by path or by name in `connections/` (ADR 0035). Other inputs win over it. |
| `fleet-endpoint`       | no       | `""`         | Host and port of a `vevse serve --backend docker` that runs fleets of stations (ADR 0032). Empty skips the stories that need a fleet. Turns the cache off. |
| `fleet-csms-endpoint`  | no       | `""`         | Base WebSocket URL of the CSMS as the stations of a fleet see it. Default: `csms-endpoint`. |
| `control-endpoint`     | no       | `""`         | Base URL of the control adapter for operator steps (ADR 0021). Set the token in `OCTANE_CONTROL_TOKEN`. |
| `security-profile`     | no       | `""`         | Security profile of a station when the story names none (ADR 0048): `0` to `3`. Empty means `0`, without credentials. |
| `station-id`           | no       | `""`         | Identity that the CSMS knows for the station `CP01` of the stories. Empty means `CP01`. |
| `csms-basic-auth-endpoint` | no   | `""`         | Base WebSocket URL for security profile 1 (ADR 0027). Empty means `csms-endpoint`. Set the station password in `OCTANE_STATION_PASSWORD`. |
| `csms-tls-endpoint`    | no       | `""`         | Base `wss` URL for security profile 2. Empty skips the stories that need it. |
| `csms-ca-file`         | no       | `""`         | PEM file with the CAs that stations trust on TLS connections. Empty means the CAs of the system. |
| `csms-client-certificate-endpoint` | no | `""` | Base `wss` URL for security profile 3 (ADR 0028). Empty means `csms-tls-endpoint`. |
| `csms-tls-ecdsa-endpoint` | no | `""` | Base `wss` URL for security profile 2 where the CSMS presents its ECDSA certificate (ADR 0037). Empty means `csms-tls-endpoint`. |
| `csms-client-certificate-ecdsa-endpoint` | no | `""` | Base `wss` URL for security profile 3 where the CSMS presents its ECDSA certificate (ADR 0037). Empty means `csms-client-certificate-endpoint`, or `csms-tls-ecdsa-endpoint` without it. |
| `station-cert-file`    | no       | `""`         | PEM file with the client certificate of the station for security profile 3. Empty skips the stories that need it. |
| `station-key-file`     | no       | `""`         | PEM file with the private key of `station-cert-file`. |
| `station-expired-cert-file` | no | `""` | PEM file with an expired certificate of the station (ADR 0041), from the same CA and for the same key. Empty skips the stories that need it. |
| `station-other-cert-file` | no | `""` | PEM file with a certificate that has the commonName of another station (ADR 0041), from the same CA and for the same key. Empty skips the stories that need it. |
| `values-file`          | no       | `""`         | JSON file with the values of this run (ADR 0031). Empty skips the stories that need one. |
| `stories`              | yes      | `scenarios/` | Paths or patterns (`scenarios/boot*.story`) of `.story` files, or directories. A list. |
| `config`               | no       | `octane.yml` | Path to the configuration file in the workspace.               |
| `cache-dir`            | no       | `""`         | Cache directory override.                                      |
| `report-dir`           | no       | `reports/`   | Directory for the generated reports.                           |
| `report-formats`       | no       | `""`         | Reports to write, separated by commas: `json`, `junit`, `robot`, `html`, `markdown`, `csv`, or `all`. Empty writes the first three. `octane.json` is always written (ADR 0043). With `markdown`, the report is also in the summary of the job. |
| `ocpp-version`         | no       | `""`         | Restrict the run to stories declaring this OCPP version, or `all`. |
| `story`                | no       | `""`         | Ids of the stories to run, separated by spaces. `*` stands for any text (ADR 0033). |
| `tag`                  | no       | `""`         | Tags, separated by spaces. A story must have all of them.      |
| `spec`                 | no       | `""`         | Sections or use cases, separated by spaces, such as `5.13` or `K01`. |
| `match`                | no       | `""`         | Words that a story must have in its name, id, tags, `Spec-Ref` or path. |
| `failed-from`          | no       | `""`         | Report of an earlier run. Only the stories that failed in it run. Not together with `story`. |
| `skips`                | no       | `""`         | File with the recorded skips of `octane skip` (ADR 0038). Empty takes the file beside the connection profile, or `octane-skips.yaml`. A skipped story does not run and counts as failed. |
| `ignore-skips`         | no       | `false`      | Set to `true` to run the stories with a recorded skip too. Not together with `skips`. |
| `shard`                | no       | `""`         | Shard in `N/M` format, to split stories across parallel jobs.  |
| `progress`             | no       | `""`         | Watch the run in the log: `text` or `json` (ADR 0033).         |
| `max-parallel`         | no       | `""`         | Maximum number of stories run concurrently. Empty takes `maxParallel` of `octane.yml`, or 1. |
| `no-cache`             | no       | `false`      | Set to `true` to bypass the result cache.                      |
| `own-stations`         | no       | `false`      | Set to `true` to give the stations of each story an identity of their own, so that a story does not meet what another one left (ADR 0046). |
| `compare-to`           | no       | `""`         | Baseline `octane.json` or report directory. After the run, `octane compare` checks the new report against it; the step fails when they differ. |
| `score`                | no       | `false`      | Set to `true` to rate the CSMS after the run (`octane score`, ADR 0034). The score goes to the log, to the summary of the job and to `score.json` in `report-dir`. It never fails the step. |

Story parameters come from the `parameters` map in `octane.yml`.

## Outputs

| Output        | Description                                  |
|---------------|----------------------------------------------|
| `report-path` | Directory containing the generated reports.  |
| `exit-code`   | Numeric exit code returned by `octane run`.  |
| `compare-exit-code` | Exit code of `octane compare`; empty when `compare-to` is not set, or when the run did not end. |
| `score-path`  | Path of `score.json`; empty when `score` is not set, or when there is no score. |

## Pinning

The action follows the GitHub convention of a movable major-version tag:

- `evcorehq/octane/action@v0` — latest in the v0.x line (recommended)
- `evcorehq/octane/action@v0.6.0` — pins the action definition

Both forms run the `v0` tag of the container image, which follows the
latest stable v0.x release. For a fully pinned run, use the CLI image
directly at an exact version (see `docs/distribution.md`).

## Credentials

Give secrets as environment variables of the step, never as inputs:

- `OCTANE_STATION_PASSWORD`: the password of the stations for security profiles 1
  and 2 (ADR 0027), as text or in hexadecimal form (ADR 0048).
- `OCTANE_CONTROL_TOKEN`: the bearer token of the control adapter (ADR 0021).

Security profile 3 takes the files of `station-cert-file` and `station-key-file`
(ADR 0028).

## License

MIT. See [`LICENSE`](../LICENSE).
