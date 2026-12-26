// SPDX-License-Identifier: MIT

package ocpp16

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	ocpp16json "github.com/evcorehq/ocpp16j"
	"github.com/evcorehq/ocpp16types"

	"github.com/evcorehq/octane/pkg/keywords/api"
	"github.com/evcorehq/octane/pkg/keywords/lifecycle"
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

// sendCall sends req on the station's connection with a new message id, and
// stashes the pending correlation info for the step that reads the answer. It
// returns the message id.
func sendCall[P ocpp16json.Payload](
	ctx context.Context,
	state api.State,
	station string,
	action ocpp16json.Action,
	req P,
) (string, error) {
	msgID := nextMsgID(state, station, string(action))

	if err := sendRequest(ctx, state, station, msgID, action, req); err != nil {
		return "", err
	}

	state.Stash(pendingKey, &pendingInfo{station: station, msgID: msgID, action: string(action)})

	return msgID, nil
}

// sendPending is [sendCall] with a log line that names only the message.
func sendPending[P ocpp16json.Payload](
	ctx context.Context,
	state api.State,
	station string,
	action ocpp16json.Action,
	req P,
) error {
	msgID, err := sendCall(ctx, state, station, action, req)
	if err != nil {
		return err
	}

	state.Logf("station %q sent %s (msgID=%s)", station, action, msgID)

	return nil
}

// expectPending waits for the confirmation P that answers the pending Call. It
// returns the correlation info of the Call too.
func expectPending[P ocpp16json.Payload](
	ctx context.Context,
	state api.State,
	action ocpp16json.Action,
	timeout time.Duration,
) (*pendingInfo, P, error) {
	info, ok := popPending(state)
	if !ok {
		var none P

		return nil, none, api.MissingStepError(
			fmt.Sprintf("ocpp16: no pending %s; call send%s first", action, action),
		)
	}

	conf, err := expectConfirmation[P](ctx, state, info.station, info.msgID, action, timeout)

	return info, conf, err
}

// expectAcknowledgment waits for the confirmation P, a message with no
// fields, that answers the Call of action sent by sendPending.
func expectAcknowledgment[P ocpp16json.Payload](
	ctx context.Context,
	state api.State,
	action ocpp16json.Action,
	timeout time.Duration,
) error {
	info, ok := popPending(state)
	if !ok || info.action != string(action) {
		return api.MissingStepError(fmt.Sprintf("ocpp16: no pending %s; send one first", action))
	}

	if _, err := expectConfirmation[P](ctx, state, info.station, info.msgID, action, timeout); err != nil {
		return err
	}

	state.Logf("station %q received %s.conf", info.station, action)

	return nil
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

	return sendResult(ctx, state, station, callID, action, payload)
}

// sendResult sends payload in the CallResult that answers the CSMS's Call of
// action.
func sendResult(
	ctx context.Context,
	state api.State,
	station string,
	callID ocpp16json.UniqueId,
	action ocpp16json.Action,
	payload json.RawMessage,
) error {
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

// readMessage waits for the next frame on the station's connection until
// ctx ends, and parses it with ocpp16json.Parse.
func readMessage(ctx context.Context, sv api.StationValue, station string) (ocpp16json.Message, error) {
	data, err := sv.ExpectText(ctx)
	if err != nil {
		return nil, fmt.Errorf("ocpp16: station %q: expect frame: %w", station, err)
	}

	message, err := ocpp16json.Parse(data)
	if err != nil {
		return nil, &api.RequirementError{
			Requirement: sectionFrame,
			Err:         fmt.Errorf("ocpp16: station %q: parse frame: %w", station, err),
		}
	}

	return message, nil
}

// expectConfirmation waits for the CallResult that answers the station's
// Call msgID and reads its Payload as the confirmation P of action. A
// CallError or a CallResult for another Call fails the step.
//
// The CSMS may send its own Call before it answers: OCPP-J 1.6 section
// 4.1.1 allows one Call in flight in each direction. Such a Call is kept
// for the next keyword that expects a CSMS Call on this station (see
// receiveCSMSRequest), and the wait goes on.
func expectConfirmation[P ocpp16json.Payload](
	ctx context.Context,
	state api.State,
	station, msgID string,
	action ocpp16json.Action,
	timeout time.Duration,
) (P, error) {
	var none P

	sv, err := state.Station(station)
	if err != nil {
		return none, fmt.Errorf(stationNotConnectedFormat, station, err)
	}

	subCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	for {
		message, err := readMessage(subCtx, sv, station)
		if err != nil {
			return none, err
		}

		call, isCall := message.(ocpp16json.Call)
		if !isCall {
			return readConfirmation[P](message, station, msgID, action)
		}

		holdCall(state, station, call)
		state.Logf(
			"station %q: the CSMS sent a %s CALL (uniqueID=%s) before it answered %s; kept for the next CSMS step",
			station, call.Action(), call.UniqueId(), action,
		)
	}
}

// readConfirmation reads a CallResult or CallError that answers the
// station's Call msgID.
func readConfirmation[P ocpp16json.Payload](
	message ocpp16json.Message,
	station, msgID string,
	action ocpp16json.Action,
) (P, error) {
	var none P

	switch message := message.(type) {
	case ocpp16json.CallResult:
		if got := message.UniqueId().String(); got != msgID {
			return none, &api.RequirementError{Requirement: sectionMessageID, Err: fmt.Errorf(
				"ocpp16: station %q: %s: CALLRESULT answers message id %q, want %q",
				station, action, got, msgID,
			)}
		}

		conf, err := ocpp16json.DecodePayload[P](message.Payload())
		if err != nil {
			err = fmt.Errorf("ocpp16: station %q: %s.conf: %w", station, action, err)

			return none, brokenConfirmation(action, err)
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

// expectCall returns the next Call of action, and answers each other one before
// it.
func expectCall(
	ctx context.Context,
	state api.State,
	station string,
	action ocpp16json.Action,
) (ocpp16json.Call, error) {
	var answered []string

	for {
		message, err := nextCSMSMessage(ctx, state, station)
		if err != nil {
			return ocpp16json.Call{}, nameAnswered(err, answered)
		}

		call, ok := message.(ocpp16json.Call)
		if !ok {
			return ocpp16json.Call{}, fmt.Errorf(
				"ocpp16: station %q: want a %s CALL, got a %s",
				station, action, message.MessageType(),
			)
		}

		if call.Action() == action {
			return call, nil
		}

		ok, err = answerUnexpected(ctx, state, station, call)
		if err != nil {
			return ocpp16json.Call{}, err
		}

		if !ok {
			return ocpp16json.Call{}, fmt.Errorf(
				"ocpp16: station %q: expected %s CALL, got action %q",
				station, action, call.Action(),
			)
		}

		answered = append(answered, string(call.Action()))
	}
}

// nextCSMSMessage returns the Call that expectConfirmation kept for the
// station, or else the next message on the wire.
func nextCSMSMessage(ctx context.Context, state api.State, station string) (ocpp16json.Message, error) {
	if call, ok := takeHeldCall(state, station); ok {
		return call, nil
	}

	sv, err := state.Station(station)
	if err != nil {
		return nil, fmt.Errorf(stationNotConnectedFormat, station, err)
	}

	return readMessage(ctx, sv, station)
}

// holdCall appends call to the CSMS Calls kept for the station.
func holdCall(state api.State, station string, call ocpp16json.Call) {
	state.Stash(heldCallsKey(station), append(popHeldCalls(state, station), call))
}

// takeHeldCall removes and returns the oldest CSMS Call kept for the
// station.
func takeHeldCall(state api.State, station string) (ocpp16json.Call, bool) {
	held := popHeldCalls(state, station)
	if len(held) == 0 {
		return ocpp16json.Call{}, false
	}

	if len(held) > 1 {
		state.Stash(heldCallsKey(station), held[1:])
	}

	return held[0], true
}

// popHeldCalls removes and returns the CSMS Calls kept for the station.
func popHeldCalls(state api.State, station string) []ocpp16json.Call {
	held, _ := pop[[]ocpp16json.Call](state, heldCallsKey(station))

	return held
}

// receiveCSMSRequest waits for a Call with the given Action from the CSMS and
// reads its Payload as the request P. A Call that expectConfirmation kept
// comes first. It stashes the UniqueId of the Call, which the answer must
// repeat (OCPP-J 1.6 section 4.1.4).
//
// A CSMS may send any command at any moment, so the station answers each other
// Call by itself, and the wait goes on (ADR 0036).
func receiveCSMSRequest[P ocpp16json.Payload](
	ctx context.Context,
	state api.State,
	station string,
	action ocpp16json.Action,
	timeout time.Duration,
) (P, error) {
	var none P

	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	call, err := expectCall(ctx, state, station, action)
	if err != nil {
		return none, err
	}

	req, err := ocpp16json.DecodePayload[P](call.Payload())
	if err != nil {
		err = fmt.Errorf("ocpp16: station %q: %s.req: %w", station, action, err)

		return none, brokenRequest(action, err)
	}

	uniqueID := call.UniqueId().String()

	state.Stash(csmsCallIDKey(station, string(action)), uniqueID)
	state.Logf("station %q received %s CALL (uniqueID=%s)", station, action, uniqueID)

	return req, nil
}

// answerCSMSRequest sends conf as the answer to the pending CSMS Call of
// action on the station, whose UniqueId receiveCSMSRequest stashed.
func answerCSMSRequest[P ocpp16json.Payload](
	ctx context.Context,
	state api.State,
	station string,
	action ocpp16json.Action,
	conf P,
) error {
	uniqueID, err := popCSMSCallID(state, station, string(action))
	if err != nil {
		return err
	}

	if err := sendConfirmation(ctx, state, station, uniqueID, action, conf); err != nil {
		return err
	}

	state.Logf("station %q sent %s.conf (uniqueID=%s)", station, action, uniqueID)

	return nil
}

// answerWithStatus answers the pending CSMS Call of action with the
// confirmation that newConf builds from the status of the step. A status that
// newConf refuses fails the step before anything is sent.
func answerWithStatus[P ocpp16json.Payload](
	ctx context.Context,
	state api.State,
	args api.Args,
	action ocpp16json.Action,
	newConf func(status string) (P, error),
) error {
	station := args.String("station")

	conf, err := newConf(args.String(fieldStatus))
	if err != nil {
		return fmt.Errorf("ocpp16: station %q: %s.conf: %w", station, action, err)
	}

	return answerCSMSRequest(ctx, state, station, action, conf)
}

// operatorAsksRequest asks the CSMS to send req to the station through the
// control contract (ADR 0021), or logs the operator action for a person.
func operatorAsksRequest[P ocpp16json.Payload](
	ctx context.Context,
	state api.State,
	station string,
	action ocpp16json.Action,
	req P,
) error {
	payload, err := ocpp16json.EncodePayload(req)
	if err != nil {
		return fmt.Errorf("ocpp16: operator step: encode %s.req: %w", action, err)
	}

	return operatorAsksPayload(ctx, state, station, string(action), payload)
}

// operatorAsksPayload is [operatorAsksRequest] for a payload that is JSON
// already.
func operatorAsksPayload(
	ctx context.Context,
	state api.State,
	station, action string,
	payload json.RawMessage,
) error {
	return lifecycle.OperatorStep(
		state,
		fmt.Sprintf("ask the CSMS to send %s to station %q with payload %s", action, station, payload),
		func(control api.Controller) error { return control.SendCommand(ctx, station, action, payload) },
	)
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
	dateTime, err := newDateTime(state.Now())
	if err != nil {
		return ocpp16types.DateTime{}, fmt.Errorf("timestamp: %w", err)
	}

	return dateTime, nil
}

// newDateTime returns instant as an OCPP 1.6 dateTime in UTC (sections 3.14
// and 3.15).
func newDateTime(instant time.Time) (ocpp16types.DateTime, error) {
	dateTime, err := ocpp16types.NewDateTime(instant.UTC().Format(time.RFC3339Nano))
	if err != nil {
		return ocpp16types.DateTime{}, fmt.Errorf("dateTime: %w", err)
	}

	return dateTime, nil
}

// equalCiString reports whether two CiString values are equal. OCPP 1.6
// section 2.2 makes CiString values case-insensitive.
func equalCiString(a, b string) bool {
	return strings.EqualFold(a, b)
}
