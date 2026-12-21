#!/usr/bin/env bats
# SPDX-License-Identifier: MIT
#
# Tests of test-gitlab-example.sh. Each test runs a copy of the script in
# a temporary tree, because the script finds the example file from its own
# path.

setup() {
  ROOT="${BATS_TEST_TMPDIR}/repo"
  mkdir -p "${ROOT}/scripts" "${ROOT}/examples/ci/gitlab-ci"
  cp "${BATS_TEST_DIRNAME}/test-gitlab-example.sh" "${ROOT}/scripts/"
  EXAMPLE="${ROOT}/examples/ci/gitlab-ci/.gitlab-ci.yml"
}

# write_example writes an example file that holds every required key
# except the one given.
write_example() {
  local without="${1:-}"
  local key
  : > "${EXAMPLE}"
  for key in "stages:" "variables:" "OCTANE_IMAGE" "conformance:1.6"; do
    if [[ "${key}" != "${without}" ]]; then
      echo "${key}" >> "${EXAMPLE}"
    fi
  done
}

@test "the example in the repository passes" {
  run bash "${BATS_TEST_DIRNAME}/test-gitlab-example.sh"
  [ "${status}" -eq 0 ]
  [[ "${output}" == *"Structural validation passed."* ]]
}

@test "a file with every required key passes" {
  write_example
  run bash "${ROOT}/scripts/test-gitlab-example.sh"
  [ "${status}" -eq 0 ]
  [[ "${output}" == *"Done. All checks passed."* ]]
}

@test "a missing example file fails" {
  run bash "${ROOT}/scripts/test-gitlab-example.sh"
  [ "${status}" -eq 1 ]
  [[ "${output}" == *"ERROR: example file not found"* ]]
}

@test "a missing stages key fails" {
  write_example "stages:"
  run bash "${ROOT}/scripts/test-gitlab-example.sh"
  [ "${status}" -eq 1 ]
  [[ "${output}" == *"required key/value not found: stages:"* ]]
}

@test "a missing conformance job fails" {
  write_example "conformance:1.6"
  run bash "${ROOT}/scripts/test-gitlab-example.sh"
  [ "${status}" -eq 1 ]
  [[ "${output}" == *"required key/value not found: conformance:1.6"* ]]
}

@test "it runs from any working directory" {
  write_example
  cd /
  run bash "${ROOT}/scripts/test-gitlab-example.sh"
  [ "${status}" -eq 0 ]
}

@test "with gitlab-runner on PATH it still skips the live run" {
  write_example
  mkdir -p "${BATS_TEST_TMPDIR}/bin"
  printf '#!/bin/sh\nexit 0\n' > "${BATS_TEST_TMPDIR}/bin/gitlab-runner"
  chmod +x "${BATS_TEST_TMPDIR}/bin/gitlab-runner"
  PATH="${BATS_TEST_TMPDIR}/bin:${PATH}" run bash "${ROOT}/scripts/test-gitlab-example.sh"
  [ "${status}" -eq 0 ]
  [[ "${output}" == *"Skipping live execution."* ]]
}
