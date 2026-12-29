// SPDX-License-Identifier: MIT

package lifecycle

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/evcorehq/octane/pkg/keywords/api"
)

const (
	// maxAsks is the number of times that an operator asks for one command.
	maxAsks = 3
	// refusalGrace is the time that the station reads on after a refusal, for the
	// CALL that explains it.
	refusalGrace = 200 * time.Millisecond
	// answerPause is the time that a CSMS gets to read an answer of the station.
	answerPause = time.Second
)

// Command is a command that an operator asks the CSMS to send to a station.
type Command struct {
	Station string
	// Version is the OCPP version of the story.
	Version api.OCPPVersion
	Action  string
	Payload json.RawMessage
	// Shown is the payload for the log, without a password.
	Shown string
	// Reader reads what the CSMS sends while the operator asks. Nil means that the
	// station does not read.
	Reader CallReader
}

// CallReader answers the CALLs of the CSMS that no step expects.
type CallReader interface {
	// AnswerHeld answers the CALLs that came before.
	AnswerHeld(ctx context.Context) error
	// AnswerNext waits for the next message until ctx ends, and answers it or
	// keeps it for a later step.
	AnswerNext(ctx context.Context) error
}

// AskCommand asks the CSMS to send command, through the control contract (ADR
// 0021), or logs what a person must do.
//
// A CSMS sends no CALL while an earlier one to the same station has no answer
// (OCPP-J 1.6 section 4.1.1, and Part 4 section 4.1.1 of OCPP 2.x). So the station
// answers what the CSMS sends before and while the operator asks. The operator asks
// again after a refusal, because the CSMS may have refused before it read such an
// answer (ADR 0036).
func AskCommand(ctx context.Context, state api.State, command Command) error {
	station := StationID(state, command.Station)
	what := fmt.Sprintf("ask the CSMS to send %s to station %q with payload %s", command.Action, station, command.Shown)

	return OperatorStep(state, what, func(control api.Controller) error {
		ask := func() error {
			return control.SendCommand(ctx, station, api.Command{
				OCPPVersion: command.Version.String(), Action: command.Action, Payload: command.Payload,
			})
		}

		if err := PauseAfterAnswer(ctx, state, command.Station); err != nil {
			return err
		}

		connection, err := state.Station(command.Station)
		if err != nil || command.Reader == nil {
			return ask()
		}

		var refusal error

		for range maxAsks {
			refusal, err = askAndRead(ctx, command.Reader, connection, ask)
			if err != nil || !isRefusal(refusal) {
				break
			}
		}

		return errors.Join(err, refusal)
	})
}

// Answered notes that a step made station answer a command of the CSMS, for
// [PauseAfterAnswer].
func Answered(state api.State, station string) {
	state.Stash(answeredKey(station), state.Now())
}

// PauseAfterAnswer waits until the last answer of station is answerPause old,
// before the operator asks for a command or the station sends a message. A CSMS
// gives no sign that it has read an answer, and what follows can depend on it:
// for example, a report belongs to the request that the station answered. In the
// field no operator and no station goes on within milliseconds (ADR 0036).
func PauseAfterAnswer(ctx context.Context, state api.State, station string) error {
	value, _ := state.Pop(answeredKey(station))

	answered, ok := value.(time.Time)
	if !ok || answered.IsZero() {
		return nil
	}

	pause := answerPause - state.Now().Sub(answered)
	if pause <= 0 {
		return nil
	}

	if err := state.Sleep(ctx, pause); err != nil {
		// A step of the Teardown still waits for the rest of the pause.
		state.Stash(answeredKey(station), answered)

		return fmt.Errorf("lifecycle: station %q: pause after an answer: %w", station, err)
	}

	return nil
}

func answeredKey(station string) string {
	return "lifecycle:answered:" + station
}

// askAndRead runs ask, while reader answers the CSMS. asked is the error of ask,
// and read the one about a message of the CSMS.
func askAndRead(
	ctx context.Context, reader CallReader, connection api.StationValue, ask func() error,
) (asked, read error) {
	if err := reader.AnswerHeld(ctx); err != nil {
		return nil, err //nolint:wrapcheck // the callers name the station
	}

	reading, stop := context.WithCancel(ctx)
	defer stop()

	result := make(chan error, 1)

	go func() {
		err := ask()
		result <- err

		if isRefusal(err) {
			time.AfterFunc(refusalGrace, stop)
		} else {
			stop()
		}
	}()

	read = readUntil(reading, reader, connection)

	return <-result, read
}

// readUntil lets reader read until ctx ends. A closed connection is no error here:
// a later step finds it.
func readUntil(ctx context.Context, reader CallReader, connection api.StationValue) error {
	for {
		err := reader.AnswerNext(ctx)

		switch {
		case err == nil:
		case ctx.Err() != nil && errors.Is(err, ctx.Err()), !connection.IsOpen():
			return nil
		default:
			return err //nolint:wrapcheck // the callers name the station
		}
	}
}

// isRefusal reports whether err says that the CSMS refused a command. Each other
// failure of the control contract has a class of its own (ADR 0034).
func isRefusal(err error) bool {
	return err != nil && !errors.Is(err, api.ErrSetup) && !errors.Is(err, api.ErrNotSupported)
}
