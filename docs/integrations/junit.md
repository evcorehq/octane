# JUnit XML in CI systems

Every `octane run` writes `<report-dir>/<run-id>/junit.xml`. A CI system shows each
story as a test, and follows it from build to build. See
[reports](../concepts/reports.md#junit-xml-junitxml) for the mapping.

`octane run` ends with exit code 1 when a story failed. So each example publishes
the results also after a failed step.

## GitLab CI

```yaml
ocpp-conformance:
  image: ghcr.io/evcorehq/octane:v0
  script:
    - octane run scenarios/v16 --csms-endpoint ws://csms:9210
  artifacts:
    when: always
    paths:
      - reports/
    reports:
      junit: reports/*/junit.xml
```

A complete pipeline is in [`examples/ci/gitlab-ci`](../../examples/ci/gitlab-ci).

## GitHub Actions

GitHub shows no JUnit files itself. An action does, for example
[action-junit-report](https://github.com/mikepenz/action-junit-report):

```yaml
permissions:
  contents: read
  checks: write

steps:
  - uses: evcorehq/octane/action@v0
    with:
      csms-endpoint: wss://csms.example.org/ocpp
      stories: scenarios/v16/

  - uses: mikepenz/action-junit-report@v6
    if: always()
    with:
      report_paths: reports/*/junit.xml
```

## Jenkins

The JUnit plugin sets the build to unstable when a story failed, so the step itself
must not fail the build:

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

## Azure DevOps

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

## Shards

Each shard writes its own `junit.xml`. The CI system merges them: the pattern
`reports/*/junit.xml` takes all files. A prerequisite can run in more than one
shard. The name of the suite holds the shard, such as `OCPP 1.6 (shard 1/4)`, so
both results stay.

## What each system reads

| In `junit.xml`          | GitLab                         | Jenkins (JUnit plugin)  | Azure DevOps               |
|-------------------------|--------------------------------|-------------------------|----------------------------|
| `testcase@classname`    | Suite of the test              | Package and class       | Test file                  |
| `failure`               | Failed                         | Failed                  | Failed                     |
| `error`                 | Error                          | Failed                  | Failed                     |
| `skipped`               | Skipped                        | Skipped                 | Not executed               |
| `system-out` of a story | With the result                | Standard output         | Attached to a failed test  |
| `properties` of a suite | Not read                       | Kept with the suite     | Not read                   |

GitLab limits a file to 30 MB, and all files of a job to 100 MB. The report of a run
of all stories is far smaller, because it has no wire traces.
