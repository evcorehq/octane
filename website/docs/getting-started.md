---
sidebar_position: 2
---

# Getting Started

import {GetStories, Install} from '@site/src/components/Install';

This guide takes you from nothing to a passing run in about five minutes. You install
OCTANE, point it at a CSMS, run one story, then run them all.

## Prerequisites

| You need | Why |
|---|---|
| **A reachable CSMS** | The system under test, speaking OCPP-J over WebSocket. This guide uses OCPP 1.6. |
| **Docker** (optional) | The quickest way to stand up the reference CSMS, CitrineOS. |

## 1. Install OCTANE

<Install />

Then get the stories. They are in the repository, not in the packages:

<GetStories then="octane --version" />

[Installation](./installation.md) has the other files, how to verify them, and how to
build from source.

## 2. Stand up a CSMS

OCTANE tests an existing CSMS — it does not provide one. During
development the reference target is [CitrineOS](https://citrineos.github.io/).
Its OCPP-J WebSocket listens on port **9210** (the REST/admin API on 8080
stays inside the container and is not used by OCTANE).

```bash
# From the OCTANE repo — brings up the pinned reference CSMS.
cd test/reference
docker compose up -d --wait
```

The base WebSocket URL is the endpoint **without** a station path —
OCTANE appends `/CP01`, `/CP02`, … per simulated station automatically.

:::tip Your own CSMS
The commands below use `ws://localhost:9210`, the address of CitrineOS. Replace it with
the address of your CSMS. [Set the URLs of your CSMS](./set-the-urls.mdx) shows how, and
how to write it only once.

If your CSMS wants a password or a client certificate, add the options in
[Station credentials](./station-credentials.mdx) to each command.
:::

## 3. Look at `octane.yml`

The repository has an `octane.yml`, and OCTANE reads it from the directory that you
run it in. It holds the values for the placeholders of the OCPP 1.6 stories:

```yaml
storiesDir:  scenarios/v16
ocppVersion: "1.6"
maxParallel: 1
parameters:
  connectorId: "1"
  valid_idTag: "AABBCC"
  # …
```

If you write your own file, keep `parameters`. A story without its values fails.
The address of the CSMS is not in the file, because it changes from one environment
to the next. You give it [as a flag or in a connection profile](./set-the-urls.mdx).

See the [configuration reference](./reference/config-schema.md) for every
field, its default, and the matching environment variable.

## 4. Run your first story

```bash
octane run scenarios/v16 --story station_boot_accepted \
    --csms-endpoint ws://localhost:9210
```

`--story` also runs the stories that this one depends on. Here that is
`station_connection_established`, so the summary counts two stories.

OCTANE establishes the WebSocket connection, identifies itself as the
station declared in the story, drives the OCPP exchange, and asserts the
CSMS response at each step.

## 5. Run the full suite

```bash
octane run --csms-endpoint ws://localhost:9210
```

With no story paths given, OCTANE discovers every `.story` file under
`storiesDir`, resolves the [dependency graph](./concepts/dependency-graph.md)
into topological order, and executes it — skipping anything the cache
already knows passed.

Most stories need an operator step, such as "ask the CSMS to reset this station".
Without a control adapter, OCTANE only logs the step, and the story fails unless a
person does it in time. [Build an adapter](./test-your-csms/build-an-adapter.mdx) to
run them all.

## 6. Watch it on a full screen

The same stories, with every step and OCPP message while they run:

```bash
octane tui scenarios/v16 --csms-endpoint ws://localhost:9210
```

Press `r` to run a story, `R` to run all, and `?` for the other keys.
[The terminal interface](./operations/tui.md) shows more.

## 7. Read the result summary

On completion OCTANE prints a one-line summary and the report location. For a CSMS that
passes every story, with an adapter:

```text
passed=82 failed=0 skipped=0 cache-hits=0
report-dir=reports/18f4b5e72a48f21e
```

| Field | Meaning |
|---|---|
| `passed` | Stories that ran and whose assertions all held. |
| `failed` | Stories that ran with at least one failed assertion. |
| `skipped` | Stories that did not run: a prerequisite failed, or the CSMS or the setup does not offer what the story needs. |
| `cache-hits` | Stories skipped because a cached result was still valid. |

The process [exit code](./reference/exit-codes.md) is `0` when no story
failed and `1` when any story failed — exactly what a CI gate needs. Each
run writes a deterministic `octane.json`, a Robot Framework `output.xml` and a
`junit.xml` under `reports/<run-id>/`; see [Reports](./operations/reports.md).

## Where to go next

- **[Test your CSMS](./test-your-csms/index.mdx)** — your own CSMS, and the adapter for it.
- **[Author your first story](./authoring/first-story.md)** — write a
  conformance scenario from scratch.
- **[Stories](./concepts/stories.md)** — the anatomy of a `.story` file.
- **[CI integration](./operations/ci-integration.md)** — gate pull
  requests on conformance with GitHub Actions or GitLab CI.
- **[CLI reference](./reference/cli.md)** — every subcommand and flag.
