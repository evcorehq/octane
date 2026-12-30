// SPDX-License-Identifier: MIT

package ocpp16

import (
	"context"
	"encoding/json"
	"fmt"

	ocpp16json "github.com/evcorehq/ocpp16j"

	"github.com/evcorehq/octane/pkg/keywords/api"
	"github.com/evcorehq/octane/pkg/keywords/lifecycle"
)

// askCommand asks the CSMS to send action to station with payload, through the
// control contract (ADR 0021), or logs the operator action for a person. shown is
// the payload for the log.
func askCommand(
	ctx context.Context,
	state api.State,
	station string,
	action ocpp16json.Action,
	payload json.RawMessage,
	shown string,
) error {
	command := lifecycle.Command{
		Station: station, Version: api.OCPP16, Action: string(action), Payload: payload, Shown: shown, Reader: nil,
	}

	// The next step reads the answer to a CALL of the station.
	if waiting, ok := peek[*pendingInfo](state, pendingKey); !ok || waiting.station != station {
		command.Reader = askedCalls{state: state, station: station, action: action}
	}

	if err := lifecycle.AskCommand(ctx, state, command); err != nil {
		return err //nolint:wrapcheck // the error names the step
	}

	state.Stash(askedKey(station, action), true)

	return nil
}

// askedCalls answers the Calls of the CSMS that come while an operator asks for a
// Call of action. It keeps those that an operator asked for, for the step that
// expects them.
type askedCalls struct {
	state   api.State
	station string
	action  ocpp16json.Action
}

// AnswerHeld implements [lifecycle.CallReader].
func (a askedCalls) AnswerHeld(ctx context.Context) error {
	held := popHeldCalls(a.state, a.station)
	kept := heldCalls{connection: held.connection, calls: nil}

	for _, call := range held.calls {
		if isAsked(a.state, a.station, call.Action()) {
			kept.calls = append(kept.calls, call)

			continue
		}

		if err := answerUnexpected(ctx, a.state, a.station, call); err != nil {
			return err
		}
	}

	a.state.Stash(heldCallsKey(a.station), kept)

	return nil
}

// AnswerNext implements [lifecycle.CallReader].
func (a askedCalls) AnswerNext(ctx context.Context) error {
	connection, err := a.state.Station(a.station)
	if err != nil {
		return fmt.Errorf(stationNotConnectedFormat, a.station, err)
	}

	message, err := readMessage(ctx, a.state, connection, a.station)
	if err != nil {
		return err
	}

	call, isCall := message.(ocpp16json.Call)
	if !isCall {
		return unexpectedAnswer(a.station, message)
	}

	if call.Action() == a.action || isAsked(a.state, a.station, call.Action()) {
		return holdCall(a.state, a.station, call)
	}

	// The answer has to go out, also when ctx ends now.
	return answerUnexpected(context.WithoutCancel(ctx), a.state, a.station, call)
}

// isAsked reports whether an operator asked for a Call of action that no step has
// seen.
func isAsked(state api.State, station string, action ocpp16json.Action) bool {
	_, asked := peek[bool](state, askedKey(station, action))

	return asked
}
