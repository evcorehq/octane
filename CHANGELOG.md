# Changelog

All notable changes to OCTANE are documented here.
This project adheres to [Keep a Changelog 1.1.0][kac] and
[Semantic Versioning 2.0.0][semver].

[kac]: https://keepachangelog.com/en/1.1.0/
[semver]: https://semver.org/spec/v2.0.0.html

## [Unreleased]

### Added

- `apt`, `dnf` and `brew` install and update OCTANE, from
  [evcorehq/packages](https://github.com/evcorehq/packages) and
  [evcorehq/homebrew-tap](https://github.com/evcorehq/homebrew-tap).

### Changed

- CI runs the fuzzers and the strictness suite beside the tests, keeps compiled code
  between runs, and skips its jobs on `main` when a pull request passed with the same files.
- The testing guide names PostgreSQL 16, the oldest version that EVCore supports, in
  place of 19.

### Removed

- The release no longer writes a formula for the tap `evcorehq/homebrew-octane`, which
  never existed.

### Fixed

- `make check` and `make test-scripts` pass with the Bash 3.2 of macOS. Before, 19 of the 32
  tests of the shell scripts failed, because `action/entrypoint.sh` read empty lists in a
  way that only later versions of Bash accept.

## [0.6.0] - 2026-12-30

OCTANE and its control adapters follow the rules of each OCPP version for id tokens,
commands and passwords. This version needs adapters that do the same: octaneadapters v0.6.0
or later, or an adapter of your own with the changes below.

### Added

- A station of OCPP 2.0.1 or 2.1 reports the charging profiles that it accepted when the
  CSMS asks for them and no step expects it. Before, it always answered `NoProfiles`. The
  new step `station "CP01" stays online for 5 seconds` lets the station answer the CSMS
  between two steps (ADR 0036).

### Changed

- **Breaking:** the control contract names the OCPP version of an id token. The body of
  `PUT /v1/id-tokens/{idToken}` has the required member `ocppVersion`, and an adapter
  checks the token by the rules of that version. Before, an adapter could not tell a token
  of OCPP 2.0.1 from one of OCPP 2.1. An adapter without this change refuses every id
  token (ADR 0049).
- **Breaking:** the request for a command has the required query parameter `ocppVersion`. An
  adapter refuses an action that a CSMS does not send in that version, such as
  `ChangeConfiguration` in OCPP 2.0.1. In Go, `api.Controller.SendCommand` takes an
  `api.Command` (ADR 0049).
- **Breaking:** the group of an id token has a type, which OCPP 2.0.1 and 2.1 require. The
  member `groupIdToken`, an object with `idToken` and `type`, replaces `groupId`. The step
  is now `the operator has provisioned id token "..." of type "..." in group "..." of type
  "..." with status "..."` (ADR 0049).
- An adapter checks `basicAuthPassword` by the rules of the version of the station (ADR
  0049).
- `octane adapter check` sends id tokens of each OCPP version. It also sends tokens,
  commands and passwords that break the rules of their version, such as the type `VIN` in
  OCPP 2.0.1, the type `NoAuthorization`, or a member that is `null`.
- The step `the operator has provisioned id token "..." with status "..."` exists only in
  OCPP 1.6. In OCPP 2.0.1 and 2.1 an id token always has a type (ADR 0049).
- In the stories `chargingprofile_resume_powerfailure` and
  `chargingstation_reset_resume_profile`, the station stays online for 5 seconds after it
  accepted the charging profile. So a CSMS that keeps only the profiles that a station
  reports, such as CitrineOS, can ask for them.
- In the story `transaction_remotestop_rejected`, the CSMS stops the running transaction and
  the station rejects it. Before, the CSMS had to send the command for a transaction that it
  does not know, which section 5.12 of OCPP 1.6 does not ask for. So a CSMS that checks the
  transaction first, such as SteVe, can pass. The parameter `unknown_transactionId` is gone
  from `octane.yml`.
- OCTANE checks the password that a CSMS makes for a station: 16 to 20 bytes for OCPP 1.6,
  and a passwordString of 16 to 64 characters for OCPP 2.0.1 and 2.1. A password that breaks
  these rules fails the step, and the report names the requirement A00.FR.205 or A00.FR.304.
  `octane adapter check` reports it too (ADR 0050).

## [0.5.0] - 2026-12-29

A station can sign in to every CSMS: with a password, with a client certificate, and with
the identity that the CSMS knows. The Octane Score has a new formula, so scores of earlier
versions do not compare with the new ones. See Changed and Removed.

### Added

- The OpenAPI file of the control contract has a fixed address,
  `https://evcorehq.github.io/octane/control-contract/v1/openapi.yaml`, and each release has
  it as `octane-control-contract-v1.yaml` (ADR 0035).
- The website has the page "Start from the OpenAPI File", with an example adapter that takes
  its routes and its checks from the file. CI checks it with `octane adapter check`.
- `octane run --own-stations` gives the stations of each story an identity of their own, so
  that what a story leaves in the CSMS does not change a later one (ADR 0046). The action
  has the input `own-stations`.
- A control adapter can answer the registration of a station with `200` and the password
  that the CSMS made. The station then uses that password (ADR 0047). `octane adapter check`
  accepts this answer.
- `--security-profile` sets how a station signs in when the story names no security profile:
  with a password (1), with TLS and a password (2), or with TLS and a client certificate (3).
  A CSMS that refuses stations without credentials can now run every story. A story that
  names its own security profile keeps it (ADR 0048).
- `--station-id` gives the station `CP01` of the stories the identity that the CSMS knows.
  With `--own-stations`, each story adds a part of its own to it, such as `EVSE-7-1f3a9c2e`.
- `OCTANE_STATION_PASSWORD` can be text, not only 16 to 20 bytes in hexadecimal form.
- A connection profile has the keys `securityProfile` and `stationId`, and the GitHub Action
  the inputs `security-profile` and `station-id`.
- `octane adapter check` has the flags `--security-profile`, `--station-cert-file` and
  `--station-key-file`, so it works with a CSMS that wants credentials.
- The README, the home page and a page of the website show how to sign in to a CSMS that
  wants a password or a client certificate.

### Changed

- With a security profile, OCTANE checks before the first story that the password, the
  certificate and the address are there. A missing one is an error with exit code 64.
- A run with `--security-profile 1` or `2` and without a control adapter does not use the
  cache, because a new password can change each result.
- A finding about a refused connection (status 401) names `--security-profile`.
- In the stories `customerinformation_clear_localauthlist` and its form for OCPP 2.1, the
  station accepts a list update that the CSMS sends by itself after it cleared the data. So
  a CSMS that is faster than the operator no longer fails.
- The boot stories no longer send NotifyEvent. Almost every story of OCPP
  2.0.1 and 2.1 starts with it, so a CSMS without that message got no result at all. The
  stories that are about the state of a connector still send it.
- `chargingstation_boot_pending` accepts each interval that the CSMS answers with Pending,
  because some CSMSs have a shortest or a fixed interval. The operator asks for 30 seconds
  in place of 5, also in `chargingstation_boot_messages_refused`.
- `the CSMS sends nothing ...` does not count `SetVariables` and `TriggerMessage`: a CSMS
  can configure a station and read its state at any time after the boot (ADR 0036).
- In the stories `station_password_update_accepted` and `basicauthpassword_update_accepted`,
  the station keeps the connection open for a second after its answer, so that the CSMS can
  read it.
- In `chargingprofile_multiple_accepted` and `chargingprofile_externalconstraints_id`, each
  charging profile has a schedule id of its own. CitrineOS keeps a schedule id once for each
  station.
- The story `transactionlimit_cost_csms` has an id token of its own, so that open
  transactions of other stories take nothing off its credit.
- Traces hide the value of the variable `BasicAuthPassword`, as they do with the key
  `AuthorizationKey`.
- A step that waits for `SetVariables`, `GetVariables`, `ChangeConfiguration` or
  `GetConfiguration` no longer fails when the CSMS first sends one for other variables or
  keys. The station answers it by itself, as it does with other actions (ADR 0036). This
  is so for a new `AuthorizationKey` too, and for a `ChangeConfiguration` with another value.
- The operator asks for a command, and the station sends a message, at the earliest one
  second after a step in which the station answered a command. A CSMS that was still
  reading the answer could lose a story, such as `displaymessage_get_all`, which reports
  what the CSMS asked for (ADR 0036).
- `octane score` has a new formula (ADR 0045): the mean of the 47 areas of OCPP 1.6, 2.0.1
  and 2.1, from 0 to 1000. An area counts by the share of its stories that passed in every
  run. A story that was skipped or did not run did not pass, so only a CSMS that
  passes every story of every version gets 1000. The formula version is now 2: calculate
  old scores again before you compare them.
- `octane trend` shows the score of the OCPP version as a percentage.
- `octane.json` has the object `score`, for all OCPP versions. The entries of `scores` have
  `areas`, `areasPassed`, `areasCouldPass` and `storiesPassed`. The JUnit properties
  `octane.score` and `octane.grade` are for all versions, and `ocpp.score`, `ocpp.areas` and
  `ocpp.areasPassed` are new.
- The OpenAPI file of the control contract names each error status of an operation, in place
  of one `default` answer, and lists the statuses of an id token. So generated code has
  them. The contract itself stays the same.

### Fixed

- The identity of the station stands before the query of `--csms-endpoint`, not after it.
- `octane score` names the stories of an OCPP version that it cannot rate, also when no other
  story of that version ran.

### Removed

- The flag `--out-of-scope` of `octane score`, `couldReach` in the JSON output, the range
  with other weights, and the score of a certificate (ADR 0045). In `pkg/score` this
  removes `Area`, `ErrScope` and `Options.OutOfScope`, and changes `Ranking`.

## [0.4.1] - 2026-12-28

This version changes the documentation. The stories and the results stay as in v0.4.0.

### Added

- A code of conduct, a security policy, and templates for issues and pull requests.
- Examples for the packages that a program can import: stories, keywords, the runner,
  the reports, the cache and the transport. The tests run them.
- A README in each package, made from its Go comments and examples. `make readmes` writes
  them, and CI checks them.

### Changed

- The docs and the Go example adapter use `github.com/evcorehq/octaneadapters`, the new
  name of `github.com/evcorehq/octane-adapters`. Its container images keep their names.
- The website uses Docusaurus 3.10.2, React 19.3.1 and TypeScript 7.1.2. Dependabot now
  updates its packages in one pull request, because they only build with matching versions.

## [0.4.0] - 2026-12-28

Octane tests ISO 15118 for OCPP 2.0.1 too. A CSMS for OCPP 2.0.1 without ISO 15118 gets a
lower score than with v0.3.0, and one story has a new id. See Changed.

### Added

- The website has a page that shows how to set the URLs of a CSMS, with a video.
- The page of the adapters on the website shows how to start the lab, the program that plays
  the other parties of the ISO 15118 stories.
- The website measures its visits with Google Tag Manager if the visitor accepts it, and
  has a privacy notice.
  The `octane` program is not affected.
- 18 stories test ISO 15118 for OCPP 2.0.1: contract certificates (C07), the V2G certificate
  of a station (A02), certificates for an EV (M01 and M02), CA certificates (M03 and M05), the
  OCSP status of a certificate (M06), charging schedules of an EV (K15 to K17) and customer
  data of a certificate (N10). 17 of them were stories for OCPP 2.1 only, and now test both
  versions: they moved from `scenarios/v21` to `scenarios/v201`.
- Dependabot looks for new versions of the Go modules, the npm packages of the website, the
  GitHub Actions and the base image, on the first day of every other month.

### Changed

- The story for the V2G certificate of a station in OCPP 2.1, with a `requestId`, has the new id
  `v2gcertificate_renew_accepted_ocpp21`. The id `v2gcertificate_renew_accepted` is the story
  for OCPP 2.0.1, which has no `requestId`.
- A CSMS for OCPP 2.0.1 that does not support ISO 15118 gets a lower score, as in OCPP 2.1.

## [0.3.0] - 2026-12-27

The GitHub Action reads its inputs again, and many corrections make the stories
accept a correct CSMS and refuse a wrong one. Results can differ from those of v0.2.0.

This release can break a script: some flags and exit codes are gone, and a key that Octane
does not know in `octane.yml` is an error. See Changed and Removed.

### Added

- In an expected payload of OCPP 2.x, `["<each>", {...}]` checks every element of a list, and `"<second!first>"` keeps a value that is not the one of `first`.
- The guide "Build an adapter" has a complete example in TypeScript, Java, C# and
  Rust too, next to Python and Go. CI runs `octane adapter check` against all six.
- The step `the operator has provisioned id token ... with parentIdTag ... and status ...`
  for OCPP 1.6. The control contract had the field already.
- The step `the charging profile of station ... has an absolute or relative schedule with
  limit ...` for OCPP 1.6. Three more stories check the limit that the operator asked for.

### Changed

- A control adapter that answers `502` without `csms_refused`, as a proxy does when the
  adapter is down, is a failure of the setup, not of the CSMS. So is a step whose earlier
  step did not run, and an empty value for the control contract.
- `octane adapter check` checks the address in `--csms-endpoint` (exit code 64), and exits
  with 2 when the station cannot connect to the CSMS. It has the flag `--csms-ca-file`.
- A key that Octane does not know in `octane.yml`, such as a removed or misspelled one, is an
  error with exit code 64. Before, Octane ignored it.
- `octane run` and `octane validate stories` exit with 64 when they find no story. Before, a
  wrong path gave a green job.
- `--csms-endpoint` must start with `ws://`, `wss://`, `http://` or `https://`. Another address
  exits with 64 before the first story.
- `octane compare` exits with 64 when both reports are the same run.
- `octane adapter check` exits with 2 when no adapter answers at the address.
- `octane score` names the stories whose `Spec-Ref` has no known section, and does not count
  them. An unknown `ocppVersion` in a certificates file is an error.
- A run that has a story with a fleet runs one story at a time.
- OCPP 2.0.1 and 2.1: a CSMS that uses a message id again for another message fails the story
  (Part 4 section 4.1.4). A command that breaks its message definition fails it when it comes.
- OCPP 2.0.1 and 2.1: `the CSMS sends nothing ...` does not count questions, such as
  `GetVariables`. Before, only three of them did not count.
- The OCPP 1.6 stories have the tag `ocpp1.6`. `--ocpp-version 2.0.1` or `2.1` no longer
  selects them.
- OCPP 1.6: a CSMS that uses a message id twice on one connection fails the story (OCPP-J
  1.6 section 4.1.4).
- OCPP 1.6: a command that breaks its message definition fails the story, also when it comes
  while a step waits for an answer.
- `octane run scenarios/v21` runs alone. Its stories depended on a story of
  `scenarios/v201`.
- `Timeout` in the Meta section of a story works. It is the longest time for the story and
  its prerequisites, without the Teardown. A story that takes longer stops, and fails with
  the class `setup`. The Timeouts of the stories of Octane leave time for each step.
- The default branch is `main`. It was `master`. Links and pins to `master` need the
  new name.

### Removed

- `--insecure-skip-verify`, `insecureSkipVerify` in `octane.yml`, `OCTANE_INSECURE_SKIP_VERIFY`
  and the input `insecure-skip-verify` of the GitHub Action. They changed nothing: Octane
  always verified the certificate of the CSMS. Name a private CA with `--csms-ca-file`. A
  command that still gives the flag stops with exit code 64.
- The flags and settings that did nothing: `--verbose`, `--fail-on`, `failOn` in
  `octane.yml`, `OCTANE_FAIL_ON` and the input `fail-on` of the GitHub Action. A command
  that still gives one of the two flags stops with exit code 64. Remove them from your
  scripts.
- The exit codes 9, 65, 66 and 70, and the cache status `hit-skip`. No command gave them.
- The Go packages and names that nothing used: `pkg/wire`, `rand.Real`,
  `lex.TokenNewline`, the interface `lex.Lexer`, `runner.CacheHitSkip`, and the fields
  `DurationMS` and `TracePresent` of `model.StoryReport`. The reports are the same.
- `packaging/nfpm.yaml`, `action/Dockerfile` and their `make` targets. GoReleaser builds
  the packages and the image from its own settings.

### Fixed

- Stories of OCPP 2.1: after its own first charging profile, the CSMS changes that profile and does not need an id that the operator chose (K01.FR.39, K02.FR.03).
- Stories of OCPP 2.x: the CSMS chooses the ids of its log requests and messages, and the running cost of a transaction. The stories provision each id token that the operator uses.
- Stories of OCPP 2.x: `chargingprofile_externalconstraints_id` sets a low maximum at its end, so that the next profiles of the CSMS can have low ids.
- Stories of OCPP 2.x: `chargingstation_boot_messages_refused` sends nothing after the answer Rejected. The CSMS may then close the connection (B03).
- Stories of OCPP 2.x: a CSMS that keeps an id token which it must remove, sets another attribute than Actual, clears the same monitor twice, gives a priority profile a duration, offers more energy transfer modes than the account has, or resets one EVSE in place of the station now fails.
- When an operator step asks for a command, the station first answers the commands that the CSMS sent on its own, and answers while the operator asks. A CSMS that sends no command while its own one has no answer (OCPP-J section 4.1.1) no longer fails almost each such story (ADR 0036).
- The steps about `currentTime`, and `"<now>"` in an expected payload, fail when the CSMS gives a time more than five minutes from the clock of OCTANE (OCPP 1.6 sections 4.2 and 4.6, OCPP 2.x G02.FR.03). The OCPP 2.x stories use it.
- OCPP 1.6: `MeterValues` names the transaction that runs (section 4.7).
- OCPP 1.6: `the CSMS accepts the response without error` fails on each answer that answers no message of the station (OCPP-J section 4.1.4).
- OCPP 1.6: a command that only a station sends breaks OCPP-J section 4.2, and not the requirement of the step.
- OCPP 2.x: a CSMS may send `null` in place of an empty payload (Part 4, section 4.1.5), and may write an identifier, such as an idToken, in another case (Part 2, section 2.1.4).
- OCPP 2.x: a CALL with an unknown action, or one that only a station sends, breaks Part 4, section 4.1.7, and not the requirement of the step.
- OCPP 2.x: an error does not show a credential that stands alone in a field, or that the story kept.
- OCPP 2.x: the answer to a GetTransactionStatus that no step expects says whether the transaction is ongoing (E14.FR.01 to E14.FR.03).
- OCPP 2.x: an error code that OCPP does not have is a mistake of the story, and not of the CSMS.
- OCPP 2.1: the station names the file that it uploads, and adds the name to a location that ends with a slash (N01.FR.19 and N01.FR.21).
- OCPP 2.1: a step that gets a CALLRESULTERROR in place of an answer reports its error code.
- `the CSMS presents a valid server certificate` accepted a wildcard certificate when its
  commonName was a wildcard too.
- A station connects again through an https proxy that has an IP address.
- An error about a wrong address no longer shows the password in it. A password in a broken
  `ChangeConfiguration` or `SetVariables` no longer stays in the reports.
- `compare`, `score` and `--failed-from` with a report directory use the run that started
  last, also when somebody gave the directory of a run another name.
- The GitHub Action rates and compares the report of its own run, never an earlier one.
- The reports give the right reason for a skipped story whose Teardown failed too.
- `octane trend` leaves out a story whose `Spec-Ref` has no known section. `octane score`
  also names such a story when no other story has its OCPP version.
- The filter by version in `octane tui` shows the stories without a version, which it runs.
- The man pages show the arguments, such as `<report>`.
- A CSMS certificate that has its name only in the commonName, as OCPP asks for
  (A00.FR.309), is valid (ADR 0044). Before, every TLS story failed.
- `the CSMS presents a valid server certificate` accepts the certificate of a CSMS with more
  than one address: the subjectAltName has the commonName and the host (A00.FR.511).
- `--csms-ca-file` applies to every TLS connection. A `wss` address in `--csms-endpoint` and
  `octane adapter check` did not use it.
- A run with another `--csms-ca-file` no longer takes a result from the cache.
- The live output, the reports and the cache no longer show a password that is in an error
  message or in the reason of a skip.
- The client of the control adapter follows no redirect, so its token stays with the adapter.
- A run that is stopped keeps the failure that a story already had.
- `Timeout` no longer cuts the Teardown of a story.
- A fleet that cannot start is a mistake in the setup, not a failure of the CSMS.
- The end of a story closes each connection of its stations, also one that a reconnect
  replaced.
- A story without a version tag, and its prerequisites, run in the version of
  `--ocpp-version`.
- A story path can be a link to a folder.
- The website: wide tables scroll on a phone, and the page does not. The complete story
  example asks for the reservation that it checks. The CI example of the adapter guide takes
  the stories of the release that the action runs.
- The documentation: the exit codes, the cache, stories with more than one station, steps with
  quoted values, and examples with steps that do not exist.
- OCPP 2.0.1 and 2.1: the message ids of Octane differ in each story and run (Part 4 section
  4.1.4). A CSMS could take the message of a second story for a retry.
- OCPP 2.0.1 and 2.1: a mistake in a story, such as an invalid payload, has the class `setup`
  and not `wire`.
- OCPP 2.1: 19 stories find more mistakes of a CSMS: a transaction limit that the station does
  not support, a default DER control with a time, another profile after a resume, a dynamic
  profile with two periods, and a driver tariff with `validFrom`.
- OCPP 2.0.1 and 2.1: eight stories accept each answer that the specification allows: any
  charging profile in the dynamic control mode, a first V2X profile without a setpoint, two
  schedules after a refused one, and split requests in any order.
- A message of the CSMS that is no JSON shows no password in the errors and in the log.
- OCPP 1.6: `connector_unlock_failed`, `connector_unlock_notsupported` and
  `transaction_remotestart_rejected` failed with every CSMS. Their last step worked only
  after a ReserveNow.
- OCPP 1.6: a CSMS that numbers transactions with zero or negative numbers passes. The
  specification allows them.
- OCPP 1.6: sixteen stories run alone against a CSMS that knows no station and no idTag.
  Four did not register the station, and twelve did not provision the idTag.
- "Did you mean" also finds the keyword for a step with values. The values counted as
  mistakes, so a step such as `station "CP01" send Heartbeat` got no suggestion.
- The GitHub Action read no input with a hyphen in its name, such as `csms-endpoint`,
  and stopped. An input of several lines lost all but the first, and a pattern such as
  `scenarios/boot*.story` found no file.
- A cycle of `per-run` or `global` dependencies ended `octane` with a stack overflow.
- A prerequisite of a prerequisite did not run for the second station of a story, nor in
  the right order for a `per-run` one. The stories that needed it could fail where they
  must be skipped.
- A `Depends` id that no story of the folder has stops the run. The story ran without its
  prerequisite. A path to one `.story` file still runs that file alone.
- The steps of a prerequisite that two others share run once in the story, not twice.
- With the cache on, the second station of a story with a `per-run` or `global`
  prerequisite got the result of the first one.
- `causeChain` names every prerequisite between a skipped story and the first cause.
- `--no-cache` needs no home directory.
- OCPP 1.6: a step that waits for an answer, such as "the CSMS accepts StopTransaction",
  accepted the answer to another message.
- OCPP 1.6: "the CSMS accepts the response without error" waits for the whole time. A
  CALLERROR after another message of the CSMS passed.
- OCPP 1.6: a charging profile in watts no longer passes for the limit in amperes, and a
  station answers GetCompositeSchedule in the unit of the request.
- OCPP 1.6: each station has its own running transaction, and a refused StartTransaction
  leaves none.
- "The OCPP-J handshake completes within" checks how long the opening handshake took. The
  time started after it, so the step passed for a slow CSMS.
- "Station is in the connected state" and "the connection is open" see that the CSMS closed
  the connection.
- The identity of a station is percent-encoded in the connection URL.
- A "tries to connect" step fails when the run cannot send the request, for example without
  an endpoint.
- A cipher suite of TLS 1.3 is a mistake in the story, not a missing suite of the CSMS.
- OCPP 2.x: the elements of an expected list match in any order. A list such as
  `["<any>", "DC"]` failed for `["DC", "AC"]`.
- OCPP 2.x: `"<now>"` in an expected payload, and `"<none>"` before the end of a list, are
  mistakes in the story. They matched every value.
- "Send raw bytes" sends the bytes unchanged, so a story can send a message that is no JSON.
- "Expect a frame" steps no longer report a stopped run as a timeout, and type 2.9 is not
  type 2.
- Windows: a run with the cache takes its locks. Each lock was busy, so each story failed.
- Several runs can create the same cache directory at the same time, and
  `octane cache prune` can run beside `octane run`.
- A `Cache-TTL` under one second is no longer the same as no TTL.
- A run that stops takes no lock of the cache.
- A station that connects with TLS uses the proxy of the environment, as it does without
  TLS.
- Stories: a comment and a line of spaces can stand anywhere, as the documentation says.
- Stories: these mistakes are errors now. Before, a part of the story did not run, without
  a message: `Parallel` without `End-Parallel`, another line in a `Parallel` block,
  `Depends: other` on one line, a dependency without its indent or its dash, an empty
  `Name`, `Id` or `Spec-Ref`, a `Timeout` or `Cache-TTL` that is not above zero, a key twice
  in `Meta`, and a parameter with a type, such as `{n:int}`.
- Errors about a value in `Meta` show its column.
- A keyword with a malformed pattern stops the program at startup, and "did you mean"
  suggests only steps of the OCPP version of the story.
- The examples of the Action use `172.17.0.1`. `localhost` is the container of the action.
- `octane cache info`, `prune` and `clear` use `cacheDir` of `octane.yml`, as `octane run`
  does. `clear` emptied another directory.
- `octane keywords resolve` finds the keywords of every OCPP version. It found only those
  without a version.
- `--insecure-skip-verify=false`, `--max-parallel 0`, `--lock-timeout 0` and
  `OCTANE_INSECURE_SKIP_VERIFY=false` replace the value of `octane.yml`.
- A report directory can have characters of a pattern, such as `[`, in its name.
- `octane run` prints no `report-dir=` for a report that it could not write.
- `octane tui`: after you clear a filter, the keys act on the highlighted story. They acted
  on another one, or on a story that the filter hides.
- `octane tui`: an answer shows the action of its own request when the CSMS and the station
  use the same message id.
- `octane compare` compares the stories that run once in each run. It reported each one as
  missing in both reports.
- octane.json has its times in UTC, as the other reports, its most severe findings first,
  and no duration below zero.
- output.xml names the version of OCTANE that wrote it, and a run in which every story was
  skipped has the status SKIP. It was PASS.
- A report hides the whole password when it has a quote, a backslash or an `@`. The part
  after that character stayed in the text.
- `octane tui`: a story that was skipped in one scope and passed in another shows as
  skipped.
- A story that `Ctrl-C` or a timeout of the run stopped after steps that passed counts as
  skipped, with its times. It counted as passed. Its Teardown gets time to end.
- A step that cannot run against the CSMS ends the story also when a step before it failed.
- Two paths that name the same story file run it once.
- `--lock-timeout 0` does not wait for a lock. It waited 60 seconds.
- `octane run` exits with 2 when it cannot write its reports and no story failed. It
  exited with 0.
- A mistake on the command line, such as an unknown command, flag or OCPP version, exits
  with 64. It exited with 2, and with 0 for `octane validate scenarios`.
- `--failed-from` refuses a JSON file that is not a report.
- `octane skip remove --story` finds a skip whose story no longer exists.
- `octane keywords resolve` answers for the other OCPP versions when a value has a wrong
  type in one of them.
- An error about the station password names the variable of the connection profile.
- `octane tui`: `space` in the Failures pane marks the story of that pane, the Failures
  pane opens on the selected story, the Run pane follows the steps again after you scrolled
  them, a report shows the messages of a story in every scope, and the command to copy
  names `--ocpp-version all`.
- GitHub Action: `max-parallel: 1` wins over `octane.yml`, and `compare-to` compares nothing
  when the run did not end.
- A station follows no HTTP redirect. It sent its password to the new address, also when
  that had no TLS.
- Reports hide the credentials that a string of an OCPP message quotes, and the value that
  NotifyReport gives for a variable such as `BasicAuthPassword`.
- "The CSMS refuses TLS versions older than 1.2" offers every old cipher suite, and fails
  when the CSMS does not answer. A CSMS that accepted TLS 1.1 with an RSA key exchange
  passed.
- "The CSMS refuses the connection" does not take a TLS alert as the answer to a wrong
  password.
- A command that the CSMS sent before a station connected again is not taken for one on the
  new connection.
- OCPP 1.6: "the RemoteStartTransaction has a charging profile" names the requirement when
  the CSMS sends none, a ReserveNow that already expired fails, and a station is not in the
  registered state between a new BootNotification and its answer.
- OCPP 2.x: a station that is ready to answer a command fails the step when that command is
  not valid.
- OCPP 2.x: a mistake in the payload of a step counts as a wrong setup. It counted as a
  requirement that the CSMS broke.
- OCPP 2.x: a number that a story keeps is equal to one with the same value: 1.50 is 1.5.
- OCPP 2.1: a station uploads a file only to the location that it got, and uses the proxy of
  the environment.
- Stories: a section or a `Parallel` block without steps is an error. A story without steps
  passed.
- Stories: a tab is an error in the whole file, as the documentation says. So is a field of a
  dependency that comes twice or an empty `id`. A section in the wrong place gets an error
  that names it.
- OCPP 2.1 stories: a CSMS can answer NotifyEVChargingNeeds with `Processing`, has 60 seconds
  for the charging profile, can send up to three schedules, and chooses the setpoint. They
  accepted one answer only.
- OCPP 2.x stories: TriggerMessage for StatusNotification must have a connectorId
  (F06.FR.13).
- OCPP 1.6 stories: the CSMS can choose any heartbeat interval above zero, and must accept a
  refused UnlockConnector or RemoteStartTransaction without an error.
- OCPP 2.x: `"<none|a>"` in an expected payload is `a` or no field.
- `octane compare` reads OCPP 2.0.1 and 2.1 messages. It took each CALLERROR with a code of
  2.x, each SEND and each CALLRESULTERROR for an invalid frame.
- `octane score --against` reports no share of wins for two equal scores.
- octane.json has an empty list for a story without findings. It had `null`.

## [0.2.0] - 2026-12-26

OCPP 2.0.1 and 2.1, control adapters for any CSMS, a terminal interface, and a score.
The module path is `github.com/evcorehq/octane`.

### Added

- The website installs OCTANE from the packages of the newest release: Linux, macOS,
  Windows, `go install` and the container image.
- The website has a new home page. It shows the terminal interface, how to test
  your own CSMS, and what OCTANE is and is not. A shared link has a picture.
- The website has the section "Test your CSMS". Its main page builds a control
  adapter step by step, with a complete example in Python and in Go. CI runs
  `octane adapter check` against both examples (`website/examples/`).
- The website has a guide to the terminal interface, and pages about the score,
  about what OCTANE is not, and with questions and answers. Its lists of stories
  and keywords come from the code at each build.
- CI runs the end-to-end tests for each pull request. They run the `octane` program
  against the pinned CitrineOS. The old tests never ran in CI, and one of them no
  longer worked.
- `junit.xml`, JUnit XML for GitLab, Jenkins, Azure DevOps and GitHub Actions (ADR
  0043). Every run writes it. A setup error is an `error`, not a `failure`.
- `octane run --report-format` selects the reports to write. The action has the
  input `report-formats`.
- The report formats `html`, `markdown` and `csv` (ADR 0043). `report.html` is one page
  with a filter and the OCPP messages of each story. `report.md` lists the stories
  that did not pass, and the action adds it to the summary of the job. `report.csv`
  has one row for each story.
- A failed step names the requirement that it enforces, such as `M01.FR.07` or
  `OCPP 1.6 section 4.2` (ADR 0042). A story writes it in square brackets at the
  end of the step, and a keyword can have a default. OCTANE refuses a requirement
  that the OCPP versions of the story do not have. Every check of the CSMS in
  the shipped stories names one. The findings in `octane.json`,
  and the findings and `step-finished` events of `--progress json`, have the new
  optional field `requirements`.
- `octane trend` shows how the results of a CSMS change (ADR 0039): one bar for
  each run, with the stories that passed, failed, were skipped on purpose, cannot
  run and did not run yet, and the score. The key `t` of `octane tui` shows the
  same chart. `octane.json` has the new optional field `connection`, the name of
  the connection profile.
- The story `chargingstation_clientcertificate_invalid`: with security profile 3
  the CSMS refuses an expired certificate, and one with the commonName of another
  station (TC_A_08, ADR 0041). `octane run` and `octane tui` take these
  certificates with `--station-expired-cert-file` and
  `--station-other-cert-file`. The action has the inputs with the same names.
- The step `the CSMS has asked the OCSP responder of ... about ...` and the
  payload values `"<exi-message>"`, `"<ocsp-response:name>"`,
  `"<iso15118-2-installation-request>"`, `"<iso15118-2-update-request>"` and
  `"<iso15118-20-installation-request>"` for OCPP 2.0.1 and 2.1 (ADR 0040).
- `octane run` and `octane tui` take `--csms-tls-ecdsa-endpoint` and
  `--csms-client-certificate-ecdsa-endpoint` (ADR 0037): the addresses where a
  CSMS presents its ECDSA certificate, when it has one address for each of its
  two certificates. The TLS steps then check both addresses. The action has the
  inputs, and a connection profile has the fields, with the same names.
- The key `x` of `octane tui` skips the selected or the marked stories, with a
  reason, or executes them again (ADR 0038). It no longer opens the menu, which
  `?` still does.
- `octane skip add`, `remove` and `list` record which stories not to run, with a
  reason, a name and a date (ADR 0038). Each CSMS has its own file, beside its
  connection profile. A skipped story counts as failed, in the exit code and in
  the score. `octane.json` has `"failure": "skip"` and the decision in `skip`.
  `octane run --ignore-skips` runs these stories too. The action has the inputs
  `skips` and `ignore-skips`.
- `octane adapter check <address>` tests whether a control adapter keeps the
  control contract (ADR 0035). With `--csms-endpoint` it also checks that a
  command arrives at a station.
- `octane score` rates a CSMS from its run reports (ADR 0034): a score from 0 to
  1000 and a grade for each OCPP version, the areas of the specification behind
  it, and the range when the weights change. `--out-of-scope` leaves out an area
  that the CSMS does not offer, `--certificates` shows how close it is to a
  certificate, and `--against` compares it with another CSMS. The package
  `pkg/score` holds the formula.
- The key `S` of `octane tui` shows the score of the CSMS from the open report
  (ADR 0034).
- GitHub Action input `score` and output `score-path` (ADR 0034): rate the CSMS
  after the run, print the score in the log and the job summary, and write it
  to `score.json` in the report directory.
- `octane run --connection <name>` and `octane tui --connection <name>` read the
  addresses of a CSMS and of its control adapter from a YAML file, in place of
  up to seven flags (ADR 0035). The file names the environment variables of the
  secrets, and never holds one. The action has the input `connection`.
- [docs/control-contract/openapi.yaml](docs/control-contract/openapi.yaml)
  describes the control contract in OpenAPI 3.1, for the author of a control
  adapter in any language (ADR 0035).
- The step `station ... is ready to answer <action> <payload>` for OCPP 2.0.1 and
  2.1: the station answers a request that no step expects. A CSMS may ask for
  information at any moment, so the display message stories,
  `chargingstation_boot_triggered`, `evneeds_schedule_accepted`,
  `evneeds_renegotiated_ev` and `chargingstation_changeavailability_scheduled`
  no longer fail because of it.
- A station answers each command that no step expects, in every OCPP version (ADR
  0036). A CSMS may send a command at any moment, for example to read the
  configuration after a boot, and stories that waited for another one failed. The
  answer refuses the command or has nothing to tell. When the expected command
  does not come, the error names the ones that came. `basereport_configuration_accepted` allows a `GetBaseReport` for another
  report too.
- The first event of a station that starts has the `eventId` 0. It had the same
  id as the first event of the story that follows, and an id must identify one
  event.
- The story `chargingstation_tls_version_refused` tests that the CSMS refuses old
  TLS versions. It was a step of `chargingstation_tls_accepted`, which failed as
  a whole when a cipher suite was missing.
- `octane.json` says why a story failed (ADR 0034): the new field `failure` is
  `wire` when the CSMS broke the specification, and `setup` when the test setup
  is wrong. The field `specRef` holds the `Spec-Ref` of the story. A skipped or
  cached story now has its `ocppVersion` too. `--progress json` has `failure`.
- Smart charging stories for OCPP 2.0.1: the 25 stories that OCPP 2.0.1 and
  OCPP 2.1 share are now in `scenarios/v201` and run in both versions. They set,
  replace, clear and report charging profiles, ask for a composite schedule, and
  tell the CSMS about an external charging limit. The id of their OCPP 2.1 run
  now ends in `@2.1` (ADR 0030).
- Filters for `octane run` (ADR 0033): `--story`, `--tag`, `--spec` and
  `--match` select stories, and `--failed-from` the ones that failed in an
  earlier report. The action has the same inputs. A filter that selects no story
  ends with exit code 64.
- `octane run --progress text` prints a line when a story ends, and `json` an
  event for each story, step and OCPP message (ADR 0033). The action has the
  input `progress`. The runner gives the same events to `Config.Observe`.
- `Ctrl-C` stops `octane run` in order: the story that runs does its Teardown,
  and the report is written. The exit code is 2.
- `octane tui` opens a full screen to filter, mark, run and watch stories, with
  their steps and OCPP messages (ADR 0033). It opens earlier reports too, and
  copies the `octane run` command that does the same.
- `octane list` prints the stories that these filters select, as a table or as
  JSON, and with `--tags` the tags. It runs nothing.
- `--ocpp-version all` selects the stories of every version, also when
  `octane.yml` names one.
- `octane compare` takes a directory with the reports of more runs, and uses the
  last one. So the input `compare-to` of the action works with `report-dir`.
- Help and errors of the commands have colours on a terminal.
- A story can test the CSMS while a fleet of up to 100 virtual stations charges
  (ADR 0032): the step `a fleet of ... stations charges at the CSMS`, the flags
  `--fleet-endpoint` and `--fleet-csms-endpoint` of `octane run`, and the same
  inputs of the action. The program `vevse` of virtual-evse runs the stations.
  Without the flags nothing changes. The example is
  `examples/stories/transaction_with_fleet.story`.
- OCPP 2.1 (ADR 0030): the packages `pkg/keywords/ocpp21`, with the messages of
  the version, and `pkg/keywords/ocpp2`, with the steps that it shares with OCPP
  2.0.1. The version is `2.1` in `--ocpp-version` and in the control contract.
- A story can declare more than one OCPP version. It runs once in each, and the
  id in the report of each later version ends in the version, such as
  `chargingstation_boot_accepted@2.1` (ADR 0030).
- 196 stories of OCPP 2.0.1 run in OCPP 2.1 too. `scenarios/v21` has 108 stories
  that only OCPP 2.1 has: transaction limits, payment, tariffs, event streams,
  battery swap, smart charging, ISO 15118, bidirectional power transfer and
  distributed energy resources.
- Control contract (ADR 0031): limit the transaction of a station, turn charging
  profiles on or off, pay at a payment terminal, scan a QR code, and the member
  `account` of an id token. An adapter that cannot do one answers `501`.
- Steps for OCPP 2.x (ADR 0031): the CSMS sends nothing for a time, a station
  answers with a CALLERROR, a station uploads a file, a driver opens a page.
- `octane run --values-file` gives a run values, such as the hash data of a
  contract certificate, for the step `the run has the value ...` (ADR 0031). The
  action has the input `values-file`.
- An expected list of OCPP 2.x whose last element is `"<none>"` has no other
  elements (ADR 0031).
- Stories for OCPP 2.0.1 that monitor a station (variable monitors, monitoring
  reports, events), show messages and costs on its display, connect with
  security profile 3 and renew the certificate of a station.
- The values `"<certificate-signing-request>"` and `"<signed-certificate>"` in
  an OCPP 2.0.1 payload (ADR 0029).
- Keyword `station ... tries to connect to the CSMS with security profile
  ... and an unknown certificate`, for a certificate that no CA of the CSMS
  signed (ADR 0028).
- The local list stories of OCPP 2.0.1 use rising versions, and provision the id
  tokens that they send.
- The step `the CSMS refuses the connection` passes when the CSMS closes the
  connection of a station without a valid certificate (ADR 0028).
- Stories for OCPP 2.0.1 that control a station (remote start and stop, unlock,
  trigger, availability), maintain it (firmware, logs, certificates, customer
  information), and use the Local Authorization List and reservations.
- The value `"<certificate>"` in an OCPP 2.0.1 payload: the test root
  certificate that OCTANE holds (ADR 0029).
- Stories for OCPP 2.0.1 that configure a station (variables, reports, reset,
  network profile, password and security profile upgrade), authorize a driver
  and charge (transactions, transaction status, meter values).
- Steps that provision an OCPP 2.0.1 id token with its type and its group. The
  control contract has the optional fields `type` and `groupId` (ADR 0021,
  ADR 0029).
- The value `"<new-password>"` in an OCPP 2.0.1 payload, and the step
  `station ... stores the new password` (ADR 0029).
- Stories for OCPP 2.0.1 (ADR 0029): the package `pkg/keywords/ocpp201` with
  steps that write the payload of any OCPP 2.0.1 message in JSON, and eight
  stories in `scenarios/v201` for the connection, the boot sequence and the
  security profiles 1 and 2. A story declares its version with the tag
  `ocpp2.0.1`. The steps that connect, refuse a connection and register a
  station work for both versions.
- Keyword `station ... tries to connect to the CSMS with security profile
  ... and a wrong username`.
- `api.OCPP201`, `api.ParseOCPPVersion` and `OCPPVersion.Subprotocol`.
- A line that continues a step may hold a colon, such as a payload in JSON.
- Two stories for the renewal of a station certificate (OCPP 1.6 Security
  Whitepaper, use case A02): `certificate_renew_accepted` and
  `certificate_renew_rejected`, with keywords for ExtendedTriggerMessage,
  SignCertificate and CertificateSigned. A station can connect with the
  renewed certificate (ADR 0028, section 4).
- Stations connect with OCPP 1.6 security profile 3, TLS with a client
  certificate (ADR 0028): the `octane run` flags `--station-cert-file`,
  `--station-key-file` and `--csms-client-certificate-endpoint`, the GitHub
  Action inputs of the same names, and the optional fields `serialNumber`
  and `organizationName` in the control contract. New story
  `station_clientcertificate_accepted`.
- Keyword `station ... tries to connect to the CSMS with security profile
  ... and no certificate`. The keywords for cipher suites and old TLS
  versions can name the security profile.
- Five OCPP 1.6 Smart Charging stories (sections 5.5, 5.7, 5.11 and 5.16):
  `chargingprofile_txdefault_accepted`, `chargingprofile_tx_accepted`,
  `chargingprofile_clear_accepted`, `chargingprofile_composite_accepted` and
  `transaction_remotestart_chargingprofile_accepted`.
- Keywords for SetChargingProfile, ClearChargingProfile and
  GetCompositeSchedule, and for a RemoteStartTransaction with a charging
  profile.
- Stations connect with OCPP 1.6 security profiles 1 and 2 (ADR 0027).
  New lifecycle keywords: `station ... connects to the CSMS with security
  profile ...`; `station ... tries to connect to the CSMS with security
  profile ...`, also `and no password` and `and a wrong password`; `the
  CSMS refuses the connection`; `the CSMS presents a valid server
  certificate`; `the CSMS supports cipher suite ...`; and `the CSMS
  refuses TLS versions older than 1.2`.
- Keyword `the operator has registered station ... with security profile
  ...`. The control contract gets the optional field `securityProfile`.
- `octane run` flags `--csms-basic-auth-endpoint`, `--csms-tls-endpoint`
  and `--csms-ca-file`, the GitHub Action inputs of the same names, and
  the environment variable `OCTANE_STATION_PASSWORD`. Reports and the
  cache never hold the password.
- Eleven stories for the OCPP 1.6 Security Whitepaper:
  `station_basicauth_accepted`, `station_tls_accepted`,
  `station_password_update_accepted`,
  `station_securityprofile_upgrade_accepted`,
  `certificate_install_manufacturer_accepted`,
  `certificate_install_centralsystem_accepted`,
  `certificate_install_rejected`, `certificate_delete_accepted`,
  `log_security_upload_accepted`, `firmware_signed_update_accepted` and
  `firmware_signed_update_signature_invalid`.
- Keywords for InstallCertificate, GetInstalledCertificateIds,
  DeleteCertificate, GetLog, LogStatusNotification, SignedUpdateFirmware,
  SignedFirmwareStatusNotification, SecurityEventNotification and the
  change of a station password.
- Parameters `log_location`, `firmware_location` and `firmware_signature`
  in `octane.yml`.
- `transport.DialOptions.BasicAuth`, `transport.UpgradeRefusedError` and
  `transport.ProbeTLS`.
- Eight OCPP 1.6 stories: `diagnostics_upload_accepted`,
  `diagnostics_upload_failed` (sections 5.9 and 4.4),
  `trigger_message_accepted`, `trigger_message_rejected` (section 5.17),
  `configuration_change_rejected`, `configuration_change_notsupported`
  (section 5.3), `connector_unlock_unknown` (section 7.46) and
  `transaction_remotestop_rejected` (section 5.12).
- Keywords for GetDiagnostics, DiagnosticsStatusNotification,
  FirmwareStatusNotification and TriggerMessage: the request of the CSMS
  or the station, and its answer.
- Parameters `diagnostics_location`, `unknown_key`, `unknown_connectorId`
  and `unknown_transactionId` in `octane.yml`.
- Six OCPP 1.6 local list stories (sections 5.10 and 5.15):
  `locallist_version_empty`, `locallist_version_notsupported`,
  `locallist_full_accepted`, `locallist_full_failed`,
  `locallist_full_notsupported` and `locallist_differential_accepted`.
- Keywords for local lists: `the operator asks the CSMS to send
  SendLocalList to station ... with listVersion ... and updateType ... for
  idTag ...`; `the CSMS sends SendLocalList with updateType ...` and `the
  CSMS sends GetLocalListVersion`, both `to station ... within ...`; `the
  local list update of station ... has idTag ... with status ...`, also
  with `has only`; `the listVersion of the local list update of station
  ... is higher than before`; and the station's answers to both requests.
- Eight OCPP 1.6 reservation stories (sections 5.13 and 5.1):
  `connector_reservation_rejected`, `connector_reservation_occupied`,
  `connector_reservation_unavailable`, `connector_reservation_expired`,
  `connector_cancelreservation_rejected`, `station_reservation_accepted`
  (connectorId 0), `transaction_reservation_accepted` and
  `transaction_reservation_parentidtag_accepted`.
- Keywords for reservations: `the operator asks the CSMS to reserve
  connector ... of station ... for idTag ... with reservationId ... for
  ...` and `the CSMS sends ReserveNow with connectorId ... and idTag ...`,
  both optionally with `and parentIdTag ...`; `the reservation of station
  ... expires within ...`, which waits until the expiryDate of the
  request; `the operator asks the CSMS to send CancelReservation for the
  reservation to station ...`; `the CSMS sends CancelReservation for the
  reservation to station ... within ...`; and `station ... starts a
  transaction on connector ... with idTag ... and meterStart ... for the
  reservation`, which sends the reservationId (section 4.8).
- Parameters `reservationId`, `parent_idTag` and `member_idTag` in
  `octane.yml`.
- `api.ErrNotSupported`: a step whose error wraps it cannot run against
  the CSMS under test. `control.Error` matches it when the adapter
  answers `501 not_supported` (ADR 0026).
- `configuration_getkey_accepted`: the CSMS asks for one configuration key
  by name, SupportedFeatureProfiles, and the station answers with it
  (OCPP 1.6 sections 5.8, 6.23, 9.1.29).
- OCPP 1.6 keywords for the running transaction and for
  GetConfiguration keys: `the operator asks the CSMS to send
  RemoteStopTransaction for the running transaction to station ...`,
  `the CSMS sends RemoteStopTransaction for the running transaction to
  station ... within ...`, `the CSMS sends GetConfiguration with no key
  to station ... within ...`, `the CSMS sends GetConfiguration with key
  ... to station ... within ...` and `station ... responds to
  GetConfiguration with key ... and value ...`.
- Keyword `station ... sends StatusNotification for connector ... with
  status ... and errorCode ...`, for a status that reports a
  ChargePointErrorCode (OCPP 1.6 section 7.6).
- Keywords `station ... sends DataTransfer with vendorId ...` and `the
  CSMS responds to DataTransfer with status ... within ...` (sections 4.3
  and 6.15).
- Stories `connector_lock_faulted` and `datatransfer_vendor_unknown`.
- `api.Station.SendText` and `api.Station.ExpectText` (also on
  `transport.Station` and `mock.Station`): send and read one OCPP-J
  message as JSON text, unchanged (ADR 0025).
- Keywords for the subprotocol negotiation of OCPP-J 1.6 sections 3.1.2
  and 3.2: `station ... offers subprotocols ... to the CSMS`, `the CSMS
  accepts none of the offered subprotocols` and `the CSMS selects
  subprotocol ...`. A CSMS that supports none of the offered
  subprotocols passes only when it completes the handshake without the
  header, as section 3.2 says.
- Story `station_subprotocol_negotiated`.
- Story `station_heartbeat_after_idle`: the CSMS answers a Heartbeat sent
  after 60 quiet seconds on the same socket. It maps to no test case; a rig
  can restart parts of the CSMS during the quiet minute.
- `transport.Handle.Subprotocol` returns the subprotocol the CSMS
  selected.
- OCPP 1.6 stories for a remote start that becomes a transaction:
  `transaction_remotestart_pluginfirst_accepted` (cable plugged in first),
  `transaction_remotestart_remotefirst_accepted` (remote start first) and
  `transaction_remotestart_connection_timeout_available` (no cable before
  ConnectionTimeOut). Each checks the whole message sequence: remote
  start, Authorize, StatusNotification and, when it starts,
  StartTransaction.
- Ten OCPP 1.6 stories: `authorize_idtag_invalid`,
  `authorize_idtag_expired`, `authorize_idtag_blocked`,
  `transaction_cachedidtag_accepted`, `transaction_remotestart_rejected`,
  `connector_unlock_notsupported`, `transaction_powerloss_stopped`,
  `transaction_offlinestart_accepted`,
  `transaction_offlinestart_deauthorized` and
  `transaction_offline_accepted`. Each one connects and boots its own
  station, so it needs no other story first, and stops each transaction
  it starts.
- Story parameters `unknown_idTag`, `expired_idTag` and `blocked_idTag` in
  the shipped `octane.yml`.
- `pkg/control`: the HTTP client for the control contract of ADR 0021.
- `octane run --control-endpoint` and the Action input `control-endpoint`
  point OCTANE at a control adapter. `OCTANE_CONTROL_TOKEN` holds its
  bearer token.
- Keywords for operator steps: `the operator has registered station ...`,
  `the operator has set the BootNotification answer for station ...`, and
  `the operator asks the CSMS to send ... to station ...`, optionally
  `with fields name=value,...`.
  With a control endpoint they call the adapter; without one they log the
  step for a person.
- `api.State.Control` and `api.Controller`; `mock.Controller` and
  `mock.State.SetControl` for keyword tests.
- The 12 CSMS-initiated OCPP 1.6 stories start with the operator step
  `the operator asks the CSMS to send ...`. With `--control-endpoint`
  they run unattended; without it the step is logged and the story
  waits for the CALL as before.
- `octane compare <base-report> <other-report>` checks that two runs
  behave the same on the wire: same stories, same status, same message
  sequence, and equal payloads once free values (timestamps, `interval`,
  CALLERROR descriptions) are removed. Message ids and transaction ids are
  compared by their order of first use in the trace.
  `--ignore-field` names more free fields. Exit code 1 when the reports
  differ (ADR 0022).
- Library package `pkg/report/compare` with `Compare`, `Options` and
  `Difference`.
- GitHub Action input `compare-to` and output `compare-exit-code`: compare
  the new report with a baseline report after the run.

### Changed

- Every report format is written from one model (ADR 0043):
  - `octane.json` has new fields: `suite`, `target`, `shard`, `ocppVersions`,
    `durationMs` and `scores`; `errors`, `cacheMisses` and `passRate` in the summary;
    `name`, `category` and `tags` in a story. `schemaVersion` stays 1.
  - `output.xml` has the name, the `Spec-Ref`, the tags and the cause of a skip for
    each story, and the facts about the run. The scope of a story that runs once in
    each run is now `run`, not the run id.
  - Findings no longer show credentials of an address, of an `Authorization` header
    or of a quoted payload. Traces no longer show the value of `AuthorizationKey`
    and `BasicAuthPassword`, the key of a VPN, or the user and the password of an
    address.
  - Go API: `report.JSONOptions`, `report.RobotXMLOptions`, `reportjson.WriteJSON`
    and `robotxml.WriteRobotXML` are gone. Use `model.FromRunner` and
    `report.WriteFiles`.
- The certificate stories of OCPP 2.1 ask for proof (ADR 0040). A CSMS that
  passed them without it now fails:
  - `contract_hashdata_accepted` and `contract_certificate_accepted` check that
    the CSMS asked the OCSP responder about each certificate (C07.FR.05). They
    need the value `ocsp-requests-location`.
  - `certificatestatus_subca_accepted` checks that `ocspResult` is an OCSP
    response about the certificate (M06.FR.08 and M06.FR.09).
  - `evcertificate_install_accepted`, `evcertificate_install_multiple` and
    `evcertificate_update_accepted` send recorded EXI messages of an EV, and
    check that `exiResponse` is one too.
- `payment_vatnumber_validated` takes the valid VAT number from the value
  `vat-number`, because a CSMS can ask the tax office about it.
- `api.Controller.ProvisionIDToken` takes an `api.IDToken` with the status, the
  type and the group instead of the status alone.
- `--ocpp-version` keeps the stories of that version and those that declare
  none. A version that OCTANE does not have ends the run with an error.
  Before, a run with no story of the version ran all of them.
- `station_connection_established` and `station_subprotocol_negotiated`
  register station CP01 first, without a security profile. A CSMS may
  refuse an unknown station.
- `ocpp16j` moves from v1.1.0 to the commit aa6f7dc, which reads and
  writes the messages of the Security Whitepaper.
- `api.Controller.RegisterStation` takes an `api.StationRegistration` in
  place of the OCPP version, and `api.State` has a `Security` method
  (ADR 0027).
- `connector_reservation_faulted` and `connector_cancelreservation_accepted`
  start with the operator step for ReserveNow, so they run unattended with
  `--control-endpoint`. They take the parameter `valid_idTag` in place of
  `idTag`. The cancel story now makes the reservation it cancels, reports
  the connector as Reserved and then as Available, and no longer depends on
  `connector_reservation_faulted`.
- The resolve test also checks every step of `examples/stories`.

- An operator step that the control adapter answers with
  `501 not_supported` ends the story as `skipped` with the finding
  "cannot run against this CSMS", not `failed`. Its later steps do not
  run; its teardown does. Its dependents are skipped. A skipped story
  does not change the exit code (ADR 0026, amends ADR 0021).
- `configuration_get_accepted` checks that GetConfiguration.req carries
  no key: the CSMS asks for every key.
- `transaction_remotestop_accepted` uses the transactionId the CSMS
  assigned, in the operator step and in the check of the CALL, and
  follows the stop to its end: StopTransaction with reason Remote, then
  StatusNotification Finishing and Available (OCPP 1.6 sections 5.12,
  4.10, 4.9). It no longer needs the `transactionId` parameter.
- The OCPP 1.6 keywords for BootNotification, Heartbeat and Authorize
  build their messages with `ocpp16messages` and `ocpp16j` and read the
  CSMS answer with `ocpp16j.Parse` and `DecodePayload` (ADR 0020,
  ADR 0025). An answer that breaks the message schema, answers another
  message id, or is a CALLERROR now fails the step, and the message
  names the field or the error code. An `idTag` longer than 20
  characters fails the step before anything is sent.
- The CSMS-initiated OCPP 1.6 keywords (CancelReservation,
  ChangeAvailability, ChangeConfiguration, ClearCache, GetConfiguration,
  RemoteStartTransaction, RemoteStopTransaction, ReserveNow, Reset,
  UnlockConnector) read the CSMS CALL with `ocpp16j.Parse` and
  `DecodePayload` and answer with `ocpp16messages` constructors. A
  request that breaks the schema fails the step; a status that is not a
  value of its enumeration fails before anything is sent. idTag and
  configuration keys are compared without regard to case (CiString,
  OCPP 1.6 section 2.2). A RemoteStartTransaction.req without
  connectorId fails a step that names a connector.
- A CSMS CALL that arrives while a keyword waits for the answer to the
  station's CALL no longer fails the step: it is kept for the next CSMS
  step (OCPP-J 1.6 section 4.1.1). The old frame helpers of
  `pkg/keywords/ocpp16` are gone; no 1.6 keyword uses `map[string]any`
  payloads or `pkg/wire` any more.
- The OCPP 1.6 keywords for StatusNotification, MeterValues,
  StartTransaction and StopTransaction work the same way. Their
  timestamps come from the injected clock in UTC. A status that is not a
  ChargePointStatus or a reason that is not a Reason fails the step
  before anything is sent.
- `ocpp16messages` and `ocpp16types` are direct dependencies in
  `go.mod`, as ADR 0020 requires.
- `station_reset_hard_accepted` and `station_reset_soft_accepted` follow
  the station after an accepted Reset: the connection closes and opens
  again, then BootNotification and StatusNotification Available for
  connector 0 and the connector (OCPP 1.6 sections 5.14, 4.2, 4.9).
- Adopt the testing policy in [docs/testing.md](docs/testing.md): each test
  file has one level (unit, functional, integration or end-to-end) set by
  its name and build constraint. The tests of `test/integration` now sit
  beside the code they test. The `reference` suite is the end-to-end level:
  `test/e2e/*_e2e_test.go` with `//go:build e2e`, run by `make test-e2e`.
  The two transport tests that use a local server are functional tests in
  `pkg/transport`. The rebot test is the integration level and fails,
  instead of skipping, when `TESTDB_REQUIRE_DOCKER=1` and Docker is
  missing. CI runs every level once under `-race`, holds each package to
  70% coverage (`cmd/*` to 50%), checks the level of each test file and
  runs the bats tests of the shell scripts. New `make` targets: `check`,
  `test-unit`, `test-functional`, `test-integration`, `test-race`,
  `test-coverage`, `test-coverage-html`, `test-example`, `test-fuzz`,
  `test-bench`, `test-e2e`, `test-scripts` and `lint-levels`.
  `make test-reference`, `make fuzz` and the `reference` build tag are
  gone.
  ([#22](https://github.com/evcorehq/octane/pull/22))

- The project moved to the `evcorehq` GitHub organization. The Go module
  path is now `github.com/evcorehq/octane`, the container image is
  `ghcr.io/evcorehq/octane`, the Homebrew tap is `evcorehq/homebrew-octane`,
  and the GitHub Action is `evcorehq/octane/action@v0`. Update your
  imports, `go install` commands, image references and `uses:` lines.
  The first image under the new name comes with the next release.
- ADR 0020 names the shared OCPP 1.6 modules by their `evcorehq` paths.
- License: OCTANE moves from Apache-2.0 to MIT, with a Contributor
  License Agreement (`CLA.md`). The copyright holder is Alexis Sánchez.
  ADR 0023 supersedes ADR 0001. Release packages, the container image
  label and the website carry the new license.
- Every source file (Go, shell, TypeScript, CSS, Dockerfiles) now starts
  with `SPDX-License-Identifier: MIT`, as in virtual-evse (ADR 0023).
- `api.State` gains the method `Control() api.Controller`. An outside
  implementation of `api.State` must add it; returning nil keeps the
  old behaviour.
- Reference CSMS: the pin moves from CitrineOS v1.9.0 (`5925f33`) to
  v2.1.0 (`4fd7599`, released 2026-10-21), the latest release.
  `test/reference/docker-compose.yaml` uses the
  `ghcr.io/citrineos/citrineos-server:v2.1.0` image and the
  `CITRINEOS_*` settings that v2.0.0 introduced. MinIO is no longer
  needed: v2.x reads its files from the image.
- `the operator has provisioned id token ... with status ...` provisions
  the token through the control contract when `--control-endpoint` is
  set.
- ADR 0021 amends constitution principle XI. OCTANE may call an
  optional HTTP control contract for operator steps: register a
  station, set the BootNotification answer, provision an id token, and
  ask the CSMS to send a command. The verdict stays wire-only, and
  without a control endpoint OCTANE behaves as before.

### Fixed

- The `.deb` and `.rpm` packages have the license, the README and the changelog in
  `/usr/share/doc/octane`.
- A CSMS that sends a message that is no OCPP-J message now fails the story: a
  binary WebSocket message, or a text that is not one JSON array. OCTANE ignored
  such a message before, so a story passed when the right answer came after it.
- Reports show no password in these two cases: a frame that also has a number
  such as `1e400`, and an `AuthorizationKey` whose value has an escaped quote.
- Reports keep each digit of a number in a frame: `12345678901234567890` became
  `12345678901234567000`, and `1.50` became `1.5`.
- One frame that is not JSON no longer stops `octane.json`. The report has it as
  a string.
- A certificate from the CSMS fails the step when a damaged PEM block comes before a
  good one. OCTANE skipped the damaged block.
- A line of a story that only starts with a section keyword is an error, such as
  `Setups` or `Scenario without a colon`. OCTANE dropped the rest of the line.
- A payload in a story, and a value of `--values-file`, with text after the JSON
  is an error, also when that text starts with `}` or `]`.
- A `{name:float}` argument refuses `NaN` and `Inf`.
- `octane compare` refuses a report with two results of one story. It compared only the
  last one.
- `wire.ParseError` accepts an empty `errorDescription`, as OCPP-J allows.
- The pages of the website match the code: the reports, the commands and options,
  the inputs of the action, and the `Parallel` block, whose steps run one after the
  other.
- The website, the man pages and the packages point to
  <https://evcorehq.github.io/octane/>, where the website is. They named
  `octane.dev`, which does not serve it, so search engines were sent there.
- The website no longer says that OCTANE has 21 stories, OCPP 1.6 only and no
  published packages. It says which features the latest release does not have.
- `the CSMS refuses the connection` passes when the CSMS closes the connection of
  an invalid certificate in the middle of its HTTP answer. A00.FR.407 only wants
  the connection to end.
- The OCPP 2.1 stories in which the CSMS limits a transaction first read
  `TxCtrlr.SupportedLimits` of the station. A CSMS must not send a limit that
  the station did not report there (E16.FR.12), so before, these stories failed a
  CSMS that follows the specification.
- The story `dercontrol_set_reported` sends `EnterService` as a default control.
  It exists only as one (OCPP 2.1, R04.FR.14), so before, the story failed a CSMS
  that follows the specification.
- The new password in the stories about a password change has only printable
  characters, so a CSMS that stores passwords as text can take it (ADR 0027).
- A connection of a station has its own HTTP transport. Before, `ws://`
  connections shared one with the rest of the program, and a dial failed now and
  then with "CloseIdleConnections called".
- The client of the control contract has its own HTTP transport too. Before, an
  operator step could fail in the same way.
- `octane run` and `octane list` fail when two story files declare the same id,
  and name both files. Before, a run held only one of the two and said nothing.
- The OCPP 2.0.1 story for a transaction profile is now
  `chargingprofile_transaction_accepted`. Its earlier id,
  `chargingprofile_tx_accepted`, is also the id of an OCPP 1.6 story.
- A failed story runs again in the next run. Before, the cache reported it as
  passed, and `octane run` exited with 0. Runs with `--no-cache` were right.
- The cache key covers the CSMS addresses, the text of the story and of its
  prerequisites, the parameters, the values and the version of OCTANE, as ADR
  0016 says. Before, a pass against one CSMS also counted for another one, and
  a changed story kept its old result.
- The contract ids (eMAID) in the stories of OCPP 2.1 have the right check digit,
  so a CSMS that checks it accepts them.
- Fifteen stories now register station `CP01` before it connects, with the
  keyword `the operator has registered station ...`. They failed against a
  CSMS that refuses unknown stations, and after a story that left the
  station with another security profile.
- The local list stories use different, rising values of `listVersion`,
  because a CSMS may refuse a version that is not higher than the last one
  it sent. `locallist_differential_accepted` provisions its two idTags.
- Traces hide the value of the configuration key `AuthorizationKey`, also
  when a person chose it.
- The id of a CALL that OCTANE sends has at most 36 characters, also for an
  action with a long name (OCPP-J 1.6 section 4.1.4).
- Story results carry the wire trace: the runner records every frame a
  story sends or reads on its stations, in order. Before, `Trace` was
  always empty, so reports had `tracePresent: false` and `octane
  compare` checked only story status. `--no-trace-on-pass` still leaves
  the trace out of a passed story.

- OCPP 1.6 stories that start a transaction now end it in Teardown with
  StopTransaction: `transaction_pluginfirst_accepted`,
  `transaction_identificationfirst_accepted`, `meter_values_periodic_accepted`
  and `transaction_remotestop_accepted`. Before, the open transaction made
  the CSMS answer the next StartTransaction for the same idTag with
  `ConcurrentTx`, so stories failed by run order.
- `transaction_stop_accepted` no longer needs the `transactionId`
  parameter: it stops the transaction the CSMS assigned.
- `octane.yml` holds every parameter the OCPP 1.6 stories declare:
  `idTag`, `meterValue`, `key` and `value` are new. `key` and `value` set
  `MeterValueSampleInterval` to 60, a read-write Core key (OCPP 1.6
  section 9.1).

- `{name:any}` takes a JSON array or object with spaces, up to its
  closing bracket, and `send raw frame` sends such JSON text unchanged.
  Before, `examples/stories/primitives_only.story` matched no keyword.
- Braces around anything but an identifier, such as a JSON object in a
  step, are no longer read as a story parameter.
- An inbound frame over `MaxFrameBytes` makes `Expect` return
  `*FrameTooLargeError`. Before, it returned `*StationClosedError`,
  because the library's error wraps `websocket.ErrMessageTooBig` and has
  no close status.
- The exit-code docs list `2` for I/O and internal errors, as the code
  does. They listed `74` and `125`, which no command returns.
- The header of `connector_cancelreservation_accepted` no longer says
  that "Accepted" needs no active reservation. OCPP 1.6 section 5.1
  returns "Accepted" only for a matching reservation; the header now
  says the station's answer states that it holds one.

- `output.xml` is valid against version 5 of the Robot Framework output
  schema, so `rebot` 7 reads the report of a run with a failed story
  (ADR 0024). Before, `rebot` refused it: "Incompatible child element 'msg'
  for 'status'". The format changes: the findings of a story are the text
  of the test's `<status>` and `<msg>` elements in a `<kw name="findings">`;
  `<status>` has `start` and `elapsed` instead of `starttime` and
  `endtime`; times are ISO 8601 in UTC; each `<msg>` has `time` and `level`;
  `<robot>` has `schemaversion="5"` and `rpa="false"`; `<statistics>` holds
  the story counts; `<suite>` has no `source` attribute
  ([#22](https://github.com/evcorehq/octane/pull/22)).
- OCPP 1.6 section numbers in the stories, keyword comments and docs now
  match the specification. For example, GetConfiguration is section 5.8,
  not 5.7. Operations cite chapters 4 and 5, not the message tables of
  chapter 6.
- `make test-reference` passes against CitrineOS v2.1.0. The primitives
  smoke test and `examples/stories/primitives_only.story` sent an OCPP
  2.0.1 BootNotification payload on `ocpp1.6`; they now send the OCPP 1.6
  fields `chargePointVendor` and `chargePointModel`. The handshake test
  uses station `CP002`, so it no longer competes with the smoke test for
  `CP001`. The subprotocol mismatch test expects the empty subprotocol: a
  WebSocket server cannot select one the client did not offer.
- Reference rig: host port 9210 now maps to CitrineOS's OCPP-J
  WebSocket (container port 8081, security profile 0). It mapped to
  port 8080, the REST API, which does not accept OCPP-J connections.
- Keyword `the response includes a heartbeatInterval between {min:int}
  and {max:int}` reads the BootNotification.conf field `interval`, the
  name OCPP 1.6 section 6.4 uses. It read `heartbeatInterval`, the
  OCPP 2.x name, so it failed against every OCPP 1.6 CSMS. It also
  rejects an interval that is not an integer.
- Runner: close every station connection a story left open when the
  story ends, after Teardown. Before, the connection stayed open, and
  CitrineOS refused the next story's connection for the same station
  with HTTP 401. After it closes a connection, the runner waits one
  second before the next story: CitrineOS v2.1.0 frees the station
  identity about 40 ms after the close handshake.
- No shipped OCPP 1.6 story could run: the keyword matcher kept the quotes
  around values (station `"CP01"` reached the keyword as `"CP01"` with
  quotes) and did not read durations in words (`within 30 seconds` matched
  no keyword). Quoted values now reach keywords without their quotes, may
  hold spaces, and durations accept a number and a unit in words
  (millisecond, second, minute, hour). The Go form (`30s`) still works.
  A negative, infinite, NaN or overflowing duration is a coercion error
  in both forms.
- A step that wraps onto a deeper-indented line is now one step. Before,
  the parser made each wrapped line a step of its own, so the 10 stories
  with wrapped steps failed with "no keyword matches".
- A test now resolves every step of every shipped OCPP 1.6 story, so a
  story that matches no keyword fails CI.

### Removed

- `make dev-setup` no longer sets `GOPRIVATE`, and the obsolete
  `make pin-ocpp16types` target is gone: the EVCore OCPP modules are
  public and pinned in `go.mod`.

## [0.1.1] - 2026-10-23

First release with published artefacts.

### Fixed

- Release workflow: install `syft`, which goreleaser needs to generate
  SBOMs. The `v0.1.0` release run failed at that step, so `v0.1.0` has a
  tag but no binaries, packages, or container image.
- `LICENSE` held a placeholder; it now holds the full Apache License 2.0
  text, which every release archive and package includes.

## [0.1.0] - 2026-10-21

Tagged; the release run failed before publishing (see 0.1.1).

### Added

- Runtime story parameters: values come from the `parameters` map in
  `octane.yml` and can be overridden with `octane run --param name=value`.
- OCPP 1.6 stories `transaction_identificationfirst_accepted` (now
  standalone), `transaction_identificationfirst_connection_timeout_available`
  and `transaction_evside_disconnect_true_true`.
- Unit tests for every OCPP 1.6 domain keyword function.
- Website deployment to GitHub Pages (`.github/workflows/docs.yml`).
- Lint checks `nolintlint` (every `//nolint` names a linter and gives a
  reason) and `exhaustive` (switches and map literals over enum types
  handle every value).

### Changed

- The Go module path, container image, Homebrew tap, and GitHub release use
  the `evcoredotco` organization (module `github.com/evcoredotco/octane`).
  The GitHub Action is `evcoredotco/octane/action@v0`.
- The release image is Alpine-based with `bash`, CA certificates, the
  `octane` binary on `PATH`, and the Action entrypoint, and sets no
  entrypoint of its own. It is tagged `vX.Y.Z`, `vX`, `vX.Y` and `latest`.
- Release signing uses cosign v3 Sigstore bundles
  (`checksums.txt.sigstore.json`).
- The release workflow runs only for full version tags and pins goreleaser
  v2.18.3. The Homebrew tap update is skipped when
  `HOMEBREW_TAP_GITHUB_TOKEN` is not set.
- `golangci.yml`: revive rules are listed explicitly instead of
  `enable-all-rules`; each metric has one linter (cyclop 10, gocognit 15,
  funlen 75 lines / 50 statements, nestif 5); findings print to the CI log
  and are no longer capped.
- golangci-lint (v2.15.0) and staticcheck (2026.2.2) are pinned in CI and
  in `make install-tools`.
- `make format` runs `golangci-lint fmt`, so it applies the same
  formatter settings as `make lint`.
- `AGENTS.md`, `CLAUDE.md`, `CONTRIBUTING.md` and `ARCHITECTURE.md`: the
  spec-driven workflow is retired. Architectural decisions are recorded
  as ADRs, and `ARCHITECTURE.md` section 2 is the reference for the
  project principles.

### Removed

- `specs/` and `.claude/` directories.
- `make spec-check` target, which called scripts that are not in the
  repository.
- The committed `octane` binary and `specs.pdf`, from all history.

### Fixed

- GitHub Action: it ran an image without its entrypoint script, could not
  take a CSMS endpoint, and did not pass `report-dir`. It now has a required
  `csms-endpoint` input, and `entrypoint.sh` is executable.
- `octane.yml.5` man page source failed to build with scdoc, which would have
  failed the release.
- `Test_octane_ManGolden` no longer fails when the month changes.
- Registry tests no longer run in parallel while resetting the shared
  registry, which made `Test_registry_Resolve_typeMismatchReturnedForBadIntToken`
  fail intermittently.
- Code changes for the lint findings that had kept CI red on `master`
  since 29 June.

### Added — Spec 007: Reports

- `pkg/report/json`: `WriteJSON` writes `octane.json` (schema_version: 1) to
  `<report-dir>/<run-id>/` at the end of every `octane run`. The file is
  byte-deterministic: stories are sorted by `(test_id, scope_key)` and
  findings by `(severity desc, message asc)` (spec 007).
- `pkg/report/robotxml`: `WriteRobotXML` writes a Robot Framework 7.x
  `output.xml` to the same per-run directory. Wire trace frames become
  `<kw name="trace.frame">` elements; story findings become `<msg>` children
  on each test's `<status>` node (ADR 0009, spec 007).
- `--report-dir` flag on `octane run` (default: `reports/`). Each run writes
  into `<report-dir>/<run-id>/` so successive runs never overwrite one another
  (spec 007).
- `--no-trace-on-pass` flag on `octane run`. When set, wire trace data is
  suppressed for stories that pass (`trace_present: false`, `trace` field
  omitted). Failing and skipped stories are unaffected (spec 007).
- `pkg/report/internal/redact`: deny-by-default redaction applied to
  connection profile auth blocks (every field replaced) and HTTP headers
  (`Authorization`, `Cookie`, `Set-Cookie`, `X-Api-Key`,
  `Proxy-Authorization`). Redacted values become the literal string
  `<redacted>` (spec 007).
- `docs/concepts/reports.md`: report format reference — JSON schema, field
  inventory, realistic example, Robot XML overview, `--no-trace-on-pass`
  behaviour, and redaction rules (T-007-51).
- `docs/integrations/robot-framework.md`: `rebot` quickstart (Docker and
  pip), multi-shard merge with `rebot --merge`, and OCTANE-to-RF status
  mapping table (T-007-52).

### Added — Spec 006: CLI and Action Surface

- `cmd/octane/`: complete `octane` CLI built on `spf13/cobra` (ADR 0011).
  Subcommands: `run`, `validate stories`, `keywords list/resolve`,
  `cache info/prune/clear/key`, `completion bash|zsh|fish|powershell`,
  and the hidden `gen-manpages` utility.
- Configuration resolution chain: CLI flags override `OCTANE_*` env vars
  override `octane.yml` override built-in defaults (ADR 0010, spec 006 -11).
- Stable exit-code contract: codes 0 (`OK`), 1 (`TestFailed`),
  64 (`ConfigError`), 74 (`IOError`), 125 (`InternalError`) are
  documented and stability-tested (spec 006 -10).
- `action/action.yml` updated with full input set: `stories`, `fail-on`,
  `config`, `cache-dir`, `report-dir`, `ocpp-version`, `shard`,
  `max-parallel`, `no-cache`, `insecure-skip-verify`.
- `action/entrypoint.sh`: translates Action inputs to CLI flags; writes
  `exit-code` and `report-path` outputs to `$GITHUB_OUTPUT`.
- `action/Dockerfile`: alpine-based runtime (for bash entrypoint);
  multi-arch build (`linux/amd64`, `linux/arm64`) via BuildKit `TARGETARCH`.
- `.github/workflows/_test-action.yml`: build + binary-start smoke test.
- `.github/workflows/_test-examples.yml`: example workflow structural
  validation; guards against usage of pending-spec flags.
- `scripts/test-gitlab-example.sh`: local structural validator for the
  GitLab CI example.
- `docs/distribution.md`: Docker image publishing guide (GHCR, multi-arch,
  digest pinning).
- Man pages generated via `make man` (`gen-manpages` hidden subcommand,
  cobra `doc.GenManTree`). Shell completions via `make completions`.
- Golden test for man pages (`testdata/man/`); bash/zsh completion syntax
  smoke tests.
- `docs/getting-started.md`: 5-minute first-run guide (T-006-70).
- `docs/cli-reference.md`: complete command and flag reference (T-006-71).
- `docs/configuration.md`: resolution chain, schema, env vars, exit codes,
  and cache configuration reference (T-006-72).

### Added — Spec 005: Dependency Cache

- `pkg/runner/`: story runner with DAG traversal, worker pool, shard
  filtering, and cache integration. `runner.Run(ctx, Config) (*RunResult,
  error)` is the single public entry point consumed by the CLI (spec 006) and
  GitHub Action (spec 006) (spec 005 G1, constitution principle II).
- Dependency graph built from `Depends:` YAML blocks in `.story` Meta
  sections. Three scope types supported: `per-station` (one prerequisite
  instance per station handle), `per-run` (one instance per `octane run`
  invocation), and `global` (shared across runs via cache) (ADR 0015, spec
  005 -10).
- Cycle detection via topological sort; `runner.ErrCycle` is returned when
  a cycle is found. The error wraps `*dag.ErrCycle` which names the offending
  edges (spec 005 AC3).
- Failure propagation: a failed story marks all of its dependents
  `StatusSkipped`. The `Cause` and `CauseChain` fields on `StoryResult`
  identify the root failure (spec 005 AC4).
- Worker pool with configurable parallelism via `Config.MaxParallel`
  (`--max-parallel` flag in spec 006). Stories within a topological level
  execute concurrently up to the pool size; ordering within a level is
  lexicographic for determinism (ADR 0019, constitution principle IV).
- CI sharding via `Config.ShardIndex` / `Config.ShardTotal` (`--shard N/M`
  flag). Distributes stories by `sha256(test_id) % M`; prerequisites outside
  the shard are always included (spec 005 OQ1).
- `pkg/cache/`: content-addressed file cache with TTL, atomic writes, and
  flock-based in-machine locking (ADR 0016):
  - `cache.Key` — seven-field tuple whose SHA-256 becomes the filesystem path.
  - `cache.Entry` — result JSON + optional trace JSON + TTL metadata.
  - `cache.Cache` — minimal interface (`Get`, `Put`, `Prune`) consumed by the
    runner; in-memory test doubles satisfy it without touching the filesystem.
  - `cache.FileCache` — file tree implementation using two-character fanout
    directories matching Bazel / ccache / Go's build cache layout.
  - `cache.Open(dir)` — creates or verifies the cache directory structure and
    returns a `Cache` implementation.
  - Atomic write protocol: temp file → `fsync` → rename → directory `fsync`
    (spec 005 -10 step 4).
  - `cache.AcquireLock` — exclusive `flock` on `<hash>.lock`; implements the
    double-checked acquire pattern to prevent two concurrent `octane run`
    processes from executing the same story twice (ADR 0016 -"Acquire
    pattern", ADR 0019).
  - `Cache-TTL:` Meta key support: `Entry.TTL == 0` means never expires;
    helper stories default to no TTL (spec 005 AC10).
  - `cache.ErrCacheMiss` — typed sentinel returned by `Get` on miss or
    expiry; callers use `errors.Is` to detect and re-execute.
- `Config.NoCache` (`--no-cache`): bypasses all cache reads and writes;
  `CacheStatus` is `bypassed` for every story in the report (spec 005 G4).
- `docs/concepts/dependency-graph.md` — authoring guide for `Depends:`
  declarations, scope types, DAG construction, and cycle detection (T-005-61).
- `docs/concepts/cache.md` — operational guide covering cache location,
  entry lifetime, atomic write protocol, flock locking, `--no-cache`, and CI
  sharding (T-005-62).

### Added — Spec 004: Primitive Keywords

- `pkg/keywords/primitive/`: ten transport-level primitive keywords covering
  WebSocket open (with and without subprotocol negotiation), close, send raw
  frame, send raw bytes, expect any frame, expect frame of type, wait, assert
  connection open, and assert connection closed (spec 004 -10).
- Self-registration at `init()` time under `api.LayerPrimitive` with a zero
  `OCPPVersion`; importing the package is sufficient to activate all primitives
  (spec 004 G2).
- `primitive.ErrTimeout`: typed error returned by the expect keywords when no
  matching frame arrives within the configured deadline. Carries `Station`,
  `Timeout`, and `Deadline` fields; `Deadline` is derived from
  `state.Now().Add(timeout)` so the deterministic clock governs it
  (spec 004 AC4, constitution principle IV).
- `docs/keywords/primitives.md`: full primitive catalog with pattern syntax,
  argument types, error behavior, and example story steps (T-004-41).
- Unit tests in `pkg/keywords/primitive/` exercising every keyword via
  `mock.MockState` and `mock.MockStation` with no network dependency
  (spec 004 G3).

### Added — Spec 003: Keyword API and Registry

- `pkg/keywords/api`: public contract package for keyword authors — `Func`,
  `Args`, `State`, `Station`, `Keyword`, `Layer`, `OCPPVersion` types and
  interfaces. No implementation logic; stdlib-only.
- `pkg/keywords/api/mock`: in-memory test doubles `mock.State` and
  `mock.Station` (`NewMockState`, `NewMockStation`) enabling keyword unit
  tests with no dependency on `pkg/runner/`, `pkg/transport/`, or any network
  library (spec 003 AC8).
- `pkg/keywords/registry`: global keyword registry with `Register`, `All`,
  and `Resolve`. Self-registration at `init()` time per ADR 0007. Collision
  detection panics at startup naming both conflicting registration sites (AC2).
- `pkg/keywords/registry/internal/pattern`: `{name:type}` placeholder parser
  (`Parse`), pattern matcher (`Match`), and type coercer (`Coerce`) covering
  all seven placeholder types: `string`, `int`, `float`, `bool`, `duration`,
  `station`, `any`.
- `pkg/keywords/registry/internal/levenshtein`: edit-distance helpers for
  "did you mean?" suggestions on unmatched steps.
- Layered resolution per ADR 0007: domain keywords for the active OCPP version
  take precedence over primitive keywords; longer patterns win within a layer
  (AC3, AC4, AC5, AC6, AC7).
- `ErrNoMatch` (with optional `Closest` suggestion at Levenshtein ≤ 5) and
  `ErrTypeMismatch` typed resolver errors.
- `registry.All()` returns keywords in stable `(Layer, OCPPVersion, Pattern)`
  sort order, satisfying constitution principle IV (determinism) (AC1).

### Added — Spec 002: Wire Engine

- `pkg/transport`: WebSocket client with TLS, subprotocol negotiation, and configurable timeouts (`Station`, `Dial`, `DialOptions`)
- `pkg/wire`: OCPP-J frame parsing and serialization for CALL (type 2), CALLRESULT (type 3), CALLERROR (type 4)
- `pkg/engine/clock`: `Clock` interface with real-clock and deterministic test-double implementations
- `pkg/engine/rand`: `Rand` interface with crypto-seeded and fixed-seed (PCG) implementations
- ADR 0018: Clock/Rand injection model for reproducible test execution

### Added
- **Story DSL parser** (`pkg/story`): recursive-descent parser for `.story`
  files implementing the grammar from ADR 0006. Produces a typed AST
  (`pkg/story/ast`), typed diagnostic errors (`pkg/story/diag`), and
  validates Spec-Ref/helper constraints, parameter bindings, and Depends
  block integrity. Covers spec 001 tasks T-001-00 through T-001-52.

### Changed
- **Spec set decomposed from 2 specs to 7 specs.** The previous
  `001-bootstrap-engine` and `002-story-framework` specs were
  rewritten in place into a 7-spec set that maps cleanly to Go
  package boundaries:
  `001-story-parser` (`pkg/story/`),
  `002-wire-engine` (`pkg/transport/`, `pkg/wire/`,
  `pkg/engine/clock`, `pkg/engine/rand`),
  `003-keyword-api` (`pkg/keywords/api/`,
  `pkg/keywords/registry/`),
  `004-primitive-keywords` (`pkg/keywords/primitive/`),
  `005-dependency-cache` (`pkg/runner/`, `pkg/cache/`),
  `006-cli-action` (`cmd/octane/`, GitHub Action, GitLab),
  `007-reports` (`pkg/report/`).
  Each new spec includes full `spec.md`, `plan.md`, and
  `tasks.md`. Specs 006 and 007 are marked Approved Provisional
  pending spec 005 implementation. The directories
  `specs/001-bootstrap-engine/` and `specs/002-story-framework/`
  were renamed and their content rewritten; implementation notes
  from the old specs were lifted into the appropriate new specs
  (JSON decoding quirk → spec 002; per-station scratch space →
  spec 003 -10; primitive keyword catalog → spec 004 -10).
- **Cache backend reversed from SQLite to a content-addressed file
  tree.** A previous draft of ADR 0016 specified SQLite as the
  cache backend; this was reconsidered after re-examining OCTANE's
  CI deployment scenarios. SQLite's strengths (in-database
  concurrency, ACID transactions on a single file) work *against*
  the CI cache model: parallel jobs writing to the same cache key
  race and overwrite, the SQLite file compresses poorly compared
  to JSON text inflating CI bandwidth, and partial cache
  restoration corrupts the database. A content-addressed file tree
  (the pattern used by Bazel, ccache, Go's build cache, and Cargo)
  fits CI cache restoration natively. ADR 0017 (the SQLite
  dependency justification) is removed entirely; OCTANE returns to
  a single non-stdlib runtime dependency (`nhooyr.io/websocket`),
  honoring constitution principle V more cleanly.

### Removed
- **All Go code.** The exploratory `pkg/keywords/`, `pkg/wire/`,
  `go.mod`, and associated tests have been removed. The project is
  now in a deliberate **design-complete, code-empty** state. All
  design intent that was load-bearing in the deleted code has been
  lifted into the appropriate ADR or spec before deletion:
  - ADR 0007 gained sections on the keyword-author surface
    (`Args`, `State`, `Station` interfaces; `Func` signature;
    determinism rule; mock-friendliness contract; authoring
    patterns; resolver inspection commands).
  - Spec 001 gained an Implementation Notes section covering the
    JSON decoding quirk (arrays decode to `[]any`, numbers to
    `float64`), the per-station scratch space contract for
    request/response correlation, and the OCPP-J MessageType
    constants.
  - Spec 002 gained a Starter Keyword Catalog section listing the
    eleven OCPP 1.6 keyword patterns (9 lifecycle + 2 reservation)
    that the example stories reference.
- The `Makefile` and `.github/workflows/ci.yml` carry STATUS
  comments noting that Go-related targets are reserved and will
  activate once code lands.

### Added
- Three new OCPP 1.6 conformance stories independently authored from
  the OCPP-J 1.6 specification:
  - `boot_sequence_accepted` — exercises the full cold-boot
    sequence (BootNotification → StatusNotification per connector
    → first Heartbeat) and validates that the CSMS honors the
    interval it advertised in BootNotification.conf.
  - `transaction_pluginfirst_accepted` — exercises the plugin-
    first transaction-start flow (Preparing → Authorize →
    StartTransaction → Charging).
  - `transaction_identificationfirst_accepted` — exercises the
    identification-first variant where Authorize precedes the
    Preparing status.
- Spec 002 -10 starter keyword catalog extended with 8 new patterns
  covering Heartbeat (3 patterns), Authorize (2), and
  StartTransaction (3).
- **ADR 0014** — Intellectual Property and Authoring Guidelines.
  All conformance stories derive from the public OCPP specifications
  rather than from any third-party test catalog. Naming follows
  `resource_function_desire` (snake_case). No third-party tooling
  references appear in published artefacts.
- **ADR 0015** — Test Dependency Graph. Every `.story` can be a
  prerequisite for others via the `Depends:` Meta key. Helper
  stories (no `Spec-Ref`, tagged `helper`) bring the system to
  known states; conformance stories assert specification compliance.
  Failure propagation is skip-with-finding.
- **ADR 0016** — Cache and Lock Subsystem. **Content-addressed file
  tree** at `$XDG_CACHE_HOME/octane/cache/`, with one
  `result.json` and optional `trace.json` per cache key (SHA-256
  of the (test_id, scope_key, csms_endpoint_sha, octane_version,
  ocpp_version, story_content_sha, parameter_sha) tuple). Two-
  character fanout matches the layout used by Bazel, ccache, and
  Go's build cache. Atomic writes via temp-file-and-rename.
  Cross-process safety on a single machine via POSIX advisory
  locks (`flock`); cross-machine concurrency delegated to the
  CI cache layer.
- **`CONTRIBUTING.md`** — operational authoring guidelines aligned
  with ADR 0014.
- **`docs/conformance-claim.md`** — public statement of what OCTANE
  does and does not assert.
- **Helper stories** (`station_connection_established`,
  `station_boot_accepted`, `connector_status_available`) under
  `scenarios/v16/`.
- **Conformance story** `connector_reservation_faulted.story`
  demonstrating the dependency chain in practice.
- **Lifecycle keyword catalog** specified in spec 002 -10 with 9
  OCPP 1.6 patterns covering the helper-story dependency chain
  (`station_connection_established` → `station_boot_accepted` →
  `connector_status_available`).

### Changed
- **Constitution bumped to v1.4.0.** Principle I rewritten to trace
  conformance tests to OCPP specification sections (via `Spec-Ref`)
  rather than to any third-party catalog scenario ID. Helper stories
  may omit `Spec-Ref`.
- **Story Meta keys.** `Title:` renamed to `Name:`; new required
  `Id:` for slug-based dependency references; `Octt-Ref:` removed
  in favor of `Spec-Ref:` pointing to OCPP specification sections.
- **Example story files renamed** to the
  `resource_function_desire` snake_case schema:
  - `TC_B_01_CS.story` → `boot_notification_accepted.story`
  - `TC_E_07_CS.story` → `authorize_concurrent_rejected.story`
  - `TC_PR_01.story` → `boot_notification_malformed.story`
- **Sweep across the project** removed every reference to
  third-party CSMS testing tooling from published artefacts (ADRs,
  ARCHITECTURE.md, README.md, AGENTS.md, CLAUDE.md, man pages,
  spec files, story files, Go code comments, agent files,
  website prose).

### Added
- Spec-driven development scaffolding: constitution, templates,
  `.specify/` scripts, `AGENTS.md`, `CLAUDE.md`.
- Claude Code subagents: architect, backend, **keyword-author**,
  devops, qa, security, reviewer, docs.
- Slash commands: `/specify`, `/plan`, `/tasks`, `/implement`, `/adr`,
  `/check`.
- ADR-0001 through ADR-0004 (license, language, WebSocket, reference CSMS).
- ADR-0005 (story-driven framework), ADR-0006 (`.story` DSL grammar),
  ADR-0007 (layered keyword library), ADR-0008 (multi-station
  orchestration), ADR-0009 (Robot Framework `output.xml` compatibility),
  ADR-0010 (connection profiles).
- ADR-0011 (manual pages — cobra -1, scdoc -5/-7), ADR-0012 (shell
  completion — bash/zsh, dynamic, read-only rule),
  ADR-0013 (Docusaurus website, separate from man pages).
- Constitution principles XI (wire conformance) and XII (no CSMS-
  specific adaptation).
- Spec `001-bootstrap-engine` (revised) covering the wire path foundation.
- Spec `002-story-framework` covering the DSL parser, keyword library,
  multi-station orchestration, and Robot XML emission.
- Example stories `scenarios/TC_B_01_CS.story`,
  `TC_E_07_CS.story`, `TC_PR_01.story`.
- Man-page sources under `docs/man/` for -5 (config, story) and -7
  (concepts).
- Packaging via goreleaser + nfpm (`packaging/nfpm.yaml`,
  `.goreleaser.yaml`) producing `.deb`, `.rpm`, Homebrew formula,
  and SBOM-attested static binaries.
- Generation scripts: `scripts/gen-manpages.sh`,
  `scripts/gen-completions.sh`.
- Docusaurus website skeleton under `website/`.
- CI workflow `docs.yml` (man pages, completions, website build).

### Changed
- Constitution bumped from 1.0.0 → 1.2.0.
- README and AGENTS.md updated for the story-driven architecture.

### Deprecated
- *(none)*

### Removed
- An earlier exploration of vendor-implemented test harness adapters
  (no surviving ADRs).
- `api/octane/v1/` OpenAPI artifacts and `reference/citrineos-tha/`
  TypeScript scaffolding (the THA mechanism was retired).
- Spec `002-test-harness-adapter` — replaced by `002-story-framework`.

### Fixed
- *(none)*

### Security
- Constitution principle X unchanged; the story-framework pivot does
  not introduce any new privileged-access surface (no THA = no
  vendor-side admin API).
