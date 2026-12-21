#!/usr/bin/env bats
# SPDX-License-Identifier: MIT
#
# Tests of gen-completions.sh. Each test runs the script in a temporary
# Git repository with a fake bin/octane, because the script finds the
# repository root with git.

setup() {
  ROOT="${BATS_TEST_TMPDIR}/repo"
  mkdir -p "${ROOT}/bin"
  git init --quiet "${ROOT}"
  SCRIPT="${BATS_TEST_DIRNAME}/gen-completions.sh"
}

# fake_octane writes a bin/octane that prints its arguments.
fake_octane() {
  printf '#!/bin/sh\necho "fake $*"\n' > "${ROOT}/bin/octane"
  chmod +x "${ROOT}/bin/octane"
}

@test "it fails when bin/octane is missing" {
  cd "${ROOT}"
  run bash "${SCRIPT}"
  [ "${status}" -eq 1 ]
  [[ "${output}" == *"run 'make build' first"* ]]
  [ ! -d "${ROOT}/build/completions" ]
}

@test "it fails when bin/octane is not executable" {
  : > "${ROOT}/bin/octane"
  cd "${ROOT}"
  run bash "${SCRIPT}"
  [ "${status}" -eq 1 ]
}

@test "it writes the bash and zsh completions" {
  fake_octane
  cd "${ROOT}"
  run bash "${SCRIPT}"
  [ "${status}" -eq 0 ]
  [ "$(cat "${ROOT}/build/completions/octane.bash")" = "fake completion bash" ]
  [ "$(cat "${ROOT}/build/completions/_octane")" = "fake completion zsh" ]
}

@test "it writes under the repository root from a subdirectory" {
  fake_octane
  mkdir -p "${ROOT}/sub"
  cd "${ROOT}/sub"
  run bash "${SCRIPT}"
  [ "${status}" -eq 0 ]
  [ -f "${ROOT}/build/completions/octane.bash" ]
}

@test "it fails when octane fails" {
  printf '#!/bin/sh\nexit 3\n' > "${ROOT}/bin/octane"
  chmod +x "${ROOT}/bin/octane"
  cd "${ROOT}"
  run bash "${SCRIPT}"
  [ "${status}" -eq 3 ]
}
