# ADR 0049: The Control Contract Follows the OCPP Version

- **Status:** Accepted
- **Date:** 2026-12-29
- **Deciders:** Project maintainer, Architect
- **Constitution principles touched:** XI (Conformance Is Verified On the Wire) —
  kept; XII (Scenarios Are Declarative) — kept
- **Amends:** ADR 0021, section 5 (the body of "Provision an id token", the query of
  "Ask the CSMS to send a command", and the form of a password); ADR 0029 (the steps
  that provision an id token); ADR 0035, section 1 (when a change needs a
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

Three more parts of the contract don't follow the version:

- **Commands.** Each version has its own messages of the CSMS. The request for a command
  does not name the version, so an adapter accepts `ChangeConfiguration`, which only OCPP
  1.6 has, for a station of OCPP 2.0.1.
- **The group of an id token.** `groupId` is only the text of the `groupIdToken`. That is
  an IdTokenType, so its `type` is required (2.0.1 Part 2, 2.28; 2.1 Part 2, 2.61). An
  adapter has to make one up.
- **Passwords.** OCPP 1.6 has 16 to 20 bytes in hexadecimal digits (Security Whitepaper,
  A00.FR.205). OCPP 2.x has a passwordString of 16 to 64 characters (Part 2, A00.FR.205).
  The contract says which form to send, but no adapter has to check it.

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
| `groupIdToken` | not allowed | optional | optional |
| `account` | not allowed | not allowed | optional |

A token of type `NoAuthorization` has an empty `idToken`, so nothing can provision it.

### 2. The group is an IdTokenType

The member `groupIdToken` replaces `groupId`. It is an object with `idToken` and `type`,
as in the IdTokenInfoType. Both are required, and follow the rules of the version.

```json
{"ocppVersion": "2.0.1", "status": "Accepted", "type": "ISO14443",
 "groupIdToken": {"idToken": "GROUP01", "type": "Central"}}
```

### 3. A command names its version in the query

`POST /v1/stations/{stationId}/commands/{action}` has the required query parameter
`ocppVersion`. The body is the payload of the command, so it has no place for it. An
adapter answers `400 invalid_request` when a CSMS does not send `{action}` in that
version.

### 4. A password has the form of its version

An adapter answers `400 invalid_request` to a `basicAuthPassword` that breaks the rules of
the version of the station. The error does not repeat the password. An adapter for a CSMS
without passwords can answer `501`.

### 5. The steps take the version of the story

OCTANE sends the version of the story. The step without a type exists only in OCPP 1.6.
The step with a group names the type of the group:

```text
the operator has provisioned id token "A" of type "ISO14443" in group "G" of type "Central" with status "Accepted"
```

### 6. The contract stays version 1

ADR 0035 asks for a version 2 when an adapter cannot answer an addition with `501`. A
required member or parameter is such a change. This ADR makes one exception, because OCTANE has no
release 1.0, and every known adapter uses the Go package `control` of
[octaneadapters](https://github.com/evcorehq/octaneadapters). OCTANE and that package
get this change in releases that belong together.

### 7. `octane adapter check` asks for the rules

The check sends a token of each version, and tokens, commands and passwords that are
valid in another version only. An adapter that takes one of them breaks the contract.

### 8. What stays the same

- The BootNotification answer names no version. RegistrationStatus (1.6, 7.38) and
  RegistrationStatusEnumType (2.0.1 and 2.1, Part 2) have the same three values.
- The Go package `control` of octaneadapters keeps one Go type for the expiry date of all
  versions. It checks the value by the rules of the version first.
- The operations of ADR 0031 name no version, because only OCPP 2.1 has them.

## Consequences

### Positive

- Each token, command and password is checked by the rules of its own version.
- The OpenAPI file has one schema for each version, so a generated adapter gets the
  rules without code.

### Negative

- An adapter without this change answers `400` to every id token, because it does not
  know the member. It ignores the version of a command. It has to be updated together with OCTANE.
- An adapter with this change answers `400` to an older OCTANE.

## Alternatives considered

- **The adapter remembers the version of the last station.** Rejected: a story can
  provision a token before it registers a station, and an adapter can restart.
- **The adapter reads the version of a command from the registration.** Rejected for the
  same reasons.
- **The member `groupType` next to `groupId`.** Rejected: the spec has one object, and an
  adapter could get one member without the other.
- **An optional member.** Rejected: without it, the adapter has to guess again.
- **A version 2 of the contract.** It moves all eight operations for one member.

## References

- OCPP 1.6, sections 5, 7.2, 7.15, 7.27 and 7.28; Security Whitepaper, A00.FR.205
- OCPP 2.0.1 Edition 4, Part 2, sections 2.27, 2.28, 3.1, 3.3 and 3.43
- OCPP 2.1 Edition 2, Part 2, sections 2.60, 2.61, 3.1 and 3.3; Part 2 - Appendices,
  section 7.1
- ADR 0021, ADR 0029, ADR 0031, ADR 0035
