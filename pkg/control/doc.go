// SPDX-License-Identifier: MIT

// Package control is the client for OCTANE's control contract (ADR 0021).
//
// The control contract is a small HTTP and JSON API that a control adapter
// serves next to the CSMS under test. A story step that stands for an
// operator action calls it: register a station, set the BootNotification
// answer, provision an id token, or ask the CSMS to send a command. The
// story then checks the OCPP wire as before. A control call only sets up the
// test; the verdict always comes from the wire.
//
// The contract is the same for every CSMS. An adapter implements it with the
// public APIs of one CSMS. OCTANE ships no adapter.
//
// Every operation of contract version 1 lives under the base URL, at a path
// that starts with /v1:
//
//	PUT  /v1/stations/{stationId}                    register a station
//	PUT  /v1/stations/{stationId}/boot-notification  set the BootNotification answer
//	PUT  /v1/id-tokens/{idTag}                       provision an id token
//	POST /v1/stations/{stationId}/commands/{action}  ask the CSMS to send a command
//	PUT  /v1/stations/{stationId}/transaction-limit  limit the transaction (OCPP 2.1)
//	PUT  /v1/stations/{stationId}/charging-profiles  turn charging profiles on or off (OCPP 2.1)
//	POST /v1/stations/{stationId}/payments           pay at a payment terminal (OCPP 2.1)
//	POST /v1/stations/{stationId}/qr-code-scans      scan the QR code of a station (OCPP 2.1)
//
// The query of a command has the OCPP version, because the body is the payload:
// ?ocppVersion=2.0.1.
//
// The client passes OCPP values (statuses, action names, payloads) as the
// caller gives them. It builds no OCPP message. The adapter rejects a value
// the specification does not allow with an [*Error] whose Code is
// "invalid_request".
package control
