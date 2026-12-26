// SPDX-License-Identifier: MIT

package tui

import (
	"bytes"
	"encoding/json"
	"fmt"
	"time"

	ocpp16json "github.com/evcorehq/ocpp16j"
	ocpp201json "github.com/evcorehq/ocpp201j"
	ocpp21json "github.com/evcorehq/ocpp21j"

	"github.com/evcorehq/octane/pkg/keywords/api"
)

// message is an OCPP message in the words of a person who reads it.
type message struct {
	at         time.Time
	station    string
	isReceived bool
	// isLive tells that the time and the direction are known. A report does
	// not have them.
	isLive bool
	envelope

	raw []byte
}

// envelope is what the frame of a message says.
type envelope struct {
	// kind is the name of the message type, such as CALL.
	kind string
	id   string
	// action is the action of the request, also for its answer.
	action string
	// content is the payload, or the code and the text of an error.
	content string
}

// The names of the message types, as OCPP-J writes them.
const (
	kindCall        = "CALL"
	kindResult      = "CALLRESULT"
	kindError       = "CALLERROR"
	kindResultError = "CALLRESULTERROR"
	kindSend        = "SEND"
	kindUnknown     = "not a valid OCPP-J message"
)

// names finds the action of an answer, which does not carry it, by the
// station and the id of the message.
type names map[string]string

// newMessage reads the frame of a message of an OCPP version.
func newMessage(raw []byte, version, station string, known names) message {
	read := map[string]func([]byte) (envelope, error){
		api.OCPP201.String(): read201, api.OCPP21.String(): read21,
	}[version]
	if read == nil {
		read = read16
	}

	found, err := read(raw)
	if err != nil {
		// The screen shows what was on the wire.
		found = envelope{kind: kindUnknown, content: string(raw)}
	}

	key := station + space + found.id
	if found.action != "" {
		known[key] = found.action
	} else {
		found.action = known[key]
	}

	return message{station: station, envelope: found, raw: raw}
}

// errorText returns the code and the text of an error message.
func errorText(code, description string) string {
	if description == "" {
		return code
	}

	return code + ": " + description
}

// read16 reads a frame of OCPP 1.6.
func read16(raw []byte) (envelope, error) {
	parsed, err := ocpp16json.Parse(raw)
	if err != nil {
		return envelope{}, fmt.Errorf("read OCPP 1.6: %w", err)
	}

	read := envelope{id: parsed.UniqueId().String()}

	switch typed := parsed.(type) {
	case ocpp16json.Call:
		read.kind, read.action = kindCall, typed.Action().String()
		read.content = string(typed.Payload())
	case ocpp16json.CallResult:
		read.kind, read.content = kindResult, string(typed.Payload())
	case ocpp16json.CallError:
		read.kind = kindError
		read.content = errorText(typed.ErrorCode().String(), typed.ErrorDescription())
	default:
	}

	return read, nil
}

// read201 reads a frame of OCPP 2.0.1.
func read201(raw []byte) (envelope, error) {
	parsed, err := ocpp201json.Parse(raw)
	if err != nil {
		return envelope{}, fmt.Errorf("read OCPP 2.0.1: %w", err)
	}

	read := envelope{id: parsed.MessageId().String()}

	switch typed := parsed.(type) {
	case ocpp201json.Call:
		read.kind, read.action = kindCall, typed.Action().String()
		read.content = string(typed.Payload())
	case ocpp201json.CallResult:
		read.kind, read.content = kindResult, string(typed.Payload())
	case ocpp201json.CallError:
		read.kind = kindError
		read.content = errorText(typed.ErrorCode().String(), typed.ErrorDescription())
	default:
	}

	return read, nil
}

// read21 reads a frame of OCPP 2.1.
func read21(raw []byte) (envelope, error) {
	parsed, err := ocpp21json.Parse(raw)
	if err != nil {
		return envelope{}, fmt.Errorf("read OCPP 2.1: %w", err)
	}

	read := envelope{id: parsed.MessageId().String()}

	switch typed := parsed.(type) {
	case ocpp21json.Call:
		read.kind, read.action = kindCall, typed.Action().String()
		read.content = string(typed.Payload())
	case ocpp21json.Send:
		read.kind, read.action = kindSend, typed.Action().String()
		read.content = string(typed.Payload())
	case ocpp21json.CallResult:
		read.kind, read.content = kindResult, string(typed.Payload())
	case ocpp21json.CallError:
		read.kind = kindError
		read.content = errorText(typed.ErrorCode().String(), typed.ErrorDescription())
	case ocpp21json.CallResultError:
		read.kind = kindResultError
		read.content = errorText(typed.ErrorCode().String(), typed.ErrorDescription())
	default:
	}

	return read, nil
}

// arrow returns the direction of the message as a symbol.
func (m *message) arrow(colors *theme) string {
	switch {
	case !m.isLive:
		return colors.faint.Render("·")
	case m.isReceived:
		return colors.goodText.Render("<")
	default:
		return colors.busyText.Render(">")
	}
}

// isError tells that the message refuses another one, or is not valid.
func (m *message) isError() bool {
	return m.kind == kindError || m.kind == kindResultError || m.kind == kindUnknown
}

// pretty returns the whole frame with one field on each line.
func (m *message) pretty() string {
	var out bytes.Buffer

	err := json.Indent(&out, m.raw, "", "  ")
	if err != nil {
		return string(m.raw)
	}

	return out.String()
}
