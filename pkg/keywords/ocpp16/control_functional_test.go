// SPDX-License-Identifier: MIT

//go:build !unit && !integration

package ocpp16_test

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"errors"
	"reflect"
	"strconv"
	"strings"
	"testing"

	"github.com/evcorehq/octane/pkg/keywords/api"
	"github.com/evcorehq/octane/pkg/keywords/api/mock"
)

const (
	patternOperatorRegistersStation = "the operator has registered station {station:string}"
	patternOperatorRegistersSecure  = patternOperatorRegistersStation + " with security profile {profile:int}"
	patternOperatorSetsBootAnswer   = "the operator has set the BootNotification answer for station {station:string}" +
		" to status {status:string} with interval {interval:int}"
	patternOperatorAsksCommand           = "the operator asks the CSMS to send {action:string} to station {station:string}"
	patternOperatorAsksCommandWithFields = patternOperatorAsksCommand + " with fields {fields:string}"
)

var errAdapterDown = errors.New("adapter down")

// controlCase is one operator-step keyword with its arguments, as the
// registry gives them.
type controlCase struct {
	name     string
	pattern  string
	args     map[string]any
	wantCall mock.ControlCall
}

func controlCases() []controlCase {
	return []controlCase{
		{
			name:    "provision id token",
			pattern: patternOperatorProvisioned,
			args:    map[string]any{"idTag": "AABBCC", "status": "Blocked"},
			wantCall: mock.ControlCall{
				Operation: "ProvisionIDToken",
				Args:      []string{"AABBCC", "1.6", "Blocked", "", "", "", ""},
			},
		},
		{
			name:     "register station",
			pattern:  patternOperatorRegistersStation,
			args:     map[string]any{"station": "CP01"},
			wantCall: mock.ControlCall{Operation: "RegisterStation", Args: []string{"CP01", "1.6", "0", "", "", ""}},
		},
		{
			name:    "set BootNotification answer",
			pattern: patternOperatorSetsBootAnswer,
			args:    map[string]any{"station": "CP01", "status": "Pending", "interval": 60},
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
				"station": "CP01",
				"fields":  `idTag="AABBCC",connectorId=1`,
			},
			wantCall: mock.ControlCall{
				Operation: "SendCommand",
				Args:      []string{"CP01", "RemoteStartTransaction", `{"connectorId":1,"idTag":"AABBCC"}`, "1.6"},
			},
		},
		{
			name:     "ask the CSMS to send a command without fields",
			pattern:  patternOperatorAsksCommand,
			args:     map[string]any{"action": "ClearCache", "station": "CP01"},
			wantCall: mock.ControlCall{Operation: "SendCommand", Args: []string{"CP01", "ClearCache", `{}`, "1.6"}},
		},
	}
}

// Test_operatorSteps_callControl verifies that each operator-step keyword
// calls the control contract with its arguments.
func Test_operatorSteps_callControl(t *testing.T) {
	t.Parallel()

	for _, tc := range controlCases() {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			controller := &mock.Controller{}
			state := mock.NewMockState()
			state.RegisterStation("CP01", mock.NewMockStation())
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
			state.RegisterStation("CP01", mock.NewMockStation())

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
			state.RegisterStation("CP01", mock.NewMockStation())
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
		state.RegisterStation("CP01", mock.NewMockStation())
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

// Test_operatorRegistersSecureStation verifies that the control contract gets
// the security profile, the password of the run for profiles 1 and 2, and what
// the certificate of the run names for profile 3.
func Test_operatorRegistersSecureStation(t *testing.T) {
	t.Parallel()

	const password = "00112233445566778899aabbccddeeff"

	certificate := &tls.Certificate{Leaf: &x509.Certificate{
		Subject: pkix.Name{CommonName: "SN-0001", Organization: []string{"Example CPO"}},
	}}

	for profile, want := range map[int][]string{
		0: {"", "", ""},
		1: {password, "", ""},
		2: {password, "", ""},
		3: {"", "SN-0001", "Example CPO"},
	} {
		controller := &mock.Controller{}
		state := mock.NewMockState()
		state.RegisterStation("CP01", mock.NewMockStation())
		state.SetControl(controller)
		state.SetSecurity(api.Security{StationPassword: password, StationCertificate: certificate})

		args := api.NewArgs(map[string]any{"station": "CP01", "profile": profile})

		err := resolveFunc(t, patternOperatorRegistersSecure)(context.Background(), state, args)
		if err != nil {
			t.Fatalf("profile %d: %v", profile, err)
		}

		wantCall := mock.ControlCall{
			Operation: "RegisterStation",
			Args:      append([]string{"CP01", "1.6", strconv.Itoa(profile)}, want...),
		}
		if calls := controller.Calls(); len(calls) != 1 || !reflect.DeepEqual(calls[0], wantCall) {
			t.Errorf("profile %d: calls = %+v, want [%+v]", profile, calls, wantCall)
		}
	}
}

// Test_operatorRegistersSecureStation_withoutCredentials verifies that the
// story cannot run without the password (ADR 0027) or the certificate (ADR
// 0028) of the station.
func Test_operatorRegistersSecureStation_withoutCredentials(t *testing.T) {
	t.Parallel()

	for _, profile := range []int{api.SecurityProfileBasicAuth, api.SecurityProfileClientCertificate} {
		args := api.NewArgs(map[string]any{"station": "CP01", "profile": profile})

		err := resolveFunc(t, patternOperatorRegistersSecure)(context.Background(), mock.NewMockState(), args)
		if !errors.Is(err, api.ErrNotSupported) {
			t.Errorf("profile %d: error = %v, want ErrNotSupported", profile, err)
		}
	}
}
