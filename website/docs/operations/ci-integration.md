---
sidebar_position: 1
---

import {CredentialsNeedNewerRelease} from '@site/src/components/NewOptions';

# CI Integration

OCTANE is built to gate pull requests on OCPP conformance. It runs as the
`octane` CLI in any CI system, or through the `octane-action` GitHub
Action — both wrap the same engine. A run exits `0` when no story
failed and `1` when any did, which is exactly what a required check
needs.

## The shape of a conformance job

Every CI integration follows the same five steps:

1. **Check out** the repository.
2. **Stand up the CSMS** under test (or point at an existing endpoint).
3. **Restore the OCTANE cache** so unchanged stories are skipped.
4. **Run** the conformance suite.
5. **Upload the reports** as artifacts (always, even on failure).

## GitHub Actions

### Using the CLI directly

Use the CLI when you need to set the endpoint explicitly with
`--csms-endpoint`:

```yaml
name: ocpp-conformance
on:
  push: { branches: [main] }
  pull_request: { branches: [main] }

permissions:
  contents: read

concurrency:
  group: octane-${{ github.ref }}
  cancel-in-progress: true

jobs:
  conformance:
    runs-on: ubuntu-latest
    env:
      OCTANE_CACHE_DIR: ${{ github.workspace }}/.octane-cache
    steps:
      - uses: actions/checkout@v7

      - name: Start CSMS
        run: |
          cd test/reference
          docker compose up -d --wait     # CitrineOS on ws://localhost:9210

      - name: Set up Go
        uses: actions/setup-go@v6
        with: { go-version: '1.26' }

      - name: Restore OCTANE cache
        uses: actions/cache@v4
        with:
          path: ${{ env.OCTANE_CACHE_DIR }}
          key: octane-${{ runner.os }}-${{ hashFiles('scenarios/**', 'connections/**', 'octane.yml') }}
          restore-keys: |
            octane-${{ runner.os }}-

      - name: Run conformance
        run: go run ./cmd/octane run scenarios/v16 --csms-endpoint ws://localhost:9210

      - name: Upload reports
        if: always()
        uses: actions/upload-artifact@v7
        with:
          name: octane-reports
          path: reports/
          retention-days: 14
```

### Using the GitHub Action

The published action wraps the binary in a container:

```yaml
      - name: Run OCTANE
        uses: evcorehq/octane/action@v0
        with:
          csms-endpoint: wss://csms.example.org/ocpp
          stories: scenarios/v16/
          report-dir: reports/
```

The action runs in its own container, where `localhost` is that container. For a CSMS
that runs on the runner, use `172.17.0.1`, the address of the runner on the network of
Docker.

#### Action inputs

A list has spaces or line ends between its values.

| Input | Default | Description |
|---|---|---|
| `csms-endpoint` | `` | Base WebSocket URL of the CSMS under test. Required without `connection`. |
| `stories` | `scenarios/` | Paths or patterns (`scenarios/boot*.story`) of `.story` files, or directories. A list. |
| `config` | `octane.yml` | Path to the config file. |
| `cache-dir` | `` | Cache directory override. |
| `report-dir` | `reports/` | Output directory for reports. |
| `report-formats` | `` | Reports to write, separated by commas: `json`, `junit`, `robot`, `html`, `markdown`, `csv`, or `all`. Empty writes the first three; `octane.json` is always written. With `markdown`, the report is also in the summary of the job. |
| `compare-to` | `` | Report to compare this run with, by [`octane compare`](../reference/cli.md). |
| `ocpp-version` | `` | Restrict to stories declaring this version, or `all`. |
| `story`, `tag`, `spec`, `match` | `` | Select stories, as the [flags of `octane run`](../reference/cli.md#select-stories). Each takes a list. |
| `failed-from` | `` | Run only the stories that failed in the report of an earlier run. |
| `skips` | `` | File with the recorded skips of [`octane skip`](../reference/cli.md). Empty takes the file beside the connection profile, or `octane-skips.yaml`. A skipped story does not run and counts as failed. |
| `ignore-skips` | `false` | Run the stories with a recorded skip too. Not together with `skips`. |
| `shard` | `` | Shard index in `N/M` format. |
| `progress` | `` | Watch the run in the log: `text` or `json`. |
| `max-parallel` | `` | Max stories run concurrently. Empty takes `maxParallel` of `octane.yml`, or 1. Keep `1` for one CSMS. |
| `no-cache` | `false` | Bypass the result cache. |
| `score` | `false` | Rate the CSMS after the run with [`octane score`](../reference/cli.md). The score goes to the log, to the summary of the job and to `score.json` in `report-dir`. It never fails the step. |

The addresses, certificates and values of [`octane run`](../reference/cli.md) are
inputs too, under the same names: `connection`, `control-endpoint`,
`csms-tls-endpoint`, `values-file` and so on. The file
[action.yml](https://github.com/evcorehq/octane/blob/main/action/action.yml)
has them all.

#### A CSMS that wants credentials

Give the [security profile](../station-credentials.mdx) and the identity as inputs, and the
password as a secret of the repository:

```yaml
      - uses: evcorehq/octane/action@v0
        with:
          csms-endpoint: wss://csms.example.org/ocpp
          stories: scenarios/v16/
          security-profile: "2"
          station-id: EVSE-0042
        env:
          OCTANE_STATION_PASSWORD: ${{ secrets.STATION_PASSWORD }}
```

Security profile 3 takes `station-cert-file` and `station-key-file` in place of the password.

<CredentialsNeedNewerRelease />

#### Action outputs

| Output | Description |
|---|---|
| `report-path` | Directory containing the generated reports. |
| `exit-code` | Numeric exit code from `octane run`. |
| `compare-exit-code` | Exit code of `octane compare`, when `compare-to` is set and the run ended. |
| `score-path` | Path of `score.json`; empty when `score` is not set, or when there is no score. |

The action runs the image `ghcr.io/evcorehq/octane:v0`, which follows the
latest stable v0.x release. The action runs in its own container, so
`localhost` refers to that container: to reach a CSMS started on the runner
host, use the host's Docker bridge address (for example
`ws://172.17.0.1:9210`).

## GitLab CI

```yaml
ocpp-conformance:
  image: ghcr.io/evcorehq/octane:v0
  services:
    - name: registry.example.com/my-csms:latest   # your CSMS
      alias: csms
  variables:
    OCTANE_CACHE_DIR: "$CI_PROJECT_DIR/.octane-cache"
  cache:
    key:
      files: [scenarios/**, octane.yml]
    paths: [.octane-cache/]
  script:
    - octane run scenarios/v16 --csms-endpoint ws://csms:9210
  artifacts:
    when: always
    paths: [reports/]
    reports:
      junit: reports/*/junit.xml
```

## Test results in the CI system

`junit.xml` makes each story a test of the CI system: it shows the failed ones
in the pull request, and the history of each story from build to build.

A test is known by its class, such as `OCPP 1.6.Core`, and its name, such as
`boot_accepted (CP01)`. Both are the same in every run and every shard, and
differ for each OCPP version and station. A story that failed because of the test
setup is an error, not a failure. See [Reports](./reports.md#junitxml).

### GitLab

`artifacts: reports: junit`, as in the job above. Keep `when: always`, or a run
with failed stories has no results.

### GitHub Actions

GitHub shows no JUnit files itself. An action does, for example
[action-junit-report](https://github.com/mikepenz/action-junit-report):

```yaml
      - name: Show the test results
        if: always()
        uses: mikepenz/action-junit-report@v6
        with:
          report_paths: reports/*/junit.xml
```

The job needs the permission `checks: write` for it.

The OCTANE action can also write a short report to the summary of the job:

```yaml
      - uses: evcorehq/octane/action@v0
        with:
          csms-endpoint: wss://csms.example.org/ocpp
          report-formats: junit,html,markdown
```

`report.html` is in the artifact with the reports.

### Jenkins

The JUnit plugin reads the files. It marks the build as unstable when a story
failed, so let the step itself pass:

```groovy
stage('OCPP conformance') {
  steps {
    catchError(buildResult: 'UNSTABLE', stageResult: 'UNSTABLE') {
      sh 'octane run scenarios/v16 --csms-endpoint ws://csms:9210'
    }
  }
  post {
    always {
      junit 'reports/*/junit.xml'
      archiveArtifacts artifacts: 'reports/**', allowEmptyArchive: true
    }
  }
}
```

### Azure DevOps

```yaml
- script: octane run scenarios/v16 --csms-endpoint ws://localhost:9210
  displayName: OCPP conformance

- task: PublishTestResults@2
  condition: succeededOrFailed()
  inputs:
    testResultsFormat: JUnit
    testResultsFiles: 'reports/*/junit.xml'
    testRunTitle: OCPP conformance
```

## Sharding for fan-out

Large suites split cleanly across parallel workers. Each shard runs a
disjoint subset selected by `sha256(test_id) % M`. Give each shard its own CSMS,
because the stories share the station `CP01`:

```bash
octane run scenarios/v16 --csms-endpoint ws://localhost:9210 --shard 1/4
```

In a GitHub Actions matrix:

```yaml
    strategy:
      matrix:
        shard: ['1/4', '2/4', '3/4', '4/4']
    steps:
      - run: go run ./cmd/octane run scenarios/v16 --csms-endpoint ws://localhost:9210 --shard ${{ matrix.shard }}
```

## Cache strategy

The OCTANE [cache](../concepts/dependency-graph.md) is a content-addressed
file tree designed for CI restoration:

- Key the CI cache on the files that affect results — typically
  `scenarios/**`, `connections/**`, and `octane.yml`.
- Use `restore-keys` (or a `files:` cache key in GitLab) for **partial**
  hits: a commit that touches one scenario invalidates only that
  scenario's entry and reuses the rest.
- Disjoint shards write disjoint key-hash prefixes and merge cleanly.
- Pass `--no-cache` to force a full clean run (for example, a nightly
  validation against a fresh CSMS build).

:::tip Make conformance a required check
Add an aggregate gate job that depends on the conformance job(s) and fail
it unless they all succeeded; mark that job required in branch protection.
:::

## Next

- **[Reports](./reports.md)** — what the artifacts contain.
- **[Troubleshooting](./troubleshooting.md)** — diagnosing CI failures.
- **[CLI reference](../reference/cli.md)** — every flag the job can pass.
