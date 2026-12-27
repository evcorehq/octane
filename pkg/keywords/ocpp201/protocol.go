// SPDX-License-Identifier: MIT

package ocpp201

import (
	"encoding/json"
	"errors"
	"fmt"

	ocpp201json "github.com/evcorehq/ocpp201j"

	"github.com/evcorehq/octane/pkg/keywords/api"
	"github.com/evcorehq/octane/pkg/keywords/ocpp2"
)

// errFrameType is returned for a message type that the keywords do not use.
var errFrameType = errors.New("the keywords do not use this message type")

// Register adds every OCPP 2.0.1 keyword to the global registry. Call it once,
// before any story runs.
func Register() {
	ocpp2.Register(ocpp2.Protocol{
		Version: api.OCPP201,
		Parse:   parse,
		Write:   write,
		CheckErrorCode: func(code string) error {
			_, err := ocpp201json.ParseErrorCode(code)

			return err //nolint:wrapcheck // the caller names the step
		},
		Messages: messages(),
	})
}

// parse reads the JSON text of a message.
func parse(data []byte) (ocpp2.Frame, error) {
	message, err := ocpp201json.Parse(data)
	if err != nil {
		return ocpp2.Frame{}, err //nolint:wrapcheck // the caller shows the message
	}

	frame := ocpp2.Frame{ID: message.MessageId().String()}

	switch message := message.(type) {
	case ocpp201json.Call:
		frame.Type, frame.Action, frame.Payload = ocpp2.Call, message.Action().String(), message.Payload()
	case ocpp201json.CallResult:
		frame.Type, frame.Payload = ocpp2.CallResult, message.Payload()
	case ocpp201json.CallError:
		frame.Type = ocpp2.CallError
		frame.ErrorCode, frame.ErrorDescription = message.ErrorCode().String(), message.ErrorDescription()
	default:
		return ocpp2.Frame{}, fmt.Errorf("%w: %s", errFrameType, message.MessageType())
	}

	return frame, nil
}

// write returns the JSON text of a message.
func write(frame ocpp2.Frame) ([]byte, error) {
	messageID, err := ocpp201json.NewMessageId(frame.ID)
	if err != nil {
		return nil, fmt.Errorf("message id: %w", err)
	}

	var message ocpp201json.Message

	switch frame.Type { //nolint:exhaustive // a station sends no other type
	case ocpp2.Call:
		message, err = ocpp201json.NewCall(messageID, ocpp201json.Action(frame.Action), frame.Payload)
	case ocpp2.CallResult:
		message, err = ocpp201json.NewCallResult(messageID, frame.Payload)
	case ocpp2.CallError:
		message, err = ocpp201json.NewCallError(
			messageID, ocpp201json.ErrorCode(frame.ErrorCode), frame.ErrorDescription, json.RawMessage("{}"),
		)
	default:
		err = errFrameType
	}

	if err != nil {
		return nil, fmt.Errorf("build %s: %w", frame.Type, err)
	}

	return json.Marshal(message) //nolint:wrapcheck // the caller names the type
}
