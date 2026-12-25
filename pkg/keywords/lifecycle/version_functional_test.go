// SPDX-License-Identifier: MIT

//go:build !unit && !integration

package lifecycle_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"github.com/coder/websocket"

	"github.com/evcorehq/octane/pkg/keywords/api"
	"github.com/evcorehq/octane/pkg/keywords/api/mock"
	"github.com/evcorehq/octane/pkg/keywords/registry"
)

const subprotocolOCPP201 = "ocpp2.0.1"

// run201 runs one step of an OCPP 2.0.1 story, as the story writes it.
func run201(t *testing.T, state *mock.State, text string) error {
	t.Helper()

	match, err := registry.Resolve(text, api.OCPP201)
	if err != nil {
		t.Fatalf("Resolve(%s): %v", text, err)
	}

	return match.Keyword.Func(context.Background(), state, match.Args)
}

// csms201 returns a state whose CSMS speaks OCPP 2.0.1 only, and wants the
// identity and the password of the station when password is set.
func csms201(t *testing.T, password string) *mock.State {
	t.Helper()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		user, got, _ := r.BasicAuth()
		if password != "" && (user != stationHandle || got != password) {
			w.WriteHeader(http.StatusUnauthorized)

			return
		}

		if r.Header.Get("Sec-WebSocket-Protocol") != subprotocolOCPP201 {
			w.WriteHeader(http.StatusBadRequest)

			return
		}

		_, _ = websocket.Accept(w, r, &websocket.AcceptOptions{Subprotocols: []string{subprotocolOCPP201}})
	}))
	t.Cleanup(server.Close)

	state := mock.NewMockState()
	state.SetCSMSBaseURL("ws" + strings.TrimPrefix(server.URL, "http"))
	state.SetSecurity(api.Security{StationPassword: stationPassword})

	return state
}

// An id token of OCPP 2.0.1 has a type, and can have a group.
func Test_lifecycle_version_provisionsTypedToken(t *testing.T) {
	t.Parallel()

	control := &mock.Controller{}
	state := mock.NewMockState()
	state.SetControl(control)

	for _, step := range []string{
		`the operator has provisioned id token "G" of type "Central" with status "Accepted"`,
		`the operator has provisioned id token "TAG" of type "ISO14443" in group "G" with status "Blocked"`,
	} {
		if err := run201(t, state, step); err != nil {
			t.Fatalf("%s: %v", step, err)
		}
	}

	want := [][]string{{"G", "Accepted", "Central", "", ""}, {"TAG", "Blocked", "ISO14443", "G", ""}}
	for i, call := range control.Calls() {
		if !slices.Equal(call.Args, want[i]) {
			t.Errorf("call %d = %q, want %q", i, call.Args, want[i])
		}
	}

	if len(control.Calls()) != len(want) {
		t.Errorf("calls = %d, want %d", len(control.Calls()), len(want))
	}
}

// A station of an OCPP 2.0.1 story offers the subprotocol ocpp2.0.1 (OCPP
// 2.0.1 Part 4, section 3.1.2).
func Test_lifecycle_version_connects(t *testing.T) {
	t.Parallel()

	state := csms201(t, "")

	for _, step := range []string{
		`station "CP01" connects to the CSMS`,
		`the OCPP-J handshake completes within 5 seconds`,
	} {
		if err := run201(t, state, step); err != nil {
			t.Errorf("%s: %v", step, err)
		}
	}
}

// The password of an OCPP 2.0.1 station is text, not the bytes that its
// hexadecimal digits name (A00.FR.205).
func Test_lifecycle_version_passwordIsText(t *testing.T) {
	t.Parallel()

	state := csms201(t, stationPassword)

	if err := run201(t, state, `station "CP01" connects to the CSMS with security profile 1`); err != nil {
		t.Fatalf("connect: %v", err)
	}

	for _, credential := range []string{"a wrong password", "a wrong username", "no password"} {
		step := `station "CP01" tries to connect to the CSMS with security profile 1 and ` + credential
		if err := run201(t, state, step); err != nil {
			t.Fatalf("%s: %v", step, err)
		}

		if err := run201(t, state, "the CSMS refuses the connection"); err != nil {
			t.Errorf("%s: %v", credential, err)
		}
	}
}

// The operator registers the station with the OCPP version of the story.
func Test_lifecycle_version_operatorRegisters(t *testing.T) {
	t.Parallel()

	for step, want := range map[string][]string{
		`the operator has registered station "CP01"`: {"CP01", "2.0.1", "0", "", "", ""},
		`the operator has registered station "CP01" with security profile 1`: {
			"CP01", "2.0.1", "1", stationPassword, "", "",
		},
	} {
		control := new(mock.Controller)
		state := mock.NewMockState()
		state.SetSecurity(api.Security{StationPassword: stationPassword})
		state.SetControl(control)

		if err := run201(t, state, step); err != nil {
			t.Fatalf("%s: %v", step, err)
		}

		if calls := control.Calls(); len(calls) != 1 || !slices.Equal(calls[0].Args, want) {
			t.Errorf("%s: calls = %v, want one with %v", step, calls, want)
		}
	}
}
