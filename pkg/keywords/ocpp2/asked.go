// SPDX-License-Identifier: MIT

package ocpp2

import (
	"context"
	"fmt"

	"github.com/evcorehq/octane/pkg/keywords/api"
	"github.com/evcorehq/octane/pkg/keywords/lifecycle"
)

// askedCalls answers the CALLs of the CSMS that come while an operator asks for a
// CALL of action. It keeps those that an operator asked for, for the step that
// expects them.
type askedCalls struct {
	keywords

	state           api.State
	station, action string
}

// callReader returns the reader of station, or nil when a CALL of the station
// waits for its answer: the next step reads that one.
func (k keywords) callReader(state api.State, station, action string) lifecycle.CallReader {
	value, _ := state.Pop(pendingKey)

	call, isPending := value.(*pending)
	if isPending {
		state.Stash(pendingKey, call)
	}

	if isPending && call.station == station {
		return nil
	}

	return askedCalls{keywords: k, state: state, station: station, action: action}
}

// AnswerHeld implements [lifecycle.CallReader].
func (a askedCalls) AnswerHeld(ctx context.Context) error {
	return a.answerOthers(ctx, func(action string) bool { return isAsked(a.state, a.station, action) })
}

// answerOthers answers the CALLs that the station kept, apart from those of an action
// for which keep is true.
func (a askedCalls) answerOthers(ctx context.Context, keep func(action string) bool) error {
	held := popHeld(a.state, a.station)
	kept := heldCalls{connection: held.connection}

	for len(held.calls) > 0 {
		call := held.calls[0]
		held.calls = held.calls[1:]

		if keep(call.Action) {
			kept.calls = append(kept.calls, call)

			continue
		}

		if err := a.answerUnexpected(ctx, a.state, a.station, call); err != nil {
			return fmt.Errorf("answer to %s: %w", call.Action, err)
		}

		// More can have come while the station sent a report.
		held.calls = append(held.calls, popHeld(a.state, a.station).calls...)
	}

	a.state.Stash(heldKey(a.station), kept)

	return nil
}

// AnswerNext implements [lifecycle.CallReader].
func (a askedCalls) AnswerNext(ctx context.Context) error {
	message, err := a.receive(ctx, a.state, a.station)
	if err != nil {
		return err
	}

	if message.Type != Call {
		return unexpectedAnswer(message)
	}

	if err := a.checkCommand(message); err != nil {
		return err
	}

	if a.asksNow(message.Action) {
		held := popHeld(a.state, a.station)
		held.calls = append(held.calls, message)
		a.state.Stash(heldKey(a.station), held)

		return nil
	}

	// The answer has to go out, also when ctx ends now.
	ctx = context.WithoutCancel(ctx)
	if err := a.answerUnexpected(ctx, a.state, a.station, message); err != nil {
		return err
	}

	// More can have come while the station sent a report, also the CALL that the
	// operator asks for now.
	return a.answerOthers(ctx, a.asksNow)
}

// asksNow reports whether an operator asks for a CALL of action, in this step or in
// an earlier one.
func (a askedCalls) asksNow(action string) bool {
	return action == a.action || isAsked(a.state, a.station, action)
}

// isAsked reports whether an operator asked for a CALL of action that no step has
// seen.
func isAsked(state api.State, station, action string) bool {
	key := askedKey(station, action)

	_, asked := state.Pop(key)
	if asked {
		state.Stash(key, true)
	}

	return asked
}
