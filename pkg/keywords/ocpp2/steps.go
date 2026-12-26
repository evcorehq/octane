// SPDX-License-Identifier: MIT

package ocpp2

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/evcorehq/octane/pkg/keywords/api"
	"github.com/evcorehq/octane/pkg/keywords/lifecycle"
)

// stationSends implements:
//
//	station {station:string} sends {action:string}
//	station {station:string} sends {action:string} {payload:any}
//
// It sends a CALL, and the next step checks the answer. It sends a SEND when
// the message has no response: the CSMS does not answer it (OCPP 2.1 Part 4,
// section 4.2.5).
func (k keywords) stationSends(ctx context.Context, state api.State, args api.Args) error {
	station, action := args.String("station"), args.String("action")
	call := &pending{station: station, action: action, messageID: nextMessageID(state, action)}

	message, err := k.request(state, args, call)
	if err == nil {
		err = k.send(ctx, state, station, message)
	}

	if err != nil {
		return fmt.Errorf("station %q: %s: %w", station, action, err)
	}

	if message.Type == Call {
		state.Stash(pendingKey, call)
	}

	state.Logf("station %q sent %s (message id %s)", station, action, call.messageID)

	return nil
}

// request returns the CALL or the SEND of call, with the payload of the step.
func (k keywords) request(state api.State, args api.Args, call *pending) (Frame, error) {
	known, err := k.message(call.action)
	if err != nil {
		return Frame{}, err
	}

	payload, err := buildPayload(state, args)
	if err != nil {
		return Frame{}, err
	}

	payload, err = known.Request(payload)
	if err != nil {
		return Frame{}, err
	}

	message := Frame{Type: Call, ID: call.messageID, Action: call.action, Payload: payload}
	if known.Response == nil {
		message.Type = Send
	}

	return message, nil
}

// csmsAnswers implements:
//
//	the CSMS answers within {timeout:duration}
//	the CSMS answers {payload:any} within {timeout:duration}
//
// It passes when the CSMS answers the last CALL of a station with a CALLRESULT
// whose Payload is a valid response and matches payload.
func (k keywords) csmsAnswers(ctx context.Context, state api.State, args api.Args) error {
	call, err := popPending(state)
	if err != nil {
		return err
	}

	if err := k.checkAnswer(ctx, state, args, call); err != nil {
		return fmt.Errorf("station %q: answer to %s: %w", call.station, call.action, err)
	}

	state.Logf("station %q received the answer to %s", call.station, call.action)

	return nil
}

func (k keywords) checkAnswer(ctx context.Context, state api.State, args api.Args, call *pending) error {
	message, err := k.receiveAnswer(ctx, state, call, args.Duration("timeout"))
	if err != nil {
		return err
	}

	switch message.Type { //nolint:exhaustive // the others are no answer
	case CallResult:
		known, err := k.message(call.action)
		if err != nil {
			return err
		}

		return checkPayload(state, args, call.station, known.Response, message.Payload)
	case CallError:
		return fmt.Errorf("%w: %s: %s", errCallError, message.ErrorCode, message.ErrorDescription)
	default:
		return fmt.Errorf("%w: got a %s", errWrongAnswer, message.Type)
	}
}

// checkPayload checks payload, which the CSMS sent to station, against the message
// definition and against the payload of the step.
func checkPayload(state api.State, args api.Args, station string, valid Check, payload []byte) error {
	want, err := readPayload(args)
	if err != nil {
		return err
	}

	if _, err := valid(payload); err != nil {
		return err
	}

	got, err := readObject(payload)
	if err != nil {
		return err
	}

	return match(state, station, want, got)
}

// csmsAnswersWithError implements:
//
//	the CSMS answers with error {code:string} within {timeout:duration}
//
// It passes when the CSMS answers the last CALL of a station with a CALLERROR
// that has the error code (Part 4, section 4.3).
func (k keywords) csmsAnswersWithError(ctx context.Context, state api.State, args api.Args) error {
	call, err := popPending(state)
	if err != nil {
		return err
	}

	message, err := k.receiveAnswer(ctx, state, call, args.Duration("timeout"))
	if err != nil {
		return fmt.Errorf("station %q: answer to %s: %w", call.station, call.action, err)
	}

	if message.Type != CallError {
		return fmt.Errorf(
			"station %q: answer to %s: %w, got a %s",
			call.station, call.action, errNoCallError, message.Type,
		)
	}

	if want := args.String("code"); message.ErrorCode != want {
		return fmt.Errorf(
			"station %q: answer to %s: %w: %s, want %s",
			call.station, call.action, errNotCallError, message.ErrorCode, want,
		)
	}

	return nil
}

// operatorAsks implements:
//
//	the operator asks the CSMS to send {action:string} to station {station:string}
//	the operator asks the CSMS to send {action:string} {payload:any} to station {station:string}
//
// With a control endpoint it asks the CSMS through the control contract (ADR
// 0021). Without one it logs the operator action for a person. The next step
// checks the CALL on the wire.
func (k keywords) operatorAsks(ctx context.Context, state api.State, args api.Args) error {
	station, action := args.String("station"), args.String("action")

	known, err := k.message(action)
	if err != nil {
		return fmt.Errorf("operator step: %w", err)
	}

	payload, err := buildPayload(state, args)
	if err == nil {
		payload, err = known.Request(payload)
	}

	if err != nil {
		return fmt.Errorf("operator step: %s: %w", action, err)
	}

	return lifecycle.OperatorStep( //nolint:wrapcheck // the error names the step
		state,
		fmt.Sprintf("ask the CSMS to send %s to station %q with payload %s", action, station, shown(state, payload)),
		func(control api.Controller) error { return control.SendCommand(ctx, station, action, payload) },
	)
}

// shown returns payload for the log, without the new password of the run.
func shown(state api.State, payload []byte) string {
	text := string(payload)

	password := state.Security().NextPassword()
	if password == "" {
		return text
	}

	return strings.ReplaceAll(text, password, "***")
}

// csmsSends implements:
//
//	the CSMS sends {action:string} to station {station:string} within {timeout:duration}
//	the CSMS sends {action:string} {payload:any} to station {station:string} within {timeout:duration}
//
// It passes when the next CALL of the CSMS is action, with a valid request that
// matches payload. The station has to answer it with a later step. The station
// first answers each other CALL that it is ready to answer.
func (k keywords) csmsSends(ctx context.Context, state api.State, args api.Args) error {
	station, action := args.String("station"), args.String("action")

	ctx, cancel := context.WithTimeout(ctx, args.Duration("timeout"))
	defer cancel()

	for {
		call, err := k.receiveCall(ctx, state, station)
		if err != nil {
			return fmt.Errorf("station %q: %s: %w", station, action, err)
		}

		wrong := k.checkCall(state, args, action, call)
		if wrong == nil {
			state.Stash(csmsCallKey(station, action), call)
			state.Logf("station %q received %s (message id %s)", station, action, call.ID)

			return nil
		}

		answered, err := k.answerReady(ctx, state, station, action, call)
		if err != nil {
			return fmt.Errorf("station %q: answer to %s: %w", station, call.Action, err)
		}

		if !answered {
			return fmt.Errorf("station %q: %s: %w", station, action, wrong)
		}
	}
}

// stationReadyToAnswer implements:
//
//	station {station:string} is ready to answer {action:string} {payload:any}
//
// From now on the station answers each CALL of action that no step expects. A
// CSMS may ask a station for information at any moment, and a step that waits
// for another CALL must not fail because of it.
func (k keywords) stationReadyToAnswer(_ context.Context, state api.State, args api.Args) error {
	station, action := args.String("station"), args.String("action")

	payload, err := k.answerPayload(state, args, action)
	if err != nil {
		return fmt.Errorf("station %q: answer to %s: %w", station, action, err)
	}

	state.Stash(readyKey(station, action), payload)

	return nil
}

// usualAnswer returns the answer of every station to a CALL that a CSMS may send
// at any moment: the cost of a running transaction, or a question about the
// station. It says that the station has nothing to tell. It returns nil for any
// other action.
func usualAnswer(action string) json.RawMessage {
	switch action {
	case "CostUpdated":
		return json.RawMessage(`{}`)
	case "GetBaseReport":
		return json.RawMessage(`{"status":"Rejected"}`)
	case "GetChargingProfiles":
		return json.RawMessage(`{"status":"NoProfiles"}`)
	case "GetDisplayMessages":
		return json.RawMessage(`{"status":"Unknown"}`)
	default:
		return nil
	}
}

// answerReady answers call when the station is ready to answer its action. It
// reports false when it is not. The step waits for the action expected, or for
// none when it is empty.
//
// Each station is ready to answer the actions of [usualAnswer], unless the step
// waits for that action: then the payload is wrong, and the step has to say so.
func (k keywords) answerReady(
	ctx context.Context, state api.State, station, expected string, call Frame,
) (bool, error) {
	key := readyKey(station, call.Action)
	value, _ := state.Pop(key)

	payload, ok := value.(json.RawMessage)

	switch {
	case ok:
		state.Stash(key, payload)
	case call.Action == expected:
		return false, nil
	default:
		payload = usualAnswer(call.Action)
	}

	if payload == nil {
		return false, nil
	}

	err := k.send(ctx, state, station, Frame{Type: CallResult, ID: call.ID, Action: call.Action, Payload: payload})
	if err != nil {
		return false, err
	}

	state.Logf("station %q answered %s, which no step expected", station, call.Action)

	return true, nil
}

func (k keywords) checkCall(state api.State, args api.Args, action string, call Frame) error {
	if call.Action != action {
		return fmt.Errorf("%w: %s", errWrongAction, call.Action)
	}

	known, err := k.message(action)
	if err != nil {
		return err
	}

	return checkPayload(state, args, args.String("station"), known.Request, call.Payload)
}

// csmsSendsNothing implements:
//
//	the CSMS sends nothing to station {station:string} for {duration:duration}
//
// It passes when no message of the CSMS arrives in that time: for example no
// answer to a SEND, or no CALL that a use case forbids. A CALL that the station is
// ready to answer does not count.
func (k keywords) csmsSendsNothing(ctx context.Context, state api.State, args api.Args) error {
	station := args.String("station")

	quiet, cancel := context.WithTimeout(ctx, args.Duration("duration"))
	defer cancel()

	for {
		message, err := k.nextMessage(quiet, state, station)
		if errors.Is(err, context.DeadlineExceeded) && ctx.Err() == nil {
			return nil
		}

		answered := false
		if err == nil && message.Type == Call {
			answered, err = k.answerReady(quiet, state, station, "", message)
		}

		if err != nil {
			return fmt.Errorf("station %q: %w", station, err)
		}

		if !answered {
			return fmt.Errorf("station %q: %w: %s %s", station, errNotSilent, message.Type, message.Action)
		}
	}
}

// stationAnswers implements:
//
//	station {station:string} answers {action:string}
//	station {station:string} answers {action:string} {payload:any}
//
// It answers the last CALL of action that the CSMS sent to the station.
func (k keywords) stationAnswers(ctx context.Context, state api.State, args api.Args) error {
	station, action := args.String("station"), args.String("action")

	if err := k.sendAnswer(ctx, state, args, station, action); err != nil {
		return fmt.Errorf("station %q: answer to %s: %w", station, action, err)
	}

	state.Logf("station %q answered %s", station, action)

	return nil
}

func (k keywords) sendAnswer(ctx context.Context, state api.State, args api.Args, station, action string) error {
	call, err := popCSMSCall(state, station, action)
	if err != nil {
		return err
	}

	payload, err := k.answerPayload(state, args, action)
	if err != nil {
		return err
	}

	return k.send(ctx, state, station, Frame{Type: CallResult, ID: call.ID, Action: action, Payload: payload})
}

// answerPayload returns the payload of the step as a valid response to action.
func (k keywords) answerPayload(state api.State, args api.Args, action string) (json.RawMessage, error) {
	known, err := k.message(action)
	if err != nil {
		return nil, err
	}

	payload, err := buildPayload(state, args)
	if err != nil {
		return nil, err
	}

	return known.Response(payload)
}

// stationAnswersWithError implements:
//
//	station {station:string} answers {action:string} with error {code:string}
//
// It answers the last CALL of action that the CSMS sent to the station with a
// CALLERROR that has the error code (Part 4, section 4.3).
func (k keywords) stationAnswersWithError(ctx context.Context, state api.State, args api.Args) error {
	station, action, code := args.String("station"), args.String("action"), args.String("code")

	call, err := popCSMSCall(state, station, action)
	if err == nil {
		err = k.send(ctx, state, station, Frame{Type: CallError, ID: call.ID, ErrorCode: code})
	}

	if err != nil {
		return fmt.Errorf("station %q: answer to %s: %w", station, action, err)
	}

	state.Logf("station %q answered %s with the error %s", station, action, code)

	return nil
}

// popCSMSCall takes the CALL of action that waits for the answer of station.
func popCSMSCall(state api.State, station, action string) (Frame, error) {
	value, _ := state.Pop(csmsCallKey(station, action))

	call, ok := value.(Frame)
	if !ok {
		return Frame{}, errNoCSMSCall
	}

	return call, nil
}
