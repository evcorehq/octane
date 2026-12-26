---
sidebar_position: 4
title: Let a Coding Agent Write It
---

# Let a Coding Agent Write It

A coding agent can write the base of an adapter from the source code of your CSMS, or
from its OpenAPI file. You check its plan before it writes code, and you see the result
run against your CSMS.

## The prompt

Open the agent in an empty directory or in the repository of your CSMS. Fill in the first
lines, remove those that you do not have, and paste the text:

```text
Write an OCTANE control adapter for my CSMS.

Name of the CSMS:      mycsms
Version:               1.2.3
Source code:           /path/to/the/csms
OpenAPI file:          /path/or/https address of openapi.yaml
API address:           http://localhost:8080
OCPP-J address:        ws://localhost:9000
How to start the CSMS: docker compose up
Language:              the language of my CSMS

Read these first:
https://evcorehq.github.io/octane/docs/test-your-csms/build-an-adapter
https://evcorehq.github.io/octane/docs/test-your-csms/control-contract
https://raw.githubusercontent.com/evcorehq/octane/master/docs/control-contract/openapi.yaml

Rules:
- Have evidence for each call: the operation in the OpenAPI file, or the file and
  line in the source code. Never guess a path, a field or a value.
- Use only the public API. Do not write to the database, and do not change the CSMS.
- Never ignore a field. Without a place for it in my API, answer 501.
- Never repeat a command, correct a payload or add a command.
- Read secrets from the environment. Use a test installation only.

Work in this order:
1. Show me a table: each operation and field of the contract, the call of my API, the
   evidence, and "supported", "not supported" or "unknown". Stop until I agree.
2. Write the adapter, with a test for each line of the table against a fake CSMS.
3. Run "octane adapter check" against the real CSMS until nothing breaks the contract.
4. Run the first stories of the guide. For each failure, tell me which side is wrong,
   with the message on the wire. Do not change the adapter to hide a fault of the CSMS.
5. Report what works, what never ran, what is not supported, and the faults of the CSMS.
```

For an adapter in Go, the guide of octane-adapters has
[more detailed steps for the agent](https://github.com/evcorehq/octane-adapters/blob/main/docs/write-an-adapter.md#agentic).

## What to check yourself

- **The table of step 1.** An "unknown" that the agent turns into "supported" is a guess.
- **One token in the web page of your CSMS**, with the status that a story gave it.
- **Each story that is skipped.** Is it a real gap of your CSMS?
- **A retry or a wait in the code.** It can hide a fault.

A green test against a fake CSMS says only that the adapter agrees with the fake. Trust
`octane adapter check` with `--csms-endpoint`, and the stories.
