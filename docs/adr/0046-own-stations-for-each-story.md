# ADR 0046: A Story Can Have Stations of Its Own

- **Status:** Accepted
- **Date:** 2026-12-29
- **Deciders:** Project maintainer, Architect
- **Constitution principles touched:** IV (Determinism) — kept; XI (Conformance
  Is Verified On the Wire) — kept; XII (No CSMS-specific adaptation) — kept
- **Amends:** ADR 0007 (`State` also has `StationID`)
- **Amended by:** ADR 0048 — with `--station-id`, the identity of the run stands in place
  of `CP01`

## Context

Every story uses the station `CP01`. A CSMS keeps what a story left there, so an
earlier story can change the result of a later one:

- CitrineOS stores the charging schedules of a station with a unique id. The
  stories use the schedule id 1 again, so 17 stories of OCPP 2.0.1 failed that
  pass on a new station.
- EV Supervision Lite closed each later connection of the station after one
  reservation story. Six stories after it failed. It also allows a station only 60
  connections in 15 minutes.

Such a result says little about the requirement that the story names.

## Decision

### 1. An option gives each story its own stations

With `--own-stations`, the station `CP01` of a story connects as
`CP01-<hash>`. The hash has 8 hexadecimal digits and comes from the id of the
story, so the identity is the same in each run.

The CSMS sees this identity in the connection URL and in the user name of HTTP
Basic authentication. The adapter gets it in every call of the control contract.
Steps, findings and reports still say `CP01`.

The prerequisites of a story run inside it, so they use its stations.

### 2. A station with a client certificate keeps its name

The certificate of the station is a file of the operator. Some CSMSs want the
station identity in its commonName. So a station that the operator registered with
security profile 3 connects as `CP01`.

### 3. The option is off by default

A CSMS without an adapter knows only the stations that a person registered. With
the option, the CSMS must accept unknown stations, or a control adapter must
register them.

A result of a run with the option has its own entry in the cache.

## Consequences

- A story fails for its own reason only. What a story does twice at one station
  still counts, for example two charging profiles with the same schedule id.
- The CSMS keeps a station for each story. A second run against the same CSMS finds
  them again, so a published score needs a new CSMS for each run, as before.
- Id tokens are not part of a station, so the stories still share them. The
  operator must let a token be in more than one transaction, or the CSMS answers
  `ConcurrentTx` when an earlier story left one open.
- The stations of a fleet keep their names too.
- Each story meets a station that is new to the CSMS. Many CSMSs then set or read
  variables of their own after the boot. A station answers these by itself, also
  while a step waits for the same action (ADR 0036).

## Alternatives

- **A new CSMS for each story.** It has no leftovers at all, but some CSMSs need
  a minute to start, and a run has up to 305 stories.
- **Stories that clean up.** A CSMS often has no way to forget a schedule or a
  reservation, and a story that fails halfway does not get to its cleanup.
- **Other ids in each story.** It helps only with the ids that somebody thought of.
