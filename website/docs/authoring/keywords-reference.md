---
sidebar_position: 2
---

# Keywords Reference

Keywords are the executable vocabulary of stories. Each `Given` / `When` /
`Then` / `And` step is matched to a keyword — a typed Go function that
performs one wire action and asserts the result.

## The keyword model

A keyword is a `Pattern` + `Func` pair registered against a layer and an
OCPP version. Patterns contain typed placeholders written `{name:type}`:

```go
registry.Register(api.Keyword{
    Layer:       api.LayerDomain,
    OCPPVersion: api.OCPP16,
    Pattern: "station {station:string} sends BootNotification " +
        "with reason {reason:string}",
    Func: sendBootNotification,
})
```

### Placeholder types

| Type | Matches | Example value |
|---|---|---|
| `string` | a quoted or bare token | `"CP01"`, `Accepted` |
| `int` | an integer | `1`, `86400` |
| `float` | a decimal | `3.14` |
| `bool` | `true` / `false` | `true` |
| `duration` | a Go duration | `30s`, `5m` |
| `station` | a station handle | `CP01` |
| `any` | an opaque value (primitive layer) | a raw frame |

## Two layers, deterministic resolution

Keywords live in two sub-layers (see [architecture](../concepts/architecture.md)):

- **Domain** — the messages of OCPP 1.6, 2.0.1 and 2.1 (the bulk of what you
  write).
- **Primitive** — raw transport, an escape hatch for behavior the domain
  layer does not cover.

For each step, OCTANE matches **domain keywords first** (scoped to the
story's OCPP version); if none match, it falls back to **primitive**
keywords. A step that matches neither fails, and the report names the nearest
pattern. It counts as a fault of the test setup, not of the CSMS.

:::tip Inspect the registry at runtime
`octane keywords list` is the authoritative catalog for *your* build — it
prints `[<layer>] [<ocpp-version>] <pattern>` for every registered keyword.
`octane keywords resolve "<step text>"` shows which pattern a step resolves
to, or the closest suggestion.
:::

The [keyword catalog](../reference/keyword-catalog.mdx) lists every keyword. The
rest of this page explains the ones that need more than their name.

## OCPP 1.6 and OCPP 2.x are written differently

OCPP 1.6 has a keyword for each message, with the fields as words:

```text
When  station "CP01" sends BootNotification with reason "PowerUp"
Then  the CSMS responds with status "Accepted" within 30 seconds
```

OCPP 2.0.1 and 2.1 have a few keywords for all messages. The step writes the
payload as the specification does (ADR 0029):

```text
When  station "CP01" sends Heartbeat
Then  the CSMS answers within 10 seconds
```

## Operator steps

The `the operator ...` keywords stand for operator steps. With
`--control-endpoint` set, they call the control contract (ADR 0021);
without it, they log the step for a person and pass. `with fields` lists
the top-level fields of the request payload as `name=value` pairs,
separated by commas, without spaces; each value is a JSON value, for
example `connectorId={connectorId},idTag="{idTag}"`. Without `with fields`
the payload is an empty object.

## Fleets

`a fleet of {count:int} stations charges at the CSMS` starts 1 to 100 virtual
stations with OCPP 1.6 and waits until each has an accepted transaction (ADR
0032). They charge again and again until the story ends. The step needs
`--fleet-endpoint`; without it the story is skipped. The fleet only puts load on
the CSMS: the story passes or fails on the frames of its own stations.

## Security profiles and certificates

The `security profile` keywords connect with a profile of the OCPP 1.6
Security Whitepaper (ADR 0027): `0` without security, `1` with HTTP Basic
authentication, `2` with TLS and HTTP Basic authentication, `3` with TLS and
a client certificate (ADR 0028). A story names only the profile. The
endpoints, the CAs, the password and the certificate come from
`--csms-basic-auth-endpoint`, `--csms-tls-endpoint`,
`--csms-client-certificate-endpoint`, `--csms-ca-file`,
`OCTANE_STATION_PASSWORD`, `--station-cert-file` and `--station-key-file`. A
step that misses a setting ends the story as
`skipped`. A keyword without a security profile takes the one of
`--security-profile`, by default `0` (ADR 0045).

A station can also try to connect with an expired certificate, or with the
certificate of another station (ADR 0041). They come from
`--station-expired-cert-file` and `--station-other-cert-file`.

A CSMS presents an RSA and an ECDSA certificate. When it does so at two
addresses, `--csms-tls-ecdsa-endpoint` and
`--csms-client-certificate-ecdsa-endpoint` name the one with the ECDSA
certificate (ADR 0037). The TLS steps then check both addresses, and each cipher
suite at the address of its certificate.

These keywords cover the messages of the OCPP 1.6 Security Whitepaper.
OCTANE holds one test root certificate and sends it where a request needs
a certificate. `the installed certificate` is the last one that the CSMS
installed in the story, or that test certificate. The algorithm is
`SHA256`, `SHA384` or `SHA512`. The status notifications for logs and
firmware repeat the `requestId` of the request that started the work.
`a new password` is a second password that OCTANE derives from
`OCTANE_STATION_PASSWORD`; no log or report shows it.

## Next

- **[Keyword catalog](../reference/keyword-catalog.mdx)** — every keyword.
- **[Author your first story](./first-story.md)** — see keywords in
  context.
- **[OCPP coverage](../reference/ocpp-coverage.mdx)** — what the stories
  check.
