# ADR 0021: Control Contract for Operator Steps

- **Status:** Accepted
- **Date:** 2026-12-20
- **Deciders:** Project maintainer, Architect
- **Constitution principles touched:** XI (Conformance Is Verified On
  the Wire) — amended; XII (Scenarios Are Declarative) — kept;
  II (Two Surfaces, One Engine); IV (Determinism); X (Security)
- **Amends:** constitution principle XI, `ARCHITECTURE.md` sections 2,
  2.1 and 13
- **Amended by:** ADR 0026 (a `501 not_supported` answer ends the
  story as `skipped`, not `failed`), ADR 0027 (`securityProfile` when a
  station is registered), ADR 0035 (the contract is described in
  `docs/control-contract/openapi.yaml`), ADR 0047 (a `200` answer with a
  password that the CSMS made), ADR 0049 (`ocppVersion` of an id token and of a command)

## Context

OCTANE drives a CSMS over the OCPP wire only (principle XI). Many
behaviours that the OCPP 1.6 specification defines cannot be reached
that way, because the CSMS starts them on an operator's request:

- **CSMS-initiated messages.** RemoteStartTransaction, Reset,
  ChangeAvailability, ReserveNow, UnlockConnector and every other
  message the CSMS sends (OCPP 1.6 section 5) start on an operator
  action. Today a story such as `transaction_remotestart_accepted`
  waits up to 30 seconds and hopes that a person triggers the command
  in the CSMS user interface.
- **Prepared data.** An Authorize answer with status `Blocked`,
  `Expired` or `Invalid` (OCPP 1.6 section 7.2, `AuthorizationStatus`)
  needs an id token that the CSMS already knows with that status. The
  keyword `the operator has provisioned id token ... with status ...`
  only logs the precondition for a person.
- **Station registration and the BootNotification answer.** A
  `Pending` or `Rejected` BootNotification answer (OCPP 1.6 section
  4.2) depends on how the operator registered the station.

Without a person at the CSMS console, these stories cannot run
unattended, and they cannot run in CI at all.

Section 13 of `ARCHITECTURE.md` records why an earlier design was
rejected: it asked each CSMS vendor to build a sidecar service. That
put the cost on the vendor and made adoption depend on vendor
cooperation. The reason still holds. This ADR keeps that cost off the
vendor.

## Decision

### 1. OCTANE may call a control contract for operator steps

OCTANE defines one small HTTP contract, the **control contract**. A
story step that stands for an operator action calls the contract, and
then the story checks the wire as before.

The contract is OCTANE's, not a CSMS's. A **control adapter** is a
separate program that implements the contract for one CSMS, by calling
that CSMS's public APIs (for example its REST API) and seed data.
Anyone can write an adapter. The CSMS under test needs no change and
holds no test-only code.

### 2. The verdict stays wire-only

A control call only sets up the conditions for a test. It never
decides a result. A story passes or fails on the OCPP-J frames that
OCTANE sees on the WebSocket, exactly as before. A successful control
call is not evidence that the CSMS behaves correctly. For example, the
adapter may answer `202` to "send RemoteStartTransaction", and the
story still fails if no conforming CALL arrives on the wire in time.

A control call that fails (the endpoint is unreachable, or answers
with an error) is a setup error. The story ends as `failed`, and the
failure message names the control operation, the HTTP status and the
adapter's error code, so a reader can tell "the adapter cannot do
this" (`not_supported`) and "the endpoint is down" apart from a
conformance failure. ADR 0026 changes this for `501 not_supported`: the
story ends as `skipped`, because it cannot run against this CSMS.

### 3. One contract for every CSMS

There is one contract. Stories are the same for every CSMS, and no
keyword behaves differently per CSMS (principle XII holds). What
differs per CSMS is the adapter, which lives outside OCTANE, and its
address, which is operator configuration like the CSMS endpoint
(ADR 0010).

### 4. With no endpoint, OCTANE behaves as today

The control endpoint is optional. When it is not set, each control
step does what the keyword does today: it logs the precondition or
operator action for a person, and the story continues to its wire
checks. A run without a control endpoint gives the same results as
before this ADR.

### 5. The contract, version 1

The contract is JSON over HTTP. All paths sit under the configured
base URL and start with `/v1`. Field names follow the OCPP 1.6 spec
names where one exists. Values that OCPP defines (statuses, message
names, payloads) use the spec's own spelling. OCTANE passes them as
the story writes them and builds no OCPP message of its own
(ADR 0020); the adapter answers `400 invalid_request` for a value the
spec does not allow.

| Operation | Method and path | Body | Success |
|-----------|-----------------|------|---------|
| Register a station | `PUT /v1/stations/{stationId}` | `{"ocppVersion": "1.6", "securityProfile": 1, "basicAuthPassword": "..."}` | `204` |
| Set the BootNotification answer | `PUT /v1/stations/{stationId}/boot-notification` | `{"status": "Accepted" \| "Pending" \| "Rejected", "interval": 300}` | `204` |
| Provision an id token | `PUT /v1/id-tokens/{idTag}` | `{"ocppVersion": "1.6", "status": "Accepted" \| "Blocked" \| "Expired" \| "Invalid", "expiryDate": "...", "parentIdTag": "...", "type": "...", "groupIdToken": {"idToken": "...", "type": "..."}}` | `204` |
| Ask the CSMS to send a command | `POST /v1/stations/{stationId}/commands/{action}?ocppVersion=1.6` | the request payload of `{action}`, as a JSON object | `202` |

Rules for every operation:

- `{stationId}` is the station identity that OCTANE uses in the
  WebSocket URL (OCPP-J 1.6 section 3.1.1). `{idTag}` is the
  `IdToken` value (OCPP 1.6 section 7.28). Both are path segments,
  escaped as RFC 3986 section 3.3 requires; an adapter decodes them
  before use, because an `IdToken` may hold `/`, `?` or `%`.
- `securityProfile` is optional. Without it, the station uses no
  security (ADR 0027).
- `basicAuthPassword` is optional. When present, the adapter sets the
  station's password for HTTP Basic authentication (OCPP 1.6 Security
  Whitepaper, `AuthorizationKey`).
- `serialNumber` and `organizationName` are optional. They come with
  `securityProfile` 3: what the client certificate of the station names
  (ADR 0028).
- The token status is a stored state of the token. `ConcurrentTx`
  (OCPP 1.6 section 7.2) is left out: it comes from a running
  transaction, not from token data.
- `expiryDate` and `parentIdTag` are optional and follow
  `IdTagInfo` (OCPP 1.6 section 7.27). `interval` is in seconds, as
  in `BootNotification.conf` (OCPP 1.6 section 6.4).
- `type` and `groupIdToken` belong to OCPP 2.x (ADR 0029): the
  `type` of the `IdTokenType`, and the group, which has a type too. `ocppVersion` says which rules the token
  follows (ADR 0049). The token of the group is provisioned first.
- `{action}` is the action name of a message that the CSMS sends, for
  example `RemoteStartTransaction` in OCPP 1.6 or
  `RequestStartTransaction` in OCPP 2.0.1. `ocppVersion` says which
  actions there are (ADR 0049). The body is the request payload
  that the CSMS should put in its CALL.
- The `PUT` operations are idempotent: calling one twice with the same
  body leaves the same state. A rerun of a story needs no cleanup.
- `202` on a command means the adapter asked the CSMS to send it. It
  says nothing about what the CSMS sends.
- An error answer has a JSON body `{"error": "<code>", "message":
  "<text>"}`. Codes: `400 invalid_request` (the body breaks the
  contract), `401 unauthorized` (the adapter expects a bearer token and
  the request has none, or a wrong one), `404 unknown_station`,
  `501 not_supported` (the adapter cannot do this operation, this
  value or this OCPP version for this CSMS), `502 csms_refused` (the
  CSMS refused the operator request, for example a `parentIdTag` it
  does not know), `503 csms_unavailable` (the adapter cannot reach the
  CSMS).
- An optional field that the adapter cannot apply for this CSMS gets
  `501 not_supported`. The adapter never ignores a field it was sent.
- The contract has no read operation. OCTANE never reads CSMS state
  through it; all evidence comes from the wire.

### 6. Configuration

- The base URL comes from the `--control-endpoint` flag of
  `octane run`, and from the `control-endpoint` input of the GitHub
  Action (principle II). Empty means "no endpoint" (point 4).
- When the environment variable `OCTANE_CONTROL_TOKEN` is set, OCTANE
  sends it as `Authorization: Bearer <token>`. The token never appears
  in a report, log or cache key (principle X).
- TLS verification stays on for `https` endpoints (principle X).
- Each control call has a timeout of 10 seconds. The story log names
  the operator step and the values sent (station, id token, status,
  action and payload). A failed call adds the HTTP status and the
  adapter's error code. The token never appears in the log, and the
  value of `basicAuthPassword` appears only as the fixed mask `***`
  (principle X).

### 7. Principle XI, amended

Principle XI reads, from this ADR on:

> **XI. Conformance Is Verified On the Wire.** OCTANE decides every
> verdict from the OCPP wire alone. It never demands changes to the
> CSMS and never depends on a vendor adapter. For operator steps it may
> call the control contract (ADR 0021), which any third party can
> implement against the CSMS's public APIs; without a control endpoint,
> OCTANE runs on the wire alone.

## Consequences

### Positive

- Stories that need a CSMS-initiated message or prepared data can run
  unattended and in CI.
- Stories stay the same for every CSMS. A story that passes against
  one CSMS with its adapter runs unchanged against another.
- A CSMS team can still run OCTANE with one command and no endpoint;
  the zero-cooperation-cost adoption path stays open.
- The contract is small and versioned. An adapter for a new CSMS is a
  few hundred lines that call that CSMS's public API.

### Negative

- A run with a control endpoint depends on the adapter's quality. A
  broken adapter shows as setup errors, not as CSMS failures. The
  failure message names the control operation to make this clear.
- Results with and without a control endpoint can differ for stories
  that need an operator step: without one, those stories time out
  unless a person acts.
- The contract becomes public API that adapters rely on. A breaking
  change needs a new path prefix (`/v2`) and an ADR.

### Neutral

- OCTANE ships no adapter. Adapters live with the test rigs that use
  them, outside this repository.
- Reports carry the control calls in the story log only; the report
  format does not change.

## Alternatives considered

- **Keep principle XI as written.** Rejected: about half of the CSMS
  behaviours in OCPP 1.6 section 5 then stay untestable without a
  person at the console.
- **Vendor sidecar inside each CSMS** (section 13). Still rejected: it
  puts the cost on the vendor and changes the CSMS under test.
- **Per-CSMS keywords that call each CSMS's API directly from
  OCTANE.** Rejected by principle XII: OCTANE would carry CSMS-specific
  code and behaviour.
- **gRPC instead of HTTP and JSON.** Rejected: it adds a dependency
  (principle V), and an adapter author can write HTTP and JSON in any
  language with the standard library.

## Related

- Constitution: principles II, IV, X, XI (amended), XII
- ADR 0005 (story-driven framework), ADR 0007 (keyword layering),
  ADR 0010 (connection profiles), ADR 0020 (shared OCPP 1.6 modules)
- OCPP 1.6 sections 4.2, 5, 6.4, 7.2, 7.27, 7.28; OCPP-J 1.6
  section 3.1.1
