# ADR 0045: The Operator Sets the Security Profile of the Stations

- **Status:** Accepted
- **Date:** 2026-12-28
- **Deciders:** Project maintainer, Architect
- **Constitution principles touched:** II (Two Surfaces, One Engine) — kept; X
  (Security) — kept; XI (Conformance Is Verified On the Wire) — kept; XII
  (Scenarios Are Declarative) — kept
- **Amends:** ADR 0027, sections 2 and 6 (the form of the password, and the
  profile of a step that names none); ADR 0035, section 2 (the keys of a
  connection profile)

## Context

Most stories say `station "CP01" connects to the CSMS` and name no security
profile. OCTANE then connects without credentials: security profile 0.

Many CSMSs accept only the security profiles 1 to 3. OCPP 2.0.1 and 2.1 define no
other profile. Against such a CSMS almost every story fails at its first step. An
operator can write the credentials into the URL
(`wss://CP01:<password>@host`), but that has three faults:

- The password is in the shell history and in the list of processes.
- The URL sends it on every connection. The stories that connect *without* a
  password then send one, and the CSMS cannot refuse them.
- It does nothing for security profile 3.

Two more settings stand in the way. The password must be in hexadecimal form, so
an operator of an OCPP 2.x CSMS cannot use the password that the CSMS already has.
And every story uses the station `CP01`, an identity that some CSMSs do not accept.

### How CSMSs know their stations

A survey of the public setup guides of CSMSs and chargers (December 2026) found these
ways. OCTANE supports each of them but the last one:

| Way | Where | Found at |
| --- | --- | --- |
| HTTP Basic authentication, password as text or hexadecimal | security profiles 1 and 2 | most of them; a guide often names only one of the two forms |
| Client certificate | security profile 3 | CSMSs for public charging |
| Token in the path of the URL | not in OCPP | several |
| Token in the query of the URL | not in OCPP | few |
| Only the identity in the URL | security profile 0 | several |
| Private mobile network or VPN | below OCPP | public charging, OCPP 1.6 |
| Own HTTP header | not in OCPP | one |

## Decision

### 1. A default security profile

`--security-profile <0 to 3>` sets the profile of each step that names none. The
default is 0, so a run without the flag does not change. It applies to these steps:

- `station ... connects to the CSMS`
- `station ... offers subprotocols ... to the CSMS`
- `the operator has registered station ...`

`octane adapter check` signs its station in with the same settings.

Such a step does the same as the step that names the profile: same address, same
credentials, same TLS rules.

**A step that names a profile always wins.** A story that sends a wrong password, or
none, does so with every default. The default changes how a station gets in, never
what a story checks.

The stations of a fleet (ADR 0032) connect on their own and without credentials. The
default does not apply to them.

### 2. One URL is enough

With profile 2 or 3 as the default, a `wss` URL in `--csms-endpoint` is also the
address for that profile. An address of its own (`--csms-tls-endpoint`,
`--csms-client-certificate-endpoint`) still wins.

### 3. OCTANE checks the settings before the run

A default profile that cannot work is a configuration error (exit code 64) with the
name of the missing setting:

| Default | Needs |
| --- | --- |
| 1 | a station password, and an address without TLS |
| 2 | a station password, and a `wss` address |
| 3 | a station certificate with its key, and a `wss` address |

Without this check, each story would end as `skipped`.

A default from 1 to 3 together with a user in a URL is an error too, for the second
fault in the context.

When the CSMS answers `401` to a station without credentials, the finding names
`--security-profile`.

### 4. The password can be text

`OCTANE_STATION_PASSWORD` stays the only source of the password, and a connection
profile can still name another variable. There is no flag for its value (principle X).
It has one of two forms:

| Form | OCPP 1.6 sends | OCPP 2.0.1 and 2.1 send |
| --- | --- | --- |
| 32 to 40 hexadecimal digits: 16 to 20 bytes | the bytes | the digits |
| a `passwordString` of 16 to 64 characters | its characters, when there are at most 20 | its characters |

The first form is that of ADR 0027 and wins when both fit. EVerest reads an
`AuthorizationKey` from the CSMS in the same way: hexadecimal digits are bytes, and
another text is the password itself. The limits are those of
the specifications: A00.FR.205 of the OCPP 1.6 Security Whitepaper, and A00.FR.205 of
OCPP 2.0.1 Part 2. OCPP 1.6 has no password of more than 20 bytes. A run for OCPP 1.6
only is then a configuration error. In a run for more versions, the steps of OCPP 1.6
that need the password end their story as `skipped`.

The runner hides both forms in traces and findings.

### 5. The identity of the station

`--station-id <identity>` is the identity of the station that the stories call
`CP01`. It is in the connection URL, in the user name (A00.FR.204) and in each request
to the control adapter. Stories, findings and reports keep the name `CP01`. A station
with another name in a story keeps that name.

The identity has 1 to 48 characters, and no colon and no control character: the
limits of OCPP 2.0.1 Part 4 and of HTTP Basic authentication.

### 6. A token in the URL

`{token}` in any address of the CSMS stands for the value of `OCTANE_STATION_TOKEN`:

```text
wss://csms.example.org/OCPP16/acme/{token}   ->  .../OCPP16/acme/<token>/CP01
wss://csms.example.org/ocpp?auth={token}     ->  .../ocpp/CP01?auth=<token>
```

OCTANE percent-encodes the token for its place, and puts it in only when it connects.
The terminal interface, the cache key and the reports keep `{token}`, and the runner
hides the token in traces and findings. `{token}` without a value is a configuration
error.

A token in the URL is not a security profile. OCPP knows only the profiles 0 to 3, so
such a connection has profile 0 unless `--security-profile` says more. The stories about
security profiles keep their requirements.

The identity is the last part of the *path* (OCPP-J 1.6, section 3.1.1). A query stays
behind it.

### 7. What OCTANE does not support

- **Own HTTP headers.** OCPP does not define them, and the survey found one CSMS with one.
- **A password of fewer than 16 characters.** The specifications do not allow it.
- **A private network.** OCTANE needs no setting: run it inside that network.

### 8. Both surfaces have the settings

| CLI | Connection profile | GitHub Action |
| --- | --- | --- |
| `--security-profile` | `securityProfile` | `security-profile` |
| `--station-id` | `stationId` | `station-id` |
| variable `OCTANE_STATION_PASSWORD` | `stationPasswordEnv` | variable of the step |
| variable `OCTANE_STATION_TOKEN` | `stationTokenEnv` | variable of the step |

The profile and the identity are part of the cache key (ADR 0016).

## Consequences

### Positive

- A CSMS that wants credentials can run every story with one flag and one variable.
- The stories about a missing or a wrong password keep their meaning.

### Negative

- Without a control adapter, a story that changes the password leaves the new one in
  the CSMS. With a default profile of 1 or 2, the CSMS then refuses the next stories
  until a person sets the password again. An adapter sets it before each story.

## Alternatives considered

- **A flag for the password.** Rejected: other users of the machine can read it in the
  list of processes, and it stays in the shell history.
- **Take the credentials from the URL.** Rejected for the faults in the context.
- **Try without credentials first, and then with them.** Rejected: OCTANE would hide
  which profile the CSMS wants, and the result would depend on a guess.
- **A profile in each story.** Rejected: principle XII. The profile of a CSMS is a fact
  about the CSMS, not about the scenario.

## References

- OCPP 1.6 Security Whitepaper, section 2 and A00.FR.203 to A00.FR.205
- OCPP 2.0.1 Part 2, use case A00; Part 4, section 3.1
- ADR 0016 (cache key), ADR 0021 (control contract), ADR 0027, ADR 0028, ADR 0032,
  ADR 0035
