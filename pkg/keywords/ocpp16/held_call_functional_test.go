// SPDX-License-Identifier: MIT

//go:build !unit && !integration

package ocpp16

import (
	"testing"

	ocpp16json "github.com/evcorehq/ocpp16j"

	"github.com/evcorehq/octane/pkg/keywords/api/mock"
)

// The keywords read the held Calls of a station in the order in which the
// CSMS sent them, each one once, and never those of another station.
func Test_takeHeldCall_order(t *testing.T) {
	t.Parallel()

	const station = "CS001"

	state := mock.NewMockState()
	state.RegisterStation(station, mock.NewMockStation())
	state.RegisterStation("CS002", mock.NewMockStation())

	want := []string{"first", "second", "third"}

	for _, id := range want {
		mustHold(t, state, station, newCall(t, id))
	}

	if _, ok := takeHeldCall(state, "CS002"); ok {
		t.Error("takeHeldCall() of another station returned a Call")
	}

	for _, id := range want {
		call, ok := takeHeldCall(state, station)
		if !ok || call.UniqueId().String() != id {
			t.Errorf("takeHeldCall() = %q, %t, want %q", call.UniqueId().String(), ok, id)
		}
	}

	if _, ok := takeHeldCall(state, station); ok {
		t.Error("takeHeldCall() returned a fourth Call")
	}
}

// A Call belongs to the connection on which it came: after a new one the CSMS
// expects no answer to it (OCPP-J 1.6 section 4.1.4).
func Test_takeHeldCall_newConnection(t *testing.T) {
	t.Parallel()

	const station = "CS001"

	state := mock.NewMockState()
	state.RegisterStation(station, mock.NewMockStation())
	mustHold(t, state, station, newCall(t, "before"))
	state.RegisterStation(station, mock.NewMockStation())

	if call, ok := takeHeldCall(state, station); ok {
		t.Errorf("takeHeldCall() = %q, a Call of the earlier connection", call.UniqueId())
	}

	mustHold(t, state, station, newCall(t, "after"))

	if call, ok := takeHeldCall(state, station); !ok || call.UniqueId().String() != "after" {
		t.Errorf("takeHeldCall() = %q, %t, want the Call of this connection", call.UniqueId(), ok)
	}
}

func newCall(t *testing.T, id string) ocpp16json.Call {
	t.Helper()

	uniqueID, err := ocpp16json.NewUniqueId(id)
	if err != nil {
		t.Fatal(err)
	}

	call, err := ocpp16json.NewCall(uniqueID, "ClearCache", []byte("{}"))
	if err != nil {
		t.Fatal(err)
	}

	return call
}

func mustHold(t *testing.T, state *mock.State, station string, call ocpp16json.Call) {
	t.Helper()

	if err := holdCall(state, station, call); err != nil {
		t.Fatal(err)
	}
}
