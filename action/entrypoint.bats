#!/usr/bin/env bats
# SPDX-License-Identifier: MIT
#
# Tests of entrypoint.sh. A small script stands for octane: it writes the
# arguments of a run to the file args, its run ends with RUN_EXIT, and its score
# with SCORE_EXIT.

setup() {
  cd "${BATS_TEST_TMPDIR}"
  mkdir reports

  cat > octane <<'EOF'
#!/usr/bin/env bash
echo "$*" >> calls
case "$*" in
  *" run "* | "run "*) echo "$*" > args; exit "${RUN_EXIT:-0}" ;;
  "score --format json reports/") echo '{"formulaVersion":1}' ;;
  "score reports/") echo "OCPP 1.6   677"; exit "${SCORE_EXIT:-0}" ;;
  *) echo "unexpected: $*" >&2; exit 99 ;;
esac
EOF
  chmod +x octane

  export OCTANE_BIN="${PWD}/octane" INPUT_CSMS_ENDPOINT="ws://csms.example"
  export GITHUB_OUTPUT="${PWD}/output" GITHUB_STEP_SUMMARY="${PWD}/summary"
  ENTRYPOINT="${BATS_TEST_DIRNAME}/entrypoint.sh"
}

@test "without the input there is no score" {
  run bash "${ENTRYPOINT}"
  [ "${status}" -eq 0 ]
  [[ "${output}" != *"677"* ]]
  grep -qx "score-path=" output
  [ ! -e summary ]
}

@test "the score goes to the log, the summary and score.json" {
  INPUT_SCORE=true run bash "${ENTRYPOINT}"
  [ "${status}" -eq 0 ]
  [[ "${output}" == *"OCPP 1.6   677"* ]]
  grep -q "OCPP 1.6   677" summary
  grep -q "formulaVersion" reports/score.json
  grep -qx "score-path=reports/score.json" output
}

@test "a run with failed stories has a score, and still fails the step" {
  INPUT_SCORE=true RUN_EXIT=1 run bash "${ENTRYPOINT}"
  [ "${status}" -eq 1 ]
  [ -e reports/score.json ]
}

@test "a run that did not end has no score" {
  INPUT_SCORE=true RUN_EXIT=64 run bash "${ENTRYPOINT}"
  [ "${status}" -eq 64 ]
  [ ! -e reports/score.json ]
}

@test "a run without a score does not fail the step" {
  INPUT_SCORE=true SCORE_EXIT=64 run bash "${ENTRYPOINT}"
  [ "${status}" -eq 0 ]
  [[ "${output}" == *"this run has no score"* ]]
  grep -qx "score-path=" output
}

@test "the report formats go to the run, and only when they are set" {
  run bash "${ENTRYPOINT}"
  [ "${status}" -eq 0 ]
  ! grep -q "report-format" args

  INPUT_REPORT_FORMATS="junit,robot" run bash "${ENTRYPOINT}"
  [ "${status}" -eq 0 ]
  grep -q -- "--report-format junit,robot" args
}

@test "report.md of the last run goes to the summary of the job" {
  mkdir -p reports/01A reports/01B
  touch reports/01A/octane.json reports/01B/octane.json
  echo "old report" > reports/01A/report.md

  run bash "${ENTRYPOINT}"
  [ "${status}" -eq 0 ]
  [ ! -e summary ]

  echo "new report" > reports/01B/report.md
  RUN_EXIT=1 run bash "${ENTRYPOINT}"
  [ "${status}" -eq 1 ]
  [ "$(cat summary)" = "new report" ]
}

@test "a run that did not end has no report in the summary" {
  mkdir -p reports/01A
  touch reports/01A/octane.json
  echo "old report" > reports/01A/report.md

  RUN_EXIT=2 run bash "${ENTRYPOINT}"
  [ "${status}" -eq 2 ]
  [ ! -e summary ]
}

@test "the invalid station certificates go to the run" {
  INPUT_STATION_EXPIRED_CERT_FILE="expired.pem" INPUT_STATION_OTHER_CERT_FILE="other.pem" \
    run bash "${ENTRYPOINT}"
  [ "${status}" -eq 0 ]
  grep -q -- "--station-expired-cert-file expired.pem" args
  grep -q -- "--station-other-cert-file other.pem" args
}

@test "the ECDSA addresses go to the run, and only when they are set" {
  run bash "${ENTRYPOINT}"
  [ "${status}" -eq 0 ]
  ! grep -q "ecdsa" args

  INPUT_CSMS_TLS_ECDSA_ENDPOINT="wss://csms:1" INPUT_CSMS_CLIENT_CERTIFICATE_ECDSA_ENDPOINT="wss://csms:2" \
    run bash "${ENTRYPOINT}"
  [ "${status}" -eq 0 ]
  grep -q -- "--csms-tls-ecdsa-endpoint wss://csms:1" args
  grep -q -- "--csms-client-certificate-ecdsa-endpoint wss://csms:2" args
}

@test "the recorded skips go to the run" {
  INPUT_SKIPS=csms.skips.yaml run bash "${ENTRYPOINT}"
  [ "${status}" -eq 0 ]
  grep -q -- "--skips csms.skips.yaml" calls

  INPUT_IGNORE_SKIPS=true run bash "${ENTRYPOINT}"
  [ "${status}" -eq 0 ]
  grep -q -- "--ignore-skips" calls
}

@test "a text input becomes its flag, and an empty one adds none" {
  INPUT_CONNECTION=c.yaml INPUT_FLEET_ENDPOINT=fleet:1 INPUT_FLEET_CSMS_ENDPOINT="" \
    INPUT_VALUES_FILE="my values.yaml" INPUT_FAIL_ON=error INPUT_SHARD=1/2 \
    run bash "${ENTRYPOINT}"
  [ "${status}" -eq 0 ]
  [ "$(cat args)" = "run --csms-endpoint ws://csms.example --connection c.yaml --report-dir reports/ --fleet-endpoint fleet:1 --values-file my values.yaml --fail-on error --shard 1/2 scenarios/" ]
}
