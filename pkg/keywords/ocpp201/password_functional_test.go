// SPDX-License-Identifier: MIT

//go:build !unit && !integration

package ocpp201_test

import (
	"strings"
	"testing"

	"github.com/evcorehq/octane/pkg/keywords/api"
)

const (
	runPassword  = "30313233343536373839414243444546"
	storesStep   = `station "CP01" stores the new password`
	setVariables = `SetVariables {"setVariableData": [{"component": {"name": "SecurityCtrlr"},
		"variable": {"name": "BasicAuthPassword"}, "attributeValue": "<new-password>"}]}`
	asksPassword    = `the operator asks the CSMS to send ` + setVariables + ` to station "CP01"`
	expectsPassword = `the CSMS sends ` + setVariables + ` to station "CP01" within 1 second`
)

// passwordCall returns the SetVariablesRequest that sets password.
func passwordCall(password string) string {
	return `[2,"c1","SetVariables",{"setVariableData":[{"component":{"name":"SecurityCtrlr"},` +
		`"variable":{"name":"BasicAuthPassword"},"attributeValue":"` + password + `"}]}]`
}

func newSecureScript() script {
	s := newScript()
	s.state.SetSecurity(api.Security{StationPassword: runPassword})

	return s
}

// The CSMS gets the second password of the run, and no log shows it.
func Test_operatorAsks_newPassword(t *testing.T) {
	t.Parallel()

	s := newSecureScript()
	next := api.Security{StationPassword: runPassword}.NextPassword()

	s.pass(t, asksPassword)

	calls := s.control.Calls()
	if len(calls) != 1 || !strings.Contains(strings.Join(calls[0].Args, " "), next) {
		t.Errorf("control calls = %v, want the new password", calls)
	}

	for _, line := range s.state.Logs() {
		if strings.Contains(line, next) {
			t.Errorf("the log shows the password: %s", line)
		}
	}

	s.csms(t, passwordCall(next))
	s.pass(t, expectsPassword, storesStep)
}

// A password needs the setting of the run, and the station can store only one
// that the CSMS sent.
func Test_newPassword_missing(t *testing.T) {
	t.Parallel()

	s := newScript()
	s.fail(t, asksPassword, "password")
	s.fail(t, storesStep, "no new password")
}

// An error does not show the password that the CSMS sent.
func Test_csmsSends_wrongPassword(t *testing.T) {
	t.Parallel()

	for _, password := range []string{"tooshort", "with a space in it", strings.Repeat("a", 65)} {
		s := newSecureScript()
		s.csms(t, passwordCall(password))

		err := s.step(t, expectsPassword)
		if err == nil || strings.Contains(err.Error(), password) {
			t.Errorf("error = %v, want one that hides the password", err)
		}
	}
}
