// SPDX-License-Identifier: MIT

package ocpp2

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/evcorehq/octane/pkg/internal/redact"
	"github.com/evcorehq/octane/pkg/keywords/api"
)

const (
	// maxMessageIDAction is the number of characters of the action in a message
	// id. A message id has at most 36 characters (Part 4, section 4.1.4). It
	// leaves room for the prefix, the time and a counter of four digits.
	maxMessageIDAction = 13

	// messageIDBase is the base of the time in a message id.
	messageIDBase = 36
)

var (
	errWrongAnswer  = errors.New("the answer is for another message id")
	errCallError    = errors.New("the CSMS answered with a CALLERROR")
	errRefused      = errors.New("the CSMS refused an answer of the station with a CALLRESULTERROR")
	errNoCall       = errors.New("want a CALL of the CSMS")
	errWrongAction  = errors.New("the CSMS sent another message")
	errNoPending    = api.MissingStepError("no message of a station waits for an answer; send one first")
	errNoCSMSCall   = api.MissingStepError("no CALL of the CSMS waits for this answer; expect one first")
	errNoCallError  = errors.New("want a CALLERROR")
	errNotSilent    = errors.New("want no message of the CSMS, got")
	errRepeatedID   = errors.New("the CSMS used the message id for another message before")
	errNotCallError = errors.New("the CALLERROR has another error code")
)

// The sections of Part 4 with a rule for each message, and the rule of Part 2
// about a request that is not valid.
const (
	sectionMessageID      = "Part 4 section 4.1.4"
	sectionValidity       = "Part 4 section 4.1.7"
	sectionFrame          = "Part 4 section 4.2"
	sectionResult         = "Part 4 section 4.2.2"
	requirementCallErrors = "FR.03"
)

// breaks returns err with the requirement that the CSMS broke.
func breaks(requirement string, err error) error {
	return &api.RequirementError{Requirement: requirement, Err: err}
}

// answerRule returns the requirement of Part 2 that the CSMS answers action, or
// "" when only Part 4 says so.
func answerRule(action string) string {
	switch action {
	case "ClosePeriodicEventStream":
		return "N13.FR.02"
	case "MeterValues":
		return "J01.FR.18"
	case "NotifyEvent":
		return "N07.FR.03"
	case "NotifyPriorityCharging":
		return "K21.FR.09"
	case "SecurityEventNotification":
		return "A04.FR.03"
	case actionTransaction:
		return "J02.FR.19"
	default:
		return ""
	}
}

// breaksAnswerRule returns err with the requirement that the CSMS answers
// action, unless err already names a requirement.
func breaksAnswerRule(action string, err error) error {
	rule := answerRule(action)

	var broken *api.RequirementError
	if rule == "" || errors.As(err, &broken) {
		return err
	}

	return breaks(rule, err)
}

// pending is the CALL of a station that waits for its answer.
type pending struct {
	station   string
	action    string
	messageID string
}

// The keys of the scratch space of a story.
const (
	pendingKey     = "ocpp2:pending"
	counterKey     = "ocpp2:message_counter"
	usedIDsPrefix  = "ocpp2:used_ids:"
	heldPrefix     = "ocpp2:held_calls:"
	readyPrefix    = "ocpp2:ready_answer:"
	csmsCallPrefix = "ocpp2:csms_call:"
	valuePrefix    = "ocpp2:value:"
	askedPrefix    = "ocpp2:asked:"
	ongoingPrefix  = "ocpp2:ongoing:"
	profilesPrefix = "ocpp2:profiles:"
)

func valueKey(name string) string { return valuePrefix + name }

func usedIDsKey(station string) string { return usedIDsPrefix + station }

func heldKey(station string) string { return heldPrefix + station }

// ongoingKey ignores the case of a transaction id, which is an identifierString.
func ongoingKey(station, transaction string) string {
	return ongoingPrefix + station + ":" + strings.ToLower(transaction)
}

func profilesKey(station string) string { return profilesPrefix + station }

func askedKey(station, action string) string { return askedPrefix + station + ":" + action }

func csmsCallKey(station, action string) string { return csmsCallPrefix + station + ":" + action }

func readyKey(station, action string) string { return readyPrefix + station + ":" + action }

// nextMessageID returns a new message id. It must differ from each one that the
// station sent before on any connection (Part 4, section 4.1.4), also in an earlier
// story or run, so it holds the time of the clock of the story (principle IV).
func nextMessageID(state api.State, action string) string {
	count := 1

	value, _ := state.Pop(counterKey)
	if last, ok := value.(int); ok {
		count += last
	}

	state.Stash(counterKey, count)

	return fmt.Sprintf(
		"octane-%s-%s-%d",
		strings.ToLower(action[:min(len(action), maxMessageIDAction)]),
		strconv.FormatInt(state.Now().UnixMicro(), messageIDBase),
		count,
	)
}

// send writes message on the connection of station.
func (k keywords) send(ctx context.Context, state api.State, station string, message Frame) error {
	connection, err := state.Station(station)
	if err != nil {
		return fmt.Errorf("not connected: %w", err)
	}

	data, err := k.protocol.Write(message)
	if err != nil {
		return fmt.Errorf("write %s: %w", message.Type, err)
	}

	if err := connection.SendText(ctx, data); err != nil {
		return fmt.Errorf("send %s: %w", message.Type, err)
	}

	return nil
}

// receive waits for the next message of the CSMS on the connection of station.
func (k keywords) receive(ctx context.Context, state api.State, station string) (Frame, error) {
	connection, err := state.Station(station)
	if err != nil {
		return Frame{}, fmt.Errorf("not connected: %w", err)
	}

	data, err := connection.ExpectText(ctx)
	if err != nil {
		return Frame{}, fmt.Errorf("expect a message: %w", err)
	}

	message, err := k.protocol.Parse(data)
	if err != nil {
		return Frame{}, breaks(sectionFrame, fmt.Errorf("parse %s: %w", redact.Frame(data), err))
	}

	if message.Type == Call {
		if err := checkNewID(state, station, message); err != nil {
			return Frame{}, err
		}
	}

	return message, nil
}

// checkNewID returns an error when the CSMS used the message id of call for another
// message to the station before, on any connection. A retried message may have the
// id of the first one.
func checkNewID(state api.State, station string, call Frame) error {
	key := usedIDsKey(station)
	value, _ := state.Pop(key)

	used, ok := value.(map[string]string)
	if !ok {
		used = map[string]string{}
	}

	content := call.Action + " " + string(call.Payload)
	earlier, repeated := used[call.ID]
	used[call.ID] = content

	state.Stash(key, used)

	if repeated && earlier != content {
		return breaks(sectionMessageID, fmt.Errorf("%w: %q of %s", errRepeatedID, call.ID, call.Action))
	}

	return nil
}

// checkCommand returns an error for a CALL that breaks its message definition, or
// that a CSMS does not send to a station (ADR 0036).
func (k keywords) checkCommand(call Frame) error {
	known, err := k.message(call.Action)
	if err != nil {
		return breaks(sectionValidity, err)
	}

	if _, err := known.Request(call.Payload); err != nil {
		return breaks(sectionValidity, fmt.Errorf("the CSMS sent a message that is not valid: %w", err))
	}

	answer, err := harmlessAnswer(call.Action, call.Payload)
	if err == nil && answer == nil {
		err = breaks(sectionValidity, fmt.Errorf("%w: only a station sends %s", errWrongAction, call.Action))
	}

	return err
}

// receiveAnswer waits for the CALLRESULT or the CALLERROR that answers call. It
// keeps each CALL that the CSMS sends before.
func (k keywords) receiveAnswer(
	ctx context.Context,
	state api.State,
	call *pending,
	timeout time.Duration,
) (Frame, error) {
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	for {
		message, err := k.receive(ctx, state, call.station)
		if err != nil {
			return Frame{}, err
		}

		if message.Type == Call {
			// Perhaps no later step reads the CALL.
			if err := k.checkCommand(message); err != nil {
				return Frame{}, err
			}

			held := popHeld(state, call.station)
			held.calls = append(held.calls, message)
			state.Stash(heldKey(call.station), held)
			state.Logf(
				"station %q: the CSMS sent %s before its answer; kept for a later step",
				call.station,
				message.Action,
			)

			continue
		}

		if message.Type == CallResultError {
			return Frame{}, unexpectedAnswer(message)
		}

		if message.ID != call.messageID {
			err := fmt.Errorf("%w: %q, want %q", errWrongAnswer, message.ID, call.messageID)

			return Frame{}, breaks(sectionMessageID, err)
		}

		return message, nil
	}
}

// receiveCall returns the oldest CALL that receiveAnswer kept for station, or
// else waits for the next one.
func (k keywords) receiveCall(ctx context.Context, state api.State, station string) (Frame, error) {
	message, err := k.nextMessage(ctx, state, station)
	if err != nil {
		return Frame{}, err
	}

	if message.Type != Call {
		return Frame{}, unexpectedAnswer(message)
	}

	return message, nil
}

// unexpectedAnswer returns the error for message, which is no CALL and which
// answers no CALL of a station.
func unexpectedAnswer(message Frame) error {
	// It has the id of the answer that it refuses (OCPP 2.1 Part 4, section
	// 4.1.4).
	if message.Type == CallResultError {
		return fmt.Errorf("%w: %s: %s", errRefused, message.ErrorCode, message.ErrorDescription)
	}

	return breaks(sectionMessageID, fmt.Errorf("%w, got a %s", errNoCall, message.Type))
}

// nextMessage returns the oldest CALL that receiveAnswer kept for station, or
// else waits for the next message.
func (k keywords) nextMessage(ctx context.Context, state api.State, station string) (Frame, error) {
	if held := popHeld(state, station); len(held.calls) > 0 {
		first := held.calls[0]
		held.calls = held.calls[1:]
		state.Stash(heldKey(station), held)

		return first, nil
	}

	return k.receive(ctx, state, station)
}

// heldCalls holds the CALLs that receiveAnswer kept. They belong to the
// connection on which they came.
type heldCalls struct {
	connection api.StationValue
	calls      []Frame
}

// popHeld takes the CALLs that came on the connection that station has now.
func popHeld(state api.State, station string) heldCalls {
	value, _ := state.Pop(heldKey(station))

	connection, err := state.Station(station)
	if err != nil {
		return heldCalls{} // the next use of the connection says so
	}

	if held, ok := value.(heldCalls); ok && held.connection == connection {
		return held
	}

	return heldCalls{connection: connection}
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
