#!/usr/bin/env bats
# SPDX-License-Identifier: MIT
#
# Tests of entrypoint.sh. A small script stands for octane: it writes the
# arguments of a run to the file args and the report reports/02B, unless NO_REPORT
# is set. Its run ends with RUN_EXIT, and its score with SCORE_EXIT.

bats_require_minimum_version 1.5.0

setup() {
  cd "${BATS_TEST_TMPDIR}"
  mkdir reports

  cat > octane <<'EOF'
#!/usr/bin/env bash
echo "$*" >> calls
case "$*" in
  *" run "* | "run "*)
    echo "$*" > args
    if [ -z "${NO_REPORT:-}" ] && [ "${RUN_EXIT:-0}" -le 1 ]; then
      mkdir -p reports/02B
      touch reports/02B/octane.json
      [ ! -e new.md ] || cp new.md reports/02B/report.md
    fi
    exit "${RUN_EXIT:-0}" ;;
  "compare base reports/02B") echo "differs"; exit 1 ;;
  "score --format json reports/02B") echo '{"formulaVersion":1}' ;;
  "score reports/02B") echo "OCPP 1.6   677"; exit "${SCORE_EXIT:-0}" ;;
  *) echo "unexpected: $*" >&2; exit 99 ;;
esac
EOF
  chmod +x octane

  export OCTANE_BIN="${PWD}/octane"
  export GITHUB_OUTPUT="${PWD}/output" GITHUB_STEP_SUMMARY="${PWD}/summary"
  ACTION_YML="${BATS_TEST_DIRNAME}/action.yml"
}

# action runs the script with inputs such as score=true. GitHub writes the name
# of an input in capitals and keeps its hyphens.
action() {
  local input variables=("INPUT_CSMS-ENDPOINT=ws://csms.example")

  for input in "$@"; do
    variables+=("INPUT_$(tr '[:lower:]' '[:upper:]' <<< "${input%%=*}")=${input#*=}")
  done

  env "${variables[@]}" bash "${BATS_TEST_DIRNAME}/entrypoint.sh"
}

@test "without the input there is no score" {
  run action
  [ "${status}" -eq 0 ]
  [[ "${output}" != *"677"* ]]
  grep -qx "score-path=" output
  [ ! -e summary ]
}

@test "the score goes to the log, the summary and score.json" {
  run action score=true
  [ "${status}" -eq 0 ]
  [[ "${output}" == *"OCPP 1.6   677"* ]]
  grep -q "OCPP 1.6   677" summary
  grep -q "formulaVersion" reports/score.json
  grep -qx "score-path=reports/score.json" output
}

@test "a run with failed stories has a score, and still fails the step" {
  RUN_EXIT=1 run action score=true
  [ "${status}" -eq 1 ]
  [ -e reports/score.json ]
}

@test "a run that did not end has no score" {
  RUN_EXIT=64 run action score=true
  [ "${status}" -eq 64 ]
  [ ! -e reports/score.json ]
}

@test "a run without a score does not fail the step" {
  SCORE_EXIT=64 run action score=true
  [ "${status}" -eq 0 ]
  [[ "${output}" == *"this run has no score"* ]]
  grep -qx "score-path=" output
}

@test "the report formats go to the run, and only when they are set" {
  run action
  [ "${status}" -eq 0 ]
  run ! grep -q "report-format" args

  run action report-formats="junit,robot"
  [ "${status}" -eq 0 ]
  grep -q -- "--report-format junit,robot" args
}

@test "report.md of this run goes to the summary of the job" {
  mkdir -p reports/01A reports/baseline
  touch reports/01A/octane.json reports/baseline/octane.json
  echo "old report" | tee reports/01A/report.md > reports/baseline/report.md

  run action
  [ "${status}" -eq 0 ]
  [ ! -e summary ]

  rm -r reports/02B
  echo "new report" > new.md
  RUN_EXIT=1 run action
  [ "${status}" -eq 1 ]
  [ "$(cat summary)" = "new report" ]
}

@test "a run that did not end has no report in the summary" {
  mkdir -p reports/01A
  touch reports/01A/octane.json
  echo "old report" > reports/01A/report.md

  RUN_EXIT=2 run action
  [ "${status}" -eq 2 ]
  [ ! -e summary ]
}

@test "the invalid station certificates go to the run" {
  run action station-expired-cert-file="expired.pem" station-other-cert-file="other.pem"
  [ "${status}" -eq 0 ]
  grep -q -- "--station-expired-cert-file expired.pem" args
  grep -q -- "--station-other-cert-file other.pem" args
}

@test "the ECDSA addresses go to the run, and only when they are set" {
  run action
  [ "${status}" -eq 0 ]
  run ! grep -q "ecdsa" args

  run action csms-tls-ecdsa-endpoint="wss://csms:1" csms-client-certificate-ecdsa-endpoint="wss://csms:2"
  [ "${status}" -eq 0 ]
  grep -q -- "--csms-tls-ecdsa-endpoint wss://csms:1" args
  grep -q -- "--csms-client-certificate-ecdsa-endpoint wss://csms:2" args
}

@test "the security profile and the identity go to the run, and only when they are set" {
  run action
  [ "${status}" -eq 0 ]
  run ! grep -qE -- "--security-profile|--station-id" args

  run action security-profile=2 station-id=EVSE-7
  [ "${status}" -eq 0 ]
  grep -q -- "--security-profile 2" args
  grep -q -- "--station-id EVSE-7" args
}

@test "the recorded skips go to the run" {
  run action skips=csms.skips.yaml
  [ "${status}" -eq 0 ]
  grep -q -- "--skips csms.skips.yaml" calls

  run action ignore-skips=true
  [ "${status}" -eq 0 ]
  grep -q -- "--ignore-skips" calls
}

@test "own stations go to the run, and only when they are set" {
  action
  run ! grep -q -- "--own-stations" args
  action own-stations=true
  grep -q -- "--own-stations" args
}

@test "max-parallel goes to the run when it is set, also as 1" {
  run action
  [[ "$(cat args)" != *"--max-parallel"* ]]

  run action max-parallel=1
  [[ "$(cat args)" == *"--max-parallel 1 "* ]]
  grep -A 3 "^  max-parallel:" "${ACTION_YML}" | grep -q 'default: ""'
}

@test "the report of this run is compared, not the one with the last name" {
  mkdir -p reports/baseline
  touch reports/baseline/octane.json

  run action compare-to=base score=true
  [ "${status}" -eq 1 ]
  grep -qx "compare base reports/02B" calls
  grep -qx "compare-exit-code=1" output
  grep -q "OCPP 1.6   677" summary
}

@test "without a story to run, an earlier report is not used" {
  mkdir -p reports/01A
  touch reports/01A/octane.json
  echo "old report" > reports/01A/report.md

  NO_REPORT=1 run action compare-to=base score=true failed-from=reports
  [ "${status}" -eq 0 ]
  [[ "$(cat calls)" != *"compare"* ]]
  grep -qx "compare-exit-code=" output
  grep -qx "score-path=" output
  [ ! -e summary ]
}

@test "a run that did not end has nothing to compare" {
  RUN_EXIT=2 run action compare-to=base
  [ "${status}" -eq 2 ]
  [[ "$(cat calls)" != *"compare"* ]]
  grep -qx "compare-exit-code=" output
}

@test "every input of action.yml reaches the script" {
  local input name inputs

  inputs="$(sed -n '/^inputs:/,/^outputs:/s/^  \([a-z-]*\):$/\1/p' "${ACTION_YML}")"
  [ "$(wc -l <<< "${inputs}")" -gt 30 ]

  for input in ${inputs}; do
    name="INPUT_$(tr '[:lower:]-' '[:upper:]_' <<< "${input}")"
    grep -q "{${name}[:}]" "${BATS_TEST_DIRNAME}/entrypoint.sh" || { echo "not read: ${input}"; false; }
  done
}

@test "without an address of the CSMS the step fails" {
  run action csms-endpoint=
  [ "${status}" -eq 64 ]
  [ ! -e args ]
}

@test "inputs of several lines keep every line" {
  run action stories=$'a.story\nb.story\n' tag=$'boot\nlifecycle'
  [ "${status}" -eq 0 ]
  grep -q -- "--tag boot --tag lifecycle a.story b.story$" args
}

@test "a pattern in stories stands for the files that it matches" {
  mkdir stories
  touch stories/boot1.story stories/boot2.story stories/reset.story

  run action "stories=stories/boot*.story none/*.story"
  [ "${status}" -eq 0 ]
  grep -q " stories/boot1.story stories/boot2.story none/\*.story$" args
}

@test "a pattern in a filter goes to octane as it is" {
  touch TC_1 TC_2

  run action "story=TC_*"
  [ "${status}" -eq 0 ]
  grep -qF -- "--story TC_*" args
}
