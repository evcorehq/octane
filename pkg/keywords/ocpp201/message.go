// SPDX-License-Identifier: MIT

package ocpp201

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	ocpp201json "github.com/evcorehq/ocpp201j"

	"github.com/evcorehq/octane/pkg/keywords/api"
)

// maxMessageIDAction is the number of characters of the action in a message
// id. A message id has at most 36 characters (Part 4, section 4.1.4).
const maxMessageIDAction = 24

var (
	errWrongAnswer  = errors.New("the answer is for another message id")
	errCallError    = errors.New("the CSMS answered with a CALLERROR")
	errNoCall       = errors.New("want a CALL of the CSMS")
	errWrongAction  = errors.New("the CSMS sent another message")
	errNoPending    = errors.New("no message of a station waits for an answer; send one first")
	errNoCSMSCall   = errors.New("no CALL of the CSMS waits for this answer; expect one first")
	errNoCallError  = errors.New("want a CALLERROR")
	errNotCallError = errors.New("the CALLERROR has another error code")
)

// pending is the CALL of a station that waits for its answer.
type pending struct {
	station   string
	action    string
	messageID string
}

// The keys of the scratch space of a story.
const (
	pendingKey     = "ocpp201:pending"
	counterKey     = "ocpp201:message_counter"
	heldPrefix     = "ocpp201:held_calls:"
	csmsCallPrefix = "ocpp201:csms_call:"
	valuePrefix    = "ocpp201:value:"
)

func valueKey(name string) string { return valuePrefix + name }

func heldKey(station string) string { return heldPrefix + station }

func csmsCallKey(station, action string) string { return csmsCallPrefix + station + ":" + action }

// nextMessageID returns a new message id. A counter makes it, not a random
// source, so the same story always sends the same ids (principle IV).
func nextMessageID(state api.State, action string) string {
	count := 1

	value, _ := state.Pop(counterKey)
	if last, ok := value.(int); ok {
		count += last
	}

	state.Stash(counterKey, count)

	return fmt.Sprintf("octane-%s-%d", strings.ToLower(action[:min(len(action), maxMessageIDAction)]), count)
}

// send writes message on the connection of station.
func send(ctx context.Context, state api.State, station string, message ocpp201json.Message) error {
	connection, err := state.Station(station)
	if err != nil {
		return fmt.Errorf("not connected: %w", err)
	}

	data, err := json.Marshal(message)
	if err != nil {
		return fmt.Errorf("write %s: %w", message.MessageType(), err)
	}

	if err := connection.SendText(ctx, data); err != nil {
		return fmt.Errorf("send %s: %w", message.MessageType(), err)
	}

	return nil
}

// receive waits for the next message of the CSMS on the connection of station.
func receive(ctx context.Context, state api.State, station string) (ocpp201json.Message, error) {
	connection, err := state.Station(station)
	if err != nil {
		return nil, fmt.Errorf("not connected: %w", err)
	}

	data, err := connection.ExpectText(ctx)
	if err != nil {
		return nil, fmt.Errorf("expect a message: %w", err)
	}

	message, err := ocpp201json.Parse(data)
	if err != nil {
		return nil, fmt.Errorf("parse %s: %w", data, err)
	}

	return message, nil
}

// receiveAnswer waits for the CALLRESULT or the CALLERROR that answers call. It
// keeps each CALL that the CSMS sends before.
func receiveAnswer(
	ctx context.Context,
	state api.State,
	call *pending,
	timeout time.Duration,
) (ocpp201json.Message, error) {
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	for {
		message, err := receive(ctx, state, call.station)
		if err != nil {
			return nil, err
		}

		if early, isCall := message.(ocpp201json.Call); isCall {
			held := popHeld(state, call.station)
			state.Stash(heldKey(call.station), append(held, early))
			state.Logf(
				"station %q: the CSMS sent %s before its answer; kept for a later step",
				call.station,
				early.Action(),
			)

			continue
		}

		if got := message.MessageId().String(); got != call.messageID {
			return nil, fmt.Errorf("%w: %q, want %q", errWrongAnswer, got, call.messageID)
		}

		return message, nil
	}
}

// receiveCall returns the oldest CALL that receiveAnswer kept for station, or
// else waits for the next one.
func receiveCall(
	ctx context.Context,
	state api.State,
	station string,
	timeout time.Duration,
) (ocpp201json.Call, error) {
	if held := popHeld(state, station); len(held) > 0 {
		state.Stash(heldKey(station), held[1:])

		return held[0], nil
	}

	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	message, err := receive(ctx, state, station)
	if err != nil {
		return ocpp201json.Call{}, err
	}

	call, isCall := message.(ocpp201json.Call)
	if !isCall {
		return ocpp201json.Call{}, fmt.Errorf("%w, got a %s", errNoCall, message.MessageType())
	}

	return call, nil
}

func popHeld(state api.State, station string) []ocpp201json.Call {
	value, _ := state.Pop(heldKey(station))

	held, ok := value.([]ocpp201json.Call)
	if !ok {
		return nil
	}

	return held
}

// popPending takes the CALL of a station that waits for its answer.
func popPending(state api.State) (*pending, error) {
	value, _ := state.Pop(pendingKey)

	call, ok := value.(*pending)
	if !ok {
		return nil, errNoPending
	}

	return call, nil
}
