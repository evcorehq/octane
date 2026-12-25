// SPDX-License-Identifier: MIT

// Package ocpp16 provides OCPP 1.6J domain-layer keywords for OCTANE
// conformance stories. It covers the message exchanges defined in
// OCPP-J 1.6: BootNotification, StatusNotification, Heartbeat,
// Authorize, StartTransaction, ReserveNow, CancelReservation, the messages
// of the Smart Charging profile, and the
// messages of the OCPP 1.6 Security Whitepaper for certificates, logs,
// signed firmware and security events.
//
// Keywords are registered via [Register], which must be called exactly
// once at program startup — typically from cmd/octane Execute() alongside
// primitive.Register() and lifecycle.Register().
//
// Messages go through the three EVCore modules (ADR 0020, ADR 0025): a
// keyword builds a message with an ocpp16messages constructor, writes its
// Payload with ocpp16j.EncodePayload and its frame with ocpp16j.NewCall or
// ocpp16j.NewCallResult, and sends the JSON text with
// [api.Station.SendText]. It reads a frame with [api.Station.ExpectText],
// parses it with ocpp16j.Parse and reads its Payload with
// ocpp16j.DecodePayload, which checks it against the message definition.
// A Payload that breaks the schema fails the step. The helpers are in
// message.go. A CSMS CALL that arrives while a keyword waits for the
// answer to the station's own CALL is kept for the next keyword that
// expects a CSMS CALL (OCPP-J 1.6 section 4.1.1).
//
// # Stash contract
//
// "Send" keywords stash [pendingInfo] under [pendingKey] so that the
// following "response" keyword can correlate the CALLRESULT without
// repeating the station name or message ID in the step text.
//
// "Response" keywords pop [pendingKey], receive the frame, decode the
// confirmation, and stash it under [lastPayloadKey] for subsequent
// assertion keywords that inspect specific fields.
//
// See stash.go for the full set of stash keys and their value types.
package ocpp16
