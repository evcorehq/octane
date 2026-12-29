# ADR 0035: Adapters for Any CSMS

- **Status:** Accepted
- **Date:** 2026-12-26
- **Deciders:** Project maintainer, Architect
- **Constitution principles touched:** II (Two Surfaces, One Engine) — kept; X
  (Security) — kept; XI (Conformance Is Verified On the Wire) — kept; XII
  (Scenarios Are Declarative) — kept
- **Amends:** ADR 0010 (the schema, the flags and the samples of connection
  profiles), ADR 0021 (where the contract is written down)
- **Amended by:** ADR 0049 (a required member in version 1)

## Context

A control adapter does the operator steps of a story for one CSMS (ADR 0021).
Anyone should be able to write one, in any language. Three things are in the way:

- The contract is spread over seven ADRs. An author has to read all of them to
  learn which members a request can have.
- An author has no way to test an adapter. A mistake in it shows as failed
  stories, which look like faults of the CSMS.
- A run against a CSMS needs up to eight flags. ADR 0010 describes a file for
  them, but the CLI never loaded it, and its schema does not fit the flags that
  came later.

The adapters and the Go SDK live in
[octane-adapters](https://github.com/evcorehq/octane-adapters).

## Decision

### 1. The contract has one description

[docs/control-contract/openapi.yaml](../control-contract/openapi.yaml) describes
version 1 of the control contract in OpenAPI 3.1. It holds every operation,
member, status and error code of ADR 0021, 0027, 0028, 0029 and 0031. The ADRs
keep the reasons. When they differ, the file is right.

A change of the contract changes this file in the same pull request. A test sends
each request of the client in `pkg/control` against it.

The website serves the file at
`https://evcorehq.github.io/octane/control-contract/v1/openapi.yaml`, and each release
has it as `octane-control-contract-v1.yaml`. The number is the version of the contract.
The file names every error status of an operation, because a generator makes nothing
useful from a `default` answer. CI starts an example adapter from the file and
checks it with `octane adapter check`.

An addition that an adapter can answer with `501` stays in version 1. Every other
change needs a version 2 under `/v2`. ADR 0049 makes one exception.

### 2. A connection profile holds the addresses of one CSMS

`octane run --connection <name>` and `octane tui --connection <name>` load a YAML
file. Its keys are the names of the flags that it stands for, as in `octane.yml`:

```yaml
csmsEndpoint: ws://localhost:7103
csmsBasicAuthEndpoint: ws://localhost:7103
csmsTlsEndpoint: wss://localhost:7143
csmsClientCertificateEndpoint: wss://localhost:7143
csmsCaFile: tls/ca.pem
controlEndpoint: http://localhost:8100
controlTokenEnv: EVTIVITY_ADAPTER_TOKEN
stationPasswordEnv: EVTIVITY_STATION_PASSWORD
```

- Only `csmsEndpoint` is required. An unknown key is an error.
- A flag on the command line wins over the file.
- `controlTokenEnv` and `stationPasswordEnv` name the environment variables that
  hold the secrets, in place of `OCTANE_CONTROL_TOKEN` and
  `OCTANE_STATION_PASSWORD`. A value is never in the file (principle X). A
  variable that the file names and that is empty is an error.
- `csmsCaFile` is relative to the file.
- `<name>` is a path when it has a `/` or ends in `.yaml`. Otherwise OCTANE looks
  for `<name>.yaml` in `./connections`, `$XDG_CONFIG_HOME/octane/connections`
  and `/etc/octane/connections`. The first one wins. The packages bring no
  profile.

A profile holds no expected failure, no changed story and no parameter of a story
(ADR 0010, principle XII). This replaces the schema and the flag
`--connection-path` of ADR 0010, and `octane validate connection`: a wrong file
fails the command that loads it.

### 3. `octane adapter check` tests an adapter

`octane adapter check <address>` sends each request of the contract, and wrong
requests too. For each operation it prints one of three results:

| Result | Meaning |
|---|---|
| works | the adapter answers as the contract says |
| not supported | the adapter answers `501 not_supported` |
| breaks the contract | any other answer, with what was wrong in it |

- The exit code is 1 when an answer breaks the contract.
- It uses its own station, `OCTANE-CHECK`, and its own id tokens, so it changes
  no data that a person made. The CSMS keeps them after the check.
- With `--csms-endpoint` it also connects that station, and checks that a command
  arrives on the wire, over OCPP 1.6. Without it, a command to a station that is
  not connected may be refused.

The check says whether the adapter keeps the contract. It says nothing about the
conformance of the CSMS, and it writes no report.

## Consequences

### Positive

- An author reads one file, or generates a server from it.
- An author, and the CI of an adapter, get an answer in seconds without a story.
- One short file replaces a long command line, and it can be in a repository.

### Negative

- The OpenAPI file and the Go client say the same thing twice. The test keeps them
  equal.
- The check cannot see whether the CSMS really stored a token as blocked. Only a
  story shows that.

## Alternatives considered

- **Generate the Go client from the OpenAPI file.** Rejected: it adds a tool and
  generated code for eight requests.
- **Adapters inside OCTANE.** Rejected: principle XII. OCTANE would hold code for
  each CSMS.
- **An adapter described in YAML, without code.** Rejected: signing in, looking up
  internal ids and keeping passwords in the form of the CSMS need code.
- **Expected failures in a profile.** Rejected: principle XII and ADR 0010.

## References

- ADR 0010 (connection profiles), ADR 0021 (control contract), ADR 0026 (`501`
  skips a story), ADR 0027, ADR 0028, ADR 0029, ADR 0031, ADR 0033 (CLI first)
- [OpenAPI Specification 3.1](https://spec.openapis.org/oas/v3.1.0)
