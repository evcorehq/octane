#!/usr/bin/env bats
# SPDX-License-Identifier: MIT
#
# Tests of gen-manpages.sh. Each test runs the script in a temporary Git
# repository with a fake bin/octane and a fake scdoc, because the script
# finds the repository root with git.

setup() {
  ROOT="${BATS_TEST_TMPDIR}/repo"
  FAKEBIN="${BATS_TEST_TMPDIR}/fakebin"
  mkdir -p "${ROOT}/bin" "${ROOT}/docs/man" "${FAKEBIN}"
  git init --quiet "${ROOT}"
  SCRIPT="${BATS_TEST_DIRNAME}/gen-manpages.sh"
  echo "config source" > "${ROOT}/docs/man/octane.yml.5.scd"
  echo "stories source" > "${ROOT}/docs/man/octane-stories.7.scd"
  # PATH for the script: the fakes, then the tools the script needs. The
  # real scdoc, if installed, stays out.
  for tool in bash git rm mkdir basename find sort cat tr; do
    ln -s "$(PATH="/usr/local/bin:/usr/bin:/bin" command -v "${tool}")" "${FAKEBIN}/${tool}"
  done
}

# fake_octane writes a bin/octane whose gen-manpages writes one page into
# the directory after --out, or none when the argument is "empty".
fake_octane() {
  if [[ "${1:-}" == "empty" ]]; then
    printf '#!/bin/sh\nexit 0\n' > "${ROOT}/bin/octane"
  else
    printf '#!/bin/sh\necho page > "$5/octane.1"\n' > "${ROOT}/bin/octane"
  fi
  chmod +x "${ROOT}/bin/octane"
}

# fake_scdoc writes a scdoc that copies its input in upper case.
fake_scdoc() {
  printf '#!/bin/sh\ntr a-z A-Z\n' > "${FAKEBIN}/scdoc"
  chmod +x "${FAKEBIN}/scdoc"
}

@test "it fails when bin/octane is missing" {
  fake_scdoc
  cd "${ROOT}"
  PATH="${FAKEBIN}" run bash "${SCRIPT}"
  [ "${status}" -eq 1 ]
  [[ "${output}" == *"run 'make build' first"* ]]
}

@test "it fails when scdoc is not on PATH" {
  fake_octane
  cd "${ROOT}"
  PATH="${FAKEBIN}" run bash "${SCRIPT}"
  [ "${status}" -eq 1 ]
  [[ "${output}" == *"scdoc not on PATH"* ]]
}

@test "it writes sections 1, 5 and 7" {
  fake_octane
  fake_scdoc
  cd "${ROOT}"
  PATH="${FAKEBIN}" run bash "${SCRIPT}"
  [ "${status}" -eq 0 ]
  [ -f "${ROOT}/build/man/man1/octane.1" ]
  [ "$(cat "${ROOT}/build/man/man5/octane.yml.5")" = "CONFIG SOURCE" ]
  [ "$(cat "${ROOT}/build/man/man7/octane-stories.7")" = "STORIES SOURCE" ]
}

@test "it removes pages of an earlier run" {
  fake_octane
  fake_scdoc
  mkdir -p "${ROOT}/build/man/man1"
  : > "${ROOT}/build/man/man1/stale.1"
  cd "${ROOT}"
  PATH="${FAKEBIN}" run bash "${SCRIPT}"
  [ "${status}" -eq 0 ]
  [ ! -e "${ROOT}/build/man/man1/stale.1" ]
}

@test "it fails when octane writes no section 1 page" {
  fake_octane empty
  fake_scdoc
  cd "${ROOT}"
  PATH="${FAKEBIN}" run bash "${SCRIPT}"
  [ "${status}" -eq 1 ]
  [[ "${output}" == *"produced no Section 1 output"* ]]
}
