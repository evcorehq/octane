// SPDX-License-Identifier: MIT

package ocpp2

import (
	"context"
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
// matches payload. The station has to answer it with a later step.
func (k keywords) csmsSends(ctx context.Context, state api.State, args api.Args) error {
	station, action := args.String("station"), args.String("action")

	call, err := k.receiveCall(ctx, state, station, args.Duration("timeout"))
	if err == nil {
		err = k.checkCall(state, args, action, call)
	}

	if err != nil {
		return fmt.Errorf("station %q: %s: %w", station, action, err)
	}

	state.Stash(csmsCallKey(station, action), call)
	state.Logf("station %q received %s (message id %s)", station, action, call.ID)

	return nil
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
	value, _ := state.Pop(csmsCallKey(station, action))

	call, ok := value.(Frame)
	if !ok {
		return errNoCSMSCall
	}

	known, err := k.message(action)
	if err != nil {
		return err
	}

	payload, err := buildPayload(state, args)
	if err != nil {
		return err
	}

	payload, err = known.Response(payload)
	if err != nil {
		return err
	}

	return k.send(ctx, state, station, Frame{Type: CallResult, ID: call.ID, Action: action, Payload: payload})
}
