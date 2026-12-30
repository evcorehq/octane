// SPDX-License-Identifier: MIT

package ocpp2

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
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

	if err := lifecycle.PauseAfterAnswer(ctx, state, station); err != nil {
		return err //nolint:wrapcheck // the error names the station
	}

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

	if action == actionTransaction {
		keepTransaction(state, station, message.Payload)
	}

	k.endProfiles(state, station, message)

	state.Logf("station %q sent %s (message id %s)", station, action, call.messageID)

	return nil
}

// request returns the CALL or the SEND of call, with the payload of the step.
func (k keywords) request(state api.State, args api.Args, call *pending) (Frame, error) {
	known, err := k.storyMessage(call.action)
	if err != nil {
		return Frame{}, err
	}

	payload, err := validPayload(state, args, known.Request)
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
		if !args.Has("payload") {
			err = breaksAnswerRule(call.action, err)
		}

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
		known, err := k.storyMessage(call.action)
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
		return breaks(sectionValidity, err)
	}

	// JSON allows null for no payload (Part 4, section 4.1.5).
	if string(payload) == "null" {
		payload = []byte("{}")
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
	want := args.String("code")
	if err := k.protocol.CheckErrorCode(want); err != nil {
		return storyMistake(err)
	}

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

	if message.ErrorCode != want {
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

	known, err := k.storyMessage(action)
	if err != nil {
		return fmt.Errorf("operator step: %w", err)
	}

	payload, err := validPayload(state, args, known.Request)
	if err != nil {
		return fmt.Errorf("operator step: %s: %w", action, err)
	}

	err = lifecycle.AskCommand(ctx, state, lifecycle.Command{
		Station: station,
		Version: k.protocol.Version,
		Action:  action,
		Payload: payload,
		Shown:   shown(state, payload),
		Reader:  k.callReader(state, station, action),
	})
	if err != nil {
		return err //nolint:wrapcheck // the error names the step
	}

	state.Stash(askedKey(station, action), true)

	return nil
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
// It passes when the CSMS sends a CALL of action, with a valid request that
// matches payload. The station has to answer it with a later step. A CSMS may send
// any command at any moment, so the station first answers each other CALL by
// itself (ADR 0036). A SetVariables or GetVariables with none of the variables of
// payload is another CALL too.
func (k keywords) csmsSends(ctx context.Context, state api.State, args api.Args) error {
	station, action := args.String("station"), args.String("action")

	if _, err := k.storyMessage(action); err != nil {
		return fmt.Errorf("station %q: %w", station, err)
	}

	ctx, cancel := context.WithTimeout(ctx, args.Duration("timeout"))
	defer cancel()

	var others []string

	for {
		call, err := k.receiveCall(ctx, state, station)
		if err != nil {
			return fmt.Errorf("station %q: %s: %w", station, action, nameAnswered(err, others))
		}

		wrong := k.checkCall(state, args, action, call)
		if wrong == nil {
			state.Pop(askedKey(station, action))
			state.Stash(csmsCallKey(station, action), call)
			state.Logf("station %q received %s (message id %s)", station, action, call.ID)

			return nil
		}

		expected := action
		if call.Action == action && asksOtherVariables(args, call) {
			expected = otherVariables
		}

		answered, err := k.answerReady(ctx, state, station, expected, call)
		if err != nil {
			return fmt.Errorf("station %q: answer to %s: %w", station, call.Action, err)
		}

		if !answered {
			return fmt.Errorf("station %q: %s: %w", station, action, wrong)
		}

		if expected == otherVariables {
			call.Action += " for " + otherVariables
		}

		others = append(others, call.Action)
	}
}

// otherVariables is the action that a step expects when a CALL of the same action
// has none of its variables. No CALL has this name.
const otherVariables = "other variables"

// variableRequest is what a SetVariables or a GetVariables asks for. A CSMS also
// sends both for its own needs, for example after a boot.
type variableRequest struct {
	Get variableItems `json:"getVariableData"`
	Set variableItems `json:"setVariableData"`
}

// variableItems are the elements of a [variableRequest], without the markers of
// a list, "<each>" and "<none>". An element that a story replaces with another
// expectation, such as "<any>", fits each variable.
type variableItems []variableItem

// UnmarshalJSON implements [json.Unmarshaler].
func (items *variableItems) UnmarshalJSON(data []byte) error {
	var elements []json.RawMessage

	if err := json.Unmarshal(data, &elements); err != nil {
		return fmt.Errorf("read the variables: %w", err)
	}

	for _, element := range elements {
		var (
			item   variableItem
			marker string
		)

		if json.Unmarshal(element, &marker) != nil {
			if err := json.Unmarshal(element, &item); err != nil {
				return fmt.Errorf("read a variable: %w", err)
			}
		}

		if marker == "<each>" || marker == "<none>" {
			continue
		}

		*items = append(*items, item)
	}

	return nil
}

// variableItem is an element of a [variableRequest].
type variableItem struct {
	Component named `json:"component"`
	Variable  named `json:"variable"`
}

// named is a component or a variable. Only a component has an EVSE.
type named struct {
	Name string          `json:"name"`
	EVSE json.RawMessage `json:"evse"`
}

// evseID returns the id of the EVSE, or "" without one. In a story, the EVSE or
// its id can also be an expectation, which has no id.
func (want named) evseID() json.Number {
	var evse struct {
		ID json.Number `json:"id"`
	}

	if json.Unmarshal(want.EVSE, &evse) != nil {
		return ""
	}

	return evse.ID
}

// fits reports whether got can be the name that a story asks for, on the EVSE
// that it asks for. What the story leaves out fits everything, and so does an
// expectation such as "<any>". Names have no upper and lower case.
func (want named) fits(got named) bool {
	evse := want.evseID()

	return (want.Name == "" || strings.HasPrefix(want.Name, "<") || strings.EqualFold(want.Name, got.Name)) &&
		(evse == "" || equalNumbers(evse, got.evseID()))
}

// sameVariable reports whether both items can name the same variable.
func (want variableItem) sameVariable(got variableItem) bool {
	return want.Component.fits(got.Component) && want.Variable.fits(got.Variable)
}

// asksOtherVariables reports whether call has none of the variables that the step
// names. The CSMS then did not mean it as the answer to the operator.
func asksOtherVariables(args api.Args, call Frame) bool {
	var want, got variableRequest

	if !args.Has("payload") || json.Unmarshal([]byte(args.String("payload")), &want) != nil ||
		json.Unmarshal(call.Payload, &got) != nil {
		return false
	}

	items := slices.Concat(got.Get, got.Set)
	wanted := slices.Concat(want.Get, want.Set)

	return len(wanted) > 0 && len(items) > 0 && !slices.ContainsFunc(wanted, func(item variableItem) bool {
		return slices.ContainsFunc(items, item.sameVariable)
	})
}

// stationReadyToAnswer implements:
//
//	station {station:string} is ready to answer {action:string} {payload:any}
//
// From now on the station gives this answer to each CALL of action that no step
// expects, in place of the one of [harmlessAnswer].
func (k keywords) stationReadyToAnswer(_ context.Context, state api.State, args api.Args) error {
	station, action := args.String("station"), args.String("action")

	payload, err := k.answerPayload(state, args, action)
	if err != nil {
		return fmt.Errorf("station %q: answer to %s: %w", station, action, err)
	}

	state.Stash(readyKey(station, action), payload)

	return nil
}

// answerReady answers call, which no step expects: with the answer that the story
// gave the station, or else with [harmlessAnswer]. The step waits for the action
// expected, or for silence when it is empty.
//
// It reports false when the step has to fail: the payload of the expected action
// is wrong, the CSMS breaks a silence, or a CSMS does not send action to a station.
func (k keywords) answerReady(
	ctx context.Context, state api.State, station, expected string, call Frame,
) (bool, error) {
	_, isReady := readyAnswer(state, station, call.Action)
	if !isReady && call.Action == expected {
		return false, nil
	}

	if err := k.checkCommand(call); err != nil {
		return false, err
	}

	if !isReady && expected == "" && !isBackground(call.Action) {
		return false, nil
	}

	return true, k.answerUnexpected(ctx, state, station, call)
}

// answerUnexpected answers call, a valid one that no step expects.
func (k keywords) answerUnexpected(ctx context.Context, state api.State, station string, call Frame) error {
	payload, isReady := readyAnswer(state, station, call.Action)

	var (
		reports []profileReport
		err     error
	)

	switch {
	case isReady:
	case call.Action == "GetTransactionStatus":
		payload, err = transactionStatus(state, station, call.Payload)
	case call.Action == "GetChargingProfiles":
		payload = json.RawMessage(`{"status":"NoProfiles"}`)

		if reports, err = profileReports(state, station, call.Payload); len(reports) > 0 {
			payload = json.RawMessage(`{"status":"Accepted"}`)
		}
	default:
		payload, err = harmlessAnswer(call.Action, call.Payload)
	}

	if err == nil {
		err = k.send(ctx, state, station, Frame{Type: CallResult, ID: call.ID, Action: call.Action, Payload: payload})
	}

	if err != nil {
		return err
	}

	state.Logf("station %q answered %s, which no step expected, with %s", station, call.Action, payload)
	keepProfiles(state, station, call, payload)

	return k.sendReports(ctx, state, station, reports)
}

// readyAnswer returns the answer that the story gave station for action.
func readyAnswer(state api.State, station, action string) (json.RawMessage, bool) {
	key := readyKey(station, action)
	value, _ := state.Pop(key)

	ready, isReady := value.(json.RawMessage)
	if isReady {
		state.Stash(key, ready)
	}

	return ready, isReady
}

func (k keywords) checkCall(state api.State, args api.Args, action string, call Frame) error {
	if call.Action != action {
		return fmt.Errorf("%w: %s", errWrongAction, call.Action)
	}

	known, err := k.storyMessage(action)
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
			// The answer can come after the silence, when the CSMS sends at its end.
			answered, err = k.answerReady(ctx, state, station, "", message)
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

	lifecycle.Answered(state, station)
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

	err = k.send(ctx, state, station, Frame{Type: CallResult, ID: call.ID, Action: action, Payload: payload})
	if err == nil {
		keepProfiles(state, station, call, payload)
	}

	return err
}

// answerPayload returns the payload of the step as a valid response to action.
func (k keywords) answerPayload(state api.State, args api.Args, action string) (json.RawMessage, error) {
	known, err := k.storyMessage(action)
	if err != nil {
		return nil, err
	}

	if known.Response == nil {
		return nil, storyMistake(fmt.Errorf("%w: %s", errNoResponse, action))
	}

	return validPayload(state, args, known.Response)
}

// stationAnswersWithError implements:
//
//	station {station:string} answers {action:string} with error {code:string}
//
// It answers the last CALL of action that the CSMS sent to the station with a
// CALLERROR that has the error code (Part 4, section 4.3).
func (k keywords) stationAnswersWithError(ctx context.Context, state api.State, args api.Args) error {
	station, action, code := args.String("station"), args.String("action"), args.String("code")

	if err := k.protocol.CheckErrorCode(code); err != nil {
		return fmt.Errorf("station %q: answer to %s: %w", station, action, storyMistake(err))
	}

	call, err := popCSMSCall(state, station, action)
	if err == nil {
		err = k.send(ctx, state, station, Frame{Type: CallError, ID: call.ID, ErrorCode: code})
	}

	if err != nil {
		return fmt.Errorf("station %q: answer to %s: %w", station, action, err)
	}

	lifecycle.Answered(state, station)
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
