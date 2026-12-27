// SPDX-License-Identifier: MIT

package ocpp21

import (
	"encoding/json"
	"errors"
	"fmt"

	ocpp21json "github.com/evcorehq/ocpp21j"

	"github.com/evcorehq/octane/pkg/keywords/api"
	"github.com/evcorehq/octane/pkg/keywords/ocpp2"
)

// errFrameType is returned for a message type that the keywords do not use.
var errFrameType = errors.New("the keywords do not use this message type")

// Register adds every OCPP 2.1 keyword to the global registry. Call it once,
// before any story runs.
func Register() {
	ocpp2.Register(ocpp2.Protocol{
		Version: api.OCPP21,
		Parse:   parse,
		Write:   write,
		CheckErrorCode: func(code string) error {
			_, err := ocpp21json.ParseErrorCode(code)

			return err //nolint:wrapcheck // the caller names the step
		},
		Messages: messages(),
	})
}

// parse reads the JSON text of a message.
func parse(data []byte) (ocpp2.Frame, error) {
	message, err := ocpp21json.Parse(data)
	if err != nil {
		return ocpp2.Frame{}, err //nolint:wrapcheck // the caller shows the message
	}

	frame := ocpp2.Frame{ID: message.MessageId().String()}

	switch message := message.(type) {
	case ocpp21json.Call:
		frame.Type, frame.Action, frame.Payload = ocpp2.Call, message.Action().String(), message.Payload()
	case ocpp21json.CallResult:
		frame.Type, frame.Payload = ocpp2.CallResult, message.Payload()
	case ocpp21json.CallError:
		frame.Type = ocpp2.CallError
		frame.ErrorCode, frame.ErrorDescription = message.ErrorCode().String(), message.ErrorDescription()
	case ocpp21json.CallResultError:
		frame.Type = ocpp2.CallResultError
		frame.ErrorCode, frame.ErrorDescription = message.ErrorCode().String(), message.ErrorDescription()
	case ocpp21json.Send:
		frame.Type, frame.Action, frame.Payload = ocpp2.Send, message.Action().String(), message.Payload()
	default:
		return ocpp2.Frame{}, fmt.Errorf("%w: %s", errFrameType, message.MessageType())
	}

	return frame, nil
}

// write returns the JSON text of a message.
func write(frame ocpp2.Frame) ([]byte, error) {
	messageID, err := ocpp21json.NewMessageId(frame.ID)
	if err != nil {
		return nil, fmt.Errorf("message id: %w", err)
	}

	var message ocpp21json.Message

	switch frame.Type { //nolint:exhaustive // a station sends no other type
	case ocpp2.Call:
		message, err = ocpp21json.NewCall(messageID, ocpp21json.Action(frame.Action), frame.Payload)
	case ocpp2.CallResult:
		message, err = ocpp21json.NewCallResult(messageID, frame.Payload)
	case ocpp2.CallError:
		message, err = ocpp21json.NewCallError(
			messageID, ocpp21json.ErrorCode(frame.ErrorCode), frame.ErrorDescription, json.RawMessage("{}"),
		)
	case ocpp2.Send:
		message, err = ocpp21json.NewSend(messageID, ocpp21json.Action(frame.Action), frame.Payload)
	default:
		err = errFrameType
	}

	if err != nil {
		return nil, fmt.Errorf("build %s: %w", frame.Type, err)
	}

	return json.Marshal(message) //nolint:wrapcheck // the caller names the type
}
