// SPDX-License-Identifier: MIT

//go:build !unit && !integration

package lifecycle_test

import (
	"encoding/hex"
	"errors"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"github.com/evcorehq/octane/pkg/keywords/api"
	"github.com/evcorehq/octane/pkg/keywords/api/mock"
)

const (
	stepConnect  = `station "CP01" connects to the CSMS`
	stepRefused  = "the CSMS refuses the connection"
	stepRegister = `the operator has registered station "CP01"`
	stepTry      = `station "CP01" tries to connect to the CSMS with security profile `
	textPassword = "secret-of-CP01-ok" //nolint:gosec // for tests only
)

// runSteps runs steps of an OCPP 2.0.1 story and fails the test on an error.
func runSteps(t *testing.T, state *mock.State, steps ...string) {
	t.Helper()

	for _, step := range steps {
		if err := run201(t, state, step); err != nil {
			t.Fatalf("%s: %v", step, err)
		}
	}
}

// A step that names no profile connects with the default one (ADR 0045).
func Test_lifecycle_defaultProfile_connects(t *testing.T) {
	t.Parallel()

	state := csms201(t, stationPassword)
	state.SetSecurity(api.Security{
		StationPassword: stationPassword, DefaultProfile: api.SecurityProfileBasicAuth,
	})

	runSteps(t, state,
		stepConnect, "the OCPP-J handshake completes within 5 seconds",
		`station "CP01" offers subprotocols "ocpp2.0.1" to the CSMS`, `the CSMS selects subprotocol "ocpp2.0.1"`,
	)
}

// The default does not weaken a step that names a profile or wrong credentials.
func Test_lifecycle_defaultProfile_storyWins(t *testing.T) {
	t.Parallel()

	state := csms201(t, stationPassword)
	state.SetSecurity(api.Security{
		StationPassword: stationPassword, DefaultProfile: api.SecurityProfileBasicAuth,
	})

	for _, attempt := range []string{"0", "1 and no password", "1 and a wrong password", "1 and a wrong username"} {
		runSteps(t, state, stepTry+attempt, stepRefused)
	}

	runSteps(t, state, stepTry+"1")

	if err := run201(t, state, stepRefused); err == nil {
		t.Error("the CSMS accepts the right password, and the step says that it refuses it")
	}
}

// The text of a password goes to the CSMS as its bytes in OCPP 1.6.
func Test_lifecycle_defaultProfile_textPassword(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(requirePassword(t, hex.EncodeToString([]byte(textPassword)), http.StatusUnauthorized))
	defer server.Close()

	state := mock.NewMockState()
	state.SetCSMSBaseURL("ws" + strings.TrimPrefix(server.URL, "http"))
	state.SetSecurity(api.Security{StationPassword: textPassword, DefaultProfile: api.SecurityProfileBasicAuth})

	if err := run(t, state, patternConnect, nil); err != nil {
		t.Errorf("OCPP 1.6: %v", err)
	}

	state = csms201(t, textPassword)
	state.SetSecurity(api.Security{StationPassword: textPassword, DefaultProfile: api.SecurityProfileBasicAuth})
	runSteps(t, state, stepConnect)
}

// The identity is in the URL and in the user name.
func Test_lifecycle_stationID(t *testing.T) {
	t.Parallel()

	seen := make(chan string, 1)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		user, _, _ := r.BasicAuth()
		seen <- user + " " + r.URL.EscapedPath()

		w.WriteHeader(http.StatusForbidden)
	}))
	t.Cleanup(server.Close)

	state := mock.NewMockState()
	state.SetCSMSBaseURL("ws" + strings.TrimPrefix(server.URL, "http"))
	state.SetSecurity(api.Security{
		StationPassword: stationPassword, DefaultProfile: api.SecurityProfileBasicAuth, StationID: "RDAM|123",
	})

	if err := run201(t, state, stepConnect); err == nil {
		t.Error("connect: no error for status 403")
	}

	if got, want := <-seen, "RDAM|123 /RDAM%7C123"; got != want {
		t.Errorf("the CSMS saw %q, want %q", got, want)
	}
}

// The finding tells an operator what to set, only when nothing is set.
func Test_lifecycle_defaultProfile_hint(t *testing.T) {
	t.Parallel()

	state := csms201(t, "other-than-the-password")

	err := run201(t, state, stepConnect)
	if err == nil || !strings.Contains(err.Error(), "--security-profile") {
		t.Errorf("without a profile: %v, want a hint", err)
	}

	state.SetSecurity(api.Security{
		StationPassword: stationPassword, DefaultProfile: api.SecurityProfileBasicAuth,
	})

	err = run201(t, state, stepConnect)
	if err == nil || strings.Contains(err.Error(), "--security-profile") {
		t.Errorf("with a profile: %v, want an error without the hint", err)
	}
}

// The operator registers the station with the default profile.
func Test_lifecycle_defaultProfile_registers(t *testing.T) {
	t.Parallel()

	control := &mock.Controller{}
	state := mock.NewMockState()
	state.SetControl(control)
	state.SetSecurity(api.Security{StationPassword: textPassword, DefaultProfile: api.SecurityProfileTLS})

	runSteps(t, state, stepRegister, stepRegister+" with security profile 1", stepRegister+" with security profile 0")

	want := [][]string{
		{"CP01", "2.0.1", "2", textPassword, "", ""},
		{"CP01", "2.0.1", "1", textPassword, "", ""},
		{"CP01", "2.0.1", "0", "", "", ""},
	}
	if got := control.Calls(); !slices.EqualFunc(got, want, func(call mock.ControlCall, args []string) bool {
		return slices.Equal(call.Args, args)
	}) {
		t.Errorf("calls = %q, want %q", got, want)
	}

	state.SetSecurity(api.Security{DefaultProfile: api.SecurityProfileTLS})

	if err := run201(t, state, stepRegister); !errors.Is(err, api.ErrNotSupported) {
		t.Errorf("without a password: %v, want ErrNotSupported", err)
	}
}

// A token of the CSMS stands in the path or in the query of the URL, and the
// identity is the last part of the path.
func Test_lifecycle_stationToken(t *testing.T) {
	t.Parallel()

	seen := make(chan string, 1)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		seen <- r.URL.RequestURI()

		w.WriteHeader(http.StatusForbidden)
	}))
	t.Cleanup(server.Close)

	//nolint:gosec // for tests only
	for endpoint, want := range map[string]string{
		"/OCPP16/acme/{token}":  "/OCPP16/acme/a%2Fb+c&d/CP01",
		"/ocpp?auth={token}":    "/ocpp/CP01?auth=a%2Fb%2Bc%26d",
		"/ocpp/?v=1&t={token}":  "/ocpp/CP01?v=1&t=a%2Fb%2Bc%26d",
		"?auth={token}":         "/CP01?auth=a%2Fb%2Bc%26d",
		"/without/a/token/here": "/without/a/token/here/CP01",
	} {
		state := mock.NewMockState()
		state.SetCSMSBaseURL("ws" + strings.TrimPrefix(server.URL, "http") + endpoint)
		state.SetSecurity(api.Security{StationToken: "a/b+c&d"})

		if err := run201(t, state, stepConnect); err == nil {
			t.Error("connect: no error for status 403")
		}

		if got := <-seen; got != want {
			t.Errorf("%s: the CSMS got %q, want %q", endpoint, got, want)
		}
	}
}
