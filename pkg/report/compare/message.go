// SPDX-License-Identifier: MIT

package compare

import (
	"encoding/json"

	ocpp16json "github.com/evcorehq/ocpp16j"
	ocpp201json "github.com/evcorehq/ocpp201j"
	ocpp21json "github.com/evcorehq/ocpp21j"
)

// message is one OCPP-J message, in any OCPP version.
type message struct {
	// kind is the message type.
	kind string
	// id is the message id.
	id string
	// action is the one of a CALL or a SEND.
	action string
	// errorCode is the one of a CALLERROR or a CALLRESULTERROR.
	errorCode string
	// payload is the one of a CALL, a CALLRESULT or a SEND.
	payload json.RawMessage
}

// parseMessage reads a wire frame with the module of the OCPP version (ADR
// 0020). A report without a version is one of OCPP 1.6.
func parseMessage(version string, raw []byte) (message, error) {
	switch version {
	case "2.0.1":
		return parse201(raw)
	case "2.1":
		return parse21(raw)
	default:
		return parse16(raw)
	}
}

// parse16 reads a message of OCPP 1.6.
func parse16(raw []byte) (message, error) {
	msg, err := ocpp16json.Parse(raw)
	if err != nil {
		return message{}, err //nolint:wrapcheck // the caller only needs to know that the frame is not valid
	}

	out := message{id: msg.UniqueId().String()}

	switch typed := msg.(type) {
	case ocpp16json.Call:
		out.kind, out.action, out.payload = kindCall, typed.Action().String(), typed.Payload()
	case ocpp16json.CallResult:
		out.kind, out.payload = kindCallResult, typed.Payload()
	case ocpp16json.CallError:
		out.kind, out.errorCode = kindCallError, typed.ErrorCode().String()
	default:
		// Parse returns only the message types above.
	}

	return out, nil
}

// parse201 reads a message of OCPP 2.0.1.
func parse201(raw []byte) (message, error) {
	msg, err := ocpp201json.Parse(raw)
	if err != nil {
		return message{}, err //nolint:wrapcheck // the caller only needs to know that the frame is not valid
	}

	out := message{id: msg.MessageId().String()}

	switch typed := msg.(type) {
	case ocpp201json.Call:
		out.kind, out.action, out.payload = kindCall, typed.Action().String(), typed.Payload()
	case ocpp201json.CallResult:
		out.kind, out.payload = kindCallResult, typed.Payload()
	case ocpp201json.CallError:
		out.kind, out.errorCode = kindCallError, typed.ErrorCode().String()
	default:
		// Parse returns only the message types above.
	}

	return out, nil
}

// parse21 reads a message of OCPP 2.1.
func parse21(raw []byte) (message, error) {
	msg, err := ocpp21json.Parse(raw)
	if err != nil {
		return message{}, err //nolint:wrapcheck // the caller only needs to know that the frame is not valid
	}

	out := message{id: msg.MessageId().String()}

	switch typed := msg.(type) {
	case ocpp21json.Call:
		out.kind, out.action, out.payload = kindCall, typed.Action().String(), typed.Payload()
	case ocpp21json.CallResult:
		out.kind, out.payload = kindCallResult, typed.Payload()
	case ocpp21json.CallError:
		out.kind, out.errorCode = kindCallError, typed.ErrorCode().String()
	case ocpp21json.CallResultError:
		out.kind, out.errorCode = kindCallResultError, typed.ErrorCode().String()
	case ocpp21json.Send:
		out.kind, out.action, out.payload = kindSend, typed.Action().String(), typed.Payload()
	default:
		// Parse returns only the message types above.
	}

	return out, nil
}
