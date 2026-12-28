---
sidebar_position: 5
---

# Connection Profiles

OCTANE has no surface for adapting its conformance logic to a particular
CSMS — that is a deliberate constraint (see
[wire conformance](./wire-conformance.md)). What *is* legitimately
CSMS-specific is **connection metadata**: how to reach the system on the
network. That information lives in a small, operator-owned YAML file
called a **connection profile**.

## What a profile is — and is not

A connection profile describes **how to connect**. It is owned by the
operator running the tests, not by the CSMS vendor.

A connection profile **never** contains:

- keyword overrides or alternative step behavior,
- behavioral tolerances or "expected deviations",
- anything that could let a non-conformant CSMS pass a conformance test.

It is network metadata, full stop. Conformance logic lives in
[stories](./stories.md) and the keyword library; profiles stay out of it.

[Set the URLs of your CSMS](../set-the-urls.mdx) is the short guide. This page has every
detail.

## Use a profile

```bash
octane run --connection citrineos scenarios/v16
octane tui --connection ./my-csms.yaml
```

A value with a `/` or the ending `.yaml` is a path. For a name, OCTANE looks for
`<name>.yaml` in these directories, and takes the first one:

1. `./connections`
2. `$XDG_CONFIG_HOME/octane/connections`, by default
   `~/.config/octane/connections`
3. `/etc/octane/connections`

A flag on the command line wins over the profile.

## Fields

```yaml
csmsEndpoint: ws://localhost:7103
csmsTlsEndpoint: wss://localhost:7143
csmsCaFile: tls/ca.pem
controlEndpoint: http://localhost:8100
stationPasswordEnv: MY_CSMS_STATION_PASSWORD
```

| Field | Stands for |
|---|---|
| `csmsEndpoint` | `--csms-endpoint`: the base WebSocket URL of the CSMS, **without** a station path. Required. |
| `securityProfile` | `--security-profile`: how a station signs in when the story names no security profile |
| `stationId` | `--station-id`: the identity that the CSMS knows for the station `CP01` |
| `csmsBasicAuthEndpoint` | `--csms-basic-auth-endpoint` |
| `csmsTlsEndpoint` | `--csms-tls-endpoint` |
| `csmsClientCertificateEndpoint` | `--csms-client-certificate-endpoint` |
| `csmsTlsEcdsaEndpoint` | `--csms-tls-ecdsa-endpoint` |
| `csmsClientCertificateEcdsaEndpoint` | `--csms-client-certificate-ecdsa-endpoint` |
| `csmsCaFile` | `--csms-ca-file`. A relative path starts at the directory of the profile. |
| `controlEndpoint` | `--control-endpoint`: the address of the [control adapter](../test-your-csms/build-an-adapter.mdx) |
| `controlTokenEnv` | The name of the environment variable to read in place of `OCTANE_CONTROL_TOKEN` |
| `stationPasswordEnv` | The name of the environment variable to read in place of `OCTANE_STATION_PASSWORD` |
| `stationTokenEnv` | The name of the environment variable to read in place of `OCTANE_STATION_TOKEN` |

A profile never holds a secret, so you can share it. An unknown field, or a
variable that is named here and empty, ends the command with exit code 64.

OCTANE brings a sample for the reference CSMS, CitrineOS, in its repository:
`connections/citrineos.yaml`.

## Endpoints and station paths

The endpoint is the base WebSocket URL. OCTANE appends a path segment per
simulated station, so `ws://localhost:9210` becomes `ws://localhost:9210/CP01`,
`ws://localhost:9210/CP02`, and so on for each handle the story allocates. A query
stays at the end: `ws://localhost:9210?tenant=1` becomes `ws://localhost:9210/CP01?tenant=1`.

[Station credentials](../station-credentials.md) has the fields for a CSMS that wants a
password, a certificate or a token.

## CitrineOS reference ports

| Port | Purpose | Used by OCTANE |
|---|---|---|
| `9210` | OCPP-J WebSocket (container port 8081) | yes — this is the endpoint |
| `8080` | REST / admin API, inside the container only (not published) | no |

## Next

- **[Getting started](../getting-started.md)** — point OCTANE at a CSMS.
- **[Test your CSMS](../test-your-csms/index.mdx)** — adapters for the operator
  steps.
- **[Configuration schema](../reference/config-schema.md)** — `octane.yml`
  fields and environment variables.
