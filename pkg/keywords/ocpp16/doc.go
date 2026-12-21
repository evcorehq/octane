// SPDX-License-Identifier: MIT

// Package ocpp16 provides OCPP 1.6J domain-layer keywords for OCTANE
// conformance stories. It covers the message exchanges defined in
// OCPP-J 1.6: BootNotification, StatusNotification, Heartbeat,
// Authorize, StartTransaction, and ReserveNow.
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
// message.go. The keywords for the messages a station sends work this way,
// and so does ClearCache; the other CSMS-initiated keywords still build
// frames with pkg/wire and map[string]any until they move (ADR 0025).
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
