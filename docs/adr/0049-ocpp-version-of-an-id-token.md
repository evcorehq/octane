# ADR 0049: An Id Token Names Its OCPP Version

- **Status:** Accepted
- **Date:** 2026-12-29
- **Deciders:** Project maintainer, Architect
- **Constitution principles touched:** XI (Conformance Is Verified On the Wire) —
  kept; XII (Scenarios Are Declarative) — kept
- **Amends:** ADR 0021, section 5 (the body of "Provision an id token"); ADR 0029
  (the step that provisions an id token); ADR 0035, section 1 (when a change needs a
  version 2 of the contract)

## Context

The control contract tells an adapter which version of OCPP a station speaks, but not
which version an id token belongs to. An adapter can only see whether the token has a
`type`. With one, the token is of OCPP 2.0.1 or 2.1, and the adapter cannot know which.

The two versions have different rules for an id token:

| Rule | OCPP 1.6 | OCPP 2.0.1 | OCPP 2.1 |
|---|---|---|---|
| Text of the token | CiString20Type (7.28) | identifierString[0..36] (Part 2, 2.28) | identifierString[0..255] (Part 2, 2.61) |
| Type | none | required, one of 8 values (Part 2, 3.43) | required, string[0..20] (Part 2, 2.61) |
| Group | `parentIdTag` | `groupIdToken`, at most 36 characters | `groupIdToken`, at most 255 characters |
| Fraction of a second in a dateTime | no limit | at most 3 digits (Part 2, 3.1) | at most 3 digits (Part 2, 3.1) |
| Prepaid balance, tariff, energy transfer | none | none | yes |

So adapters check each token with a type by the rules of OCPP 2.1. They accept a token
of 200 characters, or of type `VIN`, for a story of OCPP 2.0.1. Neither is valid there.

OCTANE also has the step `the operator has provisioned id token "..." with status
"..."` in OCPP 2.x. It sends a token without a type, but `type` is a required field of
IdTokenType.

## Decision

### 1. The body has the member `ocppVersion`

`PUT /v1/id-tokens/{idTag}` has the required member `ocppVersion`: `1.6`, `2.0.1` or
`2.1`. It has the same name and the same values as in the registration of a station.

```json
{"ocppVersion": "2.0.1", "status": "Accepted", "type": "ISO14443"}
```

An adapter checks the token by the rules of that version, and answers
`400 invalid_request` when one is broken:

| Member | `1.6` | `2.0.1` | `2.1` |
|---|---|---|---|
| `status` | `Accepted`, `Blocked`, `Expired`, `Invalid` | AuthorizationStatusEnumType without `ConcurrentTx` | the same |
| `expiryDate` | optional | optional | optional |
| `parentIdTag` | optional | not allowed | not allowed |
| `type` | not allowed | required | required |
| `groupId` | not allowed | optional | optional |
| `account` | not allowed | not allowed | optional |

A token of type `NoAuthorization` has an empty `idToken`, so nothing can provision it.

### 2. The step takes the version of the story

OCTANE sends the version of the story. No story changes. The step without a type exists
only in OCPP 1.6.

### 3. The contract stays version 1

ADR 0035 asks for a version 2 when an adapter cannot answer an addition with `501`. A
required member is such a change. This ADR makes one exception, because OCTANE has no
release 1.0, and every known adapter uses the Go package `control` of
[octaneadapters](https://github.com/evcorehq/octaneadapters). OCTANE and that package
get this change in releases that belong together.

### 4. `octane adapter check` asks for the rules

The check sends a token of each version, and tokens that are valid in another version
only. An adapter that takes one of them breaks the contract.

## Consequences

### Positive

- A token of OCPP 2.0.1 is checked by the rules of OCPP 2.0.1.
- The OpenAPI file has one schema for each version, so a generated adapter gets the
  rules without code.

### Negative

- An adapter without this change answers `400` to every id token, because it does not
  know the member. It has to be updated together with OCTANE.
- An adapter with this change answers `400` to an older OCTANE.

## Alternatives considered

- **The adapter remembers the version of the last station.** Rejected: a story can
  provision a token before it registers a station, and an adapter can restart.
- **An optional member.** Rejected: without it, the adapter has to guess again.
- **A version 2 of the contract.** It moves all eight operations for one member.

## References

- OCPP 1.6, sections 7.2, 7.15, 7.27 and 7.28
- OCPP 2.0.1 Edition 4, Part 2, sections 2.27, 2.28, 3.1, 3.3 and 3.43
- OCPP 2.1 Edition 2, Part 2, sections 2.60, 2.61, 3.1 and 3.3; Part 2 - Appendices,
  section 7.1
- ADR 0021, ADR 0029, ADR 0031, ADR 0035
