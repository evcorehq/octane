---
sidebar_position: 5
title: Adapters That Exist
---

# Adapters That Exist

The repository [octaneadapters](https://github.com/evcorehq/octaneadapters) has an
adapter for each of these:

| CSMS | OCPP versions of the adapter | Uses |
|---|---|---|
| [CitrineOS](https://github.com/evcorehq/octaneadapters/blob/main/cmd/citrineos-adapter/main.go) | 1.6, 2.0.1, 2.1 | Its REST and GraphQL APIs |
| [Codetics OCPP](https://github.com/evcorehq/octaneadapters/blob/main/cmd/codetics-adapter/main.go) | 1.6, 2.0.1, 2.1 | Its HTTP API |
| [EV Supervision Lite](https://github.com/evcorehq/octaneadapters/blob/main/cmd/evserverlite-adapter/main.go) | 1.6, 2.0.1 | Its REST API |
| [Eveys](https://github.com/evcorehq/octaneadapters/blob/main/cmd/eveys-adapter/main.go) | 1.6 | The REST API of its gateway. The adapter is also the backend of the gateway |
| [EVtivity](https://github.com/evcorehq/octaneadapters/blob/main/cmd/evtivity-adapter/main.go) | 1.6, 2.0.1, 2.1 | Its REST API |
| [nano-csms](https://github.com/evcorehq/octaneadapters/blob/main/cmd/nanocsms-adapter/main.go) | 1.6 | The API of its web page |
| [OCPP CS](https://github.com/evcorehq/octaneadapters/blob/main/cmd/ocppcs-adapter/main.go) | 1.6, 2.0.1 | Its REST API |
| [OpenCPO Core](https://github.com/evcorehq/octaneadapters/blob/main/cmd/opencpo-adapter/main.go) | 1.6 | Its REST API |
| [SteVe](https://github.com/evcorehq/octaneadapters/blob/main/cmd/steve-adapter/main.go) | 1.6 | Its REST API and web pages |

Each link opens the program, whose first lines list its settings. An adapter here says
nothing about how well the CSMS follows OCPP. To measure that with Docker only, see
[Reproduce a score](https://github.com/evcorehq/octaneadapters/blob/main/docs/reproduce-a-score.md).

OCTANE v0.6.0 needs octaneadapters v0.6.0 or later, because the requests name the OCPP
version of each id token and command. An older adapter refuses every id token.

## Use one

1. Start the CSMS, then its adapter. This example is for EVtivity:

   ```bash
   docker run --rm --network host \
     --env CONTROL_LISTEN_ADDRESS=127.0.0.1:8100 \
     --env EVTIVITY_API_URL=http://localhost:7102 \
     --env EVTIVITY_EMAIL=admin@example.com \
     --env EVTIVITY_PASSWORD \
     ghcr.io/evcorehq/octane-adapters/evtivity-adapter:latest
   ```

   With Go, `go run github.com/evcorehq/octaneadapters/cmd/evtivity-adapter@latest` does
   the same.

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

## Start the lab for ISO 15118

Some stories of OCPP 2.0.1 and 2.1 need more than a CSMS: a provider of contract
certificates, its OCSP responder, or a server that takes a log. The `lab` plays these
parties next to any CSMS. It comes with octaneadapters from v0.3.0 on, also as the image
`ghcr.io/evcorehq/octane-adapters/lab`.

Octane reads the values of the lab from a file:

```bash
curl --fail --output values.json http://localhost:8110/values.json
octane run scenarios/v201 --ocpp-version 2.0.1 --connection my-csms --values-file values.json
```

[The guide of the lab](https://github.com/evcorehq/octaneadapters/blob/main/docs/lab.md)
shows the certificates that it needs and how to connect your CSMS to it. Without
`--values-file`, Octane skips the stories that need these values.

## Your CSMS is not here

[Build an adapter](./build-an-adapter.mdx). If your CSMS is open source, you can add it to
the repository.
