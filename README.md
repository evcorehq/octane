# OCTANE

**OCPP Conformance Testing and Network Evaluation**

[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](./LICENSE)
[![Go Version](https://img.shields.io/badge/Go-1.26+-00ADD8.svg)](https://go.dev)

OCTANE is a Go CLI for running declarative `.story` conformance tests against
a Charging Station Management System (CSMS). It acts from the charging station
side of an OCPP-J WebSocket connection, drives protocol exchanges, and reports
whether the CSMS responds as expected on the wire.

Current implementation status:

- OCPP 1.6 domain keywords are implemented under `pkg/keywords/ocpp16`.
- OCPP 2.0.1 and OCPP 2.1 domain keywords are implemented under
  `pkg/keywords/ocpp2`, with the messages in `ocpp201` and `ocpp21`.
- The checked-in suite contains 82 OCPP 1.6 stories under `scenarios/v16`, and
  207 OCPP 2.0.1 stories under `scenarios/v201`. 196 of them run in OCPP 2.1
  too, next to the 108 OCPP 2.1 stories under `scenarios/v21`.
- Stories are parsed into an AST, resolved through dependency ordering, run with
  optional parallelism, and cached by content-addressed keys.
- Reports are written as JSON, Robot Framework XML and JUnit XML, and on request
  as HTML, Markdown and CSV.
- Releases are published on GitHub Releases from `v0.1.1`: binaries, `.deb`
  and `.rpm` packages, and the `ghcr.io/evcorehq/octane` image. You can
  also run `go install github.com/evcorehq/octane/cmd/octane@latest` or
  build from source.

Last reviewed: 2026-06-29.

## Prerequisites

- Go 1.26 or later.
- A reachable CSMS WebSocket endpoint, for example `ws://localhost:9210`.
- Optional local tooling for development: `golangci-lint`, `gofumpt`, `golines`,
  `gci`, `goreleaser`, `nfpm`, Docker, and pnpm.

Install the optional Go tools with:

```bash
make install-tools
```

## Build

Build the CLI into `bin/octane`:

```bash
make build
```

Or run directly with the Go toolchain:

```bash
go run ./cmd/octane --help
```

## Configure

The repository includes a working starter config at `octane.yml`:

```yaml
storiesDir:  scenarios/v16
ocppVersion: "1.6"
maxParallel: 1
parameters:
  connectorId: "1"
  valid_idTag: "AABBCC"
  # idTag of RemoteStartTransaction.req (OCPP 1.6 section 6.33).
  idTag: "AABBCC"
  connectionTimeOut: "30s"
  meterStart: "0"
  meterStop: "1000"
  # Sampled value of MeterValues.req, in Wh (OCPP 1.6 section 7.43).
  meterValue: "500"
  # ChangeConfiguration.req (OCPP 1.6 section 5.3): a key that section 9.1
  # defines as read-write, and a valid value for it.
  key: "MeterValueSampleInterval"
  value: "60"
  unknown_idTag: "UNKNOWN01"
  expired_idTag: "EXPIRED01"
  blocked_idTag: "BLOCKED01"
```

`unknown_idTag` must be an idTag the CSMS does not know. The stories that use
`expired_idTag` and `blocked_idTag` provision them through the control
endpoint, or a person stores them in the CSMS before the run.

The CSMS endpoint is not stored in `octane.yml`. Pass it to `octane run` with
`--csms-endpoint`.

Configuration precedence is:

1. Built-in defaults.
2. `octane.yml`.
3. `OCTANE_*` environment variables.
4. CLI flags.

See [docs/configuration.md](./docs/configuration.md) for the field reference.

## Run

Run the checked-in OCPP 1.6 suite against a local CSMS:

```bash
./bin/octane run --csms-endpoint ws://localhost:9210
```

Run one story:

```bash
./bin/octane run scenarios/v16/station_boot_accepted.story \
  --csms-endpoint ws://localhost:9210
```

Override a story parameter at runtime:

```bash
./bin/octane run scenarios/v16/transaction_pluginfirst_accepted.story \
  --csms-endpoint ws://localhost:9210 \
  --param valid_idTag=AABBCC \
  --param connectorId=1
```

Validate story syntax and structure without opening a CSMS connection:

```bash
./bin/octane validate stories scenarios/v16
```

A completed run prints a summary like:

```text
passed=23 failed=0 skipped=0 cache-hits=0
report-dir=reports/<run-id>
```

Reports are written below `reports/` unless `--report-dir` is changed or set to
an empty value.

## CLI Surface

Global flags:

| Flag | Purpose |
|---|---|
| `--config` | Path to `octane.yml`; defaults to `octane.yml`. |
| `--cache-dir` | Override the content-addressed result cache directory. |
| `--no-cache` | Bypass cached results and execute every selected story. |
| `--verbose`, `-v` | Enable verbose output. |

Main commands:

| Command | Purpose |
|---|---|
| `octane run [story-paths...]` | Run `.story` files or directories against a CSMS. |
| `octane tui [story-paths...]` | Choose, run and watch stories on a full screen. |
| `octane skip add`, `remove`, `list` | Record which stories not to run. They count as failed. |
| `octane validate stories [paths...]` | Parse and validate stories without executing them. |
| `octane compare <base-report> <other-report>` | Compare two run reports on the wire, ignoring free values. |
| `octane score <report>...` | Rate a CSMS from 0 to 1000 for each OCPP version. |
| `octane trend [report]...` | Draw how the results of a CSMS change from run to run. |
| `octane keywords list` | Print the registered primitive and domain keywords. |
| `octane keywords resolve <step-text>` | Resolve a story step to a keyword pattern. |
| `octane cache info` | Print the effective cache location. |
| `octane cache prune --max-age 24h` | Remove old or expired cache entries. |
| `octane cache clear` | Remove all cached result entries. |
| `octane cache key <story-id>` | Print the placeholder cache key hash for a story ID. |
| `octane completion <shell>` | Generate shell completions. |

Useful `run` flags:

| Flag | Purpose |
|---|---|
| `--csms-endpoint` | Base WebSocket URL of the CSMS under test. |
| `--control-endpoint` | Base URL of the control adapter for operator steps (ADR 0021). Token in `OCTANE_CONTROL_TOKEN`. |
| `--fleet-endpoint` | Host and port of a `vevse serve --backend docker` that runs fleets of stations (ADR 0032). Without it, stories that need a fleet are skipped. Turns the cache off. |
| `--fleet-csms-endpoint` | Base WebSocket URL of the CSMS as the stations of a fleet see it. Default: `--csms-endpoint`. |
| `--csms-basic-auth-endpoint` | Base WebSocket URL for security profile 1 (ADR 0027). Default: `--csms-endpoint`. Station password in `OCTANE_STATION_PASSWORD`. |
| `--csms-tls-endpoint` | Base `wss` URL for security profile 2. Without it, stories that need it are skipped. |
| `--csms-ca-file` | PEM file with the CAs that stations trust for security profiles 2 and 3. Default: the CAs of the system. |
| `--csms-client-certificate-endpoint` | Base `wss` URL for security profile 3 (ADR 0028). Default: `--csms-tls-endpoint`. |
| `--csms-tls-ecdsa-endpoint` | Base `wss` URL for security profile 2 where the CSMS presents its ECDSA certificate (ADR 0037). Default: `--csms-tls-endpoint`. |
| `--csms-client-certificate-ecdsa-endpoint` | Base `wss` URL for security profile 3 where the CSMS presents its ECDSA certificate (ADR 0037). Default: `--csms-client-certificate-endpoint`, or `--csms-tls-ecdsa-endpoint` without it. |
| `--station-cert-file`, `--station-key-file` | PEM files with the client certificate of the station and its private key, for security profile 3. Without them, stories that need them are skipped. |
| `--station-expired-cert-file`, `--station-other-cert-file` | PEM files with an expired certificate of the station and one with the commonName of another station (ADR 0041). Both come from the same CA and are for the key in `--station-key-file`. Without them, `chargingstation_clientcertificate_invalid` is skipped. |
| `--values-file` | JSON file with the values of this run, one object with a value for each name (ADR 0031). A story that needs a missing value is skipped. The values are in the reports: use test values only. The program [`lab`](https://github.com/evcorehq/octane-adapters/blob/main/docs/lab.md) gives the values of the certificate and log stories; `vat-number`, a VAT number that the CSMS accepts, comes from you. |
| `--story` | Only the story with this id; `*` stands for any text. Repeat it for more stories. |
| `--tag` | Only stories with this tag. Repeat it: a story must have all of them. |
| `--spec` | Only stories whose `Spec-Ref` names this section, use case or block, such as `5.13`, `K01` or `K`. |
| `--match` | Only stories with these words in the name, id, tags, `Spec-Ref` or path. |
| `--failed-from` | Only the stories that failed in the report of an earlier run. |
| `--max-parallel` | Maximum concurrently executing stories. |
| `--shard N/M` | Run one shard of the selected story set in CI. |
| `--ocpp-version` | Restrict execution to a declared OCPP version, `1.6`, `2.0.1`, `2.1`, or `all`. |
| `--lock-timeout` | Maximum wait for a cache lock; default is `60s`. |
| `--no-wait` | Fail immediately if a cache lock is busy. |
| `--insecure-skip-verify` | Disable TLS certificate verification. |
| `--param name=value` | Override a story parameter; may be repeated. |
| `--report-dir` | Directory where per-run report subdirectories are written. |
| `--report-format` | Reports to write: `json`, `junit`, `robot`, `html`, `markdown`, `csv`, or `all`. Default: the first three. |
| `--progress` | Watch the run: `text` prints a line when a story ends, `json` every event for programs. |
| `--no-trace-on-pass` | Omit wire traces from reports for passing stories. |

Run `./bin/octane help <command>` for the authoritative command help.

## Story Format

Stories are Gherkin-flavored text files with metadata, setup, scenario steps,
dependencies, and teardown. This is the shape used by the checked-in suite:

```text
Meta
    Name:        Connector reservation faulted
    Id:          connector_reservation_faulted
    Spec-Ref:    OCPP-J 1.6 -5.13 ReserveNow
    Tags:        reservation, csms-initiated, wire-only
    Stations:    1
    Timeout:     90s
    Parameters:  connectorId, valid_idTag, reservationId
    Depends:
      - id:    connector_status_available
        scope: per-station

Background
    Given the CSMS is reachable
    And   station "CP01" is registered to the CSMS

Scenario: CSMS handles a Faulted reservation response
    Given the operator asks the CSMS to reserve connector {connectorId} of station "CP01" for idTag "{valid_idTag}"
          with reservationId {reservationId} for 10 minutes
    When  the CSMS sends ReserveNow with connectorId {connectorId} and idTag "{valid_idTag}"
          to station "CP01" within 30 seconds
    Then  station "CP01" responds with ReserveNow.conf status "Faulted"
    And   the CSMS accepts the response without error within 5 seconds

Teardown
    Disconnect station "CP01"
```

The parser and validator live under `pkg/story`. Dependency ordering is handled
by `pkg/runner`; dependency graph details are documented in
[docs/concepts/dependency-graph.md](./docs/concepts/dependency-graph.md).

## OCPP 1.6 Coverage

The checked-in `scenarios/v16` suite exercises these OCPP 1.6 flows:

| Area | Stories |
|---|---|
| Connection and boot | `station_connection_established`, `station_subprotocol_negotiated`, `station_boot_accepted`, `boot_sequence_accepted`, `station_heartbeat_after_idle` |
| Status and heartbeat | `connector_status_available`, `meter_values_periodic_accepted` |
| Authorization | `authorize_idtag_invalid`, `authorize_idtag_expired`, `authorize_idtag_blocked` |
| Local transactions | `transaction_pluginfirst_accepted`, `transaction_identificationfirst_accepted`, `transaction_identificationfirst_connection_timeout_available`, `transaction_cachedidtag_accepted`, `transaction_stop_accepted`, `transaction_evside_disconnect_true_true` |
| Offline and power loss | `transaction_offlinestart_accepted`, `transaction_offlinestart_deauthorized`, `transaction_offline_accepted`, `transaction_powerloss_stopped` |
| Remote transactions | `transaction_remotestart_accepted`, `transaction_remotestart_rejected`, `transaction_remotestart_pluginfirst_accepted`, `transaction_remotestart_remotefirst_accepted`, `transaction_remotestart_connection_timeout_available`, `transaction_remotestop_accepted`, `transaction_remotestop_rejected` |
| Connector control | `connector_unlock_accepted`, `connector_unlock_failed`, `connector_unlock_notsupported`, `connector_unlock_unknown`, `connector_lock_faulted`, `connector_availability_operative`, `connector_availability_inoperative` |
| Station control | `station_reset_soft_accepted`, `station_reset_hard_accepted` |
| Data transfer | `datatransfer_vendor_unknown` |
| Configuration and cache | `configuration_get_accepted`, `configuration_getkey_accepted`, `configuration_change_accepted`, `configuration_change_rejected`, `configuration_change_notsupported`, `cache_clear_accepted` |
| Diagnostics and triggers | `diagnostics_upload_accepted`, `diagnostics_upload_failed`, `trigger_message_accepted`, `trigger_message_rejected` |
| Local list | `locallist_version_empty`, `locallist_version_notsupported`, `locallist_full_accepted`, `locallist_full_failed`, `locallist_full_notsupported`, `locallist_differential_accepted` |
| Smart charging | `chargingprofile_txdefault_accepted`, `chargingprofile_tx_accepted`, `chargingprofile_clear_accepted`, `chargingprofile_composite_accepted`, `transaction_remotestart_chargingprofile_accepted` |
| Security | `station_basicauth_accepted`, `station_tls_accepted`, `station_clientcertificate_accepted`, `station_password_update_accepted`, `station_securityprofile_upgrade_accepted`, `certificate_install_manufacturer_accepted`, `certificate_install_centralsystem_accepted`, `certificate_install_rejected`, `certificate_delete_accepted`, `log_security_upload_accepted`, `firmware_signed_update_accepted`, `firmware_signed_update_signature_invalid` |
| Reservations | `connector_reservation_faulted`, `connector_reservation_rejected`, `connector_reservation_occupied`, `connector_reservation_unavailable`, `connector_reservation_expired`, `connector_cancelreservation_accepted`, `connector_cancelreservation_rejected`, `station_reservation_accepted`, `transaction_reservation_accepted`, `transaction_reservation_parentidtag_accepted` |

## OCPP 2.0.1 Coverage

The stories in `scenarios/v201` write the payload of each message as the
specification does (ADR 0029):

| Area | Stories |
|---|---|
| Connection | `chargingstation_connection_established`, `chargingstation_subprotocol_negotiated` |
| Boot and reset | `chargingstation_boot_accepted`, `chargingstation_boot_messages_refused`, `chargingstation_boot_pending`, `chargingstation_boot_triggered`, `chargingstation_reset_immediate_accepted`, `chargingstation_reset_onidle_accepted`, `chargingstation_reset_onidle_scheduled`, `evse_reset_immediate_accepted`, `evse_reset_onidle_accepted`, `evse_reset_onidle_scheduled` |
| Security | `basicauthpassword_update_accepted`, `basicauthpassword_update_rejected`, `cacertificate_delete_accepted`, `cacertificate_delete_failed`, `cacertificate_install_csmsroot`, `cacertificate_install_failed`, `cacertificate_install_manufacturerroot`, `cacertificate_list_all`, `cacertificate_list_manufacturerroot`, `cacertificate_list_notfound`, `chargingstation_basicauth_accepted`, `chargingstation_clientcertificate_accepted`, `chargingstation_clientcertificate_invalid`, `chargingstation_clientcertificate_refused`, `chargingstation_tls_accepted`, `securityprofile_upgrade_accepted`, `stationcertificate_renew_accepted`, `stationcertificate_renew_rejected` |
| Configuration | `basereport_configuration_accepted`, `basereport_full_accepted`, `customreport_component_accepted`, `networkprofile_set_accepted`, `networkprofile_set_failed`, `variables_get_multiple_accepted`, `variables_get_single_accepted`, `variables_set_multiple_accepted`, `variables_set_single_accepted` |
| Authorization | `authorizationcache_clear_accepted`, `authorizationcache_clear_rejected`, `idtoken_blocked_refused`, `idtoken_expired_refused`, `idtoken_group_accepted`, `idtoken_unknown_refused`, `masterpass_stop_all_accepted`, `masterpass_stop_one_accepted` |
| Transactions | `remotestart_authorize_accepted`, `remotestart_cable_timeout`, `remotestart_cablefirst_accepted`, `remotestart_remotefirst_accepted`, `transaction_cablefirst_accepted`, `transaction_cachedtoken_accepted`, `transaction_cachedtoken_refused`, `transaction_deauthorized_timeout`, `transaction_deauthorized_token`, `transaction_ev_notready`, `transaction_evside_reconnected`, `transaction_sequence_restarted`, `transaction_start_datasigned`, `transaction_start_energytransfer`, `transaction_start_parkingbay`, `transaction_start_powerpathclosed`, `transaction_stop_byev`, `transaction_stop_energytransfer`, `transaction_stop_evdisconnected`, `transaction_stop_local`, `transaction_stop_remote`, `transaction_tokenfirst_accepted`, `transactionstatus_ended_queued`, `transactionstatus_ongoing_empty`, `transactionstatus_ongoing_queued`, `transactionstatus_station_empty`, `transactionstatus_station_queued` |
| Meter values | `metervalues_clock_ended`, `metervalues_clock_ended_signed`, `metervalues_clock_idle`, `metervalues_clock_transaction`, `metervalues_sampled_ended`, `metervalues_sampled_ended_signed`, `metervalues_sampled_updated`, `metervalues_start_evseknown`, `metervalues_start_evseunknown` |
| Remote control | `chargingstation_changeavailability_inoperative`, `chargingstation_changeavailability_operative`, `chargingstation_changeavailability_scheduled`, `connector_changeavailability_inoperative`, `connector_changeavailability_operative`, `connector_changeavailability_scheduled`, `connector_lock_problem`, `connector_unlock_unlocked`, `evse_changeavailability_inoperative`, `evse_changeavailability_operative`, `evse_changeavailability_scheduled`, `triggermessage_firmwarestatus_idle`, `triggermessage_heartbeat_accepted`, `triggermessage_logstatus_idle`, `triggermessage_metervalues_evse`, `triggermessage_metervalues_station`, `triggermessage_statusnotification_available`, `triggermessage_statusnotification_occupied`, `triggermessage_transactionevent_evse`, `triggermessage_transactionevent_station`, `triggermessage_unsupported_notimplemented` |
| Firmware and logs | `firmwareupdate_certificate_invalid`, `firmwareupdate_certificate_revoked`, `firmwareupdate_download_failed`, `firmwareupdate_download_scheduled`, `firmwareupdate_install_scheduled`, `firmwareupdate_installation_failed`, `firmwareupdate_installed_accepted`, `firmwareupdate_replaced_accepted`, `firmwareupdate_replaced_rejected`, `firmwareupdate_signature_invalid`, `firmwareupdate_transaction_scheduled`, `firmwareupdate_verification_failed`, `log_diagnostics_rejected`, `log_diagnostics_replaced`, `log_diagnostics_uploaded`, `log_security_uploaded` |
| Local authorization list | `localauthlist_differential_accepted`, `localauthlist_differential_removed`, `localauthlist_full_accepted`, `localauthlist_full_empty`, `localauthlist_group_accepted`, `localauthlist_group_confirmed`, `localauthlist_version_accepted`, `localauthlist_version_none` |
| Reservation | `reservation_cancel_accepted`, `reservation_connectortype_accepted`, `reservation_evse_accepted`, `reservation_evse_expired`, `reservation_evse_rejected`, `reservation_evse_removed`, `reservation_group_accepted`, `reservation_station_accepted`, `reservation_station_full` |
| Monitoring and customer information | `customerinformation_clear_accepted`, `customerinformation_clear_localauthlist`, `customerinformation_clearreport_accepted`, `customerinformation_clearreport_empty`, `customerinformation_identifier_accepted`, `customerinformation_report_accepted`, `customerinformation_report_empty`, `customerinformation_report_rejected`, `monitoringbase_set_accepted`, `monitoringevent_hardwired_accepted`, `monitoringevent_periodic_accepted`, `monitoringevent_periodic_repeated`, `monitoringevent_threshold_cleared`, `monitoringlevel_set_accepted`, `monitoringlevel_set_rejected`, `monitoringreport_all_accepted`, `monitoringreport_component_accepted`, `monitoringreport_criteria_accepted`, `monitoringreport_criteriacomponent_accepted`, `monitoringreport_criterialist_accepted`, `variablemonitor_clear_rejected`, `variablemonitor_clear_split`, `variablemonitor_set_accepted` |
| Display messages and cost | `cost_running_updated`, `cost_total_accepted`, `displaymessage_clear_accepted`, `displaymessage_clear_unknown`, `displaymessage_endtime_accepted`, `displaymessage_format_notsupported`, `displaymessage_get_all`, `displaymessage_get_id`, `displaymessage_get_none`, `displaymessage_get_priority`, `displaymessage_get_state`, `displaymessage_priority_notsupported`, `displaymessage_replace_accepted`, `displaymessage_set_accepted`, `displaymessage_set_rejected`, `displaymessage_starttime_accepted`, `displaymessage_state_notsupported`, `displaymessage_transaction_accepted`, `displaymessage_transaction_endtime`, `displaymessage_transaction_starttime`, `displaymessage_transaction_unknown` |
| Smart charging | `chargingprofile_clear_criteria`, `chargingprofile_clear_id`, `chargingprofile_clear_unknown`, `chargingprofile_multiple_accepted`, `chargingprofile_recurring_accepted`, `chargingprofile_replace_accepted`, `chargingprofile_set_notsupported`, `chargingprofile_stationmax_accepted`, `chargingprofile_transaction_accepted`, `chargingprofile_txdefault_evse`, `chargingprofile_txdefault_station`, `chargingprofiles_get_all`, `chargingprofiles_get_evse`, `chargingprofiles_get_id`, `chargingprofiles_get_limitsource`, `chargingprofiles_get_purposelevel`, `chargingprofiles_get_stacklevel`, `chargingprofiles_get_station`, `compositeschedule_evse_accepted`, `compositeschedule_station_accepted`, `externallimit_cleared_idle`, `externallimit_cleared_transaction`, `externallimit_profile_reported`, `externallimit_set_notified`, `remotestart_chargingprofile_accepted` |
| Data transfer | `customdata_received_accepted`, `datatransfer_vendor_refused` |

## OCPP 2.1 Coverage

A story of `scenarios/v201` with the tag `ocpp2.1` runs in OCPP 2.1 too (ADR
0030). The stories in `scenarios/v21` are for OCPP 2.1 only:

| Area | Stories |
|---|---|
| Connection | `chargingstation_subprotocol_negotiated_ocpp21`, `networkconfiguration_set_accepted`, `networkprofile_set_credentials` |
| Security and certificates | `cacertificate_install_moroot`, `cacertificate_install_oemroot`, `cacertificate_install_v2groot`, `cacertificate_list_moroot`, `cacertificate_list_v2gchain`, `cacertificate_list_v2groot`, `certificatestatus_subca_accepted`, `stationcertificate_renew_requestid`, `v2g20certificate_renew_accepted`, `v2gcertificate_renew_accepted` |
| Reset and resume | `chargingstation_reset_resume_idle`, `chargingstation_reset_resume_profile`, `chargingstation_reset_resume_transaction`, `transaction_resume_powerfailure` |
| ISO 15118 authorization | `contract_certificate_accepted`, `contract_hashdata_accepted`, `contract_revoked_refused`, `evcertificate_install_accepted`, `evcertificate_install_multiple`, `evcertificate_update_accepted` |
| Transaction limits | `transactionlimit_cost_csms`, `transactionlimit_cost_station`, `transactionlimit_energy_both`, `transactionlimit_energy_csms`, `transactionlimit_energy_station`, `transactionlimit_time_csms`, `transactionlimit_time_station` |
| Payment | `payment_kiosk_centralcost`, `payment_kiosk_localcost`, `payment_qrcode_accepted`, `payment_qrcode_expired`, `payment_qrcode_incomplete`, `payment_receipt_bycsms`, `payment_settled_bycsms`, `payment_settlement_failed`, `payment_settlement_rejected`, `payment_terminal_canceled`, `payment_vatnumber_validated`, `prepaid_balance_accepted`, `prepaid_nocredit_refused` |
| Tariff and cost | `cost_details_reported`, `tariff_default_cleared`, `tariff_default_conditionnotsupported`, `tariff_default_conditions`, `tariff_default_evses`, `tariff_default_toomanyelements`, `tariff_driver_received`, `tariff_transaction_changed`, `tariff_transaction_conditionnotsupported`, `tariff_transaction_toomanyelements` |
| Smart charging | `chargingprofile_dynamic_pulled`, `chargingprofile_externalconstraints_id`, `chargingprofile_limitatsoc_accepted`, `chargingprofile_localtime_delayed`, `chargingprofile_offline_invalid`, `chargingprofile_priority_accepted`, `chargingprofile_resume_powerfailure`, `prioritycharging_remote_activated` |
| Smart charging with ISO 15118 | `evneeds_dynamiccontrol_accepted`, `evneeds_dynamiccontrol_adjusted`, `evneeds_dynamiccontrol_noprofile`, `evneeds_renegotiated_again`, `evneeds_renegotiated_ev`, `evneeds_schedule_accepted`, `evneeds_scheduledcontrol_renegotiated`, `evschedule_exceeding_renegotiated`, `evschedule_renegotiated_csms`, `evschedule_renegotiated_csms_iso20` |
| Bidirectional power transfer | `v2x_centralfrequency_pushed`, `v2x_centralsetpoint_accepted`, `v2x_chargingonly_upgraded`, `v2x_dynamicprofile_pulled`, `v2x_dynamicprofile_pushed`, `v2x_externallimits_accepted`, `v2x_externalsetpoint_accepted`, `v2x_idle_evsesleep`, `v2x_localfrequency_afrr`, `v2x_localfrequency_transaction`, `v2x_localloadbalancing_accepted`, `v2x_needs_notallowed`, `v2x_operationmode_idle` |
| Distributed energy resources | `deralarm_undervoltage_reported`, `dercontrol_set_reported` |
| Battery swap | `batteryswap_remote_accepted`, `batteryswap_remote_rejected` |
| Monitoring and event streams | `eventstream_list_accepted`, `eventstream_periodic_accepted`, `monitoringreport_all_accepted_ocpp21`, `monitoringreport_component_accepted_ocpp21`, `monitoringreport_criteria_accepted_ocpp21`, `monitoringreport_criteriacomponent_accepted_ocpp21`, `monitoringreport_criterialist_accepted_ocpp21`, `monitoringreport_targetdelta_accepted` |
| Logs, triggers and display | `displaymessage_language_notsupported`, `displaymessage_languages_accepted`, `log_datacollector_uploaded`, `log_http_authenticated`, `log_https_authenticated`, `triggermessage_customtrigger_accepted` |
| Customer information and local lists | `customerinformation_certificate_cleared`, `customerinformation_clear_localauthlist_ocpp21`, `localauthlist_differential_accepted_ocpp21`, `localauthlist_differential_removed_ocpp21`, `localauthlist_full_accepted_ocpp21`, `localauthlist_full_empty_ocpp21` |

Use `./bin/octane keywords list` to see the current registered keyword catalog.

## Repository Layout

| Path | Purpose |
|---|---|
| `cmd/octane` | Cobra CLI, command wiring, config loading, exit behavior. |
| `pkg/story` | `.story` lexer, parser, AST, diagnostics, and parser tests. |
| `pkg/runner` | Story execution, dependency traversal, sharding, skip logic, cache integration. |
| `pkg/keywords` | Primitive, lifecycle, OCPP 1.6, OCPP 2.0.1, OCPP 2.1, API, and registry packages. |
| `pkg/transport` | WebSocket dialing and station connection management. |
| `pkg/wire` | OCPP-J frame parsing, encoding, and coercion. |
| `pkg/cache` | Content-addressed result cache and file locking. |
| `pkg/report` | Report model, and a writer for each report format. |
| `pkg/engine` | Deterministic clock and random primitives for repeatable runs. |
| `scenarios/v16` | Checked-in OCPP 1.6 conformance stories. |
| `scenarios/v201` | Checked-in OCPP 2.0.1 conformance stories. Most run in OCPP 2.1 too. |
| `scenarios/v21` | Checked-in conformance stories that only OCPP 2.1 has. |
| `docs` | Configuration, CLI, concepts, ADRs, manpage sources, and integration docs. |
| `examples` | Consumer examples, including CI snippets and a primitive story. |
| `action` | Docker-based GitHub Action wrapper metadata and entrypoint. |
| `website` | Docusaurus documentation site. |
| `test/e2e` | End-to-end tests: OCTANE against the pinned CitrineOS. |
| `test/reference` | Docker Compose files that start the pinned CitrineOS for the end-to-end tests. |
| `packaging` | `nfpm` packaging configuration. |
| `scripts` | Manpage, completion, and CI helper scripts, each with its bats test. |

## Development

Common local commands:

```bash
make format
make lint
make check            # lint, unit, functional, integration and script tests, build
make test             # every level under -race with coverage floors, then the fuzzers
make build
```

[docs/testing.md](./docs/testing.md) is the testing policy: the four test
levels, what a change owes, how to run each level, and the tests of this
repository. A test file's level comes from its name and build constraint:
`*_test.go` (unit), `*_functional_test.go`, `*_integration_test.go`
(needs Docker) and `*_e2e_test.go` (`//go:build e2e`). Tests sit beside the
code they test; the end-to-end tests are in `test/e2e`.

Additional procedures:

```bash
make test-unit        # unit tests only
make test-functional  # functional tests only
make test-integration # integration tests only (Docker)
make test-race        # every level with the race detector
make test-coverage    # every level under -race, each package held to its floor
make test-fuzz        # each fuzz target for FUZZ_TIME (default 5s)
make test-bench       # benchmarks, into reports/bench.txt
make test-e2e         # end-to-end tests against the pinned CitrineOS (Docker Compose)
make test-scripts     # bats tests of the shell scripts
make lint-levels      # check the level of each test file
make man              # regenerate man pages
make completions      # regenerate shell completions
make docs-html        # build the Docusaurus site
make docs-serve       # serve docs on http://127.0.0.1:3000
make package          # snapshot release artifacts through goreleaser
make clean            # remove generated build artifacts
```

The CI workflows currently live in `.github/workflows/ci.yml`,
`.github/workflows/docs.yml`, and `.github/workflows/release.yml`.

## Exit Codes

| Code | Meaning |
|---|---|
| `0` | Command succeeded; for `run`, no selected story failed. Skipped stories do not change the code (ADR 0026). |
| `1` | One or more stories failed. |
| `64` | Configuration, flag, or story validation error. |
| `2` | I/O error or internal error (bug in OCTANE). |

## License

MIT. See [LICENSE](./LICENSE). Contributions are accepted under the
[Contributor License Agreement](./CLA.md).

OCTANE is not affiliated with or endorsed by the Open Charge Alliance, LF
Energy, or CitrineOS.
