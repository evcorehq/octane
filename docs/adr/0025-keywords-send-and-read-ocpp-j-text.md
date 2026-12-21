# ADR 0025: Keywords Send and Read OCPP-J Text Through `ocpp16j`

- **Status:** Accepted, except section 3, which stays a Proposal until the
  project maintainer confirms it
- **Date:** 2026-12-21
- **Deciders:** Project maintainer, Architect, Backend, Keyword Author
- **Constitution principles touched:** I (Conformance Above
  Convenience), V (Go-First, Stdlib-Heavy), XII (Scenarios Are
  Declarative)
- **Amends:** ADR 0020, the table "What counts as OCPP-J JSON framing"
  and the canonical usage patterns; ADR 0007, the `api.Station`
  interface

## Context

ADR 0020 says that every OCPP 1.6 message in OCTANE is built with an
`ocpp16messages` constructor, and that every OCPP-J frame is parsed,
built and written with `ocpp16j`. The OCPP 1.6 keywords in
`pkg/keywords/ocpp16` did not follow it:

- They built each payload as a `map[string]any` literal, for example
  `map[string]any{"chargePointVendor": "EVCore", ...}`.
- They built each frame by hand as `[]any{2, msgID, action, payload}`.
- They read each answer with `json.Unmarshal` into a `map[string]any`
  and checked single fields by hand, so a CSMS answer with a missing
  required field, an extra field or a wrong type passed unless a
  keyword happened to read that field.

Two facts stood in the way of the fix:

1. `api.Station` moves frames only as `[]any`, the decoded Go form of a
   JSON array (ADR 0007). `ocpp16j` builds a `Call` or `CallResult`
   that `json.Marshal` writes as JSON text, and `ocpp16j.Parse` reads
   JSON text. Turning that text into `[]any` and back needs
   `json.Unmarshal` on an OCPP-J array, which ADR 0020 forbids. It
   also changes what was on the wire: `1.50` comes back as `1.5`.
2. ADR 0020 names an `ocpp16j` API that the module does not have:
   `Registry`, `JSONDecoder[Input, Output]`, `IsCall` and `AsCall`.
   `ocpp16j` v1.1.0, the version OCTANE pins, reads and writes a
   payload with `DecodePayload[P]` and `EncodePayload[P]`, and returns
   a `Message` that a type switch turns into a `Call`, `CallResult` or
   `CallError`.

## Decision

### 1. `api.Station` also moves JSON text

`api.Station` and `transport.Station` get two methods:

```go
// SendText writes data, one OCPP-J message as JSON text, unchanged.
SendText(ctx context.Context, data []byte) error

// ExpectText is Expect, but it returns the JSON text of the frame
// exactly as it was read from the wire.
ExpectText(ctx context.Context) ([]byte, error)
```

`Send` and `Expect` stay. The primitive keywords (`send ...`,
`expect ...`) work on any OCPP version and keep the `[]any` form of
ADR 0006. `Expect` and `ExpectText` read from one FIFO queue: each
frame is returned once, by one of them. The transport keeps the text
of each frame beside its decoded form, so `ExpectText` returns the
bytes that came off the wire. `mock.Station` implements both methods.

### 2. The OCPP 1.6 keywords use only the three modules

Every keyword in `pkg/keywords/ocpp16` works this way:

- **Outbound.** Build the message with its `ocpp16messages`
  constructor (`bootnotification.NewReq`, `reset.NewConf`, ...), with
  field values from `ocpp16types` constructors. Write the payload with
  `ocpp16j.EncodePayload`, the message id with `ocpp16j.NewUniqueId`,
  the frame with `ocpp16j.NewCall` or `ocpp16j.NewCallResult`, the
  bytes with `json.Marshal`, and send them with `SendText`.
- **Inbound.** Read the text with `ExpectText`, parse it with
  `ocpp16j.Parse`, and switch on the type of the `Message`. Read the
  payload with `ocpp16j.DecodePayload[P]`, where `P` is the `Req` or
  `Conf` the keyword expects.
- A `CallResult` must carry the message id of the `Call` it answers
  (OCPP-J 1.6 section 4.1.4); another id fails the step. A `CallError`
  fails the step and the message names its error code and
  description.
- The CSMS may send its own `Call` before it answers the station's:
  OCPP-J 1.6 section 4.1.1 allows one `Call` in flight in each
  direction. A keyword that waits for an answer keeps such a `Call`, and
  the next keyword that expects a CSMS `Call` on that station reads it
  first.
- A value from a story step that breaks a rule of the spec, for
  example an `idTag` of 21 characters, fails the step before anything
  is sent: the constructor refuses it.

The helpers are in `pkg/keywords/ocpp16/message.go`. The keywords move
in small pull requests, one area each; until the last one merges, the
keywords not yet moved keep the old helpers. The last pull request
removes `sendCall`, `expectResult`, `expectCSMSCall`,
`sendCSMSResponse`, `payloadString` and `payloadNumber`.

### 3. Proposal: a payload that breaks the schema fails the step

`ocpp16j.DecodePayload` checks the whole payload: every required
field, no field the message does not define (OCPP-J 1.6 errata v1.0,
item 3.1), the JSON type of each field, and the rules of
`ocpp16types` and `ocpp16messages`. A CSMS answer that breaks one of
them now fails the step, and the message names the field and the
OCPP-J error code of Table 7 that the fault maps to.

Before, the same answer passed when the keyword did not read the
broken field. So this can change a result, for example against
CitrineOS. That is what constitution principle I asks for, but it
changes certification results, so it stays a Proposal until the
project maintainer confirms it. Where a reference CSMS breaks the
schema, the gap goes to `discrepancies.md` in
`evcorehq/ocpp-conformance`; OCTANE does not relax the check.

### 4. ADR 0020 names the real `ocpp16j` API

In ADR 0020, the table "What counts as OCPP-J JSON framing" and the
canonical usage patterns now name the API of `ocpp16j` v1.1.0:

| Concept | `ocpp16j` surface |
|---------|-------------------|
| Incoming bytes to a message | `ocpp16j.Parse([]byte)` |
| Message type | a type switch on `ocpp16j.Message`: `ocpp16j.Call`, `ocpp16j.CallResult`, `ocpp16j.CallError` |
| Build a CALL | `ocpp16j.NewCall(uniqueId, action, payload)` |
| Build a CALLRESULT | `ocpp16j.NewCallResult(uniqueId, payload)` |
| Build a CALLERROR | `ocpp16j.NewCallError(uniqueId, errorCode, description, details)` |
| Wire bytes | `json.Marshal(message)` |
| Read a payload | `ocpp16j.DecodePayload[P](payload)` |
| Write a payload | `ocpp16j.EncodePayload[P](message)` |
| Message id | `ocpp16j.NewUniqueId(string)` |
| Actions | `ocpp16j.ActionBootNotification`, ... |
| Error codes | `ocpp16j.ErrorCodeNotImplemented`, ... |

The rules of ADR 0020 do not change: only the names of the functions
that carry them out.

## Consequences

### Positive

- OCTANE checks every CSMS answer against the message definition, not
  only the fields a keyword reads.
- A CSMS answer is decoded from the bytes on the wire, not from a
  decoded and re-encoded copy.
- The OCPP 1.6 keywords hold no OCPP 1.6 field name, enumeration value
  or frame layout of their own.

### Negative

- `api.Station` has two more methods. A keyword author's own test
  double must add them; `mock.Station` already has them.
- A CSMS that sends extra fields now fails stories it passed before
  (Proposal 3).

### Neutral

- The primitive keywords and the `[]any` frame form of ADR 0006 do not
  change.

## Alternatives considered

- **Decode the `ocpp16j` text into `[]any` and call `Send`.** Rejected:
  `json.Unmarshal` on an OCPP-J array is forbidden by ADR 0020, and it
  changes the bytes on the wire.
- **Re-encode the `[]any` from `Expect` and call `ocpp16j.Parse`.**
  Rejected: the keyword would check a copy, not what the CSMS sent;
  numbers and spacing change.
- **Make `api.Station` move only text.** Rejected: it breaks every
  primitive keyword and the `[]any` form of ADR 0006 for no gain.

## References

- ADR 0006 (Story DSL grammar), ADR 0007 (Keyword library layering),
  ADR 0020 (shared OCPP 1.6 infrastructure)
- OCPP-J 1.6, section 4.1.4 (message id) and Table 7 (error codes);
  errata v1.0, item 3.1
- `github.com/evcorehq/ocpp16j` v1.1.0
