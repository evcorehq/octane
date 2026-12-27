// SPDX-License-Identifier: MIT

package ocpp2

import (
	"encoding/json"
	"fmt"

	"github.com/evcorehq/octane/pkg/keywords/api"
)

// FrameType is a message type of OCPP-J.
type FrameType string

// The message types (OCPP 2.1 Part 4, section 4.1.3). OCPP 2.0.1 has the first
// three.
const (
	Call            FrameType = "CALL"
	CallResult      FrameType = "CALLRESULT"
	CallError       FrameType = "CALLERROR"
	CallResultError FrameType = "CALLRESULTERROR"
	Send            FrameType = "SEND"
)

// Frame is one OCPP-J message, in any OCPP version.
type Frame struct {
	Type FrameType
	// ID is the MessageId.
	ID string
	// Action is the one of a Call or a Send.
	Action string
	// Payload is the one of a Call, a CallResult, a CallError
	// or a Send.
	Payload json.RawMessage
	// ErrorCode and ErrorDescription are the ones of a CallError or a
	// CallResultError.
	ErrorCode        string
	ErrorDescription string
}

// Check reads a Payload as one message of the specification, and writes it
// again. It returns the violations of the message definition as an error.
type Check func(payload json.RawMessage) (json.RawMessage, error)

// Message holds the checks of the two messages of one Action. Response is nil
// for an Action that goes in a SEND, which has no response.
type Message struct {
	Request  Check
	Response Check
}

// Protocol is what the keywords need of one OCPP version. The first-party
// modules of the version do the work (ADR 0020).
type Protocol struct {
	Version api.OCPPVersion
	// Parse reads the JSON text of a message.
	Parse func(data []byte) (Frame, error)
	// Write returns the JSON text of a Call, a CallResult or a Send.
	Write func(frame Frame) ([]byte, error)
	// CheckErrorCode returns an error for a code that no CALLERROR can have.
	CheckErrorCode func(code string) error
	// Messages holds every Action of the version.
	Messages map[string]Message
}

// keywords holds the keyword functions of one OCPP version.
type keywords struct {
	protocol Protocol
}

// storyMessage is [keywords.message] for an action that the story names.
func (k keywords) storyMessage(action string) (Message, error) {
	found, err := k.message(action)

	return found, storyMistake(err)
}

// message returns the checks of action.
func (k keywords) message(action string) (Message, error) {
	found, ok := k.protocol.Messages[action]
	if !ok {
		return Message{}, fmt.Errorf("%w: OCPP %s, %q", errUnknownAction, k.protocol.Version, action)
	}

	return found, nil
}
