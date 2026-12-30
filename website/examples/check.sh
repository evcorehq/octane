#!/usr/bin/env bash
# SPDX-License-Identifier: MIT
#
# Runs the example adapters of the guide "Build an adapter" against the API that
# the guide describes, and lets `octane adapter check` judge them. Needs Go,
# Python, Node.js, Java with Maven, .NET and Rust.
set -euo pipefail

cd "$(dirname "$0")"
work="$(mktemp -d)"
trap 'kill $(jobs -p) 2>/dev/null || true; rm -rf "${work}"' EXIT

# build <name> <command...>: one build, whose output shows only when it fails
build() {
  local name="$1"
  shift
  "$@" >"${work}/${name}.build" 2>&1 || {
    echo "== ${name} does not build" >&2
    cat "${work}/${name}.build" >&2
    return 1
  }
}

build_java() {
  cd java
  mvn --batch-mode --quiet compile \
    org.apache.maven.plugins:maven-dependency-plugin:3.9.0:build-classpath \
    -Dmdep.outputFile="${work}/java.classpath"
}
build_go() { cd go && go vet ./... && go build -o "${work}/adapter-go" .; }
build_rust() {
  cargo build --locked --manifest-path rust/Cargo.toml
}

build_openapi() { npm ci --prefix openapi --no-fund --no-audit; }

builds=()
build octane go build -C ../.. -o "${work}/octane" ./cmd/octane & builds+=($!)
build go build_go & builds+=($!)
build java build_java & builds+=($!)
build csharp dotnet build csharp/adapter.cs --output "${work}/csharp" \
  -p:TreatWarningsAsErrors=true & builds+=($!)
build rust build_rust & builds+=($!)
build openapi build_openapi & builds+=($!)
for pid in "${builds[@]}"; do wait "${pid}"; done

export CSMS_API_URL=http://127.0.0.1:18080 CSMS_API_KEY=example
export CONTROL_TOKEN=example-token OCTANE_CONTROL_TOKEN=example-token
python3 my_csms.py 18080 2>"${work}/csms.log" &

wait_for() {
  for _ in $(seq 150); do
    (exec 3<>"/dev/tcp/127.0.0.1/$1") 2>/dev/null && return
    sleep 0.1
  done
  echo "nothing listens on port $1" >&2
  return 1
}

# check <name> <port> <command...>
check() {
  local name="$1" port="$2" status
  shift 2
  CONTROL_LISTEN_ADDRESS="127.0.0.1:${port}" "$@" >"${work}/${name}.log" 2>&1 &
  wait_for "${port}" || { cat "${work}/${name}.log" >&2; return 1; }
  echo "== ${name}"
  "${work}/octane" adapter check "http://127.0.0.1:${port}" | tee "${work}/${name}.txt"

  # A station answers a command only after the adapter has answered.
  status="$(curl --silent --output /dev/null --write-out '%{http_code}' \
    --max-time 3.5 --header "Authorization: Bearer ${CONTROL_TOKEN}" --data '{}' \
    "http://127.0.0.1:${port}/v1/stations/OCTANE-CHECK/commands/TriggerMessage?ocppVersion=2.1")" || true
  if [[ "${status}" != 202 ]]; then
    echo "${name}: a command with a late answer got ${status}, want 202" >&2
    return 1
  fi

  # The guide says that all of them do the same.
  diff <(cut -c1-61 "${work}/python.txt") <(cut -c1-61 "${work}/${name}.txt")
}

wait_for 18080
check python 18101 python3 python/adapter.py
check go 18102 "${work}/adapter-go"
check typescript 18103 node typescript/adapter.mts
check java 18104 java -cp "java/target/classes:$(cat "${work}/java.classpath")" Adapter
check csharp 18105 "${work}/csharp/adapter"
check rust 18106 rust/target/debug/my-csms-adapter
# This one reads its routes and its checks from the OpenAPI file, and stops when
# the file is not valid.
check openapi 18107 node openapi/adapter.mts ../../docs/control-contract/openapi.yaml
