#!/usr/bin/env bash
# SPDX-License-Identifier: MIT
#
# Runs the example adapters of the guide "Build an adapter" against the API that
# the guide describes, and lets `octane adapter check` judge them.
set -euo pipefail

cd "$(dirname "$0")"
work="$(mktemp -d)"
trap 'kill $(jobs -p) 2>/dev/null || true; rm -rf "${work}"' EXIT

(cd ../.. && go build -o "${work}/octane" ./cmd/octane)
(cd go && go vet ./... && go build -o "${work}/adapter" .)

export CSMS_API_URL=http://127.0.0.1:18080 CSMS_API_KEY=example
export CONTROL_TOKEN=example-token OCTANE_CONTROL_TOKEN=example-token
python3 my_csms.py 18080 2>"${work}/csms.log" &

wait_for() {
  for _ in $(seq 50); do
    (exec 3<>"/dev/tcp/127.0.0.1/$1") 2>/dev/null && return
    sleep 0.1
  done
  echo "nothing listens on port $1" >&2
  return 1
}

# check <name> <port> <command...>
check() {
  local name="$1" port="$2"
  shift 2
  CONTROL_LISTEN_ADDRESS="127.0.0.1:${port}" "$@" 2>"${work}/${name}.log" &
  wait_for "${port}"
  echo "== ${name}"
  "${work}/octane" adapter check "http://127.0.0.1:${port}" | tee "${work}/${name}.txt"
}

wait_for 18080
check python 18101 python3 python/adapter.py
check go 18102 "${work}/adapter"

# The guide says that both do the same.
diff <(cut -c1-61 "${work}/python.txt") <(cut -c1-61 "${work}/go.txt")
