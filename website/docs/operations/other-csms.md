---
sidebar_position: 2
---

# Test another CSMS

OCTANE tests any CSMS that takes OCPP-J connections. Stories that only need a
station run with the address of the CSMS alone. Stories with an operator step,
such as "the CSMS knows this id token as Blocked", also need a control adapter.

## What a control adapter is

A control adapter is a small HTTP server between OCTANE and the API of one CSMS.
OCTANE sends each adapter the same requests: the
[control contract](../concepts/wire-conformance.md#operator-steps-and-the-control-contract).
The adapter does the step in the CSMS, or says that it cannot. It never says
whether a story passes: OCTANE decides that from the messages on the wire.

OCTANE skips a story when the adapter does not support its step.

## Use an adapter that exists

The repository [octane-adapters](https://github.com/evcorehq/octane-adapters)
holds adapters for several CSMSs. Its README lists them, with the settings of
each one.

1. Start your CSMS and its adapter. This example is for EVtivity:

   ```bash
   CONTROL_LISTEN_ADDRESS=127.0.0.1:8100 \
   EVTIVITY_API_URL=http://localhost:7102 \
   EVTIVITY_EMAIL=admin@example.com \
   EVTIVITY_PASSWORD="$MY_PASSWORD" \
     go run github.com/evcorehq/octane-adapters/cmd/evtivity-adapter@main
   ```

2. Write the addresses into a [connection profile](../concepts/profiles.md),
   `connections/my-csms.yaml`:

   ```yaml
   csmsEndpoint: ws://localhost:7103
   controlEndpoint: http://127.0.0.1:8100
   ```

3. Check the adapter, and that a command arrives at a station:

   ```bash
   octane adapter check --connection my-csms
   ```

4. Run the stories:

   ```bash
   octane run --connection my-csms scenarios/v16
   ```

Test only a CSMS that you may test. The stories register stations and id tokens
in it, and the CSMS keeps them. So use a test installation, never production.

## Write an adapter

You can write one for any CSMS that has an API, or a web page that a program can
use.

- **In Go**, copy the template of octane-adapters and follow its guide,
  [Write a control adapter](https://github.com/evcorehq/octane-adapters/blob/main/docs/write-an-adapter.md).
  Its package `control` serves the contract, so you write only the calls to your
  CSMS.
- **In another language**, start from the OpenAPI file of the contract,
  [openapi.yaml](https://github.com/evcorehq/octane/blob/master/docs/control-contract/openapi.yaml).

`octane adapter check http://localhost:8100` shows how far you are. Each operation
`works`, is `not supported`, or `breaks the contract`. An adapter is ready when
nothing breaks the contract. It does not have to support each operation.

## When a story fails

Read the messages on the wire in the [report](./reports.md) first:

- The operator step failed: the error of the adapter is in the log of the story.
- The CSMS sent something else than the step asked for: look at the adapter.
- The CSMS got the right messages and broke the specification: you found a fault
  of the CSMS. Do not change the adapter for it.

## Next

- **[Connection profiles](../concepts/profiles.md)** — all fields.
- **[`octane adapter check`](../reference/cli.md#octane-adapter-check)** — flags
  and exit codes.
- **[Reports](./reports.md)** — what a run writes.
