// SPDX-License-Identifier: MIT

package ocpp16

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	ocpp16json "github.com/evcorehq/ocpp16j"
	"github.com/evcorehq/ocpp16types"

	"github.com/evcorehq/octane/pkg/keywords/api"
)

// The helpers in this file move OCPP 1.6 messages between a keyword and the
// wire through the three EVCore modules (ADR 0020, ADR 0025): a message is
// built with an ocpp16messages constructor, its Payload is written with
// ocpp16json.EncodePayload, the frame is built with ocpp16json.NewCall or
// NewCallResult and sent as JSON text. An inbound frame is read as JSON
// text, parsed with ocpp16json.Parse, and its Payload is read with
// ocpp16json.DecodePayload, which checks it against the message definition.

// sendRequest sends req as the Payload of a Call with the given UniqueId and
// Action on the station's connection.
func sendRequest[P ocpp16json.Payload](
	ctx context.Context,
	state api.State,
	station, msgID string,
	action ocpp16json.Action,
	req P,
) error {
	payload, err := ocpp16json.EncodePayload(req)
	if err != nil {
		return fmt.Errorf("ocpp16: station %q: encode %s.req: %w", station, action, err)
	}

	uniqueID, err := ocpp16json.NewUniqueId(msgID)
	if err != nil {
		return fmt.Errorf("ocpp16: station %q: %s message id: %w", station, action, err)
	}

	call, err := ocpp16json.NewCall(uniqueID, action, payload)
	if err != nil {
		return fmt.Errorf("ocpp16: station %q: build %s CALL: %w", station, action, err)
	}

	return sendMessage(ctx, state, station, call, string(action))
}

// sendConfirmation sends conf as the Payload of a CallResult that answers
// the CSMS's Call with the given UniqueId (OCPP-J 1.6 section 4.1.4).
func sendConfirmation[P ocpp16json.Payload](
	ctx context.Context,
	state api.State,
	station, uniqueID string,
	action ocpp16json.Action,
	conf P,
) error {
	payload, err := ocpp16json.EncodePayload(conf)
	if err != nil {
		return fmt.Errorf("ocpp16: station %q: encode %s.conf: %w", station, action, err)
	}

	callID, err := ocpp16json.NewUniqueId(uniqueID)
	if err != nil {
		return fmt.Errorf("ocpp16: station %q: %s message id: %w", station, action, err)
	}

	result, err := ocpp16json.NewCallResult(callID, payload)
	if err != nil {
		return fmt.Errorf("ocpp16: station %q: build %s CALLRESULT: %w", station, action, err)
	}

	return sendMessage(ctx, state, station, result, string(action)+".conf")
}

// sendMessage writes message as JSON text on the station's connection.
func sendMessage(
	ctx context.Context,
	state api.State,
	station string,
	message ocpp16json.Message,
	what string,
) error {
	sv, err := state.Station(station)
	if err != nil {
		return fmt.Errorf(stationNotConnectedFormat, station, err)
	}

	data, err := json.Marshal(message)
	if err != nil {
		return fmt.Errorf("ocpp16: station %q: write %s: %w", station, what, err)
	}

	if err := sv.SendText(ctx, data); err != nil {
		return fmt.Errorf("ocpp16: station %q: send %s: %w", station, what, err)
	}

	return nil
}

// expectMessage waits up to timeout for the next frame on the station's
// connection and parses it with ocpp16json.Parse.
func expectMessage(
	ctx context.Context,
	state api.State,
	station string,
	timeout time.Duration,
) (ocpp16json.Message, error) {
	sv, err := state.Station(station)
	if err != nil {
		return nil, fmt.Errorf(stationNotConnectedFormat, station, err)
	}

	subCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	data, err := sv.ExpectText(subCtx)
	if err != nil {
		return nil, fmt.Errorf("ocpp16: station %q: expect frame: %w", station, err)
	}

	message, err := ocpp16json.Parse(data)
	if err != nil {
		return nil, fmt.Errorf("ocpp16: station %q: parse frame: %w", station, err)
	}

	return message, nil
}

// expectConfirmation waits for the CallResult that answers the station's
// Call msgID and reads its Payload as the confirmation P of action. A
// CallError, a Call, or a CallResult for another Call fails the step.
func expectConfirmation[P ocpp16json.Payload](
	ctx context.Context,
	state api.State,
	station, msgID string,
	action ocpp16json.Action,
	timeout time.Duration,
) (P, error) {
	var none P

	message, err := expectMessage(ctx, state, station, timeout)
	if err != nil {
		return none, err
	}

	switch message := message.(type) {
	case ocpp16json.CallResult:
		if got := message.UniqueId().String(); got != msgID {
			return none, fmt.Errorf(
				"ocpp16: station %q: %s: CALLRESULT answers message id %q, want %q (OCPP-J 1.6 section 4.1.4)",
				station, action, got, msgID,
			)
		}

		conf, err := ocpp16json.DecodePayload[P](message.Payload())
		if err != nil {
			return none, fmt.Errorf("ocpp16: station %q: %s.conf: %w", station, action, err)
		}

		return conf, nil
	case ocpp16json.CallError:
		return none, fmt.Errorf(
			"ocpp16: station %q: CSMS answered %s with CALLERROR %s: %s",
			station, action, message.ErrorCode(), message.ErrorDescription(),
		)
	default:
		return none, fmt.Errorf(
			"ocpp16: station %q: %s: want a CALLRESULT, got a %s",
			station, action, message.MessageType(),
		)
	}
}

// expectRequest waits for a Call with the given Action from the CSMS and
// reads its Payload as the request P. It returns the UniqueId of the Call,
// which the answer must repeat (OCPP-J 1.6 section 4.1.4).
func expectRequest[P ocpp16json.Payload](
	ctx context.Context,
	state api.State,
	station string,
	action ocpp16json.Action,
	timeout time.Duration,
) (string, P, error) {
	var none P

	message, err := expectMessage(ctx, state, station, timeout)
	if err != nil {
		return emptyUniqueID, none, err
	}

	call, ok := message.(ocpp16json.Call)
	if !ok {
		return emptyUniqueID, none, fmt.Errorf(
			"ocpp16: station %q: want a %s CALL, got a %s",
			station, action, message.MessageType(),
		)
	}

	if call.Action() != action {
		return emptyUniqueID, none, fmt.Errorf(
			"ocpp16: station %q: expected %s CALL, got action %q",
			station, action, call.Action(),
		)
	}

	req, err := ocpp16json.DecodePayload[P](call.Payload())
	if err != nil {
		return emptyUniqueID, none, fmt.Errorf("ocpp16: station %q: %s.req: %w", station, action, err)
	}

	return call.UniqueId().String(), req, nil
}

// peekConfirmation returns the confirmation of type P that a response
// keyword stashed under lastPayloadKey, and leaves it there, so several
// assertion keywords can read the same response.
func peekConfirmation[P ocpp16json.Payload](state api.State) (P, bool) {
	var none P

	val, ok := state.Pop(lastPayloadKey)
	if !ok {
		return none, false
	}

	state.Stash(lastPayloadKey, val)

	conf, ok := val.(P)

	return conf, ok
}

// newIDToken builds the IdToken (OCPP 1.6 section 7.28) of an idTag given
// in a story step: a CiString20Type.
func newIDToken(idTag string) (ocpp16types.IdToken, error) {
	value, err := ocpp16types.NewCiString20Type(idTag)
	if err != nil {
		return ocpp16types.IdToken{}, fmt.Errorf("idTag: %w", err)
	}

	return ocpp16types.NewIdToken(value), nil
}

// newInteger builds the integer field name (OCPP 1.6 section 7) from a
// story value.
func newInteger(name string, value int) (ocpp16types.Integer, error) {
	integer, err := ocpp16types.NewInteger(value)
	if err != nil {
		return ocpp16types.Integer{}, fmt.Errorf("%s: %w", name, err)
	}

	return integer, nil
}

// now returns the time of the injected clock as an OCPP 1.6 dateTime in UTC
// (sections 3.14 and 3.15). Keywords never call time.Now (constitution
// principle IV).
func now(state api.State) (ocpp16types.DateTime, error) {
	dateTime, err := ocpp16types.NewDateTime(state.Now().UTC().Format(time.RFC3339Nano))
	if err != nil {
		return ocpp16types.DateTime{}, fmt.Errorf("timestamp: %w", err)
	}

	return dateTime, nil
}
