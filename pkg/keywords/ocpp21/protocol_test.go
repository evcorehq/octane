// SPDX-License-Identifier: MIT

//go:build !functional && !integration

package ocpp21

import (
	"strings"
	"testing"

	ocpp21json "github.com/evcorehq/ocpp21j"

	"github.com/evcorehq/octane/pkg/keywords/ocpp2"
)

// What parse reads, write writes again.
func Test_parse_andWrite(t *testing.T) {
	t.Parallel()

	for text, want := range map[string]ocpp2.FrameType{
		`[2,"1","Heartbeat",{}]`:                 ocpp2.Call,
		`[3,"1",{}]`:                             ocpp2.CallResult,
		`[6,"1","NotifyPeriodicEventStream",{}]`: ocpp2.Send,
	} {
		frame, err := parse([]byte(text))
		if err != nil || frame.Type != want || frame.ID != "1" {
			t.Errorf("parse(%s) = %+v, %v", text, frame, err)
		}

		got, err := write(frame)
		if err != nil || string(got) != text {
			t.Errorf("write = %s, %v; want %s", got, err, text)
		}
	}
}

func Test_parse_errors(t *testing.T) {
	t.Parallel()

	for text, want := range map[string]ocpp2.FrameType{
		`[4,"1","InternalError","broken",{}]`: ocpp2.CallError,
		`[5,"1","InternalError","broken",{}]`: ocpp2.CallResultError,
	} {
		frame, err := parse([]byte(text))
		if err != nil || frame.Type != want || frame.ErrorCode != "InternalError" ||
			frame.ErrorDescription != "broken" {
			t.Errorf("parse(%s) = %+v, %v", text, frame, err)
		}
	}

	const refusal = `[4,"1","NotSupported","",{}]`

	got, err := write(ocpp2.Frame{Type: ocpp2.CallError, ID: "1", ErrorCode: "NotSupported"})
	if err != nil || string(got) != refusal {
		t.Errorf("write = %s, %v; want %s", got, err, refusal)
	}

	if _, err := parse([]byte("{}")); err == nil {
		t.Error("parse({}): no error")
	}
}

func Test_write_refuses(t *testing.T) {
	t.Parallel()

	for name, frame := range map[string]ocpp2.Frame{
		"long message id": {
			Type: ocpp2.Call, ID: strings.Repeat("1", 37), Action: "Heartbeat", Payload: []byte("{}"),
		},
		"no payload":         {Type: ocpp2.CallResult, ID: "1"},
		"unknown error code": {Type: ocpp2.CallError, ID: "1", ErrorCode: "Broken"},
		"unknown type":       {ID: "1", Payload: []byte("{}")},
	} {
		if got, err := write(frame); err == nil {
			t.Errorf("%s: write = %s, want an error", name, got)
		}
	}
}

// Every Action of OCPP 2.1 has its checks, and they refuse what is no object.
func Test_messages(t *testing.T) {
	t.Parallel()

	const count = 91

	all := messages()
	if len(all) != count {
		t.Errorf("%d messages, want %d", len(all), count)
	}

	for action, message := range all {
		if !ocpp21json.Action(action).IsValid() {
			t.Errorf("%s is no Action", action)
		}

		if _, err := message.Request([]byte("[]")); err == nil {
			t.Errorf("%s: the request [] is valid", action)
		}

		if message.Response == nil {
			if action != ocpp21json.ActionNotifyPeriodicEventStream.String() {
				t.Errorf("%s has no response", action)
			}

			continue
		}

		if _, err := message.Response([]byte("[]")); err == nil {
			t.Errorf("%s: the response [] is valid", action)
		}
	}
}
