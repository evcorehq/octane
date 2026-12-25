// SPDX-License-Identifier: MIT

package ocpp201

import (
	"context"
	"fmt"
	"strings"

	ocpp201json "github.com/evcorehq/ocpp201j"

	"github.com/evcorehq/octane/pkg/keywords/api"
	"github.com/evcorehq/octane/pkg/keywords/lifecycle"
)

// stationSends implements:
//
//	station {station:string} sends {action:string}
//	station {station:string} sends {action:string} {payload:any}
//
// It sends a CALL. The next step checks the answer.
func stationSends(ctx context.Context, state api.State, args api.Args) error {
	station, action := args.String("station"), args.String("action")
	call := &pending{station: station, action: action, messageID: nextMessageID(state, action)}

	if err := sendCall(ctx, state, args, call); err != nil {
		return fmt.Errorf("ocpp201: station %q: %s: %w", station, action, err)
	}

	state.Stash(pendingKey, call)
	state.Logf("station %q sent %s (message id %s)", station, action, call.messageID)

	return nil
}

func sendCall(ctx context.Context, state api.State, args api.Args, call *pending) error {
	known, err := checksOf(call.action)
	if err != nil {
		return err
	}

	payload, err := buildPayload(state, args)
	if err != nil {
		return err
	}

	payload, err = known.request(payload)
	if err != nil {
		return err
	}

	messageID, err := ocpp201json.NewMessageId(call.messageID)
	if err != nil {
		return fmt.Errorf("message id: %w", err)
	}

	message, err := ocpp201json.NewCall(messageID, ocpp201json.Action(call.action), payload)
	if err != nil {
		return fmt.Errorf("build CALL: %w", err)
	}

	return send(ctx, state, call.station, message)
}

// csmsAnswers implements:
//
//	the CSMS answers within {timeout:duration}
//	the CSMS answers {payload:any} within {timeout:duration}
//
// It passes when the CSMS answers the last CALL of a station with a CALLRESULT
// whose Payload is a valid response and matches payload.
func csmsAnswers(ctx context.Context, state api.State, args api.Args) error {
	call, err := popPending(state)
	if err != nil {
		return fmt.Errorf("ocpp201: %w", err)
	}

	if err := checkAnswer(ctx, state, args, call); err != nil {
		return fmt.Errorf("ocpp201: station %q: answer to %s: %w", call.station, call.action, err)
	}

	state.Logf("station %q received the answer to %s", call.station, call.action)

	return nil
}

func checkAnswer(ctx context.Context, state api.State, args api.Args, call *pending) error {
	message, err := receiveAnswer(ctx, state, call, args.Duration("timeout"))
	if err != nil {
		return err
	}

	switch message := message.(type) {
	case ocpp201json.CallResult:
		known, err := checksOf(call.action)
		if err != nil {
			return err
		}

		return checkPayload(state, args, call.station, known.response, message.Payload())
	case ocpp201json.CallError:
		return fmt.Errorf("%w: %s: %s", errCallError, message.ErrorCode(), message.ErrorDescription())
	default:
		return fmt.Errorf("%w: got a %s", errWrongAnswer, message.MessageType())
	}
}

// checkPayload checks payload, which the CSMS sent to station, against the message
// definition and against the payload of the step.
func checkPayload(state api.State, args api.Args, station string, valid check, payload []byte) error {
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
func csmsAnswersWithError(ctx context.Context, state api.State, args api.Args) error {
	call, err := popPending(state)
	if err != nil {
		return fmt.Errorf("ocpp201: %w", err)
	}

	message, err := receiveAnswer(ctx, state, call, args.Duration("timeout"))
	if err != nil {
		return fmt.Errorf("ocpp201: station %q: answer to %s: %w", call.station, call.action, err)
	}

	answer, isError := message.(ocpp201json.CallError)
	if !isError {
		return fmt.Errorf(
			"ocpp201: station %q: answer to %s: %w, got a %s",
			call.station, call.action, errNoCallError, message.MessageType(),
		)
	}

	if want := args.String("code"); answer.ErrorCode().String() != want {
		return fmt.Errorf(
			"ocpp201: station %q: answer to %s: %w: %s, want %s",
			call.station, call.action, errNotCallError, answer.ErrorCode(), want,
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
func operatorAsks(ctx context.Context, state api.State, args api.Args) error {
	station, action := args.String("station"), args.String("action")

	known, err := checksOf(action)
	if err != nil {
		return fmt.Errorf("ocpp201: operator step: %w", err)
	}

	payload, err := buildPayload(state, args)
	if err == nil {
		payload, err = known.request(payload)
	}

	if err != nil {
		return fmt.Errorf("ocpp201: operator step: %s: %w", action, err)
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
func csmsSends(ctx context.Context, state api.State, args api.Args) error {
	station, action := args.String("station"), args.String("action")

	call, err := receiveCall(ctx, state, station, args.Duration("timeout"))
	if err == nil {
		err = checkCall(state, args, action, call)
	}

	if err != nil {
		return fmt.Errorf("ocpp201: station %q: %s: %w", station, action, err)
	}

	state.Stash(csmsCallKey(station, action), call)
	state.Logf("station %q received %s (message id %s)", station, action, call.MessageId())

	return nil
}

func checkCall(state api.State, args api.Args, action string, call ocpp201json.Call) error {
	if got := call.Action().String(); got != action {
		return fmt.Errorf("%w: %s", errWrongAction, got)
	}

	known, err := checksOf(action)
	if err != nil {
		return err
	}

	return checkPayload(state, args, args.String("station"), known.request, call.Payload())
}

// stationAnswers implements:
//
//	station {station:string} answers {action:string}
//	station {station:string} answers {action:string} {payload:any}
//
// It answers the last CALL of action that the CSMS sent to the station.
func stationAnswers(ctx context.Context, state api.State, args api.Args) error {
	station, action := args.String("station"), args.String("action")

	if err := sendAnswer(ctx, state, args, station, action); err != nil {
		return fmt.Errorf("ocpp201: station %q: answer to %s: %w", station, action, err)
	}

	state.Logf("station %q answered %s", station, action)

	return nil
}

func sendAnswer(ctx context.Context, state api.State, args api.Args, station, action string) error {
	value, _ := state.Pop(csmsCallKey(station, action))

	call, ok := value.(ocpp201json.Call)
	if !ok {
		return errNoCSMSCall
	}

	known, err := checksOf(action)
	if err != nil {
		return err
	}

	payload, err := buildPayload(state, args)
	if err != nil {
		return err
	}

	payload, err = known.response(payload)
	if err != nil {
		return err
	}

	result, err := ocpp201json.NewCallResult(call.MessageId(), payload)
	if err != nil {
		return fmt.Errorf("build CALLRESULT: %w", err)
	}

	return send(ctx, state, station, result)
}
