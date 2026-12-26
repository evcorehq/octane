# ADR 0032: Fleets of Virtual Stations as Load

- **Status:** Accepted
- **Date:** 2026-12-26
- **Deciders:** Project maintainer, Architect
- **Constitution principles touched:** II (Two Surfaces, One Engine) — kept;
  IV (Determinism) — kept; XI (Conformance Is Verified On the Wire) — kept;
  XII (Scenarios Are Declarative) — kept
- **Amends:** ADR 0016 (when a run uses no cache); the dependencies of
  `go.mod`

## Context

A CSMS can answer one station well and still fail while many stations charge.
OCTANE plays only the stations of a story, so it cannot show that.

The repository `evcorehq/virtual-evse` has a program, `vevse`, that runs up to
100 virtual stations, each an unmodified EVerest station in a container. Its
gRPC API starts and stops such a fleet. Its ADR 0015 says that OCTANE starts a
fleet and does not contain one.

## Decision

### 1. A story can start a fleet

The step `a fleet of {count:int} stations charges at the CSMS` works for every
OCPP version of the story. It does the following:

1. It registers each station and provisions its id token through the control
   contract (ADR 0021). Without a control endpoint it logs both for a person.
   When the adapter cannot register a station, the step goes on, since some
   CSMSs take unknown stations.
2. It asks `vevse serve` to start the stations. They use OCPP 1.6 and security
   profile 0, and charge for about a minute, again and again.
3. It waits until the CSMS has accepted a transaction for each station, for at
   most 5 minutes.

The stations charge until the story ends. The runner then stops them, also when
the story failed. A server runs one fleet at a time, so stories with a fleet do
not run in parallel.

### 2. A fleet never decides a story

A story passes or fails on the frames of its own stations. When a fleet does
not get to charge, the step fails, as for any setup that does not work. What the
fleet did after that is in the report as information.

The fleet has no random events. Those, the scripts and the speed belong to
`vevse`, which a person can use next to any run of OCTANE.

### 3. The endpoint is optional

`--fleet-endpoint` names the server, and `--fleet-csms-endpoint` the address of
the CSMS as a container sees it. The action has the same two inputs. Without the
first one a story with a fleet is skipped (ADR 0026), and everything else works
as before.

A run with `--fleet-endpoint` uses no cache. The load changes what a result
means, and it is not part of a cache key.

The suites under `scenarios/` have no story with a fleet: conformance does not
depend on load. `examples/stories/transaction_with_fleet.story` shows the step.

### 4. New dependencies

| Module | Reason |
| --- | --- |
| `github.com/evcorehq/virtual-evse` | First party. OCTANE imports only its package `vevseapi`, the generated client |
| `google.golang.org/grpc` | The transport of that client |
| `google.golang.org/protobuf` | The runtime of the generated code |

The connection to `vevse` has no TLS and no password, as the server listens on
the loopback address by default. The rule about TLS in `pkg/transport/` is about
the CSMS and does not change.

## Alternatives

- **Run the `vevse` command.** It needs no new module, but the program must be
  on the machine of OCTANE, and its output becomes a second contract.
- **Let OCTANE play the 100 stations.** Its stations send what a story says.
  A fleet needs stations that act on their own, with the behaviour of real
  charger code.
- **An option that puts every story under load.** `vevse fleet start` next to
  `octane run` does that today, with no code in OCTANE.

## Consequences

- One story can show that a CSMS answers correctly under load.
- The binary of OCTANE grows by the gRPC library.
- A story with a fleet needs Docker on the machine of `vevse`, and takes about
  a minute longer.
