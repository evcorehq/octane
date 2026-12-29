---
sidebar_position: 1
---

# Introduction

**OCTANE** — *OCPP Conformance Testing & Network Evaluation* — is an
open-source conformance harness for Charging Station Management Systems
(CSMS) that speak **OCPP 1.6J**, **OCPP 2.0.1** or **OCPP 2.1**.

OCTANE impersonates one or more charging stations over the OCPP-J
WebSocket protocol, drives your CSMS through real message exchanges, and
asserts that it responds exactly as the specification requires. It tests
your system **from the charging-station side, at the wire** — the CSMS
under test needs no modification, no admin API, and no sidecar service.
For operator steps, such as asking the CSMS to send a command, OCTANE can
call an optional [control contract](./test-your-csms/build-an-adapter.mdx)
(ADR 0021) that a third-party adapter implements outside the CSMS.

```bash
octane run scenarios/v16 --csms-endpoint ws://localhost:9210 \
  --control-endpoint http://127.0.0.1:8100
```

```text
passed=82 failed=0 skipped=0 cache-hits=0
report-dir=reports/18f4b5e72a48f21e
```

This is the summary of a CSMS that passes every story of OCPP 1.6, with a control
adapter for the operator steps.

## What OCTANE does

- **Drives an unmodified CSMS.** OCTANE speaks OCPP-J natively from the
  station side. It dials your endpoint, exchanges messages, and checks
  the bytes that come back.
- **Signs in as your CSMS wants.** Without credentials, with a password, or with a client
  certificate: every [security profile](./station-credentials.mdx) of OCPP.
- **Runs declarative `.story` files.** Each story is a self-contained
  scenario written in a Gherkin-flavored DSL that reads like English and
  traces to a section of the OCPP specification.
- **Resolves a dependency graph.** Stories declare prerequisites; the
  runner builds a DAG, executes prerequisites first, and a
  content-addressed cache skips anything unchanged since the last run.
- **Emits deterministic reports.** Every run produces a byte-stable
  `octane.json`, a Robot Framework `output.xml` and a `junit.xml` that CI
  systems show as test results.
- **Shows a run while it happens.** [`octane tui`](./operations/tui.md) is a full
  screen with the stories, their steps and every OCPP message.
- **Rates a CSMS.** [`octane score`](./operations/score.md) gives a number from 0 to
  1000, for the areas of OCPP that work.
- **Runs the same way everywhere.** The command `octane run`, the terminal interface
  and the GitHub Action use one engine.

## What OCTANE does not do

- It does **not** inspect CSMS-internal behavior that is invisible on the
  OCPP wire — databases, billing pipelines, audit logs, internal state.
  If the CSMS sends the right bytes in the right order, the story passes.
- It does **not** accept per-CSMS tolerances or behavioral overrides. A
  CSMS deviation is a *finding*, not a configurable exception.
- It does **not** issue or imply formal conformance certification.
  Certification by an external authority is a separate process; OCTANE
  asserts only that observable wire behavior matches what the OCPP
  specification requires for the scenarios it exercises.
- OCTANE targets **OCPP 1.6J**, **OCPP 2.0.1** and **OCPP 2.1**. It does
  **not** implement OCPP-S (SOAP).

:::info Project status
OCTANE is in development, before v1.0.0: commands and report fields can still
change. It has stories for OCPP 1.6, 2.0.1 and 2.1; see
[OCPP coverage](./reference/ocpp-coverage.mdx). The
[changelog](https://github.com/evcorehq/octane/blob/main/CHANGELOG.md) says what each
release has, and what comes in the next one.
:::

## Where to start

- **[Getting started](./getting-started.md)** — go from nothing to a green
  run in about five minutes.
- **[Installation](./installation.md)** — packages for Linux, macOS
  and Windows, `go install`, and the source.
- **[Set the URLs of your CSMS](./set-the-urls.mdx)** — tell OCTANE where your
  CSMS and its adapter are.
- **[Station credentials](./station-credentials.mdx)** — run every story against a CSMS
  that refuses stations without a password or a certificate.
- **[Wire conformance](./concepts/wire-conformance.md)** — the philosophy
  that shapes everything else.
- **[Architecture](./concepts/architecture.md)** — the three-layer model
  (stories → keywords → engine).
- **[Authoring your first story](./authoring/first-story.md)** — write
  and run a conformance scenario from scratch.

For terminal users with the binary installed:

```text
man 7 octane          # concepts overview
man 1 octane-run      # run-command reference
man 5 octane.story    # story DSL reference
man 5 octane.yml      # config file reference
```
