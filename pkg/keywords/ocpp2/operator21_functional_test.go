// SPDX-License-Identifier: MIT

//go:build !unit && !integration

package ocpp2_test

import (
	"errors"
	"slices"
	"testing"

	"github.com/evcorehq/octane/pkg/keywords/api"
	"github.com/evcorehq/octane/pkg/keywords/api/mock"
)

// The operator steps of OCPP 2.1 call the control contract with the values of
// the step.
func Test_operator21(t *testing.T) {
	t.Parallel()

	for text, want := range map[string]mock.ControlCall{
		`the operator limits the transaction of station "CP01" to {"maxCost": 5}`: {
			Operation: "LimitTransaction", Args: []string{"CP01", `{"maxCost":5}`},
		},
		`the operator turns charging profiles on for station "CP01"`: {
			Operation: "ProvideChargingProfiles", Args: []string{"CP01", "true"},
		},
		`the operator turns charging profiles off for station "CP01"`: {
			Operation: "ProvideChargingProfiles", Args: []string{"CP01", "false"},
		},
		`a driver pays at the payment terminal for station "CP01" with {"evseId": 1}`: {
			Operation: "Pay", Args: []string{"CP01", `{"evseId":1}`},
		},
		`a driver scans the QR code of station "CP01" with {"evseId": 1}`: {
			Operation: "ScanQRCode", Args: []string{"CP01", `{"evseId":1}`},
		},
		`the operator has provisioned id token "A1" of type "ISO14443" with status "Accepted" and account {"balance": 25}`: {
			Operation: "ProvisionIDToken", Args: []string{"A1", "2.1", "Accepted", "ISO14443", "", "", `{"balance": 25}`},
		},
	} {
		s := newScript21()
		s.pass(t, text)

		calls := s.control.Calls()
		if len(calls) != 1 || calls[0].Operation != want.Operation || !slices.Equal(calls[0].Args, want.Args) {
			t.Errorf("%s: control calls = %v, want %v", text, calls, want)
		}
	}
}

func Test_operator21_fails(t *testing.T) {
	t.Parallel()

	const limits = `the operator limits the transaction of station "CP01" to `

	s := newScript21()
	s.fail(t, limits+`[5]`, "JSON object")
	s.fail(t, limits+`{"maxCost": "<any>"}`, "only an expected payload")

	s.state.SetControl(&mock.Controller{Err: api.ErrNotSupported})

	if err := s.step(t, limits+`{"maxCost": 5}`); !errors.Is(err, api.ErrNotSupported) {
		t.Errorf("error = %v, want %v", err, api.ErrNotSupported)
	}
}

// A station refuses a CALL of the CSMS with a CALLERROR, in both versions.
func Test_stationAnswersWithError(t *testing.T) {
	t.Parallel()

	const answers = `station "CP01" answers Reset with error "NotSupported"`

	for _, s := range []script{newScript(), newScript21()} {
		s.fail(t, answers, "expect one first")
		s.csms(t, callReset)
		s.pass(t, expectReset, answers)

		if got, want := s.sent(t), `[4,"c1","NotSupported","",{}]`; got != want {
			t.Errorf("sent %s, want %s", got, want)
		}

		s.csms(t, callReset)
		s.pass(t, expectReset)
		s.fail(t, `station "CP01" answers Reset with error "Broken"`, "ErrorCode")
	}
}

// The value of a run stands for its name, with the numbers as they are.
func Test_runHasValue(t *testing.T) {
	t.Parallel()

	const asks = `the run has the value "token"`

	s := newScript21()
	if err := s.step(t, asks); !errors.Is(err, api.ErrNotSupported) {
		t.Errorf("without the value: error = %v, want %v", err, api.ErrNotSupported)
	}

	s.state.SetRunValue("token", []byte(`{`))
	s.fail(t, asks, `the value "token" of the run`)

	s.state.SetRunValue("token", []byte(`{"idToken": "A1", "type": "Central"}`))
	s.pass(t, asks, `station "CP01" sends Authorize {"idToken": "<token>"}`)

	want := `[2,"octane-authorize-hegozy2b7k-1","Authorize",{"idToken":{"idToken":"A1","type":"Central"}}]`
	if got := s.sent(t); got != want {
		t.Errorf("sent %s, want %s", got, want)
	}
}

// The step passes when the CSMS stays silent, and names the message when not.
func Test_csmsSendsNothing(t *testing.T) {
	t.Parallel()

	const silent = `the CSMS sends nothing to station "CP01" for 10ms`

	s := newScript21()
	s.pass(t, silent)
	s.csms(t, callReset)
	s.fail(t, silent, "Reset")

	// This CALL arrives before the answer, so the station holds it.
	s.pass(t, sendHeartbeat)
	s.csms(t, callReset)
	s.csms(t, answerTime)
	s.pass(t, `the CSMS answers within 1 second`)
	s.fail(t, silent, "Reset")

	// A question changes nothing at the station (ADR 0036).
	s.csms(t, `[2,"q1","GetVariables",{"getVariableData":[{"component":{"name":"C"},"variable":{"name":"V"}}]}]`)
	s.pass(t, silent)
	// A CSMS can configure a station at any time after the boot.
	s.csms(t, `[2,"q3","SetVariables",{"setVariableData":[{"component":{"name":"C"},"variable":{"name":"V"},`+
		`"attributeValue":"1"}]}]`)
	s.pass(t, silent)
	s.csms(t, `[2,"q4","TriggerMessage",{"requestedMessage":"BootNotification"}]`)
	s.pass(t, silent)
	s.csms(t, `[2,"q2","GetLog",{"logType":"SecurityLog","requestId":1,"log":{"remoteLocation":"https://x"}}]`)
	s.fail(t, silent, "GetLog")

	s.station.SetExpectError(errDown)
	s.fail(t, silent, errDown.Error())
}

// A wanted list that ends with "<none>" has no other elements.
func Test_listWithAnEnd(t *testing.T) {
	t.Parallel()

	for list, want := range map[string]string{
		`["DC", "<none>"]`:           "is a list of 2, want a list of 1",
		`["DC", "AC_BPT", "<none>"]`: "",
		`["AC_BPT", "DC", "<none>"]`: "",
		`["DC", "WPT", "<none>"]`:    "WPT",
		`["DC"]`:                     "",
	} {
		text := `the CSMS sends NotifyAllowedEnergyTransfer {"allowedEnergyTransfer": ` + list +
			`} to station "CP01" within 1 second`

		s := newScript21()
		s.csms(
			t,
			`[2,"c1","NotifyAllowedEnergyTransfer",{"transactionId":"tx","allowedEnergyTransfer":["DC","AC_BPT"]}]`,
		)

		if want == "" {
			s.pass(t, text)
		} else {
			s.fail(t, text, want)
		}
	}
}
