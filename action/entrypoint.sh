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

# macOS has Bash 3.2, where set -u refuses "${LIST[@]}" of an empty list. So a list
# that can be empty is written as ${LIST[@]+"${LIST[@]}"}.

# The tests of this script set another program.
OCTANE_BIN="${OCTANE_BIN:-/usr/local/bin/octane}"

# GitHub keeps the hyphens in the name of an input: INPUT_CSMS-ENDPOINT. No shell
# variable can have that name, so each one gets a copy with underscores.
while IFS= read -r -d '' ENTRY; do
    NAME="${ENTRY%%=*}"

    if [[ "${NAME}" =~ ^INPUT_[A-Z0-9_-]+$ ]]; then
        printf -v "${NAME//-/_}" '%s' "${ENTRY#*=}"
    fi
done < <(env -0)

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

# add_flag adds a flag of octane run, unless its value is empty.
add_flag() {
    if [[ -n "$2" ]]; then
        RUN_ARGS+=("$1" "$2")
    fi
}

if [[ -z "${INPUT_CSMS_ENDPOINT:-}${INPUT_CONNECTION:-}" ]]; then
    echo "octane-action: the input csms-endpoint or connection is required" >&2
    exit 64
fi

add_flag --csms-endpoint "${INPUT_CSMS_ENDPOINT:-}"
add_flag --connection "${INPUT_CONNECTION:-}"
RUN_ARGS+=(--report-dir "${INPUT_REPORT_DIR:-reports/}")
add_flag --report-format "${INPUT_REPORT_FORMATS:-}"
add_flag --control-endpoint "${INPUT_CONTROL_ENDPOINT:-}"
add_flag --fleet-endpoint "${INPUT_FLEET_ENDPOINT:-}"
add_flag --fleet-csms-endpoint "${INPUT_FLEET_CSMS_ENDPOINT:-}"
add_flag --security-profile "${INPUT_SECURITY_PROFILE:-}"
add_flag --station-id "${INPUT_STATION_ID:-}"
add_flag --csms-basic-auth-endpoint "${INPUT_CSMS_BASIC_AUTH_ENDPOINT:-}"
add_flag --csms-tls-endpoint "${INPUT_CSMS_TLS_ENDPOINT:-}"
add_flag --csms-ca-file "${INPUT_CSMS_CA_FILE:-}"
add_flag --csms-client-certificate-endpoint "${INPUT_CSMS_CLIENT_CERTIFICATE_ENDPOINT:-}"
add_flag --csms-tls-ecdsa-endpoint "${INPUT_CSMS_TLS_ECDSA_ENDPOINT:-}"
add_flag --csms-client-certificate-ecdsa-endpoint "${INPUT_CSMS_CLIENT_CERTIFICATE_ECDSA_ENDPOINT:-}"
add_flag --station-cert-file "${INPUT_STATION_CERT_FILE:-}"
add_flag --station-key-file "${INPUT_STATION_KEY_FILE:-}"
add_flag --station-expired-cert-file "${INPUT_STATION_EXPIRED_CERT_FILE:-}"
add_flag --station-other-cert-file "${INPUT_STATION_OTHER_CERT_FILE:-}"
add_flag --values-file "${INPUT_VALUES_FILE:-}"
add_flag --ocpp-version "${INPUT_OCPP_VERSION:-}"

# The filters take lists, separated by spaces or line ends.
add_filter() {
    local flag="$1" values value
    read -r -d '' -a values <<< "$2" || true
    for value in ${values[@]+"${values[@]}"}; do
        RUN_ARGS+=("${flag}" "${value}")
    done
}

add_filter --story "${INPUT_STORY:-}"
add_filter --tag "${INPUT_TAG:-}"
add_filter --spec "${INPUT_SPEC:-}"
add_filter --match "${INPUT_MATCH:-}"
add_flag --failed-from "${INPUT_FAILED_FROM:-}"
add_flag --skips "${INPUT_SKIPS:-}"

if [[ "${INPUT_IGNORE_SKIPS:-false}" == "true" ]]; then
    RUN_ARGS+=(--ignore-skips)
fi

if [[ "${INPUT_OWN_STATIONS:-false}" == "true" ]]; then
    RUN_ARGS+=(--own-stations)
fi

add_flag --progress "${INPUT_PROGRESS:-}"
add_flag --shard "${INPUT_SHARD:-}"
add_flag --max-parallel "${INPUT_MAX_PARALLEL:-}"

# ---------------------------------------------------------------------------
# Resolve story paths. Without quotes, the shell splits them at spaces and line
# ends, and expands the patterns.
# ---------------------------------------------------------------------------

# shellcheck disable=SC2206
STORY_PATHS=(${INPUT_STORIES:-scenarios/})

# ---------------------------------------------------------------------------
# Execute octane — temporarily disable errexit so we can capture exit code
# ---------------------------------------------------------------------------

REPORT_DIR="${INPUT_REPORT_DIR:-reports/}"

# reports lists the report of each run in the report directory.
reports() {
    (shopt -s nullglob; printf '%s\n' "${REPORT_DIR%/}"/*/octane.json)
}

REPORTS_BEFORE="$(reports)"

set +e
"${OCTANE_BIN}" ${GLOBAL_ARGS[@]+"${GLOBAL_ARGS[@]}"} run "${RUN_ARGS[@]}" \
    ${STORY_PATHS[@]+"${STORY_PATHS[@]}"}
OCTANE_EXIT=$?
set -e

# ---------------------------------------------------------------------------
# Find the report of this run. The directory can hold reports of earlier runs.
# Exit codes 0 and 1 are those of a run that ended. It leaves no new report when
# input failed-from names a report without a failed story: then nothing ran.
# ---------------------------------------------------------------------------

RUN_DIR=""

if [[ "${OCTANE_EXIT}" -le 1 ]]; then
    while IFS= read -r REPORT; do
        if [[ -n "${REPORT}" && $'\n'"${REPORTS_BEFORE}"$'\n' != *$'\n'"${REPORT}"$'\n'* ]]; then
            RUN_DIR="${REPORT%/octane.json}"
        fi
    done < <(reports)
fi

# ---------------------------------------------------------------------------
# Show report.md in the summary of the job.
# ---------------------------------------------------------------------------

if [[ -n "${GITHUB_STEP_SUMMARY:-}" && -n "${RUN_DIR}" && -f "${RUN_DIR}/report.md" ]]; then
    cat "${RUN_DIR}/report.md" >> "${GITHUB_STEP_SUMMARY}"
fi

# ---------------------------------------------------------------------------
# Compare with a baseline report, when one is given.
# ---------------------------------------------------------------------------

COMPARE_EXIT=""

if [[ -n "${INPUT_COMPARE_TO:-}" && -n "${RUN_DIR}" ]]; then
    set +e
    "${OCTANE_BIN}" compare "${INPUT_COMPARE_TO}" "${RUN_DIR}"
    COMPARE_EXIT=$?
    set -e
fi

# ---------------------------------------------------------------------------
# Rate the CSMS after a run that ended. A score never fails the step.
# ---------------------------------------------------------------------------

SCORE_PATH=""

if [[ "${INPUT_SCORE:-false}" == "true" && -n "${RUN_DIR}" ]]; then
    if SCORE_TEXT="$("${OCTANE_BIN}" score "${RUN_DIR}")"; then
        SCORE_PATH="${REPORT_DIR%/}/score.json"
        "${OCTANE_BIN}" score --format json "${RUN_DIR}" > "${SCORE_PATH}"
        printf '%s\n' "${SCORE_TEXT}"

        if [[ -n "${GITHUB_STEP_SUMMARY:-}" ]]; then
            printf '## Octane score\n\n```text\n%s\n```\n' "${SCORE_TEXT}" >> "${GITHUB_STEP_SUMMARY}"
        fi
    else
        echo "octane-action: this run has no score" >&2
    fi
fi

# ---------------------------------------------------------------------------
# Write outputs to GITHUB_OUTPUT
# ---------------------------------------------------------------------------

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
