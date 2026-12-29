# Contributing to OCTANE

Thank you for considering a contribution to OCTANE. This document
covers what you need to know to author conformance scenarios,
keyword library entries, and supporting code in line with the
project's conventions.

> **Read first:** the project principles in
> [`ARCHITECTURE.md` section 2](./ARCHITECTURE.md#2-foundational-principles),
> which other documents cite as "principle N", and the
> ADRs in [`docs/adr/`](./docs/adr/). Every contribution must comply
> with them; the conventions in this file operationalize them. If
> anything in this file conflicts with a principle or an ADR, the
> principle or ADR wins.

The [Code of Conduct](./CODE_OF_CONDUCT.md) applies to everyone who takes
part. Report a vulnerability in private, as the
[security policy](./SECURITY.md) says.

## Table of contents

- [Developer setup](#developer-setup)
- [Design decisions](#design-decisions)
- [Authoring conformance stories](#authoring-conformance-stories)
- [Authoring helper stories](#authoring-helper-stories)
- [Adding keywords](#adding-keywords)
- [Keyword author guide](#keyword-author-guide)
- [OCPP 1.6 data types](#ocpp-16-data-types)
- [Code style](#code-style)
- [Commits and PRs](#commits-and-prs)
- [Contributor License Agreement](#contributor-license-agreement)

## Developer setup

Run this once after cloning:

```bash
make dev-setup
```

This installs `golangci-lint` at the version that CI pins, and
`goreleaser`.

The EVCore OCPP 1.6 modules (`ocpp16types`, `ocpp16messages`, `ocpp16j`,
ADR 0020) are public, so `go` fetches them through the module proxy. No
`GOPRIVATE` setting is needed.

## Design decisions

Architectural decisions are recorded as ADRs in `docs/adr/` before the
code that implements them lands (principle VIII). An architectural
change is a new dependency, a new package boundary, or a change to the
story DSL, the cache, or the report formats. Draft or amend the ADR in
the same pull request as the code, or in an earlier one.

For everything else (bug fixes, new stories, new keywords that follow
the existing patterns, documentation), open a pull request directly.
The reviewer will tell you if an ADR is needed.

## Authoring conformance stories

OCTANE conformance stories are independent original work derived
from the published OCPP specifications. The rules in this section
operationalize ADR 0014 (IP and authoring guidelines) and apply
without exception.

### Source of truth

Author from the OCPP specification document, not from any
third-party test catalog or testing tool's documentation. The
specification is the public, canonical description of what
conformant CSMS behavior looks like; that is what OCTANE tests.

In practice:

- Open the relevant OCPP spec PDF (1.6J, 2.0.1, or 2.1).
- Locate the section describing the message or behavior you want
  to test.
- Read the normative text — request schema, response schema,
  state-machine transitions, error conditions.
- Write a story whose `Spec-Ref` Meta key cites that section, and
  whose assertions express what the specification requires.
- Write the prose narrative (the comment block at the top of the
  story file) in your own words. Describe what the test does, why
  it matters for conformance, and what state it assumes.

If you find yourself reaching for a third-party catalog to
"translate" its description into OCTANE form, stop. That is the
exact pattern ADR 0014 forbids. Go back to the OCPP specification.

### Naming convention

Story filenames and IDs follow `<resource>_<function>_<desire>`
(snake_case lowercase). Examples:

| Filename | What it tests |
|----------|---------------|
| `boot_sequence_accepted.story` | Station boot and BootNotification accepted |
| `authorize_idtag_blocked.story` | CSMS answers Blocked for a blocked idTag |
| `connector_reservation_faulted.story` | CSMS handles a Faulted reservation response |
| `transaction_offline_accepted.story` | CSMS accepts a transaction that ran offline |

The `desire` slot prefers a specific protocol-level state when one
applies (`faulted`, `blocked`, `accepted`) over a generic
outcome category (`success`, `failure`).

### Required Meta keys for conformance stories

```
Meta
    Name:        <human-readable name in your own words>
    Id:          <snake_case slug matching filename>
    Spec-Ref:    OCPP <version> -<section> <message-or-behavior>
    Tags:        <comma list, must include one of:
                  wire-only | multi-station | operator-assisted>
    Stations:    <integer >= 1>
    Timeout:     <duration; optional, the limit for the whole story>
    Parameters:  <comma list of names referenced in steps; optional>
    Depends:     <YAML list of prereq IDs; optional>
```

`Spec-Ref` MUST cite the OCPP specification, not a third-party
testing tool. The format is one of:

- `OCPP-J 1.6 -5.13 ReserveNow`
- `OCPP 2.0.1 and 2.1 Part 2 -K10 Clear Charging Profile`

### Required prose comment block

The first non-blank lines of every story file are a `#`-prefixed
narrative explaining what the test does and what it depends on.
This is the equivalent of a function docstring. Write it in your
own words. Do not copy from any third-party source.

Example:

```
# Validates that a CSMS implementing OCPP 1.6 section 4.2 BootNotification
# replies to a well-formed BootNotification.req with a
# BootNotification.conf that has the status "Accepted" and an
# interval.
#
# Single-station, wire-only conformance test. Depends on a
# successful WebSocket connection but assumes no prior CSMS state.
```

## Authoring helper stories

Helper stories exist to bring the system to a known state so that
downstream conformance tests can run from a defined starting point.

Differences from conformance stories:

- **No `Spec-Ref`** — helpers do not assert conformance to a
  specification section in their own right.
- **Tag `helper`** — required.
- **Filename matches the ID** — snake_case as before.
- **Lives alongside conformance stories** — under
  `scenarios/v16/`, `scenarios/v201/`, etc. (no separate
  `helpers/` directory).

The parser enforces the distinction: a story tagged `helper` MUST
omit `Spec-Ref`, and a story not tagged `helper` MUST include it.

## Adding keywords

Keywords are typed Go functions that map step text to wire actions.
They live under `pkg/keywords/`:

- `pkg/keywords/api/`         — public surface (do not modify lightly)
- `pkg/keywords/registry/`    — self-registration mechanism
- `pkg/keywords/primitive/`   — transport-level escape hatches
- `pkg/keywords/lifecycle/`   — the keywords that every OCPP version has
  (connect, handshake, connected state, operator steps)
- `pkg/keywords/ocpp16/`      — OCPP 1.6 domain keywords
- `pkg/keywords/ocpp2/`       — the domain keywords of OCPP 2.0.1 and 2.1
  (ADR 0029, ADR 0030)
- `pkg/keywords/ocpp201/`, `pkg/keywords/ocpp21/` — the messages of each of
  these versions

Each keyword registers exactly one pattern. Domain keywords are
identical for every CSMS implementing the OCPP version they target;
there is no per-CSMS override layer (principle XII).

When adding a domain keyword, include:

1. The pattern (with `{name:type}` placeholders).
2. The implementation Go function.
3. A black-box test in the same package, in a `_test.go` file (or a
   `_functional_test.go` file when it uses a local server or files),
   asserting the pattern is registered and the function exhibits
   the documented behavior on representative inputs.

## Keyword author guide

This section is for contributors writing Go functions that implement
story steps. It covers what a keyword is, how to author one, how to
register it, and how to write a unit test for it without a network.

### What is a keyword and when should you write one

A keyword is a Go function with the signature:

```go
func(ctx context.Context, state api.State, args api.Args) error
```

It maps one sentence in a `.story` file to one unit of wire behavior.
A non-nil return marks the step failed; the error message becomes the
finding text in the run report.

There are two layers. Write a **primitive** keyword when the operation
is transport-level and OCPP-version-agnostic (for example, opening a
WebSocket or sending a raw frame). Write a **domain** keyword when the
operation encodes OCPP semantics for a specific version (for example,
sending a BootNotification CALL and validating the CALLRESULT).

Domain keywords live under `pkg/keywords/ocpp16/`. Primitive
keywords live under `pkg/keywords/primitive/`. Do not write domain
keywords that vary by CSMS: OCTANE has no per-CSMS override layer
(principle XII). If a CSMS deviates from the spec, that
deviation surfaces as a finding — not as a different keyword.

### The `api.Func` signature

```go
import (
    "context"
    "github.com/evcorehq/octane/pkg/keywords/api"
)

func myKeyword(ctx context.Context, state api.State, args api.Args) error {
    // ... drive the wire ...
    return nil
}
```

- `ctx` carries the per-step timeout and cancellation. Pass it to
  every blocking call (`station.Send`, `station.Expect`).
- `state` provides station lookup, a deterministic clock, and
  structured logging. Use `state.Now()` — never `time.Now()` — so
  that reports are byte-identical across runs (principle IV).
  Reviewers reject `time.Now()` in `pkg/keywords/`; no linter checks
  it yet.
- `args` holds the named parameter values extracted from the step
  text. Use typed accessors to retrieve them.

### How `api.Args` accessors work (and why they panic)

The resolver binds pattern placeholders to named Go values before your
function runs. Retrieve them with:

```go
station := args.Station("station")   // {station:station} → string
count   := args.Int("count")         // {count:int}       → int
label   := args.String("label")      // {label:string}    → string
timeout := args.Duration("timeout")  // {timeout:duration}→ time.Duration
ratio   := args.Float("ratio")       // {ratio:float}     → float64
enabled := args.Bool("enabled")      // {enabled:bool}    → bool
raw     := args.Any("payload")       // {payload:any}     → any
```

Every accessor **panics** when the requested key is absent or has the
wrong type. This is intentional. The registry validates that every
`{name:type}` placeholder declared in a pattern has a corresponding
accessor call in the keyword body when the keyword registers (static analysis,
not reflection). A runtime panic means a registry bug, not an authoring
bug. Do not wrap accessor calls in `recover()` — fix the pattern or the
registration instead.

### Registering a keyword with `registry.Register`

Register the keyword from the `Register` function of your package. `cmd/octane` calls
it once at startup:

```go
package boot

import (
    "context"

    "github.com/evcorehq/octane/pkg/keywords/api"
    "github.com/evcorehq/octane/pkg/keywords/registry"
)

// Register adds the keywords of this package to the global registry.
func Register() {
    registry.Register(api.Keyword{
        Pattern:     "station {station:station} sends BootNotification with reason {reason:string}",
        Layer:       api.LayerDomain,
        OCPPVersion: api.OCPP16,
        Func:        sendBootNotification,
    })
}

func sendBootNotification(
    ctx context.Context,
    state api.State,
    args api.Args,
) error {
    handle := args.Station("station")
    reason := args.String("reason")

    station, err := state.Station(handle)
    if err != nil {
        return fmt.Errorf("station %q not available: %w", handle, err)
    }

    // build and send the CALL frame, then await the CALLRESULT ...
    _ = reason
    _ = station
    return nil
}
```

Registration rules:

- Each keyword registers exactly one pattern.
- Two keywords with the same `(Layer, OCPPVersion, Pattern)` triple
  cause a panic at startup naming both registration sites.
- Domain-layer keywords must set `OCPPVersion` to a non-zero value.
- Primitive-layer keywords leave `OCPPVersion` as the zero value.

### Pattern placeholder syntax

Patterns use `{name:type}` placeholders. Supported types:

| Type       | Go type         | Accepts |
|------------|-----------------|---------|
| `string`   | `string`        | any whitespace-delimited token |
| `int`      | `int`           | base-10 integer |
| `float`    | `float64`       | decimal number |
| `bool`     | `bool`          | `true` or `false` (case-insensitive) |
| `duration` | `time.Duration` | Go duration string (`30s`, `1m30s`) |
| `station`  | `string`        | station handle (semantically validated) |
| `any`      | `string`        | any token, stored as raw string |

Each placeholder name must be unique within a pattern. Optional
parameters are not supported; use two separate patterns pointing to the
same `Func` if both short and long forms are needed.

### Testing a keyword with `mock.NewMockState()` and `mock.NewMockStation()`

Keyword unit tests must not import `pkg/runner/`, `pkg/transport/`, or
any network library. Use the test doubles in
`pkg/keywords/api/mock` instead:

```go
package boot_test

import (
    "context"
    "testing"
    "time"

    "github.com/evcorehq/octane/pkg/keywords/api"
    "github.com/evcorehq/octane/pkg/keywords/api/mock"
)

func TestSendBootNotification_Accepted(t *testing.T) {
    state   := mock.NewMockState()
    station := mock.NewMockStation()

    state.RegisterStation("CP01", station)
    state.SetNow(time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC))

    // Queue the CALLRESULT the CSMS will return.
    station.QueueFrame([]any{
        3, "msg-001",
        map[string]any{
            "currentTime": "2024-01-01T00:00:00Z",
            "interval":    float64(300),
            "status":      "Accepted",
        },
    })

    args := api.NewArgs(map[string]any{
        "station": "CP01",
        "reason":  "PowerUp",
    })

    err := sendBootNotification(
        context.Background(), state, args,
    )
    if err != nil {
        t.Fatalf("unexpected error: %v", err)
    }

    sent := station.SentFrames()
    if len(sent) != 1 {
        t.Fatalf("expected 1 sent frame, got %d", len(sent))
    }
}
```

`mock.State` methods:

| Method | Purpose |
|--------|---------|
| `NewMockState()` | Returns a ready-to-use `*mock.State` |
| `RegisterStation(handle, station)` | Associates a handle with a `*mock.Station` |
| `SetNow(t time.Time)` | Sets the frozen clock returned by `Now()` |
| `Logs() []string` | Returns all messages passed to `Logf` |

`mock.Station` methods:

| Method | Purpose |
|--------|---------|
| `NewMockStation()` | Returns a ready-to-use `*mock.Station` |
| `QueueFrame(frame []any)` | Pre-queues a frame for the next `Expect` call |
| `SentFrames() [][]any` | Returns all frames recorded by `Send` |
| `SetSendError(err)` | Makes all subsequent `Send` calls return `err` |
| `SetExpectError(err)` | Makes all subsequent `Expect` calls return `err` |

### Minimal end-to-end example

A runnable standalone demonstration lives at
`pkg/keywords/api/mock/testdata/external/keyword.go`. It exercises
`mock.State` and `mock.Station` without any network dependency and can
be run with:

```bash
go run ./pkg/keywords/api/mock/testdata/external/keyword.go
```

The file carries `//go:build ignore` and is not compiled by
`go test ./...`; it is documentation as code.

---

## OCPP 1.6 data types

**OCTANE declares no OCPP type of its own (ADR 0020).** Never write a local struct,
type alias or constant for something that the OCPP 1.6 specification defines. Three
modules have it all:

| Module | Has | Examples |
|--------|-----|----------|
| `github.com/evcorehq/ocpp16types` | Field types, enumerations and classes | `CiString20Type`, `DateTime`, `RegistrationStatus`, `IdTagInfo` |
| `github.com/evcorehq/ocpp16messages` | One package for each message, with `NewReq` and `NewConf` | `bootnotification`, `authorize` |
| `github.com/evcorehq/ocpp16j` | OCPP-J messages: Call, CallResult and CallError | `Parse`, `NewCall`, `EncodePayload` |

Build a message with the constructor of its package:

```go
import (
    "github.com/evcorehq/ocpp16messages/bootnotification"
    "github.com/evcorehq/ocpp16types"
)

vendor, err := ocpp16types.NewCiString20Type("EVCore")
if err != nil {
    return fmt.Errorf("chargePointVendor: %w", err)
}

model, err := ocpp16types.NewCiString20Type("OCTANE")
if err != nil {
    return fmt.Errorf("chargePointModel: %w", err)
}

req := bootnotification.NewReq(bootnotification.ReqFields{
    ChargePointVendor: vendor,
    ChargePointModel:  model,
})
```

OCPP 2.0.1 has the same three modules, `ocpp201types`, `ocpp201messages` and
`ocpp201j` (ADR 0029), and so has OCPP 2.1 (ADR 0030).

If the type you need is absent from `ocpp16types`:

1. Open a PR against `github.com/evcorehq/ocpp16types` with the type.
2. Reference that upstream PR in your OCTANE task.
3. Do **not** merge the OCTANE task until the upstream release is tagged.
4. Run `go get github.com/evcorehq/ocpp16types@<tag>` once the release
   lands to update the pin.

Reviewers request changes on any locally declared OCPP type.

---

## Code style

Formatting and linting are defined in `golangci.yml`:

- Formatters: gci (imports: standard, third-party, then this module),
  gofumpt, and golines with a 120-character line limit.
- Complexity limits: cyclomatic complexity 10 (`cyclop`), cognitive
  complexity 15 (`gocognit`), 75 lines or 50 statements per function
  (`funlen`), and nesting complexity 5 (`nestif`). Test files are exempt
  from the complexity and length limits.
- Every `//nolint` directive names the linter and gives a reason, and an
  unused directive is an error (`nolintlint`).
- No `time.Now()` in engine code; use the injected clock (principle IV).
- No global state outside the keyword registry.
- Every source file (Go, shell, TypeScript, CSS, Dockerfile) starts with
  `SPDX-License-Identifier: MIT` in its comment style (ADR 0023).

Run before pushing:

```bash
make format     # gci, gofumpt, golines
make check      # lint, unit, functional, integration and script tests, build
make test       # every level under -race with the coverage floors, then the fuzzers
```

### Tests

Follow [docs/testing.md](docs/testing.md). A change adds the tests that
its section 3 asks for, in the same pull request, in a file of the right
level: `*_test.go` (unit), `*_functional_test.go`,
`*_integration_test.go` or `*_e2e_test.go`. `make lint-levels` checks the
level of each test file. `make test-integration` and `make test` need
Docker. `make test-e2e` runs the end-to-end tests against the pinned
CitrineOS. A shell script with logic has a bats test beside it
(`scripts/name.sh`, `scripts/name.bats`); `make test-scripts` runs them.

## Commits and PRs

Commits follow the Conventional Commits specification, such as
`fix(transport): close the connection after a timeout`.

PRs are scoped: one feature, one ADR, or one fix. PRs larger than
~600 lines are split.

The reviewer is responsible for verifying:

- Compliance with the principles in `ARCHITECTURE.md` section 2.
- ADR coverage for any new architectural decision.
- IP cleanliness per ADR 0014 (no third-party catalog references).
- Tests at the right level and coverage at the floor (docs/testing.md).

## Contributor License Agreement

By opening a pull request you accept the
[Contributor License Agreement](CLA.md). It assigns the copyright of your
contribution to Alexis Sánchez, the copyright holder, so that the project can
stay under one license holder and be relicensed in the future.

Welcome aboard.
