#!/usr/bin/env bash
# SPDX-License-Identifier: MIT
#
# test-gitlab-example.sh — Local smoke test for the GitLab CI example.
#
# This script is a DOCUMENTATION AID, not a CI gate. Its purpose is to
# give contributors a fast local sanity check without needing a live CSMS
# or a running GitLab instance.
#
# It checks that the YAML file has the required keys and values, and exits 0
# on success. The end-to-end tests run with `make test-e2e`.
#
# Usage:
#   bash scripts/test-gitlab-example.sh

set -euo pipefail

GITLAB_CI_EXAMPLE="examples/ci/gitlab-ci/.gitlab-ci.yml"

# Resolve paths relative to the repository root regardless of where the
# script is invoked from.
REPO_ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
EXAMPLE_FILE="${REPO_ROOT}/${GITLAB_CI_EXAMPLE}"

echo "--- GitLab CI example smoke test ---"
echo "File: ${EXAMPLE_FILE}"

if [[ ! -f "${EXAMPLE_FILE}" ]]; then
  echo "ERROR: example file not found: ${EXAMPLE_FILE}" >&2
  exit 1
fi

echo ""
echo "Running structural validation..."

CONTENT="$(cat "${EXAMPLE_FILE}")"

check_key() {
  local key="$1"
  if ! echo "${CONTENT}" | grep -q "${key}"; then
    echo "ERROR: required key/value not found: ${key}" >&2
    exit 1
  fi
  echo "  OK: found '${key}'"
}

check_key "stages:"
check_key "variables:"
check_key "OCTANE_IMAGE"
check_key "conformance:1.6"

echo "Structural validation passed."

echo ""
echo "Done. All checks passed."
