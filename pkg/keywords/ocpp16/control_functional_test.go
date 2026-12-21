// SPDX-License-Identifier: MIT

//go:build !unit && !integration

package ocpp16_test

import (
	"context"
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/evcorehq/octane/pkg/keywords/api"
	"github.com/evcorehq/octane/pkg/keywords/api/mock"
)

const (
	patternOperatorRegistersStation = "the operator has registered station {station:string}"
	patternOperatorSetsBootAnswer   = "the operator has set the BootNotification answer for station {station:string}" +
		" to status {status:string} with interval {interval:int}"
	patternOperatorAsksCommand           = "the operator asks the CSMS to send {action:string} to station {station:string}"
	patternOperatorAsksCommandWithFields = patternOperatorAsksCommand + " with fields {fields:string}"
)

var errAdapterDown = errors.New("adapter down")

// controlCase is one operator-step keyword with arguments as a story
// writes them, quotes included.
type controlCase struct {
	name     string
	pattern  string
	args     map[string]any
	wantCall mock.ControlCall
}

func controlCases() []controlCase {
	return []controlCase{
		{
			name:     "provision id token",
			pattern:  patternOperatorProvisioned,
			args:     map[string]any{"idTag": `"AABBCC"`, "status": `"Blocked"`},
			wantCall: mock.ControlCall{Operation: "ProvisionIDToken", Args: []string{"AABBCC", "Blocked"}},
		},
		{
			name:     "register station",
			pattern:  patternOperatorRegistersStation,
			args:     map[string]any{"station": `"CP01"`},
			wantCall: mock.ControlCall{Operation: "RegisterStation", Args: []string{"CP01", "1.6"}},
		},
		{
			name:    "set BootNotification answer",
			pattern: patternOperatorSetsBootAnswer,
			args:    map[string]any{"station": "CP01", "status": `"Pending"`, "interval": 60},
			wantCall: mock.ControlCall{
				Operation: "SetBootNotificationResponse",
				Args:      []string{"CP01", "Pending", "60"},
			},
		},
		{
			name:    "ask the CSMS to send a command with fields",
			pattern: patternOperatorAsksCommandWithFields,
			args: map[string]any{
				"action":  "RemoteStartTransaction",
				"station": `"CP01"`,
				"fields":  `idTag="AABBCC",connectorId=1`,
			},
			wantCall: mock.ControlCall{
				Operation: "SendCommand",
				Args:      []string{"CP01", "RemoteStartTransaction", `{"connectorId":1,"idTag":"AABBCC"}`},
			},
		},
		{
			name:     "ask the CSMS to send a command without fields",
			pattern:  patternOperatorAsksCommand,
			args:     map[string]any{"action": "ClearCache", "station": "CP01"},
			wantCall: mock.ControlCall{Operation: "SendCommand", Args: []string{"CP01", "ClearCache", `{}`}},
		},
	}
}

// Test_operatorSteps_callControl verifies that each operator-step keyword
// calls the control contract with unquoted arguments.
func Test_operatorSteps_callControl(t *testing.T) {
	t.Parallel()

	for _, tc := range controlCases() {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			controller := &mock.Controller{}
			state := mock.NewMockState()
			state.SetControl(controller)

			err := resolveFunc(t, tc.pattern)(context.Background(), state, api.NewArgs(tc.args))
			if err != nil {
				t.Fatalf("keyword: %v", err)
			}

			calls := controller.Calls()
			if len(calls) != 1 || !reflect.DeepEqual(calls[0], tc.wantCall) {
				t.Errorf("calls = %+v, want [%+v]", calls, tc.wantCall)
			}

			logs := state.Logs()
			if len(logs) != 1 || !strings.Contains(logs[0], "through the control contract") {
				t.Errorf("logs = %q, want one line about the control contract", logs)
			}
		})
	}
}

// Test_operatorSteps_withoutControlLogForAPerson verifies that, with no
// control endpoint, each keyword logs the step and passes, as before ADR 0021.
func Test_operatorSteps_withoutControlLogForAPerson(t *testing.T) {
	t.Parallel()

	for _, tc := range controlCases() {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			state := mock.NewMockState()

			err := resolveFunc(t, tc.pattern)(context.Background(), state, api.NewArgs(tc.args))
			if err != nil {
				t.Fatalf("keyword: want nil without a control endpoint, got %v", err)
			}

			logs := state.Logs()
			if len(logs) != 1 || !strings.Contains(logs[0], "a person must") {
				t.Errorf("logs = %q, want one line for a person", logs)
			}
		})
	}
}

// Test_operatorSteps_controlErrorFails verifies that a failed control call
// fails the step and keeps the cause.
func Test_operatorSteps_controlErrorFails(t *testing.T) {
	t.Parallel()

	for _, tc := range controlCases() {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			state := mock.NewMockState()
			state.SetControl(&mock.Controller{Err: errAdapterDown})

			err := resolveFunc(t, tc.pattern)(context.Background(), state, api.NewArgs(tc.args))
			if !errors.Is(err, errAdapterDown) {
				t.Errorf("keyword: error = %v, want %v", err, errAdapterDown)
			}

			if !strings.Contains(err.Error(), "control contract") {
				t.Errorf("error %q does not name the control contract", err)
			}
		})
	}
}

// Test_operatorAsksCommand_rejectsInvalidFields verifies that each field
// must be name=value with a JSON value, before any control call.
func Test_operatorAsksCommand_rejectsInvalidFields(t *testing.T) {
	t.Parallel()

	for _, fields := range []string{"idTag", "=1", "idTag=ABC", "connectorId=1,connectorId=2", "connectorId=1,"} {
		controller := &mock.Controller{}
		state := mock.NewMockState()
		state.SetControl(controller)

		args := api.NewArgs(map[string]any{"action": "Reset", "station": "CP01", "fields": fields})

		err := resolveFunc(t, patternOperatorAsksCommandWithFields)(context.Background(), state, args)
		if err == nil {
			t.Errorf("fields %s: want error, got nil", fields)
		}

		if len(controller.Calls()) != 0 {
			t.Errorf("fields %s: controller called, want no call", fields)
		}
	}
}
