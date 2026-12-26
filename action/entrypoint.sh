#!/usr/bin/env bash
# SPDX-License-Identifier: MIT
#
# entrypoint.sh — Docker ENTRYPOINT for the octane-action.
#
# Translates GitHub Actions INPUT_* environment variables into
# octane CLI flags and runs the conformance suite.
#
# CLI shape:
#   octane [global-flags] run [run-flags] <story-paths...>
#
# Outputs written to $GITHUB_OUTPUT:
#   exit-code   — numeric exit code from octane run
#   report-path — the report directory (INPUT_REPORT_DIR or "reports/")
#   compare-exit-code — exit code of octane compare, when INPUT_COMPARE_TO
#                       names a baseline report
#   score-path  — the score as JSON, when INPUT_SCORE is "true"

set -euo pipefail

# The tests of this script set another program.
OCTANE_BIN="${OCTANE_BIN:-/usr/local/bin/octane}"

# ---------------------------------------------------------------------------
# Build global (persistent) flags
# ---------------------------------------------------------------------------

GLOBAL_ARGS=()

if [[ -n "${INPUT_CONFIG:-}" ]]; then
    GLOBAL_ARGS+=(--config "${INPUT_CONFIG}")
fi

if [[ "${INPUT_NO_CACHE:-false}" == "true" ]]; then
    GLOBAL_ARGS+=(--no-cache)
fi

if [[ -n "${INPUT_CACHE_DIR:-}" ]]; then
    GLOBAL_ARGS+=(--cache-dir "${INPUT_CACHE_DIR}")
fi

# ---------------------------------------------------------------------------
# Build run-subcommand flags
# ---------------------------------------------------------------------------

RUN_ARGS=()

if [[ -z "${INPUT_CSMS_ENDPOINT:-}${INPUT_CONNECTION:-}" ]]; then
    echo "octane-action: the input csms-endpoint or connection is required" >&2
    exit 64
fi

if [[ -n "${INPUT_CSMS_ENDPOINT:-}" ]]; then
    RUN_ARGS+=(--csms-endpoint "${INPUT_CSMS_ENDPOINT}")
fi

if [[ -n "${INPUT_CONNECTION:-}" ]]; then
    RUN_ARGS+=(--connection "${INPUT_CONNECTION}")
fi

RUN_ARGS+=(--report-dir "${INPUT_REPORT_DIR:-reports/}")

if [[ -n "${INPUT_REPORT_FORMATS:-}" ]]; then
    RUN_ARGS+=(--report-format "${INPUT_REPORT_FORMATS}")
fi

if [[ -n "${INPUT_CONTROL_ENDPOINT:-}" ]]; then
    RUN_ARGS+=(--control-endpoint "${INPUT_CONTROL_ENDPOINT}")
fi

if [[ -n "${INPUT_FLEET_ENDPOINT:-}" ]]; then
    RUN_ARGS+=(--fleet-endpoint "${INPUT_FLEET_ENDPOINT}")
fi

if [[ -n "${INPUT_FLEET_CSMS_ENDPOINT:-}" ]]; then
    RUN_ARGS+=(--fleet-csms-endpoint "${INPUT_FLEET_CSMS_ENDPOINT}")
fi

if [[ -n "${INPUT_CSMS_BASIC_AUTH_ENDPOINT:-}" ]]; then
    RUN_ARGS+=(--csms-basic-auth-endpoint "${INPUT_CSMS_BASIC_AUTH_ENDPOINT}")
fi

if [[ -n "${INPUT_CSMS_TLS_ENDPOINT:-}" ]]; then
    RUN_ARGS+=(--csms-tls-endpoint "${INPUT_CSMS_TLS_ENDPOINT}")
fi

if [[ -n "${INPUT_CSMS_CA_FILE:-}" ]]; then
    RUN_ARGS+=(--csms-ca-file "${INPUT_CSMS_CA_FILE}")
fi

if [[ -n "${INPUT_CSMS_CLIENT_CERTIFICATE_ENDPOINT:-}" ]]; then
    RUN_ARGS+=(--csms-client-certificate-endpoint "${INPUT_CSMS_CLIENT_CERTIFICATE_ENDPOINT}")
fi

if [[ -n "${INPUT_CSMS_TLS_ECDSA_ENDPOINT:-}" ]]; then
    RUN_ARGS+=(--csms-tls-ecdsa-endpoint "${INPUT_CSMS_TLS_ECDSA_ENDPOINT}")
fi

if [[ -n "${INPUT_CSMS_CLIENT_CERTIFICATE_ECDSA_ENDPOINT:-}" ]]; then
    RUN_ARGS+=(--csms-client-certificate-ecdsa-endpoint "${INPUT_CSMS_CLIENT_CERTIFICATE_ECDSA_ENDPOINT}")
fi

if [[ -n "${INPUT_STATION_CERT_FILE:-}" ]]; then
    RUN_ARGS+=(--station-cert-file "${INPUT_STATION_CERT_FILE}")
fi

if [[ -n "${INPUT_STATION_KEY_FILE:-}" ]]; then
    RUN_ARGS+=(--station-key-file "${INPUT_STATION_KEY_FILE}")
fi

if [[ -n "${INPUT_STATION_EXPIRED_CERT_FILE:-}" ]]; then
    RUN_ARGS+=(--station-expired-cert-file "${INPUT_STATION_EXPIRED_CERT_FILE}")
fi

if [[ -n "${INPUT_STATION_OTHER_CERT_FILE:-}" ]]; then
    RUN_ARGS+=(--station-other-cert-file "${INPUT_STATION_OTHER_CERT_FILE}")
fi

if [[ -n "${INPUT_VALUES_FILE:-}" ]]; then
    RUN_ARGS+=(--values-file "${INPUT_VALUES_FILE}")
fi

if [[ -n "${INPUT_FAIL_ON:-}" ]]; then
    RUN_ARGS+=(--fail-on "${INPUT_FAIL_ON}")
fi

if [[ -n "${INPUT_OCPP_VERSION:-}" ]]; then
    RUN_ARGS+=(--ocpp-version "${INPUT_OCPP_VERSION}")
fi

# The filters take lists, separated by spaces.
add_filter() {
    local flag="$1" values value
    read -ra values <<< "$2"
    for value in "${values[@]}"; do
        RUN_ARGS+=("${flag}" "${value}")
    done
}

add_filter --story "${INPUT_STORY:-}"
add_filter --tag "${INPUT_TAG:-}"
add_filter --spec "${INPUT_SPEC:-}"
add_filter --match "${INPUT_MATCH:-}"

if [[ -n "${INPUT_FAILED_FROM:-}" ]]; then
    RUN_ARGS+=(--failed-from "${INPUT_FAILED_FROM}")
fi

if [[ -n "${INPUT_SKIPS:-}" ]]; then
    RUN_ARGS+=(--skips "${INPUT_SKIPS}")
fi

if [[ "${INPUT_IGNORE_SKIPS:-false}" == "true" ]]; then
    RUN_ARGS+=(--ignore-skips)
fi

if [[ -n "${INPUT_PROGRESS:-}" ]]; then
    RUN_ARGS+=(--progress "${INPUT_PROGRESS}")
fi

if [[ -n "${INPUT_SHARD:-}" ]]; then
    RUN_ARGS+=(--shard "${INPUT_SHARD}")
fi

if [[ -n "${INPUT_MAX_PARALLEL:-}" && "${INPUT_MAX_PARALLEL}" != "1" ]]; then
    RUN_ARGS+=(--max-parallel "${INPUT_MAX_PARALLEL}")
fi

if [[ "${INPUT_INSECURE_SKIP_VERIFY:-false}" == "true" ]]; then
    RUN_ARGS+=(--insecure-skip-verify)
fi

# ---------------------------------------------------------------------------
# Resolve story paths — split on whitespace/newlines for glob expansion
# ---------------------------------------------------------------------------

read -ra STORY_PATHS <<< "${INPUT_STORIES:-scenarios/}"

# ---------------------------------------------------------------------------
# Execute octane — temporarily disable errexit so we can capture exit code
# ---------------------------------------------------------------------------

set +e
"${OCTANE_BIN}" "${GLOBAL_ARGS[@]}" run "${RUN_ARGS[@]}" "${STORY_PATHS[@]}"
OCTANE_EXIT=$?
set -e

# ---------------------------------------------------------------------------
# Write outputs to GITHUB_OUTPUT
# ---------------------------------------------------------------------------

REPORT_DIR="${INPUT_REPORT_DIR:-reports/}"

# ---------------------------------------------------------------------------
# Show report.md in the summary of the job. The names of the run directories
# sort by time, so the last one is that of this run.
# ---------------------------------------------------------------------------

if [[ -n "${GITHUB_STEP_SUMMARY:-}" && "${OCTANE_EXIT}" -le 1 ]]; then
    shopt -s nullglob
    RUN_DIRS=("${REPORT_DIR%/}"/*/octane.json)
    shopt -u nullglob

    if [[ "${#RUN_DIRS[@]}" -gt 0 ]]; then
        MARKDOWN="${RUN_DIRS[-1]%octane.json}report.md"
        [[ ! -f "${MARKDOWN}" ]] || cat "${MARKDOWN}" >> "${GITHUB_STEP_SUMMARY}"
    fi
fi

# ---------------------------------------------------------------------------
# Compare with a baseline report, when one is given
# ---------------------------------------------------------------------------

COMPARE_EXIT=""

if [[ -n "${INPUT_COMPARE_TO:-}" ]]; then
    set +e
    "${OCTANE_BIN}" compare "${INPUT_COMPARE_TO}" "${REPORT_DIR}"
    COMPARE_EXIT=$?
    set -e
fi

# ---------------------------------------------------------------------------
# Rate the CSMS. Exit codes 0 and 1 are those of a run that ended: any other
# one leaves no new report to rate. A score never fails the step.
# ---------------------------------------------------------------------------

SCORE_PATH=""

if [[ "${INPUT_SCORE:-false}" == "true" && "${OCTANE_EXIT}" -le 1 ]]; then
    if SCORE_TEXT="$("${OCTANE_BIN}" score "${REPORT_DIR}")"; then
        SCORE_PATH="${REPORT_DIR%/}/score.json"
        "${OCTANE_BIN}" score --format json "${REPORT_DIR}" > "${SCORE_PATH}"
        printf '%s\n' "${SCORE_TEXT}"

        if [[ -n "${GITHUB_STEP_SUMMARY:-}" ]]; then
            printf '## Octane score\n\n```text\n%s\n```\n' "${SCORE_TEXT}" >> "${GITHUB_STEP_SUMMARY}"
        fi
    else
        echo "octane-action: this run has no score" >&2
    fi
fi

if [[ -n "${GITHUB_OUTPUT:-}" ]]; then
    printf 'exit-code=%d\n' "${OCTANE_EXIT}" >> "${GITHUB_OUTPUT}"
    printf 'report-path=%s\n' "${REPORT_DIR}"   >> "${GITHUB_OUTPUT}"
    printf 'compare-exit-code=%s\n' "${COMPARE_EXIT}" >> "${GITHUB_OUTPUT}"
    printf 'score-path=%s\n' "${SCORE_PATH}" >> "${GITHUB_OUTPUT}"
fi

if [[ "${OCTANE_EXIT}" -ne 0 ]]; then
    exit "${OCTANE_EXIT}"
fi

exit "${COMPARE_EXIT:-0}"
